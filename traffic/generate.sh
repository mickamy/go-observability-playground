#!/bin/sh
set -eu

MONO="${MONO_URL:-http://localhost:8080}"
GW="${GW_URL:-http://localhost:8081}"
TAPBOX="${TAPBOX_URL:-http://localhost:8090}"
INTERVAL="${INTERVAL:-2}"

wait_ready() {
  echo "waiting for services..."
  until curl -sf "$MONO/api/posts" >/dev/null 2>&1; do sleep 1; done
  until curl -sf "$GW/api/posts" >/dev/null 2>&1; do sleep 1; done
  echo "services ready!"
}

mono()   { curl -sf "$MONO$1"   >/dev/null 2>&1 && echo "[mono]   $1" || echo "[mono]   $1 FAILED"; }
gw()     { curl -sf "$GW$1"     >/dev/null 2>&1 && echo "[gw]     $1" || echo "[gw]     $1 FAILED"; }
tapbox() { curl -sf "$TAPBOX$1" >/dev/null 2>&1 && echo "[tapbox] $1" || echo "[tapbox] $1 FAILED"; }
post()   { curl -sf -X POST -H 'Content-Type: application/json' -d "$2" "$MONO$1" >/dev/null 2>&1 && echo "[mono]   POST $1" || echo "[mono]   POST $1 FAILED"; }

wait_ready

i=0
while true; do
  i=$((i + 1))

  # Monolith: N+1 problem
  mono "/api/users"

  # Monolith: slow query (no index)
  mono "/api/users/$((i % 100 + 1))"

  # Monolith: intentional slow endpoint
  mono "/api/slow"

  # Monolith: random error
  mono "/api/error"

  # Monolith: baseline
  mono "/api/posts"

  # Monolith: create user (every 10th iteration)
  if [ $((i % 10)) -eq 0 ]; then
    post "/api/users" "{\"name\":\"traffic_$i\",\"email\":\"traffic_$i@example.com\"}"
  fi

  # Tapbox: HTTP proxy (shows in tapbox Web UI)
  tapbox "/api/users"
  tapbox "/api/users/$((i % 100 + 1))"
  tapbox "/api/slow"
  tapbox "/api/posts"

  # Gateway: microservices
  gw "/api/users"
  gw "/api/users/$((i % 100 + 1))"
  gw "/api/posts"
  gw "/api/users/$((i % 100 + 1))/posts"

  sleep "$INTERVAL"
done
