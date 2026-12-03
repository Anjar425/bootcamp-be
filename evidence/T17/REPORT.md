# REPORT: Bukti Pengerjaan Tiket

Laporan bukti per tiket. Gambar ada di subfolder masing-masing tiket (`evidence/<tiket>/`).

| Tiket | Judul | Status bukti |
| --- | --- | --- |
| `T17` | Sesi lintas layanan (auth middleware) | `GET /api/penerimaan` tanpa sesi: 200 -> **401**; dengan cookie `auth_token` dari login Laravel: **200** tanpa login ulang. Unit test `TestKasus1` (2 subtes) dan `TestKasus2` (7 subtes) **PASS**. |

---

## T17. Sesi lintas layanan (auth middleware)

### Ringkasan

| Item | Isi |
| --- | --- |
| Berkas baru | `go/penerimaan/middleware/auth.go`, `go/penerimaan/model/auth.go` |
| Berkas yang diubah | `go/penerimaan/main.go` |
| Unit test | `go/penerimaan/middleware/kerangka_test.go` (`TestKasus1`, `TestKasus2`) |
| Rute yang dilindungi | Semua rute `go-penerimaan` (`:8082`), dipasang di depan `mux` |
| Sumber token | Laravel `POST /api/login` (`AuthController@login`) |
| Secret bersama | Env `AUTH_SHARED_SECRET` (sama dengan Laravel; default `docker-compose.yml`) |
| Library baru | Tidak ada; hanya `crypto/hmac`, `crypto/sha256`, `encoding/*` dari standard library |

### Penyebab

Sebelum perubahan, `main.go` langsung memasang `mux` tanpa pemeriksaan sesi:

```go
log.Fatal(http.ListenAndServe(":"+port, middleware.LogPermintaan(mux)))
```

| Masalah | Akibat |
| --- | --- |
| Tidak ada middleware auth di `go-penerimaan` | `GET /api/penerimaan` tanpa token apa pun dijawab **200** (Gambar 1) |
| Sesi Laravel tidak dikenali Go | Rute yang dipindah ke Go tidak punya cara membedakan pengguna yang sudah login dari request anonim |

Laravel sudah menerbitkan token yang bisa diverifikasi tanpa memanggil Laravel lagi. Di `AuthController@login`:

```php
$claims = json_encode(['user_id' => ..., 'username' => ..., 'peran' => ..., 'exp' => time() + 86400]);
$payloadB64 = rtrim(strtr(base64_encode($claims), '+/', '-_'), '=');
$sigHex = hash_hmac('sha256', $payloadB64, $secret);
$token = $payloadB64 . '.' . $sigHex;
// ->cookie('auth_token', $token, 1440, '/', null, false, true)
```

Formatnya: `base64url(JSON klaim)` + `.` + `hex(HMAC-SHA256(bagian base64url, secret))`, dikirim di body respons **dan** cookie `auth_token` (HttpOnly, 24 jam). Bagian payload token hasil login (Gambar 3) setelah di-decode:

```json
{"user_id":119,"username":"admin","peran":"admin","exp":1796283682}
```

### Perubahan

```mermaid
sequenceDiagram
    participant U as Pengguna
    participant L as Laravel :8000
    participant G as go-penerimaan :8082
    U->>L: POST /api/login {username, sandi}
    L-->>U: 200 {token} + Set-Cookie auth_token
    U->>G: GET /api/penerimaan (cookie auth_token / Bearer)
    G->>G: Auth: cut "." -> hex -> HMAC-SHA256 + hmac.Equal -> base64url -> JSON -> exp
    alt token sah
        G-->>U: 200 (handler, klaim di context)
    else kosong / rusak / kedaluwarsa
        G-->>U: 401 {"message": "sesi tidak valid"}
    end
```

**1. Model klaim dan error (`model/auth.go`)**

```go
type Claim struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"peran"`
	Exp      int64  `json:"exp"`
}

