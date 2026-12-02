# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan log) ada di [`REPORT.md`](REPORT.md).

> **Catatan:** Bagian Action di bawah adalah draf dari pekerjaan yang benar-benar dilakukan. Sesuai panduan, tulis ulang dengan kata-kata sendiri sebelum sesi review Hari 5. Slot `{...}` diisi setelah angkanya diukur atau didapat dari dashboard mentor.

---

## G3. Konkurensi & I/O di Go

### STAR 7 — Pemrosesan notifikasi dalam batas sumber daya (`T12`, `T14`)

> Draf ini baru mencakup bagian `T12`. Bagian `T14` ditambahkan setelah buktinya masuk ke `evidence/`.

```text
Situation : Saat pengingat bulanan diproses, PostgreSQL menolak koneksi baru
            ("too many clients") dan sebagian pengingat tidak tercatat terkirim.
Task      : Mengirim seluruh pengingat periode acuan tanpa melampaui 10 koneksi aktif,
            dilengkapi unit test worker pool.
Action    : Pantau pg_stat_activity tiap 200 ms -> lihat lonjakan 63 koneksi dan error
            too many clients -> temukan satu goroutine per notifikasi tanpa batas pool ->
            ganti dengan worker pool 10 + SetMaxOpenConns(10) (tolak: semaphore di sekitar
            goroutine per item) -> klaim baris MENUNGGU -> DIPROSES agar tidak terkirim dua
            kali -> uji batas konkurensi dengan gateway tiruan dan driver DB tiruan.
Result    : Puncak koneksi turun dari 63 menjadi 10 (11 termasuk sesi psql pemantau);
            3000 notifikasi terkirim tepat sekali; unit test worker pool lulus dan terbukti
            gagal bila worker dinaikkan ke 50.
```

- **Situation:** Setiap akhir bulan layanan `go-notifikasi` mengirim ribuan pengingat jadwal perawatan. Saat `POST /proses` dijalankan, PostgreSQL membalas `FATAL: sorry, too many clients already`, bahkan untuk sesi `psql` lain, dan setelah proses selesai 463 dari 3000 baris masih berstatus `MENUNGGU`.

- **Task:** Seluruh pengingat periode acuan harus terkirim tepat sekali dengan maksimal **10 koneksi aktif** di `pg_stat_activity`, dependensi DB disuntikkan lewat struct (bukan variabel global), dan ada unit test yang menguji batas worker pool.

- **Action:**
  1. **Mengukur dulu.** Saya menjalankan loop PowerShell yang membaca `SELECT count(*) FROM pg_stat_activity WHERE datname = 'inventori_dev'` setiap 200 ms sambil memanggil `POST /proses`. Dalam kondisi diam angkanya 1 (sesi `psql` pemantau sendiri). Begitu proses jalan, angkanya melonjak ke **63**, lalu pemantau sendiri ditolak dengan `too many clients` (batas server `max_connections = 100`).
  2. **Menemukan penyebab.** Kode lama membuat **satu goroutine per notifikasi** (3000 goroutine sekaligus), masing-masing memanggil `TandaiTerkirim` lewat `*sql.DB` yang tidak punya batas koneksi. Error update diabaikan (`_ = s.repo.TandaiTerkirim(...)`), sehingga baris yang ditolak database diam-diam tetap `MENUNGGU`.
  3. **Keputusan: worker pool tetap 10 + batas pool koneksi 10.** `runWorker` membuat `maxWorker = 10` goroutine yang membaca dari satu channel, dan `main.go` memasang `db.SetMaxOpenConns(10)`. Alternatif yang saya tolak adalah tetap membuat goroutine per notifikasi lalu membatasinya dengan semaphore: jumlah koneksi memang terbatas, tetapi 3000 goroutine tetap dibuat dan menunggu, dan batasnya tersebar di dua tempat. Risikonya, pengiriman lebih lambat bila gateway lambat, karena hanya 10 yang berjalan bersamaan. `*sql.DB` tetap disuntikkan dari `main` ke repository lalu ke service, tanpa variabel global.
  4. **Mencegah kiriman ganda.** Setiap worker mengklaim baris dengan `UPDATE ... SET status = 'DIPROSES' WHERE id = $2 AND status = 'MENUNGGU'` dan hanya mengirim bila `RowsAffected = 1`. Dua pemanggilan `/proses` yang bersamaan juga diserialkan dengan mutex di `runWorker`, sehingga jumlah worker tidak berlipat.
  5. **Menguji batasnya, bukan hanya hasilnya.** `TestWorkerPool` di `notifikasi_service_test.go` memakai gateway tiruan (`httptest.Server`) yang mencatat jumlah request bersamaan, dan database tiruan untuk `sql.OpenDB` yang mencatat koneksi terbuka terbanyak. Dengan begitu `*sql.DB` asli dan `SetMaxOpenConns` ikut teruji tanpa PostgreSQL. Asersinya memakai angka tetap 10 dari tiket, bukan `maxWorker`, lalu saya buktikan tes gagal bila `maxWorker` diubah ke 50.

- **Result:**
  - Puncak koneksi `inventori_dev` saat proses: **63 -> 11** (10 koneksi layanan + 1 sesi `psql` pemantau); tidak ada lagi `too many clients`.
  - `go test ./...` di `go/notifikasi`: `TestWorkerPool` (300 notifikasi, puncak kirim 10, puncak koneksi DB 10) **PASS**.
  - Uji beban lokal: 3000 notifikasi, gateway menerima 3000 kiriman untuk 118 alamat, sama dengan `TERKIRIM` per alamat di DB (0 hilang, 0 ganda).
  - Tes beban mentor: `{notif_total}` notifikasi diproses dengan maksimal `{koneksi_db}` koneksi database.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Worker pool tetap 10 goroutine + `SetMaxOpenConns(10)`, **bukan** goroutine per notifikasi yang dibatasi semaphore. Semaphore tetap membuat 3000 goroutine menunggu dan batasnya tersebar. Risikonya, throughput dibatasi 10 kiriman bersamaan saat gateway lambat. |
| Satu bukti investigasi | Loop `pg_stat_activity` per 200 ms menunjukkan lonjakan dari 1 ke **63** koneksi, lalu `psql` pemantau sendiri ditolak `FATAL: sorry, too many clients already`. Setelah proses selesai, `SELECT status, count(*) FROM notifikasi GROUP BY status` menyisakan 463 baris `MENUNGGU`. Kesimpulannya, update status gagal karena koneksi ditolak dan error-nya diabaikan. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | Puncak koneksi aktif `inventori_dev`: **63 -> 11** (10 layanan + 1 pemantau). Baris tertinggal `MENUNGGU` setelah proses: **463 -> 0**. |
