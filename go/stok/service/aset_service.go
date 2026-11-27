package service

import (
	"context"
	"database/sql"

	"go-stok/model"
	"go-stok/repository"
)

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	return &ns.String
}

type AsetService struct {
	repo *repository.AsetRepository
}

func NewAsetService(repo *repository.AsetRepository) *AsetService {
	return &AsetService{repo: repo}
}

func (s *AsetService) DaftarAset(ctx context.Context, limit int) ([]model.AsetResp, int, error) {
	queryCount := 1
	rows, err := s.repo.DaftarAset(ctx, limit)
	if err != nil {
		return nil, queryCount, err
	}

	hasil := make([]model.AsetResp, 0, len(rows))
	for _, row := range rows {
		// var kategori, lokasi, woTerakhir *string
		// if row.IDKat.Valid {
		// 	queryCount++
		// 	if k, err := s.repo.NamaKategori(ctx, row.IDKat.Int64); err == nil {
		// 		kategori = k
		// 	}
		// }
		// if row.LokasiID.Valid {
		// 	queryCount++
		// 	if l, err := s.repo.NamaLokasi(ctx, row.LokasiID.Int64); err == nil {
		// 		lokasi = l
		// 	}
		// }
		// queryCount++
		// if wo, err := s.repo.WOTerakhir(ctx, row.ID); err == nil {
		// 	woTerakhir = wo
		// }

		hasil = append(hasil, model.AsetResp{
			ID:         row.ID,
			KdAst:      row.KdAst,
			Nama:       row.Nama,
			Status:     row.Status,
			Kategori:   nullStringPtr(row.Kategori),
			Lokasi:     nullStringPtr(row.Lokasi),
			WOTerakhir: nullStringPtr(row.WOTerakhir),
		})
	}

	return hasil, queryCount, nil
}
