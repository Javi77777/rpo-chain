package types

// DefaultGenesisState returns the default mining module genesis state.
func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Params:         DefaultParams(),
		Rentals:        []Rental{},
		TotalPaidUrpo:  "0",
	}
}

// ValidateGenesis validates the mining module genesis state.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, r := range gs.Rentals {
		if !IsValidTier(r.Tier) {
			return ErrInvalidTier
		}
		if err := ValidateBech32(r.Renter); err != nil {
			return err
		}
		key := r.Renter + "/" + r.Tier
		if seen[key] {
			return ErrRentalExists
		}
		seen[key] = true
		if r.EndTime <= r.StartTime {
			return ErrInvalidAmount
		}
	}
	return nil
}
