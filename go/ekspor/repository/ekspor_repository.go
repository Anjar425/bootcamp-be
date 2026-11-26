package repository

import "database/sql"

type EksporRepository struct {
	DB *sql.DB
}

func NewEksporRepository(db *sql.DB) *EksporRepository {
	return &EksporRepository{DB: db}
}
