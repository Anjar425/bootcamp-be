package main

import (
	"strings"
	"testing"
)

// Contoh unit test Hari 1 (Tiket T02 — koneksi database uji lewat env).
// Khusus Hari 1, tes ini sudah diisi sebagai contoh pola unit test Go (t.Setenv,
// pemanggilan fungsi, dan t.Fatalf). Awalnya tes ini akan GAGAL karena dsnDB()
// di main.go masih hardcode; perbaiki dsnDB() hingga kedua tes ini LULUS.
// Mulai Hari 2 dan seterusnya, isi sendiri kerangka_test.go di tiap layanan.

// T02 (Hari 1): Uji dsnDB() membaca DB_DATABASE dan DB_HOST saat DATABASE_URL kosong.
func TestKasus1(t *testing.T) {
	t.Setenv("DB_DATABASE", "uji")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db.contoh")
	got := dsnDB()
	if !strings.Contains(got, "/uji?") || !strings.Contains(got, "@db.contoh:") {
		t.Fatalf("dsnDB() = %q, harus menunjuk database uji di host dari env", got)
	}
}

// T02 (Hari 1): Uji dsnDB() memakai DATABASE_URL bila DB_DATABASE kosong,
// dan jatuh ke nilai bawaan inventori_dev bila env tidak disetel.
func TestKasus2(t *testing.T) {
	t.Setenv("DB_DATABASE", "")
	t.Setenv("DATABASE_URL", "postgres://x:y@h:1/lain?sslmode=disable")
	if got := dsnDB(); got != "postgres://x:y@h:1/lain?sslmode=disable" {
		t.Fatalf("DATABASE_URL harus dipakai bila DB_DATABASE kosong, got %q", got)
	}
	t.Setenv("DATABASE_URL", "")
	if got := dsnDB(); !strings.Contains(got, "/inventori_dev?") {
		t.Fatalf("tanpa env harus jatuh ke inventori_dev, got %q", got)
	}
}
