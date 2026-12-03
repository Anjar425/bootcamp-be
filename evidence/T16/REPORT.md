# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T16` | Semua worker tergantung saat gateway email lambat (Bonus) | Sebelum: gateway lambat 8 s -> **3000/3000 `GAGAL`** (`context deadline exceeded`), 0 terkirim. Sesudah: request lambat dibatalkan `http.Client.Timeout` dan kembali `MENUNGGU` untuk dicoba ulang. `TestKasus5` dan `TestKasus6` **PASS**. |

---

## T16. Semua worker tergantung saat gateway email lambat (Bonus)

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas yang diubah | `go/notifikasi/service/notifikasi_service.go` |
| Unit test | `go/notifikasi/service/kerangka_test.go` (`TestKasus5`, `TestKasus6`) |
| Batas waktu per request | `http.Client{Timeout: sendLimit}` (`sendLimit = 4 * time.Second`) |
| Batas koneksi DB | Tetap `SetMaxOpenConns(10)` dan `maxWorkers = 10` (tidak diubah) |
| Gateway tiruan | `POST /admin/mode {"delay_ms":8000}` membuat setiap kiriman tertahan 8 detik. `prefix_lambat` membatasi ke alamat tertentu |
| Library baru | Tidak ada (`net` dari standard library) |

### Penyebab

Kode awal layanan notifikasi memanggil gateway dengan `http.DefaultClient` tanpa batas waktu. Satu alamat yang lambat menahan worker sampai gateway menjawab, dan ketika 10 alamat lambat terambil bersamaan, ke-10 worker berhenti sehingga alamat lain ikut tertahan.

Sejak graceful shutdown (T13), setiap kiriman di `runWorker` sudah dibungkus `context.WithTimeout(sendLimit)`, jadi worker tidak lagi menunggu tanpa batas. Masih ada dua masalah:

```go
resp, err := http.DefaultClient.Do(req)
if err != nil {
	return fmt.Errorf("kirim ke gateway: %w", err)
}
```

| Masalah | Akibat |
| --- | --- |
| `http.DefaultClient` tidak punya `Timeout` | Batas waktu hanya ada bila pemanggil memberi context berbatas. `KirimEmail` dengan context tanpa batas tetap bisa menggantung |
| Timeout diperlakukan sama dengan error lain | Kiriman yang hanya lambat langsung dicatat **`GAGAL`** dan tidak pernah dicoba ulang (Gambar 2, 4, 6) |

### Perubahan

**1. `http.Client` dengan timeout, disuntikkan lewat struct**

```go
type NotifikasiService struct {
	ctx    context.Context
	repo   *repository.NotifikasiRepository
	client *http.Client
	mu     sync.Mutex
	wg     sync.WaitGroup
}

func NewNotifikasiService(ctx context.Context, repo *repository.NotifikasiRepository) *NotifikasiService {
	return &NotifikasiService{
		ctx:    ctx,
		repo:   repo,
		client: &http.Client{Timeout: sendLimit},
	}
}
```

**2. Timeout ditandai untuk dicoba ulang**

```go
resp, err := s.client.Do(req)
if err != nil {
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return fmt.Errorf("%w: %w", model.ErrBelumTerkirim, err)
	}
	return fmt.Errorf("kirim ke gateway: %w", err)
}
```

`url.Error.Timeout()` bernilai `true` untuk `Client.Timeout` maupun deadline context. Error yang membungkus `ErrBelumTerkirim` sudah ditangani `runWorker` sejak T13:

```go
if errors.Is(err, model.ErrBelumTerkirim) {
	status = "MENUNGGU"
} else if err != nil {
	status, penyebab = "GAGAL", err.Error()
}
```

Baris yang kembali `MENUNGGU` diambil lagi oleh `RunAutomatic` pada putaran berikutnya (setiap 5 detik).

| Kejadian | Error | Status di DB |
| --- | --- | --- |
| 2xx | `nil` | `TERKIRIM` |
| Gateway lebih lambat dari `sendLimit` | membungkus `ErrBelumTerkirim` + `net.Error` timeout | `MENUNGGU` (dicoba ulang) |
| 503 sampai context berakhir / shutdown | membungkus `ErrBelumTerkirim` | `MENUNGGU` |
| 4xx/5xx lain | membungkus `ErrDitolakGateway` | `GAGAL` + penyebab (T14) |
| Gateway mati / koneksi diputus | `kirim ke gateway: ...` | `GAGAL` + penyebab (T14) |

### Keputusan

| Keputusan | Alternatif yang ditolak | Alasan dan risiko |
| --- | --- | --- |
| `http.Client` dengan `Timeout` disimpan di struct service | Tetap `http.DefaultClient` dan hanya mengandalkan context dari pemanggil | Setiap request punya batas sendiri walaupun pemanggil lupa memberi context berbatas, dan tes bisa mengganti client dengan timeout pendek. |
| Timeout dikembalikan ke `MENUNGGU` | Timeout dicatat `GAGAL` seperti error lain | Gateway yang lambat belum tentu menolak. Gateway tiruan juga tidak mencatat kiriman yang dibatalkan klien, jadi aman dicoba ulang tanpa kiriman ganda. Risikonya, alamat yang terus lambat dicoba ulang tanpa batas (lihat Risiko tersisa). |
| Jumlah worker dan pool DB tetap 10 | Menaikkan worker agar alamat normal tidak tertahan | Batasan tiket: batas koneksi DB tidak boleh turun, dan T12 sudah menetapkan 10. Worker tidak memegang koneksi DB selama menunggu gateway, jadi timeout cukup untuk melepas worker. |

