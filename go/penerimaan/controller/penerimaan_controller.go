package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"go-penerimaan/model"
	"go-penerimaan/service"
)

type PenerimaanController struct {
	svc *service.PenerimaanService
}

func NewPenerimaanController(svc *service.PenerimaanService) *PenerimaanController {
	return &PenerimaanController{svc: svc}
}

func (c *PenerimaanController) DaftarPenerimaan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")

	limit := 50
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if v, err := strconv.Atoi(lStr); err == nil && v > 0 && v <= 500 {
			limit = v
		}
	}

	hasil, err := c.svc.Daftar(r.Context(), limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Terjadi kesalahan server"})
		return
	}

	_ = json.NewEncoder(w).Encode(hasil)
}

func (c *PenerimaanController) SimpanPenerimaan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")

	var req model.PenerimaanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		status, pesan := http.StatusUnprocessableEntity, "Item penerimaan wajib diisi"

		var errTipe *json.UnmarshalTypeError
		if errors.As(err, &errTipe) && errTipe.Field != "" && errTipe.Field != "items" {
			status = http.StatusBadRequest
			pesan = "Tipe data " + errTipe.Field + " tidak valid"
		}

		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": pesan})
		return
	}

	resp, err := c.svc.Simpan(r.Context(), req)
	if err != nil {
		status, pesan := http.StatusInternalServerError, "Terjadi kesalahan server"

		var errVal service.ErrValidasi
		if errors.As(err, &errVal) {
			status, pesan = http.StatusUnprocessableEntity, errVal.Pesan
		}

		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": pesan})
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}
