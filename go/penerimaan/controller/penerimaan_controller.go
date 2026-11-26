package controller

import (
	"encoding/json"
	"errors"
	"net/http"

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
	hasil, err := c.svc.Daftar()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")
	_ = json.NewEncoder(w).Encode(hasil)
}

func (c *PenerimaanController) SimpanPenerimaan(w http.ResponseWriter, r *http.Request) {
	var req model.PenerimaanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "payload tidak valid", http.StatusBadRequest)
		return
	}

	resp, err := c.svc.Simpan(req)
	if err != nil {
		var errVal service.ErrValidasi
		if errors.As(err, &errVal) {
			http.Error(w, errVal.Error(), http.StatusUnprocessableEntity)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}
