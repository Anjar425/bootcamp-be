package model

import (
	"database/sql"
	"time"
)

type PenerimaanRow struct {
	ID       int
	NoDok    string
	VendorID int
	GudangID int
	Tgl      time.Time
	Sts      string
	Ket      sql.NullString
	Total    float64
}

type ItemPermintaan struct {
	KdBrg  any      `json:"kd_brg"`
	Jumlah *float64 `json:"jumlah"`
	Harga  *float64 `json:"harga"`
}

type PenerimaanRequest struct {
	NoDok    string           `json:"no_dok"`
	VendorID *int             `json:"vendor_id"`
	GudangID *int             `json:"gudang_id"`
	Tgl      string           `json:"tgl"`
	Ket      *string          `json:"ket"`
	Items    []ItemPermintaan `json:"items"`
}

type PenerimaanResponse struct {
	ID       int     `json:"id"`
	NoDok    string  `json:"no_dok"`
	VendorID int     `json:"vendor_id"`
	GudangID int     `json:"gudang_id"`
	Tgl      string  `json:"tgl"`
	Sts      string  `json:"sts"`
	Ket      *string `json:"ket"`
	Total    string  `json:"total"`
}

type PenerimaanCreateResponse struct {
	ID         int    `json:"id"`
	NoDok      string `json:"no_dok"`
	VendorID   int    `json:"vendor_id"`
	GudangID   int    `json:"gudang_id"`
	Tgl        string `json:"tgl"`
	Sts        string `json:"sts"`
	Total      string `json:"total"`
	DibuatPada string `json:"dibuat_pada"`
}
