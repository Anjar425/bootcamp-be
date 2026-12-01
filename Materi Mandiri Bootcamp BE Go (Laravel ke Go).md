# Materi Mandiri Bootcamp BE Go (Laravel ke Go)

Buku di `spec/prinsip.yaml` adalah rujukan asal prinsip, bukan bacaan wajib selama bootcamp; materi ini sudah merangkum bagian yang dipakai tiket.

Materi ini adalah bahan belajar mandiri untuk 9 modul yang dipetakan ke tiket bootcamp BE 1 minggu (`T01`–`T21`). Tiap modul berisi **konsep inti**, **contoh kode** (memakai kasus berbeda dari tiket), **kesalahan umum**, dan **cek diri**. Materi mengajarkan teknik, bukan jawaban tiket.

## Cara memakai

- Baca modul sesuai tiket yang sedang dikerjakan; tidak perlu urut dari awal.
- Jalankan eksperimen pada database uji agar data pengembangan tetap bersih.
- Jika masih buntu setelah membaca modul, minta petunjuk tiket tahap 1 ke mentor sebelum menebak-nebak.

| Modul | Topik | Tiket | Waktu baca |
| --- | --- | --- | --- |
| 1 | Membaca legacy read-only, golden master & migrasi awal Go | `T02`, `T03`, `T05`, `T06`, `T08` | 30 menit |
| 2 | Proxy strangler dengan Nginx | `T04`, `T18` | 20 menit |
| 3 | Go idiomatis, struct aplikasi & parity test | `T01`, `T09` | 30 menit |
| 4 | Kontrak OpenAPI dari sistem berjalan | `T07` | 20 menit |
| 5 | Presisi uang, transaksi & konkurensi SQL di Go | `T10`, `T11` | 35 menit |
| 6 | Worker pool, error wrapping & graceful shutdown | `T12`–`T14`, `T16` | 35 menit |
| 7 | Streaming respons besar (CSV) di Go | `T15` | 20 menit |
| 8 | Sesi lintas layanan & cutover aman | `T17`, `T18` | 25 menit |
| 9 | Ketahanan layanan, correlation ID & postmortem | insiden Hari 5 | 30 menit |

---

## Modul 1. Membaca legacy read-only, golden master & migrasi awal Go

Tujuan: memahami titik tersembunyi di Laravel (tanpa mengubah kode Laravel), mengunci perilaku lama lewat golden master, mengisolasi DB uji di Go, dan mencegah N+1 saat re-engineering ke Go.

### Konsep inti
- **Laravel sebagai oracle read-only:** semua modul di `laravel/` sudah matang dan tidak diubah. Tugas kita adalah membaca aturan bisnisnya, merekam perilaku dengan golden master, lalu menulis ulang modul target di `go/` dengan **unit test (`go test`)** dan **parity test** identik.
- **Golden master (characterization test):** rekam keluaran aktual sistem apa adanya sebelum migrasi. Field volatil (timestamp, sequence ID) dinormalisasi di sisi tes; urutan baris tanpa `ORDER BY` disortir di pembanding tes, bukan mengubah kode produksi.
- **Seam di Go:** titik konfigurasi (seperti `os.Getenv("DB_DATABASE")` / `DATABASE_URL`) yang memungkinkan tes mengarah ke database uji tanpa menulis nama database hardcoded.
- **Logika tersembunyi Laravel:** perilaku yang tidak terlihat di controller sering bersembunyi di `Observer` (`saving`/`updating`), `GlobalScope` (`booted`), `Accessor` (`get*Attribute`), dan `Middleware` — wajib dipetakan agar tidak terlewat saat migrasi ke Go.
- **N+1 saat migrasi ke Go:** melakukan `SELECT` berulang di dalam loop `for rows.Next()` memicu puluhan/ratusan query per request; gabungkan dengan `LEFT JOIN` / `LATERAL JOIN` agar jumlah query konstan.

### Contoh (kasus berbeda: layanan kurs mata uang)
```go
// Seam: alamat layanan luar dibaca dari env, dengan default untuk laptop.
// Tes bisa mengarahkannya ke server tiruan tanpa menyunting kode.
type Konfigurasi struct {
    KursURL string
}

func muatKonfigurasi() Konfigurasi {
    return Konfigurasi{KursURL: envAtau("KURS_URL", "http://localhost:9000")}
}

func envAtau(kunci, bawaan string) string {
    if v := os.Getenv(kunci); v != "" {
        return v
    }
    return bawaan
}
```
Kredensial (user, password) juga dibaca dari env, tidak ditulis di kode.

