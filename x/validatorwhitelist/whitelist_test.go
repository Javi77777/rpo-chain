package validatorwhitelist

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// TestIsWhitelisted verifies the hardcoded allowlist contents: exactly the
// single decided operator is allowed, everything else is not.
func TestIsWhitelisted(t *testing.T) {
	// The single allowlisted operator (validator1 of the rebuilt chain).
	allowed := []string{
		"rpovaloper18gvumhr5094sqxp2506z9s87c0vhcyk6ds3wqd", // validator1 (rebuilt chain)
	}
	if len(AllowedValidators) != 1 {
		t.Fatalf("allowlist must have exactly 1 address, got %d", len(AllowedValidators))
	}
	for _, addr := range allowed {
		if !IsWhitelisted(addr) {
			t.Errorf("expected %s to be whitelisted", addr)
		}
	}

	// The 10 operators of the previous chain must NOT be whitelisted
	// (old chain retired with the rebuild).
	oldChain := []string{
		"rpovaloper1sqm5jt649taj49yfrymua2f8ag3dtajeazwfua", // old validator1
		"rpovaloper15wxw65s8wnjz6a7n65ral8jq2ewf5nd2tztt5e", // old v2
		"rpovaloper1fquf9uav3lc5395yu0dlfw5m7l6779hfjs2awd", // old v3
		"rpovaloper135m6sltf6tlpqghrhnc4z0m7mqaxrrcwmuw7dq", // old v4
		"rpovaloper16gtgluzn053a0laztrc6dytwq8kvvmrchrvye4", // old v5
		"rpovaloper1zszxrk3y0tvdcagy4ks8dqzg0557yz3300lxxp", // old v6
		"rpovaloper1k6g38tnh37a668m6whyj90070cs5g640mgkcpl", // old v7
		"rpovaloper1kf78ng5n245qs3y3knza0mml46gvsk6nav5a0g", // old v8
		"rpovaloper1e7fj578ftxaz87aq0p9wzwfusdjstu5r53um5a", // old v9
		"rpovaloper1p0kx27rzzpfthp9mx6nlu6feequhnwn5qhzhur", // old v10
	}
	for _, addr := range oldChain {
		if IsWhitelisted(addr) {
			t.Errorf("old-chain operator %s must NOT be whitelisted", addr)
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
