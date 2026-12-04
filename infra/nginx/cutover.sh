#!/usr/bin/env bash
# Memindahkan rute /api/penerimaan di Nginx ke Go atau kembali ke Laravel.
#
# Pemakaian (dari root repo):
#   ./infra/nginx/cutover.sh go        # cutover ke go-penerimaan
#   ./infra/nginx/cutover.sh laravel   # rollback ke Laravel
#
# Nginx di-reload secara elegan (nginx -s reload): worker lama menyelesaikan
# request yang sedang berjalan, worker baru memakai rute baru.
set -euo pipefail

cd "$(dirname "$0")/../.."

case "${1:-}" in
  go) upstream="backend_go_penerimaan" ;;
  laravel) upstream="backend_laravel" ;;
  *)
    echo "pemakaian: $0 <go|laravel>" >&2
    exit 2
    ;;
esac

rute="infra/nginx/rute_penerimaan.conf"
lama="$(cat "$rute")"
mulai=$(date +%s%3N)

printf 'proxy_pass http://%s;\n' "$upstream" > "$rute"

if ! docker compose exec -T nginx nginx -t -q; then
  printf '%s\n' "$lama" > "$rute"
  echo "[cutover] konfigurasi tidak valid, rute dikembalikan: $lama" >&2
  exit 1
fi

docker compose exec -T nginx nginx -s reload

selesai=$(date +%s%3N)
echo "[cutover] /api/penerimaan -> $1 ($upstream) dalam $((selesai - mulai)) ms"
