package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/rponft/types"
)

// InitGenesis initializes the rponft module genesis state.
//
// On a fresh chain: sets params, creates the 8 NFT classes, stores the
// token sequences. Tokens are normally empty here — plots and land are
// minted after launch. If tokens ARE present (export/import round-trip),
// their provenance records are stored; the NFTs themselves are restored
// by the x/nft module genesis, which runs before this module.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) {
	if err := gs.Validate(); err != nil {
		panic(err)
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	for _, classID := range types.AllClassIDs {
		if err := k.EnsureClass(ctx, classID); err != nil {
			panic(err)
		}
	}
	for _, seq := range gs.NextSequences {
		if err := k.Sequences.Set(ctx, seq.ClassId, seq.NextTokenId); err != nil {
			panic(err)
		}
	}
	for _, token := range gs.Tokens {
		if err := k.TokenMetas.Set(ctx, types.TokenMetaKey(token.ClassId, token.TokenId), token); err != nil {
			panic(err)
		}
	}
}

// ExportGenesis exports the rponft module genesis state.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	params, err := k.GetParams(ctx)
	if err != nil {
		panic(err)
	}
	tokens, err := k.GetAllTokenMetas(ctx)
	if err != nil {
		panic(err)
	}
	if tokens == nil {
		tokens = []types.TokenMeta{}
	}
	sequences := []types.ClassSequence{}
	for _, classID := range types.AllClassIDs {
		seq, err := k.Sequences.Get(ctx, classID)
		if err != nil {
			continue
		}
		sequences = append(sequences, types.ClassSequence{ClassId: classID, NextTokenId: seq})
	}
	return &types.GenesisState{
		Params:        params,
		Tokens:        tokens,
		NextSequences: sequences,
	}
}
