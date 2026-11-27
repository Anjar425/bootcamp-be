# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar dan log ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T07` | Kontrak OpenAPI penerimaan dari perilaku Laravel | Kontrak dan contract test GET/POST lulus; kasus 422 baru terverifikasi manual (lihat [Tindak lanjut](#tindak-lanjut)) |

---

## T07. Kontrak OpenAPI penerimaan dari perilaku Laravel

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas kontrak | [`spec/kontrak/penerimaan.yaml`](../spec/kontrak/penerimaan.yaml) (OpenAPI 3.0.3, `GET` dan `POST /api/penerimaan`) |
| Log contract test | [`evidence/T07/hasil-contract-test.log`](T07/hasil-contract-test.log), salinan dari `spec/kontrak/hasil-contract-test.log` |
| Alat contract test | Prism proxy (`@stoplight/prism-cli proxy ... --errors`) di depan Laravel `localhost:8000` |
| Sumber perilaku | `laravel/app/Http/Controllers/PenerimaanController.php`, middleware `LogRequest` dan `NormalisasiTanggal` (read-only, tidak diubah) |

### Hasil per kasus

| # | Request | Status Laravel | Hasil validasi kontrak | Bukti |
| --- | --- | --- | --- | --- |
| 1 | `GET /api/penerimaan` | `200 OK` | Lulus Prism, 0 violation | Log baris 5–8, gambar 1–2 |
| 2 | `POST /api/penerimaan` (2 item valid) | `201 Created` | Lulus Prism, 0 violation | Log baris 9–12, gambar 3–4 |
| 3 | `POST /api/penerimaan` (`items: []`) | `422` | **Belum tervalidasi Prism**: request ditolak Prism sebelum diteruskan ke Laravel. Respons Laravel dicek manual lewat Postman dan cocok dengan kontrak | Log baris 13–14, gambar 5–6 |

### Bukti gambar

Semua tangkapan layar diambil dari Postman yang langsung memanggil Laravel (`localhost:8000`).

#### 1. GET `/api/penerimaan`: body respons
![GET penerimaan - body 200](evidence-1.png)

Respons berupa array. Contoh baris pertama:

```json
{
  "id": 1,
  "no_dok": "PNR/251116/01",
  "vendor_id": 1243,
  "gudang_id": 1,
  "tgl": "16/11/2025",
  "sts": "S",
  "ket": null,
  "total": "3117022200.00"
}
```

Yang terbukti dari kontrak: `tgl` berformat `d/m/Y`, `total` berupa **string** dengan 2 desimal, `ket` bisa `null`, dan `id`/`vendor_id`/`gudang_id` berupa integer. Waktu respons 335 ms, ukuran 6.84 KB (default `limit` 50).

#### 2. GET `/api/penerimaan`: header respons
![GET penerimaan - header 200](evidence-2.png)

Header `X-Backend: laravel` dan `X-Request-Id` ada, sesuai `components/headers` di kontrak. `Content-Type: application/json`.

#### 3. POST `/api/penerimaan`: body request dan respons 201
![POST penerimaan - body 201](evidence-3.png)

Request:

```json
{
  "vendor_id": 1,
  "gudang_id": 1,
  "tgl": "2026-11-27",
  "ket": "uji kontrak T07",
  "items": [
    { "kd_brg": 1, "jumlah": "10", "harga": "15000" },
    { "kd_brg": 2, "jumlah": 2.5, "harga": 4000 }
  ]
}
```

Respons:

```json
{
  "id": 2925,
  "no_dok": "PNR/2611/002925",
  "vendor_id": 1,
  "gudang_id": 1,
  "tgl": "27/11/2026",
  "sts": "S",
  "total": "160000.00",
  "dibuat_pada": "2026-11-27T08:07:13+00:00"
}
```

Yang terbukti dari kontrak:
- `tgl` di request (`Y-m-d`) dikembalikan sebagai `d/m/Y`.
- `total` = 10 × 15000 + 2,5 × 4000 = `"160000.00"` (string).
- `jumlah`/`harga` diterima baik sebagai string maupun angka.
- Respons POST **tidak** punya `ket`, tetapi punya `dibuat_pada` (ISO 8601). Bentuknya berbeda dari item GET, jadi schema-nya dipisah (`PenerimaanCreated`).

Waktu respons 361 ms.

#### 4. POST `/api/penerimaan`: header respons 201
![POST penerimaan - header 201](evidence-4.png)

Header `X-Backend: laravel` dan `X-Request-Id` ada.

#### 5. POST `/api/penerimaan` dengan `items` kosong: respons 422
![POST penerimaan - body 422](evidence-5.png)

```json
{ "message": "Item penerimaan wajib diisi" }
```

