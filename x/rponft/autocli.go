package rponft

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/Javi77777/rpo-chain/x/rponft/types"
)

// AutoCLIOptions returns the autocli options for x/rponft.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Query the current rponft parameters",
				},
				{
					RpcMethod: "Token",
					Use:       "token [class-id] [token-id]",
					Short:     "Query one Plot/Land NFT (owner + price + fee + provenance)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "class_id"},
						{ProtoField: "token_id"},
					},
				},
				{
					RpcMethod: "TokensByOwner",
					Use:       "tokens-by-owner [owner]",
					Short:     "Query all Plot/Land NFTs owned by an address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "owner"},
					},
				},
				{
					RpcMethod: "TokensByClass",
					Use:       "tokens-by-class [class-id]",
					Short:     "Query all Plot/Land NFTs of one class",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "class_id"},
					},
				},
				{
					RpcMethod: "Balance",
					Use:       "balance [owner]",
					Short:     "Query per-class Plot/Land NFT counts owned by an address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "owner"},
					},
				},
				{
					RpcMethod: "Stats",
					Use:       "stats",
					Short:     "Query per-class supply plus collected fees and revenue",
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: types.Msg_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "MintPlot",
					Use:       "mint-plot [kind]",
					Short:     "Mint a Plot NFT (crop|livestock|metal), 1,000 RPO (3% fee included)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "kind"},
					},
				},
				{
					RpcMethod: "MintLand",
					Use:       "mint-land [tier]",
					Short:     "Mint a Land NFT (small|medium|large|prime|district), price in RPO (3% fee included)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "tier"},
					},
				},
				{
					RpcMethod: "RetroactiveMint",
					Use:       "retroactive-mint [recipient] [class-id] [ref]",
					Short:     "Mint an NFT without payment (retro_minter or gov authority only)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "recipient"},
						{ProtoField: "class_id"},
						{ProtoField: "ref"},
					},
				},
				{
					RpcMethod: "Transfer",
					Use:       "transfer [class-id] [token-id] [receiver]",
					Short:     "Transfer a Plot/Land NFT to another address (owner only)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "class_id"},
						{ProtoField: "token_id"},
						{ProtoField: "receiver"},
					},
				},
				{
					RpcMethod: "RetroactiveMintBatch",
					Skip:      true, // repeated field: submit via JSON tx instead
				},
				{
					RpcMethod: "Withdraw",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
			},
		},
	}
}
