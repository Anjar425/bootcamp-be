# Rubrik Unit Test

Unit test Go (`*_test.go`) untuk tiket berikut dinilai mentor dengan rubrik ini, selain harus lulus `go test ./...`: **`T01`, `T09`, `T10`, `T11`, `T12`**.

Skala 0–2 per aspek, total maksimal 6. **Lulus: total minimal 4 dan tidak ada aspek bernilai 0.**

| Aspek | 0 (Belum memenuhi) | 1 (Cukup) | 2 (Baik) |
| --- | --- | --- | --- |
| **1. Menguji perilaku yang diminta tiket** | Tes kosong, hanya memanggil fungsi tanpa memeriksa hasil, atau menguji kode yang tidak dipakai | Memeriksa hasil fungsi yang diubah, tetapi belum mencakup aturan utama tiket | Memeriksa aturan utama tiket lewat hasil yang terlihat dari luar (nilai kembali, respons HTTP, isi tabel), bukan detail implementasi |
| **2. Kasus gagal dan batas** | Hanya jalur sukses | Ada satu kasus gagal atau batas | Mencakup kasus gagal dan batas yang relevan (input kosong/tidak valid, error dari DB atau HTTP, pembulatan, timeout, pembatalan context) |
| **3. Bisa menangkap regresi** | Tes tetap lulus walau baris inti dirusak | Tes gagal untuk sebagian perusakan | Tes gagal begitu salah satu baris inti perbaikan dikembalikan ke perilaku lama |

## Cara mentor menilai aspek 3

Mentor mengembalikan satu atau dua baris inti perbaikan Anda ke perilaku awal (misalnya pembulatan, batas worker, atau `tx.Commit`), menjalankan `go test ./...`, lalu mengembalikan perubahannya. Siapkan tes yang membuktikan perbaikan Anda, bukan sekadar menaikkan jumlah tes.
