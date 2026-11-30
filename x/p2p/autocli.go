package p2p

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/Javi77777/rpo-chain/x/p2p/types"
)

// AutoCLIOptions returns the autocli options for x/p2p.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Query the current p2p parameters",
				},
				{
					RpcMethod: "Offer",
					Use:       "offer [id]",
					Short:     "Query one offer by id",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "id"},
					},
				},
				{
					RpcMethod: "Offers",
					Use:       "offers",
					Short:     "Query offers (optionally filtered by side, maker, status)",
				},
				{
					RpcMethod: "OrderBook",
					Use:       "orderbook",
					Short:     "Query the open order book (asks + bids)",
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: types.Msg_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "CreateOffer",
					Use:       "create-offer [side] [price] [amount-urpo]",
					Short:     "Post a buy or sell offer (price = uusdt per 1 RPO)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "side"},
						{ProtoField: "price"},
						{ProtoField: "amount_urpo"},
					},
				},
				{
					RpcMethod: "CancelOffer",
					Use:       "cancel-offer [offer-id]",
					Short:     "Cancel an open offer and refund the escrow",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "offer_id"},
					},
				},
				{
					RpcMethod: "AcceptOffer",
					Use:       "accept-offer [offer-id]",
					Short:     "Fill an open offer in full (taker pays 0.3% fee in RPO)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "offer_id"},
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
