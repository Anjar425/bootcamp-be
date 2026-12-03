package controller

import (
	"log"
	"net/http"
	"time"

	"go-ekspor/service"
)

type EksporController struct {
	svc *service.EksporService
}

func NewEksporController(svc *service.EksporService) *EksporController {
	return &EksporController{svc: svc}
}

func (c *EksporController) HandleEksporMutasi(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("awal")
	if start == "" {
		start = time.Now().Format("2006") + "-01-01"
	}
	end := r.URL.Query().Get("akhir")
	if end == "" {
		end = time.Now().Format("2006-01-02")
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="mutasi_stok.csv"`)
	w.Header().Set("X-Backend", "go")

	if err := c.svc.WriteCSV(r.Context(), w, start, end); err != nil {
		log.Printf("ekspor mutasi %s..%s gagal: %v", start, end, err)
	}
}
