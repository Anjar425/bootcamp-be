package controller

import (
	"net/http"

	"go-stok/service"
)

type WorkOrderController struct {
	svc *service.WorkOrderService
}

func NewWorkOrderController(svc *service.WorkOrderService) *WorkOrderController {
	return &WorkOrderController{svc: svc}
}

func (c *WorkOrderController) HandleGetWorkOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")
	http.Error(w, `{"message":"belum diimplementasikan"}`, http.StatusNotImplemented)
}

func (c *WorkOrderController) HandlePutWorkOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")
	http.Error(w, `{"message":"belum diimplementasikan"}`, http.StatusNotImplemented)
}
