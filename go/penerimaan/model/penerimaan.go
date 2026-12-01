package model

import "time"

type ItemPermintaan struct {
	KdBrg  int     `json:"kd_brg"`
	Jumlah float64 `json:"jumlah"`
	Harga  float64 `json:"harga"`
}

type PenerimaanRequest struct {
	NoDok    string           `json:"no_dok"`
	VendorID int              `json:"vendor_id"`
	GudangID int              `json:"gudang_id"`
	Tgl      string           `json:"tgl"`
	Ket      string           `json:"ket"`
	Items    []ItemPermintaan `json:"items"`
}

type PenerimaanResponse struct {
	ID       int       `json:"id"`
	NoDok    string    `json:"no_dok"`
	VendorID int       `json:"vendor_id"`
	GudangID int       `json:"gudang_id"`
	Tgl      time.Time `json:"tgl"`
	Sts      string    `json:"sts"`
	Ket      string    `json:"ket"`
	Total    float64   `json:"total"`
}
