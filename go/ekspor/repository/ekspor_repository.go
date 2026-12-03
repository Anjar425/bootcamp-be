package repository

import (
	"context"
	"database/sql"

	"go-ekspor/model"
)

type EksporRepository struct {
	DB *sql.DB
}

func NewEksporRepository(db *sql.DB) *EksporRepository {
	return &EksporRepository{DB: db}
}

func (r *EksporRepository) StreamMutations(ctx context.Context, start, end string, fn func(model.Mutasi) error) error {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, barang_id, gudang_id, to_char(tgl, 'DD/MM/YYYY HH24:MI:SS') AS tgl,
		       COALESCE(jenis, ''), COALESCE(jumlah::text, ''), COALESCE(harga::text, ''),
		       COALESCE(ref_tipe, ''), COALESCE(ref_id::text, '')
		FROM mutasi_stok
		WHERE tgl >= $1 AND tgl < ($2::date + 1)
		ORDER BY tgl, id`, start, end)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var m model.Mutasi
		if err := rows.Scan(&m.ID, &m.BarangID, &m.GudangID, &m.Tgl, &m.Jenis, &m.Jumlah, &m.Harga, &m.RefTipe, &m.RefID); err != nil {
			return err
		}
		if err := fn(m); err != nil {
			return err
		}
	}
	return rows.Err()
}
