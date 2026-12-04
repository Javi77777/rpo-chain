package keeper_test

import (
	"context"
	"testing"
	"time"

	"cosmossdk.io/log"
	"cosmossdk.io/math"
	"cosmossdk.io/store"
	"cosmossdk.io/store/metrics"
	storetypes "cosmossdk.io/store/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/Javi77777/rpo-chain/x/mining/keeper"
	miningtypes "github.com/Javi77777/rpo-chain/x/mining/types"
)

// mockBankKeeper is an in-memory BankKeeper for unit tests.
type mockBankKeeper struct {
	balances map[string]sdk.Coins
}

var _ miningtypes.BankKeeper = (*mockBankKeeper)(nil)

func newMockBankKeeper() *mockBankKeeper {
	return &mockBankKeeper{balances: make(map[string]sdk.Coins)}
}

func (m *mockBankKeeper) SpendableCoins(_ context.Context, addr sdk.AccAddress) sdk.Coins {
	return m.balances[addr.String()]
}

func (m *mockBankKeeper) SendCoins(_ context.Context, fromAddr, toAddr sdk.AccAddress, amt sdk.Coins) error {
	if err := m.sub(fromAddr, amt); err != nil {
		return err
	}
	m.add(toAddr, amt)
	return nil
}

func (m *mockBankKeeper) SendCoinsFromAccountToModule(_ context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error {
	return m.SendCoins(context.Background(), senderAddr, mockModuleAddr(), amt)
}

func (m *mockBankKeeper) SendCoinsFromModuleToAccount(_ context.Context, _ string, recipientAddr sdk.AccAddress, amt sdk.Coins) error {
	return m.SendCoins(context.Background(), mockModuleAddr(), recipientAddr, amt)
}

func (m *mockBankKeeper) GetBalance(_ context.Context, addr sdk.AccAddress, denom string) sdk.Coin {
	return sdk.NewCoin(denom, m.balances[addr.String()].AmountOf(denom))
}

func (m *mockBankKeeper) sub(addr sdk.AccAddress, amt sdk.Coins) error {
	cur := m.balances[addr.String()]
	if !cur.IsAllGTE(amt) {
		return miningtypes.ErrInsufficientPool
	}
	m.balances[addr.String()] = cur.Sub(amt...)
	return nil
}

func (m *mockBankKeeper) add(addr sdk.AccAddress, amt sdk.Coins) {
	m.balances[addr.String()] = m.balances[addr.String()].Add(amt...)
}

func (m *mockBankKeeper) fund(addr sdk.AccAddress, amt sdk.Coins) {
	m.balances[addr.String()] = m.balances[addr.String()].Add(amt...)
}

// mockAccountKeeper returns a fixed module address.
type mockAccountKeeper struct{}

var _ miningtypes.AccountKeeper = (*mockAccountKeeper)(nil)

func (m *mockAccountKeeper) GetAccount(_ context.Context, _ sdk.AccAddress) sdk.AccountI { return nil }
func (m *mockAccountKeeper) GetModuleAddress(_ string) sdk.AccAddress {
	return mockModuleAddr()
}
func (m *mockAccountKeeper) GetModuleAccount(_ context.Context, _ string) sdk.ModuleAccountI {
	return nil
}

func mockModuleAddr() sdk.AccAddress {
	return sdk.AccAddress([]byte("mining-module-addr12"))
}

func mockRenterAddr() sdk.AccAddress {
	return sdk.AccAddress([]byte("renter-address-12345"))
}

// setupMiningKeeper builds an in-memory mining keeper at the given block time.
func setupMiningKeeper(t *testing.T, blockTime time.Time) (keeper.Keeper, sdk.Context, *mockBankKeeper) {
	t.Helper()
	db := dbm.NewMemDB()
	cms := store.NewCommitMultiStore(db, log.NewNopLogger(), metrics.NewNoOpMetrics())
	key := storetypes.NewKVStoreKey(miningtypes.StoreKey)
	cms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	require.NoError(t, cms.LoadLatestVersion())

	ctx := sdk.NewContext(cms, types.Header{Height: 1, Time: blockTime}, false, log.NewNopLogger())
	storeService := runtime.NewKVStoreService(key)
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	bank := newMockBankKeeper()
	k := keeper.NewKeeper(cdc, storeService, bank, &mockAccountKeeper{}, "")
	require.NoError(t, k.SetParams(ctx, miningtypes.DefaultParams()))
	// Fund the mining pool: 1_000_000 RPO = 1e12 urpo.
	bank.fund(mockModuleAddr(), sdk.NewCoins(sdk.NewCoin(miningtypes.Denom, math.NewInt(1_000_000_000_000))))
	return k, ctx, bank
}

func setupRental(t *testing.T, k keeper.Keeper, ctx sdk.Context, renter string, startUnix int64) {
	t.Helper()
	rental := miningtypes.Rental{
		Renter:           renter,
		Tier:             "mini",
		StartTime:        startUnix,
		EndTime:          startUnix + 10*24*3600,
		LastClaimTime:    startUnix,
		IsFree:           false,
		TotalClaimedUrpo: "0",
	}
	require.NoError(t, k.SetRental(ctx, rental))
}

// TestClaimRewardsDoubleClaimRejected verifies the normal path: a second
// claim for the same window is rejected (LastClaimTime guard), and the
// claimed-window marker is recorded.
func TestClaimRewardsDoubleClaimRejected(t *testing.T) {
	t0 := time.Unix(1_700_000_000, 0)
	k, ctx, bank := setupMiningKeeper(t, t0)
	renter := mockRenterAddr()
	setupRental(t, k, ctx, renter.String(), t0.Unix())
	ms := keeper.NewMsgServerImpl(k)

	// 1 day later: mini rate is 88_600_000 urpo/day.
	t1 := t0.Add(24 * time.Hour)
	ctx1 := ctx.WithBlockTime(t1)
	res, err := ms.ClaimRewards(sdk.WrapSDKContext(ctx1), &miningtypes.MsgClaimRewards{
		Renter: renter.String(), Tier: "mini",
	})
	require.NoError(t, err)
	require.Equal(t, "88600000", res.ClaimedUrpo)
	require.Equal(t, "88600000", bank.GetBalance(ctx1, renter, miningtypes.Denom).Amount.String())

	// Marker for the window ending at t1 must exist.
	has, err := k.HasClaim(ctx1, renter.String(), "mini", t1.Unix())
	require.NoError(t, err)
	require.True(t, has, "claim window marker should be recorded")

	// Same block time again: nothing new accrued -> ErrNothingToClaim.
	_, err = ms.ClaimRewards(sdk.WrapSDKContext(ctx1), &miningtypes.MsgClaimRewards{
		Renter: renter.String(), Tier: "mini",
	})
	require.ErrorIs(t, err, miningtypes.ErrNothingToClaim)

	// 1 more day: a NEW window can be claimed (different claimTo).
	t2 := t0.Add(48 * time.Hour)
	ctx2 := ctx.WithBlockTime(t2)
	res, err = ms.ClaimRewards(sdk.WrapSDKContext(ctx2), &miningtypes.MsgClaimRewards{
		Renter: renter.String(), Tier: "mini",
	})
	require.NoError(t, err)
	require.Equal(t, "88600000", res.ClaimedUrpo)
	require.Equal(t, "177200000", bank.GetBalance(ctx2, renter, miningtypes.Denom).Amount.String())
}

// TestClaimRewardsMarkerCatchesRewoundWindow verifies the marker as
// defense-in-depth: if LastClaimTime is ever rewound (state migration /
// snapshot-restore bug), re-claiming the already-paid window must fail
// with ErrAlreadyClaimed and must NOT pay out again.
func TestClaimRewardsMarkerCatchesRewoundWindow(t *testing.T) {
	t0 := time.Unix(1_700_000_000, 0)
	k, ctx, bank := setupMiningKeeper(t, t0)
	renter := mockRenterAddr()
	setupRental(t, k, ctx, renter.String(), t0.Unix())
	ms := keeper.NewMsgServerImpl(k)

	t1 := t0.Add(24 * time.Hour)
	ctx1 := ctx.WithBlockTime(t1)
	res, err := ms.ClaimRewards(sdk.WrapSDKContext(ctx1), &miningtypes.MsgClaimRewards{
		Renter: renter.String(), Tier: "mini",
	})
	require.NoError(t, err)
	require.Equal(t, "88600000", res.ClaimedUrpo)

	// Simulate a state rewind: LastClaimTime goes back to the start,
	// as if a bad migration/snapshot restored the old rental.
	rental, err := k.GetRental(ctx1, renter.String(), "mini")
	require.NoError(t, err)
	rental.LastClaimTime = t0.Unix()
	require.NoError(t, k.SetRental(ctx1, rental))

	// Re-claiming the same window must be rejected by the marker,
	// and no coins may move.
	_, err = ms.ClaimRewards(sdk.WrapSDKContext(ctx1), &miningtypes.MsgClaimRewards{
		Renter: renter.String(), Tier: "mini",
	})
	require.ErrorIs(t, err, miningtypes.ErrAlreadyClaimed)
	require.Equal(t, "88600000", bank.GetBalance(ctx1, renter, miningtypes.Denom).Amount.String())

	// TotalClaimedUrpo must be unchanged (no double payment recorded).
	rental, err = k.GetRental(ctx1, renter.String(), "mini")
	require.NoError(t, err)
	require.Equal(t, "88600000", rental.TotalClaimedUrpo)
}

// TestClaimKeyUniqueness pins the marker key scheme.
func TestClaimKeyUniqueness(t *testing.T) {
	a := miningtypes.ClaimKey("rpo1abc", "mini", 1_700_086_400)
	b := miningtypes.ClaimKey("rpo1abc", "mini", 1_700_172_800)
	c := miningtypes.ClaimKey("rpo1abc", "mini", 1_700_086_400)
	d := miningtypes.ClaimKey("rpo1abc", "lite", 1_700_086_400)
	require.NotEqual(t, a, b)
	require.Equal(t, a, c)
	require.NotEqual(t, a, d)
}
