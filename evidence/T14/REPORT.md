# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T14` | Notifikasi gagal tetapi tercatat terkirim (Bonus) | Alamat `tolak@` tercatat `GAGAL` dengan `penyebab_gagal` terisi (0/3 -> **3/3**); alamat valid tetap `TERKIRIM`. `TestKasus3` dan `TestKasus4` **PASS**. |

---

## T14. Notifikasi gagal tetapi tercatat terkirim (Bonus)

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas yang diubah | `go/notifikasi/model/notifikasi.go`, `go/notifikasi/repository/notifikasi_repository.go`, `go/notifikasi/service/notifikasi_service.go` |
| Unit test | `go/notifikasi/service/kerangka_test.go` (`TestKasus3`, `TestKasus4`), `go/notifikasi/service/notifikasi_service_test.go` (DB tiruan mencatat status dan penyebab) |
| Kolom yang diisi | `notifikasi.penyebab_gagal` (`text`, dari `infra/db/migrasi/01_notifikasi.sql`) |
| Gateway tiruan | `gateway-email` menolak alamat berawalan `tolak@` dengan `422` dan body `alamat ditolak gateway` |
| Library baru | Tidak ada |

### Penyebab

Kode awal layanan notifikasi menandai baris terkirim **sebelum** email dikirim, dan error kedua langkah diabaikan:

```go
_ = s.repo.TandaiTerkirim(item.ID)
_ = s.KirimEmail(item.Untuk, item.Pesan)
```

Status `TERKIRIM` sudah dipindah ke **setelah** hasil kiriman diketahui saat worker pool dibuat (T12). Hasilnya, alamat yang ditolak sudah berstatus `GAGAL`, tetapi penyebabnya tetap hilang (Gambar 1):

| Masalah yang tersisa | Akibat |
| --- | --- |
| `KirimEmail` mengembalikan `fmt.Errorf("gateway membalas %s", resp.Status)` tanpa `%w` | Pemanggil dan tes tidak bisa membedakan penolakan gateway dengan `errors.Is` |
| Body respons ditutup tanpa dibaca | Alasan dari gateway (`alamat ditolak gateway`) hilang |
| `UbahStatus` hanya menulis kolom `status` | `penyebab_gagal` selalu `NULL`, jadi tidak ada catatan kenapa pengiriman gagal |

### Perubahan

**1. Sentinel error di `model/notifikasi.go`**

```go
var (
	ErrBelumTerkirim  = errors.New("email belum terkirim")
	ErrSedangBerhenti = errors.New("layanan sedang berhenti")
	ErrDitolakGateway = errors.New("gateway menolak")
)
```

**2. `KirimEmail` membungkus error gateway dengan `%w` dan menyertakan alasannya**

```go
resp, err := http.DefaultClient.Do(req)
if err != nil {
	return fmt.Errorf("kirim ke gateway: %w", err)
}

isi, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
_ = resp.Body.Close()

if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
	return nil
}
if resp.StatusCode != http.StatusServiceUnavailable {
	return fmt.Errorf("%w: %s: %s", model.ErrDitolakGateway, resp.Status, strings.TrimSpace(string(isi)))
}
```

| Kejadian | Error yang dikembalikan | Status di DB |
| --- | --- | --- |
| 2xx | `nil` | `TERKIRIM` |
| 4xx/5xx selain 503 | `gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway` (membungkus `ErrDitolakGateway`) | `GAGAL` + penyebab |
| Gateway mati / koneksi putus | `kirim ke gateway: Post "...": dial tcp ...` (membungkus `*url.Error`) | `GAGAL` + penyebab |
| 503 sampai context berakhir / shutdown | membungkus `ErrBelumTerkirim` | `MENUNGGU` (dikirim ulang nanti, perilaku T13) |

Body dibatasi 512 byte supaya respons gateway yang besar tidak membanjiri kolom `penyebab_gagal`.

**3. `UbahStatus` ikut menulis penyebab**

```go
func (r *NotifikasiRepository) UbahStatus(ctx context.Context, id int, dari, ke, penyebab string) (bool, error) {
	res, err := r.DB.ExecContext(ctx,
		`UPDATE notifikasi SET status = $1, penyebab_gagal = NULLIF($4, '') WHERE id = $2 AND status = $3`,
		ke, id, dari, penyebab)
```

`NULLIF($4, '')` membuat status selain `GAGAL` tetap `NULL` di `penyebab_gagal`.

**4. `runWorker` meneruskan error sebagai penyebab**

```go
status, penyebab := "TERKIRIM", ""
if errors.Is(err, model.ErrBelumTerkirim) {
	status = "MENUNGGU"
} else if err != nil {
	status, penyebab = "GAGAL", err.Error()
}

dbCtx, cancel = context.WithTimeout(context.Background(), dbLimit)
if _, err := s.repo.UbahStatus(dbCtx, item.ID, "DIPROSES", status, penyebab); err != nil {
	log.Printf("notifikasi %d: gagal ubah status DIPROSES -> %s: %v", item.ID, status, err)
}
```

