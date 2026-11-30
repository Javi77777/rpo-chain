package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/mining/types"
)

// InitGenesis initializes the mining module genesis state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) {
	if err := gs.Validate(); err != nil {
		panic(err)
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	for _, rental := range gs.Rentals {
		if err := k.SetRental(ctx, rental); err != nil {
			panic(err)
		}
	}
	if gs.TotalPaidUrpo != "" && gs.TotalPaidUrpo != "0" {
		if err := k.TotalPaid.Set(ctx, gs.TotalPaidUrpo); err != nil {
			panic(err)
		}
	}
}

// ExportGenesis exports the mining module genesis state.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	params, err := k.GetParams(ctx)
	if err != nil {
		panic(err)
	}
	rentals, err := k.GetAllRentals(ctx)
	if err != nil {
		panic(err)
	}
	totalPaid, err := k.GetTotalPaid(ctx)
	if err != nil {
		panic(err)
	}
	ptrs := make([]types.Rental, 0, len(rentals))
	for i := range rentals {
		ptrs = append(ptrs, rentals[i])
	}
	return &types.GenesisState{
		Params:        params,
		Rentals:       ptrs,
		TotalPaidUrpo: totalPaid.String(),
	}
}
