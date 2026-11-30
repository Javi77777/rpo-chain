package types

// DefaultGenesisState returns the default p2p module genesis state.
func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Params:         DefaultParams(),
		Offers:         []Offer{},
		NextOfferId:    1,
		TotalFeesUrpo:  "0",
	}
}

// ValidateGenesis validates the p2p module genesis state.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	if _, ok := parseNonNegativeInt(gs.TotalFeesUrpo); !ok {
		return ErrInvalidAmount
	}
	seen := map[uint64]bool{}
	for _, o := range gs.Offers {
		if !IsValidSide(o.Side) {
			return ErrInvalidSide
		}
		if !IsValidStatus(o.Status) {
			return ErrInvalidStatus
		}
		if _, ok := parseNonNegativeInt(o.Price); !ok {
			return ErrInvalidPrice
		}
		if _, ok := parseNonNegativeInt(o.AmountUrpo); !ok {
			return ErrInvalidAmount
		}
		if err := ValidateBech32(o.Maker); err != nil {
			return err
		}
		if seen[o.Id] {
			return ErrInvalidAmount
		}
		seen[o.Id] = true
		if o.Id >= gs.NextOfferId {
			return ErrInvalidAmount
		}
	}
	return nil
}
