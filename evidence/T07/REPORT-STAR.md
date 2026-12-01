# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan log) ada di [`REPORT.md`](REPORT.md).

> **Catatan:** Bagian Action di bawah adalah draf dari pekerjaan yang benar-benar dilakukan. Sesuai panduan, tulis ulang dengan kata-kata sendiri sebelum sesi review Hari 5. Slot `{...}` diisi setelah angkanya diukur atau didapat dari dashboard mentor.

---

## G2. Migrasi transaksional Laravel -> Go

### STAR 4 — Kontrak OpenAPI dan parity modul penerimaan (`T01`, `T07`, `T09`)

> Draf ini baru mencakup bagian `T07`. Bagian `T01` dan `T09` ditambahkan setelah buktinya masuk ke `evidence/`.

```text
Situation : Endpoint penerimaan Laravel belum punya spesifikasi tertulis; perbedaan tipe data
            atau format tanggal baru ketahuan setelah integrasi dengan Go gagal.
Task      : Menulis kontrak OpenAPI 3 untuk GET dan POST /api/penerimaan yang persis
            mencerminkan perilaku Laravel, lalu membuktikannya dengan contract test.
Action    : Baca controller dan middleware Laravel -> catat setiap cast dan format ->
            pilih tipe string untuk uang (tolak type: number) -> pisahkan schema GET dan POST ->
            jalankan Prism proxy (tolak Schemathesis) -> temukan request 422 diblok Prism ->
            verifikasi 422 manual dan catat perbaikan schema request.
Result    : GET 200 dan POST 201 lulus contract test dengan 0 violation; jalur 422 terverifikasi
            manual, validasi Prism menyusul setelah schema request dilonggarkan.
```

- **Situation:** Endpoint `GET` dan `POST /api/penerimaan` di Laravel hanya terdefinisi secara tersirat di controller. Tidak ada dokumen yang menyebut bahwa angka uang dikirim sebagai string atau bahwa tanggal respons berformat `d/m/Y`, sehingga perbedaan kecil baru ketahuan saat integrasi gagal.

- **Task:** Membuat `spec/kontrak/penerimaan.yaml` (OpenAPI 3) yang mendeskripsikan perilaku Laravel apa adanya, lalu membuktikannya dengan contract test terhadap Laravel (read-only).

- **Action:**
  1. **Membaca sumber perilaku, bukan hanya respons.** Saya membaca `PenerimaanController.php` baris demi baris dan menemukan perilaku yang tidak terlihat dari satu contoh respons:
     - `vendor_id`/`gudang_id` di-cast `(int)`, sehingga NULL di DB menjadi `0`.
     - `sts` di-`trim`, sehingga tidak pernah `null`.
     - `total` dibentuk dengan `number_format(..., 2, '.', '')`, sehingga menjadi string 2 desimal.
     - Respons POST punya bentuk berbeda dari GET: tanpa `ket`, tetapi dengan `dibuat_pada`.
     - Respons 422 dikirim tanpa header `X-Backend`.
     - `limit` di atas 200 dipotong, bukan ditolak.

     Dari middleware `NormalisasiTanggal`, saya mendapati input `tgl` berformat `d/m/Y` diubah ke `Y-m-d` sebelum sampai ke controller.
  2. **Keputusan tipe uang.** Saya memilih `type: string` dengan `pattern: '^-?\d+\.\d{2}$'` untuk `total`, dan **menolak** `type: number`. Laravel benar-benar mengirim `"3117022200.00"` (string), jadi `type: number` akan membuat contract test gagal dan menyesatkan implementasi Go ke `float64`. Saya juga memasang `additionalProperties: false` agar field yang terlewat langsung ketahuan. Risikonya, kontrak ikut gagal bila Laravel menambah field.
  3. **Keputusan alat uji.** Saya memilih **Prism proxy** dan **menolak Schemathesis**. Schemathesis membuat banyak POST acak yang akan mengisi `inventori_dev` dengan data sampah. Prism hanya memvalidasi request yang saya kirim sendiri. Trade-off-nya, cakupan uji terbatas pada kasus yang saya pilih.
  4. **Bukti investigasi.** Log Prism (`evidence/T07/hasil-contract-test.log`) menunjukkan GET dan POST valid diteruskan ke Laravel dan kembali `200`/`201` tanpa baris `Violation`. Request POST `items: []` justru berakhir dengan `Request terminated with error: ...#UNPROCESSABLE_ENTITY: Invalid request` tanpa baris `Forwarding`.

     Kesimpulan saya: yang menolak adalah Prism, bukan Laravel. Schema request saya (`required: [items]`, `minItems: 1`) lebih ketat daripada Laravel, yang menerima request itu lalu membalas 422. Saya lalu memverifikasi respons 422 Laravel langsung lewat Postman: body `{"message":"Item penerimaan wajib diisi"}` dan tanpa `X-Backend`, sesuai kontrak.
  5. **Perbaikan berikutnya.** Kontrak request akan dilonggarkan (hapus `required: [items]` dan `minItems: 1`) agar jalur 422 ikut tervalidasi Prism, karena kontrak harus mendeskripsikan apa yang Laravel terima, bukan apa yang ideal.

- **Result:**
  - Contract test Prism: `GET` (200) dan `POST` valid (201) lulus dengan **0 violation**.
  - Respons 422 terverifikasi manual dan cocok dengan kontrak; validasi Prism untuk 422: `{violation_422_sebelum}` -> `{violation_422_sesudah}` setelah schema request dilonggarkan.
  - Pengukuran sendiri (Postman ke Laravel, satu kali): GET 335 ms / 6.84 KB, POST 201 dalam 361 ms, POST 422 dalam 328 ms.
  - Contract test mentor: `{hasil_contract_test_mentor}`.
  - Parity `T09`: `{parity_lulus}` dari `{parity_total}` baris acuan identik.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Uang ditulis `type: string` + pattern, bukan `type: number`, karena Laravel mengirim `"160000.00"`. Risikonya, Go wajib memakai representasi desimal/string, bukan `float64`. Alat uji: Prism proxy, bukan Schemathesis, karena Schemathesis mengotori `inventori_dev` dengan POST acak. |
| Satu bukti investigasi | Log Prism baris 14: `Request terminated with error: ...#UNPROCESSABLE_ENTITY: Invalid request` tanpa `Forwarding`. Kesimpulannya, schema request lebih ketat dari Laravel, sehingga jalur 422 tidak pernah sampai ke Laravel. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | `{jumlah_kasus_tervalidasi_prism_sebelum}` -> `{jumlah_kasus_tervalidasi_prism_sesudah}` kasus lulus Prism setelah schema request diperbaiki (sekarang 2 dari 3). |
