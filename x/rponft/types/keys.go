package types

const (
	// ModuleName defines the rponft module name.
	// NOTE: "nft" is taken by the Cosmos SDK x/nft module (the NFT ledger
	// this module builds on), so this module is named "rponft".
	ModuleName = "rponft"

	// StoreKey defines the primary module store key.
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key.
	RouterKey = ModuleName

	// QuerierRoute defines the module's query routing key.
	QuerierRoute = ModuleName

	// MemStoreKey defines the in-memory store key.
	MemStoreKey = "mem_rponft"

	// Denom is the base coin denom (1 RPO = 1_000_000 urpo).
	Denom = "urpo"

	// FeeBpsDefault is the default fee in basis points (300 = 3%).
	// The fee is INCLUDED in the price (user decision 2 Des 2026).
	FeeBpsDefault = 300

	// MaxRetroBatch is the max number of mints in one retroactive batch.
	MaxRetroBatch = 100

	// OriginPurchase marks NFTs bought on-chain (paid).
	OriginPurchase = "purchase"
	// OriginRetroactive marks NFTs minted for plots/land bought before the
	// module existed (already paid in-game; no on-chain payment).
	OriginRetroactive = "retroactive"
)

// PlotKinds are the farm plot kinds. All cost 1,000 RPO (user decision).
var PlotKinds = []string{"crop", "livestock", "metal"}

// LandTiers are the city land tiers with user-decided RPO prices.
var LandTiers = []string{"small", "medium", "large", "prime", "district"}

// PlotPriceUrpo is the price of any plot kind in urpo (1,000 RPO).
const PlotPriceUrpo = 1_000_000_000

// LandPriceUrpo maps land tier -> price in urpo.
var LandPriceUrpo = map[string]uint64{
	"small":    20_250_000_000,     // 20,250 RPO
	"medium":   101_250_000_000,    // 101,250 RPO
	"large":    405_000_000_000,    // 405,000 RPO
	"prime":    2_025_000_000_000,  // 2,025,000 RPO
	"district": 10_125_000_000_000, // 10,125,000 RPO
}

// PlotClassID returns the x/nft class id for a plot kind, e.g. "plot-crop".
func PlotClassID(kind string) string { return "plot-" + kind }

// LandClassID returns the x/nft class id for a land tier, e.g. "land-small".
func LandClassID(tier string) string { return "land-" + tier }

// AllClassIDs lists every x/nft class this module manages, in order.
var AllClassIDs = []string{
	"plot-crop", "plot-livestock", "plot-metal",
	"land-small", "land-medium", "land-large", "land-prime", "land-district",
}

// ClassMeta holds the x/nft class metadata for one class id.
type ClassMeta struct {
	Name        string
	Symbol      string
	Description string
}

// ClassMetas maps class id -> class metadata.
var ClassMetas = map[string]ClassMeta{
	"plot-crop":      {"REPO Crop Plot", "PLOT-CROP", "A farm crop plot in REPO City. Owns 5 garden beds."},
	"plot-livestock": {"REPO Livestock Plot", "PLOT-LIVESTOCK", "A farm livestock plot in REPO City. Raises animals."},
	"plot-metal":     {"REPO Metal Plot", "PLOT-METAL", "A farm metal plot in REPO City. Holds pickaxes."},
	"land-small":     {"REPO Small Land", "LAND-SMALL", "Small city land in REPO City."},
	"land-medium":    {"REPO Medium Land", "LAND-MEDIUM", "Medium city land in REPO City."},
	"land-large":     {"REPO Large Land", "LAND-LARGE", "Large city land in REPO City."},
	"land-prime":     {"REPO Prime Land", "LAND-PRIME", "Prime city land in REPO City."},
	"land-district":  {"REPO District Land", "LAND-DISTRICT", "District city land in REPO City."},
}

// IsPlotKind reports whether v is a known plot kind.
func IsPlotKind(v string) bool {
	for _, k := range PlotKinds {
		if v == k {
			return true
		}
	}
	return false
}

// IsLandTier reports whether v is a known land tier.
func IsLandTier(v string) bool {
	for _, t := range LandTiers {
		if v == t {
			return true
		}
	}
	return false
}

// IsKnownClass reports whether classID is one of the managed classes.
func IsKnownClass(classID string) bool {
	_, ok := ClassMetas[classID]
	return ok
}

// VariantOfClass returns the variant (plot kind / land tier) for a class id.
func VariantOfClass(classID string) (string, bool) {
	switch {
	case len(classID) > 5 && classID[:5] == "plot-":
		v := classID[5:]
		if IsPlotKind(v) {
			return v, true
		}
	case len(classID) > 5 && classID[:5] == "land-":
		v := classID[5:]
		if IsLandTier(v) {
			return v, true
		}
	}
	return "", false
}

// TokenMetaKey returns the store key for one token meta: classID/tokenID.
func TokenMetaKey(classID, tokenID string) string {
	return classID + "/" + tokenID
}
