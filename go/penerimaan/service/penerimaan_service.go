package service

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go-penerimaan/model"
	"go-penerimaan/repository"
)

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	return &ns.String
}

func dateFormat(date time.Time) string {
	return date.Format("02/01/2006")
}

type ErrValidasi struct {
	Pesan string
}

func (e ErrValidasi) Error() string {
	return e.Pesan
}

type PenerimaanService struct {
	penerimaanRepo *repository.PenerimaanRepository
}

func NewPenerimaanService(penerimaanRepo *repository.PenerimaanRepository) *PenerimaanService {
	return &PenerimaanService{penerimaanRepo: penerimaanRepo}
}

func (s *PenerimaanService) Daftar(ctx context.Context, limit int) ([]model.PenerimaanResponse, error) {
	rows, err := s.penerimaanRepo.Daftar(ctx, limit)
	if err != nil {
		return nil, err
	}

	return penerimaanMapping(rows), nil
}

func (s *PenerimaanService) Simpan(ctx context.Context, req model.PenerimaanRequest) (model.PenerimaanCreateResponse, error) {
	if err := s.ValidateVendor(ctx, req.VendorID); err != nil {
		return model.PenerimaanCreateResponse{}, err
	}
	if err := s.ValidateGudang(ctx, req.GudangID); err != nil {
		return model.PenerimaanCreateResponse{}, err
	}
	tgl, err := ParseTanggal(&req.Tgl)
	if err != nil {
		return model.PenerimaanCreateResponse{}, err
	}
	if req.Ket != nil && utf8.RuneCountInString(*req.Ket) > 200 {
		return model.PenerimaanCreateResponse{}, ErrValidasi{Pesan: "Keterangan maksimal 200 karakter."}
	}
	if err := s.ValidateItems(req.Items); err != nil {
		return model.PenerimaanCreateResponse{}, err
	}

	for _, item := range req.Items {
		if err := s.ValidateItemBarang(item); err != nil {
			return model.PenerimaanCreateResponse{}, err
		}
		if err := s.ValidateItemJumlah(item); err != nil {
			return model.PenerimaanCreateResponse{}, err
		}
		if err := s.ValidateItemHarga(item); err != nil {
			return model.PenerimaanCreateResponse{}, err
		}
	}

	ids, err := s.petaBarang(ctx, req.Items)
	if err != nil {
		return model.PenerimaanCreateResponse{}, err
	}

	id, noDok, err := s.penerimaanRepo.InsertPenerimaan(ctx, req, tgl, ids)
	if err != nil {
		return model.PenerimaanCreateResponse{}, err
	}

	return model.PenerimaanCreateResponse{
		ID:         id,
		NoDok:      noDok,
		VendorID:   *req.VendorID,
		GudangID:   *req.GudangID,
		Tgl:        dateFormat(tgl),
		Sts:        "S",
		Total:      s.HitungTotal(req.Items),
		DibuatPada: time.Now().UTC().Format("2006-01-02T15:04:05-07:00"),
	}, nil
}

func (s *PenerimaanService) HitungTotal(items []model.ItemPermintaan) string {
	total := new(big.Rat)
	for _, it := range items {
		j, _ := it.Jumlah.Float64()
		h, _ := it.Harga.Float64()

		qty, _ := new(big.Rat).SetString(strconv.FormatFloat(j, 'g', 14, 64))
		harga, _ := new(big.Rat).SetString(strconv.FormatFloat(h, 'g', 14, 64))
		sub, _ := new(big.Rat).SetString(new(big.Rat).Mul(qty, harga).FloatString(2))
		total.Add(total, sub)
	}
	return total.FloatString(2)
}

func penerimaanMapping(rows []model.PenerimaanRow) []model.PenerimaanResponse {
	hasil := make([]model.PenerimaanResponse, 0, len(rows))
	for _, row := range rows {
		hasil = append(hasil, model.PenerimaanResponse{
			ID:       row.ID,
			NoDok:    row.NoDok,
			VendorID: row.VendorID,
			GudangID: row.GudangID,
			Tgl:      dateFormat(row.Tgl),
			Sts:      row.Sts,
			Ket:      nullStringPtr(row.Ket),
			Total:    row.Total,
		})
	}
	return hasil
}

// Validator
func (s *PenerimaanService) ValidateVendor(ctx context.Context, vendorId *int) error {
	if vendorId == nil {
		return ErrValidasi{Pesan: "Vendor wajib dipilih."}
	}

	exists, err := s.penerimaanRepo.CheckVendor(ctx, *vendorId)
	if exists == false || err != nil {
		return ErrValidasi{Pesan: "Vendor tidak dikenal."}
	}

	return nil
}

