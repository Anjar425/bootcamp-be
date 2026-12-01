package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"go-stok/model"
	"go-stok/repository"
	"strings"
	"testing"
)

type fakeAsetRepo struct {
	rows      []model.AsetRow
	dipanggil int
}

func (f *fakeAsetRepo) DaftarAset(ctx context.Context, limit int) ([]model.AsetRow, error) {
	f.dipanggil++
	return f.rows, nil
}

func ns(s string) sql.NullString { return sql.NullString{String: s, Valid: true} }

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// Kerangka unit test layanan go/stok (paket service).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus6 jangan diubah karena dicek oleh verifikasi mentor.

// T05 (Hari 2 — Migrasi Work Order):
// Uji pembulatan total_biaya work order agar identik dengan aturan Laravel
// (mis. pembulatan ke ribuan terdekat).
func TestKasus1(t *testing.T) {
	cases := []struct {
		nama  string
		biaya sql.NullString
		want  float64
	}{
		{"NULL dihitung 0", sql.NullString{}, 0},
		{"nol", sql.NullString{String: "0", Valid: true}, 0},
		{"tepat ribuan", sql.NullString{String: "250000", Valid: true}, 250000},
		{"di bawah setengah turun", sql.NullString{String: "1499", Valid: true}, 1000},
		{"tepat setengah naik", sql.NullString{String: "1500", Valid: true}, 2000},
		{"setengah genap tetap naik (bukan banker's rounding)", sql.NullString{String: "2500", Valid: true}, 3000},
		{"desimal di bawah setengah", sql.NullString{String: "1499.99", Valid: true}, 1000},
		{"desimal dari numeric", sql.NullString{String: "1234567.89", Valid: true}, 1235000},
		{"di bawah 500 jadi 0", sql.NullString{String: "499", Valid: true}, 0},
		{"negatif setengah menjauhi nol", sql.NullString{String: "-1500", Valid: true}, -2000},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			got, err := calculateTotalBiaya(tc.biaya)
			if err != nil {
				t.Fatalf("hitungTotalBiaya(%+v) error: %v", tc.biaya, err)
			}
			if got != tc.want {
				t.Fatalf("hitungTotalBiaya(%q) = %v, ingin %v", tc.biaya.String, got, tc.want)
			}
		})
	}

	t.Run("bukan angka menghasilkan error", func(t *testing.T) {
		if _, err := calculateTotalBiaya(sql.NullString{String: "abc", Valid: true}); err == nil {
			t.Fatal("ingin error untuk biaya bukan angka")
		}
	})
}

