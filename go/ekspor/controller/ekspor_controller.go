package controller

import (
	"net/http"

	"go-ekspor/service"
)

type EksporController struct {
	svc *service.EksporService
}

func NewEksporController(svc *service.EksporService) *EksporController {
	return &EksporController{svc: svc}
}

func (c *EksporController) HandleEksporMutasi(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "belum diimplementasikan", http.StatusNotImplemented)
}
