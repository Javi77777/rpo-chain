package keeper

import (
	"context"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/Javi77777/rpo-chain/x/mining/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServerImpl returns an implementation of the mining QueryServer.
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

// Rental returns one rental by renter + tier, with pending rewards.
func (qs queryServer) Rental(ctx context.Context, req *types.QueryRentalRequest) (*types.QueryRentalResponse, error) {
	rental, err := qs.GetRental(ctx, req.Renter, req.Tier)
	if err != nil {
		if err == collections.ErrNotFound {
			return nil, types.ErrRentalNotFound
		}
		return nil, err
	}
	pending, err := qs.PendingRewards(ctx, rental)
	if err != nil {
		return nil, err
	}
	return &types.QueryRentalResponse{
		Rental:      &rental,
		PendingUrpo: pending.String(),
	}, nil
}

// Rentals returns rentals, optionally filtered by renter.
func (qs queryServer) Rentals(ctx context.Context, req *types.QueryRentalsRequest) (*types.QueryRentalsResponse, error) {
	var rentals []types.Rental
	var err error
	if req.Renter != "" {
		rentals, err = qs.GetRentalsByRenter(ctx, req.Renter)
	} else {
		rentals, err = qs.GetAllRentals(ctx)
	}
	if err != nil {
		return nil, err
	}
	if rentals == nil {
		rentals = []types.Rental{}
	}
	return &types.QueryRentalsResponse{
		Rentals:    rentals,
		Pagination: nil,
	}, nil
}

// Pool returns the mining pool status.
func (qs queryServer) Pool(ctx context.Context, req *types.QueryPoolRequest) (*types.QueryPoolResponse, error) {
	pool := qs.PoolBalance(ctx)
	totalPaid, err := qs.GetTotalPaid(ctx)
	if err != nil {
		return nil, err
	}
	return &types.QueryPoolResponse{
		PoolBalanceUrpo: pool.Amount.String(),
		TotalPaidUrpo:   totalPaid.String(),
	}, nil
}

// Ensure sdk import is used.
var _ = sdk.Coin{}
