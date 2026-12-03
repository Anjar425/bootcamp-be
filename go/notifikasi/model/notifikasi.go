package model

import "errors"

type Notifikasi struct {
	ID    int
	Untuk string
	Pesan string
}

var (
	ErrBelumTerkirim  = errors.New("email belum terkirim")
	ErrSedangBerhenti = errors.New("layanan sedang berhenti")
	ErrDitolakGateway = errors.New("gateway menolak")
)
