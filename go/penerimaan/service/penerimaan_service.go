package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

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

func (s *PenerimaanService) Simpan(ctx context.Context, input map[string]any) (model.PenerimaanCreateResponse, error) {
	input, _ = CleanInput(input).(map[string]any)

	items, ok := input["items"].([]any)
	if !ok || len(items) == 0 {
		return model.PenerimaanCreateResponse{}, ErrValidasi{Pesan: "Item penerimaan wajib diisi"}
	}

	p := repository.NewPenerimaan{
		VendorID: PHPInt(input["vendor_id"]),
		GudangID: PHPInt(input["gudang_id"]),
		Tgl:      time.Now().Format("2006-01-02"),
	}
	if v, ok := input["tgl"]; ok {
		p.Tgl = NormalizeDate(PHPString(v))
	}
	if v, ok := input["no_dok"]; ok {
		noDok := PHPString(v)
		p.NoDok = &noDok
	}
	if v := input["ket"]; v != nil {
		ket := PHPString(v)
		p.Ket = &ket
	}

	for _, it := range items {
		item, _ := it.(map[string]any)
		kdBrg, ok := item["kd_brg"]
		if !ok {
			p.Items = append(p.Items, repository.NewItem{Invalid: true})
			continue
		}
		p.Items = append(p.Items, repository.NewItem{
			KdBrg:  PHPInt(kdBrg),
			Jumlah: stringOr(item["jumlah"], "0"),
			Harga:  stringOr(item["harga"], "0"),
		})
	}

	hasil, err := s.penerimaanRepo.InsertPenerimaan(ctx, p)
	if err != nil {
		return model.PenerimaanCreateResponse{}, err
	}

	return model.PenerimaanCreateResponse{
		ID:         hasil.ID,
		NoDok:      hasil.NoDok,
		VendorID:   p.VendorID,
		GudangID:   p.GudangID,
		Tgl:        hasil.Tgl,
		Sts:        "S",
		Total:      hasil.Total,
		DibuatPada: time.Now().Format("2006-01-02T15:04:05-07:00"),
	}, nil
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
			Sts:      strings.TrimSpace(row.Sts),
			Ket:      nullStringPtr(row.Ket),
			Total:    row.Total,
		})
	}
	return hasil
}

func CleanInput(v any) any {
	switch x := v.(type) {
	case string:
		x = strings.TrimSpace(x)
		if x == "" {
			return nil
		}
		return x
	case map[string]any:
		for k, val := range x {
			x[k] = CleanInput(val)
		}
	case []any:
		for i, val := range x {
			x[i] = CleanInput(val)
		}
	}
	return v
}

var dmyDate = regexp.MustCompile(`^(\d{2})/(\d{2})/(\d{4})$`)

func NormalizeDate(s string) string {
	m := dmyDate.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	d, _ := strconv.Atoi(m[1])
	mon, _ := strconv.Atoi(m[2])
	y, _ := strconv.Atoi(m[3])
	return time.Date(y, time.Month(mon), d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

var leadingNumber = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?`)

func PHPInt(v any) int {
	switch x := v.(type) {
	case string:
		f, _ := strconv.ParseFloat(leadingNumber.FindString(x), 64)
		return int(f)
	case json.Number:
		f, _ := x.Float64()
		return int(f)
	case bool:
		if x {
			return 1
		}
	}
	return 0
}

func PHPString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		if !strings.ContainsAny(string(x), ".eE") {
			return string(x)
		}
		f, _ := x.Float64()
		return strconv.FormatFloat(f, 'f', -1, 64)
	case bool:
		if x {
			return "1"
		}
		return ""
	}
	return fmt.Sprint(v)
}

func stringOr(v any, def string) string {
	if v == nil {
		return def
	}
	return PHPString(v)
}
