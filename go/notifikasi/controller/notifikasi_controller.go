package controller

import (
	"net/http"

	"go-notifikasi/service"
)

type NotifikasiController struct {
	svc *service.NotifikasiService
}

func NewNotifikasiController(svc *service.NotifikasiService) *NotifikasiController {
	return &NotifikasiController{svc: svc}
}

func (c *NotifikasiController) HandleProses(w http.ResponseWriter, r *http.Request) {
	if err := c.svc.ProsesPeriode(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"status":"diproses"}`))
}