### Kesalahan umum
- Mengubah kode di `laravel/` alih-alih membaca dan meniru perilakunya di `go/`.
- Menulis `SELECT` di dalam loop `rows.Next()` saat migrasi dari Eloquent ke `database/sql`.
- Lupa meniru `GlobalScope` atau `Accessor` Laravel di implementasi Go sehingga parity test gagal.

### Cek diri
1. Mengapa golden master harus dijalankan berkali-kali pada database yang dipulihkan?
   *Jawaban:* Memastikan tes deterministik (bebas flakiness dari jam, sequence, atau urutan baris acak).
2. Di mana saja logika bisa mengubah data model Laravel tanpa muncul di controller?
   *Jawaban:* Model Observer, Event/Listener, Global Scope, Accessor/Mutator, dan HTTP Middleware.

---

## Modul 2. Proxy strangler dengan Nginx

Tujuan: memecah rute berdasarkan path di depan layanan lama dan baru secara bertahap dan terverifikasi.

### Konsep inti
- **Strangler fig:** semua klien hanya tahu satu alamat (Nginx). Nginx meneruskan path tertentu ke Go dan sisanya tetap ke Laravel.
- **Verifikasi rute:** tambahkan header `X-Backend` agar tes otomatis bisa memastikan backend mana yang melayani setiap path.
- **Prioritas `location`:** prefix lebih spesifik (atau `^~`) menang atas `/`.

### Contoh (kasus berbeda: endpoint `/api/vendor/`)
```nginx
upstream app_laravel { server laravel:8000; }
upstream app_go      { server go_svc:8080; }

server {
    listen 80;

    location ^~ /api/vendor/ {
        proxy_pass http://app_go;
        proxy_set_header Host $http_host;
        add_header X-Backend "go" always;
    }

    location / {
        proxy_pass http://app_laravel;
        proxy_set_header Host $http_host;
        add_header X-Backend "laravel" always;
    }
}
```

### Kesalahan umum
- Lupa `nginx -t` sebelum `nginx -s reload`.
- Mengubah slash akhir pada `proxy_pass` sehingga prefix path terpotong keliru.

### Cek diri
1. Apa bedanya `nginx -s reload` dan restart container saat cutover?
   *Jawaban:* `reload` memuat konfigurasi baru sambil menyelesaikan koneksi aktif pada worker lama tanpa memutus request.

---

## Modul 3. Go idiomatis, struct aplikasi & parity test

Tujuan: menyusun layanan Go tanpa variabel global dan memverifikasi kesetaraan byte/JSON terhadap Laravel.

### Konsep inti
- **Struct aplikasi (`App`):** suntikkan `*sql.DB`, logger, dan konfigurasi lewat struct, bukan global `var db *sql.DB`. Memudahkan uji unit dan batas lifecycle.
- **Parity test:** kirim request identik ke Laravel dan Go, normalisasi urutan kunci JSON, lalu bandingkan status code, tipe field, dan nilai.
- **Kontrak implisit:** Laravel sering mengirim kolom `numeric` PostgreSQL sebagai string (`"15000.00"`) dan tanggal sebagai `d/m/Y`. Di Go, struct default bisa mengirim `float64` dan RFC3339 — gunakan custom `MarshalJSON` bila parity menuntut format identik.

### Contoh (kasus berbeda: persentase diskon)
```go
type App struct {
    DB *sql.DB
}

// Klien lama menerima diskon sebagai teks "12,5%", bukan angka 0.125.
type Persen float64

func (p Persen) MarshalJSON() ([]byte, error) {
    teks := strconv.FormatFloat(float64(p)*100, 'f', -1, 64)
    return json.Marshal(strings.Replace(teks, ".", ",", 1) + "%")
}
```
Tipe kustom seperti ini hanya mengatur bentuk keluaran. Cari tahu dulu bentuk persis yang dikirim legacy (lihat Modul 4) sebelum memilih tipe.

### Kesalahan umum
- Mengabaikan perbedaan tipe JSON `"10.00"` vs `10`.
- Mengembalikan `null` untuk slice kosong `var items []Item` alih-alih `[]` (`make([]Item, 0)`).

### Cek diri
1. Mengapa `var db *sql.DB` di level package menyulitkan pengujian paralel?
   *Jawaban:* State global berbagi koneksi antar-tes sehingga sulit disuntik mock atau diarahkan ke database uji terpisah.