Cocok dengan schema `ErrorMessage` di kontrak. Waktu respons 328 ms.

#### 6. POST `/api/penerimaan` dengan `items` kosong: header respons 422
![POST penerimaan - header 422](evidence-6.png)

Respons 422 **tidak** membawa header `X-Backend`, hanya `X-Request-Id`. Ini sesuai kontrak, karena response `422` hanya mendokumentasikan `X-Request-ID`.

### Log contract test (Prism)

Berkas asli: [`T07/hasil-contract-test.log`](T07/hasil-contract-test.log). Karakter di berkas asli rusak karena encoding konsol (`ﾂｻ`, `窶ｦ`, `ﾃ・`). Di bawah ini isinya dengan karakter yang sudah dibetulkan (`»`, `…`, `×`); isi lainnya sama persis.

```text
[15.01.52] » [CLI] ...  awaiting  Starting Prism…
[15.01.52] » [CLI] i  info      GET        http://127.0.0.1:4010/api/penerimaan
[15.01.52] » [CLI] i  info      POST       http://127.0.0.1:4010/api/penerimaan
[15.01.52] » [CLI] ►  start     Prism is listening on http://127.0.0.1:4010
[15.02.10] » [HTTP SERVER] get /api/penerimaan i  info      Request received
[15.02.10] »     [PROXY] i  info      > Forwarding "get" request to http://localhost:8000/api/penerimaan...
[15.02.10] »     [PROXY] i  info      The upstream call to /api/penerimaan has returned 200
[15.02.10] »     [PROXY] i  info      < Received forward response
[15.02.21] » [HTTP SERVER] post /api/penerimaan i  info      Request received
[15.02.21] »     [PROXY] i  info      > Forwarding "post" request to http://localhost:8000/api/penerimaan...
[15.02.21] »     [PROXY] i  info      The upstream call to /api/penerimaan has returned 201
[15.02.21] »     [PROXY] i  info      < Received forward response
[15.02.31] » [HTTP SERVER] post /api/penerimaan i  info      Request received
[15.02.31] » [HTTP SERVER] post /api/penerimaan × error     Request terminated with error: https://stoplight.io/prism/errors#UNPROCESSABLE_ENTITY: Invalid request
```

Cara membaca log:
- **Baris 5–12:** GET dan POST valid diteruskan ke Laravel dan kembali `200`/`201` **tanpa baris `Violation`**, artinya respons Laravel cocok dengan kontrak.
- **Baris 13–14:** POST dengan `items: []` ditolak **oleh Prism sendiri** (tidak ada baris `Forwarding`). Penyebabnya, schema request `PenerimaanCreateRequest` mewajibkan `items` dengan `minItems: 1`, sementara Laravel justru menerima request itu lalu membalas 422. Jalur 422 Laravel karenanya belum divalidasi oleh Prism.

### Temuan perilaku Laravel yang dikunci di kontrak

| Temuan | Dampak di kontrak |
| --- | --- |
| `total` dikirim sebagai string 2 desimal (`number_format`) | `type: string` + `pattern: '^-?\d+\.\d{2}$'`, bukan `type: number` |
| `tgl` di respons selalu `d/m/Y` | Schema `TanggalDMY` dengan `pattern: '^\d{2}/\d{2}/\d{4}$'` |
| `ket` bisa `null` | `nullable: true` |
| `vendor_id`/`gudang_id` di-cast `(int)` | `type: integer`, tidak nullable (NULL di DB menjadi `0`) |
| `sts` di-`trim((string) ...)` | `type: string`, tidak nullable |
| Respons POST beda bentuk dari GET | Dua schema: `PenerimaanItem` dan `PenerimaanCreated` |
| `tgl` request `d/m/Y` diubah middleware `NormalisasiTanggal` | Didokumentasikan di deskripsi field `tgl` request |
| 422 tanpa header `X-Backend` | Response `422` hanya mendokumentasikan `X-Request-ID` |
| `limit` dipotong ke 200, bukan ditolak | Tanpa `maximum: 200` agar request `limit=500` tetap valid |

### Tindak lanjut

- [ ] Hapus `required: [items]` dan `minItems: 1` dari `PenerimaanCreateRequest`, lalu jalankan ulang Prism agar POST `items: []` diteruskan dan respons 422 Laravel ikut tervalidasi.
- [ ] Jalankan ulang Prism setelah `[Console]::OutputEncoding = [Text.Encoding]::UTF8` supaya log tidak rusak encoding-nya.
- [ ] Tambah kasus ke log: `GET ?limit=5`, `GET ?limit=500`, POST dengan `tgl` `d/m/Y`, POST `{}` (tanpa `items`).
