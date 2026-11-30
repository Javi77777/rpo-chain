package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/p2p/types"
)

// InitGenesis initializes the p2p module genesis state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) {
	if err := gs.Validate(); err != nil {
		panic(err)
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	for _, offer := range gs.Offers {
		if err := k.SetOffer(ctx, offer); err != nil {
			panic(err)
		}
	}
	if gs.NextOfferId > 0 {
		if err := k.NextOfferID.Set(ctx, gs.NextOfferId); err != nil {
			panic(err)
		}
	}
	if gs.TotalFeesUrpo != "" && gs.TotalFeesUrpo != "0" {
		if err := k.TotalFees.Set(ctx, gs.TotalFeesUrpo); err != nil {
			panic(err)
		}
	}
}

// ExportGenesis exports the p2p module genesis state.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	params, err := k.GetParams(ctx)
	if err != nil {
		panic(err)
	}
	offers, err := k.GetAllOffers(ctx)
	if err != nil {
		panic(err)
	}
	if offers == nil {
		offers = []types.Offer{}
	}
	nextID, err := k.NextOfferID.Get(ctx)
	if err != nil {
		nextID = 1
	}
	totalFees, err := k.GetTotalFees(ctx)
	if err != nil {
		panic(err)
	}
	return &types.GenesisState{
		Params:        params,
		Offers:        offers,
		NextOfferId:   nextID,
		TotalFeesUrpo: totalFees.String(),
	}
}
