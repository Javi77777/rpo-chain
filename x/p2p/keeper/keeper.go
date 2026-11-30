package keeper

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"cosmossdk.io/collections"
	storetypes "cosmossdk.io/core/store"
	"cosmossdk.io/log"
	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/p2p/types"
)

// Keeper of the p2p module.
type Keeper struct {
	cdc           codec.BinaryCodec
	storeService  storetypes.KVStoreService
	bankKeeper    types.BankKeeper
	accountKeeper types.AccountKeeper

	// authority is the address capable of executing MsgUpdateParams.
	authority string

	Schema      collections.Schema
	Params      collections.Item[types.Params]
	Offers      collections.Map[uint64, types.Offer]
	NextOfferID collections.Item[uint64]
	TotalFees   collections.Item[string]
}

// NewKeeper creates a new p2p Keeper instance.
func NewKeeper(
	cdc codec.BinaryCodec,
	storeService storetypes.KVStoreService,
	bk types.BankKeeper,
	ak types.AccountKeeper,
	authority string,
) Keeper {
	if addr := ak.GetModuleAddress(types.ModuleName); addr == nil {
		panic(fmt.Sprintf("the x/%s module account has not been set", types.ModuleName))
	}

	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{
		cdc:           cdc,
		storeService:  storeService,
		bankKeeper:    bk,
		accountKeeper: ak,
		authority:     authority,
		Params:        collections.NewItem(sb, collections.NewPrefix(0), "params", codec.CollValue[types.Params](cdc)),
		Offers:        collections.NewMap(sb, collections.NewPrefix(1), "offers", collections.Uint64Key, codec.CollValue[types.Offer](cdc)),
		NextOfferID:   collections.NewItem(sb, collections.NewPrefix(2), "next_offer_id", collections.Uint64Value),
		TotalFees:     collections.NewItem(sb, collections.NewPrefix(3), "total_fees", collections.StringValue),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetAuthority returns the p2p module authority.
func (k Keeper) GetAuthority() string {
	return k.authority
}

// Logger returns a module-specific logger.
func (k Keeper) Logger(ctx context.Context) log.Logger {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	return sdkCtx.Logger().With("module", "x/"+types.ModuleName)
}

// GetParams returns the module params, or defaults if not set.
func (k Keeper) GetParams(ctx context.Context) (types.Params, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return types.DefaultParams(), nil
		}
		return types.Params{}, err
	}
	return params, nil
}

// SetParams sets the module params.
func (k Keeper) SetParams(ctx context.Context, params types.Params) error {
	return k.Params.Set(ctx, params)
}

// GetOffer returns one offer by id.
func (k Keeper) GetOffer(ctx context.Context, id uint64) (types.Offer, error) {
	return k.Offers.Get(ctx, id)
}

// SetOffer stores one offer.
func (k Keeper) SetOffer(ctx context.Context, offer types.Offer) error {
	return k.Offers.Set(ctx, offer.Id, offer)
}

// GetNextOfferID returns the next offer id (and increments it).
func (k Keeper) GetNextOfferID(ctx context.Context) (uint64, error) {
	id, err := k.NextOfferID.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return 1, k.NextOfferID.Set(ctx, 2)
		}
		return 0, err
	}
	if err := k.NextOfferID.Set(ctx, id+1); err != nil {
		return 0, err
	}
	return id, nil
}

// GetAllOffers returns every offer.
func (k Keeper) GetAllOffers(ctx context.Context) ([]types.Offer, error) {
	var out []types.Offer
	err := k.Offers.Walk(ctx, nil, func(key uint64, value types.Offer) (bool, error) {
		out = append(out, value)
		return false, nil
	})
	return out, err
}

// GetOffersFiltered returns offers filtered by side, maker, and/or status.
func (k Keeper) GetOffersFiltered(ctx context.Context, side, maker, status string) ([]types.Offer, error) {
	all, err := k.GetAllOffers(ctx)
	if err != nil {
		return nil, err
	}
	var out []types.Offer
	for _, o := range all {
		if side != "" && o.Side != side {
			continue
		}
		if maker != "" && o.Maker != maker {
			continue
		}
		if status != "" && o.Status != status {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

// GetOrderBook returns open asks (sell, price ascending) and bids (buy, price descending).
func (k Keeper) GetOrderBook(ctx context.Context) (asks, bids []types.Offer, err error) {
	asks = []types.Offer{}
	bids = []types.Offer{}
	open, err := k.GetOffersFiltered(ctx, "", "", types.StatusOpen)
	if err != nil {
		return nil, nil, err
	}
	for _, o := range open {
		if o.Side == types.SideSell {
			asks = append(asks, o)
		} else {
			bids = append(bids, o)
		}
	}
	priceOf := func(o types.Offer) math.Int {
		p, _ := math.NewIntFromString(o.Price)
		return p
	}
	sort.Slice(asks, func(i, j int) bool {
		pi, pj := priceOf(asks[i]), priceOf(asks[j])
		if !pi.Equal(pj) {
			return pi.LT(pj)
		}
		return asks[i].Id < asks[j].Id
	})
	sort.Slice(bids, func(i, j int) bool {
		pi, pj := priceOf(bids[i]), priceOf(bids[j])
		if !pi.Equal(pj) {
			return pi.GT(pj)
		}
		return bids[i].Id < bids[j].Id
	})
	return asks, bids, nil
}

// GetTotalFees returns the cumulative taker fees collected (urpo).
func (k Keeper) GetTotalFees(ctx context.Context) (math.Int, error) {
	s, err := k.TotalFees.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return math.ZeroInt(), nil
		}
		return math.Int{}, err
	}
	amt, ok := math.NewIntFromString(s)
	if !ok {
		return math.Int{}, fmt.Errorf("invalid total fees %q", s)
	}
	return amt, nil
}

// addTotalFees adds amount to the cumulative fee total.
func (k Keeper) addTotalFees(ctx context.Context, amount math.Int) error {
	total, err := k.GetTotalFees(ctx)
	if err != nil {
		return err
	}
	return k.TotalFees.Set(ctx, total.Add(amount).String())
}

// ModuleAddress returns the p2p module account address.
func (k Keeper) ModuleAddress() sdk.AccAddress {
	return k.accountKeeper.GetModuleAddress(types.ModuleName)
}
