package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-stok/model"
	"go-stok/service"
)

type StokController struct {
	svc *service.StokService
}

func NewStokController(svc *service.StokService) *StokController {
	return &StokController{svc: svc}
}

func (c *StokController) HandleCekStok(w http.ResponseWriter, r *http.Request) {
	kdBrg := r.PathValue("kd_brg")

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")

	hasil, err := c.svc.GetBarang(r.Context(), kdBrg)

	if err != nil {
		if errors.Is(err, model.ErrInvalidKode) {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"message": "Invalid Kode Barang",
			})
			return
		}
		if errors.Is(err, model.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"message": "Barang tidak ditemukan",
			})
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "Terjadi kesalahan server",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(hasil)
}

func (c *StokController) HandleRingkasan(w http.ResponseWriter, r *http.Request) {
	hasil := c.svc.Ringkasan(r.Context())

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")
	_ = json.NewEncoder(w).Encode(hasil)
}
