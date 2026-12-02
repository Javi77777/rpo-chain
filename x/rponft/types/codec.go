package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers the rponft module types on the amino codec.
func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgMintPlot{}, "rpochain/rponft/MsgMintPlot", nil)
	cdc.RegisterConcrete(&MsgMintLand{}, "rpochain/rponft/MsgMintLand", nil)
	cdc.RegisterConcrete(&MsgRetroactiveMint{}, "rpochain/rponft/MsgRetroactiveMint", nil)
	cdc.RegisterConcrete(&MsgRetroactiveMintBatch{}, "rpochain/rponft/MsgRetroactiveMintBatch", nil)
	cdc.RegisterConcrete(&MsgTransfer{}, "rpochain/rponft/MsgTransfer", nil)
	cdc.RegisterConcrete(&MsgWithdraw{}, "rpochain/rponft/MsgWithdraw", nil)
	cdc.RegisterConcrete(&MsgUpdateParams{}, "rpochain/rponft/MsgUpdateParams", nil)
}

// RegisterInterfaces registers the rponft module types in the interface registry.
func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgMintPlot{},
		&MsgMintLand{},
		&MsgRetroactiveMint{},
		&MsgRetroactiveMintBatch{},
		&MsgTransfer{},
		&MsgWithdraw{},
		&MsgUpdateParams{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgMintPlot) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Creator); err != nil {
		return err
	}
	if !IsPlotKind(msg.Kind) {
		return ErrInvalidVariant
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgMintPlot) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgMintLand) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Creator); err != nil {
		return err
	}
	if !IsLandTier(msg.Tier) {
		return ErrInvalidVariant
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgMintLand) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgRetroactiveMint) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Authority); err != nil {
		return err
	}
	if _, err := sdk.AccAddressFromBech32(msg.Recipient); err != nil {
		return err
	}
	if !IsKnownClass(msg.ClassId) {
		return ErrInvalidClass
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgRetroactiveMint) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Authority)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgRetroactiveMintBatch) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Authority); err != nil {
		return err
	}
	if len(msg.Mints) == 0 || len(msg.Mints) > MaxRetroBatch {
		return ErrBatchTooLarge
	}
	for _, m := range msg.Mints {
		if _, err := sdk.AccAddressFromBech32(m.Recipient); err != nil {
			return err
		}
		if !IsKnownClass(m.ClassId) {
			return ErrInvalidClass
		}
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgRetroactiveMintBatch) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Authority)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgTransfer) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Creator); err != nil {
		return err
	}
	if _, err := sdk.AccAddressFromBech32(msg.Receiver); err != nil {
		return err
	}
	if !IsKnownClass(msg.ClassId) {
		return ErrInvalidClass
	}
	if msg.TokenId == "" {
		return ErrTokenNotFound
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgTransfer) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgWithdraw) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Authority); err != nil {
		return err
	}
	if _, err := sdk.AccAddressFromBech32(msg.To); err != nil {
		return err
	}
	if msg.AmountUrpo == "" {
		return ErrInvalidAmount
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgWithdraw) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Authority)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgUpdateParams) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Authority); err != nil {
		return err
	}
	return msg.Params.Validate()
}

// GetSigners implements sdk.Msg.
func (msg *MsgUpdateParams) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Authority)
	return []sdk.AccAddress{addr}
}
