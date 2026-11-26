package model

type WorkOrder struct {
	ID         int     `json:"id"`
	NoWO       string  `json:"no_wo"`
	AsetID     int     `json:"aset_id"`
	TeknisiID  *int    `json:"teknisi_id"`
	TglRencana *string `json:"tgl_rencana"`
	Status     string  `json:"status"`
	TotalBiaya float64 `json:"total_biaya"`
}
