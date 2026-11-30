package dex

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/Javi77777/rpo-chain/x/dex/types"
)

// AutoCLIOptions returns the autocli options for x/dex.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Query the current dex parameters",
				},
				{
					RpcMethod: "Pool",
					Use:       "pool",
					Short:     "Query the pool state and spot price",
				},
				{
					RpcMethod: "Quote",
					Use:       "quote [in-denom] [in-amount] [out-denom]",
					Short:     "Quote a swap output for a given input",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "in_denom"},
						{ProtoField: "in_amount"},
						{ProtoField: "out_denom"},
					},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: types.Msg_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Swap",
					Use:       "swap [in-denom] [in-amount] [out-denom] [min-out-amount]",
					Short:     "Swap one denom for the other at the pool rate",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "in_denom"},
						{ProtoField: "in_amount"},
						{ProtoField: "out_denom"},
						{ProtoField: "min_out_amount"},
					},
				},
				{
					RpcMethod: "AddLiquidity",
					Use:       "add-liquidity [urpo-amount] [uusdt-amount]",
					Short:     "Add RPO + USDT to the pool and mint LP shares",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "urpo_amount"},
						{ProtoField: "uusdt_amount"},
					},
				},
				{
					RpcMethod: "RemoveLiquidity",
					Use:       "remove-liquidity [shares]",
					Short:     "Burn LP shares and withdraw proportional reserves",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "shares"},
					},
				},
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
			},
		},
	}
}
