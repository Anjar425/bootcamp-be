package repository

import (
	"database/sql"
	"time"

	"go-penerimaan/model"
)

type PenerimaanRepository struct {
	DB *sql.DB
}

func NewPenerimaanRepository(db *sql.DB) *PenerimaanRepository {
	return &PenerimaanRepository{DB: db}
}

func (r *PenerimaanRepository) Daftar() ([]model.PenerimaanResponse, error) {
	rows, err := r.DB.Query(`
		SELECT p.id, p.no_dok, p.vendor_id, p.gudang_id, p.tgl, p.sts, COALESCE(p.ket, ''),
		       COALESCE(SUM(COALESCE(d.jumlah, d.jml) * d.harga), 0) AS total
		FROM penerimaan p
		LEFT JOIN penerimaan_detail d ON d.penerimaan_id = p.id
		GROUP BY p.id
		LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]model.PenerimaanResponse, 0)
	for rows.Next() {
		var p model.PenerimaanResponse
		if err := rows.Scan(&p.ID, &p.NoDok, &p.VendorID, &p.GudangID, &p.Tgl, &p.Sts, &p.Ket, &p.Total); err != nil {
			return nil, err
		}
		hasil = append(hasil, p)
	}
	return hasil, rows.Err()
}

func (r *PenerimaanRepository) InsertHeader(noDok string, vendorID, gudangID int, tgl time.Time, ket string) (int, error) {
	var id int
	err := r.DB.QueryRow(
		`INSERT INTO penerimaan (no_dok, vendor_id, gudang_id, tgl, sts, ket) VALUES ($1, $2, $3, $4, 'S', $5) RETURNING id`,
		noDok, vendorID, gudangID, tgl, ket,
	).Scan(&id)
	return id, err
}

func (r *PenerimaanRepository) InsertDetail(penerimaanID, kdBrg int, jumlah, harga float64) error {
	_, err := r.DB.Exec(
		`INSERT INTO penerimaan_detail (penerimaan_id, kd_brg, jumlah, harga) VALUES ($1, $2, $3, $4)`,
		penerimaanID, kdBrg, jumlah, harga,
	)
	return err
}
