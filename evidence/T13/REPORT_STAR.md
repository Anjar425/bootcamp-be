# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan log) ada di [`REPORT.md`](REPORT.md).



## G3. Konkurensi & I/O di Go

### STAR 8 — Restart aman di tengah pengiriman (`T13`)

```text
Situation : Setiap go-notifikasi di-restart (SIGTERM) saat pengiriman bulanan berjalan,
            sebagian pengingat hilang dan sebagian terkirim dua kali.
Task      : Membuat layanan bisa dihentikan kapan saja tanpa kehilangan atau menggandakan
            pengingat, dan berhenti bersih dalam batas waktu shutdown.
Action    : Telusuri siklus status MENUNGGU -> DIPROSES -> TERKIRIM -> temukan baris yang
            tertinggal di DIPROSES saat proses dibunuh -> tangkap SIGTERM dengan
            signal.NotifyContext -> hentikan pembagian job baru, tapi biarkan kiriman yang
            sudah jalan selesai (tolak: membatalkan kiriman yang sedang di jalan) ->
            kembalikan ke MENUNGGU hanya bila email pasti belum dikirim -> tunggu worker
            maksimal 9 detik -> lanjutkan sisa MENUNGGU otomatis saat layanan start
            (tolak: menunggu /proses manual) -> uji dengan unit test context dan restart
            berulang.
Result    : Gateway menerima 3000 kiriman untuk 3000 pengingat (118 alamat), sama persis
            dengan jumlah TERKIRIM di database; 0 hilang, 0 ganda, 0 kiriman dibatalkan.
```

- **Situation:** Layanan `go-notifikasi` sering di-deploy ulang di jam kerja. Setiap kali proses menerima `SIGTERM` di tengah pengiriman bulanan lalu dinyalakan lagi, jumlah pengingat yang diterima pengguna tidak cocok dengan catatan di database: ada yang tidak pernah sampai, ada yang sampai dua kali.

- **Task:** Penghentian layanan harus aman: setiap jadwal tetap terkirim **tepat 1 kali** walau layanan dihentikan pada detik acak, dan layanan harus berhenti bersih sebelum batas waktu shutdown Docker (10 detik).

- **Action:**
  1. **Mencari kapan pengingat bisa hilang dan kapan bisa ganda.** Saya menelusuri status satu baris `notifikasi`: worker mengklaim baris `MENUNGGU -> DIPROSES`, mengirim ke gateway, lalu menulis `TERKIRIM`/`GAGAL`. Di kode lama, `main` tidak menangani sinyal dan worker memakai `context.Background()`, sehingga `SIGTERM` langsung mematikan proses di tengah langkah itu. Baris yang sedang dikerjakan tertinggal di `DIPROSES`, dan status ini ambigu: sebagian sudah diterima gateway, sebagian belum. Bila dibiarkan, baris itu tidak pernah diambil lagi (`DaftarMenunggu` hanya membaca `MENUNGGU`), jadi **hilang**. Bila dikembalikan ke antrean, baris yang sebenarnya sudah diterima gateway terkirim ulang, jadi **ganda**. Selain itu, `KirimEmail` lama mengulang tanpa henti pada error jaringan dan 503, padahal request yang error bisa saja sudah sampai di gateway.
  2. **Mengubah urutan langkah saat berhenti.** Di `main.go`, `SIGTERM`/`SIGINT` ditangkap dengan `signal.NotifyContext`. Context itu diteruskan ke service. Saat sinyal datang: server HTTP berhenti menerima `/proses` (`srv.Shutdown`), pembagi job keluar dari loop (`select` pada `ctx.Done()`), worker tidak mengklaim baris baru, lalu `main` menunggu semua worker selesai (`sync.WaitGroup`) dengan batas **9 detik**, di bawah batas 10 detik Docker.
  3. **Keputusan: kiriman yang sudah berjalan dibiarkan selesai, bukan dibatalkan.** Kiriman ke gateway memakai context sendiri (batas 4 detik) dan update status memakai context sendiri (batas 2 detik), bukan context shutdown. Alternatif yang saya tolak adalah meneruskan context shutdown ke `KirimEmail`: request yang diputus di tengah jalan bisa sudah dicatat gateway, sehingga statusnya kembali ambigu. Risikonya, shutdown bisa tertahan sampai ±6 detik per worker; karena itu batas tunggu dibuat 9 detik dan dicatat di log bila terlampaui.
  4. **Membedakan "pasti belum terkirim" dari "gagal".** `KirimEmail` mengembalikan `errBelumTerkirim` hanya bila context sudah batal **sebelum** request dikirim; baris itu dikembalikan ke `MENUNGGU` dan aman dikirim ulang. Error lain (4xx/5xx selain 503, error jaringan) ditulis `GAGAL`, bukan diulang, agar tidak ada kiriman ganda. 503 tetap dicoba ulang dengan jeda 200 ms sampai batas waktu.
  5. **Menguji tanpa mengandalkan keberuntungan.** `TestKasus2` memakai context yang sudah dibatalkan sejak awal, sehingga hasilnya selalu sama: `KirimEmail` mengembalikan `context.Canceled` + `errBelumTerkirim`, `runWorker` berhenti dalam < 2 detik, dan gateway tiruan menerima **0** request. Repository sengaja `nil`, jadi bila worker masih mencoba mengklaim baris, tes langsung panik. Untuk uji nyata, saya menjalankan `POST /proses`, menghentikan container dua kali di tengah proses, lalu menjalankan proses sampai selesai dan membandingkan statistik gateway dengan database.
  6. **Melanjutkan sisa pengingat setelah restart.** Shutdown yang bersih membuat sisa baris kembali `MENUNGGU`, tetapi worker hanya dimulai oleh `POST /proses`, jadi setelah layanan menyala lagi sisa itu menggantung sampai ada yang memanggil `/proses`. `main` sekarang memanggil `ProsesPeriode` sekali setelah server berjalan. Ini aman dari kiriman ganda karena setiap baris tetap diklaim `MENUNGGU -> DIPROSES` dulu, dan ikut ditunggu saat shutdown karena memakai `WaitGroup` yang sama.

