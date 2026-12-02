#!/usr/bin/env bash
# RPO Chain — public testnet setup for the Altare VM (Ubuntu 24.04).
# Fresh chain with FINAL params baked in (code defaults, commit 80c2803):
# 10-day contracts, final rates/rents at $0.0007/RPO, pool 500M RPO.
# Genesis allocation (L1 total 800M RPO; the other 200M lives as BEP-20 on BSC):
#   mining pool (module account) 500M | team key 290M | validator key 10M (1M bonded).
# Run as root on the Altare VM (one line, paste into the web console):
#   curl -sSL https://raw.githubusercontent.com/Javi77777/rpo-chain/main/scripts/altare-public-setup.sh | bash
set -e
export TMPDIR=${TMPDIR:-$HOME/tmp}; mkdir -p "$TMPDIR"
CHAIN_ID="rpo-testnet-1"
HOME_DIR="$HOME/.rpo-chain"
BIN="$HOME/rpo-chain/bin/rpo-chaind"
POOL="rpo107r56aq3adcawrnjzx5q0zrhfdd74rrfh97wwh"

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

echo "== 3. Clone + build rpo-chain =="
if [ -d "$HOME/rpo-chain/.git" ]; then
  cd "$HOME/rpo-chain" && git pull --ff-only || git fetch origin && git reset --hard origin/main
else
  git clone https://github.com/Javi77777/rpo-chain.git "$HOME/rpo-chain"
  cd "$HOME/rpo-chain"
fi
mkdir -p "$HOME/rpo-chain/bin"
go build -o "$BIN" ./cmd/rpo-chaind
"$BIN" version

echo "== 4. Fresh genesis (skipped if already initialized) =="
if [ ! -f "$HOME_DIR/config/genesis.json" ]; then
  "$BIN" init rpo-validator-1 --chain-id "$CHAIN_ID" --home "$HOME_DIR" > /dev/null
  echo "--- SAVE THESE MNEMONICS NOW (validator + team keys) ---"
  "$BIN" keys add validator --keyring-backend test --home "$HOME_DIR" 2>&1 | tee /tmp/rpo-validator-key.txt
  "$BIN" keys add team --keyring-backend test --home "$HOME_DIR" 2>&1 | tee /tmp/rpo-team-key.txt
  echo "--- (mnemonics also saved to /tmp/rpo-validator-key.txt and /tmp/rpo-team-key.txt) ---"
  VAL_ADDR=$("$BIN" keys show validator -a --keyring-backend test --home "$HOME_DIR")
  TEAM_ADDR=$("$BIN" keys show team -a --keyring-backend test --home "$HOME_DIR")
  echo "validator: $VAL_ADDR"
  echo "team:      $TEAM_ADDR"
  # 10M RPO = 10,000,000,000,000 urpo; 290M = 290,000,000,000,000; 500M = 500,000,000,000,000
  "$BIN" genesis add-genesis-account "$VAL_ADDR" 10000000000000urpo --home "$HOME_DIR" --keyring-backend test
  "$BIN" genesis add-genesis-account "$TEAM_ADDR" 290000000000000urpo,5000000000uusdt --home "$HOME_DIR" --keyring-backend test
  "$BIN" genesis add-genesis-account "$POOL" 500000000000000urpo --home "$HOME_DIR"
  "$BIN" genesis gentx validator 1000000000000urpo --chain-id "$CHAIN_ID" --home "$HOME_DIR" --keyring-backend test
  "$BIN" genesis collect-gentxs --home "$HOME_DIR"
  "$BIN" genesis validate-genesis --home "$HOME_DIR"
  echo "genesis OK"
else
  echo "genesis already exists — skipping init/keys/funding (delete $HOME_DIR to redo)"
fi

echo "== 5. Public config (RPC/REST on 0.0.0.0, CORS on) =="
sed -i 's|laddr = "tcp://127.0.0.1:26657"|laddr = "tcp://0.0.0.0:26657"|' "$HOME_DIR/config/config.toml"
sed -i 's|laddr = "tcp://0.0.0.0:26656"|laddr = "tcp://0.0.0.0:26656"|' "$HOME_DIR/config/config.toml"
sed -i 's|address = "tcp://localhost:1317"|address = "tcp://0.0.0.0:1317"|' "$HOME_DIR/config/app.toml"
sed -i 's|enabled-unsafe-cors = false|enabled-unsafe-cors = true|' "$HOME_DIR/config/app.toml"

echo "== 6. Firewall =="
ufw allow 26656/tcp > /dev/null 2>&1 || true
ufw allow 26657/tcp > /dev/null 2>&1 || true
ufw allow 1317/tcp > /dev/null 2>&1 || true

echo "== 7. Start node =="
pkill -f rpo-chaind || true
sleep 2
nohup "$BIN" start --home "$HOME_DIR" --api.enable --api.address tcp://0.0.0.0:1317 --rpc.laddr tcp://0.0.0.0:26657 > "$HOME/rpo-chain.log" 2>&1 &
sleep 12
echo "== 8. Verify =="
curl -s -m 10 http://localhost:26657/status | jq -r '"height: \(.result.sync_info.latest_block_height) catching_up: \(.result.sync_info.catching_up)"' || echo "RPC not responding yet — check $HOME/rpo-chain.log"
curl -s -m 10 "http://localhost:1317/cosmos/bank/v1beta1/balances/$POOL" | jq -r '.balances[] | "\(.denom): \(.amount)"' || true
PUBIP=$(curl -s -m 10 ifconfig.me || echo "unknown")
echo "PUBLIC IP: $PUBIP"
echo "RPC:  http://$PUBIP:26657"
echo "REST: http://$PUBIP:1317"
echo "If the public RPC/REST is unreachable from outside, Altare needs a port-forward for 26657 + 1317 (check the Altare console)."
echo "DONE — save the validator + team mnemonics above before closing this console."
