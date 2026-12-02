package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-penerimaan/model"
)

const secretUji = "secret-uji"

func createToken(t *testing.T, klaim map[string]any, secret string) string {
	t.Helper()
	raw, err := json.Marshal(klaim)
	if err != nil {
		t.Fatal(err)
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(mac.Sum(nil))
}

// Kerangka unit test layanan go/penerimaan (paket middleware).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus4 jangan diubah karena dicek oleh verifikasi mentor.

// T17 (Hari 5 — Sesi Lintas Layanan / Auth Middleware):
// Uji verifikasi token sesi HMAC-SHA256 yang valid sehingga request diteruskan
// ke handler tanpa perlu login ulang.
func TestKasus1(t *testing.T) {
	token := createToken(t, map[string]any{
		"user_id": 119, "username": "admin", "peran": "admin",
		"exp": time.Now().Add(time.Hour).Unix(),
	}, secretUji)

	kasus := []struct {
		nama   string
		pasang func(r *http.Request)
	}{
		{"cookie auth_token", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "auth_token", Value: token}) }},
		{"header Bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			var dapat model.Claim
			terpanggil := false
			h := Auth(secretUji, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				terpanggil = true
				dapat, _ = r.Context().Value(keyClaim{}).(model.Claim)
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/api/penerimaan", nil)
			k.pasang(req)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK || !terpanggil {
				t.Fatalf("status %d, handler terpanggil=%v; harusnya 200 dan terpanggil", rec.Code, terpanggil)
			}
			if dapat.UserID != 119 || dapat.Username != "admin" || dapat.Role != "admin" {
				t.Errorf("klaim di context %+v, harusnya user_id=119 username=admin peran=admin", dapat)
			}
		})
	}
}

// T17 (Hari 5 — Sesi Lintas Layanan / Auth Middleware):
// Uji penolakan token yang kosong, kedaluwarsa, atau tanda tangannya rusak
// dengan respons HTTP 401 Unauthorized.
func TestKasus2(t *testing.T) {
	sah := createToken(t, map[string]any{
		"user_id": 119, "username": "admin", "peran": "admin",
		"exp": time.Now().Add(time.Hour).Unix(),
	}, secretUji)
	payload, sig, _ := strings.Cut(sah, ".")

	// payload diganti peran lain tanpa menandatangani ulang
	palsu, _ := json.Marshal(map[string]any{
		"user_id": 1, "username": "admin", "peran": "superadmin",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	sigRusak := []byte(sig)
	if sigRusak[0] == 'a' {
		sigRusak[0] = 'b'
	} else {
		sigRusak[0] = 'a'
	}

	kasus := []struct {
		nama  string
		token string
		err   error
	}{
		{"kosong", "", model.ErrTokenRusak},
		{"tanpa titik", payload, model.ErrTokenRusak},
		{"kedaluwarsa", createToken(t, map[string]any{
			"user_id": 119, "username": "admin", "peran": "admin",
			"exp": time.Now().Add(-time.Minute).Unix(),
		}, secretUji), model.ErrTokenKedaluwarsa},
		{"tanda tangan rusak", payload + "." + string(sigRusak), model.ErrTokenRusak},
		{"tanda tangan bukan hex", payload + ".zz", model.ErrTokenRusak},
		{"payload diubah", base64.RawURLEncoding.EncodeToString(palsu) + "." + sig, model.ErrTokenRusak},
		{"secret berbeda", createToken(t, map[string]any{
			"user_id": 119, "username": "admin", "peran": "admin",
			"exp": time.Now().Add(time.Hour).Unix(),
		}, "secret-lain"), model.ErrTokenRusak},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if _, err := TokenVerification(k.token, secretUji, time.Now()); err != k.err {
				t.Errorf("TokenVerification error %v, harusnya %v", err, k.err)
			}

			terpanggil := false
			h := Auth(secretUji, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				terpanggil = true
			}))
			req := httptest.NewRequest(http.MethodGet, "/api/penerimaan", nil)
			if k.token != "" {
				req.AddCookie(&http.Cookie{Name: "auth_token", Value: k.token})
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status %d, harusnya 401", rec.Code)
			}
			if terpanggil {
				t.Error("handler terpanggil padahal token tidak sah")
			}
		})
	}
}

// T20 (Hari 5 — Insiden Error Tanpa Jejak / Correlation ID):
// Uji middleware meneruskan header X-Request-ID dari request masuk (atau membuat
// ID baru bila kosong) dan menyertakannya pada header respons.
func TestKasus3(t *testing.T) {
	t.Skip("belum diisi")
}

// T20 (Hari 5 — Insiden Error Tanpa Jejak / Correlation ID):
// Uji middleware menulis log terstruktur berformat JSON yang memuat field
// correlation ID (request_id) yang sama dengan header X-Request-ID.
func TestKasus4(t *testing.T) {
	t.Skip("belum diisi")
}
