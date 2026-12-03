package service

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go-notifikasi/model"
	"go-notifikasi/repository"
)

func TestWorkerPool(t *testing.T) {
	const (
		batas  = 10
		jumlah = 300
	)

	var jalan, puncakKirim atomic.Int32
	var mu sync.Mutex
	terkirim := map[string]int{}

	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		catatPuncak(&puncakKirim, jalan.Add(1))
		defer jalan.Add(-1)

		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		time.Sleep(10 * time.Millisecond)

		mu.Lock()
		terkirim[body["untuk"]]++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer gw.Close()
	t.Setenv("GATEWAY_EMAIL_URL", gw.URL)

	dbTiruan := &koneksiTiruan{}
	db := sql.OpenDB(dbTiruan)
	db.SetMaxOpenConns(batas)
	defer db.Close()

	daftar := make([]model.Notifikasi, jumlah)
	for i := range daftar {
		daftar[i] = model.Notifikasi{ID: i + 1, Untuk: fmt.Sprintf("user%03d", i+1), Pesan: "Jadwal perawatan"}
	}

	svc := NewNotifikasiService(context.Background(), repository.NewNotifikasiRepository(db))
	svc.runWorker(context.Background(), daftar)

	if p := puncakKirim.Load(); p > batas {
		t.Errorf("pengiriman bersamaan %d, melebihi batas %d", p, batas)
	}
	if p := puncakKirim.Load(); p < 2 {
		t.Errorf("pengiriman bersamaan %d, worker tidak berjalan paralel", p)
	}
	if p := dbTiruan.puncak.Load(); p > batas {
		t.Errorf("koneksi database %d, melebihi batas %d", p, batas)
	}
	if len(terkirim) != jumlah {
		t.Errorf("gateway menerima %d alamat, harusnya %d", len(terkirim), jumlah)
	}
	for untuk, n := range terkirim {
		if n != 1 {
			t.Errorf("%s terkirim %d kali, harusnya 1", untuk, n)
		}
	}
	t.Logf("notifikasi=%d puncak_kirim=%d puncak_koneksi_db=%d", jumlah, puncakKirim.Load(), dbTiruan.puncak.Load())
}

func catatPuncak(puncak *atomic.Int32, n int32) {
	for {
		p := puncak.Load()
		if n <= p || puncak.CompareAndSwap(p, n) {
			return
		}
	}
}

type koneksiTiruan struct {
	buka, puncak atomic.Int32

	mu    sync.Mutex
	akhir map[int64][2]string 
}

func (k *koneksiTiruan) statusAkhir() map[int64][2]string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.akhir
}

func (k *koneksiTiruan) Connect(context.Context) (driver.Conn, error) {
	catatPuncak(&k.puncak, k.buka.Add(1))
	return k, nil
}

func (k *koneksiTiruan) Driver() driver.Driver { return nil }

func (k *koneksiTiruan) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("tidak didukung")
}

func (k *koneksiTiruan) Begin() (driver.Tx, error) { return nil, errors.New("tidak didukung") }

func (k *koneksiTiruan) Close() error {
	k.buka.Add(-1)
	return nil
}

func (k *koneksiTiruan) ExecContext(_ context.Context, _ string, args []driver.NamedValue) (driver.Result, error) {
	time.Sleep(2 * time.Millisecond)
	if len(args) == 4 && args[2].Value == "DIPROSES" {
		k.mu.Lock()
		if k.akhir == nil {
			k.akhir = map[int64][2]string{}
		}
		k.akhir[args[1].Value.(int64)] = [2]string{args[0].Value.(string), args[3].Value.(string)}
		k.mu.Unlock()
	}
	return driver.RowsAffected(1), nil
}
