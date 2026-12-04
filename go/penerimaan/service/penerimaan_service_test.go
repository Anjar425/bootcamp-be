package service

import (
	"encoding/json"
	"testing"
)

func TestPHPInt(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{
		{nil, 0},
		{"", 0},
		{"abc", 0},
		{"14", 14},
		{"10.7", 10},
		{"-1", -1},
		{"10abc", 10},
		{json.Number("7"), 7},
		{json.Number("1.5"), 1},
		{true, 1},
	}
	for _, c := range cases {
		if got := PHPInt(c.in); got != c.want {
			t.Errorf("PHPInt(%#v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestPHPString(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{nil, ""},
		{"2.675", "2.675"},
		{json.Number("7"), "7"},
		{json.Number("1.50"), "1.5"},
		{json.Number("1999.99"), "1999.99"},
		{json.Number("2.0"), "2"},
	}
	for _, c := range cases {
		if got := PHPString(c.in); got != c.want {
			t.Errorf("PHPString(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeDate(t *testing.T) {
	cases := map[string]string{
		"04/11/2026": "2026-11-04",
		"31/12/2026": "2026-12-31",
		"32/01/2026": "2026-02-01",
		"2026-11-02": "2026-11-02",
		"2026-13-45": "2026-13-45",
	}
	for in, want := range cases {
		if got := NormalizeDate(in); got != want {
			t.Errorf("NormalizeDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanInput(t *testing.T) {
	in := map[string]any{"ket": "  ", "no_dok": " A ", "items": []any{map[string]any{"jumlah": ""}}}
	CleanInput(in)
	if in["ket"] != nil || in["no_dok"] != "A" {
		t.Errorf("ket = %#v, no_dok = %#v", in["ket"], in["no_dok"])
	}
	if item := in["items"].([]any)[0].(map[string]any); item["jumlah"] != nil {
		t.Errorf("jumlah kosong harus nil, dapat %#v", item["jumlah"])
	}
}
