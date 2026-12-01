package model

import "time"

type Mutasi struct {
	ID       int       `json:"id"`
	Tanggal  time.Time `json:"tanggal"`
	KodeBrg  string    `json:"kode_brg"`
	NamaBrg  string    `json:"nama_brg"`
	Gudang   string    `json:"gudang"`
	Jenis    string    `json:"jenis"`
	Jumlah   float64   `json:"jumlah"`
	Referensi string   `json:"referensi"`
}
