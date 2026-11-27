package controller

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"go-stok/model"
	"go-stok/service"
)

type WorkOrderController struct {
	svc *service.WorkOrderService
}

func NewWorkOrderController(svc *service.WorkOrderService) *WorkOrderController {
	return &WorkOrderController{svc: svc}
}

func (c *WorkOrderController) HandleGetWorkOrder(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid Kode Work Order",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")

	hasil, err := c.svc.GetWorkOrderByIdServices(r.Context(), &id)
	if err != nil {
		if errors.Is(err, model.WOErrInvalidKode) {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"message": "Invalid Kode Work Order",
			})
			return
		}
		if errors.Is(err, model.WOErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"message": "Work Order tidak ditemukan",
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

func (c *WorkOrderController) HandlePutWorkOrder(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "Invalid Kode Work Order",
		})
		return
	}

	var req model.WorkOrderUpdateReq
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) 
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Invalid request body"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Backend", "go")

	hasil, err := c.svc.UpdateWorkOrderByIdServices(r.Context(), &id, req)
	if err != nil {
		if errors.Is(err, model.WOErrInvalidKode) {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"message": "Invalid Kode Work Order",
			})
			return
		}
		if errors.Is(err, model.WOErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"message": "Work Order tidak ditemukan",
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
