# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan potongan kode) ada di [`REPORT.md`](REPORT.md).

---

## G3. Konkurensi & I/O di Go

### STAR 15 — Ekspor data besar dengan memori terkendali (`T15`)

```text
Situation : Ekspor CSV mutasi stok satu tahun di Laravel selalu timeout atau kehabisan
            memori, dan endpoint Go masih membalas 501.
Task      : Memindahkan ekspor ke Go dengan isi identik dengan Laravel dan memori yang
            tidak tumbuh mengikuti jumlah baris.
Action    : Baca controller Laravel -> temukan get()->toArray() + implode yang menampung
            seluruh data -> baris dibaca satu per satu dan langsung ditulis lewat
            csv.Writer ke response (tolak: kumpulkan ke slice) -> semua kolom string dari
            ::text (tolak: float64) -> parity satu minggu beda di baris 21 -> temukan
            ORDER BY tgl Laravel memakai alias teks -> tambah AS tgl di query Go.
Result    : Endpoint Go 501 -> 200 OK, CSV 705.4 KB satu minggu dalam 362 ms. Parity
            1–7 Nov 2026 identik dengan Laravel (11460 baris). TestKasus1 dan
            TestKasus2 PASS.
```

- **Situation:** Auditor perlu mengunduh ekspor CSV mutasi stok satu tahun penuh, tetapi endpoint Laravel selalu timeout atau kehabisan memori. Tabel `mutasi_stok` berisi sekitar 600 ribu baris per tahun (2025: 604.089 baris). Endpoint pengganti di Go masih kerangka yang membalas `501 belum diimplementasikan`.

- **Task:** Membuat `GET /ekspor/mutasi` di Go yang memproses data satu tahun secara streaming, dengan urutan kolom, header, serta format tanggal dan angka yang sama persis dengan Laravel. Kode Laravel tidak boleh diubah, dan rute Nginx harus diarahkan ke Go.

- **Action:**
  1. **Membaca penyebab di kode Laravel.** `EksporMutasiController` memanggil `->get()->toArray()`, lalu menyusun setiap baris dengan `implode` ke array dan menggabungkannya menjadi satu string. Untuk satu tahun, seluruh 600 ribu baris berada di memori beberapa kali sebelum ada byte yang dikirim.
  2. **Keputusan: streaming, bukan slice.** Repository membaca baris dengan `rows.Next()` dan langsung meneruskannya ke callback, lalu service menulis setiap baris lewat `csv.Writer` ke `http.ResponseWriter`. Alternatif yang saya tolak adalah mengumpulkan semua baris ke slice lalu menulis CSV. Cara itu mengulang masalah Laravel karena memori tetap tumbuh mengikuti jumlah baris.
  3. **Keputusan: semua kolom bertipe `string`.** Angka diambil dengan `::text` dan NULL diubah menjadi string kosong dengan `COALESCE`. Alternatif `float64` saya tolak karena `34.00` akan tertulis `34`, sedangkan Laravel menerima teks `34.00` dari PDO.
  4. **Menguji formatnya.** `TestKasus1` memeriksa `FormatRow` untuk baris dengan `harga` NULL dan baris lengkap. `TestKasus2` menulis header dan baris lewat `csv.Writer` ke `bytes.Buffer` lalu membandingkannya dengan string CSV gaya Laravel.
  5. **Parity dan temuan urutan.** Perbandingan satu minggu pertama menghasilkan 11460 baris di keduanya, tetapi berbeda mulai baris ke-21: dua baris dengan teks `01/11/2026 07:09:07` tertukar. Di DB, `tgl` menyimpan mikrodetik (`.478276` dan `.286205`). Laravel memakai alias `to_char(...) AS tgl`, sehingga `ORDER BY tgl` mengurutkan teks, lalu `id`. Query Go tanpa alias mengurutkan timestamp asli. Setelah alias yang sama ditambahkan, hasilnya identik.
  6. **Rute.** Nginx mendapat `location /ekspor/` ke `go-ekspor` dengan `proxy_buffering off`.

- **Result:**
  - Sebelum: endpoint Go `501 Not Implemented`.
  - Sesudah: `200 OK`, CSV 705.4 KB untuk 1–7 Nov 2026 dalam 362 ms, ditulis sambil dibaca dari DB.
  - Parity 1–7 Nov 2026: **identik** dengan Laravel (11460 baris), setelah sebelumnya berbeda mulai baris ke-21.
  - `go test ./...` di `go/ekspor`: `TestKasus1` dan `TestKasus2` **PASS**.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Baris dibaca satu per satu dan langsung ditulis ke response lewat `csv.Writer`, **bukan** dikumpulkan ke slice. Slice satu tahun berisi sekitar 600 ribu baris dan mengulang masalah Laravel. Risikonya, bila query gagal di tengah, status `200` sudah terkirim dan klien menerima CSV terpotong yang hanya tercatat di log. |
| Satu bukti investigasi | Parity pertama berbeda di baris ke-21 dari 11460. Dua baris bertanggal teks sama `01/11/2026 07:09:07` ternyata punya `tgl` asli `07:09:07.478276` (id 3951852) dan `07:09:07.286205` (id 4326190). Dari situ terlihat `ORDER BY tgl` Laravel mengurutkan alias teks hasil `to_char`, bukan timestamp asli. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | Baris pertama yang berbeda pada parity 1–7 Nov 2026: **baris 21 -> tidak ada** (11460 baris identik). Endpoint Go: **`501` -> `200 OK`**, CSV 705.4 KB dalam 362 ms. |
