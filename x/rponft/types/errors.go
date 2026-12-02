package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
)

// x/rponft module errors.
var (
	ErrInvalidVariant    = errorsmod.Register(ModuleName, 1, "invalid plot kind or land tier")
	ErrInvalidClass      = errorsmod.Register(ModuleName, 2, "unknown NFT class")
	ErrTokenNotFound     = errorsmod.Register(ModuleName, 3, "token not found")
	ErrUnauthorized      = errorsmod.Register(ModuleName, 4, "unauthorized")
	ErrInvalidAmount     = errorsmod.Register(ModuleName, 5, "invalid amount")
	ErrNotOwner          = errorsmod.Register(ModuleName, 6, "signer is not the token owner")
	ErrBatchTooLarge     = errorsmod.Register(ModuleName, 7, "retroactive batch too large")
	ErrInsufficientFunds = errorsmod.Register(ModuleName, 8, "insufficient funds")
	ErrInvalidOrigin     = errorsmod.Register(ModuleName, 9, "invalid token origin")
)

// Wrapf wraps an error with a formatted message.
func Wrapf(err error, format string, args ...interface{}) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
