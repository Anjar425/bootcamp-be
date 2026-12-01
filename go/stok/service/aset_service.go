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

type asetRepo interface {
	DaftarAset(ctx context.Context, limit int) ([]model.AsetRow, error)
}

type AsetService struct {
	repo asetRepo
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

	return asetMapping(rows), queryCount, nil
}

func asetMapping(rows []model.AsetRow) []model.AsetResp {
	hasil := make([]model.AsetResp, 0, len(rows))
	for _, row := range rows {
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
	return hasil
}
