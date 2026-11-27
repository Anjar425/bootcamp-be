package service

import (
	"context"
	"go-stok/model"
	"go-stok/repository"
	"math"
	"strconv"
)

type WorkOrderService struct {
	repo *repository.WorkOrderRepository
}

func NewWorkOrderService(repo *repository.WorkOrderRepository) *WorkOrderService {
	return &WorkOrderService{repo: repo}
}

func (s *WorkOrderService) GetWorkOrderByIdServices(ctx context.Context, id *int) (*model.WorkOrderResp, error) {
	if id == nil {
		return nil, model.WOErrInvalidKode
	}

	hasil, err := s.repo.GetWorkOrderById(ctx, id)
	if err != nil {
		return nil, err
	}

	if hasil == nil {
		return nil, model.WOErrNotFound
	}

	var biayaEstimasi *string
	if hasil.BiayaEstimasi.Valid {
		biayaEstimasi = &hasil.BiayaEstimasi.String
	}

	woTotalBiaya := 0.0
	if hasil.BiayaEstimasi.Valid {
		biaya, err := strconv.ParseFloat(hasil.BiayaEstimasi.String, 64)
		if err != nil {
			return nil, err
		}

		woTotalBiaya = biaya
	}
	woTotalBiaya = math.Round(woTotalBiaya/1000) * 1000

	response := model.WorkOrderResp{
		ID:              hasil.ID,
		NoWO:            hasil.NoWO,
		AsetID:          hasil.AsetID,
		LokasiID:        hasil.LokasiID,
		JenisWO:         hasil.JenisWO,
		Status:          hasil.Status,
		Prioritas:       hasil.Prioritas,
		StatusAset:      hasil.StatusAset,
		TglRencana:      hasil.TglRencana,
		TglPerawatan:    hasil.TglPerawatan,
		TeknisiID:       hasil.TeknisiID,
		BiayaEstimasi:   biayaEstimasi,
		Keterangan:      hasil.Keterangan,
		DibuatPada:      hasil.DibuatPada,
		DitutupPada:     hasil.DitutupPada,
		DiubahPada:      hasil.DiubahPada,
		TglPerawatanTgl: hasil.TglPerawatanTgl,
		TotalBiaya:      woTotalBiaya,
	}

	return &response, nil
}

func (s *WorkOrderService) UpdateWorkOrderByIdServices(ctx context.Context, id *int, req model.WorkOrderUpdateReq) (*model.WorkOrderResp, error) {
	if id == nil {
		return nil, model.WOErrInvalidKode
	}

	old, err := s.repo.GetWorkOrderById(ctx, id)
	if err != nil {
		return nil, err
	}

	newStatus := old.Status
	if req.Status != nil {
		newStatus = req.Status
	}
	newDate := old.TglRencana
	if req.TglRencana != nil {
		newDate = req.TglRencana
	}
	newTech := old.TeknisiID
	if req.TeknisiID != nil {
		newTech = req.TeknisiID
	}
	
	req.Status = statusAfterUpdate(old.Status, newStatus, old.TglRencana, newDate, old.TeknisiID, newTech)

	success, err := s.repo.PutWorkOrderById(
		ctx,
		id,
		req,
	)

	if err != nil || success == false {
		return nil, err
	}

	return s.GetWorkOrderByIdServices(ctx, id)
}
