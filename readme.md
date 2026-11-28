# RPO Chain — L1 Testnet (Cosmos SDK)

RPO Chain adalah blockchain Layer 1 mandiri berbasis Cosmos SDK untuk token **RPO**.
Repo ini berisi source code chain + genesis testnet.

**Status: TESTNET LOKAL — sedang jalan di VM (single validator), belum public,
belum ada peer/seed publik.**

## Ringkasan

- Chain ID: `rpo-testnet-1`
- Token native: **RPO** — denom on-chain `urpo`, 1 RPO = 1.000.000 urpo
- Prefix alamat: `rpo` (contoh: `rpo1...`)
- Stack: Cosmos SDK v0.50.11, CometBFT, Ignite CLI v28.7.0, Go 1.27.4
- Block time: ~5 detik
- Validator: 1 (single-validator testnet)
- RPC: http://127.0.0.1:26657 — REST API: http://127.0.0.1:1317

## Tokenomics (genesis)

Total supply genesis: **500.000.000 RPO** (500.000.000.000.000 urpo).

| Alokasi | Jumlah | % |
|---|---|---|
| Mining emission | 10.000.000 RPO | 2% |
| Reserve (top-up mining) | 340.000.000 RPO | 68% |
| Ekosistem | 100.000.000 RPO | 20% |
| Tim (locked) | 50.000.000 RPO | 10% |

Perubahan 29 Nov 2026: jatah mining dikurangi 350 jt → 10 jt RPO — sisanya
340 jt RPO dipindah ke akun `reserve` (cadangan untuk top-up mining nanti
kalau kurang). Total supply tetap 500.000.000 RPO.

Pembagian akun genesis (semua key FRESH, dibuat khusus untuk chain ini,
bukan reuse wallet mana pun):

| Akun | Alamat | Saldo genesis |
|---|---|---|
| Validator `alice` | `rpo1zy4cegm7s60tvt7u9hwt542zm8xlxesvuv6cq7` | 5.000.000 RPO |
| Faucet `bob` | `rpo17n03ec0lw0pn03ducsd2a5uvpgsvt2hlts3vjd` | 5.000.000 RPO |
| Mining pool `mining` | `rpo107r56aq3adcawrnjzx5q0zrhfdd74rrfh97wwh` | 10.000.000 RPO |
| Reserve `reserve` | `rpo1qrrp347x6ke7fzf6z2tlrqpywn7rrkq86xh5wt` | 340.000.000 RPO |
| Tim `team` | `rpo1u5rdd772rc4m8uapetg9sh7pshtgka3mpyghge` | 50.000.000 RPO |
| Ekosistem `ecosystem` | `rpo1y0t8fl5x4gg0fln8wt863uuplfkjy8sa0ujnk6` | 90.000.000 RPO |

- Validator: `rpovaloper1zy4cegm7s60tvt7u9hwt542zm8xlxesvalfjrs`
  (self-delegasi 100.000 RPO dari akun `alice`).
- Jatah `alice` + `bob` diambil dari alokasi ekosistem (20% = 100 jt RPO:
  5 jt + 5 jt + 90 jt cadangan ekosistem).
- Jatah tim bersifat locked — di testnet ini berupa akun biasa; vesting/lock
  belum ditegakkan on-chain (diatur saat mainnet).

Catatan: modul mint di-set inflasi 0 (`inflation_min`/`inflation_max` = 0),
jadi supply tidak bertambah dari staking — total tetap 500.000.000 RPO.
Staking reward di testnet ini praktis hanya dari fee transaksi.

## Menjalankan testnet

### 1. Build

Butuh Go 1.27.4+. Dari root repo:

```bash
GOMAXPROCS=2 GOGC=20 go build -p 1 -ldflags "-s -w" \
  -o $HOME/rpo-chain/bin/rpo-chaind ./cmd/rpo-chaind
```

Catatan: di mesin RAM kecil pakai `-p 1` supaya tidak OOM. Dua perbaikan kecil
dari hasil scaffold Ignite sudah termasuk di repo ini: hapus import tak terpakai
di `cmd/rpo-chaind/cmd/commands.go` dan placeholder `docs/static/openapi.yml`
(file OpenAPI asli bisa dibuat ulang dengan `ignite generate openapi` setelah
proto tooling terpasang).

### 2. Data chain (sudah dibuat saat setup awal)

Data node ada di `~/.rpo-chain` (genesis, validator key, keyring test).
Kalau mulai dari nol di mesin baru: `rpo-chaind init rpo-validator-1
--chain-id rpo-testnet-1 --home ~/.rpo-chain`, lalu buat key + genesis
account + gentx sesuai `genesis.json` di repo ini, lalu `collect-gentxs` dan
`validate-genesis`.

### 3. Start

```bash
./run-testnet.sh
# atau manual:
rpo-chaind start --home ~/.rpo-chain \
  --api.enable --api.address tcp://127.0.0.1:1317 \
  --rpc.laddr tcp://127.0.0.1:26657
```

Node harus tetap jalan — kalau VM restart, jalankan lagi perintah di atas.

## Verifikasi

```bash
curl -s http://127.0.0.1:26657/status \
  | jq '.result | {chain: .node_info.network, height: .sync_info.latest_block_height}'
curl -s http://127.0.0.1:1317/cosmos/bank/v1beta1/supply | jq .
curl -s http://127.0.0.1:1317/cosmos/bank/v1beta1/balances/<alamat-rpo> | jq .
```

Terverifikasi saat setup awal (29 Nov 2026): chain `rpo-testnet-1` produksi blok
(height 7 → 11 dalam 20 detik, lalu 15), total supply 500.000.000.000.000 urpo,
1 validator BONDED, dan transfer test 1 RPO dari `bob` ke `alice` berhasil
(tx `063B23449D7D041E57C1A4213D8238F7E2C639C7CB28FFB258B42E08C18ED0FA`).

## Faucet test RPO (manual)

Tidak ada faucet otomatis. Kirim test RPO dari akun `bob` (faucet):

```bash
rpo-chaind tx bank send bob <alamat-rpo-tujuan> 1000000urpo \
  --chain-id rpo-testnet-1 --home ~/.rpo-chain --keyring-backend test \
  --gas auto --gas-adjustment 1.5 --fees 1000urpo -y
```

(1.000.000 urpo = 1 RPO. Gas minimum node: 0.001urpo.)

## Keamanan

- Semua key di `~/.rpo-chain` adalah key TESTNET yang dibuat fresh khusus
  chain ini — jangan pernah pakai di mainnet, dan jangan pakai ulang alamat
  wallet lain.
- Jangan commit key/mnemonic ke repo. Repo ini hanya berisi source + genesis
  publik (alamat + pubkey saja).
- Chain belum public: tanpa seed node, tanpa peer publik, tanpa domain.

## File penting

- `genesis.json` — genesis testnet yang sedang jalan (`rpo-testnet-1`)
- `run-testnet.sh` — start node single-validator
- `config.yml` — konfigurasi Ignite (scaffold)
