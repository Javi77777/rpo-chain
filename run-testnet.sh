#!/usr/bin/env bash
# Start the RPO Chain testnet single validator.
# Data dir: ~/.rpo-chain (genesis, validator key, keyring). Binary: ~/rpo-chain/bin/rpo-chaind
set -e
export TMPDIR=${TMPDIR:-$HOME/tmp}
mkdir -p "$TMPDIR"
exec "$HOME/rpo-chain/bin/rpo-chaind" start \
  --home "$HOME/.rpo-chain" \
  --api.enable --api.address tcp://127.0.0.1:1317 \
  --rpc.laddr tcp://127.0.0.1:26657
