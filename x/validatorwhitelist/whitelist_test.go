package validatorwhitelist

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// TestIsWhitelisted verifies the hardcoded allowlist contents: exactly the
// 10 decided operators are allowed, everything else is not.
func TestIsWhitelisted(t *testing.T) {
	// The 10 allowlisted operators (validator1 + v2..v10).
	allowed := []string{
		"rpovaloper1sqm5jt649taj49yfrymua2f8ag3dtajeazwfua", // validator1 (live)
		"rpovaloper15wxw65s8wnjz6a7n65ral8jq2ewf5nd2tztt5e", // v2
		"rpovaloper1fquf9uav3lc5395yu0dlfw5m7l6779hfjs2awd", // v3
		"rpovaloper135m6sltf6tlpqghrhnc4z0m7mqaxrrcwmuw7dq", // v4
		"rpovaloper16gtgluzn053a0laztrc6dytwq8kvvmrchrvye4", // v5
		"rpovaloper1zszxrk3y0tvdcagy4ks8dqzg0557yz3300lxxp", // v6
		"rpovaloper1k6g38tnh37a668m6whyj90070cs5g640mgkcpl", // v7
		"rpovaloper1kf78ng5n245qs3y3knza0mml46gvsk6nav5a0g", // v8
		"rpovaloper1e7fj578ftxaz87aq0p9wzwfusdjstu5r53um5a", // v9
		"rpovaloper1p0kx27rzzpfthp9mx6nlu6feequhnwn5qhzhur", // v10
	}
	if len(AllowedValidators) != 10 {
		t.Fatalf("allowlist must have exactly 10 addresses, got %d", len(AllowedValidators))
	}
	for _, addr := range allowed {
		if !IsWhitelisted(addr) {
			t.Errorf("expected %s to be whitelisted", addr)
		}
	}

	// The OLD v1 wallet is DELIBERATELY excluded (phrase on Altare server).
	if IsWhitelisted("rpovaloper1hg6cs9h4ej8cepwevas8hcww8fjug7vx9h9v2j") {
		t.Errorf("old v1 operator must NOT be whitelisted")
	}

	// A random outsider operator must not be whitelisted.
	outsider := sdk.ValAddress([]byte("outsider-validator-12"))
	if IsWhitelisted(outsider.String()) {
		t.Errorf("random outsider %s must NOT be whitelisted", outsider.String())
	}

	// Malformed addresses must not be whitelisted.
	for _, bad := range []string{"", "rpo1notanaddress", "rpovaloper1zzzz"} {
		if IsWhitelisted(bad) {
			t.Errorf("malformed address %q must NOT be whitelisted", bad)
		}
	}
}
