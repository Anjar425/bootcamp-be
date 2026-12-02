# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar dan log ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T12` | Layanan notifikasi kehabisan koneksi database | Unit test worker pool lulus; puncak koneksi 63 -> 11 (10 layanan + 1 pemantau); 3000 notifikasi terkirim tepat sekali. |

---

## T12. Layanan notifikasi kehabisan koneksi database

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas yang diubah | `go/notifikasi/main.go`, `go/notifikasi/service/notifikasi_service.go`, `go/notifikasi/repository/notifikasi_repository.go`, `go/notifikasi/controller/notifikasi_controller.go` |
| Unit test | `go/notifikasi/service/notifikasi_service_test.go` (berkas baru) |
| Log unit test | [`hasil-go-test.log`](hasil-go-test.log) (`go test ./... -v` di `go/notifikasi`) |
| Alat ukur koneksi | Loop PowerShell yang membaca `pg_stat_activity` setiap 200 ms |
| Batas server | `max_connections = 100` (`SHOW max_connections`) |

### Cara mengukur koneksi

```powershell
while ($true) {
    $time = Get-Date -Format "HH:mm:ss.fff"
    $result = docker compose exec -T postgres psql -U postgres -d inventori_dev -t -c "SELECT count(*) FROM pg_stat_activity WHERE datname = 'inventori_dev';"
    Write-Host "[$time] Koneksi aktif: $($result.Trim())"
    Start-Sleep -Milliseconds 200
}
```

Sesi `psql` pemantau ikut terhitung, sehingga angka **1** adalah kondisi diam dan batas yang diharapkan saat proses adalah **11** (10 koneksi layanan + 1 pemantau).

### Penyebab di kode lama

```go
for _, n := range daftar {
	go func(item model.Notifikasi) {
		_ = s.repo.TandaiTerkirim(item.ID)
		_ = s.KirimEmail(item.Untuk, item.Pesan)
	}(n)
}
```

| Masalah | Akibat |
| --- | --- |
| Satu goroutine per notifikasi (3000 sekaligus) | Ribuan query berjalan bersamaan |
| `*sql.DB` tanpa `SetMaxOpenConns` | Pool membuka koneksi baru untuk setiap query yang menunggu sampai PostgreSQL menolak (`too many clients`) |
| Error `TandaiTerkirim` diabaikan (`_ =`) | Baris yang update-nya ditolak tetap `MENUNGGU` tanpa jejak error |
| Status ditulis `TERKIRIM` **sebelum** email dikirim | Status tidak mencerminkan hasil kiriman |

### Perubahan

**1. Batas pool koneksi di `main.go` (DB disuntikkan, bukan global)**

```go
db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
// ...
db.SetMaxOpenConns(10)
defer db.Close()

notifRepo := repository.NewNotifikasiRepository(db)
notifSvc := service.NewNotifikasiService(notifRepo)
```

**2. Worker pool 10 goroutine di `notifikasi_service.go`**

```go
const maxWorker = 10

func (s *NotifikasiService) runWorker(daftar []model.Notifikasi) {
	s.mu.Lock() 
	defer s.mu.Unlock()

	jobs := make(chan model.Notifikasi)
	var wg sync.WaitGroup

	for range maxWorker {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				diklaim, err := s.repo.UbahStatus(ctx, item.ID, "MENUNGGU", "DIPROSES")
				if err != nil || !diklaim {
					continue
				}
				status := "TERKIRIM"
				if err := s.KirimEmail(item.Untuk, item.Pesan); err != nil {
					status = "GAGAL"
				}
				s.repo.UbahStatus(ctx, item.ID, "DIPROSES", status)
			}
		}()
	}
	for _, item := range daftar {
		jobs <- item
	}
	close(jobs)
	wg.Wait()
}
```

**3. Klaim baris secara atomik di repository**

```sql
UPDATE notifikasi SET status = $1 WHERE id = $2 AND status = $3
```

Worker hanya mengirim bila `RowsAffected = 1`, sehingga satu baris tidak bisa dikirim oleh dua worker.

**Keputusan:** worker pool tetap 10 + `SetMaxOpenConns(10)`, bukan goroutine per notifikasi yang dibatasi semaphore. Semaphore tetap membuat 3000 goroutine yang menunggu, dan batasnya tersebar di dua tempat. Risikonya, hanya 10 kiriman berjalan bersamaan saat gateway lambat.

### Hasil per kasus

| # | Pengujian | Hasil | Bukti |
| --- | --- | --- | --- |
| 1 | Puncak koneksi, kode lama | **63**, lalu `too many clients` | Gambar 1–2 |
| 2 | Status tabel setelah proses, kode lama | 2537 `TERKIRIM`, **463 `MENUNGGU`** tertinggal | Gambar 3 |
| 3 | Puncak koneksi, kode baru | **11** (10 layanan + 1 pemantau) | Gambar 4 |
| 4 | Unit test `TestWorkerPool` (300 notifikasi) | **PASS** (puncak kirim 10, puncak koneksi 10) | [`hasil-go-test.log`](hasil-go-test.log) |
| 5 | Unit test gagal bila batas dilanggar | `maxWorker = 50` -> **FAIL** (puncak 50 > 10) | Bagian Unit test |
| 6 | Kiriman gateway vs `TERKIRIM` di DB | 3000 = 3000, 118 alamat, 0 beda | Gambar 5 |

