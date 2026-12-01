package service

import "testing"

// Kerangka unit test layanan go/stok (paket service).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus6 jangan diubah karena dicek oleh verifikasi mentor.

// T05 (Hari 2 — Migrasi Work Order):
// Uji pembulatan total_biaya work order agar identik dengan aturan Laravel
// (mis. pembulatan ke ribuan terdekat).
func TestKasus1(t *testing.T) {
	t.Skip("belum diisi")
}

// T05 (Hari 2 — Migrasi Work Order):
// Uji aturan perubahan status work order saat update (mis. WO SELESAI yang diubah
// keterangannya tetap SELESAI, sedangkan perubahan tgl_rencana mengikuti aturan Laravel).
func TestKasus2(t *testing.T) {
	t.Skip("belum diisi")
}

// T06 (Hari 2 — Daftar Aset tanpa N+1):
// Uji pemetaan data dan relasi aset, termasuk relasi yang kosong/nullable agar
// menghasilkan JSON yang identik dengan Laravel.
func TestKasus3(t *testing.T) {
	t.Skip("belum diisi")
}

// T06 (Hari 2 — Daftar Aset tanpa N+1):
// Uji filter status (aset berstatus DIHAPUSKAN tidak ikut tampil) dan pastikan
// query yang dipakai tidak memicu N+1.
func TestKasus4(t *testing.T) {
	t.Skip("belum diisi")
}

// T19 (Hari 5 — Insiden Upstream Lambat / Circuit Breaker):
// Uji circuit breaker beralih dari tertutup (closed) ke terbuka (open) setelah
// kegagalan upstream beruntun dan mengembalikan respons fallback cepat.
func TestKasus5(t *testing.T) {
	t.Skip("belum diisi")
}

// T19 (Hari 5 — Insiden Upstream Lambat / Circuit Breaker):
// Uji pemulihan circuit breaker dari terbuka -> setengah-terbuka (half-open) ->
// kembali tertutup (closed) saat upstream normal kembali.
func TestKasus6(t *testing.T) {
	t.Skip("belum diisi")
}