### Hasil per kasus

| # | Pengujian | Hasil | Bukti |
| --- | --- | --- | --- |
| 1 | `POST /proses` saat gateway lambat 8 s | `time_total` 0.21 s (proses berjalan di latar) | Gambar 1 |
| 2 | Status di tengah proses, kode sebelum | `DIPROSES` 10, `GAGAL` 1390, `MENUNGGU` 1600 | Gambar 2 |
| 3 | Statistik gateway di tengah proses | `dibatalkan` 1420, `terkirim` `{}`, `total_request` 1430 | Gambar 3 |
| 4 | Isi `penyebab_gagal`, kode sebelum | `kirim ke gateway: Post "http://gateway-email:8090/kirim": context deadline exceeded` | Gambar 4 |
| 5 | Statistik gateway akhir, kode sebelum | `dibatalkan` 3000, `terkirim` `{}`, `total_request` 3000 | Gambar 5 |
| 6 | Status akhir, kode sebelum | **`GAGAL` 3000**, tidak ada yang dicoba ulang | Gambar 6 |
| 7 | Kode sebelum, hanya `user001` lambat 8 s (`prefix_lambat`) | `user001` -> `GAGAL` (`context deadline exceeded`). `user002` dst. tetap `TERKIRIM`. Gateway `dibatalkan` 20 | Gambar 7–9 |
| 8 | Unit test `TestKasus5` (timeout context) | **PASS** | Bagian Unit test |
| 9 | Unit test `TestKasus6` (timeout `http.Client`, alamat lambat tidak menahan alamat lain) | **PASS**, 50 notifikasi (10 lambat) selesai dalam 227 ms | Bagian Unit test |
| 10 | Tes gagal bila perbaikan dibuang | **FAIL** sesuai harapan | Bagian Unit test |

Waktu selesai uji beban sebelum perbaikan (semua alamat lambat 8 s): setiap kiriman habis di batas 4 s, sehingga 3000 kiriman / 10 worker × 4 s ≈ **1200 s (±20 menit)** dan seluruhnya berakhir `GAGAL`.

### Unit test

**`TestKasus5`: pembatalan lewat `context.WithTimeout`**

- Gateway tiruan menahan respons 2 detik. `KirimEmail` dipanggil dengan context 200 ms.
- Diperiksa:
  - error `context.DeadlineExceeded` sekaligus `ErrBelumTerkirim` (dicoba ulang).
  - fungsi kembali dalam < 1 detik.
  - gateway mencatat 1 request dibatalkan dan 0 kiriman.

**`TestKasus6`: timeout `http.Client` terhadap server tiruan lambat**

| Subtes | Yang diuji |
| --- | --- |
| `client_bawaan_punya_timeout` | `NewNotifikasiService` mengisi `client.Timeout` > 0 dan ≤ `sendLimit` |
| `request_lambat_dibatalkan_oleh_Client.Timeout` | `client.Timeout` 200 ms dengan context **tanpa batas**: request berhenti sendiri, error `net.Error` timeout dan `ErrBelumTerkirim`, kembali < 1 detik |
| `alamat_lambat_tidak_menahan_alamat_lain` | 10 alamat `lambat..` di depan antrean (sebanyak worker) + 40 alamat normal, gateway lambat 2 detik. `runWorker` selesai jauh di bawah 2 detik. alamat lambat `MENUNGGU`, 40 alamat normal `TERKIRIM` tepat sekali, tidak ada alamat lambat yang tercatat diterima gateway |

Handler gateway tiruan membaca body request lebih dulu (seperti gateway asli yang men-decode JSON), sehingga server mendeteksi klien yang memutus koneksi.

```text
$ cd go/notifikasi && go test ./service/ -run 'TestKasus5|TestKasus6' -v -count=1
=== RUN   TestKasus5
--- PASS: TestKasus5 (0.20s)
=== RUN   TestKasus6
=== RUN   TestKasus6/client_bawaan_punya_timeout
=== RUN   TestKasus6/request_lambat_dibatalkan_oleh_Client.Timeout
=== RUN   TestKasus6/alamat_lambat_tidak_menahan_alamat_lain
    kerangka_test.go:486: 50 notifikasi (10 lambat) selesai dalam 227ms
--- PASS: TestKasus6 (0.43s)
    --- PASS: TestKasus6/client_bawaan_punya_timeout (0.00s)
    --- PASS: TestKasus6/request_lambat_dibatalkan_oleh_Client.Timeout (0.20s)
    --- PASS: TestKasus6/alamat_lambat_tidak_menahan_alamat_lain (0.23s)
PASS
ok  	go-notifikasi/service	2.989s
```

