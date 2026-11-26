package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type kirimReq struct {
	Untuk string `json:"untuk"`
	Pesan string `json:"pesan"`
}

type modeReq struct {
	Mati         bool   `json:"mati"`
	DelayMs      int    `json:"delay_ms"`
	PrefixLambat string `json:"prefix_lambat"`
	PrefixTolak  string `json:"prefix_tolak"`
}

type gateway struct {
	mu           sync.RWMutex
	mati         bool
	delayMs      int
	prefixLambat string
	prefixTolak  string
	totalReq     atomic.Int64
	dibatalkan   atomic.Int64
	terkirim     map[string]int
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	gw := &gateway{
		prefixTolak: "tolak@",
		terkirim:    make(map[string]int),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /kirim", gw.handleKirim)
	mux.HandleFunc("POST /admin/mode", gw.handleMode)
	mux.HandleFunc("GET /admin/statistik", gw.handleStatistik)
	mux.HandleFunc("POST /admin/reset", gw.handleReset)

	log.Printf("gateway-email berjalan di :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func (g *gateway) handleKirim(w http.ResponseWriter, r *http.Request) {
	g.totalReq.Add(1)

	var req kirimReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "payload tidak valid", http.StatusBadRequest)
		return
	}

	g.mu.RLock()
	mati := g.mati
	delayMs := g.delayMs
	prefixLambat := g.prefixLambat
	prefixTolak := g.prefixTolak
	g.mu.RUnlock()

	if mati {
		http.Error(w, "gateway tidak tersedia", http.StatusServiceUnavailable)
		return
	}
	if delayMs > 0 && (prefixLambat == "" || strings.HasPrefix(req.Untuk, prefixLambat)) {
		select {
		case <-time.After(time.Duration(delayMs) * time.Millisecond):
		case <-r.Context().Done():
			// klien menyerah (timeout/cancel) sebelum gateway menjawab
			g.dibatalkan.Add(1)
			return
		}
	}
	if prefixTolak != "" && strings.HasPrefix(req.Untuk, prefixTolak) {
		http.Error(w, "alamat ditolak gateway", http.StatusUnprocessableEntity)
		return
	}

	g.mu.Lock()
	g.terkirim[req.Untuk]++
	g.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (g *gateway) handleMode(w http.ResponseWriter, r *http.Request) {
	var req modeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "payload tidak valid", http.StatusBadRequest)
		return
	}
	g.mu.Lock()
	g.mati = req.Mati
	g.delayMs = req.DelayMs
	g.prefixLambat = req.PrefixLambat
	if req.PrefixTolak != "" {
		g.prefixTolak = req.PrefixTolak
	}
	g.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (g *gateway) handleStatistik(w http.ResponseWriter, r *http.Request) {
	g.mu.RLock()
	salinan := make(map[string]int, len(g.terkirim))
	for k, v := range g.terkirim {
		salinan[k] = v
	}
	g.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"total_request": g.totalReq.Load(),
		"dibatalkan":    g.dibatalkan.Load(),
		"terkirim":      salinan,
	})
}

func (g *gateway) handleReset(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	g.mati = false
	g.delayMs = 0
	g.prefixLambat = ""
	g.prefixTolak = "tolak@"
	g.terkirim = make(map[string]int)
	g.totalReq.Store(0)
	g.dibatalkan.Store(0)
	g.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