Klaim `MENUNGGU -> DIPROSES` memanggil `UbahStatus(..., "")`.

### Keputusan

| Keputusan | Alternatif yang ditolak | Alasan dan risiko |
| --- | --- | --- |
| Tambah parameter `penyebab` ke `UbahStatus` yang sudah ada | Fungsi repository baru khusus `TandaiGagal` | Satu query untuk semua perpindahan status, jadi klaim atomik `WHERE status = $3` dari T12 tetap berlaku untuk penulisan `GAGAL`. Risikonya, semua pemanggil harus mengirim argumen tambahan (`""` bila tidak gagal). |
| Sentinel `ErrDitolakGateway` dibungkus `%w`, pesan memuat status dan body | String error biasa (`gateway membalas ...`) | Tes dan kode lain bisa memakai `errors.Is`; isi pesan langsung jadi penyebab yang terbaca operator. |
| Error jaringan tetap `GAGAL`, hanya `ErrBelumTerkirim` yang kembali `MENUNGGU` | Semua error dianggap bisa dikirim ulang | Penolakan dan error jaringan tercatat jujur sebagai gagal. Risikonya, gangguan jaringan sesaat membuat baris `GAGAL` dan perlu dikirim ulang manual. |

### Hasil per kasus

| # | Pengujian | Hasil | Bukti |
| --- | --- | --- | --- |
| 1 | 3 alamat `tolak@` + 2 alamat valid, kode sebelum perbaikan | `tolak@` -> `GAGAL`, `penyebab_gagal` **kosong** (0/3) | Gambar 1 |
| 2 | Baris yang sama di-reset ke `MENUNGGU`, kode sesudah perbaikan | `tolak@` -> `GAGAL`, penyebab `gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway` (**3/3**) | Gambar 2 |
| 3 | Alamat valid (`teknisi-ok1`, `teknisi-ok2`) | Tetap `TERKIRIM`, penyebab kosong | Gambar 1–2 |
| 4 | `TestKasus3`: gateway 500/422/400 | **PASS** | Bagian Unit test |
| 5 | `TestKasus4`: gateway mati, koneksi diputus | **PASS** | Bagian Unit test |
| 6 | Tes gagal bila `%w` dibuang atau penyebab tidak dikirim | **FAIL** sesuai harapan | Bagian Unit test |

### Unit test

**`TestKasus3`, propagasi error saat gateway membalas status gagal**

- Tiga subtes: gateway tiruan membalas `500`, `422`, dan `400` dengan body alasan. Diperiksa bahwa:
  - error tidak `nil`;
  - error lolos `errors.Is(err, model.ErrDitolakGateway)`, artinya dibungkus `%w`;
  - error bukan `ErrBelumTerkirim`, jadi tidak dianggap aman dikirim ulang;
  - pesan memuat status dan alasan gateway;
  - gateway hanya dipanggil satu kali.
- Subtes `runWorker`: gateway tiruan menolak `tolak@` dengan `422`. Lewat DB tiruan, `tolak@teknisi1` harus tercatat `GAGAL` dengan penyebab dari gateway, dan `teknisi-ok1` tetap `TERKIRIM` tanpa penyebab.

**`TestKasus4`, propagasi error saat gateway mati atau error jaringan**

- `gateway mati`: `httptest.Server` ditutup sebelum dipanggil.
- `koneksi diputus sebelum gateway menjawab`: handler meng-hijack koneksi lalu menutupnya.
- Untuk keduanya, error harus bisa dibaca sebagai `*url.Error` (`errors.As`), bukan `ErrBelumTerkirim`, dan bukan `ErrDitolakGateway`. `KirimEmail` juga harus berhenti dalam waktu kurang dari 2 detik.
- Subtes `runWorker`: dengan gateway mati, baris tercatat `GAGAL` dengan penyebab `kirim ke gateway: ...`.

DB tiruan (`koneksiTiruan` di `notifikasi_service_test.go`) mencatat argumen `UPDATE ... WHERE status = 'DIPROSES'` per id. Dengan begitu isi `penyebab_gagal` ikut teruji tanpa PostgreSQL.

```text
$ cd go/notifikasi && go test ./service/ -run 'TestKasus3|TestKasus4' -v -count=1
--- PASS: TestKasus3 (0.01s)
    --- PASS: TestKasus3/500_error_gateway (0.00s)
    --- PASS: TestKasus3/422_alamat_ditolak (0.00s)
    --- PASS: TestKasus3/400_payload_ditolak (0.00s)
    --- PASS: TestKasus3/runWorker_mencatat_GAGAL_beserta_penyebab (0.01s)
--- PASS: TestKasus4 (0.01s)
    --- PASS: TestKasus4/gateway_mati (0.00s)
    --- PASS: TestKasus4/koneksi_diputus_sebelum_gateway_menjawab (0.00s)
    --- PASS: TestKasus4/runWorker_mencatat_GAGAL_beserta_penyebab (0.01s)
PASS
ok  	go-notifikasi/service	2.523s
```

