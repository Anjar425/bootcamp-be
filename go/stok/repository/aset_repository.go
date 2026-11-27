package repository

import (
	"context"
	"database/sql"

	"go-stok/model"
)

type AsetRepository struct {
	DB *sql.DB
}

func NewAsetRepository(db *sql.DB) *AsetRepository {
	return &AsetRepository{DB: db}
}

const QueryDaftarAset = `
	SELECT a.id, a.kd_ast, a.nama, k.nama, l.nama, a.status, wo.no_wo
	FROM aset a
	LEFT JOIN kategori_aset k ON k.id = a.id_kat
	LEFT JOIN lokasi l ON l.id = a.lokasi_id
	LEFT JOIN LATERAL (
		SELECT wo.no_wo
		FROM work_order wo
		WHERE wo.aset_id = a.id
		ORDER BY wo.id DESC
		LIMIT 1
	) wo ON TRUE
	WHERE a.status <> 'DIHAPUSKAN'
	ORDER BY a.id
	LIMIT $1
`

func (r *AsetRepository) DaftarAset(ctx context.Context, limit int) ([]model.AsetRow, error) {
	rows, err := r.DB.QueryContext(ctx, QueryDaftarAset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]model.AsetRow, 0)
	for rows.Next() {
		var row model.AsetRow
		if err := rows.Scan(&row.ID, &row.KdAst, &row.Nama, &row.Kategori, &row.Lokasi, &row.Status, &row.WOTerakhir); err != nil {
			return nil, err
		}
		hasil = append(hasil, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hasil, nil
}

func (r *AsetRepository) NamaKategori(ctx context.Context, id int64) (*string, error) {
	var nama string
	if err := r.DB.QueryRowContext(ctx, `SELECT nama FROM kategori_aset WHERE id = $1`, id).Scan(&nama); err != nil {
		return nil, err
	}
	return &nama, nil
}

func (r *AsetRepository) NamaLokasi(ctx context.Context, id int64) (*string, error) {
	var nama string
	if err := r.DB.QueryRowContext(ctx, `SELECT nama FROM lokasi WHERE id = $1`, id).Scan(&nama); err != nil {
		return nil, err
	}
	return &nama, nil
}

func (r *AsetRepository) WOTerakhir(ctx context.Context, asetID int) (*string, error) {
	var noWO string
	if err := r.DB.QueryRowContext(ctx, `SELECT no_wo FROM work_order WHERE aset_id = $1 ORDER BY id DESC LIMIT 1`, asetID).Scan(&noWO); err != nil {
		return nil, err
	}
	return &noWO, nil
}
