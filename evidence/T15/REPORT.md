# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T15` | Ekspor mutasi stok CSV timeout (Bonus) | Endpoint Go sebelumnya `501 Not Implemented`. Sesudah: `200 OK`, CSV 705.4 KB untuk 1–7 Nov 2026 dalam 362 ms, ditulis langsung ke response tanpa menampung seluruh hasil. Parity satu minggu dengan Laravel **identik** (11460 baris). `TestKasus1` dan `TestKasus2` **PASS**. |

---

## T15. Ekspor mutasi stok CSV timeout (Bonus)

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas yang diubah | `go/ekspor/model/mutasi.go`, `go/ekspor/repository/ekspor_repository.go`, `go/ekspor/service/ekspor_service.go`, `go/ekspor/controller/ekspor_controller.go`, `infra/nginx/default.conf` |
| Unit test | `go/ekspor/service/kerangka_test.go` (`TestKasus1`, `TestKasus2`) |
| Endpoint | `GET /ekspor/mutasi?awal=YYYY-MM-DD&akhir=YYYY-MM-DD` di `go-ekspor` (port 8084) |
| Rute Nginx | `location /ekspor/` diarahkan ke `backend_go_ekspor` |
| Library baru | Tidak ada (`encoding/csv` dari standard library) |

### Penyebab

Ekspor di Laravel (`EksporMutasiController`) mengambil seluruh baris sekaligus lalu menyusun CSV sebagai satu string:

```php
$rows = DB::table('mutasi_stok')->selectRaw(...)->get()->toArray();
$lines = ["id,barang_id,gudang_id,tgl,jenis,jumlah,harga,ref_tipe,ref_id"];
foreach ($rows as $r) {
    $lines[] = implode(',', [...]);
}
return response(implode("\n", $lines) . "\n", ...);
```

Tabel `mutasi_stok` dipartisi per tahun dan berisi sekitar 600 ribu baris per tahun (2025: 604.089 baris). Untuk rentang satu tahun, seluruh data berada di memori beberapa kali (koleksi, array, lalu string) sebelum satu byte pun dikirim, sehingga request kehabisan memori atau timeout.

Di sisi Go, endpoint masih berupa kerangka yang membalas `501 belum diimplementasikan` (Gambar 1).

### Perubahan

**1. Repository membaca baris satu per satu**

Query sama dengan Laravel. Setiap baris langsung diteruskan ke callback tanpa ditampung di slice.

```go
func (r *EksporRepository) StreamMutations(ctx context.Context, start, end string, fn func(model.Mutasi) error) error {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, barang_id, gudang_id, to_char(tgl, 'DD/MM/YYYY HH24:MI:SS') AS tgl,
		       COALESCE(jenis, ''), COALESCE(jumlah::text, ''), COALESCE(harga::text, ''),
		       COALESCE(ref_tipe, ''), COALESCE(ref_id::text, '')
		FROM mutasi_stok
		WHERE tgl >= $1 AND tgl < ($2::date + 1)
		ORDER BY tgl, id`, start, end)
	...
	for rows.Next() {
		var m model.Mutasi
		if err := rows.Scan(&m.ID, &m.BarangID, &m.GudangID, &m.Tgl, &m.Jenis, &m.Jumlah, &m.Harga, &m.RefTipe, &m.RefID); err != nil {
			return err
		}
		if err := fn(m); err != nil {
			return err
		}
	}
	return rows.Err()
}
```

**2. Semua kolom dibaca sebagai teks**

Field `model.Mutasi` bertipe `string`. Angka diambil dengan `::text` agar formatnya sama dengan yang diterima Laravel dari PDO, misalnya `34.00`. Bila memakai `float64`, nilai itu akan tertulis `34`. Kolom NULL (`harga`, `ref_id`) diubah menjadi string kosong dengan `COALESCE`, sama dengan `?? ''` di Laravel.

**3. CSV ditulis langsung ke response**

```go
func (s *EksporService) WriteCSV(ctx context.Context, w io.Writer, start, end string) error {
	cw := csv.NewWriter(w)
	cw.Write(CSVHeader)
	err := s.repo.StreamMutations(ctx, start, end, func(m model.Mutasi) error {
		return cw.Write(FormatRow(m))
	})
	cw.Flush()
	if err != nil {
		return err
	}
	return cw.Error()
}
```

`csv.Writer` menampung sekitar 4 KB lalu meneruskannya ke `http.ResponseWriter`, yang mengirimnya ke klien secara chunked. Memori yang dipakai tidak bergantung pada jumlah baris. Controller memakai `r.Context()`, jadi query ikut berhenti bila klien memutus koneksi.

**4. Controller dan rute**

Default `awal` (1 Januari tahun berjalan) dan `akhir` (hari ini), serta header `Content-Type` dan `Content-Disposition`, sama dengan Laravel. Nginx mendapat `location /ekspor/` ke `go-ekspor` dengan `proxy_buffering off` agar data diteruskan ke klien sambil berjalan.



### Hasil per kasus

| # | Pengujian | Hasil | Bukti |
| --- | --- | --- | --- |
| 1 | `GET :8084/ekspor/mutasi?awal=2026-11-01&akhir=2026-11-07`, kode awal | `501 Not Implemented`, `belum diimplementasikan` | Gambar 1 |
| 2 | Endpoint yang sama, kode sesudah | `200 OK`, 362 ms, 705.4 KB, header dan baris CSV sesuai format Laravel | Gambar 2 |
| 3 | Unit test `TestKasus1` dan `TestKasus2` | **PASS** | Bagian Unit test |

### Unit test

```
go test ./... -v   (di go/ekspor)
--- PASS: TestKasus1 (0.00s)
--- PASS: TestKasus2 (0.00s)
PASS
ok  	go-ekspor/service	0.805s
```

| Tes | Yang diuji |
| --- | --- |
| `TestKasus1` | `FormatRow` untuk dua baris contoh dari data 1 Nov 2026 menghasilkan teks yang sama dengan `implode(',')` Laravel, termasuk `harga` NULL yang menjadi kolom kosong dan desimal `34.00` yang tetap utuh |
| `TestKasus2` | `CSVHeader` dan baris contoh yang ditulis lewat `csv.Writer` ke `bytes.Buffer` identik dengan keluaran Laravel, yaitu header, pemisah koma, dan akhir baris `\n` |

### Bukti gambar

#### 1. Endpoint Go sebelum diimplementasikan

![Endpoint Go 501](evidence-1.png)

#### 2. Endpoint Go sesudah: CSV satu minggu

![Endpoint Go 200 CSV](evidence-2.png)

#### 3. Parity Laravel vs Go: hasil sama

Perintah yang dipakai:

```powershell
$a = (curl.exe -s "localhost:8000/ekspor/mutasi?awal=2026-11-01&akhir=2026-11-07" | Out-String)
$b = (curl.exe -s "localhost:8084/ekspor/mutasi?awal=2026-11-01&akhir=2026-11-07" | Out-String)
if ($a -ceq $b) { Write-Host "Hasil sama" } else { Write-Host "Hasil berbeda"; Compare-Object $a $b }
```

![Parity hasil sama](evidence-3.png)

