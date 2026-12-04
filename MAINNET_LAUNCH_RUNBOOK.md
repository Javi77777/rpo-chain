# RPO Mainnet L1 — Launch Runbook (rpo-mainnet-1)

Target: mainnet bisa dicoba jam 19:00 WIB 5 Des 2026. L1-first; vault BSC + WD
menyusul begitu BNB ada (bukan blocker).

## Yang SUDAH siap (5 Des 2026, diverifikasi)

- Script setup: `scripts/altare-mainnet-setup.sh` (remote main `52acd9aaf`).
  Genesis dibuat FRESH di server (chain-id `rpo-mainnet-1`, alokasi SAMA
  seperti testnet — ekonomi FREEZE): pool 500M, team 290M + 5.000 USDT,
  validator 10M (1M bonded). Diverifikasi lokal: genesis valid, node
  producing blocks (height 16, catching_up false), 1 validator bonded,
  pool module account = 500M.
- Script proxy: `scripts/altare-mainnet-proxy.sh` (nginx /rpc/ + /api/).
- Wallet config: `rpo-chain.js` di rpo-mining (remote `f5c4463`, deploy
  Pages live) — mainnet config SUDAH ada tapi NONAKTIF; testnet tetap aktif.
- Testnet TIDAK tersentuh: masih jalan (height 1317 saat cek terakhir).

## POOL FIX (penting — jangan "diperbaiki" kembali)

Testnet mendanai akun bernama `rpo107r56aq3adcawrnjzx5q0zrhfdd74rrfh97wwh`
dengan 500M, TAPI modul mining membayar klaim DARI MODULE ACCOUNT-nya
(`rpo19fkjpptakae3musl0yfx979cn5vmu4dys4xw40`, sha256("mining")[:20] —
terverifikasi cocok dengan akun modul gov). Di testnet module account = 0,
jadi klaim akan gagal (ErrInsufficientPool). Mainnet mendanai MODULE
ACCOUNT langsung dengan 500M. Jumlah sama — hanya alamatnya yang benar.

## Langkah 1 — Jalankan setup di konsol web Altare (browser task, CLOUD)

Server: rpo-node, ID `47c676f0-0463-42ec-a6e0-95cbf5718d46`.
Konsol: https://console.altare.gg/server/47c676f0-0463-42ec-a6e0-95cbf5718d46/console

JANGAN klik "Recover on new node". JANGAN reboot dulu (lihat Langkah 2).

Paste di konsol (root), JALANKAN DARI FILE (jangan curl|bash):

```
curl -sSL https://raw.githubusercontent.com/Javi77777/rpo-chain/main/scripts/altare-mainnet-setup.sh -o /tmp/altare-mainnet-setup.sh
bash /tmp/altare-mainnet-setup.sh
```

Script akan: install dep + Go 1.26, pull repo + build binary terbaru
(double-claim hardening + base_uri mainnet), buat key validator + team
FRESH, buat genesis, jalankan node (P2P 26666 / RPC 26667 / REST 1318),
verifikasi, tambah cron @reboot.

**SIMPAN MNEMONIC** yang tampil di konsol (validator + team) ke file aman
mode 600 — JANGAN tampilkan di chat. Alamat validator/team BARU akan
terlihat di output script (bukan alamat testnet).

Verifikasi di akhir script: mainnet height naik + catching_up false,
pool module account = 500000000000000 urpo, DAN testnet masih jalan
(height 26657 tetap naik).

## Langkah 2 — Alokasi port publik (butuh BOLTS — kemungkinan blocker)

Mainnet butuh 1 slot port publik baru (11,25 bolts). Saldo tim TERAKHIR
2,08 bolts (sesudah beli slot testnet) — KEMUNGKINAN KURANG. User perlu
top-up bolts dulu, ATAU mainnet jalan dulu tanpa port publik (node
producing blocks, tapi wallet belum bisa connect dari browser).

Di panel Altare: beli 1 slot, catat port publik yang dialokasikan
(misal 25742). JANGAN sentuh alokasi testnet (25741).

## Langkah 3 — Proxy nginx mainnet (browser task, sesudah port dialokasikan)

Di konsol yang sama:

```
PUBLIC_PORT=<port-dari-Langkah-2> bash ~/rpo-chain/scripts/altare-mainnet-proxy.sh
```

Verifikasi: `http://sg-sgp05.altare.global:<PORT>/rpc/status` jawab
chain `rpo-mainnet-1`, dan `/api/cosmos/bank/v1beta1/supply` jawab.

CATATAN: alokasi baru aktif hanya sesudah Power → Restart. Restart akan
mematikan node + nginx yang di-start manual — jalankan ulang keduanya
sesudah restart (node: langkah 7 di setup script; nginx: `nginx`).
Auto-start @reboot (cron) sudah dipasang script setup untuk node mainnet.

## Langkah 4 — Flip wallet config ke mainnet (sesudah proxy publik terverifikasi)

Di `~/workspace/rpo-mining/rpo-chain.js`:
1. Isi `RPO_CHAIN_MAINNET.rpc` + `.rest` dengan URL publik Langkah 3.
2. Ubah SATU baris `var RPO_CHAIN = RPO_CHAIN_TESTNET;` menjadi
   `var RPO_CHAIN = RPO_CHAIN_MAINNET;`.
3. Tes (wallet/index/nft/bank/holder/pay/refcomm), commit, push
   (push-stack-api.py), deploy Pages, verifikasi live.

JANGAN flip sebelum proxy publik terverifikasi — wallet akan gagal connect.

## Yang masih butuh user

- **Top-up bolts Altare** untuk slot port publik mainnet (11,25 bolts;
  saldo 2,08) — ATAU setujui mainnet jalan dulu tanpa akses publik.
- **BNB untuk vault BSC + WD** (~0,01–0,02) — menyusul, bukan blocker L1.

## Flag / catatan (bukan blocker launch)

- **Rate mining on-chain ≠ rate web.** Modul mining mainnet memakai
  DEFAULT KODE (Free 67/10 hari, Junior 500, Mini 886, Lite 1686,
  Pro 2786, Max 3429) — SAMA seperti testnet. Web/Worker memakai rate
  retune 4 Des (Free 357, H1 417, Junior 417, Mini 476, Pro 556).
  Ini kondisi testnet juga; FREEZE melarang ubah angka. Kalau user mau
  rate on-chain = rate web, itu keputusan gov (proposal UpdateParams)
  di mainnet — BUKAN bagian launch ini.
- **base_uri NFT mainnet** sudah bootstrap `https://repomining.pages.dev/nft/`
  (commit 5e8e211, ikut di binary terbaru). retro_minter kosong (gov-only).
- **Validator/team key mainnet FRESH** (dibuat di server saat setup).
  JANGAN pakai ulang key testnet (readme melarang).
- **Explorer mainnet** belum dibuat (testnet: rpo-testnet-explorer.pages.dev).
  Buat sesudah mainnet + proxy publik jalan (Ping.pub chain config baru).
- Node mainnet TIDAK auto-start nginx-nya (cron @reboot hanya untuk node);
  pastikan nginx ikut jalan sesudah restart (atau tambah ke cron).
