package keeper

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"cosmossdk.io/collections"
	storetypes "cosmossdk.io/core/store"
	"cosmossdk.io/log"
	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	nft "cosmossdk.io/x/nft"

	"github.com/Javi77777/rpo-chain/x/rponft/types"
)

// Keeper of the rponft module.
//
// The NFT ledger itself is the Cosmos SDK x/nft module (classes, tokens,
// ownership, transfers). This keeper only adds the RPO sale layer on top:
// prices, the 3% fee split, per-token provenance records, retroactive mints
// and fee/revenue accounting. Ownership is ALWAYS resolved live from the
// x/nft keeper — never from a stored copy — so transfers made through the
// standard x/nft MsgSend stay consistent with this module's queries.
type Keeper struct {
	cdc           codec.BinaryCodec
	storeService  storetypes.KVStoreService
	bankKeeper    types.BankKeeper
	accountKeeper types.AccountKeeper
	nftKeeper     types.NFTKeeper

	// authority is the address capable of executing gov-gated messages
	// (MsgUpdateParams, MsgWithdraw, and retroactive mints when no
	// retro_minter is set in params).
	authority string

	// bootstrapRetroMinter is the retro_minter from the module config
	// (app_config.go). It applies only until params are first set on-chain
	// (MsgUpdateParams), after which the params value takes over. This
	// exists so a testnet can bootstrap the retroactive-mint operator
	// without waiting out a full gov voting period; mainnet must set its
	// own operator (or leave it empty for gov-only retro-mints).
	bootstrapRetroMinter string

	// bootstrapBaseURI is the base_uri from the module config
	// (app_config.go). Same bootstrap semantics as bootstrapRetroMinter:
	// it applies only until params are first set on-chain (MsgUpdateParams).
	// Testnet points it at the RPO site's nft/ directory so minted tokens
	// carry a resolvable metadata URI; mainnet leaves it empty (or sets its
	// own URL) and gov sets the on-chain value.
	bootstrapBaseURI string

	Schema           collections.Schema
	Params           collections.Item[types.Params]
	TokenMetas       collections.Map[string, types.TokenMeta]
	Sequences        collections.Map[string, uint64]
	FeesCollected    collections.Item[string]
	RevenueCollected collections.Item[string]
}

// NewKeeper creates a new rponft Keeper instance.
func NewKeeper(
	cdc codec.BinaryCodec,
	storeService storetypes.KVStoreService,
	bk types.BankKeeper,
	ak types.AccountKeeper,
	nk types.NFTKeeper,
	authority string,
	bootstrapRetroMinter string,
	bootstrapBaseURI string,
) Keeper {
	if addr := ak.GetModuleAddress(types.ModuleName); addr == nil {
		panic(fmt.Sprintf("the x/%s module account has not been set", types.ModuleName))
	}

	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{
		cdc:                  cdc,
		storeService:         storeService,
		bankKeeper:           bk,
		accountKeeper:        ak,
		nftKeeper:            nk,
		authority:            authority,
		bootstrapRetroMinter: bootstrapRetroMinter,
		bootstrapBaseURI:     bootstrapBaseURI,
		Params:               collections.NewItem(sb, collections.NewPrefix(0), "params", codec.CollValue[types.Params](cdc)),
		TokenMetas:           collections.NewMap(sb, collections.NewPrefix(1), "token_metas", collections.StringKey, codec.CollValue[types.TokenMeta](cdc)),
		Sequences:            collections.NewMap(sb, collections.NewPrefix(2), "sequences", collections.StringKey, collections.Uint64Value),
		FeesCollected:        collections.NewItem(sb, collections.NewPrefix(3), "fees_collected", collections.StringValue),
		RevenueCollected:     collections.NewItem(sb, collections.NewPrefix(4), "revenue_collected", collections.StringValue),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetAuthority returns the rponft module authority.
func (k Keeper) GetAuthority() string {
	return k.authority
}

// Logger returns a module-specific logger.
func (k Keeper) Logger(ctx context.Context) log.Logger {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	return sdkCtx.Logger().With("module", "x/"+types.ModuleName)
}

// GetParams returns the module params. When no params have been set
// on-chain yet (module added to a running chain), the defaults apply, with
// the bootstrap retro_minter and base_uri from the module config filled in.
func (k Keeper) GetParams(ctx context.Context) (types.Params, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			p := types.DefaultParams()
			if k.bootstrapRetroMinter != "" {
				p.RetroMinter = k.bootstrapRetroMinter
			}
			if k.bootstrapBaseURI != "" {
				p.BaseUri = k.bootstrapBaseURI
			}
			return p, nil
		}
		return types.Params{}, err
	}
	return params, nil
}

