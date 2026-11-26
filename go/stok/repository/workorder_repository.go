package repository

import "database/sql"

type WorkOrderRepository struct {
	DB *sql.DB
}

func NewWorkOrderRepository(db *sql.DB) *WorkOrderRepository {
	return &WorkOrderRepository{DB: db}
}
