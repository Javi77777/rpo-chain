# RPO L1 NFT Module (`x/rponft`) — Phase 1: Chain Module Only

Status: **implemented + verified end-to-end on the local testnet** (2 Des 2026, ~17:20 WIB).
**Metadata/URI added 2 Des ~17:40 WIB** (`base_uri` param, testnet live —
see §12/§13). **All 4 launch decisions recorded (§12)** — user delegated
all four to Merlin on 2 Des 2026.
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
- **Store upgrade (REMOVED 2026-12-05):** the module was added after
  genesis, so its store was originally registered with a one-time
  `UpgradeStoreLoader` at height **5188**. That loader was removed from
  `app/app.go` on 2026-12-05 because the rponft store already exists in
  the DB of both live chains (mainnet: from genesis; testnet: added by
  the recovery binary at height 3159), so it served no purpose — and it
  was a brick risk: it only fires at node startup when
  `lastVersion+1 == 5188`, and then IAVL rejects the load ("initial
  version set to 5188, but found earlier version 1"), so a restart
  landing exactly on lastVersion 5187 would have made the node
  unstartable. Crossing height 5188 while running was always harmless
  (the loader is only consulted at startup). No store upgrade is needed
  for rponft anymore.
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

### 10b. Metadata/URI verification (2 Des 2026, ~17:40 WIB)

- `base_uri` added as params field 7 (proto) + module-config bootstrap
  field 3. Unit tests: `TestTokenURI` (empty base → `""`, all 8 classes,
  missing trailing slash tolerated) + `TestBaseURIValidation` (all pass).
- Node restarted with the rebuilt binary (height 5371 → 5374, clean log).
  Effective params now show
  `base_uri: https://javi77777.github.io/rpo-mining/nft/` (bootstrap; fee
  300 bps and retro_minter bob unchanged).
- E2E mint: `plot-metal-1` as bob, tx
  `36E5330767B1554F95DED4AC1B49EA1EB9B610E361F492C2E21AE227E2FE808E`
  (height 5378, code 0), minted height 5377. Token query returns
  `uri: https://javi77777.github.io/rpo-mining/nft/plot-metal-1.json`
  (price 1,000 RPO / fee 30 / net 970, paid, purchase). Fee split intact.
- Metadata files generated in `~/workspace/rpo-mining/nft/`:
  `gen-metadata.mjs` (generator for any future token), JSON for the 4
  existing tokens (`plot-crop-1`, `land-small-1`, `plot-livestock-1`
  retroactive/ref `armada-test-001`, `plot-metal-1`), 8 per-class SVGs in
  `nft/img/`. All 4 JSONs validated (name, description, image URL,
  attributes: Class/Type/Variant/Price/Fee/Origin [+Ref]).
- Gov proposal **#2** (expedited) submitted by alice to set `base_uri`
  on-chain durably (same value, all other params preserved):
  submit tx `234AFA9F298ECEA64A8BF0A51C5743CF7B94588B3060415E07C0060628C304B1`
  (height 5390, code 0). A duplicate submission (#3) was cancelled by alice
  (tx `0722C688C416AAF08E6618EDFD6E924BD00B42AF4C8081FC70D1AF60B601E73A`,
  code 0). Alice voted yes (tx
  `E362B8031C8EF4BD077F86B353C1DDD043EFD1490A6F3D1969459A6027D96B4D`,
  code 0); tally yes 1,000,000,000,000 urpo / no 0 / veto 0. Voting ends
  **2026-12-03T10:23:34Z** (17:23 WIB); passes on 100% yes (expedited
  threshold 66.7%). After it passes, stored params take over and the
  config bootstrap becomes inert.
- NOTE: tokens minted BEFORE `base_uri` was set (`plot-crop-1`,
  `land-small-1`, `plot-livestock-1`) keep an **empty on-chain URI** — the
  URI is written at mint time and `x/nft` has no update-URI path. Their
  metadata JSON files exist on the site; the game/Worker must derive the
  URL as `base_uri + display-id + ".json"` for those three tokens.

## 11. Open items (remaining)

1. **Game/Worker integration** (§7) — not built yet.
2. **BNB/USDT payment path** (§8) — not built yet.
3. **Full retroactive run** for the 777-wallet armada + existing plots —
   mechanism tested on 1 wallet only; the full run is a later phase.
4. **Gov proposal #2** (set `base_uri` on-chain) — voting ends
   2026-12-03T10:23:34Z; confirm it passes and stored params show the
   value (then the config bootstrap is inert).
5. **Metadata files live on Pages** — `nft/` is committed locally in
   `rpo-mining` but NOT yet pushed (a replicate-push was running when it
   was committed); the on-chain URIs 404 until the next push lands.
   Verify `https://javi77777.github.io/rpo-mining/nft/plot-metal-1.json`
   resolves after the push.

## 12. Launch decisions (decided 2 Des 2026 — user delegated all 4 to Merlin)

1. **Fee destination: EMPTY — fees stay in the module account.**
   `fee_collector` stays `""`; the 3% fee accumulates in the module
   account with the net and is withdrawn via gov-only `MsgWithdraw`.
   Rationale: no team wallet was designated, and keeping the fee on-chain
   is auditable (counters `fees_collected_urpo` / `revenue_collected_urpo`
   + module balance). A collector can be set later by gov at any time.
   No code change.
2. **Retro_minter for mainnet: EMPTY (gov-only).** Mainnet `app_config.go`
   leaves `RetroMinter` empty; only the gov authority can retro-mint.
   Rationale: no operator wallet was designated, and retro-minting is a
   privileged action (it mints NFTs for free) — it should not rest on a
   single hard-coded key. For the 777-wallet retroactive run: set
   `retro_minter` temporarily via a gov proposal, run the batches, then
   unset it via another proposal (or leave it set until the run finishes
   and unset it after). Testnet bootstrap (bob) is unchanged.
   No code change.
3. **Class names: KEEP as-is.** `plot-crop` / `plot-livestock` /
   `plot-metal` / `land-small` / `land-medium` / `land-large` /
   `land-prime` / `land-district`. Rationale: they are already on-chain,
   short, self-describing, and match the game vocabulary (plot kinds +
   land tiers). Renaming later would need a migration. No code change.
4. **Metadata/URI: YES — JSON per token on the RPO site, base URI in
   params.** See §13. Implemented 2 Des 2026.

## 13. Metadata / URI design (`base_uri`)

- **Params field:** `base_uri` (string, proto field 7, default `""`).
  Validation: empty, or an absolute `http(s)` URL (max 256 chars).
  Updatable by gov via `MsgUpdateParams` like any other param.
- **URI construction** (`Params.TokenURI`, `x/rponft/types/params.go`):
  `base_uri + <class-id>-<token-id> + ".json"` — e.g.
  `https://javi77777.github.io/rpo-mining/nft/plot-metal-1.json`.
  A missing trailing slash on `base_uri` is tolerated. Empty `base_uri`
  → empty URI (previous behavior preserved).
- **Where the URI is written:** `Keeper.MintToken` reads the effective
  params and sets the `x/nft` token's `Uri` at mint time. The URI is
  immutable afterwards (no update path in `x/nft`); changing `base_uri`
  later only affects NEW mints. Pre-`base_uri` tokens keep an empty
  on-chain URI (§10b) — the game/Worker derives their URL from
  `base_uri` + display id.
- **Bootstrap (testnet activation):** the module config
  (`app/app_config.go`, `rponftmodulev1.Module.base_uri`, proto field 3)
  provides a bootstrap value, exactly like the existing `retro_minter`
  bootstrap. `GetParams` fills it in only while no params are stored
  on-chain; once gov sets params, the stored value wins. This is how the
  testnet got its `base_uri` the same day despite the 48h (24h expedited)
  gov voting period. **Mainnet:** leave the config empty (or set the
  custom domain's `nft/` URL) and set the on-chain value via gov.
- **Testnet base URI:** `https://javi77777.github.io/rpo-mining/nft/`.
  **Mainnet base URI:** TBD once the custom domain is chosen — it must
  be `https://<custom-domain>/nft/` (same `nft/` layout, same files).
- **Metadata files** (`~/workspace/rpo-mining/nft/`, committed locally,
  push pending — see §11.5):
  - `gen-metadata.mjs` — generator + class table (prices/fees mirror the
    on-chain params). CLI: `node gen-metadata.mjs <class-id> <token-id>
    [origin] [ref]`; `--known` regenerates the 4 existing tokens.
  - `<class-id>-<token-id>.json` per token: `name` (e.g. `REPO Metal
    Plot #1`), `description`, `image` (absolute URL to `nft/img/`),
    `attributes` (Class, Type, Variant, Price (RPO), Fee (RPO), Origin,
    Ref when present). OpenSea-compatible shape.
  - `img/<class-id>.svg` — one 400×400 SVG per class (gradient tile,
    class letter, name; land tiers show 1–5 bars). Placeholder art for
    testnet; final art is still an open decision (see below).
- **Still open for the user:** (a) final NFT artwork — the current SVGs
  are simple placeholder tiles; (b) the mainnet base URI once the custom
  domain is chosen (then the same `nft/` files move under that domain
  and gov sets the new `base_uri`).
