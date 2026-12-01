package service

import "go-stok/repository"

type WorkOrderService struct {
	repo *repository.WorkOrderRepository
}

func NewWorkOrderService(repo *repository.WorkOrderRepository) *WorkOrderService {
	return &WorkOrderService{repo: repo}
}
