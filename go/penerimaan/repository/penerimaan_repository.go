package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"go-penerimaan/model"

	"github.com/lib/pq"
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

func (r *PenerimaanRepository) CheckKodeBarang(ctx context.Context, ids []int) (map[int]bool, error) {
	ada := make(map[int]bool)

	rows, err := r.DB.QueryContext(ctx, `
		SELECT id 
		FROM barang 
		WHERE id = ANY($1)
	`, pq.Array(ids))

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ada[id] = true
	}

	return ada, rows.Err()
}

func (r *PenerimaanRepository) CheckVendor(ctx context.Context, vendorId int) (bool, error) {
	query := `SELECT EXISTS (
        SELECT 1 FROM vendor WHERE id = $1
    )`

	var exists bool

	err := r.DB.QueryRowContext(ctx, query, vendorId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PenerimaanRepository) CheckGudang(ctx context.Context, gudangId int) (bool, error) {
	query := `SELECT EXISTS (
        SELECT 1 FROM gudang WHERE id = $1
    )`

	var exists bool

	err := r.DB.QueryRowContext(ctx, query, gudangId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PenerimaanRepository) InsertPenerimaan(ctx context.Context, req model.PenerimaanRequest, tgl time.Time, ids []int) (int, string, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, "", err
	}
	defer tx.Rollback()

	var id int
	if err := tx.QueryRowContext(ctx, `SELECT nextval('penerimaan_id_seq')`).Scan(&id); err != nil {
		return 0, "", err
	}

	noDok := req.NoDok
	if noDok == "" {
		noDok = fmt.Sprintf("PNR/%s/%06d", time.Now().Format("0601"), id)
	}

	if err := r.InsertHeader(ctx, tx, id, noDok, *req.VendorID, *req.GudangID, tgl, req.Ket); err != nil {
		return 0, "", err
	}

	for i, it := range req.Items {
		jumlah, harga := "0", "0"
		if it.Jumlah != nil {
			j, _ := it.Jumlah.Float64()
			jumlah = strconv.FormatFloat(j, 'g', 14, 64)
		}
		if it.Harga != nil {
			h, _ := it.Harga.Float64()
			harga = strconv.FormatFloat(h, 'g', 14, 64)
		}

		if err := r.InsertDetail(ctx, tx, id, ids[i], jumlah, harga); err != nil {
			return 0, "", err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, "", err
	}
	return id, noDok, nil
}

func (r *PenerimaanRepository) InsertHeader(ctx context.Context, tx *sql.Tx, id int, noDok string, vendorID, gudangID int, tgl time.Time, ket *string) error {
	query := `
		INSERT INTO penerimaan 
			(id, no_dok, vendor_id, gudang_id, tgl, sts, ket) 
		VALUES ($1, $2, $3, $4, $5, 'S', $6)
	`

	_, err := tx.ExecContext(ctx, query,
		id, noDok, vendorID, gudangID, tgl, ket,
	)
	return err
}

func (r *PenerimaanRepository) InsertDetail(ctx context.Context, tx *sql.Tx, penerimaanID, barangID int, jumlah, harga string) error {
	query := `
        INSERT INTO penerimaan_detail
            (penerimaan_id, kd_brg, jumlah, harga)
        VALUES ($1, $2, $3, $4)
    `

	_, err := tx.ExecContext(ctx, query, penerimaanID, barangID, jumlah, harga)
	return err
}
