package keeper

import (
	"context"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/dex/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns an implementation of the dex MsgServer.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

// parseAmount parses a non-negative integer amount.
func parseAmount(s string) (math.Int, bool) {
	amt, ok := math.NewIntFromString(s)
	if !ok || amt.IsNegative() {
		return math.Int{}, false
	}
	return amt, true
}

// Swap swaps one denom for the other at the pool rate.
// Fee is 0.3%, always taken in RPO: for RPO->USDT it is deducted from the
// RPO input; for USDT->RPO it is deducted from the RPO output.
// min_out_amount enforces the slippage limit (default 0.5%).
func (ms msgServer) Swap(ctx context.Context, msg *types.MsgSwap) (*types.MsgSwapResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	in, ok := parseAmount(msg.InAmount)
	if !ok || in.IsZero() {
		return nil, types.ErrInvalidAmount
	}
	minOut, ok := parseAmount(msg.MinOutAmount)
	if !ok {
		return nil, types.ErrInvalidAmount
	}

	out, fee, err := ms.QuoteSwap(ctx, msg.InDenom, msg.InAmount, msg.OutDenom)
	if err != nil {
		return nil, err
	}
	if out.LT(minOut) {
		return nil, types.ErrSlippageExceeded
	}

	pool, err := ms.GetPool(ctx)
	if err != nil {
		return nil, err
	}
	reserveUrpo, reserveUusdt, _, totalFees := poolReserves(pool)

	sender, err := sdk.AccAddressFromBech32(msg.Sender)
	if err != nil {
		return nil, err
	}

	// Take the input from the sender into the module account.
	if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, sender, types.ModuleName, sdk.NewCoins(sdk.NewCoin(msg.InDenom, in))); err != nil {
		return nil, types.ErrInsufficientFunds
	}

	// Update reserves: the fee (in RPO) stays in the module account and is
	// NOT added to the reserves; module urpo balance = reserve + total fees.
	if msg.InDenom == params.RpoDenom {
		netIn := in.Sub(fee)
		reserveUrpo = reserveUrpo.Add(netIn)
		reserveUusdt = reserveUusdt.Sub(out)
	} else {
		grossOut := out.Add(fee)
		reserveUusdt = reserveUusdt.Add(in)
		reserveUrpo = reserveUrpo.Sub(grossOut)
	}
	totalFees = totalFees.Add(fee)
	pool.ReserveUrpo = reserveUrpo.String()
	pool.ReserveUusdt = reserveUusdt.String()
	pool.TotalFeesUrpo = totalFees.String()
	if err := ms.SetPool(ctx, pool); err != nil {
		return nil, err
	}

	// Pay the output to the sender.
	if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, sender, sdk.NewCoins(sdk.NewCoin(msg.OutDenom, out))); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"swap",
		sdk.NewAttribute("sender", msg.Sender),
		sdk.NewAttribute("in_denom", msg.InDenom),
		sdk.NewAttribute("in_amount", in.String()),
		sdk.NewAttribute("out_denom", msg.OutDenom),
		sdk.NewAttribute("out_amount", out.String()),
		sdk.NewAttribute("fee_urpo", fee.String()),
	))

	return &types.MsgSwapResponse{
		OutAmount: out.String(),
		FeeUrpo:   fee.String(),
	}, nil
}

