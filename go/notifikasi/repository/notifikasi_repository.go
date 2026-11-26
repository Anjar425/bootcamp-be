package repository

import (
	"database/sql"

	"go-notifikasi/model"
)

type NotifikasiRepository struct {
	DB *sql.DB
}

func NewNotifikasiRepository(db *sql.DB) *NotifikasiRepository {
	return &NotifikasiRepository{DB: db}
}

func (r *NotifikasiRepository) DaftarMenunggu() ([]model.Notifikasi, error) {
	rows, err := r.DB.Query(`SELECT id, untuk, pesan FROM notifikasi WHERE status = 'MENUNGGU' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make([]model.Notifikasi, 0)
	for rows.Next() {
		var n model.Notifikasi
		if err := rows.Scan(&n.ID, &n.Untuk, &n.Pesan); err != nil {
			return nil, err
		}
		hasil = append(hasil, n)
	}
	return hasil, rows.Err()
}

func (r *NotifikasiRepository) TandaiTerkirim(id int) error {
	_, err := r.DB.Exec(`UPDATE notifikasi SET status = 'TERKIRIM' WHERE id = $1`, id)
	return err
}
