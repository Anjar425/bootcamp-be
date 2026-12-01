# Rubrik Penilaian Postmortem (Insiden Hari 5)

Dokumen `docs/postmortem.md` dinilai pada skala 0–2 per aspek (total maksimal 10 poin; batas lulus minimal 7 poin dan tidak ada aspek wajib bernilai 0).

| Aspek | 0 (Belum memenuhi) | 1 (Cukup) | 2 (Baik) |
| --- | --- | --- | --- |
| **1. Kronologi & waktu** | Tidak ada urutan waktu atau tidak sesuai fakta insiden | Ada urutan kejadian utama tetapi waktu/durasi kurang presisi | Kronologi lengkap dengan cap waktu (deteksi, eskalasi, mitigasi, pemulihan) didukung bukti log/metrik |
| **2. Dampak terukur** | Hanya menyebut "aplikasi error/lambat" tanpa angka | Menyebut modul terdampak tetapi metrik belum lengkap | Dampak spesifik dan terukur (halaman/endpoint terdampak, durasi gangguan, latensi/jumlah error sebelum vs sesudah) |
| **3. Akar masalah sistemik** | Hanya menyebut gejala permukaan atau menebak tanpa bukti | Menyebut penyebab teknis utama tetapi belum menjelaskan mengapa bisa merambat | Menjelaskan akar masalah dan faktor pemicu rambatan (mis. ketiadaan timeout/breaker, ketiadaan correlation ID) disertai bukti kode/log |
| **4. Tindak lanjut terukur** | Tidak ada rencana pencegahan atau terlalu normatif ("lebih hati-hati") | Ada daftar tindakan tetapi tidak konkret atau belum dibedakan mitigasi vs pencegahan | Tindakan spesifik, dapat diverifikasi (tes otomatis/config/alert), dibedakan antara mitigasi cepat dan pencegahan jangka panjang |
| **5. Budaya tanpa menyalahkan (blameless)** | Menyalahkan individu/vendor secara personal | Netral tetapi masih mengandung nada menyalahkan peran tertentu | Fokus penuh pada sistem, proses, dan pengaman otomatis; nada objektif dan konstruktif |

## Syarat tambahan
- Diserahkan paling lambat **2 jam** setelah insiden terakhir dilepas (sesuai metrik `jam_postmortem` di `spec/tiket.yaml`).
- Menyertakan bukti dari log atau metrik untuk setiap klaim kronologi dan akar masalah (cuplikan log, angka sebelum dan sesudah).
