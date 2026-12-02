package service

import (
	"encoding/json"
	"errors"
	"testing"

	"go-penerimaan/model"
)

func angka(s string) *json.Number {
	n := json.Number(s)
	return &n
}

func cekValidasi(t *testing.T, err error, lolos bool) {
	t.Helper()
	var ev ErrValidasi
	if lolos && err != nil {
		t.Fatalf("harus lolos, dapat error: %v", err)
	}
	if !lolos && !errors.As(err, &ev) {
		t.Fatalf("harus ErrValidasi, dapat: %v", err)
	}
}

func TestValidateItemJumlah(t *testing.T) {
	s := &PenerimaanService{}
	kasus := []struct {
		nama   string
		jumlah *json.Number
		lolos  bool
	}{
		{"kosong", nil, false},
		{"nol", angka("0"), false},
		{"negatif", angka("-1"), false},
		{"bukan angka", angka("abc"), false},
		{"lewat batas", angka("1000000"), false},
		{"bulat", angka("1"), true},
		{"pecahan", angka("2.5"), true},
		{"batas atas", angka("999999"), true},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			cekValidasi(t, s.ValidateItemJumlah(model.ItemPermintaan{Jumlah: k.jumlah}), k.lolos)
		})
	}
}

func TestValidateItemHarga(t *testing.T) {
	s := &PenerimaanService{}
	kasus := []struct {
		nama  string
		harga *json.Number
		lolos bool
	}{
		{"kosong", nil, false},
		{"negatif", angka("-0.01"), false},
		{"bukan angka", angka("abc"), false},
		{"lewat batas", angka("1000000"), false},
		{"nol boleh", angka("0"), true},
		{"pecahan", angka("4000.778"), true},
		{"string desimal", angka("4000.90"), true},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			cekValidasi(t, s.ValidateItemHarga(model.ItemPermintaan{Harga: k.harga}), k.lolos)
		})
	}
}

func TestValidateItemBarang(t *testing.T) {
	s := &PenerimaanService{}
	cekValidasi(t, s.ValidateItemBarang(model.ItemPermintaan{KdBrg: nil}), false)
	cekValidasi(t, s.ValidateItemBarang(model.ItemPermintaan{KdBrg: float64(1)}), true)
	cekValidasi(t, s.ValidateItemBarang(model.ItemPermintaan{KdBrg: "3"}), true)
}

func TestDecodeItemAngkaDanString(t *testing.T) {
	body := `{"vendor_id":1,"gudang_id":1,"tgl":"2026-11-27","items":[
		{"kd_brg":1,"jumlah":1,"harga":4000.778},
		{"kd_brg":"3","jumlah":"1","harga":"4000.90"}]}`
	var req model.PenerimaanRequest
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("request valid harus bisa di-decode: %v", err)
	}
	if got := req.Items[1].Jumlah.String(); got != "1" {
		t.Errorf("jumlah = %q, mau \"1\"", got)
	}
	if got := req.Items[1].Harga.String(); got != "4000.90" {
		t.Errorf("harga = %q, mau \"4000.90\"", got)
	}
}
