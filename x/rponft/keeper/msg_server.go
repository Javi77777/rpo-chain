package keeper

import (
	"context"
	"strconv"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/rponft/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns an implementation of the rponft MsgServer.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

// MintPlot mints a Plot NFT for the signer, charging the plot price in urpo.
// The 3% fee is INCLUDED in the price (fee + net = price, never on top).
func (ms msgServer) MintPlot(ctx context.Context, msg *types.MsgMintPlot) (*types.MsgMintPlotResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	price, ok := params.PriceForVariant(msg.Kind)
	if !ok {
		return nil, types.ErrInvalidVariant
	}
	fee, net := params.SplitFee(price)

	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}
	if err := ms.ChargePrice(ctx, creator, price, fee, net); err != nil {
		return nil, err
	}

	classID := types.PlotClassID(msg.Kind)
	meta, err := ms.MintToken(ctx, creator, classID, msg.Kind, price, fee, net, true, types.OriginPurchase, "")
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"mint_plot",
		sdk.NewAttribute("creator", msg.Creator),
		sdk.NewAttribute("class_id", classID),
		sdk.NewAttribute("token_id", meta.TokenId),
		sdk.NewAttribute("kind", msg.Kind),
		sdk.NewAttribute("price_urpo", price.String()),
		sdk.NewAttribute("fee_urpo", fee.String()),
		sdk.NewAttribute("net_urpo", net.String()),
	))

	return &types.MsgMintPlotResponse{
		ClassId:   classID,
		TokenId:   meta.TokenId,
		PriceUrpo: price.String(),
		FeeUrpo:   fee.String(),
		NetUrpo:   net.String(),
	}, nil
}

// MintLand mints a Land NFT for the signer, charging the land price in urpo.
// The 3% fee is INCLUDED in the price (fee + net = price, never on top).
func (ms msgServer) MintLand(ctx context.Context, msg *types.MsgMintLand) (*types.MsgMintLandResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	price, ok := params.PriceForVariant(msg.Tier)
	if !ok {
		return nil, types.ErrInvalidVariant
	}
	fee, net := params.SplitFee(price)

	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}
	if err := ms.ChargePrice(ctx, creator, price, fee, net); err != nil {
		return nil, err
	}

	classID := types.LandClassID(msg.Tier)
	meta, err := ms.MintToken(ctx, creator, classID, msg.Tier, price, fee, net, true, types.OriginPurchase, "")
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"mint_land",
		sdk.NewAttribute("creator", msg.Creator),
		sdk.NewAttribute("class_id", classID),
		sdk.NewAttribute("token_id", meta.TokenId),
		sdk.NewAttribute("tier", msg.Tier),
		sdk.NewAttribute("price_urpo", price.String()),
		sdk.NewAttribute("fee_urpo", fee.String()),
		sdk.NewAttribute("net_urpo", net.String()),
	))

	return &types.MsgMintLandResponse{
		ClassId:   classID,
		TokenId:   meta.TokenId,
		PriceUrpo: price.String(),
		FeeUrpo:   fee.String(),
		NetUrpo:   net.String(),
	}, nil
}

// RetroactiveMint mints an NFT to a recipient WITHOUT payment, for a plot or
// land bought before this module existed (including the team armada).
// Only the retro_minter (params, or the bootstrap operator from the module
// config) or the gov authority may call it.
func (ms msgServer) RetroactiveMint(ctx context.Context, msg *types.MsgRetroactiveMint) (*types.MsgRetroactiveMintResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	allowed, err := ms.IsRetroMinter(ctx, msg.Authority)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, types.ErrUnauthorized
	}
	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	// Record the current list price as reference; nothing is charged.
	price, ok := params.PriceForClass(msg.ClassId)
	if !ok {
		return nil, types.ErrInvalidClass
	}
	fee, net := params.SplitFee(price)

	recipient, err := sdk.AccAddressFromBech32(msg.Recipient)
	if err != nil {
		return nil, err
	}
	variant, _ := types.VariantOfClass(msg.ClassId)
	meta, err := ms.MintToken(ctx, recipient, msg.ClassId, variant, price, fee, net, false, types.OriginRetroactive, msg.Ref)
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"retroactive_mint",
		sdk.NewAttribute("authority", msg.Authority),
		sdk.NewAttribute("recipient", msg.Recipient),
		sdk.NewAttribute("class_id", msg.ClassId),
		sdk.NewAttribute("token_id", meta.TokenId),
		sdk.NewAttribute("ref", msg.Ref),
	))

	return &types.MsgRetroactiveMintResponse{
		ClassId: msg.ClassId,
		TokenId: meta.TokenId,
	}, nil
}

