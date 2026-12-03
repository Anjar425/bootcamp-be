package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"go-notifikasi/model"
	"go-notifikasi/repository"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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
	tests := []struct {
		nama   string
		status int
		isi    string
	}{
		{"500 error gateway", http.StatusInternalServerError, "kesalahan internal gateway"},
		{"422 alamat ditolak", http.StatusUnprocessableEntity, "alamat ditolak gateway"},
		{"400 payload ditolak", http.StatusBadRequest, "payload tidak valid"},
	}

	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			var jumlah atomic.Int32
			gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				jumlah.Add(1)
				http.Error(w, tt.isi, tt.status)
			}))
			defer gw.Close()
			t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

			err := NewNotifikasiService(context.Background(), nil).
				KirimEmail(context.Background(), "tolak@teknisi1", "Jadwal perawatan")

			if err == nil {
				t.Fatalf("status %d tidak boleh dianggap terkirim", tt.status)
			}
			if !errors.Is(err, model.ErrDitolakGateway) {
				t.Errorf("error = %v, harusnya membungkus ErrDitolakGateway (%%w)", err)
			}
			if errors.Is(err, model.ErrBelumTerkirim) {
				t.Errorf("status %d tidak boleh dianggap aman dikirim ulang: %v", tt.status, err)
			}
			if pesan := err.Error(); !strings.Contains(pesan, http.StatusText(tt.status)) || !strings.Contains(pesan, tt.isi) {
				t.Errorf("penyebab %q harus memuat status %q dan alasan gateway %q", pesan, http.StatusText(tt.status), tt.isi)
			}
			if n := jumlah.Load(); n != 1 {
				t.Errorf("gateway menerima %d request, harusnya 1 (tidak dicoba ulang)", n)
			}
		})
	}

	t.Run("runWorker mencatat GAGAL beserta penyebab", func(t *testing.T) {
		gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if strings.HasPrefix(body["untuk"], "tolak@") {
				http.Error(w, "alamat ditolak gateway", http.StatusUnprocessableEntity)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer gw.Close()
		t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

		dbTiruan := &koneksiTiruan{}
		db := sql.OpenDB(dbTiruan)
		defer db.Close()

		svc := NewNotifikasiService(context.Background(), repository.NewNotifikasiRepository(db))
		svc.runWorker(context.Background(), []model.Notifikasi{
			{ID: 1, Untuk: "tolak@teknisi1", Pesan: "Jadwal perawatan"},
			{ID: 2, Untuk: "teknisi-ok1", Pesan: "Jadwal perawatan"},
		})

		akhir := dbTiruan.statusAkhir()
		if got := akhir[1]; got[0] != "GAGAL" || !strings.Contains(got[1], "alamat ditolak gateway") {
			t.Errorf("tolak@teknisi1 tercatat %q penyebab %q, harusnya GAGAL dengan penyebab dari gateway", got[0], got[1])
		}
		if got := akhir[2]; got[0] != "TERKIRIM" || got[1] != "" {
			t.Errorf("teknisi-ok1 tercatat %q penyebab %q, harusnya TERKIRIM tanpa penyebab", got[0], got[1])
		}
	})
}

// T14 (Hari 4, Bonus — Notifikasi Gagal Tercatat Terkirim):
// Uji propagasi error saat gateway mati atau terjadi error jaringan:
// error diteruskan agar status dapat dicatat GAGAL beserta penyebabnya.
func TestKasus4(t *testing.T) {
	cekErrorJaringan := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("error jaringan tidak boleh dianggap terkirim")
		}
		var urlErr *url.Error
		if !errors.As(err, &urlErr) {
			t.Errorf("error = %v, harusnya meneruskan *url.Error dari http client (%%w)", err)
		}
		if errors.Is(err, model.ErrBelumTerkirim) {
			t.Errorf("error jaringan tidak boleh dianggap aman dikirim ulang: %v", err)
		}
		if errors.Is(err, model.ErrDitolakGateway) {
			t.Errorf("error jaringan tidak boleh dicatat sebagai penolakan gateway: %v", err)
		}
	}

	t.Run("gateway mati", func(t *testing.T) {
		gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		gw.Close()
		t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

		mulai := time.Now()
		err := NewNotifikasiService(context.Background(), nil).
			KirimEmail(context.Background(), "user001", "Jadwal perawatan")

		cekErrorJaringan(t, err)
		if lama := time.Since(mulai); lama > 2*time.Second {
			t.Errorf("KirimEmail baru berhenti setelah %v", lama)
		}
	})

	t.Run("koneksi diputus sebelum gateway menjawab", func(t *testing.T) {
		gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
		}))
		defer gw.Close()
		t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

		err := NewNotifikasiService(context.Background(), nil).
			KirimEmail(context.Background(), "user001", "Jadwal perawatan")

		cekErrorJaringan(t, err)
	})

	t.Run("runWorker mencatat GAGAL beserta penyebab", func(t *testing.T) {
		gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		gw.Close()
		t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

		dbTiruan := &koneksiTiruan{}
		db := sql.OpenDB(dbTiruan)
		defer db.Close()

		svc := NewNotifikasiService(context.Background(), repository.NewNotifikasiRepository(db))
		svc.runWorker(context.Background(), []model.Notifikasi{
			{ID: 1, Untuk: "teknisi-ok1", Pesan: "Jadwal perawatan"},
		})

		got := dbTiruan.statusAkhir()[1]
		if got[0] != "GAGAL" || !strings.Contains(got[1], "kirim ke gateway") {
			t.Errorf("tercatat %q penyebab %q, harusnya GAGAL dengan penyebab error jaringan", got[0], got[1])
		}
	})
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