func (s *PenerimaanService) ValidateGudang(ctx context.Context, gudangId *int) error {
	if gudangId == nil {
		return ErrValidasi{Pesan: "Gudang wajib dipilih."}
	}

	exists, err := s.penerimaanRepo.CheckGudang(ctx, *gudangId)
	if exists == false || err != nil {
		return ErrValidasi{Pesan: "Gudang tidak dikenal."}
	}

	return nil
}

func (s *PenerimaanService) ValidateTanggal(tgl *string) error {
	if tgl == nil {
		return ErrValidasi{Pesan: "Tanggal wajib diisi."}
	}

	if _, err := time.Parse("2006-01-02", *tgl); err != nil {
		return ErrValidasi{Pesan: "Tanggal harus berformat tahun-bulan-hari."}
	}

	return nil
}

// Validate Item
func (s *PenerimaanService) ValidateItems(items []model.ItemPermintaan) error {
	if len(items) == 0 {
		return ErrValidasi{Pesan: "Isi minimal satu baris barang."}
	}

	return nil
}

func (s *PenerimaanService) ValidateItemBarang(item model.ItemPermintaan) error {
	if item.KdBrg == nil {
		return ErrValidasi{Pesan: "Kode barang pada setiap baris wajib diisi."}
	}

	return nil
}

func (s *PenerimaanService) ValidateItemJumlah(item model.ItemPermintaan) error {
	if item.Jumlah == nil {
		return ErrValidasi{Pesan: "Jumlah pada setiap baris wajib diisi."}
	}
	j, err := item.Jumlah.Float64()
	if err != nil || j <= 0 {
		return ErrValidasi{Pesan: "Jumlah harus lebih dari 0."}
	}
	if j > 999999 {
		return ErrValidasi{Pesan: "Jumlah maksimal 999.999 per baris."}
	}
	return nil
}

func (s *PenerimaanService) ValidateItemHarga(item model.ItemPermintaan) error {
	if item.Harga == nil {
		return ErrValidasi{Pesan: "Harga pada setiap baris wajib diisi."}
	}
	h, err := item.Harga.Float64()
	if err != nil || h < 0 {
		return ErrValidasi{Pesan: "Harga harus lebih dari 0."}
	}
	if h > 999999 {
		return ErrValidasi{Pesan: "Harga maksimal 999.999 per baris."}
	}
	return nil
}

func ParseTanggal(tgl *string) (time.Time, error) {
	if tgl == nil || strings.TrimSpace(*tgl) == "" {
		return time.Time{}, ErrValidasi{Pesan: "Tanggal wajib diisi."}
	}
	for _, format := range []string{"2006-01-02", "02/01/2006"} {
		if hasil, err := time.Parse(format, *tgl); err == nil {
			return hasil, nil
		}
	}
	return time.Time{}, ErrValidasi{Pesan: "Tanggal harus berformat tahun-bulan-hari."}
}

func (s *PenerimaanService) petaBarang(ctx context.Context, items []model.ItemPermintaan) ([]int, error) {
	ids := make([]int, 0, len(items))

	for i, it := range items {
		var id int

		switch v := it.KdBrg.(type) {
		case int:
			id = v
		case float64:
			id = int(v)
			if float64(id) != v {
				return nil, ErrValidasi{Pesan: fmt.Sprintf("ID barang pada item %d harus integer", i)}
			}
		case string:
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return nil, ErrValidasi{Pesan: fmt.Sprintf("ID barang tidak valid: %s", v)}
			}
			id = n
		default:
			return nil, ErrValidasi{Pesan: fmt.Sprintf("Tipe ID barang tidak valid pada item %d", i)}
		}

		if id <= 0 {
			return nil, ErrValidasi{Pesan: "ID barang harus lebih dari 0"}
		}

		ids = append(ids, id)
	}

	ada, err := s.penerimaanRepo.CheckKodeBarang(ctx, ids)
	if err != nil {
		return nil, err
	}

	var hilang []string
	for _, id := range ids {
		if !ada[id] {
			hilang = append(hilang, strconv.Itoa(id))
		}
	}
	if len(hilang) > 0 {
		return nil, ErrValidasi{Pesan: "Kode barang tidak ditemukan: " + strings.Join(hilang, ", ")}
	}
	return ids, nil
}
