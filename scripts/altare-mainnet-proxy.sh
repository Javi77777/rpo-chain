#!/usr/bin/env bash
# RPO Chain — MAINNET nginx reverse proxy for the Altare VM.
# Run AFTER the mainnet node is producing blocks AND a public Altare port
# has been allocated for mainnet (Altare panel: buy 1 slot, note the port).
# The testnet proxy lives on its own allocated port (25741) — this script
# only touches the MAINNET port, never the testnet nginx config.
#
# Usage (paste into the web console):
#   PUBLIC_PORT=25742 bash /tmp/altare-mainnet-proxy.sh
# or, if the script was saved to the repo and pulled:
#   PUBLIC_PORT=25742 bash ~/rpo-chain/scripts/altare-mainnet-proxy.sh
#
# What it does:
#   nginx listen <PUBLIC_PORT> (+ 8080 internal) with:
#     /rpc/ -> 127.0.0.1:26667 (mainnet RPC, websocket OK)
#     /api/ -> 127.0.0.1:1318  (mainnet REST)
#   Public endpoints afterwards:
#     http://sg-sgp05.altare.global:<PUBLIC_PORT>/rpc
#     http://sg-sgp05.altare.global:<PUBLIC_PORT>/api
set -e
PUBLIC_PORT="${PUBLIC_PORT:-$1}"
if [ -z "$PUBLIC_PORT" ]; then
  echo "ERROR: set PUBLIC_PORT to the allocated Altare port, e.g. PUBLIC_PORT=25742 bash $0"
  exit 1
fi
RPC_PORT=26667
REST_PORT=1318
NGINX_CONF="/etc/nginx/sites-available/rpo-mainnet"
# Altare containers have no systemctl; nginx is started with the binary.
# Config is written with printf (single logical write) — heredoc multi-line
# gets mangled in the web console (lesson from the testnet proxy setup).
printf '%s\n' \
  "server {" \
  "    listen 8080;" \
  "    listen $PUBLIC_PORT;" \
  "    location /rpc/ {" \
  "        proxy_pass http://127.0.0.1:$RPC_PORT/;" \
  "        proxy_http_version 1.1;" \
  "        proxy_set_header Upgrade \$http_upgrade;" \
  "        proxy_set_header Connection \"upgrade\";" \
  "        proxy_set_header Host \$host;" \
  "    }" \
  "    location /api/ {" \
  "        proxy_pass http://127.0.0.1:$REST_PORT/;" \
  "        proxy_set_header Host \$host;" \
  "    }" \
  "}" > "$NGINX_CONF"
ln -sf "$NGINX_CONF" /etc/nginx/sites-enabled/rpo-mainnet
nginx -t
# Reload if running, else start.
nginx -s reload 2>/dev/null || nginx
sleep 2
echo "== Verify (local, via the proxy port) =="
curl -s -m 10 http://localhost:$PUBLIC_PORT/rpc/status | head -c 300; echo
curl -s -m 10 "http://localhost:$PUBLIC_PORT/api/cosmos/bank/v1beta1/supply" | head -c 300; echo
echo "MAINNET public RPC: http://sg-sgp05.altare.global:$PUBLIC_PORT/rpc"
echo "MAINNET public REST: http://sg-sgp05.altare.global:$PUBLIC_PORT/api"
echo "NOTE: a NEW allocation only becomes active after Power -> Restart in the"
echo "Altare panel. A restart stops the manually-started node + nginx — restart"
echo "them afterwards (node: see altare-mainnet-setup.sh step 7; nginx: 'nginx')."
echo "Auto-start for both is handled by the @reboot cron (see the setup script)."
