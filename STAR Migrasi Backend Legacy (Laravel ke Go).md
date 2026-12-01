# STAR: Migrasi Backend Legacy (Laravel ke Go)

Dokumen ini berisi peta skill, pertanyaan uji fundamental, dan contoh STAR (Situation, Task, Action, Result) untuk 5 kategori tujuan (`G1`–`G5`) bootcamp BE 1 minggu (**Laravel -> Go + Nginx & PostgreSQL**). Dipakai sebagai acuan saat sesi review draf STAR di Hari 5.

## Cara memakai

Situation, Task, dan Result di bawah adalah kerangka; angka `{...}` diisi dari hasil tes Anda. Bagian **Action** berupa pertanyaan pemandu: tulis dengan kata-kata Anda sendiri dari pekerjaan yang benar-benar Anda lakukan. Contoh STAR lengkap dibahas bersama mentor di sesi review Hari 5.

- Fokus 60% cerita pada bagian **Action** (keputusan teknis, alat ukur, dan trade-off).
- Sebut teknologi spesifik (Laravel, Eloquent, Go `database/sql`, goroutine/worker pool, Nginx strangler, PostgreSQL 16).
- **Result** wajib terukur dari hasil tes/benchmark Anda sendiri (waktu respons, jumlah query, koneksi DB, memori puncak, request gagal).

### Yang membuat STAR Anda berbeda

Angka dari tes verifikasi sama untuk semua peserta yang lulus, jadi tidak membedakan Anda. Setiap STAR **wajib** memuat tiga hal pribadi berikut:

1. **Satu keputusan dan alternatif yang Anda tolak.** Contoh bentuk: "Saya memilih X daripada Y karena Z; risikonya W."
2. **Satu bukti investigasi** yang benar-benar Anda jalankan: perintah, query, potongan log, atau profil, beserta apa yang Anda simpulkan darinya.
3. **Satu angka dari pengukuran Anda sendiri**, sebelum dan sesudah, di laptop Anda (misalnya waktu respons, jumlah query, koneksi puncak), selain slot angka dari tes.

Untuk Result, Anda boleh meminta mentor data rekap Anda dari dashboard: jam PR pertama, jumlah tiket yang diselesaikan **tanpa** Petunjuk 3, dan jumlah tiket bonus yang lulus.

Kerangka satu STAR:

```text
Situation : (gejala yang terlihat, bukan penyebab)
Task      : (hasil yang diminta)
Action    : (langkah investigasi -> bukti -> keputusan + alternatif ditolak -> perubahan -> cara membuktikan)
Result    : (angka tes {..}) + (angka pengukuran Anda sendiri, sebelum -> sesudah)
```

Daftar periksa yang dipakai mentor saat review ada di `rubrik/star.md`.

## Skill per kategori (`G1`–`G5`)

| Kategori | Hard skill | Soft skill |
| --- | --- | --- |
| G1. Pahami legacy read-only & migrasi awal Go | Characterization test / golden master, pelacakan Observer/Scope/Accessor/Middleware Laravel (read-only), konfigurasi env DSN Go, penghapusan N+1 di SQL Go, unit test & parity test | Kecepatan onboarding di codebase asing, disiplin merekam sebelum mengubah, ketelitian membaca kode lama tanpa mengubahnya |
| G2. Migrasi transaksional Laravel -> Go | OpenAPI & contract test, parity test JSON/DB, presisi uang tanpa `float64`, `BeginTx`/rollback, update atomik & kontrol konkurensi SQL | Ketelitian pada detail kontrak klien, berpikir sistemik soal kepemilikan data, kehati-hatian mengubah jalur transaksi |
| G3. Konkurensi & I/O di Go | Worker pool terbatas, `SetMaxOpenConns`, error wrapping `%w`, `signal.NotifyContext` & graceful shutdown, streaming `rows.Next` + `csv.Writer`, context timeout | Kapasitas analisis bottleneck sumber daya, tanggung jawab atas keandalan background job |
| G4. Cutover bertahap & rollback | Nginx strangler fig, routing berbasis header `X-Backend`, verifikasi sesi/token lintas layanan, reload elegan & skrip rollback teruji | Perencanaan rilis berisiko rendah, kesiapan rencana cadangan sebelum cutover |
| G5. Tangani insiden produksi | Investigasi berbasis log dan metrik, perbaikan keandalan layanan Go dan Nginx, postmortem (detail teknis dibahas setelah sesi on-call) | Tenang saat insiden, investigasi berbasis bukti log/metrik, budaya postmortem tanpa menyalahkan orang |

