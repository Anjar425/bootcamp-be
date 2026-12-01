package service

import (
	"fmt"
	"math"
	"time"

	"go-penerimaan/model"
	"go-penerimaan/repository"
)

type ErrValidasi struct {
	Pesan string
}

func (e ErrValidasi) Error() string {
	return e.Pesan
}

type PenerimaanService struct {
	penerimaanRepo *repository.PenerimaanRepository
	saldoRepo      *repository.SaldoRepository
}

func NewPenerimaanService(penerimaanRepo *repository.PenerimaanRepository, saldoRepo *repository.SaldoRepository) *PenerimaanService {
	return &PenerimaanService{
		penerimaanRepo: penerimaanRepo,
		saldoRepo:      saldoRepo,
	}
}

func (s *PenerimaanService) Daftar() ([]model.PenerimaanResponse, error) {
	return s.penerimaanRepo.Daftar()
}

func (s *PenerimaanService) Simpan(req model.PenerimaanRequest) (model.PenerimaanResponse, error) {
	if len(req.Items) == 0 {
		return model.PenerimaanResponse{}, ErrValidasi{Pesan: "item penerimaan wajib diisi"}
	}

	tgl, err := time.Parse("2006-01-02", req.Tgl)
	if err != nil {
		tgl = time.Now()
	}

	if req.NoDok == "" {
		req.NoDok = fmt.Sprintf("PNR/%s/%d", time.Now().Format("0601"), time.Now().UnixNano()%1000000)
	}

	id, err := s.penerimaanRepo.InsertHeader(req.NoDok, req.VendorID, req.GudangID, tgl, req.Ket)
	if err != nil {
		return model.PenerimaanResponse{}, err
	}

	for _, it := range req.Items {
		if it.Jumlah <= 0 {
			return model.PenerimaanResponse{}, ErrValidasi{Pesan: "jumlah harus positif"}
		}
		if err := s.penerimaanRepo.InsertDetail(id, it.KdBrg, it.Jumlah, it.Harga); err != nil {
			return model.PenerimaanResponse{}, err
		}
		if err := s.saldoRepo.TambahSaldo(it.KdBrg, req.GudangID, it.Jumlah); err != nil {
			return model.PenerimaanResponse{}, err
		}
	}

	return model.PenerimaanResponse{
		ID:       id,
		NoDok:    req.NoDok,
		VendorID: req.VendorID,
		GudangID: req.GudangID,
		Tgl:      tgl,
		Sts:      "S",
		Ket:      req.Ket,
		Total:    s.HitungTotal(req.Items),
	}, nil
}

func (s *PenerimaanService) HitungTotal(items []model.ItemPermintaan) float64 {
	var total float64
	for _, it := range items {
		total += it.Jumlah * it.Harga
	}
	return math.Round(total)
}
