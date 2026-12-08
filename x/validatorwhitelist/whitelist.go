// Package validatorwhitelist enforces the validator allowlist decided by
// the chain owner on 2026-12-08: only the single listed validator operator
// (validator1 of the rebuilt chain) may create new validators. The check
// runs in an AnteHandler decorator, so it applies to every transaction path
// that can carry a MsgCreateValidator — direct, authz exec, gov proposals
// and group proposals — in both CheckTx and DeliverTx.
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
// NOTE (owner decision 2026-12-08, chain rebuild): the rebuilt chain has
// exactly ONE validator. The allowlist holds only its operator address
// (rpovaloper18gvumhr5094sqxp2506z9s87c0vhcyk6ds3wqd). The 10 operators of
// the previous chain (validator1 + v2..v10) are NOT listed: their keys and
// the old chain are retired with the rebuild.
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
//   - validator1: the single validator of the rebuilt chain (rpo-node),
//     account rpo18gvumhr5094sqxp2506z9s87c0vhcyk6vrzyrr, bonded
//     200,000,000 RPO.
//
// The 10 operators of the previous chain (validator1 + v2..v10) are NOT
// listed: the old chain is retired with the rebuild. The valoper address
// was derived from the account (rpo1...) address by re-encoding the same
// 20-byte key with the "rpovaloper" prefix and a fresh bech32 checksum;
// the conversion was verified with an independent bech32 implementation
// (and cross-checked against the old chain's known-good conversion).
var AllowedValidators = []string{
	// validator1 (single validator of the rebuilt chain, rpo-node)
	"rpovaloper18gvumhr5094sqxp2506z9s87c0vhcyk6ds3wqd",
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
			"validator %s is not whitelisted: only the allowlisted validator operator may create validators",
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
