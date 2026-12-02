package keeper

import (
	"context"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/Javi77777/rpo-chain/x/rponft/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServerImpl returns an implementation of the rponft QueryServer.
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

// tokenView builds the flat read view of one token: x/nft ownership joined
// with the rponft provenance record. Ownership is always read live from
// the x/nft ledger.
func (qs queryServer) tokenView(ctx context.Context, meta types.TokenMeta) (*types.TokenView, error) {
	nftToken, found := qs.nftKeeper.GetNFT(ctx, meta.ClassId, meta.TokenId)
	if !found {
		return nil, types.ErrTokenNotFound
	}
	owner := qs.nftKeeper.GetOwner(ctx, meta.ClassId, meta.TokenId)
	return &types.TokenView{
		ClassId:      meta.ClassId,
		TokenId:      meta.TokenId,
		Variant:      meta.Variant,
		Owner:        owner.String(),
		PriceUrpo:    meta.PriceUrpo,
		FeeUrpo:      meta.FeeUrpo,
		NetUrpo:      meta.NetUrpo,
		Paid:         meta.Paid,
		Origin:       meta.Origin,
		Ref:          meta.Ref,
		MintedHeight: meta.MintedHeight,
		MintedTime:   meta.MintedTime,
		Uri:          nftToken.Uri,
	}, nil
}

// Token returns one token (NFT + provenance + live owner).
func (qs queryServer) Token(ctx context.Context, req *types.QueryTokenRequest) (*types.QueryTokenResponse, error) {
	meta, err := qs.GetTokenMeta(ctx, req.ClassId, req.TokenId)
	if err != nil {
		if err == collections.ErrNotFound {
			return nil, types.ErrTokenNotFound
		}
		return nil, err
	}
	view, err := qs.tokenView(ctx, meta)
	if err != nil {
		return nil, err
	}
	return &types.QueryTokenResponse{Token: view}, nil
}

// TokensByOwner returns all tokens owned by an address, optionally filtered
// to one class.
func (qs queryServer) TokensByOwner(ctx context.Context, req *types.QueryTokensByOwnerRequest) (*types.QueryTokensByOwnerResponse, error) {
	owner, err := sdk.AccAddressFromBech32(req.Owner)
	if err != nil {
		return nil, err
	}
	classes := types.AllClassIDs
	if req.ClassId != "" {
		if !types.IsKnownClass(req.ClassId) {
			return nil, types.ErrInvalidClass
		}
		classes = []string{req.ClassId}
	}
	var views []types.TokenView
	for _, classID := range classes {
		for _, nftToken := range qs.nftKeeper.GetNFTsOfClassByOwner(ctx, classID, owner) {
			meta, err := qs.GetTokenMeta(ctx, classID, nftToken.Id)
			if err != nil {
				continue // NFT without an rponft record is not ours
			}
			view, err := qs.tokenView(ctx, meta)
			if err != nil {
				continue
			}
			views = append(views, *view)
		}
	}
	if views == nil {
		views = []types.TokenView{}
	}
	pageRes, err := paginate(views, req.Pagination)
	if err != nil {
		return nil, err
	}
	return &types.QueryTokensByOwnerResponse{Tokens: pageRes.items, Pagination: pageRes.page}, nil
}

// TokensByClass returns all tokens of one class.
func (qs queryServer) TokensByClass(ctx context.Context, req *types.QueryTokensByClassRequest) (*types.QueryTokensByClassResponse, error) {
	if !types.IsKnownClass(req.ClassId) {
		return nil, types.ErrInvalidClass
	}
	metas, err := qs.GetTokenMetasByClass(ctx, req.ClassId)
	if err != nil {
		return nil, err
	}
	views := make([]types.TokenView, 0, len(metas))
	for _, meta := range metas {
		view, err := qs.tokenView(ctx, meta)
		if err != nil {
			continue
		}
		views = append(views, *view)
	}
	pageRes, err := paginate(views, req.Pagination)
	if err != nil {
		return nil, err
	}
	return &types.QueryTokensByClassResponse{Tokens: pageRes.items, Pagination: pageRes.page}, nil
}

// Balance returns the per-class NFT counts owned by an address.
func (qs queryServer) Balance(ctx context.Context, req *types.QueryBalanceRequest) (*types.QueryBalanceResponse, error) {
	owner, err := sdk.AccAddressFromBech32(req.Owner)
	if err != nil {
		return nil, err
	}
	balances := make([]types.ClassBalance, 0, len(types.AllClassIDs))
	var total uint64
	for _, classID := range types.AllClassIDs {
		count := qs.nftKeeper.GetBalance(ctx, classID, owner)
		if count > 0 {
			balances = append(balances, types.ClassBalance{ClassId: classID, Count: count})
		}
		total += count
	}
	return &types.QueryBalanceResponse{Balances: balances, Total: total}, nil
}

// Stats returns per-class supply plus collected fees and revenue.
func (qs queryServer) Stats(ctx context.Context, req *types.QueryStatsRequest) (*types.QueryStatsResponse, error) {
	supplies := make([]types.ClassSupply, 0, len(types.AllClassIDs))
	for _, classID := range types.AllClassIDs {
		supplies = append(supplies, types.ClassSupply{
			ClassId: classID,
			Supply:  qs.nftKeeper.GetTotalSupply(ctx, classID),
		})
	}
	fees, err := qs.GetFeesCollected(ctx)
	if err != nil {
		return nil, err
	}
	revenue, err := qs.GetRevenueCollected(ctx)
	if err != nil {
		return nil, err
	}
	return &types.QueryStatsResponse{
		Supplies:             supplies,
		FeesCollectedUrpo:    fees.String(),
		RevenueCollectedUrpo: revenue.String(),
	}, nil
}

// paginate applies limit/offset pagination to an in-memory slice.
type paginatedViews struct {
	items []types.TokenView
	page  *query.PageResponse
}

func paginate(views []types.TokenView, req *query.PageRequest) (*paginatedViews, error) {
	if req == nil {
		return &paginatedViews{items: views, page: &query.PageResponse{Total: uint64(len(views))}}, nil
	}
	// Count total first (limit=0 means "all" in our API).
	total := uint64(len(views))
	limit := req.Limit
	if limit == 0 {
		limit = total
	}
	offset := req.Offset
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	items := views[offset:end]
	nextKey := []byte(nil)
	if end < total {
		nextKey = []byte("more")
	}
	return &paginatedViews{
		items: items,
		page:  &query.PageResponse{Total: total, NextKey: nextKey},
	}, nil
}

// Ensure sdk import is used.
var _ = sdk.Coin{}