// SetParams sets the module params.
func (k Keeper) SetParams(ctx context.Context, params types.Params) error {
	return k.Params.Set(ctx, params)
}

// EffectiveRetroMinter returns the address allowed to retro-mint:
// params.retro_minter when set, else the bootstrap value from the module
// config, else "" (gov authority only).
func (k Keeper) EffectiveRetroMinter(ctx context.Context) (string, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return "", err
	}
	if params.RetroMinter != "" {
		return params.RetroMinter, nil
	}
	return k.bootstrapRetroMinter, nil
}

// IsRetroMinter reports whether addr may perform retroactive mints.
func (k Keeper) IsRetroMinter(ctx context.Context, addr string) (bool, error) {
	if addr == k.authority {
		return true, nil
	}
	minter, err := k.EffectiveRetroMinter(ctx)
	if err != nil {
		return false, err
	}
	return minter != "" && addr == minter, nil
}

// EnsureClass creates the x/nft class for classID if it does not exist yet.
// Called lazily on mint, so the module works on a chain that started
// before this module existed (no genesis reset needed).
func (k Keeper) EnsureClass(ctx context.Context, classID string) error {
	if k.nftKeeper.HasClass(ctx, classID) {
		return nil
	}
	meta, ok := types.ClassMetas[classID]
	if !ok {
		return types.ErrInvalidClass
	}
	return k.nftKeeper.SaveClass(ctx, nft.Class{
		Id:          classID,
		Name:        meta.Name,
		Symbol:      meta.Symbol,
		Description: meta.Description,
	})
}

// NextTokenID allocates the next sequential token id for a class ("1", "2", ...).
func (k Keeper) NextTokenID(ctx context.Context, classID string) (string, error) {
	seq, err := k.Sequences.Get(ctx, classID)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			seq = 0
		} else {
			return "", err
		}
	}
	next := seq + 1
	if err := k.Sequences.Set(ctx, classID, next); err != nil {
		return "", err
	}
	return strconv.FormatUint(next, 10), nil
}

