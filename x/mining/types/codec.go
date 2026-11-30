package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers the mining module types on the amino codec.
func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgRentRig{}, "rpochain/mining/MsgRentRig", nil)
	cdc.RegisterConcrete(&MsgClaimRewards{}, "rpochain/mining/MsgClaimRewards", nil)
	cdc.RegisterConcrete(&MsgActivateFreeRig{}, "rpochain/mining/MsgActivateFreeRig", nil)
	cdc.RegisterConcrete(&MsgUpdateParams{}, "rpochain/mining/MsgUpdateParams", nil)
}

// RegisterInterfaces registers the mining module types in the interface registry.
func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgRentRig{},
		&MsgClaimRewards{},
		&MsgActivateFreeRig{},
		&MsgUpdateParams{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgRentRig) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Renter); err != nil {
		return err
	}
	if !IsValidTier(msg.Tier) {
		return ErrInvalidTier
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgRentRig) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Renter)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgClaimRewards) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Renter); err != nil {
		return err
	}
	if !IsValidTier(msg.Tier) {
		return ErrInvalidTier
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgClaimRewards) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Renter)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgActivateFreeRig) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Operator); err != nil {
		return err
	}
	if _, err := sdk.AccAddressFromBech32(msg.Renter); err != nil {
		return err
	}
	if msg.Tier != "free" && msg.Tier != "h1" && msg.Tier != "h5" && msg.Tier != "junior" && msg.Tier != "mini" {
		return ErrFreeTierOnly
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgActivateFreeRig) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Operator)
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
