package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers the p2p module types on the amino codec.
func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgCreateOffer{}, "rpochain/p2p/MsgCreateOffer", nil)
	cdc.RegisterConcrete(&MsgCancelOffer{}, "rpochain/p2p/MsgCancelOffer", nil)
	cdc.RegisterConcrete(&MsgAcceptOffer{}, "rpochain/p2p/MsgAcceptOffer", nil)
	cdc.RegisterConcrete(&MsgUpdateParams{}, "rpochain/p2p/MsgUpdateParams", nil)
}

// RegisterInterfaces registers the p2p module types in the interface registry.
func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgCreateOffer{},
		&MsgCancelOffer{},
		&MsgAcceptOffer{},
		&MsgUpdateParams{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgCreateOffer) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Maker); err != nil {
		return err
	}
	if !IsValidSide(msg.Side) {
		return ErrInvalidSide
	}
	if _, ok := parseNonNegativeInt(msg.Price); !ok {
		return ErrInvalidPrice
	}
	if _, ok := parseNonNegativeInt(msg.AmountUrpo); !ok {
		return ErrInvalidAmount
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgCreateOffer) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Maker)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgCancelOffer) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Maker); err != nil {
		return err
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgCancelOffer) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Maker)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgAcceptOffer) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Taker); err != nil {
		return err
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgAcceptOffer) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Taker)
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
