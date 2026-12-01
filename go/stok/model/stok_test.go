package model

import (
	"encoding/json"
	"strings"
	"testing"
)

// Contoh unit test Hari 1 (pemanasan T01 — paket model).
// Tes pertama di bawah sudah berjalan dan lulus sebagai contoh pola unit test Go.
// Setelah Anda menambahkan struct StokResp di model/stok.go untuk T01,
// lengkapi TestStokResp_MarshalJSON di bawah dan hapus t.Skip.

// Contoh: menguji serialisasi JSON struct model.
func TestRingkasanResp_MarshalJSON(t *testing.T) {
	resp := RingkasanResp{TotalBarang: 42}

	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal gagal: %v", err)
	}

	want := `{"total_barang":42}`
	if string(raw) != want {
		t.Fatalf("JSON = %s, ingin %s", raw, want)
	}
}

// T01 (Hari 1): Uji serialisasi model.StokResp.
// Pastikan field kd_brg, nama, satuan, qty, dan qty_pcs ter-encode sesuai
// kontrak Laravel, termasuk qty dan qty_pcs sebagai string desimal (mis. "10.00"),
// bukan angka JSON.
func TestStokResp_MarshalJSON(t *testing.T) {
	cases := []struct {
		nama string
		resp BarangResp
		want string
	}{
		{
			nama: "satuan PCS",
			resp: BarangResp{KdBrg: "BRG001", Nama: "Baut M8", Satuan: "PCS", Qty: "10.00", QtyPcs: "10.00"},
			want: `{"kd_brg":"BRG001","nama":"Baut M8","satuan":"PCS","qty":"10.00","qty_pcs":"10.00"}`,
		},
		{
			nama: "satuan BOX",
			resp: BarangResp{KdBrg: "BRG001", Nama: "Baut M8", Satuan: "BOX", Qty: "2.00", QtyPcs: "24.00"},
			want: `{"kd_brg":"BRG001","nama":"Baut M8","satuan":"BOX","qty":"2.00","qty_pcs":"24.00"}`,
		},
		{
			nama: "stok nol",
			resp: BarangResp{KdBrg: "BRG002", Nama: "Mur M8", Satuan: "LUSIN", Qty: "0.00", QtyPcs: "0.00"},
			want: `{"kd_brg":"BRG002","nama":"Mur M8","satuan":"LUSIN","qty":"0.00","qty_pcs":"0.00"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			raw, err := json.Marshal(tc.resp)
			if err != nil {
				t.Fatalf("json.Marshal gagal: %v", err)
			}

			if string(raw) != tc.want {
				t.Fatalf("JSON = %s, ingin %s", raw, tc.want)
			}

			for _, bagian := range []string{`"qty":"` + tc.resp.Qty + `"`, `"qty_pcs":"` + tc.resp.QtyPcs + `"`} {
				if !strings.Contains(string(raw), bagian) {
					t.Errorf("JSON %s tidak memuat %s", raw, bagian)
				}
			}
		})
	}
}