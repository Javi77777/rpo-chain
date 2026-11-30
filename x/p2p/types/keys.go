package types

const (
	// ModuleName defines the p2p module name.
	ModuleName = "p2p"

	// StoreKey defines the primary module store key.
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key.
	RouterKey = ModuleName

	// QuerierRoute defines the module's query routing key.
	QuerierRoute = ModuleName

	// MemStoreKey defines the in-memory store key.
	MemStoreKey = "mem_p2p"

	// RpoDenom is the RPO base denom (1 RPO = 1_000_000 urpo).
	RpoDenom = "urpo"

	// UsdtDenom is the DEFAULT mock USDT denom on testnet (1 mock USDT = 1_000_000 uusdt).
	// TESTNET PLACEHOLDER ONLY: mock USDT, NOT real USDT. The counterpart
	// denom is a module parameter (params.usdt_denom) and is swapped to the
	// Injective IBC USDT denom (ibc/...) once the Injective bridge lands;
	// at mainnet it becomes real IBC USDT from Noble mainnet.
	UsdtDenom = "uusdt"

	// UrpoPerRpo is the number of urpo in 1 RPO.
	UrpoPerRpo = 1_000_000

	// UusdtPerUsdt is the number of uusdt in 1 mock USDT.
	UusdtPerUsdt = 1_000_000

	// SideBuy is a buy offer (maker buys RPO with mock USDT).
	SideBuy = "buy"

	// SideSell is a sell offer (maker sells RPO for mock USDT).
	SideSell = "sell"

	// StatusOpen is an open (unfilled) offer.
	StatusOpen = "open"

	// StatusFilled is a filled offer.
	StatusFilled = "filled"

	// StatusCancelled is a cancelled offer.
	StatusCancelled = "cancelled"
)

// IsValidSide reports whether s is a known offer side.
func IsValidSide(s string) bool {
	return s == SideBuy || s == SideSell
}

// IsValidStatus reports whether s is a known offer status.
func IsValidStatus(s string) bool {
	return s == StatusOpen || s == StatusFilled || s == StatusCancelled
}
