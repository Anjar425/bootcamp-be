// Layanan ringkasan gudang pusat tiruan. Dipanggil go-stok lewat
// UPSTREAM_RINGKASAN_URL.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

type server struct {
	delayMS atomic.Int64
}

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/_fault", s.handleFault)
	mux.HandleFunc("GET /ringkasan", s.handleRingkasan)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

func (s *server) handleFault(w http.ResponseWriter, r *http.Request) {
	if raw := r.URL.Query().Get("delay_ms"); raw != "" {
		ms, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || ms < 0 {
			http.Error(w, `{"message":"delay_ms harus bilangan >= 0"}`, http.StatusBadRequest)
			return
		}
		s.delayMS.Store(ms)
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"delay_ms":%d}`, s.delayMS.Load())
}

func (s *server) handleRingkasan(w http.ResponseWriter, r *http.Request) {
	if ms := s.delayMS.Load(); ms > 0 {
		select {
		case <-time.After(time.Duration(ms) * time.Millisecond):
		case <-r.Context().Done():
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok","stok_kritis":3,"gudang_aktif":4}`))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8095"
	}
	s := &server{}
	log.Printf("upstream-ringkasan berjalan di :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, s.routes()))
}
