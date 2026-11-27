package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-stok/model"
)

type WorkOrderRepository struct {
	DB *sql.DB
}

func NewWorkOrderRepository(db *sql.DB) *WorkOrderRepository {
	return &WorkOrderRepository{DB: db}
}

func (r *WorkOrderRepository) GetWorkOrderById(ctx context.Context, id *int) (*model.WorkOrderRow, error) {
	var workOrder model.WorkOrderRow

	query := `
	SELECT id, no_wo, aset_id, lokasi_id, jenis_wo, status, prioritas,
	       status_aset, tgl_rencana::text, tgl_perawatan, teknisi_id,
	       biaya_estimasi::text, keterangan,
	       dibuat_pada::text, ditutup_pada::text, diubah_pada::text,
	       tgl_perawatan_tgl::text
	FROM work_order
	WHERE id = $1
	`

	row := r.DB.QueryRowContext(ctx, query, *id)
	err := row.Scan(
		&workOrder.ID,
		&workOrder.NoWO,
		&workOrder.AsetID,
		&workOrder.LokasiID,
		&workOrder.JenisWO,
		&workOrder.Status,
		&workOrder.Prioritas,
		&workOrder.StatusAset,
		&workOrder.TglRencana,
		&workOrder.TglPerawatan,
		&workOrder.TeknisiID,
		&workOrder.BiayaEstimasi,
		&workOrder.Keterangan,
		&workOrder.DibuatPada,
		&workOrder.DitutupPada,
		&workOrder.DiubahPada,
		&workOrder.TglPerawatanTgl,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.WOErrNotFound
		}

		return nil, err
	}

	return &workOrder, nil
}

func (r *WorkOrderRepository) PutWorkOrderById(ctx context.Context, id *int, req model.WorkOrderUpdateReq) (bool, error) {
	query := `
		UPDATE work_order
		SET 
			status         = COALESCE($1, status),
			keterangan     = COALESCE($2, keterangan),
			tgl_rencana    = COALESCE($3::date, tgl_rencana),
			teknisi_id     = COALESCE($4, teknisi_id),
			biaya_estimasi = COALESCE($5::numeric, biaya_estimasi)
		WHERE id = $6
	`

	result, err := r.DB.ExecContext(ctx, query,
		req.Status,
		req.Keterangan,
		req.TglRencana,
		req.TeknisiID,
		req.BiayaEstimasi,
		*id,
	)

	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	if affected == 0 {
		return false, model.WOErrNotFound
	}

	return true, nil
}
