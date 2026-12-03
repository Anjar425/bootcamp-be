package service

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"go-ekspor/model"
)

// Kerangka unit test layanan go/ekspor (paket service).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus2 jangan diubah karena dicek oleh verifikasi mentor.

// Contoh dari mutasi_stok 1 Nov 2026.
var sampleRows = []model.Mutasi{
	{ID: "1009847", BarangID: "4387", GudangID: "6", Tgl: "01/11/2026 07:00:40", Jenis: "KELUAR", Jumlah: "34.00", Harga: "", RefTipe: "KLR", RefID: "6012"},
	{ID: "3270094", BarangID: "9563", GudangID: "8", Tgl: "01/11/2026 07:01:01", Jenis: "MASUK", Jumlah: "93.00", Harga: "92200.00", RefTipe: "PNR", RefID: "138425"},
}

// T15 (Hari 4, Bonus — Ekspor Mutasi Stok CSV Streaming):
// Uji formatter satu baris mutasi stok (urutan kolom dan format nilai harus
// identik dengan output Laravel).
func TestKasus1(t *testing.T) {
	want := []string{
		"1009847,4387,6,01/11/2026 07:00:40,KELUAR,34.00,,KLR,6012",
		"3270094,9563,8,01/11/2026 07:01:01,MASUK,93.00,92200.00,PNR,138425",
	}
	for i, m := range sampleRows {
		if got := strings.Join(FormatRow(m), ","); got != want[i] {
			t.Errorf("baris %d = %q, harusnya %q", i, got, want[i])
		}
	}
}

// T15 (Hari 4, Bonus — Ekspor Mutasi Stok CSV Streaming):
// Uji penulisan CSV secara streaming (csv.Writer ke bytes.Buffer) menghasilkan
// header dan isi baris yang identik dengan ekspor Laravel.
func TestKasus2(t *testing.T) {
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	cw.Write(CSVHeader)
	for _, m := range sampleRows {
		cw.Write(FormatRow(m))
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		t.Fatal(err)
	}

	want := "id,barang_id,gudang_id,tgl,jenis,jumlah,harga,ref_tipe,ref_id\n" +
		"1009847,4387,6,01/11/2026 07:00:40,KELUAR,34.00,,KLR,6012\n" +
		"3270094,9563,8,01/11/2026 07:01:01,MASUK,93.00,92200.00,PNR,138425\n"
	if buf.String() != want {
		t.Errorf("CSV beda dengan Laravel\ngot:\n%s\nwant:\n%s", buf.String(), want)
	}
}
