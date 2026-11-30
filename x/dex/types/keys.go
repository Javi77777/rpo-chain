package types

const (
	// ModuleName defines the dex module name.
	ModuleName = "dex"

	// StoreKey defines the primary module store key.
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key.
	RouterKey = ModuleName

	// QuerierRoute defines the module's query routing key.
	QuerierRoute = ModuleName

	// MemStoreKey defines the in-memory store key.
	MemStoreKey = "mem_dex"

	// RpoDenom is the RPO base denom (1 RPO = 1_000_000 urpo).
	RpoDenom = "urpo"

	// UsdtDenom is the DEFAULT mock USDT denom on testnet (1 mock USDT = 1_000_000 uusdt).
	// TESTNET PLACEHOLDER ONLY: mock USDT, NOT real USDT. The counterpart
	// denom is a module parameter (params.usdt_denom) and is swapped to the
	// Injective IBC USDT denom (ibc/...) once the Injective bridge lands;
	// at mainnet it becomes real IBC USDT from Noble mainnet.
	UsdtDenom = "uusdt"

	// LpDenom is the liquidity-provider share denom.
	LpDenom = "dexlp"

	// UrpoPerRpo is the number of urpo in 1 RPO.
	UrpoPerRpo = 1_000_000

	// UusdtPerUsdt is the number of uusdt in 1 mock USDT.
	UusdtPerUsdt = 1_000_000

	// ReferenceRateUrpoPerUusdt is the reference rate: 1 USDT = 400 RPO,
	// i.e. 1 uusdt = 400 urpo. Used for the initial pool seed ratio.
	ReferenceRateUrpoPerUusdt = 400
)
