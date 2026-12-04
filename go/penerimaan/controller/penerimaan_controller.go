package controller

import (
	"encoding/json"
	"errors"
	"net/http"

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
	if q := r.URL.Query(); q.Has("limit") {
		limit = service.PHPInt(service.CleanInput(q.Get("limit")))
	}
	limit = min(limit, 200)

	hasil, err := c.svc.Daftar(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Terjadi kesalahan server")
		return
	}

	_ = json.NewEncoder(w).Encode(hasil)
}

func (c *PenerimaanController) SimpanPenerimaan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")

	// Body yang bukan JSON dianggap kosong, seperti Laravel.
	var input map[string]any
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	_ = dec.Decode(&input)

	resp, err := c.svc.Simpan(r.Context(), input)
	if err != nil {
		var errVal service.ErrValidasi
		if errors.As(err, &errVal) {
			writeError(w, http.StatusUnprocessableEntity, errVal.Pesan)
			return
		}
		writeError(w, http.StatusInternalServerError, "Terjadi kesalahan server")
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}
