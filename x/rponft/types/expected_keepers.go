package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	nft "cosmossdk.io/x/nft"
)

// AccountKeeper defines the expected account keeper interface.
type AccountKeeper interface {
	GetAccount(ctx context.Context, addr sdk.AccAddress) sdk.AccountI
	GetModuleAddress(moduleName string) sdk.AccAddress
	GetModuleAccount(ctx context.Context, moduleName string) sdk.ModuleAccountI
}

// BankKeeper defines the expected bank keeper interface.
type BankKeeper interface {
	SpendableCoins(ctx context.Context, addr sdk.AccAddress) sdk.Coins
	SendCoins(ctx context.Context, fromAddr sdk.AccAddress, toAddr sdk.AccAddress, amt sdk.Coins) error
	SendCoinsFromAccountToModule(ctx context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error
	SendCoinsFromModuleToAccount(ctx context.Context, senderModule string, recipientAddr sdk.AccAddress, amt sdk.Coins) error
	GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin
}

// NFTKeeper is the minimal subset of the Cosmos SDK x/nft keeper this
// module uses. The x/nft ledger is the single source of truth for NFT
// classes, tokens and ownership; this module only adds the RPO sale,
// fee and provenance layer on top of it.
type NFTKeeper interface {
	SaveClass(ctx context.Context, class nft.Class) error
	HasClass(ctx context.Context, classID string) bool
	GetClass(ctx context.Context, classID string) (nft.Class, bool)
	Mint(ctx context.Context, token nft.NFT, receiver sdk.AccAddress) error
	Transfer(ctx context.Context, classID string, nftID string, receiver sdk.AccAddress) error
	GetNFT(ctx context.Context, classID, nftID string) (nft.NFT, bool)
	HasNFT(ctx context.Context, classID, nftID string) bool
	GetOwner(ctx context.Context, classID, nftID string) sdk.AccAddress
	GetBalance(ctx context.Context, classID string, owner sdk.AccAddress) uint64
	GetTotalSupply(ctx context.Context, classID string) uint64
	GetNFTsOfClass(ctx context.Context, classID string) []nft.NFT
	GetNFTsOfClassByOwner(ctx context.Context, classID string, owner sdk.AccAddress) []nft.NFT
}