// T05 (Hari 2 — Migrasi Work Order):
// Uji aturan perubahan status work order saat update (mis. WO SELESAI yang diubah
// keterangannya tetap SELESAI, sedangkan perubahan tgl_rencana mengikuti aturan Laravel).
func TestKasus2(t *testing.T) {
	cases := []struct {
		nama                 string
		oldStatus, newStatus *string
		oldDate, newDate     *string
		oldTech, newTech     *int
		want                 *string
	}{
		{"SELESAI, hanya keterangan berubah", strPtr("SELESAI"), strPtr("SELESAI"), strPtr("2026-01-10"), strPtr("2026-01-10"), intPtr(7), intPtr(7), strPtr("SELESAI")},
		{"SELESAI, tgl_rencana berubah tetap SELESAI", strPtr("SELESAI"), strPtr("SELESAI"), strPtr("2026-01-10"), strPtr("2026-02-01"), intPtr(7), intPtr(7), strPtr("SELESAI")},
		{"SELESAI, teknisi berubah tetap SELESAI", strPtr("SELESAI"), strPtr("SELESAI"), strPtr("2026-01-10"), strPtr("2026-01-10"), intPtr(7), intPtr(9), strPtr("SELESAI")},
		{"SELESAI, status dikirim PROSES ikut request", strPtr("SELESAI"), strPtr("PROSES"), strPtr("2026-01-10"), strPtr("2026-02-01"), intPtr(7), intPtr(7), strPtr("PROSES")},
		{"tgl_rencana berubah → BARU", strPtr("PROSES"), strPtr("PROSES"), strPtr("2026-01-10"), strPtr("2026-02-01"), intPtr(7), intPtr(7), strPtr("BARU")},
		{"teknisi berubah → BARU", strPtr("PROSES"), strPtr("PROSES"), strPtr("2026-01-10"), strPtr("2026-01-10"), intPtr(7), intPtr(9), strPtr("BARU")},
		{"tgl_rencana dari NULL diisi → BARU", strPtr("PROSES"), strPtr("PROSES"), nil, strPtr("2026-02-01"), intPtr(7), intPtr(7), strPtr("BARU")},
		{"teknisi dari NULL diisi → BARU", strPtr("PROSES"), strPtr("PROSES"), strPtr("2026-01-10"), strPtr("2026-01-10"), nil, intPtr(9), strPtr("BARU")},
		{"status lama NULL, tgl berubah → BARU", nil, nil, strPtr("2026-01-10"), strPtr("2026-02-01"), intPtr(7), intPtr(7), strPtr("BARU")},
		{"tgl berubah + status diubah SELESAI", strPtr("PROSES"), strPtr("SELESAI"), strPtr("2026-01-10"), strPtr("2026-02-01"), intPtr(7), intPtr(7), strPtr("SELESAI")},
		{"hanya status berubah", strPtr("PROSES"), strPtr("SELESAI"), strPtr("2026-01-10"), strPtr("2026-01-10"), intPtr(7), intPtr(7), strPtr("SELESAI")},
		{"hanya keterangan berubah", strPtr("PROSES"), strPtr("PROSES"), strPtr("2026-01-10"), strPtr("2026-01-10"), intPtr(7), intPtr(7), strPtr("PROSES")},
		{"tgl dikirim sama dengan lama bukan perubahan", strPtr("PROSES"), strPtr("PROSES"), strPtr("2026-01-10"), strPtr("2026-01-10"), intPtr(7), intPtr(7), strPtr("PROSES")},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			got := statusAfterUpdate(tc.oldStatus, tc.newStatus, tc.oldDate, tc.newDate, tc.oldTech, tc.newTech)
			if !sameStr(got, tc.want) {
				t.Fatalf("statusAfterUpdate = %v, ingin %v", deref(got), deref(tc.want))
			}
		})
	}
}

// T06 (Hari 2 — Daftar Aset tanpa N+1):
// Uji pemetaan data dan relasi aset, termasuk relasi yang kosong/nullable agar
// menghasilkan JSON yang identik dengan Laravel.
func TestKasus3(t *testing.T) {
	cases := []struct {
		nama string
		rows []model.AsetRow
		want string
	}{
		{
			nama: "semua relasi terisi",
			rows: []model.AsetRow{{ID: 1, KdAst: "AST-001", Nama: "Genset", Status: "AKTIF",
				Kategori: ns("Mesin"), Lokasi: ns("Gudang A"), WOTerakhir: ns("WO/2026/0001")}},
			want: `[{"id":1,"kd_ast":"AST-001","nama":"Genset","status":"AKTIF","kategori":"Mesin","lokasi":"Gudang A","wo_terakhir":"WO/2026/0001"}]`,
		},
		{
			nama: "semua relasi kosong menjadi null, bukan string kosong",
			rows: []model.AsetRow{{ID: 2, KdAst: "AST-002", Nama: "Pompa", Status: "RUSAK"}},
			want: `[{"id":2,"kd_ast":"AST-002","nama":"Pompa","status":"RUSAK","kategori":null,"lokasi":null,"wo_terakhir":null}]`,
		},
		{
			nama: "hanya work order kosong",
			rows: []model.AsetRow{{ID: 3, KdAst: "AST-003", Nama: "Forklift", Status: "AKTIF",
				Kategori: ns("Kendaraan"), Lokasi: ns("Gudang B")}},
			want: `[{"id":3,"kd_ast":"AST-003","nama":"Forklift","status":"AKTIF","kategori":"Kendaraan","lokasi":"Gudang B","wo_terakhir":null}]`,
		},
		{
			nama: "nilai antar baris tidak saling menimpa",
			rows: []model.AsetRow{
				{ID: 4, KdAst: "A4", Nama: "X", Status: "AKTIF", Kategori: ns("K1"), Lokasi: ns("L1"), WOTerakhir: ns("W1")},
				{ID: 5, KdAst: "A5", Nama: "Y", Status: "AKTIF", Kategori: ns("K2"), Lokasi: ns("L2"), WOTerakhir: ns("W2")},
			},
			want: `[{"id":4,"kd_ast":"A4","nama":"X","status":"AKTIF","kategori":"K1","lokasi":"L1","wo_terakhir":"W1"},` +
				`{"id":5,"kd_ast":"A5","nama":"Y","status":"AKTIF","kategori":"K2","lokasi":"L2","wo_terakhir":"W2"}]`,
		},
		{
			nama: "tanpa data menjadi array kosong, bukan null",
			rows: nil,
			want: `[]`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			raw, err := json.Marshal(asetMapping(tc.rows))
			if err != nil {
				t.Fatalf("json.Marshal gagal: %v", err)
			}
			if string(raw) != tc.want {
				t.Fatalf("\nJSON  %s\ningin %s", raw, tc.want)
			}
		})
	}
}

