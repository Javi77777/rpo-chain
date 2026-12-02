# RPO L1 NFT Module (`x/rponft`) — Phase 1: Chain Module Only

Status: **implemented + verified end-to-end on the local testnet** (2 Des 2026, ~17:20 WIB).
Scope: chain module only. Game/Worker integration and the BNB/USDT payment
path are **not** built here — they are documented below as integration points.

## 1. What it is

- Cosmos SDK v0.50.11 module `x/rponft` (module name `rponft`; the name
  `nft` was already taken by the SDK's `x/nft`).
- The SDK **`x/nft` module is the NFT ledger** (classes, tokens, ownership,
  transfers). `x/rponft` is the **RPO sale layer** on top: prices, the 3%
  fee split, provenance records, retroactive mints, fee/revenue accounting.
- Ownership is always resolved **live from the `x/nft` keeper**, never from a
  stored copy, so standard `x/nft` `MsgSend` transfers stay consistent.
- 1 RPO = 1,000,000 urpo. All prices are stored in urpo.

## 2. Classes and prices (defaults, on-chain params)

| Class | Variant | Price (RPO) | Price (urpo) |
|---|---|---|---|
| `plot-crop` | crop | 1,000 | 1,000,000,000 |
| `plot-livestock` | livestock | 1,000 | 1,000,000,000 |
| `plot-metal` | metal | 1,000 | 1,000,000,000 |
| `land-small` | small | 20,250 | 20,250,000,000 |
| `land-medium` | medium | 101,250 | 101,250,000,000 |
| `land-large` | large | 405,000 | 405,000,000,000 |
| `land-prime` | prime | 2,025,000 | 2,025,000,000,000 |
| `land-district` | district | 10,125,000 | 10,125,000,000,000 |

- Token IDs are sequential per class (`"1"`, `"2"`, …). Display ID =
  `class + "-" + token id` (e.g. `plot-crop-1`, `land-small-1`).
- Classes are created lazily on first mint (`EnsureClass`); a fresh chain
  gets all 8 classes from `InitGenesis`.

## 3. Message types (`Msg` service)

| Message | Who | What |
|---|---|---|
| `MsgMintPlot { creator, kind }` | any player | Mints a Plot NFT, charges the plot price in urpo. `kind` ∈ crop, livestock, metal. |
| `MsgMintLand { creator, tier }` | any player | Mints a Land NFT, charges the land price in urpo. `tier` ∈ small, medium, large, prime, district. |
| `MsgRetroactiveMint { authority, recipient, class_id, ref }` | retro_minter or gov authority | Mints an NFT **without payment** (see §5). |
| `MsgRetroactiveMintBatch { authority, mints[] }` | retro_minter or gov authority | Up to 100 retroactive mints in one tx. |
| `MsgTransfer { creator, class_id, token_id, receiver }` | current owner only | Moves an NFT. (Standard `x/nft` `MsgSend` works too — same ledger.) |
| `MsgWithdraw { authority, to, amount_urpo }` | gov authority only | Moves urpo out of the module account (team revenue/fees). |
| `MsgUpdateParams { authority, params }` | gov authority only | Updates prices / fee / collector / retro_minter. |

Response fields for the mints include `class_id`, `token_id`, `price_urpo`,
`fee_urpo`, `net_urpo` so the game/Worker can display the split.

## 4. Fee logic (3% INCLUDED in the price — user decision, 2 Des)

- `fee = floor(price × fee_bps / 10000)` with `fee_bps = 300` (3%).
  `net = price − fee`. Sub-urpo dust stays in `net`.
- Buyer pays the **full price** to the `rponft` module account; the fee
  portion is forwarded to `params.fee_collector` **when set**, otherwise it
  stays in the module account. The net always stays in the module account.
- Examples (verified on-chain):
  - Plot 1,000 RPO → fee 30 RPO + net 970 RPO.
  - Land Small 20,250 RPO → fee 607.5 RPO + net 19,642.5 RPO.
- Counters (paid mints only): `fees_collected_urpo`, `revenue_collected_urpo`
  (see `QueryStats`). Retroactive mints do **not** touch the counters.
- The fee is never charged on top of the price.

## 5. Retroactive-mint mechanism (plots/land bought before this module)

- A plot/land bought before the module existed gets its NFT via
  `MsgRetroactiveMint` / `MsgRetroactiveMintBatch` — **no payment**.
- The minted token records the **current list price** as reference
  (`price_urpo` / `fee_urpo` / `net_urpo`), plus `origin: retroactive`,
  `paid: false`, and a `ref` string (e.g. a game save id, a wallet batch
  id like `armada-batch-042`, or a plot id) so each retro mint is auditable.
- Who may call it:
  1. the gov authority, or
  2. `params.retro_minter` (settable by gov via `MsgUpdateParams`).
- **Bootstrap problem:** gov voting takes 48h, so the module config
  (`Module.retro_minter` in `app/app_config.go`) provides a bootstrap
  retro_minter that applies **only until params are first set on-chain**
  (`GetParams` falls back to defaults with the bootstrap value filled in).
- Testnet bootstrap value: **bob**
  `rpo17n03ec0lw0pn03ducsd2a5uvpgsvt2hlts3vjd` (team test account).
  **Mainnet must set its own operator here (or leave empty for gov-only).**
- Batch cap: 100 mints per tx. The full retroactive run for the 777-wallet
  armada + existing plots is a later phase (game/Worker lists the
  recipients, the operator submits batches).

## 6. Queries (`Query` service)

| Query | What |
|---|---|
| `Params` | Current params (prices, fee_bps, fee_collector, retro_minter). |
| `Token { class_id, token_id }` | One token: live owner + price/fee/net + paid/origin/ref + minted height/time + NFT uri. |
| `TokensByOwner { owner, class_id? }` | All tokens owned by an address (optional class filter), paginated. |
| `TokensByClass { class_id }` | All tokens of one class, paginated. |
| `Balance { owner }` | Per-class NFT counts + total. |
| `Stats` | Per-class supply + `fees_collected_urpo` + `revenue_collected_urpo`. |

## 7. Game / Worker integration points (NOT built in phase 1)

- **Buying a plot/land in the game:** after the player pays (today: RPO
  balance in the Game Bank), the game/Worker builds a `MsgMintPlot` /
  `MsgMintLand` tx for the player to sign in **Keplr** (player pays gas,
  ~0.001 urpo/gas; a mint costs ~117k gas ≈ 117 urpo ≈ 0.000117 RPO).
  The Worker must **not** sign for the player; it only prepares the
  unsigned tx and submits the signed one (or hands it to Keplr).
- **Showing owned NFTs:** `QueryTokensByOwner` (owner = player's `rpo1…`
  address) and `QueryBalance`; display `class_id` + `token_id` + variant.
- **Selling a plot/land:** the team pays RPO **on L1 only**; the player
  bridges to BSC themselves if they want. Transfer of the NFT back to the
  team (or to a buyer) is `MsgTransfer` (or `x/nft` `MsgSend`).
- **Retroactive run:** the Worker lists already-bought plots/land from the
  game DB, the operator submits `MsgRetroactiveMintBatch` (≤100/tx) with
  a `ref` per mint; `QueryTokensByOwner` confirms each wallet received it.
- **CLI reference** (local testnet):
  `rpo-chaind tx rponft mint-plot crop --from <key> --chain-id rpo-testnet-1 --keyring-backend test --gas auto --gas-adjustment 1.5 --gas-prices 0.001urpo -y`
  and `rpo-chaind q rponft tokens-by-owner <rpo1…>`.

## 8. Deferred: BNB/USDT payment path (LATER phase — do not build yet)

- Player pays **BNB or USDT on BSC** → team swaps on the BSC DEX →
  bridges RPO to L1 → mints the NFT to the player's Keplr address
  (`rpo1…`) via a server-side mint (team pays gas, or the mint is
  submitted as a retro-style operator mint with `origin: purchase` and
  `paid: true` — the exact message for this is still to be decided).
- The NFT itself **always lives on L1 Cosmos, never on BSC** (user decision).
- This path needs: a BSC payment receiver + DEX swap + bridge
  (Axelar ITS / Wormhole / self-built lock-mint) + an operator key with a
  minting role. None of that exists in this phase.

## 9. Chain wiring notes (for future upgrades)

- Module wired in `app/app_config.go` (genesis order after `dex`,
  module-account permission, config with bootstrap `retro_minter`) and
  `app/app.go` (`RPONFTKeeper` via depinject; `NFTKeeper` injected into the
  module inputs).
- **Store upgrade:** the module was added after genesis, so its store was
  registered with a one-time `UpgradeStoreLoader` at height **5188**
  (chain's last committed version was 5187). The loader only fires when
  `upgradeHeight == lastVersion+1`. After height 5188 it is a no-op.
  Do not remove it without checking the live chain height.
- Default genesis added to repo `genesis.json` (fresh chains only; the live
  chain got its state from lazy defaults + the store upgrade).
- Gov params untouched: Gov #1 mining params still live
  (Free 6.7 / H1 11.7 / H5 60 / Junior 50 / Mini 88.6 / Lite 168.6 /
  Pro 278.6 / Max 342.9 RPO/day, 10-day contract).

## 10. Verification record (local testnet, chain-id rpo-testnet-1)

Node restarted with the new binary; store upgrade applied at height 5188;
node running at height 5205+ at verification time. Test accounts: bob
`rpo17n03ec0lw0pn03ducsd2a5uvpgsvt2hlts3vjd` (~10M RPO), alice
`rpo1zy4cegm7s60tvt7u9hwt542zm8xlxesvuv6cq7`. Module account:
`rpo15vnzk49ej3rgzq0uh5v7w4cmkx5k80h7lmlyjg`.

| Step | Tx hash | Height | Result |
|---|---|---|---|
| Mint Plot (crop) as bob | `52ABF9D052A0F924D66EF1009888CA9662FF5223BAB1EBF83BF49BB5F665FCC7` | 5197 | code 0; token `plot-crop-1`, owner bob, price 1,000,000,000 / fee 30,000,000 / net 970,000,000 urpo, paid, purchase |
| Mint Land (small) as bob | `A750E54523BE970F771FB522505E79ED6BE4072834087684ABEB5ED0DC925848` | 5198 | code 0; token `land-small-1`, owner bob, price 20,250,000,000 / fee 607,500,000 / net 19,642,500,000 urpo, paid, purchase |
| Transfer `plot-crop-1` bob → alice | `DFF34E4B5010C265A7FA36B7C9114051F7A87F5FF7B1613F5B7DF40EF2FB0B3E` | 5201 | code 0; owner now alice; provenance (price/fee/paid/origin) preserved |
| Retroactive mint `plot-livestock-1` → alice, ref `armada-test-001` (from bob) | `A8C2518D651E23CAF411984F5327A9AABCE07DA46515BE340AB320650FFE5F1E` | 5203 | code 0; owner alice, origin retroactive, paid false, ref recorded; **no payment** (stats + module balance unchanged) |

Fee-split proof after the two paid mints:
- `QueryStats`: `fees_collected_urpo = 637,500,000` (30 + 607.5 RPO),
  `revenue_collected_urpo = 20,612,500,000` (970 + 19,642.5 RPO).
- Module account balance: `21,250,000,000 urpo` = 21,250 RPO
  (both prices in full: fees + revenue).
- Bob's balance fell by exactly 21,250 RPO + 351 urpo gas (4 txs).
- Supplies: `plot-crop` 1, `plot-livestock` 1, `land-small` 1, others 0.

Unit tests: `x/rponft/types` — fee split (all 8 prices), price lookup,
class IDs, default-params validation (all pass).

## 11. Open items / decisions needing user confirmation

1. **Fee destination:** `fee_collector` is currently empty, so fees stay in
   the module account with the net. Confirm the collector address (team
   wallet?) or keep fees in the module account and withdraw via
   `MsgWithdraw` (gov only).
2. **Retro_minter for mainnet:** the testnet bootstrap is bob. Mainnet must
   set its own operator address in `app_config.go` (or leave empty for
   gov-only retro-mints). Confirm the mainnet operator.
3. **Class naming:** classes are `plot-crop` / `plot-livestock` /
   `plot-metal` / `land-small` … `land-district`. Confirm these display
   names (they are on-chain and cannot be renamed cheaply later).
4. **Game/Worker integration** (§7) — not built yet.
5. **BNB/USDT payment path** (§8) — not built yet.
6. **Full retroactive run** for the 777-wallet armada + existing plots —
   mechanism tested on 1 wallet only; the full run is a later phase.
7. **NFT metadata/URI:** tokens currently have an empty URI. Decide
   whether plot/land NFTs carry an image/metadata URI (and where it is
   hosted) before mainnet.
