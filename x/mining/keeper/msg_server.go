package keeper

import (
	"context"
	"strconv"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/mining/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns an implementation of the mining MsgServer.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

// RentRig rents one rig tier for one 10-day contract, paying rent in urpo.
// Holder tiers (h1/h5) cannot be rented: they are free and gated by the
// holder oracle, which activates them via ActivateFreeRig.
func (ms msgServer) RentRig(ctx context.Context, msg *types.MsgRentRig) (*types.MsgRentRigResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	if msg.Tier == "h1" || msg.Tier == "h5" {
		return nil, types.ErrHolderTierOnly
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	now := sdkCtx.BlockTime().Unix()

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	rent, ok := params.RentFor(msg.Tier)
	if !ok {
		return nil, types.ErrInvalidTier
	}

	// Reject if an active rental already exists for this tier.
	if rental, err := ms.GetRental(ctx, msg.Renter, msg.Tier); err == nil {
		if now < rental.EndTime {
			return nil, types.ErrRentalExists
		}
	}

	renter, err := sdk.AccAddressFromBech32(msg.Renter)
	if err != nil {
		return nil, err
	}

	// Charge rent (free tier costs 0).
	if !rent.IsZero() {
		coins := sdk.NewCoins(sdk.NewCoin(types.Denom, rent))
		if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, renter, types.ModuleName, coins); err != nil {
			return nil, err
		}
	}

	endTime := now + int64(params.ContractDurationSeconds)
	rental := types.Rental{
		Renter:            msg.Renter,
		Tier:              msg.Tier,
		StartTime:         now,
		EndTime:           endTime,
		LastClaimTime:     now,
		IsFree:            false,
		TotalClaimedUrpo:  "0",
	}
	if err := ms.SetRental(ctx, rental); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"rent_rig",
		sdk.NewAttribute("renter", msg.Renter),
		sdk.NewAttribute("tier", msg.Tier),
		sdk.NewAttribute("end_time", strconv.FormatInt(endTime, 10)),
	))

	return &types.MsgRentRigResponse{EndTime: endTime}, nil
}

// ClaimRewards claims accrued mining rewards for one rental.
func (ms msgServer) ClaimRewards(ctx context.Context, msg *types.MsgClaimRewards) (*types.MsgClaimRewardsResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	rental, err := ms.GetRental(ctx, msg.Renter, msg.Tier)
	if err != nil {
		return nil, types.ErrRentalNotFound
	}

	pending, err := ms.PendingRewards(ctx, rental)
	if err != nil {
		return nil, err
	}
	if pending.IsZero() {
		return nil, types.ErrNothingToClaim
	}

	// Double-claim guard (defense-in-depth, L1 hardening 5 Des 2026):
	// the accrual window ending at claimTo may only ever be paid once.
	// The marker is checked before any payout and written in the same
	// tx as the payout, so marker + payment commit or roll back together.
	// Normally LastClaimTime already blocks a second claim (pending = 0);
	// this marker additionally catches a re-claim if LastClaimTime was
	// ever rewound (state migration / snapshot-restore bug).
	now := sdkCtx.BlockTime().Unix()
	claimTo := now
	if claimTo > rental.EndTime {
		claimTo = rental.EndTime
	}
	alreadyClaimed, err := ms.HasClaim(ctx, msg.Renter, msg.Tier, claimTo)
	if err != nil {
		return nil, err
	}
	if alreadyClaimed {
		return nil, types.ErrAlreadyClaimed
	}

	// Pool must cover the payout.
	pool := ms.PoolBalance(ctx)
	if pool.Amount.LT(pending) {
		return nil, types.ErrInsufficientPool
	}

	renter, err := sdk.AccAddressFromBech32(msg.Renter)
	if err != nil {
		return nil, err
	}
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, pending))
	if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, renter, coins); err != nil {
		return nil, err
	}

	// Record the claimed window marker atomically with the payout.
	if err := ms.SetClaim(ctx, msg.Renter, msg.Tier, claimTo, pending); err != nil {
		return nil, err
	}

	// Advance the claim clock to now (capped at end time) and record total.
	rental.LastClaimTime = claimTo
	claimed, _ := math.NewIntFromString(rental.TotalClaimedUrpo)
	rental.TotalClaimedUrpo = claimed.Add(pending).String()
	if err := ms.SetRental(ctx, rental); err != nil {
		return nil, err
	}
	if err := ms.addTotalPaid(ctx, pending); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"claim_rewards",
		sdk.NewAttribute("renter", msg.Renter),
		sdk.NewAttribute("tier", msg.Tier),
		sdk.NewAttribute("claimed_urpo", pending.String()),
	))

	return &types.MsgClaimRewardsResponse{ClaimedUrpo: pending.String()}, nil
}

// ActivateFreeRig activates a free rig for a holder.
// Only the params operator (oracle) may call this.
func (ms msgServer) ActivateFreeRig(ctx context.Context, msg *types.MsgActivateFreeRig) (*types.MsgActivateFreeRigResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	now := sdkCtx.BlockTime().Unix()

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	if params.Operator == "" || msg.Operator != params.Operator {
		return nil, types.ErrUnauthorized
	}

	// Reject if an active rental already exists for this tier.
	if rental, err := ms.GetRental(ctx, msg.Renter, msg.Tier); err == nil {
		if now < rental.EndTime {
			return nil, types.ErrRentalExists
		}
	}

	endTime := now + int64(params.ContractDurationSeconds)
	rental := types.Rental{
		Renter:            msg.Renter,
		Tier:              msg.Tier,
		StartTime:         now,
		EndTime:           endTime,
		LastClaimTime:     now,
		IsFree:            true,
		TotalClaimedUrpo:  "0",
	}
	if err := ms.SetRental(ctx, rental); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"activate_free_rig",
		sdk.NewAttribute("operator", msg.Operator),
		sdk.NewAttribute("renter", msg.Renter),
		sdk.NewAttribute("tier", msg.Tier),
		sdk.NewAttribute("end_time", strconv.FormatInt(endTime, 10)),
	))

	return &types.MsgActivateFreeRigResponse{EndTime: endTime}, nil
}

// UpdateParams updates the module params (authority/gov only).
func (ms msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	if msg.Authority != ms.authority {
		return nil, types.ErrUnauthorized
	}
	if err := ms.SetParams(ctx, msg.Params); err != nil {
		return nil, err
	}
	return &types.MsgUpdateParamsResponse{}, nil
}