// MintToken mints one NFT into the x/nft ledger and stores its provenance
// record. Caller must already have handled payment (if any).
func (k Keeper) MintToken(
	ctx context.Context,
	receiver sdk.AccAddress,
	classID, variant string,
	price, fee, net math.Int,
	paid bool,
	origin, ref string,
) (types.TokenMeta, error) {
	if err := k.EnsureClass(ctx, classID); err != nil {
		return types.TokenMeta{}, err
	}
	tokenID, err := k.NextTokenID(ctx, classID)
	if err != nil {
		return types.TokenMeta{}, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	params, err := k.GetParams(ctx)
	if err != nil {
		return types.TokenMeta{}, err
	}
	// The token URI points at the off-chain metadata JSON:
	// base_uri + <class-id>-<token-id> + ".json". Empty when no base_uri
	// is configured (pre-metadata tokens keep an empty URI).
	token := nft.NFT{
		ClassId: classID,
		Id:      tokenID,
		Uri:     params.TokenURI(classID, tokenID),
	}
	if err := k.nftKeeper.Mint(ctx, token, receiver); err != nil {
		return types.TokenMeta{}, err
	}
	meta := types.TokenMeta{
		ClassId:      classID,
		TokenId:      tokenID,
		Variant:      variant,
		PriceUrpo:    price.String(),
		FeeUrpo:      fee.String(),
		NetUrpo:      net.String(),
		Paid:         paid,
		Origin:       origin,
		Ref:          ref,
		MintedHeight: sdkCtx.BlockHeight(),
		MintedTime:   sdkCtx.BlockTime().Unix(),
	}
	if err := k.TokenMetas.Set(ctx, types.TokenMetaKey(classID, tokenID), meta); err != nil {
		return types.TokenMeta{}, err
	}
	return meta, nil
}

// GetTokenMeta returns one token's provenance record.
func (k Keeper) GetTokenMeta(ctx context.Context, classID, tokenID string) (types.TokenMeta, error) {
	return k.TokenMetas.Get(ctx, types.TokenMetaKey(classID, tokenID))
}

// GetAllTokenMetas returns every token provenance record.
func (k Keeper) GetAllTokenMetas(ctx context.Context) ([]types.TokenMeta, error) {
	var out []types.TokenMeta
	err := k.TokenMetas.Walk(ctx, nil, func(key string, value types.TokenMeta) (bool, error) {
		out = append(out, value)
		return false, nil
	})
	return out, err
}

// GetTokenMetasByClass returns every provenance record of one class.
func (k Keeper) GetTokenMetasByClass(ctx context.Context, classID string) ([]types.TokenMeta, error) {
	var out []types.TokenMeta
	err := k.TokenMetas.Walk(ctx, nil, func(key string, value types.TokenMeta) (bool, error) {
		if value.ClassId == classID {
			out = append(out, value)
		}
		return false, nil
	})
	return out, err
}

// GetFeesCollected returns the cumulative fee amount (urpo) taken by the module.
func (k Keeper) GetFeesCollected(ctx context.Context) (math.Int, error) {
	return k.getAmount(ctx, k.FeesCollected)
}

// GetRevenueCollected returns the cumulative net revenue (urpo) held by the module.
func (k Keeper) GetRevenueCollected(ctx context.Context) (math.Int, error) {
	return k.getAmount(ctx, k.RevenueCollected)
}

func (k Keeper) getAmount(ctx context.Context, item collections.Item[string]) (math.Int, error) {
	s, err := item.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return math.ZeroInt(), nil
		}
		return math.Int{}, err
	}
	amt, ok := math.NewIntFromString(s)
	if !ok {
		return math.Int{}, fmt.Errorf("invalid stored amount %q", s)
	}
	return amt, nil
}

func (k Keeper) addFeesCollected(ctx context.Context, amount math.Int) error {
	total, err := k.GetFeesCollected(ctx)
	if err != nil {
		return err
	}
	return k.FeesCollected.Set(ctx, total.Add(amount).String())
}

func (k Keeper) addRevenueCollected(ctx context.Context, amount math.Int) error {
	total, err := k.GetRevenueCollected(ctx)
	if err != nil {
		return err
	}
	return k.RevenueCollected.Set(ctx, total.Add(amount).String())
}

// ModuleBalance returns the module account urpo balance.
func (k Keeper) ModuleBalance(ctx context.Context) sdk.Coin {
	modAddr := k.accountKeeper.GetModuleAddress(types.ModuleName)
	return k.bankKeeper.GetBalance(ctx, modAddr, types.Denom)
}

// ChargePrice collects a purchase payment: the buyer pays the full price to
// the module account, the fee portion is forwarded to the fee collector
// when one is configured, and the split is recorded for accounting.
// Net always stays in the module account (team revenue).
func (k Keeper) ChargePrice(ctx context.Context, buyer sdk.AccAddress, price, fee, net math.Int) error {
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, price))
	if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, buyer, types.ModuleName, coins); err != nil {
		return err
	}
	params, err := k.GetParams(ctx)
	if err != nil {
		return err
	}
	if !fee.IsZero() {
		if params.FeeCollector != "" {
			collector, err := sdk.AccAddressFromBech32(params.FeeCollector)
			if err != nil {
				return err
			}
			feeCoins := sdk.NewCoins(sdk.NewCoin(types.Denom, fee))
			if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, collector, feeCoins); err != nil {
				return err
			}
		}
		if err := k.addFeesCollected(ctx, fee); err != nil {
			return err
		}
	}
	if !net.IsZero() {
		if err := k.addRevenueCollected(ctx, net); err != nil {
			return err
		}
	}
	return nil
}
