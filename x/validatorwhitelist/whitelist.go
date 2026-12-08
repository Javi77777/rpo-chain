// Package validatorwhitelist enforces the validator allowlist decided by
// the chain owner on 2026-12-08: only the 10 listed validator operators
// (validator1 + v2..v10) may create new validators. The check runs in an
// AnteHandler decorator, so it applies to every transaction path that can
// carry a MsgCreateValidator — direct, authz exec, gov proposals and group
// proposals — in both CheckTx and DeliverTx.
//
// It does NOT touch any other message: MsgDelegate, MsgUndelegate,
// MsgBeginRedelegate, bank sends, gov votes, rponft, etc. keep working, and
// existing validators can always unbond or (re)delegate. Only the creation
// of a NEW validator by a non-whitelisted operator is blocked.
//
// The allowlist is hardcoded in the binary by design (owner decision, not a
// governance parameter). Changing it requires a binary upgrade.
//
// NOTE on genesis: gentxs are delivered through DeliverTx during InitChain,
// so the ante check also applies to genesis validators — a fresh chain can
// only start with allowlisted genesis validators. That is strict by design
// (fail-closed) and does NOT affect the live chain: a binary upgrade is a
// restart from existing state, InitChain never runs again, and the existing
// validator set is already allowlisted. A chain recovery from a genesis
// export works the same way (exported validators are the live ones).
//
// NOTE (owner decision 2026-12-08 ~09:04 WIB): the OLD v1 wallet
// (rpo1hg6cs9h4ej8cepwevas8hcww8fjug7vxyykxfu) is DELIBERATELY excluded:
// its phrase lives on the Altare server (leak risk, same as the earlier
// phrase incident) — if it were whitelisted and leaked, an attacker could
// create a validator with the leaked key. The CURRENT validator1
// (rpovaloper1sqm5jt649taj49yfrymua2f8ag3dtajeazwfua, bonded 9,000,000 RPO)
// stays whitelisted.
package validatorwhitelist