## Pengetahuan fundamental per kategori

Pertanyaan uji berikut harus bisa Anda jawab jelas tanpa membaca catatan:

| Kategori | Konsep fundamental | Pertanyaan uji |
| --- | --- | --- |
| G1 | Golden master, seam, Eloquent lifecycle (Observer, Global Scope, Accessor), masalah N+1 | Mengapa mengubah kode legacy tanpa characterization test berisiko, dan bagaimana eager loading menyelesaikan N+1? |
| G2 | Parity test, representasi biner `float64` vs integer/desimal, atomisitas transaksi ACID, lost update | Mengapa read-modify-write di memori aplikasi menyebabkan lost update meski memakai transaksi standar? |
| G3 | Model konkurensi Go (goroutine vs OS thread), backpressure, connection pooling, penanganan `SIGTERM`, streaming I/O | Apa beda menutup channel pekerjaan saat `SIGTERM` dibanding langsung keluar dengan `os.Exit`? |
| G4 | Pola strangler fig, stateless vs stateful session sharing, zero-downtime reload Nginx | Mengapa layanan Go tidak boleh mempercayai header identitas mentah dari klien tanpa verifikasi tanda tangan/sesi? |
| G5 | Dibahas setelah sesi on-call Hari 5 | — |

---

## G1. Pahami legacy Laravel (read-only) & migrasi awal ke Go

### STAR 1 — Memetakan logika tersembunyi Laravel & migrasi work order ke Go (`T03`, `T05`)
- **Situation:** Baru bergabung ke sistem inventori Laravel (read-only) yang tidak terdokumentasi; endpoint work order di Go masih `501`.
- **Task:** Mengirim migrasi work order pertama di Go dalam 4 jam dan memetakan logika Laravel yang tidak terlihat dari controller.
- **Action (tulis sendiri):** Bagaimana Anda menemukan aturan yang tidak ada di controller? Alat atau cara baca kode apa yang Anda pakai, aturan apa yang paling mengejutkan, dan bagaimana Anda membuktikan Go meniru perilakunya?
- **Result:** PR pertama masuk dalam `{jam_pr_pertama}` jam; unit test dan parity test lulus; peta logika tersembunyi terverifikasi.

### STAR 2 — Mengunci perilaku legacy dengan golden master & seam database (`T02`, `T08`)
- **Situation:** Modul penerimaan Laravel akan dimigrasi tanpa satu pun tes; rekaman respons sebelumnya selalu berbeda di setiap run, dan tes Go ikut mengubah database pengembangan.
- **Task:** Membuat rekaman perilaku yang stabil dan mengarahkan tes Go ke database uji.
- **Action (tulis sendiri):** Apa saja yang membuat rekaman berubah-ubah dan bagaimana Anda membuktikannya? Mengapa Anda memilih cara menstabilkannya yang sekarang, bukan alternatif lain? Bagaimana Anda memastikan database pengembangan benar-benar tidak tersentuh?
- **Result:** Golden master merekam `{request_acuan}` request acuan dan stabil `{run_stabil}` kali berturut-turut; tes Go terisolasi di database uji.