var (
	ErrTokenRusak       = errors.New("token rusak")
	ErrTokenKedaluwarsa = errors.New("token kedaluwarsa")
)
```

Tag JSON mengikuti nama field dari Laravel (`peran`), bukan nama field Go.

**2. Middleware `Auth` (`middleware/auth.go`)**

```go
func Auth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claim, err := TokenVerification(getToken(r), secret, time.Now())
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message": "sesi tidak valid"}`))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), keyClaim{}, claim)))
	})
}
```

Token dibaca dari header `Authorization: Bearer <token>` lebih dulu, lalu cookie `auth_token`:

```go
func getToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if c, err := r.Cookie("auth_token"); err == nil {
		return c.Value
	}
	return ""
}
```

**3. Verifikasi token (`TokenVerification`)**

```go
func TokenVerification(token, secret string, now time.Time) (model.Claim, error) {
	payload, sigHex, ok := strings.Cut(token, ".")
	if !ok || payload == "" || sigHex == "" {
		return model.Claim{}, model.ErrTokenRusak
	}
	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return model.Claim{}, model.ErrTokenRusak
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return model.Claim{}, model.ErrTokenRusak
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return model.Claim{}, model.ErrTokenRusak
	}
	var k model.Claim
	if err := json.Unmarshal(raw, &k); err != nil {
		return model.Claim{}, model.ErrTokenRusak
	}
	if now.Unix() >= k.Exp {
		return model.Claim{}, model.ErrTokenKedaluwarsa
	}
	return k, nil
}
```

| Langkah | Gagal bila | Hasil |
| --- | --- | --- |
| `strings.Cut(token, ".")` | Tidak ada titik, atau salah satu bagian kosong | `ErrTokenRusak` |
| `hex.DecodeString` | Tanda tangan bukan hex | `ErrTokenRusak` |
| HMAC-SHA256 + `hmac.Equal` | Payload diubah atau secret berbeda | `ErrTokenRusak` |
| `base64.RawURLEncoding` | Payload bukan base64url tanpa padding | `ErrTokenRusak` |
| `json.Unmarshal` | Payload bukan JSON klaim | `ErrTokenRusak` |
| `now.Unix() >= Exp` | Token lewat masa berlaku | `ErrTokenKedaluwarsa` |

Semua kegagalan dijawab dengan respons yang sama (`401 {"message": "sesi tidak valid"}`), sehingga pemanggil tidak bisa membedakan token rusak dari token kedaluwarsa. Pembedaan error hanya untuk kode dan tes.

**4. Pemasangan di `main.go`**

```go
secret := getEnv("AUTH_SHARED_SECRET", "rahasia-sesi-inventori-2026")
// ...
log.Fatal(http.ListenAndServe(":"+port, middleware.LogPermintaan(middleware.Auth(secret, mux))))
```

`Auth` dipasang di dalam `LogPermintaan`, sehingga request yang ditolak `401` tetap tercatat di log permintaan. Fallback secret disamakan dengan default Laravel (`env('AUTH_SHARED_SECRET', 'rahasia-sesi-inventori-2026')`), sehingga kedua layanan tetap memakai kunci yang sama bila env tidak diisi.

### Keputusan

| Keputusan | Alternatif yang ditolak | Alasan dan risiko |
| --- | --- | --- |
| Go memverifikasi token sendiri dengan secret bersama (HMAC) | Go memanggil Laravel untuk mengecek sesi pada setiap request | Tidak ada panggilan jaringan tambahan dan Go tetap jalan saat Laravel lambat. Risikonya, token tidak bisa dicabut sebelum `exp` (24 jam). |
| Tanda tangan dicek **sebelum** payload di-decode | Decode JSON dulu, cek `exp`, baru tanda tangan | Isi payload belum bisa dipercaya sebelum tanda tangannya sah, jadi `exp` atau `peran` dari token palsu tidak pernah dibaca. |
| `hmac.Equal` | `bytes.Equal` atau perbandingan string hex | Perbandingan waktu-konstan, tidak membocorkan berapa byte awal yang cocok. |
| Terima cookie `auth_token` **dan** `Authorization: Bearer` | Hanya cookie | Browser cukup memakai cookie dari login Laravel (tanpa login ulang); klien API dan skrip bisa memakai token dari body respons login. |
| Pesan `401` seragam | Pesan berbeda untuk rusak/kedaluwarsa | Tidak memberi petunjuk ke penyerang bagian mana yang salah. |

### Hasil per kasus

| # | Pengujian | Hasil | Bukti |
| --- | --- | --- | --- |
| 1 | `GET /api/penerimaan` tanpa token, sebelum perubahan | **200** | Gambar 1 |
| 2 | `GET /api/penerimaan` tanpa token, setelah perubahan | 200 -> **401** (setelah layanan dijalankan ulang) | Gambar 2 |
| 3 | Cookie jar kosong (`-b jar` sebelum login) | **401** | Gambar 3 |
| 4 | Login Laravel `POST /api/login` | `{"status":"ok","token":"eyJ...","pengguna":{... "peran":"admin"}}`, cookie tersimpan di `jar` | Gambar 3 |
| 5 | `GET /api/penerimaan` dengan cookie `auth_token` dari login Laravel | **200**, tanpa login ulang | Gambar 4 |
| 6 | Request tanpa cookie | **401** `{"message": "sesi tidak valid"}` | Gambar 4 |
| 7 | Unit test `TestKasus1` (token sah lewat cookie dan Bearer diteruskan ke handler) | **PASS** | Bagian Unit test |
| 8 | Unit test `TestKasus2` (7 jenis token tidak sah -> 401) | **PASS** | Bagian Unit test |

### Unit test

`go/penerimaan/middleware/kerangka_test.go` (`TestKasus3`/`TestKasus4` tetap untuk T20). Token uji dibuat oleh helper `buatToken` di berkas tes, dengan format yang sama seperti `AuthController@login`: base64url klaim + `.` + hex HMAC-SHA256.

- **`TestKasus1`** mengirim token sah (`exp` satu jam ke depan) lewat `httptest` ke `Auth(secret, handler)` dalam dua subtes: cookie `auth_token` dan header `Authorization: Bearer`. Yang diperiksa: status `200`, handler terpanggil, dan klaim di context berisi `user_id=119`, `username=admin`, `peran=admin`.
- **`TestKasus2`** menguji tabel token tidak sah. Untuk setiap kasus, error dari `TokenVerification` dicocokkan, lalu request lewat `Auth` harus `401` dan handler tidak boleh terpanggil.

| Subtes | Token | Error yang diharapkan |
| --- | --- | --- |
| `kosong` | tanpa cookie / header | `ErrTokenRusak` |
| `tanpa_titik` | hanya bagian payload | `ErrTokenRusak` |
| `kedaluwarsa` | `exp` satu menit lalu, tanda tangan sah | `ErrTokenKedaluwarsa` |
| `tanda_tangan_rusak` | satu karakter hex tanda tangan diganti | `ErrTokenRusak` |
| `tanda_tangan_bukan_hex` | `<payload>.zz` | `ErrTokenRusak` |
| `payload_diubah` | payload diganti (`peran: superadmin`) dengan tanda tangan lama | `ErrTokenRusak` |
| `secret_berbeda` | ditandatangani dengan secret lain | `ErrTokenRusak` |

```text
$ cd go/penerimaan && go test ./middleware/ -v -count=1
=== RUN   TestKasus1
--- PASS: TestKasus1 (0.00s)
    --- PASS: TestKasus1/cookie_auth_token (0.00s)
    --- PASS: TestKasus1/header_Bearer (0.00s)
