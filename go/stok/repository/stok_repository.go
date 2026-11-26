package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-stok/model"
)

type StokRepository struct {
	DB *sql.DB
}

func NewStokRepository(db *sql.DB) *StokRepository {
	return &StokRepository{DB: db}
}

func (r *StokRepository) HitungBarangAktif(ctx context.Context) (int, error) {
	var totalBarang int
	err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM barang WHERE aktif`).Scan(&totalBarang)
	return totalBarang, err
}

func (r *StokRepository) GetBarang(ctx context.Context, kd_brg string) (*model.BarangRow, error) {
	var barang model.BarangRow

	row := r.DB.QueryRowContext(ctx, `
		SELECT b.kd_brg, b.nama, b.satuan,
        	COALESCE(SUM(s.qty), 0)::numeric(14,2) AS qty,
        	fn_konversi_satuan(b.id, COALESCE(SUM(s.qty), 0))::numeric(14,2) AS qty_pcs
        FROM barang b
        LEFT JOIN saldo_stok s ON s.barang_id = b.id
        WHERE b.kd_brg = $1
        GROUP BY b.id, b.kd_brg, b.nama, b.satuan
	`, kd_brg)

	err := row.Scan(
		&barang.KdBrg,
		&barang.Nama,
		&barang.Satuan,
		&barang.Qty,
		&barang.QtyPcs,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return nil, model.ErrNotFound 
		}
		return nil, err 
	}

	return &barang, nil
}
