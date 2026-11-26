package model

import "errors"

type BarangRow struct {
	KdBrg  string
	Nama   string
	Satuan string
	Qty    string
	QtyPcs string
}

type BarangResp struct {
	KdBrg  string `json:"kd_brg"`
	Nama   string `json:"nama"`
	Satuan string `json:"satuan"`
	Qty    string `json:"qty"`
	QtyPcs string `json:"qty_pcs"`
}

var ErrNotFound = errors.New("Barang tidak ditemukan")
var ErrInvalidKode = errors.New("Invalid Kode Barang")