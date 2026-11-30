package keeper

import (
	"context"
	"strconv"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/p2p/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns an implementation of the p2p MsgServer.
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

// CreateOffer posts a buy or sell offer, locking the maker's funds in escrow.
// Sell: maker locks RPO. Buy: maker locks mock USDT (amount * price / 1e6).
// Amounts are whole RPO only so the USDT leg is exact.
func (ms msgServer) CreateOffer(ctx context.Context, msg *types.MsgCreateOffer) (*types.MsgCreateOfferResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	price, ok := parseAmount(msg.Price)
	if !ok || price.IsZero() {
		return nil, types.ErrInvalidPrice
	}
	amount, ok := parseAmount(msg.AmountUrpo)
	if !ok {
		return nil, types.ErrInvalidAmount
	}
	minAmt, _ := math.NewIntFromString(params.MinAmountUrpo)
	if amount.LT(minAmt) {
		return nil, types.ErrInvalidAmount
	}
	// Whole RPO only: keeps the USDT leg exact (amount * price / 1e6).
	if !amount.ModRaw(types.UrpoPerRpo).IsZero() {
		return nil, types.ErrInvalidAmount
	}

	maker, err := sdk.AccAddressFromBech32(msg.Maker)
	if err != nil {
		return nil, err
	}

	// Lock the maker's funds in escrow (p2p module account).
	var escrow sdk.Coins
	if msg.Side == types.SideSell {
		escrow = sdk.NewCoins(sdk.NewCoin(params.RpoDenom, amount))
	} else {
		usdt := types.UsdtForRpo(amount, price)
		escrow = sdk.NewCoins(sdk.NewCoin(params.UsdtDenom, usdt))
	}
	if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, maker, types.ModuleName, escrow); err != nil {
		return nil, types.ErrInsufficientFunds
	}

	id, err := ms.GetNextOfferID(ctx)
	if err != nil {
		return nil, err
	}
	offer := types.Offer{
		Id:          id,
		Maker:       msg.Maker,
		Side:        msg.Side,
		Price:       msg.Price,
		AmountUrpo:  msg.AmountUrpo,
		Status:      types.StatusOpen,
		CreatedTime: sdkCtx.BlockTime().Unix(),
	}
	if err := ms.SetOffer(ctx, offer); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"create_offer",
		sdk.NewAttribute("offer_id", strconv.FormatUint(id, 10)),
		sdk.NewAttribute("maker", msg.Maker),
		sdk.NewAttribute("side", msg.Side),
		sdk.NewAttribute("price", msg.Price),
		sdk.NewAttribute("amount_urpo", msg.AmountUrpo),
	))

	return &types.MsgCreateOfferResponse{OfferId: id}, nil
}

// CancelOffer cancels an open offer and refunds the escrow to the maker.
func (ms msgServer) CancelOffer(ctx context.Context, msg *types.MsgCancelOffer) (*types.MsgCancelOfferResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	offer, err := ms.GetOffer(ctx, msg.OfferId)
	if err != nil {
		return nil, types.ErrOfferNotFound
	}
	if offer.Maker != msg.Maker {
		return nil, types.ErrUnauthorized
	}
	if offer.Status != types.StatusOpen {
		return nil, types.ErrOfferNotOpen
	}

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	amount, _ := math.NewIntFromString(offer.AmountUrpo)
	price, _ := math.NewIntFromString(offer.Price)

	// Refund the escrow to the maker.
	var refund sdk.Coins
	if offer.Side == types.SideSell {
		refund = sdk.NewCoins(sdk.NewCoin(params.RpoDenom, amount))
	} else {
		refund = sdk.NewCoins(sdk.NewCoin(params.UsdtDenom, types.UsdtForRpo(amount, price)))
	}
	maker, err := sdk.AccAddressFromBech32(msg.Maker)
	if err != nil {
		return nil, err
	}
	if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, maker, refund); err != nil {
		return nil, err
	}

	offer.Status = types.StatusCancelled
	if err := ms.SetOffer(ctx, offer); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"cancel_offer",
		sdk.NewAttribute("offer_id", strconv.FormatUint(msg.OfferId, 10)),
		sdk.NewAttribute("maker", msg.Maker),
	))

	return &types.MsgCancelOfferResponse{}, nil
}

// AcceptOffer fills an open offer in full. The taker pays a 0.3% fee in RPO.
// Sell offer: taker buys RPO with mock USDT (fee deducted from RPO received).
// Buy offer: taker sells RPO for mock USDT (fee deducted from RPO delivered
// to the maker). The fee stays in the p2p module account.
func (ms msgServer) AcceptOffer(ctx context.Context, msg *types.MsgAcceptOffer) (*types.MsgAcceptOfferResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	offer, err := ms.GetOffer(ctx, msg.OfferId)
	if err != nil {
		return nil, types.ErrOfferNotFound
	}
	if offer.Status != types.StatusOpen {
		return nil, types.ErrOfferNotOpen
	}

	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	amount, _ := math.NewIntFromString(offer.AmountUrpo)
	price, _ := math.NewIntFromString(offer.Price)
	usdt := types.UsdtForRpo(amount, price)
	fee := params.FeeFor(amount)

	taker, err := sdk.AccAddressFromBech32(msg.Taker)
	if err != nil {
		return nil, err
	}
	maker, err := sdk.AccAddressFromBech32(offer.Maker)
	if err != nil {
		return nil, err
	}

	if offer.Side == types.SideSell {
		// Taker buys RPO: pays usdt to the module, receives RPO minus fee.
		if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, taker, types.ModuleName, sdk.NewCoins(sdk.NewCoin(params.UsdtDenom, usdt))); err != nil {
			return nil, types.ErrInsufficientFunds
		}
		if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, maker, sdk.NewCoins(sdk.NewCoin(params.UsdtDenom, usdt))); err != nil {
			return nil, err
		}
		if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, taker, sdk.NewCoins(sdk.NewCoin(params.RpoDenom, amount.Sub(fee)))); err != nil {
			return nil, err
		}
	} else {
		// Taker sells RPO: delivers RPO to the module, receives usdt.
		if err := ms.bankKeeper.SendCoinsFromAccountToModule(ctx, taker, types.ModuleName, sdk.NewCoins(sdk.NewCoin(params.RpoDenom, amount))); err != nil {
			return nil, types.ErrInsufficientFunds
		}
		if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, maker, sdk.NewCoins(sdk.NewCoin(params.RpoDenom, amount.Sub(fee)))); err != nil {
			return nil, err
		}
		if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, taker, sdk.NewCoins(sdk.NewCoin(params.UsdtDenom, usdt))); err != nil {
			return nil, err
		}
	}

	if err := ms.addTotalFees(ctx, fee); err != nil {
		return nil, err
	}
	offer.Status = types.StatusFilled
	if err := ms.SetOffer(ctx, offer); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"accept_offer",
		sdk.NewAttribute("offer_id", strconv.FormatUint(msg.OfferId, 10)),
		sdk.NewAttribute("maker", offer.Maker),
		sdk.NewAttribute("taker", msg.Taker),
		sdk.NewAttribute("side", offer.Side),
		sdk.NewAttribute("rpo_amount_urpo", amount.String()),
		sdk.NewAttribute("usdt_amount_uusdt", usdt.String()),
		sdk.NewAttribute("fee_urpo", fee.String()),
	))

	return &types.MsgAcceptOfferResponse{
		RpoAmountUrpo:   amount.String(),
		UsdtAmountUusdt: usdt.String(),
		FeeUrpo:         fee.String(),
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
