#!/usr/bin/env bash
# Pemeriksaan asap (smoke check) eksternal terhadap layanan yang berjalan via Docker Compose.
# Pemakaian: BASE_URL=http://localhost:8080 ./uji/smoke_cek.sh
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
GO_PENERIMAAN="${GO_PENERIMAAN:-http://localhost:8082}"
GO_STOK="${GO_STOK:-http://localhost:8081}"

cek_http() {
  local label="$1"
  local url="$2"
  local code
  code=$(curl -s -o /dev/null -w "%{http_code}" "$url" || true)
  printf "[%-20s] %s -> HTTP %s\n" "$label" "$url" "$code"
}

cek_http "nginx->laravel" "$BASE_URL/api/penerimaan"
cek_http "aset-page" "$BASE_URL/aset?limit=10"
cek_http "laravel-login" "$BASE_URL/login"
cek_http "go-penerimaan" "$GO_PENERIMAAN/api/penerimaan"
cek_http "go-stok-ringkasan" "$GO_STOK/ringkasan"