- **Result:**
  - `go test ./...` di `go/notifikasi`: `TestKasus1` (7 subtes) dan `TestKasus2` (2 subtes) **PASS**.
  - Log container: dua kali `shutdown` bersih, masing-masing langsung disusul `berjalan di :8083` setelah dinyalakan ulang.
  - Setelah dihentikan di tengah proses: `TERKIRIM` 2537 + `MENUNGGU` 463 = 3000, **0 baris tertinggal di `DIPROSES`**.
  - Setelah proses dilanjutkan sampai selesai: gateway menerima **3000** kiriman (`total_request` 3000, `dibatalkan` 0) untuk 118 alamat; dibandingkan dengan `TERKIRIM` per alamat di database lewat skrip, **0 alamat berbeda**. **0 hilang, 0 ganda.**
  - Restart di tengah proses tanpa memanggil `/proses` lagi: setelah stop tersisa `MENUNGGU` **2339** (`TERKIRIM` 661, 0 `DIPROSES`); setelah start, tabel berisi **`TERKIRIM` 3000** untuk 118 alamat dan gateway mencatat `dibatalkan` 0.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Kiriman yang sudah berjalan dibiarkan selesai dengan context sendiri (4 detik), **bukan** dibatalkan oleh context shutdown. Membatalkan request di tengah jalan membuat status ambigu (bisa sudah dicatat gateway), yang justru sumber kiriman ganda. Risikonya, shutdown bisa tertahan beberapa detik, sehingga batas tunggu dibuat 9 detik (< 10 detik Docker). |
| Bukti | Query `SELECT status, count(*) FROM notifikasi GROUP BY status` setelah layanan dihentikan di tengah proses hanya menghasilkan `TERKIRIM` 2537 dan `MENUNGGU` 463, tanpa `DIPROSES`. Kesimpulannya, tidak ada baris yang tertinggal dalam status ambigu, sehingga sisa 463 aman dilanjutkan tanpa risiko ganda. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | Sisa pengingat `MENUNGGU` setelah layanan dihentikan di tengah proses lalu dinyalakan lagi tanpa `/proses`: **2339 -> 0** (`TERKIRIM` 661 -> 3000). |

