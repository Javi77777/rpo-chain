package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
)

// x/dex module errors.
var (
	ErrInvalidDenom       = errorsmod.Register(ModuleName, 1, "invalid denom")
	ErrPoolEmpty          = errorsmod.Register(ModuleName, 2, "pool is empty")
	ErrInvalidAmount      = errorsmod.Register(ModuleName, 3, "invalid amount")
	ErrUnauthorized       = errorsmod.Register(ModuleName, 4, "unauthorized")
	ErrInsufficientFunds  = errorsmod.Register(ModuleName, 5, "insufficient funds")
	ErrSlippageExceeded   = errorsmod.Register(ModuleName, 6, "slippage exceeded: output below minimum")
	ErrInsufficientOutput = errorsmod.Register(ModuleName, 7, "insufficient output amount")
	ErrRatioMismatch      = errorsmod.Register(ModuleName, 8, "liquidity deposit ratio does not match pool ratio")
	ErrInsufficientShares = errorsmod.Register(ModuleName, 9, "insufficient LP shares")
)

// Wrapf wraps an error with a formatted message.
func Wrapf(err error, format string, args ...interface{}) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
