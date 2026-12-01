package service

import "testing"

// Kerangka unit test layanan go/notifikasi (paket service).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus8 jangan diubah karena dicek oleh verifikasi mentor.

// T13 (Hari 4 — Pengingat Hilang/Ganda saat Restart):
// Uji pengiriman notifikasi ke gateway tiruan (httptest.Server) dianggap terkirim
// hanya ketika gateway membalas status 2xx.
func TestKasus1(t *testing.T) {
	t.Skip("belum diisi")
}

// T13 (Hari 4 — Pengingat Hilang/Ganda saat Restart):
// Uji pembatalan worker/pengiriman melalui context (saat context dibatalkan,
// proses berhenti dengan bersih tanpa mengirim ke gateway).
func TestKasus2(t *testing.T) {
	t.Skip("belum diisi")
}

// T14 (Hari 4, Bonus — Notifikasi Gagal Tercatat Terkirim):
// Uji propagasi error saat gateway membalas status gagal (mis. HTTP 500):
// fungsi mengembalikan error (dibungkus %w) dan tidak dianggap terkirim.
func TestKasus3(t *testing.T) {
	t.Skip("belum diisi")
}

// T14 (Hari 4, Bonus — Notifikasi Gagal Tercatat Terkirim):
// Uji propagasi error saat gateway mati atau terjadi error jaringan:
// error diteruskan agar status dapat dicatat GAGAL beserta penyebabnya.
func TestKasus4(t *testing.T) {
	t.Skip("belum diisi")
}

// T16 (Hari 4, Bonus — Worker Tergantung saat Gateway Lambat):
// Uji pembatalan pengiriman saat gateway tiruan lambat melewati batas
// context.WithTimeout (mengembalikan context.DeadlineExceeded).
func TestKasus5(t *testing.T) {
	t.Skip("belum diisi")
}

// T16 (Hari 4, Bonus — Worker Tergantung saat Gateway Lambat):
// Uji timeout pada HTTP client saat server tiruan lambat sehingga worker tidak
// menggantung tanpa batas.
func TestKasus6(t *testing.T) {
	t.Skip("belum diisi")
}

// T21 (Hari 5, Bonus — Retry Banjir & Readiness Probe):
// Uji mekanisme retry dengan batas percobaan maksimal dan exponential backoff
// ber-jitter saat gateway terus gagal.
func TestKasus7(t *testing.T) {
	t.Skip("belum diisi")
}

// T21 (Hari 5, Bonus — Retry Banjir & Readiness Probe):
// Uji logika readiness (/readyz / pengecekan DB): sehat saat DB normal, gagal
// saat DB mati, dan gagal terkena timeout saat DB menggantung.
func TestKasus8(t *testing.T) {
	t.Skip("belum diisi")
}
