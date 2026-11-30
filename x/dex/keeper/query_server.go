package keeper

import (
	"context"

	"github.com/Javi77777/rpo-chain/x/dex/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServerImpl returns an implementation of the dex QueryServer.
func NewQueryServerImpl(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = queryServer{}

// Params returns the module params.
func (qs queryServer) Params(ctx context.Context, req *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params, err := qs.GetParams(ctx)
	if err != nil {
		return nil, err
	}
	return &types.QueryParamsResponse{Params: params}, nil
}

// Pool returns the pool state and spot price.
func (qs queryServer) Pool(ctx context.Context, req *types.QueryPoolRequest) (*types.QueryPoolResponse, error) {
	pool, err := qs.GetPool(ctx)
	if err != nil {
		return nil, err
	}
	spot, err := qs.SpotPrice(ctx)
	if err != nil {
		return nil, err
	}
	return &types.QueryPoolResponse{
		Pool:                   &pool,
		SpotPriceUusdtPerRpo: spot.String(),
	}, nil
}

// Quote returns the expected swap output for a given input.
func (qs queryServer) Quote(ctx context.Context, req *types.QueryQuoteRequest) (*types.QueryQuoteResponse, error) {
	out, fee, err := qs.QuoteSwap(ctx, req.InDenom, req.InAmount, req.OutDenom)
	if err != nil {
		return nil, err
	}
	return &types.QueryQuoteResponse{
		OutAmount: out.String(),
		FeeUrpo:   fee.String(),
	}, nil
}