// AddLiquidity adds RPO + mock USDT to the pool and mints LP shares.
// First deposit: shares = sqrt(urpo * uusdt). Later deposits must match
// the pool ratio within 1% and receive shares = min(dx*S/x, dy*S/y).
func (ms msgServer) AddLiquidity(ctx context.Context, msg *types.MsgAddLiquidity) (*types.MsgAddLiquidityResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	urpoIn, ok := parseAmount(msg.UrpoAmount)
	if !ok || urpoIn.IsZero() {
		return nil, types.ErrInvalidAmount
	}
	uusdtIn, ok := parseAmount(msg.UusdtAmount)
	if !ok || uusdtIn.IsZero() {
		return nil, types.ErrInvalidAmount
	}

	pool, err := ms.GetPool(ctx)
	if err != nil {
		return nil, err
	}
	reserveUrpo, reserveUusdt, totalShares, _ := poolReserves(pool)

	var shares math.Int
	if totalShares.IsZero() {
		// First deposit: geometric mean.
		shares = types.IntSqrt(urpoIn.Mul(uusdtIn))
		if shares.IsZero() {
			return nil, types.ErrInvalidAmount
		}
	} else {
		// Ratio must match within 1% (100 bps).
		// Compare urpoIn * reserveUusdt vs uusdtIn * reserveUrpo.
		lhs := urpoIn.Mul(reserveUusdt)
		rhs := uusdtIn.Mul(reserveUrpo)
		diff := lhs.Sub(rhs)
		if diff.IsNegative() {
			diff = diff.Neg()
		}
		// 1% of either side (use the larger side as the base).
		base := lhs
		if rhs.GT(base) {
			base = rhs
		}
		if diff.MulRaw(100).GT(base) {
			return nil, types.ErrRatioMismatch
		}
		sharesByUrpo := urpoIn.Mul(totalShares).Quo(reserveUrpo)
		sharesByUusdt := uusdtIn.Mul(totalShares).Quo(reserveUusdt)
		shares = sharesByUrpo
		if sharesByUusdt.LT(shares) {
			shares = sharesByUusdt
		}
		if shares.IsZero() {
			return nil, types.ErrInvalidAmount
		}
	}

	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}
	// Take the funds into the module account.
	if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, provider, types.ModuleName, sdk.NewCoins(
		sdk.NewCoin(params.RpoDenom, urpoIn),
		sdk.NewCoin(params.UsdtDenom, uusdtIn),
	)); err != nil {
		return nil, types.ErrInsufficientFunds
	}
	// Mint LP shares to the provider.
	if err := ms.bankKeeper.MintCoins(ctx, types.ModuleName, sdk.NewCoins(sdk.NewCoin(params.LpDenom, shares))); err != nil {
		return nil, err
	}
	if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, provider, sdk.NewCoins(sdk.NewCoin(params.LpDenom, shares))); err != nil {
		return nil, err
	}

	pool.ReserveUrpo = reserveUrpo.Add(urpoIn).String()
	pool.ReserveUusdt = reserveUusdt.Add(uusdtIn).String()
	pool.TotalShares = totalShares.Add(shares).String()
	if err := ms.SetPool(ctx, pool); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"add_liquidity",
		sdk.NewAttribute("provider", msg.Provider),
		sdk.NewAttribute("urpo_amount", urpoIn.String()),
		sdk.NewAttribute("uusdt_amount", uusdtIn.String()),
		sdk.NewAttribute("shares_minted", shares.String()),
	))

	return &types.MsgAddLiquidityResponse{SharesMinted: shares.String()}, nil
}

// RemoveLiquidity burns LP shares and returns proportional reserves.
func (ms msgServer) RemoveLiquidity(ctx context.Context, msg *types.MsgRemoveLiquidity) (*types.MsgRemoveLiquidityResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	shares, ok := parseAmount(msg.Shares)
	if !ok || shares.IsZero() {
		return nil, types.ErrInvalidAmount
	}

	pool, err := ms.GetPool(ctx)
	if err != nil {
		return nil, err
	}
	reserveUrpo, reserveUusdt, totalShares, _ := poolReserves(pool)
	if totalShares.IsZero() || shares.GT(totalShares) {
		return nil, types.ErrInsufficientShares
	}

	provider, err := sdk.AccAddressFromBech32(msg.Provider)
	if err != nil {
		return nil, err
	}
	balance := ms.bankKeeper.GetBalance(ctx, provider, params.LpDenom)
	if balance.Amount.LT(shares) {
		return nil, types.ErrInsufficientShares
	}

	urpoOut := shares.Mul(reserveUrpo).Quo(totalShares)
	uusdtOut := shares.Mul(reserveUusdt).Quo(totalShares)

	// Take the shares back and burn them.
	if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, provider, types.ModuleName, sdk.NewCoins(sdk.NewCoin(params.LpDenom, shares))); err != nil {
		return nil, err
	}
	if err := ms.bankKeeper.BurnCoins(ctx, types.ModuleName, sdk.NewCoins(sdk.NewCoin(params.LpDenom, shares))); err != nil {
		return nil, err
	}
	// Pay out the proportional reserves.
	if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, provider, sdk.NewCoins(
		sdk.NewCoin(params.RpoDenom, urpoOut),
		sdk.NewCoin(params.UsdtDenom, uusdtOut),
	)); err != nil {
		return nil, err
	}

	pool.ReserveUrpo = reserveUrpo.Sub(urpoOut).String()
	pool.ReserveUusdt = reserveUusdt.Sub(uusdtOut).String()
	pool.TotalShares = totalShares.Sub(shares).String()
	if err := ms.SetPool(ctx, pool); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"remove_liquidity",
		sdk.NewAttribute("provider", msg.Provider),
		sdk.NewAttribute("shares", shares.String()),
		sdk.NewAttribute("urpo_amount", urpoOut.String()),
		sdk.NewAttribute("uusdt_amount", uusdtOut.String()),
	))

	return &types.MsgRemoveLiquidityResponse{
		UrpoAmount:   urpoOut.String(),
		UusdtAmount:  uusdtOut.String(),
	}, nil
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
