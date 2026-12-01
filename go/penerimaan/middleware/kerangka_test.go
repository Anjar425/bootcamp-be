package middleware

import "testing"

// Kerangka unit test layanan go/penerimaan (paket middleware).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus4 jangan diubah karena dicek oleh verifikasi mentor.

// T17 (Hari 5 — Sesi Lintas Layanan / Auth Middleware):
// Uji verifikasi token sesi HMAC-SHA256 yang valid sehingga request diteruskan
// ke handler tanpa perlu login ulang.
func TestKasus1(t *testing.T) {
	t.Skip("belum diisi")
}

// T17 (Hari 5 — Sesi Lintas Layanan / Auth Middleware):
// Uji penolakan token yang kosong, kedaluwarsa, atau tanda tangannya rusak
// dengan respons HTTP 401 Unauthorized.
func TestKasus2(t *testing.T) {
	t.Skip("belum diisi")
}

// T20 (Hari 5 — Insiden Error Tanpa Jejak / Correlation ID):
// Uji middleware meneruskan header X-Request-ID dari request masuk (atau membuat
// ID baru bila kosong) dan menyertakannya pada header respons.
func TestKasus3(t *testing.T) {
	t.Skip("belum diisi")
}

// T20 (Hari 5 — Insiden Error Tanpa Jejak / Correlation ID):
// Uji middleware menulis log terstruktur berformat JSON yang memuat field
// correlation ID (request_id) yang sama dengan header X-Request-ID.
func TestKasus4(t *testing.T) {
	t.Skip("belum diisi")
}
