#!/usr/bin/env bash
# RPO Chain — MAINNET L1 setup for the Altare VM (Ubuntu 24.04).
# L1-first mainnet: chain-id rpo-mainnet-1. Vault BSC + WD follow once BNB exists.
#
# SAME allocations as the public testnet (economy FREEZE — no numbers changed):
#   mining pool 500M RPO | team 290M RPO + 5,000 USDT | validator 10M RPO (1M bonded).
#   Total L1: 800M RPO + 5,000 USDT (the other 200M RPO lives as BEP-20 on BSC).
#
# POOL FIX vs testnet (do NOT "fix" this back): the mining module pays
# rewards FROM ITS MODULE ACCOUNT (x/mining keeper PoolBalance +
# SendCoinsFromModuleToAccount). The testnet setup funded the NAMED pool
# account rpo107r56aq3adcawrnjzx5q0zrhfdd74rrfh97wwh with 500M, but that is
# NOT the module account — the module account is
# rpo19fkjpptakae3musl0yfx979cn5vmu4dys4xw40 (sha256("mining")[:20], verified
# against the gov module account rpo10d07y265gmmuvt4z0w9aw880jnsr700jlpv64g).
# On testnet the module account holds 0, so claims would fail with
# ErrInsufficientPool. Mainnet funds the MODULE account directly, so claims
# work. Same 500M amount — only the address is corrected.
#
# SAFETY: this script NEVER touches the running testnet node.
#   - different home:   $HOME/.rpo-chain-mainnet (testnet: $HOME/.rpo-chain)
#   - different ports:  P2P 26666 / RPC 26667 / REST 1318
#                       (testnet: P2P 26656 / RPC 26657 / REST 1317)
#   - NO blanket `pkill -f rpo-chaind` (that would kill testnet). Only a
#     mainnet-home process is stopped, if one is running.
#   - fresh validator + team keys (NEVER reuse testnet keys — readme:
#     testnet keys must never be used on mainnet).
#
# Run as root on the Altare VM (paste into the web console):
#   curl -sSL https://raw.githubusercontent.com/Javi77777/rpo-chain/main/scripts/altare-mainnet-setup.sh -o /tmp/altare-mainnet-setup.sh
#   bash /tmp/altare-mainnet-setup.sh
# (Do NOT pipe curl|bash — run from the saved file so a failure mid-script
#  does not leave a half-run state, same lesson as the testnet setup.)
#
# Public RPC/REST: the node below listens on internal ports only. A public
# port allocation (Altare panel, 1 slot = 11.25 bolts) + nginx reverse proxy
# are a SEPARATE step — run scripts/altare-mainnet-proxy.sh once the panel
# shows the allocated public port, and pass it as PUBLIC_PORT.
set -e
export TMPDIR=${TMPDIR:-$HOME/tmp}; mkdir -p "$TMPDIR"
CHAIN_ID="rpo-mainnet-1"
HOME_DIR="$HOME/.rpo-chain-mainnet"
BIN="$HOME/rpo-chain/bin/rpo-chaind"
POOL_MODULE="rpo19fkjpptakae3musl0yfx979cn5vmu4dys4xw40"   # x/mining module account (see header)
P2P_PORT=26666
RPC_PORT=26667
REST_PORT=1318

