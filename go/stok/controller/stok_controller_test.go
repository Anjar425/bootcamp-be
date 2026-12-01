package controller

import (
	"errors"
	"fmt"
	"go-stok/model"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Contoh unit test Hari 1 (pemanasan T01 — paket controller).
// Karena StokRepository bertipe konkret (butuh DB), uji bagian murni di controller
// tanpa menyentuh database — misalnya dengan memisahkan fungsi kecil pemetaan
// error ke HTTP status (ErrBarangTidakDitemukan -> 404, error lain -> 500)
// atau menguji respons HTTP memakai net/http/httptest.

// Contoh: pola table-driven test & httptest.NewRecorder di Go.
func TestTulisJSONError_ContohPola(t *testing.T) {
	cases := []struct {
		nama       string
		statusCode int
		body       string
	}{
		{"not found", http.StatusNotFound, `{"message":"Barang tidak ditemukan"}`},
		{"internal error", http.StatusInternalServerError, `{"message":"internal error"}`},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			rec := httptest.NewRecorder()
			http.Error(rec, tc.body, tc.statusCode)

			if rec.Code != tc.statusCode {
				t.Fatalf("status = %d, ingin %d", rec.Code, tc.statusCode)
			}
		})
	}
}

// T01 (Hari 1): Uji pemetaan error service ke status HTTP pada HandleCekStok.
// Pisahkan fungsi bantu kecil (mis. statusDariError(err error) int) agar bisa
// diuji langsung di sini tanpa koneksi database:
//   - service.ErrBarangTidakDitemukan -> 404 (http.StatusNotFound)
//   - error lain                      -> 500 (http.StatusInternalServerError)
//   - nil                             -> 200 (http.StatusOK)
func statusDariError(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, model.ErrInvalidKode):
		return http.StatusBadRequest
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func TestStatusDariError_T01(t *testing.T) {
	cases := []struct {
		nama       string
		err        error
		wantStatus int
	}{
		{"sukses", nil, http.StatusOK},
		{"tidak ditemukan", model.ErrNotFound, http.StatusNotFound},
		{"tidak ditemukan dibungkus %w", fmt.Errorf("ambil barang XXX: %w", model.ErrNotFound), http.StatusNotFound},
		{"kode invalid", model.ErrInvalidKode, http.StatusBadRequest},
		{"galat lain", errors.New("db putus"), http.StatusInternalServerError},
		{"teks sama tapi bukan sentinel", errors.New("Barang tidak ditemukan"), http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			if got := statusDariError(tc.err); got != tc.wantStatus {
				t.Fatalf("statusDariError(%v) = %d, ingin %d", tc.err, got, tc.wantStatus)
			}
		})
	}
}
