package service

import (
	"context"
	"encoding/csv"
	"io"

	"go-ekspor/model"
	"go-ekspor/repository"
)

var CSVHeader = []string{"id", "barang_id", "gudang_id", "tgl", "jenis", "jumlah", "harga", "ref_tipe", "ref_id"}

type EksporService struct {
	repo *repository.EksporRepository
}

func NewEksporService(repo *repository.EksporRepository) *EksporService {
	return &EksporService{repo: repo}
}

func (s *EksporService) WriteCSV(ctx context.Context, w io.Writer, start, end string) error {
	cw := csv.NewWriter(w)
	cw.Write(CSVHeader)
	err := s.repo.StreamMutations(ctx, start, end, func(m model.Mutasi) error {
		return cw.Write(FormatRow(m))
	})
	cw.Flush()
	if err != nil {
		return err
	}
	return cw.Error()
}

func FormatRow(m model.Mutasi) []string {
	return []string{m.ID, m.BarangID, m.GudangID, m.Tgl, m.Jenis, m.Jumlah, m.Harga, m.RefTipe, m.RefID}
}