=== RUN   TestKasus2
--- PASS: TestKasus2 (0.00s)
    --- PASS: TestKasus2/kosong (0.00s)
    --- PASS: TestKasus2/tanpa_titik (0.00s)
    --- PASS: TestKasus2/kedaluwarsa (0.00s)
    --- PASS: TestKasus2/tanda_tangan_rusak (0.00s)
    --- PASS: TestKasus2/tanda_tangan_bukan_hex (0.00s)
    --- PASS: TestKasus2/payload_diubah (0.00s)
    --- PASS: TestKasus2/secret_berbeda (0.00s)
=== RUN   TestKasus3
--- SKIP: TestKasus3 (0.00s)
=== RUN   TestKasus4
--- SKIP: TestKasus4 (0.00s)
PASS
ok  	go-penerimaan/middleware	1.550s
```

### Bukti gambar

#### 1. Sebelum perubahan: tanpa token tetap 200
![Tanpa token 200](evidence-1.png)

```text
curl.exe -s -o NUL -w "%{http_code}" localhost:8082/api/penerimaan
200
```

Request tanpa header `Authorization` dan tanpa cookie tetap mendapat data penerimaan.

#### 2. Setelah middleware dipasang: tanpa token ditolak 401
![Tanpa token 401](evidence-2.png)

Perintah yang sama dijalankan berulang. Tiga hasil pertama `200` (layanan lama masih berjalan); setelah `go-penerimaan` dibangun ulang dengan middleware `Auth`, hasilnya menjadi `401`.

#### 3. Login Laravel dan cookie jar
![Login Laravel](evidence-3.png)

- `curl -b jar` sebelum login: `401`, karena jar belum berisi `auth_token`.
- Percobaan login dengan tanda kutip tunggal gagal di Command Prompt (`Could not resolve host: application`). `cmd.exe` tidak mengenal kutip tunggal, sehingga header dan body terpecah. Setelah memakai kutip ganda, login berhasil dan cookie `auth_token` disimpan ke `jar`.
- `curl -b jar` tepat setelah login masih `401`. Percobaan berikutnya dengan perintah yang sama berhasil `200` (Gambar 4).

#### 4. Cookie dari Laravel diterima Go
![Cookie diterima](evidence-4.png)

```text
curl -s -o /dev/null -w '%{http_code}' -b jar localhost:8082/api/penerimaan
'200'
curl -s -o /dev/null -w '%{http_code}' jar localhost:8082/api/penerimaan
'000'{"message": "sesi tidak valid"}'401'
```

Dengan `-b jar`, cookie `auth_token` hasil login Laravel dikirim ke `go-penerimaan` dan diterima (`200`) tanpa login ulang. Pada perintah terakhir `-b` tidak ditulis, sehingga `jar` dianggap URL (`000`) dan request ke `:8082` berjalan tanpa cookie, lalu ditolak `401` dengan body `{"message": "sesi tidak valid"}`. Ini juga membuktikan cookie Laravel tidak dienkripsi (nilai cookie sama dengan `token` di body login), sehingga Go bisa memverifikasinya langsung.

### Cara cek mandiri

Di Command Prompt (pakai kutip ganda):

```bat
curl.exe -s -o NUL -w "%{http_code}" localhost:8082/api/penerimaan
curl.exe -c jar -H "Content-Type: application/json" -d "{\"username\":\"admin\",\"sandi\":\"admin\"}" localhost:8000/api/login
curl.exe -s -o NUL -w "%{http_code}" -b jar localhost:8082/api/penerimaan
```

Hasil yang diharapkan: `401`, respons login `{"status":"ok",...}`, lalu `200`.

Dengan token di header:

```bat
curl.exe -s -o NUL -w "%{http_code}" -H "Authorization: Bearer <token dari body login>" localhost:8082/api/penerimaan
```

Unit test:

```bat
cd go\penerimaan
go test ./middleware/ -v -count=1
```

### Risiko tersisa

| Risiko | Dampak | Tindak lanjut |
| --- | --- | --- |
| Token tidak bisa dicabut | Token yang bocor tetap sah sampai `exp` (24 jam), logout di Laravel tidak membatalkannya di Go | Perpendek `exp` atau tambah daftar token dicabut bila dibutuhkan |
| Secret default ada di repo | Bila `AUTH_SHARED_SECRET` tidak diisi di produksi, siapa pun yang membaca repo bisa membuat token sah | Wajib isi env di produksi; secret sama untuk Laravel dan semua layanan Go |
| Layanan Go lain (`go-stok`, `go-ekspor`, `go-notifikasi`) belum memakai middleware ini | Rute di layanan itu masih bisa diakses tanpa sesi | Pasang middleware yang sama per layanan saat rutenya dipindah |
| Skrip uji yang memanggil `:8082` tanpa token | Mendapat `401` | Skrip perlu login dulu atau mengirim header `Authorization: Bearer` |
| `peran` belum dipakai untuk otorisasi | Semua pengguna login punya akses yang sama ke rute penerimaan | Klaim sudah ada di context; cek peran per rute bisa ditambahkan bila tiket memintanya |