echo "== 0. Sanity: testnet must keep running =="
TESTNET_HEIGHT=$(curl -s -m 10 http://localhost:26657/status 2>/dev/null | grep -o '"latest_block_height":"[0-9]*"' | grep -o '[0-9]*' || echo "0")
echo "testnet height (must be > 0, do NOT proceed if the node is down because of us): $TESTNET_HEIGHT"

echo "== 1. Dependencies =="
apt-get update -qq && apt-get install -y -qq git curl jq build-essential ufw > /dev/null 2>&1 || true

echo "== 2. Go 1.26 =="
if ! go version 2>/dev/null | grep -q "go1.26"; then
  curl -sSL -o /tmp/go1.26.0.linux-amd64.tar.gz https://go.dev/dl/go1.26.0.linux-amd64.tar.gz
  rm -rf /usr/local/go && tar -C /usr/local -xzf /tmp/go1.26.0.linux-amd64.tar.gz
  export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin
  echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
fi
go version

echo "== 3. Clone + build rpo-chain (latest main: double-claim hardening + mainnet base_uri) =="
if [ -d "$HOME/rpo-chain/.git" ]; then
  cd "$HOME/rpo-chain" && git pull --ff-only || git fetch origin && git reset --hard origin/main
else
  git clone https://github.com/Javi77777/rpo-chain.git "$HOME/rpo-chain"
  cd "$HOME/rpo-chain"
fi
git log --oneline -1
mkdir -p "$HOME/rpo-chain/bin"
go build -o "$BIN" ./cmd/rpo-chaind
"$BIN" version

echo "== 4. Fresh MAINNET genesis (skipped if already initialized) =="
if [ ! -f "$HOME_DIR/config/genesis.json" ]; then
  "$BIN" init rpo-validator-1 --chain-id "$CHAIN_ID" --home "$HOME_DIR" > /dev/null
  echo "--- SAVE THESE MNEMONICS NOW (validator + team keys, MAINNET — fresh, never reuse testnet) ---"
  "$BIN" keys add validator --keyring-backend test --home "$HOME_DIR" 2>&1 | tee /tmp/rpo-mainnet-validator-key.txt
  "$BIN" keys add team --keyring-backend test --home "$HOME_DIR" 2>&1 | tee /tmp/rpo-mainnet-team-key.txt
  echo "--- (mnemonics also saved to /tmp/rpo-mainnet-validator-key.txt and /tmp/rpo-mainnet-team-key.txt) ---"
  VAL_ADDR=$("$BIN" keys show validator -a --keyring-backend test --home "$HOME_DIR")
  TEAM_ADDR=$("$BIN" keys show team -a --keyring-backend test --home "$HOME_DIR")
  echo "validator: $VAL_ADDR"
  echo "team:      $TEAM_ADDR"
  echo "pool (x/mining module account): $POOL_MODULE"
  # 10M RPO = 10,000,000,000,000 urpo; 290M = 290,000,000,000,000; 500M = 500,000,000,000,000
  "$BIN" genesis add-genesis-account "$VAL_ADDR" 10000000000000urpo --home "$HOME_DIR" --keyring-backend test
  "$BIN" genesis add-genesis-account "$TEAM_ADDR" 290000000000000urpo,5000000000uusdt --home "$HOME_DIR" --keyring-backend test
  "$BIN" genesis add-genesis-account "$POOL_MODULE" 500000000000000urpo --home "$HOME_DIR"
  # Denom fix (same as testnet): genesis defaults use "stake" in 5 places
  # (staking bond_denom, mint, gov min_deposit + expedited, crisis) — must be urpo.
  sed -i 's/"stake"/"urpo"/g' "$HOME_DIR/config/genesis.json"
  "$BIN" genesis gentx validator 1000000000000urpo --chain-id "$CHAIN_ID" --home "$HOME_DIR" --keyring-backend test
  "$BIN" genesis collect-gentxs --home "$HOME_DIR"
  "$BIN" genesis validate-genesis --home "$HOME_DIR"
  echo "genesis OK"
else
  echo "genesis already exists — skipping init/keys/funding (delete $HOME_DIR to redo)"
fi

echo "== 5. Config (RPC/REST on 0.0.0.0, CORS on, mainnet ports) =="
sed -i "s|laddr = \"tcp://127.0.0.1:$RPC_PORT\"|laddr = \"tcp://0.0.0.0:$RPC_PORT\"|" "$HOME_DIR/config/config.toml" || true
sed -i "s|laddr = \"tcp://127.0.0.1:26657\"|laddr = \"tcp://0.0.0.0:$RPC_PORT\"|" "$HOME_DIR/config/config.toml"
sed -i "s|laddr = \"tcp://0.0.0.0:26656\"|laddr = \"tcp://0.0.0.0:$P2P_PORT\"|" "$HOME_DIR/config/config.toml"
sed -i "s|laddr = \"tcp://127.0.0.1:26656\"|laddr = \"tcp://0.0.0.0:$P2P_PORT\"|" "$HOME_DIR/config/config.toml"
sed -i "s|address = \"tcp://localhost:1317\"|address = \"tcp://0.0.0.0:$REST_PORT\"|" "$HOME_DIR/config/app.toml"
sed -i "s|address = \"tcp://127.0.0.1:1317\"|address = \"tcp://0.0.0.0:$REST_PORT\"|" "$HOME_DIR/config/app.toml"
sed -i 's|enabled-unsafe-cors = false|enabled-unsafe-cors = true|' "$HOME_DIR/config/app.toml"
# minimum-gas-prices must not be empty (same fix as testnet)
if grep -q 'minimum-gas-prices = ""' "$HOME_DIR/config/app.toml"; then
  sed -i 's|minimum-gas-prices = ""|minimum-gas-prices = "0.0001urpo"|' "$HOME_DIR/config/app.toml"
fi
grep -E "laddr|minimum-gas-prices" "$HOME_DIR/config/config.toml" "$HOME_DIR/config/app.toml" | grep -E "2666|26667|1318|0.0001" || true

echo "== 6. Firewall (mainnet ports only — testnet ports untouched) =="
ufw allow $P2P_PORT/tcp > /dev/null 2>&1 || true
ufw allow $RPC_PORT/tcp > /dev/null 2>&1 || true
ufw allow $REST_PORT/tcp > /dev/null 2>&1 || true

echo "== 7. Start MAINNET node (testnet process is never touched) =="
# Stop ONLY a mainnet-home process, if one is running.
pkill -f "rpo-chaind.*rpo-chain-mainnet" || true
sleep 2
nohup "$BIN" start --home "$HOME_DIR" --api.enable --api.address tcp://0.0.0.0:$REST_PORT --rpc.laddr tcp://0.0.0.0:$RPC_PORT > "$HOME/rpo-chain-mainnet.log" 2>&1 &
sleep 12
echo "== 8. Verify =="
curl -s -m 10 http://localhost:$RPC_PORT/status | jq -r '"height: \(.result.sync_info.latest_block_height) catching_up: \(.result.sync_info.catching_up) chain: \(.result.node_info.network)"' || echo "MAINNET RPC not responding yet — check $HOME/rpo-chain-mainnet.log"
curl -s -m 10 "http://localhost:$REST_PORT/cosmos/bank/v1beta1/balances/$POOL_MODULE" | jq -r '.balances[] | "\(.denom): \(.amount)"' || true
echo "--- testnet still running? ---"
curl -s -m 10 http://localhost:26657/status | jq -r '"testnet height: \(.result.sync_info.latest_block_height) chain: \(.result.node_info.network)"' || echo "WARNING: testnet RPC not responding!"

echo "== 9. Auto-start on reboot (mainnet only — testnet entry untouched) =="
CRON_LINE="@reboot sleep 10; $BIN start --home $HOME_DIR --api.enable --api.address tcp://0.0.0.0:$REST_PORT --rpc.laddr tcp://0.0.0.0:$RPC_PORT >> $HOME/rpo-chain-mainnet.log 2>&1"
( crontab -l 2>/dev/null | grep -v "rpo-chain-mainnet" ; echo "$CRON_LINE" ) | crontab -
echo "cron @reboot added for mainnet (nginx auto-start is a separate step — see proxy script note)."
PUBIP=$(curl -s -m 10 ifconfig.me || echo "unknown")
echo "PUBLIC IP: $PUBIP"
echo "MAINNET RPC (internal):  http://$PUBIP:$RPC_PORT"
echo "MAINNET REST (internal): http://$PUBIP:$REST_PORT"
echo "NEXT: allocate a public Altare port for mainnet, then run scripts/altare-mainnet-proxy.sh with PUBLIC_PORT=<allocated>."
echo "DONE — save the validator + team mnemonics above before closing this console."
