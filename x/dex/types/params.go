package types

import (
	"fmt"
	"math/big"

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

// DefaultFeeBps is the default swap fee: 30 bps = 0.3%.
const DefaultFeeBps = 30

// DefaultMaxSlippageBps is the default max slippage: 50 bps = 0.5%.
const DefaultMaxSlippageBps = 50

// DefaultParams returns the default dex module params.
func DefaultParams() Params {
	return Params{
		FeeBps:         DefaultFeeBps,
		MaxSlippageBps: DefaultMaxSlippageBps,
		RpoDenom:       RpoDenom,
		UsdtDenom:      UsdtDenom,
		LpDenom:        LpDenom,
		Authority:      "",
	}
}

// Validate validates the params.
func (p Params) Validate() error {
	if p.FeeBps > 10000 {
		return fmt.Errorf("fee_bps must be <= 10000")
	}
	if p.MaxSlippageBps > 10000 {
		return fmt.Errorf("max_slippage_bps must be <= 10000")
	}
	if p.RpoDenom == "" {
		return fmt.Errorf("rpo_denom must not be empty")
	}
	if p.UsdtDenom == "" {
		return fmt.Errorf("usdt_denom must not be empty")
	}
	if p.LpDenom == "" {
		return fmt.Errorf("lp_denom must not be empty")
	}
	if p.RpoDenom == p.UsdtDenom || p.RpoDenom == p.LpDenom || p.UsdtDenom == p.LpDenom {
		return fmt.Errorf("denoms must differ")
	}
	if p.Authority != "" {
		if err := ValidateBech32(p.Authority); err != nil {
			return fmt.Errorf("invalid authority address: %w", err)
		}
	}
	return nil
}

// FeeFor computes the swap fee (in urpo) for a given amount.
func (p Params) FeeFor(amount math.Int) math.Int {
	return amount.MulRaw(int64(p.FeeBps)).QuoRaw(10000)
}

// CalcOut computes the constant-product AMM output: out = reserveOut * in / (reserveIn + in).
// Returns zero if any input is zero or negative.
func CalcOut(amountIn, reserveIn, reserveOut math.Int) math.Int {
	if amountIn.IsZero() || amountIn.IsNegative() {
		return math.ZeroInt()
	}
	if reserveIn.IsZero() || reserveIn.IsNegative() || reserveOut.IsZero() || reserveOut.IsNegative() {
		return math.ZeroInt()
	}
	return reserveOut.Mul(amountIn).Quo(reserveIn.Add(amountIn))
}

// IntSqrt returns the integer square root (floor) of n using Newton's method.
func IntSqrt(n math.Int) math.Int {
	if n.IsZero() || n.IsNegative() {
		return math.ZeroInt()
	}
	if n.Equal(math.NewInt(1)) {
		return math.NewInt(1)
	}
	// Initial guess: 2^ceil(bitlen/2).
	bits := n.BigInt().BitLen()
	x := math.NewIntFromBigInt(new(big.Int).Lsh(big.NewInt(1), uint((bits+1)/2)))
	for {
		// y = (x + n/x) / 2
		y := x.Add(n.Quo(x)).QuoRaw(2)
		if y.GTE(x) {
			return x
		}
		x = y
	}
}

// DefaultPool returns an empty pool.
func DefaultPool() Pool {
	return Pool{
		ReserveUrpo:   "0",
		ReserveUusdt:  "0",
		TotalShares:   "0",
		TotalFeesUrpo: "0",
	}
}
