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

cd uji/goldenmaster
exec go run . -root "$root" 2>/dev/null
