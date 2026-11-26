package service

import "go-ekspor/repository"

type EksporService struct {
	repo *repository.EksporRepository
}

func NewEksporService(repo *repository.EksporRepository) *EksporService {
	return &EksporService{repo: repo}
}
