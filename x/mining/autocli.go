package mining

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/Javi77777/rpo-chain/x/mining/types"
)

// AutoCLIOptions returns the autocli options for x/mining.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Query the current mining parameters",
				},
				{
					RpcMethod: "Rental",
					Use:       "rental [renter] [tier]",
					Short:     "Query one rental by renter and tier",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "renter"},
						{ProtoField: "tier"},
					},
				},
				{
					RpcMethod: "Rentals",
					Use:       "rentals",
					Short:     "Query rentals (optionally filtered by renter)",
				},
				{
					RpcMethod: "Pool",
					Use:       "pool",
					Short:     "Query the mining pool status",
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: types.Msg_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "RentRig",
					Use:       "rent-rig [tier]",
					Short:     "Rent one rig tier for a 10-day contract",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "tier"},
					},
				},
				{
					RpcMethod: "ClaimRewards",
					Use:       "claim-rewards [tier]",
					Short:     "Claim accrued mining rewards for one rental",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "tier"},
					},
				},
				{
					RpcMethod: "ActivateFreeRig",
					Use:       "activate-free-rig [renter] [tier]",
					Short:     "Activate a free rig for a holder (operator only)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "renter"},
						{ProtoField: "tier"},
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
