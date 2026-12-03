# REPORT-STAR

Draf STAR mengikuti kerangka di `STAR Migrasi Backend Legacy (Laravel ke Go).md`. Bukti lengkap (gambar dan potongan kode) ada di [`REPORT.md`](REPORT.md).

---

## G3. Konkurensi & I/O di Go

### STAR 7 — Pemrosesan notifikasi dalam batas sumber daya (`T12`, `T14`), pelengkap `T16`

```text
Situation : Saat gateway email melambat untuk sebagian alamat, worker notifikasi tertahan
            dan kiriman yang lambat dicatat GAGAL tanpa pernah dicoba ulang.
Task      : Membatalkan request ke gateway yang lambat lewat batas waktu, menandainya untuk
            dicoba ulang, dan menjaga pengingat lain tetap terkirim tanpa menurunkan batas
            koneksi DB.
Action    : Uji gateway lambat 8 s -> 3000/3000 GAGAL dengan "context deadline exceeded",
            gateway mencatat 3000 dibatalkan dan 0 terkirim -> temukan http.DefaultClient
            tanpa Timeout dan timeout yang disamakan dengan error lain -> http.Client{Timeout}
            disimpan di struct service (tolak: tetap DefaultClient + context pemanggil) ->
            net.Error.Timeout() dibungkus ErrBelumTerkirim agar kembali MENUNGGU (tolak:
            tetap GAGAL) -> worker dan pool DB tetap 10 -> uji timeout context, timeout
            http.Client, dan 10 alamat lambat + 40 normal lewat gateway dan DB tiruan.
Result    : Kiriman lambat tidak lagi berakhir GAGAL, melainkan MENUNGGU dan dicoba ulang.
            Di unit test, 50 notifikasi (10 alamat ditahan 2 s) selesai dalam 227 ms,
            sebelumnya 2.03 s dengan http.DefaultClient. Sebelum perbaikan di stack lokal,
            gateway lambat 8 s membuat 3000/3000 pengingat GAGAL.
```

- **Situation:** Gateway email eksternal sesekali melambat parah untuk sebagian alamat. Begitu beberapa alamat lambat terambil, worker notifikasi tertahan menunggu gateway. Saat saya uji dengan gateway tiruan lambat 8 detik, seluruh 3000 pengingat berakhir `GAGAL` dengan penyebab `context deadline exceeded`, dan statistik gateway menunjukkan 3000 request dibatalkan dan 0 terkirim. Pengingat itu tidak pernah dicoba lagi walaupun gateway kembali normal.

- **Task:** Request ke gateway yang lambat harus dibatalkan lewat batas waktu dan ditandai untuk dicoba ulang, pengingat ke alamat lain tetap terkirim lancar, batas koneksi DB dari T12 (10) tidak boleh diturunkan, dan timeout `http.Client` diuji terhadap server tiruan lambat di `TestKasus5` dan `TestKasus6`.

