#!/usr/bin/env bash
# Golden master modul penerimaan Laravel (read-only).
#
# Pemakaian (dari folder mana pun di repo):
#   ./uji/golden_master.sh

set -euo pipefail

export LARAVEL_URL="${LARAVEL_URL:-http://localhost:8000}"
export TARGET_URL="${TARGET_URL:-http://localhost:8082}"

cd "$(dirname "$0")/.."
root="$(pwd)"

docker compose up -d --build go-penerimaan </dev/null >/dev/null 2>&1
for _ in $(seq 1 30); do
  curl -s -o /dev/null "$TARGET_URL/api/penerimaan" && break
  sleep 1
done

cd uji/goldenmaster
exec go run . -root "$root" 2>/dev/null
