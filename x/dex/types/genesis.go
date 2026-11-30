package types

// DefaultGenesisState returns the default dex module genesis state.
func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Params: DefaultParams(),
		Pool:   DefaultPool(),
	}
}

// ValidateGenesis validates the dex module genesis state.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	if _, ok := parseNonNegativeInt(gs.Pool.ReserveUrpo); !ok {
		return ErrInvalidAmount
	}
	if _, ok := parseNonNegativeInt(gs.Pool.ReserveUusdt); !ok {
		return ErrInvalidAmount
	}
	if _, ok := parseNonNegativeInt(gs.Pool.TotalShares); !ok {
		return ErrInvalidAmount
	}
	if _, ok := parseNonNegativeInt(gs.Pool.TotalFeesUrpo); !ok {
		return ErrInvalidAmount
	}
	return nil
}