### STAR 3 — Daftar aset di Go dengan jumlah query konstan (`T06`)
- **Situation:** Endpoint daftar aset di Go melambat seiring bertambahnya data dan isinya berbeda dari Laravel.
- **Task:** Membuat jumlah query per request konstan dengan JSON identik Laravel.
- **Action (tulis sendiri):** Bagaimana Anda mengukur jumlah query sebelum mengubah apa pun? Bentuk query apa yang Anda pilih dan mengapa? Perbedaan isi apa dengan Laravel yang Anda temukan, dan dari mana asalnya?
- **Result:** Query per request turun dari `{query_awal}` menjadi `{query_akhir}`; JSON identik dengan Laravel.

---

## G2. Migrasi transaksional Laravel -> Go

### STAR 4 — Kontrak OpenAPI dan parity modul penerimaan (`T01`, `T07`, `T09`)
- **Situation:** Layanan penerimaan Go dari vendor sebelumnya selalu berbeda dari Laravel saat dibandingkan.
- **Task:** Menulis kontrak API dari perilaku Laravel dan menyelesaikan layanan Go sampai identik.
- **Action (tulis sendiri):** Perbedaan apa saja yang Anda temukan antara Go dan Laravel, dan bagaimana kontrak membantu menemukannya? Keputusan apa yang Anda ambil saat perilaku Laravel terasa "aneh" tetapi harus dipertahankan?
- **Result:** `{parity_lulus}` dari `{parity_total}` baris acuan identik, termasuk perubahan di empat tabel transaksi.

### STAR 5 — Menyamakan perhitungan uang (`T10`)
- **Situation:** Rekonsiliasi menunjukkan total penerimaan Go berbeda dari Laravel pada dokumen berharga pecahan.
- **Task:** Membuat total Go identik dengan Laravel untuk semua dokumen acuan.
- **Action (tulis sendiri):** Dari mana tepatnya selisih muncul, dan bagaimana Anda membuktikannya dengan kasus kecil? Representasi angka dan aturan pembulatan apa yang Anda pilih, dan mengapa yang lain tidak cocok?
- **Result:** Selisih nilai Rp`{selisih_rp}` pada seluruh dokumen acuan.

### STAR 6 — Integritas data saat gagal dan saat paralel (`T11`)
- **Situation:** Dokumen yang gagal di tengah meninggalkan data sebagian, dan request paralel menghasilkan saldo yang salah.
- **Task:** Menjamin dokumen tersimpan utuh atau tidak sama sekali, dan saldo benar di bawah akses paralel.
- **Action (tulis sendiri):** Bagaimana Anda mereproduksi kedua masalah secara konsisten? Cara apa yang Anda pilih untuk mencegah dua request mengubah saldo yang sama secara bersamaan, alternatif apa yang Anda tolak, dan apa peran layanan lain yang juga menulis tabel yang sama?
- **Result:** 0 data parsial saat detail gagal dan 0 lost update dari `{req_paralel}` request paralel.

---

## G3. Konkurensi & I/O di Go

### STAR 7 — Pemrosesan notifikasi dalam batas sumber daya (`T12`, `T14`)
- **Situation:** Saat pengingat bulanan diproses, database menolak koneksi baru dan sebagian pengingat yang gagal tetap tercatat terkirim.
- **Task:** Mengirim seluruh pengingat tanpa melampaui batas koneksi dan mencatat kegagalan dengan jujur.
- **Action (tulis sendiri):** Bagaimana Anda menemukan penyebab habisnya koneksi (angka apa yang Anda lihat)? Bagaimana Anda menentukan batas konkurensi? Di mana error hilang di kode lama dan bagaimana Anda memastikan tidak ada lagi yang hilang?
- **Result:** `{notif_total}` notifikasi diproses dengan maksimal `{koneksi_db}` koneksi database; kegagalan tercatat beserta penyebabnya.