- **Action:**
  1. **Mengukur dulu.** Saya menyalakan mode `{"delay_ms":8000}` di gateway tiruan lalu memanggil `POST /proses`. `time_total` hanya 0.21 detik karena prosesnya berjalan di latar, jadi saya mengukur dari tabel. Di tengah proses status berada di `DIPROSES` 10, `GAGAL` 1390, `MENUNGGU` 1600, dan `/admin/statistik` menunjukkan `dibatalkan` 1420 dari 1430 request dengan `terkirim` kosong. Di akhir, 3000 baris `GAGAL` (±20 menit, karena 3000 kiriman / 10 worker × 4 detik).
  2. **Menemukan penyebab.** `KirimEmail` memakai `http.DefaultClient` tanpa `Timeout`. Batas 4 detik hanya datang dari context di `runWorker`, jadi pemanggil lain bisa menggantung tanpa batas. Selain itu, error timeout dibungkus `kirim ke gateway: %w` sama seperti gateway mati, sehingga `runWorker` mencatatnya `GAGAL` final.
  3. **Keputusan: client dengan timeout di dalam struct service.** `NotifikasiService` mendapat field `client *http.Client`, diisi `&http.Client{Timeout: sendLimit}` di konstruktor, dan `KirimEmail` memakai `s.client.Do`. Alternatif yang saya tolak adalah tetap memakai `http.DefaultClient` dan hanya mengandalkan context dari pemanggil: batas waktunya jadi bergantung pada setiap pemanggil, dan tes tidak bisa memendekkan timeout tanpa mengubah variabel global.
  4. **Keputusan: timeout dicoba ulang, bukan gagal.** Error yang `net.Error.Timeout()`-nya `true` dibungkus `model.ErrBelumTerkirim`, sehingga `runWorker` mengembalikan baris ke `MENUNGGU` dan `RunAutomatic` mengambilnya lagi pada putaran berikutnya. Alternatif yang saya tolak adalah tetap mencatat `GAGAL`: gateway yang lambat belum tentu menolak, dan gateway tiruan tidak mencatat request yang dibatalkan klien, jadi mencoba ulang tidak menimbulkan kiriman ganda. Error lain (ditolak, gateway mati) tetap `GAGAL` beserta penyebabnya seperti T14.
  5. **Tidak mengubah batas sumber daya.** `maxWorkers = 10` dan `SetMaxOpenConns(10)` tetap. Worker tidak memegang koneksi DB saat menunggu gateway, jadi melepaskan worker cukup dilakukan dengan timeout.
  6. **Menguji timeout-nya, bukan hanya hasilnya.** `TestKasus5` memanggil `KirimEmail` dengan context 200 ms ke gateway yang menahan 2 detik dan memeriksa `DeadlineExceeded`, `ErrBelumTerkirim`, waktu kembali < 1 detik, serta gateway mencatat 1 dibatalkan dan 0 terkirim. `TestKasus6` mengganti `svc.client` dengan timeout 200 ms dan context tanpa batas, lalu menjalankan `runWorker` untuk 10 alamat lambat di depan antrean + 40 alamat normal dengan DB tiruan. Lalu saya pastikan tes gagal bila kembali ke `http.DefaultClient` (runWorker tertahan 2.03 detik, alamat lambat tercatat `TERKIRIM`) atau bila timeout tidak dibedakan (alamat lambat `GAGAL`).

- **Result:**
  - Sebelum: gateway lambat 8 detik -> **3000/3000 `GAGAL`**, 0 terkirim, ±20 menit sampai habis, tanpa percobaan ulang.
  - Sebelum, hanya `user001` lambat: `user001` berakhir `GAGAL` (`context deadline exceeded`), sedangkan `user002` dan seterusnya tetap `TERKIRIM`, dan gateway mencatat 20 request dibatalkan.
  - Sesudah: kiriman yang melewati batas waktu kembali `MENUNGGU` untuk dicoba ulang dan tidak pernah tercatat `TERKIRIM`. Di unit test, 10 alamat lambat tidak menahan 40 alamat normal, yang semuanya `TERKIRIM` tepat sekali.
  - `go test ./...` di `go/notifikasi`: `TestKasus5` dan `TestKasus6` (3 subtes) **PASS**. 50 notifikasi dengan 10 alamat lambat selesai dalam **227 ms** walaupun gateway menahan 2 detik.

#### Tiga hal pribadi (wajib di setiap STAR)

| Syarat | Isi |
| --- | --- |
| Satu keputusan dan alternatif yang ditolak | Timeout gateway ditandai `ErrBelumTerkirim` sehingga baris kembali `MENUNGGU` dan dicoba ulang, **bukan** dicatat `GAGAL` seperti error lain. Lambat belum tentu ditolak, dan request yang dibatalkan klien tidak tercatat terkirim di gateway. Risikonya, alamat yang terus lambat dicoba ulang tanpa batas sampai ada backoff (T21). |
| Satu bukti investigasi | Dengan gateway `{"delay_ms":8000}`, status di tengah proses `DIPROSES` 10 / `GAGAL` 1390 / `MENUNGGU` 1600, `/admin/statistik` `dibatalkan` 1420 dari 1430 dengan `terkirim` kosong, dan `penyebab_gagal` berisi `context deadline exceeded`. Dari situ terlihat timeout sudah memotong request, tetapi hasilnya dicatat sebagai kegagalan final. |
| Satu angka pengukuran sendiri (sebelum -> sesudah) | Waktu `runWorker` untuk 50 notifikasi dengan 10 alamat yang ditahan gateway 2 detik: **2.03 s -> 227 ms** (`http.DefaultClient` -> `http.Client{Timeout}` 200 ms). Status alamat lambat di tes yang sama: **`TERKIRIM` setelah menunggu -> `MENUNGGU` (dicoba ulang)**, 40 alamat normal tetap `TERKIRIM` tepat sekali. Sebelum perbaikan di stack lokal, gateway lambat 8 detik membuat **3000/3000** pengingat berakhir `GAGAL`. |
