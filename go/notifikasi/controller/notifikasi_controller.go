package controller

import (
	"errors"
	"net/http"

	"go-notifikasi/model"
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
		status := http.StatusInternalServerError
		if errors.Is(err, model.ErrSedangBerhenti) {
			status = http.StatusServiceUnavailable
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"status":"diproses"}`))
}
