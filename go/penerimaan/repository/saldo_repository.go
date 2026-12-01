package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type SaldoRepository struct {
	DB *sql.DB
}

func NewSaldoRepository(db *sql.DB) *SaldoRepository {
	return &SaldoRepository{DB: db}
}

func (r *SaldoRepository) TambahSaldo(ctx context.Context, tx *sql.Tx, barangID, gudangID int, tambahan float64) error {
	query := `
		UPDATE saldo_stok
			SET qty = COALESCE(qty, 0) + $1, diubah_pada = now(), diubah_oleh = 'go-penerimaan'
		WHERE barang_id = $2 AND gudang_id = $3
	`

	res, err := tx.ExecContext(ctx, query,
		tambahan, barangID, gudangID,
	)
	if err != nil {
		return fmt.Errorf("update saldo: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek update saldo: %w", err)
	}
	if n > 0 {
		return nil
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO saldo_stok 
			(barang_id, gudang_id, qty, diubah_pada, diubah_oleh) 
		VALUES ($1, $2, $3, now(), 'go-penerimaan')
	`, barangID, gudangID, tambahan,
	)

	return err
}