---

## Modul 4. Kontrak OpenAPI dari sistem berjalan

Tujuan: mendokumentasikan perilaku aktual endpoint legacy menjadi spesifikasi OpenAPI yang dapat diuji otomatis.

### Konsep inti
- Kontrak ditulis berdasarkan **perilaku nyata** sistem legacy (bukan harapan ideal), termasuk format tanggal, field opsional/nullable, dan bentuk error.
- Contract test memvalidasi respons aktual server terhadap skema OpenAPI agar drift langsung ketahuan.

### Contoh (potongan OpenAPI 3.0)
```yaml
openapi: 3.0.3
info: { title: Layanan Gudang, version: 1.0.0 }
paths:
  /api/retur/{id}:
    get:
      responses:
        "200":
          description: Detail retur
          content:
            application/json:
              schema:
                type: object
                required: [no_dok, tgl, total]
                properties:
                  no_dok: { type: string }
                  tgl: { type: string, example: "23/11/2026" }
                  total: { type: string, example: "125000.00" }
```

### Kesalahan umum
- Menulis `type: number` padahal API mengembalikan angka berbentuk string `"125000.00"`.

### Cek diri
1. Mengapa contract test dijalankan terhadap Laravel dulu sebelum ke Go?
   *Jawaban:* Untuk membuktikan berkas OpenAPI benar-benar mencerminkan kontrak legacy yang sudah dipakai klien.

---

## Modul 5. Presisi uang, transaksi & konkurensi SQL di Go

Tujuan: menghindari selisih pembulatan `float64`, mencegah data parsial, dan mencegah lost update pada akses paralel.

### Konsep inti
- **Uang tanpa `float64`:** bilangan biner tidak bisa merepresentasikan `0.1` atau `0.05` secara eksak, dan galatnya sudah terjadi saat JSON di-decode ke `float64`. Pilihannya:
  - satuan terkecil `int64` (mis. sen, ×100), **hanya** bila jumlah digit desimal masukan tetap dan diketahui. Harga `1000.335` tidak muat di ×100;
  - desimal presisi (`math/big.Rat` atau pustaka desimal), dengan angka dibaca sebagai `json.Number` atau string.
- **Aturan pembulatan:** `round()` PHP dan `numeric(p,s)` PostgreSQL memakai *setengah menjauhi nol* (half away from zero): `0.005 -> 0.01` dan `-0.005 -> -0.01`. Istilah "half-up" di sebagian pustaka berarti setengah ke arah plus tak hingga, yang hasilnya berbeda untuk angka negatif. Periksa juga **di mana** legacy membulatkan: per baris atau di total akhir bisa berbeda hasilnya.
- **Transaksi eksplisit:** gunakan `tx, err := db.BeginTx(ctx, nil)` diikuti `defer tx.Rollback()` dan `tx.Commit()` di akhir; semua query di satu operasi bisnis wajib memakai `tx`, bukan `db`.
- **Konkurensi & kepemilikan data:** hindari read-modify-write di memori aplikasi (`SELECT qty` -> tambah di Go -> `UPDATE qty = $1`). Gunakan update atomik (`UPDATE saldo_stok SET qty = qty + $1 WHERE ...`) atau `SELECT ... FOR UPDATE`, dan periksa trigger database agar tidak terjadi pembaruan ganda.

### Contoh (kasus berbeda: pemesanan kursi pelatihan)
```go
tx, err := app.DB.BeginTx(ctx, nil)
if err != nil {
    return fmt.Errorf("mulai tx: %w", err)
}
defer tx.Rollback() // aman dipanggil setelah Commit

// Kunci baris kuota agar dua pemesanan paralel tidak membaca sisa yang sama.
var sisa int
if err := tx.QueryRowContext(ctx,
    `SELECT sisa FROM kuota_kelas WHERE kelas_id = $1 FOR UPDATE`, kelasID,
).Scan(&sisa); err != nil {
    return fmt.Errorf("baca kuota: %w", err)
}
if sisa < jumlah {
    return ErrKuotaHabis // Rollback lewat defer
}
if _, err := tx.ExecContext(ctx,
    `INSERT INTO pemesanan (kelas_id, peserta_id, jumlah) VALUES ($1, $2, $3)`,
    kelasID, pesertaID, jumlah,
); err != nil {
    return fmt.Errorf("simpan pemesanan: %w", err)
}
return tx.Commit()
```
`SELECT ... FOR UPDATE` hanya salah satu cara. Bandingkan dengan update atomik di SQL dan periksa apakah ada trigger atau layanan lain yang ikut menulis tabel yang sama, sebelum memilih.

