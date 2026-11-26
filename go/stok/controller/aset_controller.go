package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go-stok/service"
)

type AsetController struct {
	svc *service.AsetService
}

func NewAsetController(svc *service.AsetService) *AsetController {
	return &AsetController{svc: svc}
}

func (c *AsetController) HandleDaftarAset(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if v, err := strconv.Atoi(lStr); err == nil && v > 0 && v <= 500 {
			limit = v
		}
	}

	hasil, queryCount, err := c.svc.DaftarAset(r.Context(), limit)
	if err != nil {
		http.Error(w, `{"message":"gagal memuat aset"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")
	w.Header().Set("X-Query-Count", strconv.Itoa(queryCount))
	_ = json.NewEncoder(w).Encode(hasil)
}
