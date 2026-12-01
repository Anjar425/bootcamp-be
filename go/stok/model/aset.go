package model

import "database/sql"

type AsetRow struct {
	ID       int
	KdAst    string
	Nama     string
	IDKat    sql.NullInt64
	LokasiID sql.NullInt64
	Status   string
}

type AsetResp struct {
	ID         int     `json:"id"`
	KdAst      string  `json:"kd_ast"`
	Nama       string  `json:"nama"`
	Status     string  `json:"status"`
	Kategori   *string `json:"kategori"`
	Lokasi     *string `json:"lokasi"`
	WOTerakhir *string `json:"wo_terakhir"`
}
