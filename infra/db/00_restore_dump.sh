#!/usr/bin/env bash
# Memulihkan dump bootcamp-db (infra/db/inventori.dump) ke database pengembangan,
# menjalankan migrasi di infra/db/migrasi/, lalu menyimpan hasilnya sebagai
# template `inventori_template`. Database uji `uji` dibuat dari template itu, dan
# uji/reset_db.sh memakai template yang sama untuk reset dalam hitungan detik.
#
# Skrip ini hanya berjalan sekali, saat volume PostgreSQL pertama kali dibuat.
# Bila dump baru diletakkan setelah itu, jalankan ulang dari nol:
#   docker compose down -v && docker compose up -d --build
set -euo pipefail

DB_MAIN="${POSTGRES_DB:-inventori_dev}"
DB_TEST="uji"
DB_TEMPLATE="inventori_template"
DUMP_FILE="/docker-entrypoint-initdb.d/inventori.dump"
MIGRASI_DIR="/docker-entrypoint-initdb.d/migrasi"
TABEL_WAJIB="barang saldo_stok gudang penerimaan penerimaan_detail mutasi_stok aset work_order jadwal_perawatan notifikasi pengguna"

if [[ ! -f "$DUMP_FILE" ]]; then
  cat >&2 <<MSG
[init-db] ============================================================
[init-db] infra/db/inventori.dump TIDAK DITEMUKAN. Database dibiarkan kosong
[init-db] dan healthcheck postgres akan terus gagal.
[init-db] Perbaikan:
[init-db]   1. Salin dump dari mentor ke infra/db/inventori.dump
[init-db]   2. docker compose down -v && docker compose up -d --build
[init-db] ============================================================
MSG
  exit 0
fi

pulihkan() {
  local db="$1"
  local log="/tmp/restore_${db}.log"
  echo "[init-db] Memulihkan dump ke $db..."
  if ! pg_restore --no-owner --no-privileges -U "$POSTGRES_USER" -d "$db" "$DUMP_FILE" 2>"$log"; then
    echo "[init-db] pg_restore ke $db selesai dengan peringatan:" >&2
    tail -n 20 "$log" >&2
  fi

  local hilang=""
  for t in $TABEL_WAJIB; do
    if [[ "$(psql -U "$POSTGRES_USER" -d "$db" -tAc "SELECT to_regclass('public.$t') IS NOT NULL")" != "t" ]]; then
      hilang="$hilang $t"
    fi
  done
  if [[ -n "$hilang" ]]; then
    echo "[init-db] GAGAL: tabel berikut tidak ada di $db setelah restore:$hilang" >&2
    echo "[init-db] Pastikan dump yang dipakai adalah dump dari mentor, lalu: docker compose down -v" >&2
    exit 1
  fi

  for f in "$MIGRASI_DIR"/*.sql; do
    echo "[init-db] Migrasi $(basename "$f") pada $db"
    psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$db" -f "$f"
  done
}

pulihkan "$DB_MAIN"

echo "[init-db] Menyimpan $DB_MAIN sebagai template $DB_TEMPLATE..."
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d postgres \
  -c "CREATE DATABASE \"$DB_TEMPLATE\" TEMPLATE \"$DB_MAIN\"" \
  -c "ALTER DATABASE \"$DB_TEMPLATE\" WITH IS_TEMPLATE true ALLOW_CONNECTIONS false"

createdb -U "$POSTGRES_USER" -T "$DB_TEMPLATE" "$DB_TEST"
echo "[init-db] Selesai: $DB_MAIN dan $DB_TEST siap (template: $DB_TEMPLATE)."
