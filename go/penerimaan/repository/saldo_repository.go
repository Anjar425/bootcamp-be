package repository

import (
	"database/sql"
	"fmt"
)

type SaldoRepository struct {
	DB *sql.DB
}

func NewSaldoRepository(db *sql.DB) *SaldoRepository {
	return &SaldoRepository{DB: db}
}

func (r *SaldoRepository) TambahSaldo(barangID int, gudangID int, tambahan float64) error {
	var saldoSaatIni float64
	err := r.DB.QueryRow(
		`SELECT qty FROM saldo_stok WHERE barang_id = $1 AND gudang_id = $2`,
		barangID, gudangID,
	).Scan(&saldoSaatIni)

	if err == sql.ErrNoRows {
		_, err = r.DB.Exec(
			`INSERT INTO saldo_stok (barang_id, gudang_id, qty, diubah_pada, diubah_oleh) VALUES ($1, $2, $3, now(), 'go-penerimaan')`,
			barangID, gudangID, tambahan,
		)
		return err
	}
	if err != nil {
		return fmt.Errorf("baca saldo: %w", err)
	}

	saldoBaru := saldoSaatIni + tambahan
	_, err = r.DB.Exec(
		`UPDATE saldo_stok SET qty = $1, diubah_pada = now(), diubah_oleh = 'go-penerimaan' WHERE barang_id = $2 AND gudang_id = $3`,
		saldoBaru, barangID, gudangID,
	)
	return err
}
