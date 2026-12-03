# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan potongan kode) ada di [`REPORT.md`](REPORT.md).

> **Catatan:** Bagian Action di bawah adalah draf dari pekerjaan yang benar-benar dilakukan. Sesuai panduan, tulis ulang dengan kata-kata sendiri sebelum sesi review Hari 5. Draf ini melengkapi STAR 7 bagian `T12` di `evidence/T12/REPORT_STAR.md`.

---

## G3. Konkurensi & I/O di Go

### STAR 7 — Pemrosesan notifikasi dalam batas sumber daya (`T12`, `T14`), bagian `T14`

```text
Situation : Teknisi tidak menerima email pengingat, padahal sistem mencatat pengiriman berhasil;
            baris yang ditolak gateway tidak punya catatan kesalahan.
Task      : Setiap kegagalan pengiriman tercatat GAGAL beserta penyebabnya, sementara alamat
            valid tetap TERKIRIM; propagasi error gateway diuji dengan unit test.
Action    : Uji 3 alamat tolak@ + 2 alamat valid -> GAGAL tapi penyebab_gagal kosong -> telusuri:
            error gateway tanpa %w, body respons dibuang, UbahStatus hanya menulis status ->
            sentinel ErrDitolakGateway dibungkus %w + status + body (maks. 512 byte) ->
            UbahStatus ditambah parameter penyebab dengan NULLIF (tolak: fungsi TandaiGagal
            terpisah) -> runWorker mengirim err.Error() saat GAGAL -> uji 500/422/400, gateway
            mati, koneksi putus, dan isi penyebab lewat DB tiruan.
Result    : Alamat tolak@ tercatat GAGAL dengan penyebab "gateway menolak: 422 Unprocessable
            Entity: alamat ditolak gateway" (0/3 -> 3/3 terisi); alamat valid tetap TERKIRIM;
            TestKasus3 dan TestKasus4 lulus dan terbukti gagal bila %w atau penyebab dihapus.
```

- **Situation:** Beberapa teknisi mengeluh tidak pernah menerima email pengingat perawatan, padahal laporan sistem menyatakan pengiriman berhasil. Di kode awal, baris ditandai `TERKIRIM` sebelum email dikirim dan error kedua langkah diabaikan (`_ = ...`). Setelah worker pool T12 status sudah ditulis sesudah kiriman, tetapi baris yang ditolak gateway masih tanpa catatan penyebab.

- **Task:** Setiap kegagalan pengiriman harus berstatus `GAGAL` dengan kolom `penyebab_gagal` terisi, alamat valid tetap `TERKIRIM`, dan propagasi error gateway diuji di `TestKasus3` dan `TestKasus4`.

- **Action:**
  1. **Mereproduksi dengan data sendiri.** Semua 3000 baris di `inventori_dev` sudah `TERKIRIM` dan tidak ada alamat `tolak@`, jadi saya menambah 5 baris uji (`pesan = 'Uji T14'`): 3 alamat `tolak@teknisi1..3` yang ditolak gateway tiruan dengan `422`, dan 2 alamat valid. Setelah `POST /proses`, alamat `tolak@` berstatus `GAGAL` tetapi `penyebab_gagal` kosong di ketiganya.
  2. **Menelusuri di mana penyebab hilang.** Ada tiga titik. `KirimEmail` mengembalikan `fmt.Errorf("gateway membalas %s", resp.Status)` tanpa `%w`, jadi jenis error tidak bisa dicek dengan `errors.Is`. Body respons langsung ditutup, sehingga alasan `alamat ditolak gateway` hilang. `UbahStatus` hanya menulis kolom `status`.
  3. **Membungkus error dengan `%w`.** Saya menambah sentinel `model.ErrDitolakGateway` dan mengembalikan `fmt.Errorf("%w: %s: %s", model.ErrDitolakGateway, resp.Status, body)`. Body dibaca dengan `io.LimitReader` maksimal 512 byte. Error jaringan sudah dibungkus `kirim ke gateway: %w`, jadi `*url.Error` tetap bisa dibaca.
  4. **Keputusan: memperluas `UbahStatus`, bukan membuat fungsi baru.** `UbahStatus` mendapat parameter `penyebab` dan menjalankan `SET status = $1, penyebab_gagal = NULLIF($4, '') WHERE id = $2 AND status = $3`. Alternatif yang saya tolak adalah fungsi `TandaiGagal` terpisah: penulisan `GAGAL` akan keluar dari jalur klaim atomik `WHERE status = ...` yang dibuat di T12, dan query status jadi tersebar di dua tempat. Risikonya, setiap pemanggil harus mengirim `""` bila tidak gagal.
  5. **Meneruskan penyebab di worker.** Di `runWorker`, `status, penyebab = "GAGAL", err.Error()` hanya untuk error selain `ErrBelumTerkirim`. Error itu tetap kembali ke `MENUNGGU` untuk shutdown dan 503, sesuai T13. Status `TERKIRIM` menulis penyebab kosong, sehingga kolomnya tetap `NULL`.
  6. **Menguji propagasinya, termasuk sampai ke database.** `TestKasus3` menguji gateway `500`/`422`/`400`: error harus lolos `errors.Is(err, ErrDitolakGateway)`, memuat status dan alasan, dan tidak dicoba ulang. `TestKasus4` menguji gateway mati dan koneksi yang diputus: error harus `*url.Error`. Kedua tes punya subtes `runWorker` dengan DB tiruan yang mencatat argumen `UPDATE`, sehingga isi `penyebab_gagal` ikut diperiksa. Lalu saya pastikan tes gagal bila `%w` diganti `%v` atau penyebab tidak dikirim.

- **Result:**
  - `penyebab_gagal` untuk alamat `tolak@`: **0/3 -> 3/3 terisi** (`gateway menolak: 422 Unprocessable Entity: alamat ditolak gateway`).
  - Alamat valid `teknisi-ok1` dan `teknisi-ok2` tetap `TERKIRIM` tanpa penyebab.
  - `go test ./...` di `go/notifikasi`: `TestKasus3` (4 subtes) dan `TestKasus4` (3 subtes) **PASS**; `TestKasus1`, `TestKasus2`, dan `TestWorkerPool` tetap PASS.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Memperluas `UbahStatus` dengan parameter `penyebab` (`NULLIF($4, '')`), **bukan** membuat fungsi `TandaiGagal` terpisah. Dengan begitu semua perpindahan status tetap lewat satu query bersyarat `WHERE status = $3` dari T12. Risikonya, semua pemanggil harus mengirim argumen tambahan. |
| Satu bukti investigasi | Lima baris uji (`tolak@teknisi1..3`, `teknisi-ok1..2`) diproses dengan kode sebelum perbaikan. Query `SELECT id, untuk, status, penyebab_gagal FROM notifikasi WHERE pesan = 'Uji T14'` menunjukkan 3 baris `GAGAL` dengan `penyebab_gagal` kosong. Dari kode, alasan gateway hilang di dua tempat: body respons ditutup tanpa dibaca, dan `UbahStatus` tidak menulis kolom penyebab. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | Baris `tolak@` dengan `penyebab_gagal` terisi: **0/3 -> 3/3**. Alamat valid yang salah tercatat: **0** sebelum dan sesudah. |