// T06 (Hari 2 — Daftar Aset tanpa N+1):
// Uji filter status (aset berstatus DIHAPUSKAN tidak ikut tampil) dan pastikan
// query yang dipakai tidak memicu N+1.
func TestKasus4(t *testing.T) {
	t.Run("jumlah query konstan berapa pun jumlah baris", func(t *testing.T) {
		for _, n := range []int{0, 1, 50, 500} {
			repo := &fakeAsetRepo{rows: make([]model.AsetRow, n)}
			svc := &AsetService{repo: repo}

			hasil, queryCount, err := svc.DaftarAset(context.Background(), n)
			if err != nil {
				t.Fatalf("n=%d: err = %v", n, err)
			}
			if len(hasil) != n {
				t.Errorf("n=%d: jumlah hasil = %d", n, len(hasil))
			}
			if repo.dipanggil != 1 {
				t.Errorf("n=%d: repo dipanggil %d kali, ingin 1", n, repo.dipanggil)
			}
			if queryCount != 1 || queryCount > 5 {
				t.Errorf("n=%d: X-Query-Count = %d, ingin 1 (maks 5)", n, queryCount)
			}
		}
	})

	q := strings.ToUpper(strings.Join(strings.Fields(repository.QueryDaftarAset), " "))

	t.Run("DIHAPUSKAN disaring di SQL sebelum LIMIT", func(t *testing.T) {
		filter := strings.Index(q, "STATUS <> 'DIHAPUSKAN'")
		if filter < 0 {
			filter = strings.Index(q, "STATUS != 'DIHAPUSKAN'")
		}
		if filter < 0 {
			t.Fatalf("query tidak menyaring DIHAPUSKAN:\n%s", q)
		}
		if limit := strings.LastIndex(q, "LIMIT $1"); limit < filter {
			t.Errorf("filter DIHAPUSKAN harus sebelum LIMIT agar jumlah baris sama dengan Laravel")
		}
	})

	t.Run("relasi diambil dengan JOIN dalam satu query", func(t *testing.T) {
		for _, bagian := range []string{"LEFT JOIN KATEGORI_ASET", "LEFT JOIN LOKASI", "LEFT JOIN LATERAL"} {
			if !strings.Contains(q, bagian) {
				t.Errorf("query tidak memuat %q", bagian)
			}
		}
	})

	t.Run("urutan sama dengan Laravel (orderBy id)", func(t *testing.T) {
		if !strings.Contains(q, "ORDER BY A.ID") {
			t.Errorf("query tidak diurutkan berdasarkan a.id")
		}
	})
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

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}