### Unit test

Berkas baru `go/notifikasi/service/notifikasi_service_test.go` berisi satu tes, `TestWorkerPool`, dengan gaya yang sama seperti `kerangka_test.go`:

- **Gateway tiruan** (`httptest.Server`) mencatat jumlah request yang berjalan bersamaan (`atomic.Int32`) dan kiriman per alamat, dengan jeda 10 ms agar worker benar-benar tumpang tindih.
- **Database tiruan** (`driver.Connector` untuk `sql.OpenDB`) menganggap setiap `UPDATE` berhasil dan mencatat koneksi terbuka terbanyak. `*sql.DB` dan `SetMaxOpenConns(10)` yang dipakai adalah yang asli, jadi batas pool ikut teruji tanpa PostgreSQL.
- 300 notifikasi diproses lewat `runWorker`, lalu diperiksa: request bersamaan ≤ 10 dan > 1 (benar-benar paralel), koneksi DB ≤ 10, dan setiap alamat terkirim tepat 1 kali.
- Asersi memakai angka tetap `batas = 10` dari tiket, bukan `maxWorker`, agar tes tetap menangkap kesalahan bila konstanta itu dinaikkan.

```text
$ cd go/notifikasi && go test ./... -v -count=1
=== RUN   TestWorkerPool
    notifikasi_service_test.go:77: notifikasi=300 puncak_kirim=10 puncak_koneksi_db=10
--- PASS: TestWorkerPool (0.47s)
PASS
ok  	go-notifikasi/service	3.296s
```

Pemeriksaan bahwa tes bisa gagal (`maxWorker` sementara diubah ke 50, lalu dikembalikan ke 10):

```text
--- FAIL: TestWorkerPool (0.15s)
    notifikasi_service_test.go:61: pengiriman bersamaan 50, melebihi batas 10
    notifikasi_service_test.go:77: notifikasi=300 puncak_kirim=50 puncak_koneksi_db=10
FAIL
```

### Bukti gambar

#### 1. Kode lama: koneksi melonjak ke 63
![Koneksi melonjak ke 63](evidence-1.png)

Dari kondisi diam 1 koneksi (pemantau), begitu `POST /proses` dijalankan angkanya naik ke 2 lalu langsung **63** dalam setengah detik. Jumlah koneksi naik sebanding dengan jumlah notifikasi yang diproses bersamaan.

#### 2. Kode lama: PostgreSQL menolak koneksi baru
![too many clients](evidence-2.png)

```text
psql: error: connection to server on socket "/run/postgresql/.s.PGSQL.5432" failed: FATAL:  sorry, too many clients already
```

Batas `max_connections = 100` habis, sampai sesi `psql` pemantau sendiri ikut ditolak. Layanan lain yang memakai `inventori_dev` pada saat itu juga akan ditolak.

#### 3. Kode lama: 463 notifikasi tertinggal
![Status setelah proses kode lama](evidence-3.png)

Pemantauan masih menunjukkan lonjakan 19, 40, dan 28 koneksi. Setelah proses selesai:

```sql
SELECT status, count(*) FROM notifikasi GROUP BY status;
```

| status | count |
| --- | ---: |
| TERKIRIM | 2537 |
| MENUNGGU | 463 |

463 dari 3000 baris tidak pernah tercatat, karena update-nya ditolak database dan error-nya diabaikan.

#### 4. Kode baru: puncak 11 koneksi
![Koneksi kode baru](evidence-4.png)

Saat `POST /proses` (respons `202 {"status":"diproses"}`), koneksi naik dari 1 ke **11** lalu turun ke 3 (koneksi idle di pool + pemantau). Angka 11 = 10 koneksi layanan (`SetMaxOpenConns(10)`) + 1 sesi pemantau. Tidak ada error `too many clients`.

#### 5. Semua notifikasi terkirim tepat sekali
![Statistik gateway](evidence-5.png)

`GET localhost:8090/admin/statistik` setelah seluruh notifikasi diproses: `dibatalkan` 0, dan jumlah per alamat sama dengan query DB:

```sql
SELECT untuk, count(*) FROM notifikasi WHERE status = 'TERKIRIM' GROUP BY untuk ORDER BY untuk;
```

Perbandingan seluruh alamat dengan skrip menghasilkan `alamat db 118 gw 118 total db 3000 gw 3000 beda 0`. Pengambilan statistik ini dilakukan pada build yang sudah memuat worker pool T12 (beserta perubahan graceful shutdown T13).

### Perbandingan sebelum dan sesudah

| Ukuran | Sebelum | Sesudah |
| --- | ---: | ---: |
| Goroutine pengirim | 1 per notifikasi (3000) | 10 |
| Batas pool koneksi | tidak ada | 10 |
| Puncak koneksi `inventori_dev` (termasuk pemantau) | 63, lalu `too many clients` | 11 |
| Baris tertinggal `MENUNGGU` | 463 | 0 |
| Unit test worker pool | – | `TestWorkerPool` PASS |