// RetroactiveMintBatch mints up to MaxRetroBatch retroactive NFTs in one tx.
func (ms msgServer) RetroactiveMintBatch(ctx context.Context, msg *types.MsgRetroactiveMintBatch) (*types.MsgRetroactiveMintBatchResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	allowed, err := ms.IsRetroMinter(ctx, msg.Authority)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, types.ErrUnauthorized
	}
	params, err := ms.GetParams(ctx)
	if err != nil {
		return nil, err
	}

	tokenIDs := make([]string, 0, len(msg.Mints))
	for _, m := range msg.Mints {
		price, ok := params.PriceForClass(m.ClassId)
		if !ok {
			return nil, types.ErrInvalidClass
		}
		fee, net := params.SplitFee(price)
		recipient, err := sdk.AccAddressFromBech32(m.Recipient)
		if err != nil {
			return nil, err
		}
		variant, _ := types.VariantOfClass(m.ClassId)
		meta, err := ms.MintToken(ctx, recipient, m.ClassId, variant, price, fee, net, false, types.OriginRetroactive, m.Ref)
		if err != nil {
			return nil, err
		}
		tokenIDs = append(tokenIDs, m.ClassId+":"+meta.TokenId)
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"retroactive_mint_batch",
		sdk.NewAttribute("authority", msg.Authority),
		sdk.NewAttribute("count", strconv.Itoa(len(msg.Mints))),
	))

	return &types.MsgRetroactiveMintBatchResponse{TokenIds: tokenIDs}, nil
}

// Transfer moves an NFT to another address. Only the current owner may
// call it. (The standard x/nft MsgSend also works — same ledger.)
func (ms msgServer) Transfer(ctx context.Context, msg *types.MsgTransfer) (*types.MsgTransferResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}
	receiver, err := sdk.AccAddressFromBech32(msg.Receiver)
	if err != nil {
		return nil, err
	}
	owner := ms.nftKeeper.GetOwner(ctx, msg.ClassId, msg.TokenId)
	if owner.Empty() {
		return nil, types.ErrTokenNotFound
	}
	if !owner.Equals(creator) {
		return nil, types.ErrNotOwner
	}
	if err := ms.nftKeeper.Transfer(ctx, msg.ClassId, msg.TokenId, receiver); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"transfer_nft",
		sdk.NewAttribute("creator", msg.Creator),
		sdk.NewAttribute("class_id", msg.ClassId),
		sdk.NewAttribute("token_id", msg.TokenId),
		sdk.NewAttribute("receiver", msg.Receiver),
	))

	return &types.MsgTransferResponse{}, nil
}

// Withdraw moves urpo out of the module account (team revenue/fees).
// Only the gov authority may call it.
func (ms msgServer) Withdraw(ctx context.Context, msg *types.MsgWithdraw) (*types.MsgWithdrawResponse, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	if msg.Authority != ms.authority {
		return nil, types.ErrUnauthorized
	}
	amount, ok := math.NewIntFromString(msg.AmountUrpo)
	if !ok || !amount.IsPositive() {
		return nil, types.ErrInvalidAmount
	}
	to, err := sdk.AccAddressFromBech32(msg.To)
	if err != nil {
		return nil, err
	}
	balance := ms.ModuleBalance(ctx)
	if balance.Amount.LT(amount) {
		return nil, types.ErrInsufficientFunds
	}
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, amount))
	if err := ms.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, to, coins); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"withdraw",
		sdk.NewAttribute("authority", msg.Authority),
		sdk.NewAttribute("to", msg.To),
		sdk.NewAttribute("amount_urpo", amount.String()),
	))

	return &types.MsgWithdrawResponse{}, nil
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
