package service

import (
	"context"
	"encoding/json"
	"errors"
	"go-notifikasi/model"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// Kerangka unit test layanan go/notifikasi (paket service).
// Isi setiap tes sesuai tiketnya dan hapus pemanggilan t.Skip; nama fungsi
// TestKasus1–TestKasus8 jangan diubah karena dicek oleh verifikasi mentor.

// T13 (Hari 4 — Pengingat Hilang/Ganda saat Restart):
// Uji pengiriman notifikasi ke gateway tiruan (httptest.Server) dianggap terkirim
// hanya ketika gateway membalas status 2xx.
func TestKasus1(t *testing.T) {
	type permintaan struct {
		Method, Path, ContentType, Untuk, Pesan string
	}

	tests := []struct {
		nama     string
		status   int
		berhasil bool
	}{
		{"200 OK", http.StatusOK, true},
		{"201 Created", http.StatusCreated, true},
		{"204 No Content", http.StatusNoContent, true},
		{"400 Bad Request", http.StatusBadRequest, false},
		{"422 ditolak gateway", http.StatusUnprocessableEntity, false},
		{"500 error gateway", http.StatusInternalServerError, false},
	}

	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			masuk := make(chan permintaan, 5)
			gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]string
				_ = json.NewDecoder(r.Body).Decode(&body)
				masuk <- permintaan{r.Method, r.URL.Path, r.Header.Get("Content-Type"), body["untuk"], body["pesan"]}
				w.WriteHeader(tt.status)
			}))
			defer gw.Close()
			t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

			svc := NewNotifikasiService(context.Background(), nil)
			err := svc.KirimEmail(context.Background(), "user001", "Jadwal perawatan")

			if tt.berhasil && err != nil {
				t.Fatalf("status %d harus dianggap terkirim, error = %v", tt.status, err)
			}
			if !tt.berhasil {
				if err == nil {
					t.Fatalf("status %d tidak boleh dianggap terkirim", tt.status)
				}

				if errors.Is(err, model.ErrBelumTerkirim) {
					t.Errorf("status %d tidak boleh dianggap aman dikirim ulang: %v", tt.status, err)
				}
			}

			if len(masuk) != 1 {
				t.Fatalf("gateway menerima %d request, harusnya 1", len(masuk))
			}
			p := <-masuk
			mau := permintaan{http.MethodPost, "/kirim", "application/json", "user001", "Jadwal perawatan"}
			if p != mau {
				t.Errorf("request ke gateway\n got: %+v\nmau: %+v", p, mau)
			}
		})
	}

	t.Run("503 terus sampai batas waktu", func(t *testing.T) {
		var jumlah atomic.Int32
		gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			jumlah.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer gw.Close()
		t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()

		mulai := time.Now()
		err := NewNotifikasiService(context.Background(), nil).KirimEmail(ctx, "user001", "Jadwal perawatan")

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, harusnya context.DeadlineExceeded", err)
		}
		if lama := time.Since(mulai); lama > 2*time.Second {
			t.Errorf("KirimEmail baru berhenti setelah %v", lama)
		}
		if n := jumlah.Load(); n < 2 {
			t.Errorf("503 harus dicoba ulang, request = %d", n)
		}
	})
}

// T13 (Hari 4 — Pengingat Hilang/Ganda saat Restart):
// Uji pembatalan worker/pengiriman melalui context (saat context dibatalkan,
// proses berhenti dengan bersih tanpa mengirim ke gateway).
func TestKasus2(t *testing.T) {
	var jumlah atomic.Int32
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jumlah.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer gw.Close()
	t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := NewNotifikasiService(ctx, nil)

	t.Run("KirimEmail tidak mengirim", func(t *testing.T) {
		err := svc.KirimEmail(ctx, "user001", "Jadwal perawatan")

		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, harusnya context.Canceled", err)
		}
		if !errors.Is(err, model.ErrBelumTerkirim) {
			t.Errorf("error = %v, harusnya errBelumTerkirim", err)
		}
	})

	t.Run("runWorker berhenti tanpa memproses", func(t *testing.T) {
		daftar := []model.Notifikasi{
			{ID: 1, Untuk: "user001", Pesan: "Jadwal 1"},
			{ID: 2, Untuk: "user002", Pesan: "Jadwal 2"},
			{ID: 3, Untuk: "user003", Pesan: "Jadwal 3"},
		}

		selesai := make(chan struct{})
		go func() {
			svc.runWorker(ctx, daftar)
			close(selesai)
		}()

		select {
		case <-selesai:
		case <-time.After(2 * time.Second):
			t.Fatal("runWorker menggantung setelah context dibatalkan")
		}
	})

	if n := jumlah.Load(); n != 0 {
		t.Errorf("gateway menerima %d request, harusnya 0", n)
	}
}

// T14 (Hari 4, Bonus — Notifikasi Gagal Tercatat Terkirim):
// Uji propagasi error saat gateway membalas status gagal (mis. HTTP 500):
// fungsi mengembalikan error (dibungkus %w) dan tidak dianggap terkirim.
func TestKasus3(t *testing.T) {
	t.Skip("belum diisi")
}

// T14 (Hari 4, Bonus — Notifikasi Gagal Tercatat Terkirim):
// Uji propagasi error saat gateway mati atau terjadi error jaringan:
// error diteruskan agar status dapat dicatat GAGAL beserta penyebabnya.
func TestKasus4(t *testing.T) {
	t.Skip("belum diisi")
}

// T16 (Hari 4, Bonus — Worker Tergantung saat Gateway Lambat):
// Uji pembatalan pengiriman saat gateway tiruan lambat melewati batas
// context.WithTimeout (mengembalikan context.DeadlineExceeded).
func TestKasus5(t *testing.T) {
	t.Skip("belum diisi")
}

// T16 (Hari 4, Bonus — Worker Tergantung saat Gateway Lambat):
// Uji timeout pada HTTP client saat server tiruan lambat sehingga worker tidak
// menggantung tanpa batas.
func TestKasus6(t *testing.T) {
	t.Skip("belum diisi")
}

// T21 (Hari 5, Bonus — Retry Banjir & Readiness Probe):
// Uji mekanisme retry dengan batas percobaan maksimal dan exponential backoff
// ber-jitter saat gateway terus gagal.
func TestKasus7(t *testing.T) {
	t.Skip("belum diisi")
}

// T21 (Hari 5, Bonus — Retry Banjir & Readiness Probe):
// Uji logika readiness (/readyz / pengecekan DB): sehat saat DB normal, gagal
// saat DB mati, dan gagal terkena timeout saat DB menggantung.
func TestKasus8(t *testing.T) {
	t.Skip("belum diisi")
}
