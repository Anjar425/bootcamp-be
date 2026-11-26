package service

import (
	"context"
	"net/http"

	"go-stok/model"
	"go-stok/repository"
)

type StokService struct {
	repo        *repository.StokRepository
	upstreamURL string
}

func NewStokService(repo *repository.StokRepository, upstreamURL string) *StokService {
	return &StokService{
		repo:        repo,
		upstreamURL: upstreamURL,
	}
}

func (s *StokService) Ringkasan(ctx context.Context) model.RingkasanResp {
	if s.upstreamURL != "" {
		resp, err := http.Get(s.upstreamURL + "/ringkasan")
		if err == nil {
			resp.Body.Close()
		}
	}

	totalBarang, _ := s.repo.HitungBarangAktif(ctx)
	return model.RingkasanResp{
		TotalBarang: totalBarang,
	}
}

func (s *StokService) GetBarang(ctx context.Context, kd_brg string) (*model.BarangResp, error) {	
	if kd_brg == "" {
		return nil, model.ErrInvalidKode
	}

	hasil , err :=  s.repo.GetBarang(ctx, kd_brg)
	if err != nil {
		return nil, err
	}

	if hasil == nil {
		return nil, model.ErrNotFound
	}

	response := model.BarangResp{
		KdBrg: hasil.KdBrg,
		Nama: hasil.Nama,
		Satuan: hasil.Satuan,
		Qty: hasil.Qty,
		QtyPcs: hasil.QtyPcs,
	}

	return &response, nil 
}