### Kesalahan umum
- Memanggil `app.DB.ExecContext` di tengah transaksi yang memakai `tx`.
- Lupa mengecek error dari `tx.Commit()`.
- Melakukan update manual pada tabel yang sudah diperbarui otomatis oleh trigger database.

### Cek diri
1. Apa yang terjadi jika `defer tx.Rollback()` berjalan setelah `tx.Commit()` sukses?
   *Jawaban:* Aman; `Rollback` mengembalikan `sql.ErrTxDone` dan tidak membatalkan transaksi yang sudah di-commit.

---

## Modul 6. Worker pool, error wrapping & graceful shutdown

Tujuan: memproses ribuan pekerjaan I/O di Go secara terkendali, jujur soal error, dan aman terhadap `SIGTERM`.

### Konsep inti
- **Worker pool terbatas:** buat jumlah worker tetap (mis. 5–10 goroutine) yang membaca dari channel pekerjaan, selaras dengan `db.SetMaxOpenConns(10)`.
- **Error adalah nilai:** jangan pernah memakai `_ = kirim(...)`. Periksa error, bungkus dengan `fmt.Errorf("kirim ke %s: %w", tujuan, err)`, dan simpan status `GAGAL` beserta penyebabnya.
- **Graceful shutdown:** gunakan `signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)`. Saat sinyal masuk, berhenti mengambil pekerjaan baru, tunggu worker aktif tuntas dengan `sync.WaitGroup`, baru keluar.
- **Idempotensi & klaim tugas:** tandai tugas sudah diambil sebelum dikerjakan agar tidak diambil dua kali, dan tandai selesai hanya setelah efek sampingnya (mis. panggilan HTTP) benar-benar berhasil. Pikirkan apa yang terjadi pada tugas yang sudah diambil bila proses berhenti di tengah.
- **Timeout keluar:** jangan gunakan `http.DefaultClient`; atur `http.Client{Timeout: ...}` dan `context.WithTimeout` per panggilan.

### Contoh (pola worker pool + shutdown)
```go
// ctx dibatalkan saat SIGTERM: tanda untuk berhenti MENGAMBIL pekerjaan baru.
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()

jobs := make(chan Job)
var wg sync.WaitGroup
for i := 0; i < 8; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for j := range jobs {
            // Pekerjaan yang sudah dimulai memakai context sendiri dengan batas
            // waktu, BUKAN ctx shutdown, agar tidak terputus di tengah jalan.
            jobCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
            if err := app.proses(jobCtx, j); err != nil {
                app.tandaiGagal(j.ID, err)
            }
            cancel()
        }
    }()
}

for _, j := range daftarPekerjaan {
    select {
    case <-ctx.Done():
        // berhenti memberi pekerjaan baru; sisanya tetap menunggu untuk run berikutnya
    case jobs <- j:
        continue
    }
    break
}
close(jobs)
wg.Wait() // tunggu pekerjaan yang sedang berjalan selesai, baru keluar
```

### Kesalahan umum
- Meneruskan context shutdown ke pekerjaan yang sedang berjalan, sehingga SIGTERM memutus kiriman di tengah jalan.
- Menandai tugas selesai sebelum efek sampingnya (panggilan HTTP, tulis berkas) benar-benar berhasil.
- Memakai `for { ... }` retry tanpa batas percobaan dan tanpa backoff.

### Cek diri
1. Mengapa `go proses(item)` di dalam loop 5.000 baris berbahaya bagi PostgreSQL?
   *Jawaban:* Membuka ribuan goroutine serentak yang berebut koneksi database hingga melampaui `max_connections`.

---

## Modul 7. Streaming respons besar (CSV) di Go

Tujuan: mengirim ratusan ribu baris ke klien dengan pemakaian memori konstan.

### Konsep inti
- Jangan memuat seluruh baris ke `[]Row` sebelum menulis respons.
- Iterasi `rows.Next()`, tulis langsung satu baris ke `csv.NewWriter(w)`, panggil `cw.Flush()` secara berkala (mis. setiap 500 baris), dan periksa `rows.Err()` serta `cw.Error()`.

