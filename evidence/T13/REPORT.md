# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar dan log ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T13` | Pengingat hilang atau ganda saat layanan di-restart | Unit test lulus, shutdown bersih, uji restart lokal: gateway 3000 = DB 3000 (0 hilang, 0 ganda). Sisa pengingat `MENUNGGU` dilanjutkan otomatis saat layanan start. |

---

## T13. Pengingat hilang atau ganda saat layanan di-restart

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas yang diubah | `go/notifikasi/main.go`, `go/notifikasi/service/notifikasi_service.go`, `go/notifikasi/service/kerangka_test.go` |
| Log unit test | Ditulis di bagian [Unit test](#unit-test) (`go test ./... -v` di `go/notifikasi`) |
| Log container | Diringkas di bagian [Log shutdown](#log-shutdown) (`docker logs -t bootcamp-backend-go-notifikasi`) |
| Statistik gateway | Diringkas di Bukti gambar 2 dan 7 (`GET localhost:8090/admin/statistik`) |
| Batas waktu shutdown | 9 detik di aplikasi, di bawah batas 10 detik `docker compose stop` |

### Penyebab di kode lama

Satu baris `notifikasi` melewati tiga langkah: diklaim `MENUNGGU -> DIPROSES`, dikirim ke gateway, lalu ditulis `TERKIRIM`/`GAGAL`.

| Masalah di kode lama | Akibat saat `SIGTERM` |
| --- | --- |
| `main` tidak menangani sinyal; `http.ListenAndServe` langsung dibungkus `log.Fatal` | Proses mati seketika, worker tidak sempat menyelesaikan baris yang sedang dikerjakan |
| Worker memakai `context.Background()` (`go s.runWorker(daftar)`) | Tidak ada cara memberi tahu worker untuk berhenti mengambil baris baru |
| Baris tertinggal di `DIPROSES` | Status ambigu: sebagian sudah diterima gateway, sebagian belum. Dibiarkan = **hilang** (`DaftarMenunggu` hanya membaca `MENUNGGU`); dikembalikan ke antrean = **ganda** |
| `KirimEmail` mengulang tanpa henti pada error jaringan dan 503, tanpa context | Request yang error bisa sudah sampai di gateway lalu dikirim lagi (**ganda**), dan tidak bisa dihentikan saat shutdown |
| Worker hanya dimulai oleh `POST /proses` | Setelah layanan menyala lagi, sisa baris `MENUNGGU` tidak dilanjutkan sampai ada yang memanggil `/proses` |

### Perubahan

**1. Menangkap sinyal dan menunggu worker (`main.go`)**

```go
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()
// ...
notifSvc := service.NewNotifikasiService(ctx, notifRepo)
// ...
<-ctx.Done()

shutdownCtx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
defer cancel()

if err := srv.Shutdown(shutdownCtx); err != nil {
	log.Printf("shutdown server: %v", err)
}

selesai := make(chan struct{})
go func() {
	notifSvc.Wait() 
	close(selesai)
}()

select {
case <-selesai:
	LogPekerja("shutdown")
case <-shutdownCtx.Done():
	LogPekerja("shutdown time limit reached; some workers are still running.")
}
```

**2. Berhenti membagi job, tetapi menyelesaikan kiriman yang sudah berjalan (`notifikasi_service.go`)**

```go
for item := range jobs {
	if ctx.Err() != nil {
		continue
	}
	// ...
	kirimCtx, cancel := context.WithTimeout(context.Background(), batasKirim) 
	err = s.KirimEmail(kirimCtx, item.Untuk, item.Pesan)
	cancel()

	status := "TERKIRIM"
	if errors.Is(err, errBelumTerkirim) {
		status = "MENUNGGU" 
	} else if err != nil {
		status = "GAGAL"
	}
}
```

```go
bagikan:
	for _, item := range daftar {
		select {
		case <-ctx.Done():
			break bagikan 
		case jobs <- item:
		}
	}
```

**3. `KirimEmail` menghormati context dan tidak mengulang error yang ambigu**

| Kondisi | Perilaku baru |
| --- | --- |
| Context batal sebelum request dikirim | `errBelumTerkirim` + `context.Canceled`/`DeadlineExceeded` → status kembali `MENUNGGU` |
| Gateway 2xx | Terkirim |
| Gateway 503 | Dicoba ulang dengan jeda 200 ms sampai batas waktu |
| Gateway 4xx/5xx lain, error jaringan | Error biasa → `GAGAL`, tidak diulang agar tidak ganda |

**Keputusan:** kiriman yang sudah berjalan memakai context sendiri, **bukan** context shutdown. Membatalkan request di tengah jalan bisa memutus koneksi setelah gateway mencatat kiriman, sehingga status kembali ambigu. Waktu terburuk per worker ±6 detik (4 detik kirim + 2 detik update), masih di bawah batas tunggu 9 detik.

**4. Melanjutkan pengingat tertunda saat layanan start (`main.go`)**

Graceful shutdown membuat setiap baris berakhir di status pasti (`TERKIRIM`, `GAGAL`, atau kembali `MENUNGGU`), tetapi sisa `MENUNGGU` itu baru diproses lagi bila ada yang memanggil `POST /proses`. Agar restart tidak meninggalkan pengingat yang menggantung, `main` memanggil `ProsesPeriode` sekali setelah server HTTP berjalan:

```go
go func() {
	if err := notifSvc.ProsesPeriode(ctx); err != nil {
		log.Printf("lanjutkan pengingat tertunda: %v", err)
	}
}()
```

| Pertanyaan | Jawaban |
| --- | --- |
| Bisa ganda bila `/proses` juga dipanggil setelah restart? | Tidak. Setiap baris tetap diklaim `MENUNGGU -> DIPROSES` dan hanya dikirim bila `RowsAffected = 1`; dua run diserialkan oleh `s.mu`. |
| Ikut graceful shutdown? | Ya. `ProsesPeriode` memanggil `s.wg.Add(1)`, jadi `notifSvc.Wait()` ikut menunggu run ini. |
| Database sudah siap saat start? | `go-notifikasi` di `docker-compose.yml` menunggu postgres `service_healthy`. Bila query gagal, error dicatat di log. |

**Keputusan:** melanjutkan otomatis sekali saat start, **bukan** menunggu `/proses` manual dan **bukan** poller berkala. Poller berkala juga akan menuntaskan sisa pengingat, tetapi menambah query rutin ke database dan membuat waktu kirim tidak lagi dikendalikan oleh `/proses`. Risikonya, setiap kali layanan menyala, semua baris `MENUNGGU` langsung diproses, termasuk saat start pertama.

### Hasil per kasus

| # | Pengujian | Hasil | Bukti |
| --- | --- | --- | --- |
| 1 | `TestKasus1`: kiriman dianggap terkirim hanya bila gateway 2xx (7 subtes) | **PASS** | [Unit test](#unit-test) |
| 2 | `TestKasus2`: context dibatalkan, worker berhenti tanpa mengirim (2 subtes) | **PASS**, gateway menerima 0 request | [Unit test](#unit-test) |
| 3 | Layanan dihentikan dua kali di tengah proses | Dua kali `shutdown` bersih | [Log shutdown](#log-shutdown) |
| 4 | Status tabel setelah dihentikan di tengah proses | `TERKIRIM` 2537 + `MENUNGGU` 463 = 3000, **0 `DIPROSES`** | Gambar 1 |
| 5 | Kiriman diterima gateway vs `TERKIRIM` di DB per alamat | 3000 = 3000, 118 alamat, **0 alamat berbeda**, `dibatalkan` 0 | Gambar 2–3, skrip pembanding |
| 6 | Restart di tengah proses **tanpa** memanggil `/proses` lagi (auto-resume) | Setelah stop: `TERKIRIM` 661 + `MENUNGGU` 2339, **0 `DIPROSES`**. Setelah start: **`TERKIRIM` 3000**, 118 alamat, `dibatalkan` 0 | Gambar 4–7, [Log shutdown](#log-shutdown) |

### Unit test

```text
$ cd go/notifikasi && go test ./... -v -count=1
=== RUN   TestKasus1
--- PASS: TestKasus1 (0.51s)
    --- PASS: TestKasus1/200_OK (0.00s)
    --- PASS: TestKasus1/201_Created (0.00s)
    --- PASS: TestKasus1/204_No_Content (0.00s)
    --- PASS: TestKasus1/400_Bad_Request (0.00s)
    --- PASS: TestKasus1/422_ditolak_gateway (0.00s)
    --- PASS: TestKasus1/500_error_gateway (0.00s)
    --- PASS: TestKasus1/503_terus_sampai_batas_waktu (0.50s)
=== RUN   TestKasus2
--- PASS: TestKasus2 (0.00s)
    --- PASS: TestKasus2/KirimEmail_tidak_mengirim (0.00s)
    --- PASS: TestKasus2/runWorker_berhenti_tanpa_memproses (0.00s)
PASS
ok  	go-notifikasi/service	3.144s
```

Isi `TestKasus2`:
- Context dibatalkan **sebelum** service dipakai, sehingga hasilnya deterministik (tidak bergantung pada waktu acak).
- `KirimEmail` harus mengembalikan `context.Canceled` **dan** `errBelumTerkirim` (aman dikembalikan ke `MENUNGGU`).
- `runWorker` dengan 3 jadwal harus selesai dalam < 2 detik. Repository sengaja `nil`, jadi bila worker masih mencoba mengklaim baris, tes langsung panik.
- Gateway tiruan (`httptest.Server`) harus menerima **0** request.

Tes lain di `kerangka_test.go` (`TestKasus3` dst.) milik tiket lain dan masih `SKIP`.

### Log shutdown

```text
2026/12/02 01:36:38 go-notifikasi berjalan di :8083
2026/12/02 01:40:32 shutdown
2026/12/02 01:40:38 go-notifikasi berjalan di :8083
2026/12/02 01:41:38 shutdown
2026/12/02 01:41:48 go-notifikasi berjalan di :8083
```

Kedua penghentian (`docker compose stop go-notifikasi`) mencetak `shutdown`, artinya semua worker selesai sebelum batas 9 detik. Pesan `shutdown time limit reached` tidak pernah muncul. Waktu log dalam UTC.

Uji auto-resume (kasus 6), potongan log container:

```text
2026-12-02T06:15:11.374156313Z 2026/12/02 06:15:11 shutdown
2026-12-02T06:15:35.553630978Z 2026/12/02 06:15:35 go-notifikasi berjalan di :8083
```

Penghentian di tengah proses tetap bersih (`shutdown`, tanpa `shutdown time limit reached`). Setelah layanan berjalan lagi, sisa pengingat diproses tanpa memanggil `/proses`. Log container juga mencatat empat percobaan restart lain di hari yang sama (04:51–04:57 UTC), dan semuanya diakhiri `shutdown` yang bersih.

### Bukti gambar

#### 1. Status tabel setelah layanan dihentikan di tengah proses
![Status notifikasi setelah stop di tengah proses](evidence-1.png)

```sql
SELECT status, count(*) FROM notifikasi GROUP BY status;
```

| status | count |
| --- | ---: |
| TERKIRIM | 2537 |
| MENUNGGU | 463 |

Tidak ada baris `DIPROSES`. Setiap baris yang sempat diklaim worker diselesaikan sampai statusnya pasti, dan baris yang belum disentuh tetap `MENUNGGU`, sehingga aman dilanjutkan setelah layanan dinyalakan ulang. Total 2537 + 463 = 3000 jadwal.

#### 2. Statistik gateway setelah proses dilanjutkan sampai selesai
![Statistik gateway setelah restart](evidence-2.png)

`GET localhost:8090/admin/statistik` (statistik dikosongkan dengan `POST /admin/reset` sebelum mulai). Pada uji ini, sisa pengingat dilanjutkan dengan memanggil `POST /proses` secara manual setelah restart, karena auto-resume (Perubahan 4) belum ada. Ringkasan responsnya:

| Ukuran | Nilai |
| --- | ---: |
| `total_request` | 3000 |
| Jumlah kiriman di `terkirim` | 3000 |
| Jumlah alamat | 118 (`user001`–`user118`) |
| `dibatalkan` | 0 |

`total_request` sama dengan jumlah kiriman yang tercatat, jadi tidak ada request yang terulang atau terputus. `dibatalkan` 0 menunjukkan tidak ada kiriman yang diputus di tengah jalan oleh shutdown.

#### 3. Jumlah `TERKIRIM` per alamat di database
![TERKIRIM per alamat di DB](evidence-3.png)

```sql
SELECT untuk, count(*) FROM notifikasi WHERE status = 'TERKIRIM' GROUP BY untuk ORDER BY untuk;
```

Query menghasilkan 118 baris, sama dengan jumlah alamat di statistik gateway. Contoh perbandingan:

| Alamat | Gateway (`terkirim`) | DB (`TERKIRIM`) |
| --- | ---: | ---: |
| user001 | 20 | 20 |
| user002 | 21 | 21 |
| user003 | 26 | 26 |
| user004 | 17 | 17 |
| user005 | 27 | 27 |
| user006 | 24 | 24 |
| user007 | 24 | 24 |
| user008 | 23 | 23 |
| user009 | 26 | 26 |
| user010 | 32 | 32 |
| user011 | 18 | 18 |
| **Total** | **3000** | **3000** |

Perbandingan seluruh alamat (bukan hanya yang terlihat di gambar) dijalankan dengan skrip:

```bash
curl -s localhost:8090/admin/statistik > statistik.json
docker compose exec -T postgres psql -U postgres -d inventori_dev -At -F, \
  -c "SELECT untuk, count(*) FROM notifikasi WHERE status='TERKIRIM' GROUP BY untuk ORDER BY untuk" \
| python -c "
import json,sys
db={l.split(',')[0]:int(l.split(',')[1]) for l in sys.stdin.read().split() if l}
gw=json.load(open('statistik.json'))['terkirim']
beda=[k for k in sorted(set(db)|set(gw)) if db.get(k)!=gw.get(k)]
print('alamat db',len(db),'gw',len(gw),'total db',sum(db.values()),'gw',sum(gw.values()),'beda',len(beda))"
```

```text
alamat db 118 gw 118 total db 3000 gw 3000 beda 0
```

Status akhir tabel: hanya `TERKIRIM` 3000 baris untuk 118 alamat. Setiap jadwal terkirim tepat 1 kali: **0 hilang, 0 ganda**.

#### 4. Kondisi awal uji auto-resume
![3000 pengingat MENUNGGU setelah reset](evidence-4.png)

Setelah statistik gateway dikosongkan (`POST /admin/reset`), seluruh 3000 jadwal berstatus `MENUNGGU`.

#### 5. Status tabel setelah layanan dihentikan di tengah proses
![Status setelah stop, kasus auto-resume](evidence-5.png)

| status | count |
| --- | ---: |
| TERKIRIM | 661 |
| MENUNGGU | 2339 |

`POST /proses` dijalankan, lalu `docker compose stop go-notifikasi` di tengah proses. Log container mencetak `shutdown` (06:15:11 UTC) dan tidak ada baris `DIPROSES`.

#### 6. Status tabel setelah layanan dinyalakan, tanpa `/proses`
![Status setelah start tanpa proses manual](evidence-6.png)

| status | count |
| --- | ---: |
| TERKIRIM | 3000 |

`docker compose start go-notifikasi` (log: `berjalan di :8083`, 06:15:35 UTC). Tanpa memanggil `/proses` lagi, 2339 sisa pengingat terkirim dan tabel hanya berisi `TERKIRIM` 3000. Query `TERKIRIM` per alamat menghasilkan 118 alamat dengan total 3000.

#### 7. Statistik gateway setelah auto-resume
![Statistik gateway setelah auto-resume](evidence-7.png)

`dibatalkan` 0, jadi tidak ada kiriman yang diputus di tengah jalan oleh shutdown. Jumlah kiriman per alamat yang terlihat di gambar (`user001`–`user017`) sama dengan hasil query `TERKIRIM` per alamat di database, misalnya `user001` 20, `user010` 32, dan `user015` 35.

### Cara mengulang uji restart

```bash
curl -s -X POST localhost:8090/admin/reset
curl -s -X POST localhost:8083/proses
docker compose stop go-notifikasi   
docker compose start go-notifikasi     
docker compose exec -T postgres psql -U postgres -d inventori_dev \
  -c "SELECT status, count(*) FROM notifikasi GROUP BY status"  
curl -s localhost:8090/admin/statistik | jq '{total_request, dibatalkan}'
docker compose exec -T postgres psql -U postgres -d inventori_dev \
  -c "SELECT untuk, count(*) FROM notifikasi WHERE status = 'TERKIRIM' GROUP BY untuk ORDER BY untuk"
```

Sebelum mengulang uji, rebuild container agar memakai kode terbaru: `docker compose up -d --build go-notifikasi`.

### Tindak lanjut

- [x] Ukur angka "sebelum" (selisih gateway vs DB dan jumlah `DIPROSES` tertinggal) dengan kode lama agar slot angka pribadi di STAR terisi.
- [x] Bandingkan seluruh 118 alamat gateway vs DB secara otomatis (hasil: 0 beda).
- [x] Lanjutkan sisa pengingat `MENUNGGU` otomatis saat layanan start.