`go test ./...` di `go/notifikasi` juga lulus (`TestKasus1`, `TestKasus2`, `TestWorkerPool` tetap PASS).

Pemeriksaan bahwa tes bisa gagal (kode diubah sementara, lalu dikembalikan):

`%w` diganti `%v`:

```text
--- FAIL: TestKasus3/422_alamat_ditolak (0.00s)
    kerangka_test.go:194: error = gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway, harusnya membungkus ErrDitolakGateway (%w)
```

Penyebab tidak dikirim ke `UbahStatus`:

```text
--- FAIL: TestKasus3/runWorker_mencatat_GAGAL_beserta_penyebab (0.01s)
    kerangka_test.go:233: tolak@teknisi1 tercatat "GAGAL" penyebab "", harusnya GAGAL dengan penyebab dari gateway
--- FAIL: TestKasus4/runWorker_mencatat_GAGAL_beserta_penyebab (0.01s)
    kerangka_test.go:309: tercatat "GAGAL" penyebab "", harusnya GAGAL dengan penyebab error jaringan
```

### Bukti gambar

#### 1. Sebelum perbaikan: `GAGAL` tanpa penyebab
![Sebelum perbaikan](evidence-1.png)

Gateway di-reset ke mode bawaan (menolak `tolak@`), lalu 5 baris uji ditambahkan dan diproses:

```sql
INSERT INTO notifikasi (untuk, pesan) VALUES
  ('tolak@teknisi1','Uji T14'),('tolak@teknisi2','Uji T14'),('tolak@teknisi3','Uji T14'),
  ('teknisi-ok1','Uji T14'),('teknisi-ok2','Uji T14');
```

```powershell
curl.exe -X POST localhost:8083/proses
```

```sql
SELECT id, untuk, status, penyebab_gagal FROM notifikasi WHERE pesan = 'Uji T14' ORDER BY id;
```

| id | untuk | status | penyebab_gagal |
| --- | --- | --- | --- |
| 3001 | tolak@teknisi1 | GAGAL | |
| 3002 | tolak@teknisi2 | GAGAL | |
| 3003 | tolak@teknisi3 | GAGAL | |
| 3004 | teknisi-ok1 | TERKIRIM | |
| 3005 | teknisi-ok2 | TERKIRIM | |

Status sudah tidak `TERKIRIM`, tetapi tidak ada catatan kenapa tiga alamat itu gagal.

#### 2. Sesudah perbaikan: penyebab tercatat
![Sesudah perbaikan](evidence-2.png)

Layanan dibangun ulang dengan kode baru, gateway di-reset, dan baris uji dikembalikan ke `MENUNGGU`:

```sql
UPDATE notifikasi SET status = 'MENUNGGU', penyebab_gagal = NULL WHERE pesan = 'Uji T14';
```

Setelah `POST /proses`, query yang sama menghasilkan:

| id | untuk | status | penyebab_gagal |
| --- | --- | --- | --- |
| 3001 | tolak@teknisi1 | GAGAL | gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway |
| 3002 | tolak@teknisi2 | GAGAL | gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway |
| 3003 | tolak@teknisi3 | GAGAL | gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway |
| 3004 | teknisi-ok1 | TERKIRIM | |
| 3005 | teknisi-ok2 | TERKIRIM | |

Alamat valid tetap `TERKIRIM` tanpa penyebab, sesuai batasan tiket.

### Cara cek mandiri

```powershell
docker compose up -d --build go-notifikasi
curl.exe -X POST localhost:8090/admin/reset
docker compose exec -T postgres psql -U postgres -d inventori_dev -c "INSERT INTO notifikasi (untuk, pesan) VALUES ('tolak@teknisi1','Uji T14'),('teknisi-ok1','Uji T14');"
curl.exe -X POST localhost:8083/proses
docker compose exec -T postgres psql -U postgres -d inventori_dev -c "SELECT untuk, status, penyebab_gagal FROM notifikasi WHERE untuk LIKE 'tolak@%';"
```

Bersihkan baris uji setelahnya:

```powershell
docker compose exec -T postgres psql -U postgres -d inventori_dev -c "DELETE FROM notifikasi WHERE pesan = 'Uji T14';"
```

Unit test:

```powershell
cd go/notifikasi
go test ./... -v -count=1
```

### Risiko tersisa

| Risiko | Dampak | Tindak lanjut |
| --- | --- | --- |
| Baris `GAGAL` tidak dikirim ulang otomatis | Gangguan jaringan sesaat membuat pengingat berhenti di `GAGAL` | Kirim ulang manual (`UPDATE ... SET status = 'MENUNGGU'`) atau retry terbatas dengan backoff (T21) |
| Body gateway disimpan apa adanya (maks. 512 byte) | Bila gateway memasukkan data sensitif di pesan error, data itu ikut tersimpan | Gateway saat ini hanya mengirim teks pendek; batasi atau saring bila gateway asli berbeda |
| Gateway lambat masih ditunggu sampai `sendLimit` (4 detik) | Worker tertahan sampai timeout | Ditangani di T16 (timeout HTTP client) |
