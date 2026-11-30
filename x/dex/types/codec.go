package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterLegacyAminoCodec registers the dex module types on the amino codec.
func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgSwap{}, "rpochain/dex/MsgSwap", nil)
	cdc.RegisterConcrete(&MsgAddLiquidity{}, "rpochain/dex/MsgAddLiquidity", nil)
	cdc.RegisterConcrete(&MsgRemoveLiquidity{}, "rpochain/dex/MsgRemoveLiquidity", nil)
	cdc.RegisterConcrete(&MsgUpdateParams{}, "rpochain/dex/MsgUpdateParams", nil)
}

// RegisterInterfaces registers the dex module types in the interface registry.
func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgSwap{},
		&MsgAddLiquidity{},
		&MsgRemoveLiquidity{},
		&MsgUpdateParams{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgSwap) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Sender); err != nil {
		return err
	}
	// Denom pair is validated against the module params (usdt_denom is
	// configurable — mock USDT on testnet, Injective IBC USDT at mainnet)
	// in the keeper; here we only check the denoms are present and differ.
	if msg.InDenom == "" || msg.OutDenom == "" {
		return ErrInvalidDenom
	}
	if msg.InDenom == msg.OutDenom {
		return ErrInvalidDenom
	}
	if _, ok := parseNonNegativeInt(msg.InAmount); !ok {
		return ErrInvalidAmount
	}
	if _, ok := parseNonNegativeInt(msg.MinOutAmount); !ok {
		return ErrInvalidAmount
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgSwap) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Sender)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgAddLiquidity) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Provider); err != nil {
		return err
	}
	if _, ok := parseNonNegativeInt(msg.UrpoAmount); !ok {
		return ErrInvalidAmount
	}
	if _, ok := parseNonNegativeInt(msg.UusdtAmount); !ok {
		return ErrInvalidAmount
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgAddLiquidity) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Provider)
	return []sdk.AccAddress{addr}
}

// ValidateBasic implements sdk.Msg.
func (msg *MsgRemoveLiquidity) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Provider); err != nil {
		return err
	}
	if _, ok := parseNonNegativeInt(msg.Shares); !ok {
		return ErrInvalidAmount
	}
	return nil
}

// GetSigners implements sdk.Msg.
func (msg *MsgRemoveLiquidity) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(msg.Provider)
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
