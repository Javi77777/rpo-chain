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

// Default rates in urpo per day (1 RPO = 1_000_000 urpo).
// Per 10-day contract: Free 67, H1 117, H5 600, Junior 500, Mini 886,
// Lite 1686, Pro 2786, Max 3429 RPO  =>  per day / 10.
func DefaultRates() []*TierAmount {
	return []*TierAmount{
		{Tier: "free", Amount: "6700000"},
		{Tier: "h1", Amount: "11700000"},
		{Tier: "h5", Amount: "60000000"},
		{Tier: "junior", Amount: "50000000"},
		{Tier: "mini", Amount: "88600000"},
		{Tier: "lite", Amount: "168600000"},
		{Tier: "pro", Amount: "278600000"},
		{Tier: "max", Amount: "342900000"},
	}
}

// Default rent in urpo per 10-day contract, priced at $0.0007/RPO.
// Junior $0.25 -> 357.14 RPO, Mini $0.42 -> 600, Lite $0.78 -> 1114.29,
// Pro $1.25 -> 1785.71, Max $1.50 -> 2142.86 (floored to whole urpo).
// Free / H1 / H5 are rent 0: H1/H5 are holder tiers, activated by the
// holder oracle via ActivateFreeRig (never rented directly).
func DefaultRent() []*TierAmount {
	return []*TierAmount{
		{Tier: "free", Amount: "0"},
		{Tier: "h1", Amount: "0"},
		{Tier: "h5", Amount: "0"},
		{Tier: "junior", Amount: "357142857"},
		{Tier: "mini", Amount: "600000000"},
		{Tier: "lite", Amount: "1114285714"},
		{Tier: "pro", Amount: "1785714285"},
		{Tier: "max", Amount: "2142857142"},
	}
}

// DefaultContractDurationSeconds is 10 days.
const DefaultContractDurationSeconds = 10 * 24 * 3600

// DefaultParams returns the default mining module params.
func DefaultParams() Params {
	return Params{
		RatesUrpoPerDay:        DefaultRates(),
		ContractDurationSeconds: DefaultContractDurationSeconds,
		RentUrpo:               DefaultRent(),
		Operator:               "",
		Authority:              "",
	}
}

// Validate validates the params.
func (p Params) Validate() error {
	if p.ContractDurationSeconds == 0 {
		return fmt.Errorf("contract duration must be > 0")
	}
	seenRate := map[string]bool{}
	for _, r := range p.RatesUrpoPerDay {
		if !IsValidTier(r.Tier) {
			return fmt.Errorf("invalid rate tier %q", r.Tier)
		}
		if seenRate[r.Tier] {
			return fmt.Errorf("duplicate rate tier %q", r.Tier)
		}
		seenRate[r.Tier] = true
		if _, ok := math.NewIntFromString(r.Amount); !ok {
			return fmt.Errorf("invalid rate amount for tier %q", r.Tier)
		}
	}
	seenRent := map[string]bool{}
	for _, r := range p.RentUrpo {
		if !IsValidTier(r.Tier) {
			return fmt.Errorf("invalid rent tier %q", r.Tier)
		}
		if seenRent[r.Tier] {
			return fmt.Errorf("duplicate rent tier %q", r.Tier)
		}
		seenRent[r.Tier] = true
		if _, ok := math.NewIntFromString(r.Amount); !ok {
			return fmt.Errorf("invalid rent amount for tier %q", r.Tier)
		}
	}
	if p.Operator != "" {
		if err := ValidateBech32(p.Operator); err != nil {
			return fmt.Errorf("invalid operator address: %w", err)
		}
	}
	if p.Authority != "" {
		if err := ValidateBech32(p.Authority); err != nil {
			return fmt.Errorf("invalid authority address: %w", err)
		}
	}
	return nil
}

// RateFor returns the urpo/day rate for a tier, or false if unknown.
func (p Params) RateFor(tier string) (math.Int, bool) {
	for _, r := range p.RatesUrpoPerDay {
		if r.Tier == tier {
			amt, ok := math.NewIntFromString(r.Amount)
			if !ok {
				return math.Int{}, false
			}
			return amt, true
		}
	}
	return math.Int{}, false
}

// RentFor returns the urpo rent for a 10-day contract of a tier.
func (p Params) RentFor(tier string) (math.Int, bool) {
	for _, r := range p.RentUrpo {
		if r.Tier == tier {
			amt, ok := math.NewIntFromString(r.Amount)
			if !ok {
				return math.Int{}, false
			}
			return amt, true
		}
	}
	return math.Int{}, false
}

// AccruedUrpo computes the accrued reward (urpo) for a rental between
// fromUnix and toUnix (both unix seconds), capped at the rental end time.
// Accrual is linear per second: rate_per_day * seconds / 86400.
func AccruedUrpo(rateUrpoPerDay math.Int, fromUnix, toUnix, endUnix int64) math.Int {
	if toUnix <= fromUnix {
		return math.ZeroInt()
	}
	if toUnix > endUnix {
		toUnix = endUnix
	}
	if fromUnix >= endUnix {
		return math.ZeroInt()
	}
	seconds := toUnix - fromUnix
	return rateUrpoPerDay.MulRaw(seconds).QuoRaw(86400)
}