import (
	errorsmod "cosmossdk.io/errors"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/x/authz"
	govtypesv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	"github.com/cosmos/cosmos-sdk/x/group"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// AllowedValidators is the hardcoded allowlist of validator operator
// addresses (bech32, rpovaloper prefix) permitted to create validators.
//
//   - validator1: the live validator (rpo-node), bonded 9,000,000 RPO.
//   - v2..v10: the nine funded validator wallets (1,000,000 RPO each).
//
// The OLD v1 wallet (rpo1hg6cs9h4ej8cepwevas8hcww8fjug7vxyykxfu) is NOT
// listed, by owner decision 2026-12-08: its phrase is on the Altare server.
// The valoper addresses were derived from the account (rpo1...) addresses
// by re-encoding the same 20-byte key with the "rpovaloper" prefix and a
// fresh bech32 checksum; the conversion was verified against the live chain,
// which returns exactly rpovaloper1sqm5jt649taj49yfrymua2f8ag3dtajeazwfua
// for validator1.
var AllowedValidators = []string{
	// validator1 (live, rpo-node)
	"rpovaloper1sqm5jt649taj49yfrymua2f8ag3dtajeazwfua",
	// v2
	"rpovaloper15wxw65s8wnjz6a7n65ral8jq2ewf5nd2tztt5e",
	// v3
	"rpovaloper1fquf9uav3lc5395yu0dlfw5m7l6779hfjs2awd",
	// v4
	"rpovaloper135m6sltf6tlpqghrhnc4z0m7mqaxrrcwmuw7dq",
	// v5
	"rpovaloper16gtgluzn053a0laztrc6dytwq8kvvmrchrvye4",
	// v6
	"rpovaloper1zszxrk3y0tvdcagy4ks8dqzg0557yz3300lxxp",
	// v7
	"rpovaloper1k6g38tnh37a668m6whyj90070cs5g640mgkcpl",
	// v8
	"rpovaloper1kf78ng5n245qs3y3knza0mml46gvsk6nav5a0g",
	// v9
	"rpovaloper1e7fj578ftxaz87aq0p9wzwfusdjstu5r53um5a",
	// v10
	"rpovaloper1p0kx27rzzpfthp9mx6nlu6feequhnwn5qhzhur",
}

// validatorAddrLen is the byte length of a validator operator address
// (secp256k1 address, 20 bytes).
const validatorAddrLen = 20

var allowedSet = func() map[string]struct{} {
	m := make(map[string]struct{}, len(AllowedValidators))
	for _, addr := range AllowedValidators {
		// NOTE: validated with the prefix-independent bech32 decoder, NOT
		// sdk.ValAddressFromBech32 — the SDK global bech32 config ("rpo" /
		// "rpovaloper") is set in app/config.go init(), which runs AFTER
		// this package initializes (import order), so the SDK parser would
		// still expect "cosmosvaloper" here and panic.
		hrp, bz, err := bech32.DecodeAndConvert(addr)
		if err != nil || hrp != "rpovaloper" || len(bz) != validatorAddrLen {
			// Fail loudly at startup: a typo in the hardcoded list must
			// never silently shrink the allowlist.
			panic("validatorwhitelist: invalid allowlisted address " + addr)
		}
		m[addr] = struct{}{}
	}
	return m
}()

// IsWhitelisted reports whether the given validator operator address is
// allowed to create a validator. Prefix-independent (see note above), so it
// works regardless of the SDK global bech32 config state.
func IsWhitelisted(validatorAddr string) bool {
	hrp, bz, err := bech32.DecodeAndConvert(validatorAddr)
	if err != nil || hrp != "rpovaloper" || len(bz) != validatorAddrLen {
		return false
	}
	_, ok := allowedSet[validatorAddr]
	return ok
}

// checkCreateValidator returns an error if msg creates a validator for a
// non-whitelisted operator. A malformed address is left alone so the default
// ante handler rejects it later with the proper validation error.
func checkCreateValidator(msg *stakingtypes.MsgCreateValidator) error {
	hrp, bz, err := bech32.DecodeAndConvert(msg.ValidatorAddress)
	if err != nil || hrp != "rpovaloper" || len(bz) != validatorAddrLen {
		return nil
	}
	if _, ok := allowedSet[msg.ValidatorAddress]; !ok {
		return errorsmod.Wrapf(
			sdkerrors.ErrUnauthorized,
			"validator %s is not whitelisted: only the 10 allowlisted validator operators may create validators",
			msg.ValidatorAddress,
		)
	}
	return nil
}

// checkMsgs recursively inspects messages for MsgCreateValidator, including
// messages nested inside authz exec, gov proposals and group proposals
// (those paths execute through the msg router without re-running the ante
// handler, so they must be checked here).
func checkMsgs(msgs []sdk.Msg, cdc codec.BinaryCodec) error {
	for _, msg := range msgs {
		switch m := msg.(type) {
		case *stakingtypes.MsgCreateValidator:
			if err := checkCreateValidator(m); err != nil {
				return err
			}
		case *authz.MsgExec:
			nested, err := unpackAnys(m.Msgs, cdc)
			if err != nil {
				continue // malformed nesting — the default handler rejects it later
			}
			if err := checkMsgs(nested, cdc); err != nil {
				return err
			}
		case *govtypesv1.MsgSubmitProposal:
			nested, err := unpackAnys(m.Messages, cdc)
			if err != nil {
				continue
			}
			if err := checkMsgs(nested, cdc); err != nil {
				return err
			}
		case *group.MsgSubmitProposal:
			nested, err := unpackAnys(m.Messages, cdc)
			if err != nil {
				continue
			}
			if err := checkMsgs(nested, cdc); err != nil {
				return err
			}
		}
	}
	return nil
}

func unpackAnys(anys []*codectypes.Any, cdc codec.BinaryCodec) ([]sdk.Msg, error) {
	msgs := make([]sdk.Msg, 0, len(anys))
	for _, anyMsg := range anys {
		var msg sdk.Msg
		if err := cdc.UnpackAny(anyMsg, &msg); err != nil {
			return nil, err
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

// NewAnteHandler wraps the default ante handler (next) with the validator
// whitelist check. The check runs first (outermost): a transaction carrying
// a MsgCreateValidator for a non-whitelisted operator is rejected before
// signature verification or fee deduction, in both CheckTx and DeliverTx.
// All other transactions pass through to next unchanged.
func NewAnteHandler(next sdk.AnteHandler, cdc codec.BinaryCodec) sdk.AnteHandler {
	return func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		if err := checkMsgs(tx.GetMsgs(), cdc); err != nil {
			return ctx, err
		}
		return next(ctx, tx, simulate)
	}
}