### Contoh (kasus berbeda: ekspor log aktivitas)
```go
w.Header().Set("Content-Type", "text/csv")
cw := csv.NewWriter(w)
if err := cw.Write([]string{"waktu", "pengguna", "aksi"}); err != nil {
    return err
}

n := 0
for rows.Next() {
    var waktu, pengguna, aksi string
    if err := rows.Scan(&waktu, &pengguna, &aksi); err != nil {
        return err
    }
    if err := cw.Write([]string{waktu, pengguna, aksi}); err != nil {
        return err
    }
    n++
    if n%500 == 0 {
        cw.Flush()
    }
}
cw.Flush()
if err := cw.Error(); err != nil {
    return err // klien memutus koneksi atau penulisan ke socket gagal
}
return rows.Err()
```

### Kesalahan umum
- Lupa memanggil `cw.Flush()` di akhir sehingga baris terakhir terpotong.
- Tidak memeriksa `rows.Err()` sehingga error koneksi di tengah streaming tidak terdeteksi.

### Cek diri
1. Mengapa pemakaian memori tetap rendah saat memakai `rows.Next()` + `csv.NewWriter(w)`?
   *Jawaban:* Hanya satu baris yang berada di memori pada satu waktu dan buffer langsung dikirim ke socket HTTP.

---

## Modul 8. Sesi lintas layanan & cutover aman

Tujuan: menjaga sesi pengguna tetap berlaku lintas Laravel dan Go serta memindahkan rute tanpa downtime.

### Konsep inti
- **Sesi lintas layanan:** selama autentikasi masih dipegang Laravel, Laravel menerbitkan token bertanda tangan (HMAC/JWT atau sesi shared di DB) yang diverifikasi middleware Go. Request tanpa kredensial sah wajib mendapat `401`.
- **Cutover & rollback satu perintah:** ubah konfigurasi rute sekecil mungkin, validasi dengan `nginx -t` sebelum dipakai, lalu muat ulang secara elegan (`nginx -s reload`) agar koneksi aktif tidak diputus. Uji rollback sebelum cutover dianggap selesai.

### Kesalahan umum
- Nginx menghapus header `Authorization` atau `Cookie` saat meneruskan request ke upstream Go.
- Menguji cutover saja tanpa menguji skrip rollback.

### Cek diri
1. Apa risiko bila layanan Go langsung mempercayai header `X-User-ID` dari klien tanpa verifikasi?
   *Jawaban:* Klien bisa memalsukan identitas pengguna lain (spoofing).

---

## Modul 9. Ketahanan layanan, correlation ID & postmortem

Tujuan: mencegah kegagalan merambat, melacak satu request di semua log, dan menulis postmortem yang objektif.

### Konsep inti
- **Timeout & circuit breaker:** setiap panggilan keluar wajib punya timeout pendek. Bila layanan hilir gagal beruntun melebihi ambang, buka circuit breaker sementara dan kembalikan fallback cepat agar layanan hulu tidak ikut kehabisan worker.
- **Retry terbatas + backoff + jitter:** saat hilir mati, beri batas percobaan dan jeda eksponensial + jitter acak agar tidak membanjiri layanan yang baru pulih.
- **Readiness check (`/readyz`):** periksa ketergantungan nyata (`db.PingContext`) agar proxy tidak mengirim trafik sebelum layanan siap.
- **Correlation ID:** Nginx membuat/meneruskan `X-Request-ID`; Laravel dan Go meneruskannya ke panggilan hilir, header respons, dan setiap baris log JSON terstruktur.
- **Postmortem tanpa menyalahkan orang:** dokumentasikan kronologi, dampak terukur, akar masalah sistemik, perbaikan sementara, dan tindakan pencegahan permanen.

### Contoh (log JSON terstruktur di Go dengan `log/slog`)
```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("pembayaran diproses",
    "metode", "transfer",
    "durasi_ms", time.Since(mulai).Milliseconds(),
    "status", http.StatusOK,
)
```
Satu baris log adalah satu objek JSON dengan field bernama, sehingga bisa dicari dan difilter. Field mana yang dipakai untuk menghubungkan log antarlayanan ditentukan bersama tim (dan oleh layanan yang sudah ada).

### Kesalahan umum
- Memanggil `http.Get` tanpa batas waktu dari handler/upstream client di layanan Go sehingga satu dependency lambat menahan seluruh goroutine request.
- Menulis postmortem dengan menyalahkan "developer lupa" alih-alih menanyakan mengapa sistem tidak punya pengaman otomatis.

### Cek diri
1. Mengapa jitter dibutuhkan pada exponential backoff?
   *Jawaban:* Mencegah banyak worker melakukan retry pada detik yang sama persis (thundering herd).
