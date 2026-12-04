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

	"github.com/Javi77777/rpo-chain/x/mining/types"
)

// Keeper of the mining module.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService storetypes.KVStoreService
	bankKeeper   types.BankKeeper
	accountKeeper types.AccountKeeper

	// authority is the address capable of executing MsgUpdateParams.
	authority string

	Schema    collections.Schema
	Params    collections.Item[types.Params]
	Rentals   collections.Map[string, types.Rental]
	TotalPaid collections.Item[string]

	// Claims is the double-claim guard: an append-only record of every
	// paid reward window, keyed by types.ClaimKey(renter, tier, claimTo)
	// (the accrual window end). Value is the claimed amount in urpo.
	// A claim whose window key already exists is rejected, even if the
	// rental's LastClaimTime was ever rewound (migration/state bug).
	Claims collections.Map[string, string]
}

// NewKeeper creates a new mining Keeper instance.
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
		Rentals:       collections.NewMap(sb, collections.NewPrefix(1), "rentals", collections.StringKey, codec.CollValue[types.Rental](cdc)),
		TotalPaid:     collections.NewItem(sb, collections.NewPrefix(2), "total_paid", collections.StringValue),
		Claims:        collections.NewMap(sb, collections.NewPrefix(3), "claims", collections.StringKey, collections.StringValue),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetAuthority returns the mining module authority.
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

// GetRental returns one rental by renter + tier.
func (k Keeper) GetRental(ctx context.Context, renter, tier string) (types.Rental, error) {
	return k.Rentals.Get(ctx, renter+"/"+tier)
}

// SetRental stores one rental.
func (k Keeper) SetRental(ctx context.Context, rental types.Rental) error {
	return k.Rentals.Set(ctx, rental.Renter+"/"+rental.Tier, rental)
}

// HasRental reports whether a rental exists.
func (k Keeper) HasRental(ctx context.Context, renter, tier string) (bool, error) {
	return k.Rentals.Has(ctx, renter+"/"+tier)
}

// GetRentalsByRenter returns all rentals for one renter.
func (k Keeper) GetRentalsByRenter(ctx context.Context, renter string) ([]types.Rental, error) {
	var out []types.Rental
	// Iterate all rentals and filter by renter (simple + correct for
	// the small rental counts on this chain).
	err := k.Rentals.Walk(ctx, nil, func(key string, value types.Rental) (bool, error) {
		if value.Renter == renter {
			out = append(out, value)
		}
		return false, nil
	})
	return out, err
}

// GetAllRentals returns every rental.
func (k Keeper) GetAllRentals(ctx context.Context) ([]types.Rental, error) {
	var out []types.Rental
	err := k.Rentals.Walk(ctx, nil, func(key string, value types.Rental) (bool, error) {
		out = append(out, value)
		return false, nil
	})
	return out, err
}

// HasClaim reports whether the reward window ending at claimTo was
// already claimed (and paid) for this renter + tier.
func (k Keeper) HasClaim(ctx context.Context, renter, tier string, claimTo int64) (bool, error) {
	return k.Claims.Has(ctx, types.ClaimKey(renter, tier, claimTo))
}

// SetClaim records a claimed reward window (window end -> claimed urpo).
// Must be called in the same tx as the payout, so the marker and the
// payment are committed or rolled back together (atomic).
func (k Keeper) SetClaim(ctx context.Context, renter, tier string, claimTo int64, amount math.Int) error {
	return k.Claims.Set(ctx, types.ClaimKey(renter, tier, claimTo), amount.String())
}

// GetAllClaims returns every recorded claim window (key -> claimed urpo).
func (k Keeper) GetAllClaims(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string)
	err := k.Claims.Walk(ctx, nil, func(key string, value string) (bool, error) {
		out[key] = value
		return false, nil
	})
	return out, err
}

// GetTotalPaid returns the cumulative paid-out amount (urpo).
func (k Keeper) GetTotalPaid(ctx context.Context) (math.Int, error) {
	s, err := k.TotalPaid.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return math.ZeroInt(), nil
		}
		return math.Int{}, err
	}
	amt, ok := math.NewIntFromString(s)
	if !ok {
		return math.Int{}, fmt.Errorf("invalid total paid %q", s)
	}
	return amt, nil
}

// addTotalPaid adds amount to the cumulative paid-out total.
func (k Keeper) addTotalPaid(ctx context.Context, amount math.Int) error {
	total, err := k.GetTotalPaid(ctx)
	if err != nil {
		return err
	}
	return k.TotalPaid.Set(ctx, total.Add(amount).String())
}

// PoolBalance returns the module account urpo balance (the mining pool).
func (k Keeper) PoolBalance(ctx context.Context) sdk.Coin {
	modAddr := k.accountKeeper.GetModuleAddress(types.ModuleName)
	return k.bankKeeper.GetBalance(ctx, modAddr, types.Denom)
}

// PendingRewards computes the currently accrued (unclaimed) reward for a
// rental at the given block time (unix seconds).
func (k Keeper) PendingRewards(ctx context.Context, rental types.Rental) (math.Int, error) {
	params, err := k.GetParams(ctx)
	if err != nil {
		return math.Int{}, err
	}
	rate, ok := params.RateFor(rental.Tier)
	if !ok {
		return math.Int{}, types.ErrInvalidTier
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	now := sdkCtx.BlockTime().Unix()
	return types.AccruedUrpo(rate, rental.LastClaimTime, now, rental.EndTime), nil
}
