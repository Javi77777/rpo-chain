package keeper

import (
	"context"

	"cosmossdk.io/collections"

	"github.com/Javi77777/rpo-chain/x/p2p/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServerImpl returns an implementation of the p2p QueryServer.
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

// Offer returns one offer by id.
func (qs queryServer) Offer(ctx context.Context, req *types.QueryOfferRequest) (*types.QueryOfferResponse, error) {
	offer, err := qs.GetOffer(ctx, req.Id)
	if err != nil {
		if err == collections.ErrNotFound {
			return nil, types.ErrOfferNotFound
		}
		return nil, err
	}
	return &types.QueryOfferResponse{Offer: &offer}, nil
}

// Offers returns offers, optionally filtered by side, maker, or status.
func (qs queryServer) Offers(ctx context.Context, req *types.QueryOffersRequest) (*types.QueryOffersResponse, error) {
	offers, err := qs.GetOffersFiltered(ctx, req.Side, req.Maker, req.Status)
	if err != nil {
		return nil, err
	}
	if offers == nil {
		offers = []types.Offer{}
	}
	return &types.QueryOffersResponse{
		Offers:     offers,
		Pagination: nil,
	}, nil
}

// OrderBook returns open asks (sell, price ascending) and bids (buy, price descending).
func (qs queryServer) OrderBook(ctx context.Context, req *types.QueryOrderBookRequest) (*types.QueryOrderBookResponse, error) {
	asks, bids, err := qs.GetOrderBook(ctx)
	if err != nil {
		return nil, err
	}
	return &types.QueryOrderBookResponse{
		Asks: asks,
		Bids: bids,
	}, nil
}
