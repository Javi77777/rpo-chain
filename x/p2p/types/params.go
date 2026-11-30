package types

import (
	"fmt"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ValidateBech32 reports whether addr is a valid bech32 account address.
func ValidateBech32(addr string) error {
	_, err := sdk.AccAddressFromBech32(addr)
	return err
}

// parseNonNegativeInt parses s as a non-negative integer.
func parseNonNegativeInt(s string) (math.Int, bool) {
	amt, ok := math.NewIntFromString(s)
	if !ok || amt.IsNegative() {
		return math.Int{}, false
	}
	return amt, true
}

// DefaultFeeBps is the default taker fee: 30 bps = 0.3%.
const DefaultFeeBps = 30

// DefaultMinAmountUrpo is the minimum offer size: 1 RPO.
const DefaultMinAmountUrpo = "1000000"

// DefaultParams returns the default p2p module params.
func DefaultParams() Params {
	return Params{
		FeeBps:        DefaultFeeBps,
		RpoDenom:      RpoDenom,
		UsdtDenom:     UsdtDenom,
		MinAmountUrpo: DefaultMinAmountUrpo,
		Authority:     "",
	}
}

// Validate validates the params.
func (p Params) Validate() error {
	if p.FeeBps > 10000 {
		return fmt.Errorf("fee_bps must be <= 10000")
	}
	if p.RpoDenom == "" {
		return fmt.Errorf("rpo_denom must not be empty")
	}
	if p.UsdtDenom == "" {
		return fmt.Errorf("usdt_denom must not be empty")
	}
	if p.RpoDenom == p.UsdtDenom {
		return fmt.Errorf("rpo_denom and usdt_denom must differ")
	}
	if _, ok := parseNonNegativeInt(p.MinAmountUrpo); !ok {
		return fmt.Errorf("invalid min_amount_urpo")
	}
	if p.Authority != "" {
		if err := ValidateBech32(p.Authority); err != nil {
			return fmt.Errorf("invalid authority address: %w", err)
		}
	}
	return nil
}

// FeeFor computes the taker fee (in urpo) for an RPO amount.
func (p Params) FeeFor(amountUrpo math.Int) math.Int {
	return amountUrpo.MulRaw(int64(p.FeeBps)).QuoRaw(10000)
}

// UsdtForRpo computes the mock USDT (uusdt) for an RPO amount (urpo)
// at the given price (uusdt per 1 RPO). Amounts are whole RPO only, so
// the result is exact: uusdt = urpo * price / 1_000_000.
func UsdtForRpo(amountUrpo, price math.Int) math.Int {
	return amountUrpo.Mul(price).QuoRaw(UusdtPerUsdt)
}
