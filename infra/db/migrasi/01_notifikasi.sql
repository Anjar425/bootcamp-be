-- Migrasi tambahan tipis di atas dump bootcamp-db untuk layanan notifikasi Go.
-- Aman dijalankan berulang (IF NOT EXISTS).

ALTER TABLE IF EXISTS notifikasi
    ADD COLUMN IF NOT EXISTS status varchar(20) DEFAULT 'MENUNGGU',
    ADD COLUMN IF NOT EXISTS penyebab_gagal text,
    ADD COLUMN IF NOT EXISTS jadwal_id int;

CREATE INDEX IF NOT EXISTS idx_notifikasi_status ON notifikasi (status);
