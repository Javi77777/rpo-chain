#!/bin/bash
# Smoke test for the L1 double-claim hardening (x/mining Claims marker).
# Uses a FRESH single-validator chain in /tmp — never touches the running
# local testnet node or the Altare node.
set -u
BIN=/tmp/rpo-chaind-test
HOME2=/tmp/rpo-smoke/home2
CHAIN=rpo-smoke-1
KR="--keyring-backend test"
export PATH=$HOME/go/bin:$PATH

rm -rf $HOME2
$BIN init smoke-node --chain-id $CHAIN --home $HOME2 >/dev/null 2>&1

# Fresh `init` genesis uses bond denom "stake"; RPO uses "urpo"
# (same 5-field fix as scripts/altare-public-setup.sh).
python3 - "$HOME2/config/genesis.json" <<'PYEOF'
import json, sys
p = sys.argv[1]
g = json.load(open(p))
g["app_state"]["staking"]["params"]["bond_denom"] = "urpo"
g["app_state"]["mint"]["params"]["mint_denom"] = "urpo"
g["app_state"]["gov"]["params"]["min_deposit"][0]["denom"] = "urpo"
g["app_state"]["gov"]["params"]["expedited_min_deposit"][0]["denom"] = "urpo"
g["app_state"]["crisis"]["constant_fee"]["denom"] = "urpo"
json.dump(g, open(p, "w"), indent=2)
print("denoms patched to urpo")
PYEOF

echo "== keys + genesis accounts =="
$BIN keys add tester $KR --home $HOME2 --output json > /tmp/rpo-smoke/tester.json 2>/dev/null
TESTER=$($BIN keys show tester $KR --home $HOME2 -a)
echo "tester: $TESTER"
$BIN genesis add-genesis-account "$TESTER" 1000000000000urpo --home $HOME2 $KR >/dev/null
$BIN genesis gentx tester 1000000000urpo --chain-id $CHAIN --home $HOME2 $KR >/dev/null 2>&1
$BIN genesis collect-gentxs --home $HOME2 >/dev/null 2>&1
$BIN genesis validate-genesis --home $HOME2 >/dev/null && echo "genesis OK"

# min gas price 0 so txs need no fees
sed -i 's/^minimum-gas-prices = .*/minimum-gas-prices = "0urpo"/' $HOME2/config/app.toml

echo "== start node (background) =="
nohup $BIN start --home $HOME2 \
  --rpc.laddr tcp://127.0.0.1:27657 \
  --p2p.laddr tcp://127.0.0.1:27656 \
  --grpc.address 127.0.0.1:9190 \
  --api.address tcp://127.0.0.1:1417 \
  > /tmp/rpo-smoke/node.log 2>&1 &
NODEPID=$!
echo "node pid $NODEPID"
trap "kill $NODEPID 2>/dev/null" EXIT

# wait for first blocks
for i in $(seq 1 30); do
  H=$(curl -s http://127.0.0.1:27657/status 2>/dev/null | python3 -c "import sys,json; print(json.load(sys.stdin)['result']['sync_info']['latest_block_height'])" 2>/dev/null)
  if [ -n "$H" ] && [ "$H" != "0" ]; then echo "height $H"; break; fi
  sleep 1
done

echo "== module account + fund pool =="
MODADDR=$($BIN query auth module-account mining --home $HOME2 --node tcp://127.0.0.1:27657 -o json 2>/dev/null | python3 -c "import sys,json; print(json.load(sys.stdin)['account']['address'])" 2>/dev/null)
echo "mining module: $MODADDR"
$BIN tx bank send tester "$MODADDR" 100000000000urpo --from tester --chain-id $CHAIN --home $HOME2 $KR --node tcp://127.0.0.1:27657 --gas auto --gas-adjustment 1.2 --fees 0urpo -y >/dev/null 2>&1
sleep 2
$BIN query bank balances "$MODADDR" --home $HOME2 --node tcp://127.0.0.1:27657 2>/dev/null | grep urpo

echo "== rent free rig =="
$BIN tx mining rent-rig free --from tester --chain-id $CHAIN --home $HOME2 $KR --node tcp://127.0.0.1:27657 --gas auto --gas-adjustment 1.2 --fees 0urpo -y 2>&1 | grep -E "code:|raw_log" | head -3

echo "== wait 20s to accrue (free rate 6.7M urpo/day ~ 77.5/s) =="
sleep 20

echo "== claim #1 (must succeed) =="
$BIN tx mining claim-rewards free --from tester --chain-id $CHAIN --home $HOME2 $KR --node tcp://127.0.0.1:27657 --gas auto --gas-adjustment 1.2 --fees 0urpo -y 2>&1 | grep -E "code:|raw_log" | head -3
sleep 2
echo "tester balance after claim #1:"
$BIN query bank balances "$TESTER" --home $HOME2 --node tcp://127.0.0.1:27657 2>/dev/null | grep urpo

echo "== claim #2 immediately (must FAIL: nothing to claim) =="
$BIN tx mining claim-rewards free --from tester --chain-id $CHAIN --home $HOME2 $KR --node tcp://127.0.0.1:27657 --gas auto --gas-adjustment 1.2 --fees 0urpo -y 2>&1 | grep -E "code:|raw_log" | head -3

echo "== rental state =="
$BIN query mining rental "$TESTER" free --home $HOME2 --node tcp://127.0.0.1:27657 2>/dev/null | grep -E "last_claim|total_claimed|pending"
echo "== pool =="
$BIN query mining pool --home $HOME2 --node tcp://127.0.0.1:27657 2>/dev/null | grep -E "pool_balance|total_paid"
echo "SMOKE DONE"
