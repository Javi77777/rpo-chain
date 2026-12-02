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

// DefaultPlotPrices returns the default plot prices in urpo (1,000 RPO each).
func DefaultPlotPrices() []*VariantPrice {
	out := make([]*VariantPrice, 0, len(PlotKinds))
	for _, kind := range PlotKinds {
		out = append(out, &VariantPrice{Variant: kind, Amount: fmt.Sprintf("%d", PlotPriceUrpo)})
	}
	return out
}

// DefaultLandPrices returns the default land prices in urpo.
func DefaultLandPrices() []*VariantPrice {
	out := make([]*VariantPrice, 0, len(LandTiers))
	for _, tier := range LandTiers {
		out = append(out, &VariantPrice{Variant: tier, Amount: fmt.Sprintf("%d", LandPriceUrpo[tier])})
	}
	return out
}

// DefaultParams returns the default rponft module params.
func DefaultParams() Params {
	return Params{
		PlotPrices:   DefaultPlotPrices(),
		LandPrices:   DefaultLandPrices(),
		FeeBps:       FeeBpsDefault,
		FeeCollector: "",
		RetroMinter:  "",
		Authority:    "",
	}
}

// Validate validates the params.
func (p Params) Validate() error {
	if p.FeeBps > 10000 {
		return fmt.Errorf("fee_bps must be <= 10000, got %d", p.FeeBps)
	}
	seenPlot := map[string]bool{}
	for _, v := range p.PlotPrices {
		if !IsPlotKind(v.Variant) {
			return fmt.Errorf("invalid plot kind %q", v.Variant)
		}
		if seenPlot[v.Variant] {
			return fmt.Errorf("duplicate plot kind %q", v.Variant)
		}
		seenPlot[v.Variant] = true
		amt, ok := math.NewIntFromString(v.Amount)
		if !ok || !amt.IsPositive() {
			return fmt.Errorf("invalid plot price for kind %q", v.Variant)
		}
	}
	if len(p.PlotPrices) != len(PlotKinds) {
		return fmt.Errorf("plot_prices must list all %d kinds", len(PlotKinds))
	}
	seenLand := map[string]bool{}
	for _, v := range p.LandPrices {
		if !IsLandTier(v.Variant) {
			return fmt.Errorf("invalid land tier %q", v.Variant)
		}
		if seenLand[v.Variant] {
			return fmt.Errorf("duplicate land tier %q", v.Variant)
		}
		seenLand[v.Variant] = true
		amt, ok := math.NewIntFromString(v.Amount)
		if !ok || !amt.IsPositive() {
			return fmt.Errorf("invalid land price for tier %q", v.Variant)
		}
	}
	if len(p.LandPrices) != len(LandTiers) {
		return fmt.Errorf("land_prices must list all %d tiers", len(LandTiers))
	}
	if p.FeeCollector != "" {
		if err := ValidateBech32(p.FeeCollector); err != nil {
			return fmt.Errorf("invalid fee_collector address: %w", err)
		}
	}
	if p.RetroMinter != "" {
		if err := ValidateBech32(p.RetroMinter); err != nil {
			return fmt.Errorf("invalid retro_minter address: %w", err)
		}
	}
	if p.Authority != "" {
		if err := ValidateBech32(p.Authority); err != nil {
			return fmt.Errorf("invalid authority address: %w", err)
		}
	}
	return nil
}

// PriceForVariant returns the price in urpo for a plot kind or land tier.
func (p Params) PriceForVariant(variant string) (math.Int, bool) {
	for _, v := range p.PlotPrices {
		if v.Variant == variant {
			amt, ok := math.NewIntFromString(v.Amount)
			if !ok {
				return math.Int{}, false
			}
			return amt, true
		}
	}
	for _, v := range p.LandPrices {
		if v.Variant == variant {
			amt, ok := math.NewIntFromString(v.Amount)
			if !ok {
				return math.Int{}, false
			}
			return amt, true
		}
	}
	return math.Int{}, false
}

// PriceForClass returns the price in urpo for a class id.
func (p Params) PriceForClass(classID string) (math.Int, bool) {
	variant, ok := VariantOfClass(classID)
	if !ok {
		return math.Int{}, false
	}
	return p.PriceForVariant(variant)
}

// SplitFee splits a price into (fee, net) using the params fee_bps.
// The fee is INCLUDED in the price: fee = price * bps / 10000 (floored),
// net = price - fee. Any sub-urpo dust from flooring stays in net.
func (p Params) SplitFee(price math.Int) (fee, net math.Int) {
	fee = price.MulRaw(int64(p.FeeBps)).QuoRaw(10000)
	net = price.Sub(fee)
	return fee, net
}
