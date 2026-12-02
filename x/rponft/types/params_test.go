package types_test

import (
	"testing"

	"cosmossdk.io/math"

	"github.com/Javi77777/rpo-chain/x/rponft/types"
)

func TestDefaultParams(t *testing.T) {
	p := types.DefaultParams()
	if err := p.Validate(); err != nil {
		t.Fatalf("DefaultParams should validate: %v", err)
	}
	if p.FeeBps != 300 {
		t.Fatalf("expected fee 300 bps, got %d", p.FeeBps)
	}
	if p.BaseUri != "" {
		t.Fatalf("expected empty default base_uri, got %q", p.BaseUri)
	}
	if len(p.PlotPrices) != 3 {
		t.Fatalf("expected 3 plot prices, got %d", len(p.PlotPrices))
	}
	if len(p.LandPrices) != 5 {
		t.Fatalf("expected 5 land prices, got %d", len(p.LandPrices))
	}
}

// TestTokenURI enforces the metadata URI scheme (decision 4, 2 Des):
// base_uri + <class-id>-<token-id> + ".json"; empty when no base_uri.
func TestTokenURI(t *testing.T) {
	p := types.DefaultParams()
	if got := p.TokenURI("plot-crop", "1"); got != "" {
		t.Fatalf("empty base_uri should give empty URI, got %q", got)
	}
	p.BaseUri = "https://javi77777.github.io/rpo-mining/nft/"
	cases := map[string]string{
		"plot-crop/1":      "https://javi77777.github.io/rpo-mining/nft/plot-crop-1.json",
		"plot-livestock/1": "https://javi77777.github.io/rpo-mining/nft/plot-livestock-1.json",
		"plot-metal/1":     "https://javi77777.github.io/rpo-mining/nft/plot-metal-1.json",
		"land-small/1":     "https://javi77777.github.io/rpo-mining/nft/land-small-1.json",
		"land-medium/2":    "https://javi77777.github.io/rpo-mining/nft/land-medium-2.json",
		"land-large/3":     "https://javi77777.github.io/rpo-mining/nft/land-large-3.json",
		"land-prime/4":     "https://javi77777.github.io/rpo-mining/nft/land-prime-4.json",
		"land-district/5":  "https://javi77777.github.io/rpo-mining/nft/land-district-5.json",
	}
	for key, want := range cases {
		var classID, tokenID string
		for i := 0; i < len(key); i++ {
			if key[i] == '/' {
				classID, tokenID = key[:i], key[i+1:]
			}
		}
		if got := p.TokenURI(classID, tokenID); got != want {
			t.Fatalf("TokenURI(%q, %q) = %q, want %q", classID, tokenID, got, want)
		}
	}
	// A missing trailing slash on base_uri must not break the URI.
	p.BaseUri = "https://javi77777.github.io/rpo-mining/nft"
	if got := p.TokenURI("plot-crop", "1"); got != "https://javi77777.github.io/rpo-mining/nft/plot-crop-1.json" {
		t.Fatalf("TokenURI without trailing slash = %q", got)
	}
}

func TestBaseURIValidation(t *testing.T) {
	p := types.DefaultParams()
	for _, good := range []string{
		"",
		"https://javi77777.github.io/rpo-mining/nft/",
		"https://example.com/nft",
		"http://localhost:8080/nft/",
	} {
		p.BaseUri = good
		if err := p.Validate(); err != nil {
			t.Fatalf("base_uri %q should validate: %v", good, err)
		}
	}
	for _, bad := range []string{
		"not a url",
		"ftp://example.com/nft/",
		"/relative/path/",
		"example.com/nft/",
		"https://",
	} {
		p.BaseUri = bad
		if err := p.Validate(); err == nil {
			t.Fatalf("base_uri %q should NOT validate", bad)
		}
	}
}

func TestPriceForVariant(t *testing.T) {
	p := types.DefaultParams()
	cases := map[string]string{
		"crop":      "1000000000",
		"livestock": "1000000000",
		"metal":     "1000000000",
		"small":     "20250000000",
		"medium":    "101250000000",
		"large":     "405000000000",
		"prime":     "2025000000000",
		"district":  "10125000000000",
	}
	for variant, want := range cases {
		got, ok := p.PriceForVariant(variant)
		if !ok {
			t.Fatalf("PriceForVariant(%q) not found", variant)
		}
		if got.String() != want {
			t.Fatalf("PriceForVariant(%q) = %s, want %s", variant, got, want)
		}
	}
	if _, ok := p.PriceForVariant("nope"); ok {
		t.Fatalf("PriceForVariant(unknown) should not be found")
	}
}

// TestFeeSplit enforces the user decision (2 Des): the 3% fee is INCLUDED
// in the price — fee + net must equal the price exactly, never on top.
func TestFeeSplit(t *testing.T) {
	p := types.DefaultParams()
	cases := []struct {
		price string // urpo
		fee   string
		net   string
	}{
		{"1000000000", "30000000", "970000000"},          // plot 1,000 RPO
		{"20250000000", "607500000", "19642500000"},      // small land 20,250 RPO
		{"101250000000", "3037500000", "98212500000"},    // medium 101,250 RPO
		{"405000000000", "12150000000", "392850000000"},  // large 405,000 RPO
		{"2025000000000", "60750000000", "1964250000000"}, // prime 2,025,000 RPO
		{"10125000000000", "303750000000", "9821250000000"}, // district 10,125,000 RPO
	}
	for _, c := range cases {
		price, _ := math.NewIntFromString(c.price)
		fee, net := p.SplitFee(price)
		if fee.String() != c.fee {
			t.Fatalf("SplitFee(%s) fee = %s, want %s", c.price, fee, c.fee)
		}
		if net.String() != c.net {
			t.Fatalf("SplitFee(%s) net = %s, want %s", c.price, net, c.net)
		}
		if !fee.Add(net).Equal(price) {
			t.Fatalf("SplitFee(%s): fee + net != price", c.price)
		}
	}
}

func TestClassIDs(t *testing.T) {
	if types.PlotClassID("crop") != "plot-crop" {
		t.Fatalf("bad plot class id")
	}
	if types.LandClassID("small") != "land-small" {
		t.Fatalf("bad land class id")
	}
	if len(types.AllClassIDs) != 8 {
		t.Fatalf("expected 8 classes, got %d", len(types.AllClassIDs))
	}
	for _, id := range types.AllClassIDs {
		if !types.IsKnownClass(id) {
			t.Fatalf("class %q not known", id)
		}
		if _, ok := types.VariantOfClass(id); !ok {
			t.Fatalf("class %q has no variant", id)
		}
	}
}
