package types

const (
	// ModuleName defines the mining module name.
	ModuleName = "mining"

	// StoreKey defines the primary module store key.
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key.
	RouterKey = ModuleName

	// QuerierRoute defines the module's query routing key.
	QuerierRoute = ModuleName

	// MemStoreKey defines the in-memory store key.
	MemStoreKey = "mem_mining"

	// Denom is the base coin denom (1 RPO = 1_000_000 urpo).
	Denom = "urpo"
)

// Tiers in order: free tap rig, holder rigs (h1/h5), paid rentals.
var Tiers = []string{"free", "h1", "h5", "junior", "mini", "lite", "pro", "max"}

// IsValidTier reports whether t is a known rig tier.
func IsValidTier(t string) bool {
	for _, tier := range Tiers {
		if t == tier {
			return true
		}
	}
	return false
}

// RentalKey returns the store key for one rental: renter + "/" + tier.
func RentalKey(renter, tier string) []byte {
	return []byte(renter + "/" + tier)
}

// RentalPrefix returns the store key prefix for one renter's rentals.
func RentalPrefix(renter string) []byte {
	return []byte(renter + "/")
}
