package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
)

// x/p2p module errors.
var (
	ErrInvalidSide      = errorsmod.Register(ModuleName, 1, "invalid offer side")
	ErrOfferNotFound    = errorsmod.Register(ModuleName, 2, "offer not found")
	ErrOfferNotOpen     = errorsmod.Register(ModuleName, 3, "offer is not open")
	ErrInvalidAmount    = errorsmod.Register(ModuleName, 4, "invalid amount")
	ErrInvalidPrice     = errorsmod.Register(ModuleName, 5, "invalid price")
	ErrUnauthorized     = errorsmod.Register(ModuleName, 6, "unauthorized")
	ErrInsufficientFunds = errorsmod.Register(ModuleName, 7, "insufficient funds")
	ErrInvalidStatus    = errorsmod.Register(ModuleName, 8, "invalid offer status")
)

// Wrapf wraps an error with a formatted message.
func Wrapf(err error, format string, args ...interface{}) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
