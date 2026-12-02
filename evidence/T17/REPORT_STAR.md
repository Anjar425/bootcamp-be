# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan potongan kode) ada di [`REPORT.md`](REPORT.md).

> **Catatan:** Bagian Action di bawah adalah draf dari pekerjaan yang benar-benar dilakukan. Sesuai panduan, tulis ulang dengan kata-kata sendiri sebelum sesi review Hari 5. Slot `{...}` diisi setelah hasilnya didapat.

---

### STAR 10 — Memindahkan rute per modul tanpa login ulang (`T04`, `T17`)

> Draf ini baru mencakup bagian `T17`. Bagian `T04` ditambahkan setelah buktinya masuk ke `evidence/`.

```text
Situation : Rute yang dipindah ke Go menolak pengguna yang sudah login di Laravel.
Task      : Memindahkan rute per modul tanpa memaksa login ulang dan tanpa membuka
            akses tanpa sesi.
Action    : Cek GET /api/penerimaan di :8082 tanpa token -> tetap 200 (tidak ada pemeriksaan
            sesi) -> baca AuthController Laravel: token = base64url(klaim) + "." + hex HMAC-SHA256
            dengan AUTH_SHARED_SECRET, juga dikirim sebagai cookie auth_token -> tulis middleware
            Auth di Go yang memverifikasi token sendiri dengan secret yang sama (tolak: memanggil
            Laravel per request) -> tanda tangan dicek dengan hmac.Equal sebelum payload dibaca,
            lalu exp -> terima cookie dan Bearer -> semua kegagalan 401 seragam -> unit test token
            sah, kosong, kedaluwarsa, dan rusak.
Result    : Pengguna yang login di Laravel memakai GET /api/penerimaan di Go tanpa login ulang
            (cookie auth_token -> 200); request tanpa sesi sah ditolak 401.
```

- **Situation:** Modul penerimaan sudah dipindah ke `go-penerimaan` (`:8082`), tetapi layanan Go tidak mengenal sesi Laravel. Akibatnya Go tidak bisa membedakan pengguna yang sudah login dari request anonim. Saat dicek, `GET /api/penerimaan` tanpa token apa pun tetap dijawab `200` dengan data penerimaan.

- **Task:** Rute Go harus menerima pengguna yang sudah login di Laravel tanpa login ulang, dan menolak request tanpa sesi sah dengan `401`. Token kosong, kedaluwarsa, atau tanda tangannya rusak harus ditolak, dan perilakunya dibuktikan dengan unit test (`TestKasus1`, `TestKasus2`).

- **Action:**
  1. **Memastikan rute dilayani backend yang dimaksud.** Saya memanggil `localhost:8082/api/penerimaan` langsung ke `go-penerimaan`, bukan lewat Laravel, dengan `curl.exe -s -o NUL -w "%{http_code}"`. Hasilnya `200` tanpa token, jadi masalahnya bukan di routing tapi memang belum ada pemeriksaan sesi di Go.
  2. **Mencari cara Go mempercayai sesi Laravel.** Dari `AuthController@login` saya menemukan token Laravel bersifat *self-contained*: `base64url(JSON {user_id, username, peran, exp})` + `.` + `hex(HMAC-SHA256(payload, AUTH_SHARED_SECRET))`. Token itu dikirim di body respons sekaligus sebagai cookie `auth_token` (HttpOnly, 24 jam), dan secret yang sama sudah diberikan ke semua layanan di `docker-compose.yml`.
  3. **Keputusan: verifikasi lokal dengan secret bersama.** Middleware `Auth` di Go menghitung ulang HMAC-SHA256 dan membandingkannya dengan `hmac.Equal`. Alternatif yang saya tolak adalah memanggil Laravel untuk mengecek sesi di setiap request: cara itu menambah satu panggilan jaringan per request dan membuat Go ikut gagal saat Laravel lambat. Risikonya, token tidak bisa dicabut sebelum `exp`.
  4. **Menangani token rusak dan kedaluwarsa.** Urutan pemeriksaan: pisah di `.`, decode hex, cek HMAC, baru decode base64url dan JSON, lalu cek `exp`. Tanda tangan dicek **sebelum** payload dibaca, jadi isi token palsu tidak pernah dipercaya. Semua kegagalan dijawab dengan `401 {"message": "sesi tidak valid"}` yang sama. Tag klaim mengikuti nama field Laravel (`json:"peran"`), dan klaim disimpan di context untuk handler.
  5. **Menerima dua cara kirim token.** Header `Authorization: Bearer` dibaca lebih dulu, lalu cookie `auth_token`. Browser cukup membawa cookie dari login Laravel, sedangkan skrip dan klien API memakai token dari body login.
  6. **Membuktikan dengan request nyata dan unit test.** Login lewat `POST localhost:8000/api/login` dengan cookie jar, lalu `curl -b jar localhost:8082/api/penerimaan` -> `200`, sedangkan tanpa cookie -> `401`. `TestKasus1` menguji token sah yang diteruskan ke handler, dan `TestKasus2` menguji tujuh jenis token tidak sah (kosong, tanpa titik, kedaluwarsa, tanda tangan rusak atau bukan hex, payload diubah, secret berbeda) yang harus ditolak `401` tanpa memanggil handler. Lalu saya pastikan tesnya bisa gagal: dengan tag `json:"role"`, `TestKasus1` gagal karena `peran` kosong.
  7. **Mencatat layanan yang belum dilindungi.** `go-stok`, `go-ekspor`, dan `go-notifikasi` belum memakai middleware ini, jadi saya catat sebagai risiko tersisa untuk dipasang saat rutenya dipindah.

- **Result:**
  - `GET /api/penerimaan` tanpa sesi: **200 -> 401**.
  - Dengan cookie `auth_token` dari login Laravel: **200**, tanpa login ulang.
  - `go test ./middleware/` di `go/penerimaan`: `TestKasus1` (cookie dan Bearer) dan `TestKasus2` (7 jenis token tidak sah) **PASS**; keduanya terbukti **FAIL** bila tag klaim diubah ke `role` atau pengecekan `exp` dimatikan.
  - Verifikasi mentor: `{isi bila ada}`.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Go memverifikasi token Laravel sendiri dengan HMAC-SHA256 dan secret bersama, **bukan** memanggil Laravel untuk mengecek sesi di setiap request. Tidak ada panggilan jaringan tambahan dan Go tidak bergantung pada Laravel saat berjalan. Risikonya, token yang bocor tetap sah sampai `exp` (24 jam). |
| Satu bukti investigasi | `curl.exe -s -o NUL -w "%{http_code}" localhost:8082/api/penerimaan` tanpa token menghasilkan `200`. Di `AuthController@login`, token ternyata `base64url(klaim).hex(HMAC-SHA256)` yang juga dikirim sebagai cookie `auth_token`. Payload token login yang di-decode berbunyi `{"user_id":119,"username":"admin","peran":"admin","exp":1796283682}`, sehingga nama field (`peran`) dan format `exp` (detik Unix) bisa dipastikan. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | Status `GET /api/penerimaan` tanpa sesi: **200 -> 401**. Dengan cookie dari login Laravel: **200** (tanpa login ulang). |
