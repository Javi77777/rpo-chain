package types

import (
	"fmt"

	errorsmod "cosmossdk.io/errors"
)

// x/mining module errors.
var (
	ErrInvalidTier      = errorsmod.Register(ModuleName, 1, "invalid rig tier")
	ErrRentalExists     = errorsmod.Register(ModuleName, 2, "rental already exists for this tier")
	ErrRentalNotFound   = errorsmod.Register(ModuleName, 3, "rental not found")
	ErrRentalExpired    = errorsmod.Register(ModuleName, 4, "rental contract has expired")
	ErrInsufficientPool = errorsmod.Register(ModuleName, 5, "mining pool has insufficient funds")
	ErrUnauthorized     = errorsmod.Register(ModuleName, 6, "unauthorized")
	ErrInvalidAmount    = errorsmod.Register(ModuleName, 7, "invalid amount")
	ErrFreeTierOnly     = errorsmod.Register(ModuleName, 8, "free rigs are only available for free, h1, h5, junior and mini tiers")
	ErrNothingToClaim   = errorsmod.Register(ModuleName, 9, "nothing to claim")
	ErrHolderTierOnly   = errorsmod.Register(ModuleName, 10, "holder tiers (h1/h5) must be activated by the operator")
	ErrAlreadyClaimed   = errorsmod.Register(ModuleName, 11, "mining reward window already claimed")
)

// Wrapf wraps an error with a formatted message.
func Wrapf(err error, format string, args ...interface{}) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
