# Bootcamp BE Go — Migrasi Sistem Inventori & Maintenance (Laravel ke Go)

Selamat datang di repositori kerja peserta bootcamp backend 1 minggu (5 hari × 8 jam).

## Prasyarat

**Wajib terpasang di laptop:**
- **Docker** dan **Docker Compose**
- **Git**, **Bash**, dan **curl** (di Windows disarankan memakai Git Bash atau WSL2)
- **Go 1.22+** (untuk coding, `go mod tidy`, dan menjalankan `go test ./...`)

**Tidak perlu diinstal di laptop:** PHP, Composer, PostgreSQL, dan Nginx — semuanya sudah berjalan di dalam Docker.

Cara instal Go:
- **macOS:**
  ```bash
  brew install go
  ```
- **Windows (PowerShell / CMD):**
  ```powershell
  winget install GoLang.Go
  ```
  *(atau unduh installer `.msi` dari https://go.dev/dl/)*
- **Linux:**
  Unduh versi 1.22+ dari https://go.dev/dl/ (repositori `apt` bawaan sering menyediakan versi lama), atau via Snap:
  ```bash
  sudo snap install go --classic
  ```

Pastikan instalasi berhasil (minimal `go1.22`):
```bash
go version
```

## Persiapan awal

1. Salin berkas lingkungan:
   ```bash
   cp .env.example .env
   ```
2. Letakkan dump database dari mentor ke lokasi berikut **sebelum** menjalankan Docker Compose pertama kali:
   ```text
   infra/db/inventori.dump
   ```
3. Jalankan seluruh layanan lewat Docker Compose:
   ```bash
   docker compose up -d --build
   ```
4. Pastikan gerbang Nginx dan layanan merespons:
   ```bash
   curl -i http://localhost:8080/api/penerimaan
   ```

## Build ulang layanan Go saja

Setiap kali kode Go diubah, image layanan terkait perlu di-build ulang agar binary di dalam container ikut diperbarui. Gunakan `--build --no-deps` agar hanya layanan Go yang dibangun dan dijalankan ulang tanpa me-restart `postgres`, `laravel`, atau `nginx`:

- **Satu layanan Go saja** (misalnya `go-stok`):
  ```bash
  docker compose up -d --build --no-deps go-stok
  ```
- **Semua layanan Go sekaligus:**
  ```bash
  docker compose up -d --build --no-deps go-stok go-penerimaan go-notifikasi go-ekspor
  ```

## Menjalankan layanan Go langsung di laptop (tanpa Docker)

Untuk iterasi coding lebih cepat tanpa menunggu build image Docker setiap kali mengubah kode, layanan Go bisa dijalankan langsung di laptop dengan `go run .` (tetap menggunakan `postgres`, `upstream-ringkasan`, dan `gateway-email` yang berjalan di Docker):

1. Pastikan layanan pendukung berjalan, lalu hentikan container layanan Go yang ingin dijalankan secara lokal agar port-nya tidak bentrok:
   ```bash
   docker compose stop go-stok
   ```
2. Masuk ke folder layanan dan jalankan dengan variabel lingkungan mengarah ke `localhost`:
   - **`go-stok`** (port `8081`):
     ```bash
     cd go/stok
     DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventori_dev?sslmode=disable" \
     AUTH_SHARED_SECRET="rahasia-sesi-inventori-2026" \
     UPSTREAM_RINGKASAN_URL="http://localhost:8095" \
     go run .
     ```
   - **`go-penerimaan`** (port `8082`):
     ```bash
     cd go/penerimaan
     DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventori_dev?sslmode=disable" \
     AUTH_SHARED_SECRET="rahasia-sesi-inventori-2026" \
     go run .
     ```
   - **`go-notifikasi`** (port `8083`):
     ```bash
     cd go/notifikasi
     DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventori_dev?sslmode=disable" \
     GATEWAY_EMAIL_URL="http://localhost:8090" \
     go run .
     ```
   - **`go-ekspor`** (port `8084`):
     ```bash
     cd go/ekspor
     DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventori_dev?sslmode=disable" \
     AUTH_SHARED_SECRET="rahasia-sesi-inventori-2026" \
     go run .
     ```

Catatan:
- Saat dijalankan langsung di laptop, uji endpoint langsung ke port layanan (misalnya `http://localhost:8081/...`), karena Nginx di dalam Docker merutekan ke nama container bukan ke host.
- Setelah selesai, hentikan proses `go run .` (`Ctrl+C`) lalu jalankan kembali container-nya dengan `docker compose up -d --build --no-deps <nama-layanan>` agar pengujian lewat Nginx dan Docker tetap terverifikasi.

## Mengembalikan database ke isi awal

Setelah mencoba-coba data, kembalikan database dalam hitungan detik tanpa restore ulang dump:

```bash
bash uji/reset_db.sh
```

Pakai argumen `uji` untuk database uji, atau `semua` untuk keduanya. Skrip menyalin ulang dari template `inventori_template` yang dibuat saat database pertama kali dipulihkan.

## Bila postgres tidak sehat

Database hanya dipulihkan sekali, saat volume PostgreSQL pertama kali dibuat. Cek lognya:

```bash
docker compose logs postgres | grep init-db
```

- `inventori.dump TIDAK DITEMUKAN`: dump belum diletakkan saat volume dibuat.
- `GAGAL: tabel berikut tidak ada`: dump rusak atau bukan versi dari mentor.

Setelah dump diperbaiki, buat ulang volume dari nol (data lokal ikut terhapus):

```bash
docker compose down -v
```

```bash
docker compose up -d --build
```

## Layanan dan port

| Layanan | Port lokal | Peran |
| --- | --- | --- |
| `nginx` | `8080` | Proxy strangler di depan Laravel dan Go |
| `laravel` | `8000` | Aplikasi legacy **100% read-only** (oracle parity test & login) |
| `go-stok` | `8081` | Layanan Go cek stok, ringkasan, aset, dan work order |
| `go-penerimaan` | `8082` | Layanan Go penerimaan barang |
| `go-notifikasi` | `8083` | Worker Go pengingat jadwal perawatan |
| `go-ekspor` | `8084` | Layanan Go ekspor CSV mutasi stok |
| `gateway-email` | `8090` | Gateway email tiruan untuk pengujian notifikasi |
| `upstream-ringkasan` | `8095` | Layanan ringkasan gudang pusat tiruan yang dipanggil `go-stok` untuk `/ringkasan` |
| `postgres` | `5433` | PostgreSQL 16 (database `inventori_dev`, `uji`, dan template `inventori_template`); dari dalam compose tetap `postgres:5432` |

## Aplikasi Laravel (legacy)

Setelah `docker compose up -d --build`, buka `http://localhost:8000/login` (atau lewat gerbang Nginx di `http://localhost:8080/login`) dan masuk dengan akun berikut:

| Username | Sandi |
| --- | --- |
| `admin` | `admin` |

Layar yang tersedia setelah masuk, sebagai gambaran perilaku sistem lama:

| Layar | Alamat |
| --- | --- |
| Dashboard | `/dashboard` |
| Barang | `/barang` |
| Penerimaan | `/penerimaan` |
| Aset | `/aset` (juga terbuka tanpa login, dipakai tes asap) |
| Work Order | `/work-order` |
| Vendor | `/vendor` |
| Laporan mutasi stok | `/laporan/mutasi` |

Layar-layar ini hanya untuk dibaca dan dijelajahi. Kode di `laravel/` tetap tidak boleh Anda ubah.

## Aturan main

- **Laravel read-only.** Jangan mengubah berkas apa pun di `laravel/`; tes verifikasi memeriksanya.
- **Asisten AI dilarang untuk tiket.** Jangan memakai ChatGPT, Copilot, Claude, Cursor, Gemini, atau asisten AI lain untuk menulis, memperbaiki, menjelaskan, atau meninjau kode, tes, konfigurasi, skrip, dan dokumen tiket. Matikan fitur saran kode AI di editor sebelum mulai.
- **Yang boleh:** dokumentasi resmi (Go, PostgreSQL, Nginx, Laravel), mesin pencari, materi mandiri di repo ini, dan bertanya ke mentor.
- **Kode harus bisa dijelaskan.** Mentor bisa meminta Anda menjelaskan baris mana pun yang Anda commit. Kode yang tidak bisa Anda jelaskan dianggap belum selesai.

## Gambaran 5 hari

| Hari | Tema | Tiket wajib | Bonus |
| --- | --- | --- | --- |
| 1 | Pemanasan Go dan kenali legacy Laravel | `T01`, `T02`, `T03` | — |
| 2 | Proxy strangler, migrasi awal ke Go, kontrak API | `T04`, `T05`, `T06`, `T07` | — |
| 3 | Golden master, migrasi penerimaan, presisi uang | `T08`, `T09`, `T10` | — |
| 4 | Transaksi, konkurensi, worker pool, graceful shutdown | `T11`, `T12`, `T13` | `T14`, `T15`, `T16` |
| 5 | Sesi lintas layanan, mini on-call, review STAR | `T17` + insiden on-call (dibagikan saat terjadi) | `T18` + insiden bonus |

Setiap hari menyisakan cadangan waktu (lihat `spec/jadwal.yaml`). Kerjakan tiket bonus hanya setelah tiket wajib hari itu selesai.

## Cara tiket diverifikasi

Kelulusan tiket ditentukan oleh **tes verifikasi milik mentor** yang dijalankan dari luar layanan (HTTP, parity Laravel vs Go, SQL, beban) terhadap repo Anda. Tes ini tidak ada di repo peserta, jadi Anda tidak perlu mencari atau membuatnya. Yang wajib Anda sediakan:

- Kode dan unit test Go (`*_test.go`) di layanan terkait; `go test ./...` harus lulus.
- Beberapa paket Go memuat `kerangka_test.go` berisi tes bernama `TestKasusN` yang ditandai belum diisi (`t.Skip`); berkasnya berada di paket tempat logikanya (misalnya `go/stok/service/`). Tiket yang menyebutnya meminta Anda mengisi tes itu dengan pengujian yang sebenarnya dan menghapus `t.Skip`; tes yang masih dilewati dianggap belum selesai.
- Berkas atau skrip yang disebut di tiket, dengan nama dan lokasi persis:

| Tiket | Berkas / perintah yang Anda buat |
| --- | --- |
| `T03` | `docs/logika-tersembunyi.yaml` (format ada di tiket) |
| `T07` | `spec/kontrak/penerimaan.yaml` (OpenAPI 3; setiap field yang dikirim Laravel harus terdokumentasi) |
| `T08` | `./uji/golden_master.sh` (keluar `0` saat lulus, aman dijalankan berulang) |
| `T18` | `./infra/nginx/cutover.sh <go\|laravel>` |
| Insiden Hari 5 | `docs/postmortem.md`; berkas lain disebut di tiket insiden |

### Variabel lingkungan dari tes verifikasi

Tes mentor menjalankan stack Anda dengan nama project dan port yang berbeda dari laptop. Skrip Anda (`golden_master.sh`, `cutover.sh`) dan `go test` menerima variabel berikut. Selalu baca dari variabel ini dengan nilai default untuk laptop, jangan tulis alamat tetap.

| Variabel | Default di laptop | Isi |
| --- | --- | --- |
| `LARAVEL_URL` | `http://localhost:8000` | Laravel langsung |
| `NGINX_URL` | `http://localhost:8080` | Gerbang Nginx |
| `GO_STOK_URL`, `GO_PENERIMAAN_URL`, `GO_NOTIFIKASI_URL`, `GO_EKSPOR_URL` | `http://localhost:8081` … `8084` | Layanan Go |
| `GATEWAY_EMAIL_URL` | `http://localhost:8090` | Gateway email tiruan |
| `DATABASE_URL` | — | DSN PostgreSQL lengkap |
| `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DATABASE` | `localhost`, `5433`, `postgres`, `postgres`, `inventori_dev` | Bagian DSN yang sama, nama sama dengan Laravel |
| `COMPOSE_PROJECT_NAME` | nama folder | Dibaca otomatis oleh `docker compose` |

Aturan praktis:
- Di skrip, panggil layanan lewat variabel, misalnya `curl "${LARAVEL_URL:-http://localhost:8000}/api/penerimaan"`.
- Untuk menyentuh container, pakai `docker compose exec <layanan> ...` dari root repo. Jangan pakai nama container tetap seperti `peserta-nginx-1`.
- Unit test Go yang butuh database harus membaca `DATABASE_URL` atau `DB_*`, bukan host `postgres` yang hanya dikenal di dalam jaringan compose.

Sebelum minta diverifikasi, uji sendiri di laptop dengan `curl`, `go test`, dan `uji/smoke_cek.sh`.

## Alur kerja harian

- Baca daftar tugas harian di folder `Task/` (`Hari-1.md` sampai `Hari-5.md`).
- **Satu branch dan satu pull request per tiket.** Jangan push langsung ke `main`.
  1. Buat branch dari `main` terbaru, misalnya `tiket/T01-cek-stok`.
  2. Commit kode dan unit test, lalu jalankan `go test ./...` dan pemeriksaan lokal yang diminta tiket.
  3. Buka PR ke `main` dengan judul diawali ID tiket (`T01: cek stok di Go`). Di deskripsi, tulis bukti sesuai bagian **Bukti** di tiket.
  4. Gabungkan PR Anda sendiri setelah semua pemeriksaan lokal lulus (merge commit, squash, atau rebase boleh). Mentor bisa memberi komentar di PR kapan saja.
- Tes verifikasi mentor dijalankan atas `main`. Metrik "PR pertama" dihitung dari saat PR pertama Anda masuk ke `main` sejak bootcamp dimulai.
- Spesifikasi tujuan, prinsip, modul, dan jadwal tersedia di folder `spec/`.
- Rubrik dan daftar periksa ada di folder `rubrik/`: `postmortem.md`, `unit-test.md`, dan `star.md` (review draf STAR).
- Skrip pemeriksaan cepat lintas layanan tersedia di `uji/smoke_cek.sh`.
