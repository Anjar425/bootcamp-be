#!/usr/bin/env bash
# Mengembalikan database ke isi awal (hasil dump + migrasi) dalam hitungan detik,
# dengan menyalin ulang dari template inventori_template.
#
# Pemakaian (dari root repo atau folder mana pun di repo):
#   bash uji/reset_db.sh          # database pengembangan
#   bash uji/reset_db.sh uji      # database uji
#   bash uji/reset_db.sh semua    # keduanya
#
# Koneksi yang masih terbuka ke database tersebut diputus; layanan Go dan Laravel
# akan tersambung lagi otomatis pada request berikutnya.
set -euo pipefail

cd "$(dirname "$0")/.."
[[ -f .env ]] && set -a && . ./.env && set +a

DB_USER="${DB_USERNAME:-postgres}"
DB_DEV="${DB_DATABASE:-inventori_dev}"
DB_UJI="uji"
DB_TEMPLATE="inventori_template"

case "${1:-dev}" in
  dev) target=("$DB_DEV") ;;
  uji) target=("$DB_UJI") ;;
  semua) target=("$DB_DEV" "$DB_UJI") ;;
  *)
    sed -n '5,8p' "$0" >&2
    exit 2
    ;;
esac

for db in "${target[@]}"; do
  docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -q -U "$DB_USER" -d postgres \
    -c "DROP DATABASE IF EXISTS \"$db\" WITH (FORCE)" \
    -c "CREATE DATABASE \"$db\" TEMPLATE \"$DB_TEMPLATE\""
  echo "[reset-db] $db dikembalikan ke isi awal."
done
