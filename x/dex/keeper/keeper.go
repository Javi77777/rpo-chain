package keeper

import (
	"context"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	storetypes "cosmossdk.io/core/store"
	"cosmossdk.io/log"
	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/dex/types"
)

// Keeper of the dex module.
type Keeper struct {
	cdc           codec.BinaryCodec
	storeService  storetypes.KVStoreService
	bankKeeper    types.BankKeeper
	accountKeeper types.AccountKeeper

	// authority is the address capable of executing MsgUpdateParams.
	authority string

	Schema collections.Schema
	Params collections.Item[types.Params]
	Pool   collections.Item[types.Pool]
}

// NewKeeper creates a new dex Keeper instance.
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
		Pool:          collections.NewItem(sb, collections.NewPrefix(1), "pool", codec.CollValue[types.Pool](cdc)),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetAuthority returns the dex module authority.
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

// GetPool returns the pool state, or an empty pool if not set.
func (k Keeper) GetPool(ctx context.Context) (types.Pool, error) {
	pool, err := k.Pool.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return types.DefaultPool(), nil
		}
		return types.Pool{}, err
	}
	return pool, nil
}

// SetPool stores the pool state.
func (k Keeper) SetPool(ctx context.Context, pool types.Pool) error {
	return k.Pool.Set(ctx, pool)
}

// ModuleAddress returns the dex module account address.
func (k Keeper) ModuleAddress() sdk.AccAddress {
	return k.accountKeeper.GetModuleAddress(types.ModuleName)
}

// poolReserves parses the pool reserves into math.Int values.
func poolReserves(pool types.Pool) (reserveUrpo, reserveUusdt, totalShares, totalFees math.Int) {
	reserveUrpo, _ = math.NewIntFromString(pool.ReserveUrpo)
	reserveUusdt, _ = math.NewIntFromString(pool.ReserveUusdt)
	totalShares, _ = math.NewIntFromString(pool.TotalShares)
	totalFees, _ = math.NewIntFromString(pool.TotalFeesUrpo)
	return
}

// QuoteSwap computes the expected swap output and fee without changing state.
// inDenom must be "urpo" or "uusdt" and outDenom the other one.
// RPO->USDT: fee is 0.3% of the RPO input (deducted before the AMM formula).
// USDT->RPO: fee is 0.3% of the gross RPO output (deducted after the formula).
func (k Keeper) QuoteSwap(ctx context.Context, inDenom, inAmount, outDenom string) (outAmount, feeUrpo math.Int, err error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return math.Int{}, math.Int{}, err
	}
	in, ok := math.NewIntFromString(inAmount)
	if !ok || in.IsNegative() {
		return math.Int{}, math.Int{}, types.ErrInvalidAmount
	}
	pool, err := k.GetPool(ctx)
	if err != nil {
		return math.Int{}, math.Int{}, err
	}
	reserveUrpo, reserveUusdt, _, _ := poolReserves(pool)
	if reserveUrpo.IsZero() || reserveUusdt.IsZero() {
		return math.Int{}, math.Int{}, types.ErrPoolEmpty
	}
	if inDenom == params.RpoDenom && outDenom == params.UsdtDenom {
		feeUrpo = params.FeeFor(in)
		netIn := in.Sub(feeUrpo)
		outAmount = types.CalcOut(netIn, reserveUrpo, reserveUusdt)
	} else if inDenom == params.UsdtDenom && outDenom == params.RpoDenom {
		grossOut := types.CalcOut(in, reserveUusdt, reserveUrpo)
		feeUrpo = params.FeeFor(grossOut)
		outAmount = grossOut.Sub(feeUrpo)
	} else {
		return math.Int{}, math.Int{}, types.ErrInvalidDenom
	}
	if outAmount.IsZero() || outAmount.IsNegative() {
		return math.Int{}, math.Int{}, types.ErrInsufficientOutput
	}
	return outAmount, feeUrpo, nil
}

// SpotPrice returns the current marginal price in uusdt per 1 RPO
// (reserveUusdt * 1e6 / reserveUrpo), or zero if the pool is empty.
func (k Keeper) SpotPrice(ctx context.Context) (math.Int, error) {
	pool, err := k.GetPool(ctx)
	if err != nil {
		return math.Int{}, err
	}
	reserveUrpo, reserveUusdt, _, _ := poolReserves(pool)
	if reserveUrpo.IsZero() {
		return math.ZeroInt(), nil
	}
	return reserveUusdt.MulRaw(types.UusdtPerUsdt).Quo(reserveUrpo), nil
}
