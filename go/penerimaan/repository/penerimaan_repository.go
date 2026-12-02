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

func (r *PenerimaanRepository) CheckKodeBarang(ids []int) (map[int]bool, error) {
	ada := make(map[int]bool)

	rows, err := r.DB.Query(`SELECT id FROM barang WHERE id = ANY($1)`, pq.Array(ids))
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

func (r *PenerimaanRepository) CheckVendor(vendorId int) (bool, error) {
	query := `SELECT EXISTS (
        SELECT 1 FROM vendor WHERE id = $1
    )`

	var exists bool

	err := r.DB.QueryRow(query, vendorId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PenerimaanRepository) CheckGudang(gudangId int) (bool, error) {
	query := `SELECT EXISTS (
        SELECT 1 FROM gudang WHERE id = $1
    )`

	var exists bool

	err := r.DB.QueryRow(query, gudangId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PenerimaanRepository) InsertPenerimaan(req model.PenerimaanRequest, tgl time.Time, ids []int) (int, string, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, "", err
	}
	defer tx.Rollback()

	var id int
	if err := tx.QueryRow(`SELECT nextval('penerimaan_id_seq')`).Scan(&id); err != nil {
		return 0, "", err
	}

	noDok := req.NoDok
	if noDok == "" {
		noDok = fmt.Sprintf("PNR/%s/%06d", time.Now().Format("0601"), id)
	}

	if err := r.InsertHeader(tx, id, noDok, *req.VendorID, *req.GudangID, tgl, req.Ket); err != nil {
		return 0, "", err
	}

	for i, it := range req.Items {
		jumlah, harga := "0", "0"
		if it.Jumlah != nil {
			jumlah = strconv.FormatFloat(*it.Jumlah, 'g', 14, 64)
		}
		if it.Harga != nil {
			harga = strconv.FormatFloat(*it.Harga, 'g', 14, 64)
		}

		if err := r.InsertDetail(tx, id, ids[i], jumlah, harga); err != nil {
			return 0, "", err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, "", err
	}
	return id, noDok, nil
}

func (r *PenerimaanRepository) InsertHeader(tx *sql.Tx, id int, noDok string, vendorID, gudangID int, tgl time.Time, ket *string) error {
	_, err := tx.Exec(
		`INSERT INTO penerimaan (id, no_dok, vendor_id, gudang_id, tgl, sts, ket) VALUES ($1, $2, $3, $4, $5, 'S', $6)`,
		id, noDok, vendorID, gudangID, tgl, ket,
	)
	return err
}

func (r *PenerimaanRepository) InsertDetail(tx *sql.Tx, penerimaanID, barangID int, jumlah, harga string) error {
	query := `
        INSERT INTO penerimaan_detail
            (penerimaan_id, kd_brg, jumlah, harga)
        VALUES ($1, $2, $3, $4)
    `

	_, err := tx.Exec(query, penerimaanID, barangID, jumlah, harga)
	return err
}
