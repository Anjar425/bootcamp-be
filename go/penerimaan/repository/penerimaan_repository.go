package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-penerimaan/model"
)

type PenerimaanRepository struct {
	DB *sql.DB
}

func NewPenerimaanRepository(db *sql.DB) *PenerimaanRepository {
	return &PenerimaanRepository{DB: db}
}

func (r *PenerimaanRepository) Daftar(ctx context.Context, limit int) ([]model.PenerimaanRow, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT p.id, p.no_dok, p.vendor_id, p.gudang_id, p.tgl, p.sts, p.ket,
		       COALESCE(SUM(COALESCE(d.jumlah, d.jml) * d.harga), 0)::numeric(16,2) AS total
		FROM penerimaan p
		LEFT JOIN penerimaan_detail d ON d.penerimaan_id = p.id
		GROUP BY p.id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]model.PenerimaanRow, 0)
	for rows.Next() {
		var p model.PenerimaanRow
		if err := rows.Scan(&p.ID, &p.NoDok, &p.VendorID, &p.GudangID, &p.Tgl, &p.Sts, &p.Ket, &p.Total); err != nil {
			return nil, err
		}
		hasil = append(hasil, p)
	}
	return hasil, rows.Err()
}

type NewItem struct {
	KdBrg   int
	Jumlah  string
	Harga   string
	Invalid bool
}

type NewPenerimaan struct {
	NoDok    *string
	VendorID int
	GudangID int
	Tgl      string
	Ket      *string
	Items    []NewItem
}

type SavedPenerimaan struct {
	ID    int
	NoDok string
	Tgl   string
	Total string
}

func (r *PenerimaanRepository) InsertPenerimaan(ctx context.Context, p NewPenerimaan) (SavedPenerimaan, error) {
	var hasil SavedPenerimaan

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return hasil, err
	}
	defer tx.Rollback()

	if err := tx.QueryRowContext(ctx, `SELECT nextval('penerimaan_id_seq')`).Scan(&hasil.ID); err != nil {
		return hasil, err
	}

	hasil.NoDok = fmt.Sprintf("PNR/%s/%06d", time.Now().Format("0601"), hasil.ID)
	if p.NoDok != nil {
		hasil.NoDok = *p.NoDok
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO penerimaan (id, no_dok, vendor_id, gudang_id, tgl, sts, ket)
		VALUES ($1, $2, $3, $4, $5, 'S', $6)
		RETURNING to_char(tgl, 'DD/MM/YYYY')
	`, hasil.ID, hasil.NoDok, p.VendorID, p.GudangID, p.Tgl, p.Ket).Scan(&hasil.Tgl)
	if err != nil {
		return hasil, err
	}

	hasil.Total = "0.00"
	for i, it := range p.Items {
		if it.Invalid {
			return hasil, fmt.Errorf("item %d tanpa kd_brg", i)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO penerimaan_detail (penerimaan_id, kd_brg, jumlah, harga)
			VALUES ($1, $2, $3, $4)
		`, hasil.ID, it.KdBrg, it.Jumlah, it.Harga); err != nil {
			return hasil, err
		}
		err := tx.QueryRowContext(ctx,
			`SELECT ($1::numeric + ($2::numeric * $3::numeric)::numeric(16,2))::numeric(16,2)`,
			hasil.Total, it.Jumlah, it.Harga,
		).Scan(&hasil.Total)
		if err != nil {
			return hasil, err
		}
	}

	return hasil, tx.Commit()
}
