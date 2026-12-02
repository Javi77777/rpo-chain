package types

import "fmt"

// DefaultGenesisState returns the default rponft module genesis state.
// NOTE: tokens must be empty on a fresh chain — plots and land are minted
// after launch (purchase or retroactive mint). Tokens exist in genesis only
// for export/import round-trips; the NFT itself is restored by the x/nft
// module genesis, which runs before this module.
func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Params:        DefaultParams(),
		Tokens:        []TokenMeta{},
		NextSequences: []ClassSequence{},
	}
}

// ValidateGenesis validates the rponft module genesis state.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, t := range gs.Tokens {
		if !IsKnownClass(t.ClassId) {
			return ErrInvalidClass
		}
		variant, ok := VariantOfClass(t.ClassId)
		if !ok || variant != t.Variant {
			return ErrInvalidVariant
		}
		if t.Origin != OriginPurchase && t.Origin != OriginRetroactive {
			return ErrInvalidOrigin
		}
		key := TokenMetaKey(t.ClassId, t.TokenId)
		if seen[key] {
			return fmt.Errorf("duplicate token %q", key)
		}
		seen[key] = true
	}
	seenSeq := map[string]bool{}
	for _, s := range gs.NextSequences {
		if !IsKnownClass(s.ClassId) {
			return ErrInvalidClass
		}
		if seenSeq[s.ClassId] {
			return ErrInvalidClass
		}
		seenSeq[s.ClassId] = true
	}
	return nil
}