### STAR 8 — Restart aman di tengah pengiriman (`T13`)
- **Situation:** Setiap layanan di-restart di tengah pengiriman, sebagian pengingat hilang dan sebagian terkirim dua kali.
- **Task:** Membuat layanan bisa dihentikan kapan saja tanpa kehilangan atau menggandakan pengingat.
- **Action (tulis sendiri):** Kapan tepatnya pengingat bisa hilang dan kapan bisa ganda? Urutan langkah apa yang Anda ubah, dan bagaimana Anda mengujinya berulang kali tanpa mengandalkan keberuntungan?
- **Result:** Uji restart berulang menghasilkan 0 pengingat hilang dan 0 ganda.

### STAR 9 — Ekspor data besar dengan memori terkendali (`T15`)
- **Situation:** Ekspor satu tahun mutasi stok di Laravel selalu timeout atau kehabisan memori.
- **Task:** Memindahkan ekspor ke Go dengan isi identik dan memori terbatas.
- **Action (tulis sendiri):** Bagaimana Anda mengukur memori sebelum dan sesudah? Pendekatan apa yang Anda pilih, dan bagaimana Anda memastikan error di tengah ekspor tidak menghasilkan berkas terpotong tanpa ketahuan?
- **Result:** Parity CSV identik dengan Laravel; ekspor `{baris_ekspor}` baris dengan memori puncak `{memori_mb}` MB.

---

## G4. Cutover bertahap & rollback

### STAR 10 — Proxy strangler dan sesi lintas Laravel-Go (`T04`, `T17`)
- **Situation:** Rute yang dipindah ke Go menolak pengguna yang sudah login di Laravel.
- **Task:** Memindahkan rute per modul tanpa memaksa login ulang dan tanpa membuka akses tanpa sesi.
- **Action (tulis sendiri):** Bagaimana Anda memastikan setiap rute benar-benar dilayani backend yang dimaksud? Bagaimana Go mempercayai sesi dari Laravel, dan risiko apa yang Anda pertimbangkan (token kedaluwarsa, rusak), dan bagaimana Anda menyikapi layanan Go yang belum dilindungi karena di luar cakupan?
- **Result:** Pengguna Laravel memakai rute Go tanpa login ulang; request tanpa sesi sah ditolak `401`.

### STAR 11 — Cutover dan rollback tanpa request gagal (`T18`)
- **Situation:** Layanan penerimaan Go siap menerima trafik, tetapi belum ada cara aman memindahkan dan membatalkan rutenya.
- **Task:** Menyediakan cutover dan rollback satu perintah tanpa request gagal di bawah beban.
- **Action (tulis sendiri):** Bagaimana Anda membuktikan tidak ada request yang terputus saat pengalihan? Apa yang Anda lakukan bila konfigurasi baru ternyata salah?
- **Result:** Cutover dan rollback masing-masing tuntas dalam `{detik_switch}` detik dengan `{req_gagal}` request gagal.

### STAR 12 — Keputusan cakupan migrasi (`T01`, `T04`)
- **Situation:** Tidak semua modul legacy layak dimigrasi dalam satu minggu.
- **Task:** Memilih jalur migrasi bernilai tertinggi tanpa mengganggu modul yang tetap di Laravel.
- **Action (tulis sendiri):** Modul mana yang menurut Anda layak dipindah lebih dulu dan mengapa? Modul mana yang sebaiknya tetap di Laravel, dan risiko apa yang tersisa dari keputusan itu?
- **Result:** Migrasi inti selesai dalam 5 hari tanpa mengubah Laravel dan tanpa menghentikan operasional.

---

## G5. Tangani insiden produksi tiruan

Contoh STAR kategori ini dibagikan mentor setelah sesi on-call Hari 5, agar isi insiden tidak diketahui lebih dulu. Pakai kerangka yang sama: Situation dari laporan insiden, Action dari langkah investigasi dan perbaikan Anda, Result dari metrik saat dan sesudah gangguan.