`go test ./...` di `go/notifikasi` juga lulus. `TestKasus1`–`TestKasus4` dan `TestWorkerPool` tetap PASS.

Pemeriksaan bahwa tes bisa gagal (kode diubah sementara, lalu dikembalikan):

Kembali ke `http.DefaultClient`:

```text
--- FAIL: TestKasus6/request_lambat_dibatalkan_oleh_Client.Timeout (2.00s)
    kerangka_test.go:404: error = <nil>, harusnya timeout dari http.Client
--- FAIL: TestKasus6/alamat_lambat_tidak_menahan_alamat_lain (2.03s)
    kerangka_test.go:456: runWorker selesai setelah 2.0271327s, harusnya jauh di bawah 2s (tidak menunggu gateway lambat)
    kerangka_test.go:464: lambat01 tercatat "TERKIRIM", harusnya MENUNGGU (dicoba ulang)
```

Timeout tidak dibedakan (dicatat `GAGAL`):

```text
--- FAIL: TestKasus5 (0.20s)
    kerangka_test.go:349: error = kirim ke gateway: Post "http://127.0.0.1:7395/kirim": context deadline exceeded, harusnya ErrBelumTerkirim agar dicoba ulang
--- FAIL: TestKasus6/alamat_lambat_tidak_menahan_alamat_lain (0.23s)
    kerangka_test.go:464: lambat01 tercatat "GAGAL", harusnya MENUNGGU (dicoba ulang)
```

### Bukti gambar

Gambar 1–6 diambil dengan kode **sebelum** perbaikan, gateway dalam mode `{"delay_ms":8000}` (semua alamat lambat), 3000 notifikasi `MENUNGGU`.

#### 1. `POST /proses` langsung kembali
![time_total proses](evidence-1.png)

```text
curl -s -o /dev/null -w '%{time_total}' -X POST localhost:8083/proses
'0.206638'
```

`/proses` membalas `202` dalam 0.21 detik karena pengiriman berjalan di latar, jadi waktu uji beban diukur dari status tabel, bukan dari `time_total`.

#### 2. Di tengah proses: kiriman lambat langsung `GAGAL`
![Status di tengah proses](evidence-2.png)

| status | count |
| --- | ---: |
| DIPROSES | 10 |
| GAGAL | 1390 |
| MENUNGGU | 1600 |

10 worker bekerja bersamaan. Setiap kiriman habis di batas 4 detik lalu dicatat `GAGAL`.

#### 3. Gateway: semua request dibatalkan klien
![Statistik gateway tengah proses](evidence-3.png)

`GET localhost:8090/admin/statistik`: `dibatalkan` 1420, `terkirim` `{}`, `total_request` 1430. Tidak ada satu pun email yang benar-benar terkirim.

#### 4. Penyebab yang tercatat
![penyebab_gagal](evidence-4.png)

Setiap baris `GAGAL` berisi `kirim ke gateway: Post "http://gateway-email:8090/kirim": context deadline exceeded`. Penyebabnya benar (gateway lambat), tetapi statusnya final: baris ini tidak akan dicoba lagi walaupun gateway kembali normal.

#### 5. Gateway akhir: 3000 dibatalkan
![Statistik gateway akhir](evidence-5.png)

`dibatalkan` 3000, `terkirim` `{}`, `total_request` 3000.

#### 6. Status akhir: 3000 `GAGAL`
![Status akhir](evidence-6.png)

```sql
SELECT status, count(*) FROM notifikasi GROUP BY status;
```

| status | count |
| --- | ---: |
| GAGAL | 3000 |

Gambar 7–9 juga diambil dengan kode **sebelum** perbaikan (container `go-notifikasi` belum dibangun ulang), tetapi hanya satu alamat yang dibuat lambat.

#### 7. Mode gateway: hanya `user001` lambat
![Mode gateway prefix](evidence-7.png)

```json
{ "delay_ms": 8000, "prefix_lambat": "user001" }
```

Gateway membalas `204 No Content` hanya kiriman ke `user001` yang ditahan 8 detik.

#### 8. Alamat lambat `GAGAL`, alamat lain tetap terkirim
![Status per alamat](evidence-8.png)

Setelah `UPDATE ... SET status = 'MENUNGGU'` (3000 baris) dan `POST /proses` (`time_total` 0.21 s), query per alamat menunjukkan:

| untuk | status | penyebab_gagal |
| --- | --- | --- |
| user001 | `GAGAL` / `DIPROSES` | `kirim ke gateway: Post "http://gateway-email:8090/kirim": context deadline exceeded` |
| user002 | `TERKIRIM` | |

Batas 4 detik dari context sudah mencegah worker tertahan selamanya, jadi alamat lain tetap mengalir. Masalah yang tersisa: kiriman `user001` yang hanya lambat langsung dicatat `GAGAL` final dan tidak dicoba ulang.

#### 9. Statistik gateway
![Statistik gateway prefix](evidence-9.png)

`dibatalkan` 20 (semua kiriman `user001` yang habis waktu), sedangkan `terkirim` berisi alamat lain, misalnya `user002` 21, `user003` 26, `user004` 17.
