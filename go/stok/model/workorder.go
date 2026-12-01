package model

import (
	"database/sql"
	"errors"
)

type WorkOrderRow struct {
	ID              int
	NoWO            *string
	AsetID          *int
	LokasiID        *int
	JenisWO         *string
	Status          *string
	Prioritas       *int
	StatusAset      *string
	TglRencana      *string
	TglPerawatan    *string
	TeknisiID       *int
	BiayaEstimasi   sql.NullString
	Keterangan      *string
	DibuatPada      *string
	DitutupPada     *string
	DiubahPada      *string
	TglPerawatanTgl *string
}

type WorkOrderUpdateReq struct {
	Status        *string `json:"status"`
	Keterangan    *string `json:"keterangan"`
	TglRencana    *string `json:"tgl_rencana"`
	TeknisiID     *int    `json:"teknisi_id"`
	BiayaEstimasi *string `json:"biaya_estimasi"`
}

type WorkOrderResp struct {
	ID              int     `json:"id"`
	NoWO            *string `json:"no_wo"`
	AsetID          *int    `json:"aset_id"`
	LokasiID        *int    `json:"lokasi_id"`
	JenisWO         *string `json:"jenis_wo"`
	Status          *string `json:"status"`
	Prioritas       *int    `json:"prioritas"`
	StatusAset      *string `json:"status_aset"`
	TglRencana      *string `json:"tgl_rencana"`
	TglPerawatan    *string `json:"tgl_perawatan"`
	TeknisiID       *int    `json:"teknisi_id"`
	BiayaEstimasi   *string `json:"biaya_estimasi"`
	Keterangan      *string `json:"keterangan"`
	DibuatPada      *string `json:"dibuat_pada"`
	DitutupPada     *string `json:"ditutup_pada"`
	DiubahPada      *string `json:"diubah_pada"`
	TglPerawatanTgl *string `json:"tgl_perawatan_tgl"`
	TotalBiaya      float64 `json:"total_biaya"`
}

var WOErrNotFound = errors.New("Work Order tidak ditemukan")
var WOErrInvalidKode = errors.New("Invalid ID Work Order")
