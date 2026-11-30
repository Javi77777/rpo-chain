package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/dex/types"
)

// InitGenesis initializes the dex module genesis state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) {
	if err := gs.Validate(); err != nil {
		panic(err)
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	if err := k.SetPool(ctx, gs.Pool); err != nil {
		panic(err)
	}
}

// ExportGenesis exports the dex module genesis state.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	params, err := k.GetParams(ctx)
	if err != nil {
		panic(err)
	}
	pool, err := k.GetPool(ctx)
	if err != nil {
		panic(err)
	}
	return &types.GenesisState{
		Params: params,
		Pool:   pool,
	}
}
