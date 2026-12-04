package main

import "fmt"

func requests() []request {
	var out []request

	// GET
	getQueries := []string{
		"", "?limit=0", "?limit=1", "?limit=2", "?limit=5",
		"?limit=10", "?limit=25", "?limit=50", "?limit=100", "?limit=150",
		"?limit=199", "?limit=200", "?limit=201", "?limit=500", "?limit=1000",
		"?limit=abc", "?limit=", "?limit=10.7", "?limit=-1", "?limit=3&sts=S",
	}
	gets := func() {
		for _, q := range getQueries {
			out = append(out, request{Method: "GET", Path: "/api/penerimaan" + q})
		}
	}

	item := func(kdBrg int, jumlah, harga any) map[string]any {
		return map[string]any{"kd_brg": kdBrg, "jumlah": jumlah, "harga": harga}
	}
	post := func(body map[string]any) {
		out = append(out, request{Method: "POST", Path: "/api/penerimaan", Body: body})
	}

	gets()

	// POST
	post(map[string]any{"vendor_id": 1, "gudang_id": 1, "tgl": "2026-11-02", "items": []any{item(101, "10", "15000")}})
	post(map[string]any{"vendor_id": 2, "gudang_id": 3, "tgl": "2026-11-03", "items": []any{item(102, "2", "1250.50"), item(103, "3", "990"), item(104, "1", "0")}})
	post(map[string]any{"vendor_id": 3, "gudang_id": 2, "tgl": "04/11/2026", "items": []any{item(105, "5", "2000")}})
	post(map[string]any{"vendor_id": 4, "gudang_id": 4, "tgl": "2026-11-05", "no_dok": "PNR/MANUAL/0001", "items": []any{item(106, "1", "500")}})
	post(map[string]any{"vendor_id": 5, "gudang_id": 5, "tgl": "2026-11-06", "ket": "Kiriman sebagian", "items": []any{item(107, "4", "7500")}})
	post(map[string]any{"vendor_id": 6, "gudang_id": 6, "items": []any{item(108, "1", "1000")}})
	post(map[string]any{"vendor_id": 7, "gudang_id": 1, "tgl": "2026-11-07", "items": []any{item(109, "0.1", "0.3")}})
	post(map[string]any{"vendor_id": 8, "gudang_id": 2, "tgl": "2026-11-08", "items": []any{item(110, "1.005", "3")}})
	post(map[string]any{"vendor_id": 9, "gudang_id": 3, "tgl": "2026-11-09", "items": []any{item(111, "3", "33.335")}})
	post(map[string]any{"vendor_id": 10, "gudang_id": 4, "tgl": "2026-11-10", "items": []any{item(112, "1", "123456789.99")}})
	post(map[string]any{"vendor_id": 11, "gudang_id": 5, "tgl": "2026-11-11", "items": []any{item(113, "1000000", "999999.99")}})
	post(map[string]any{"vendor_id": 12, "gudang_id": 6, "tgl": "2026-11-12", "items": []any{item(114, 7, 2500)}})
	post(map[string]any{"vendor_id": 13, "gudang_id": 1, "tgl": "2026-11-13", "items": []any{item(115, 1.5, 1999.99)}})
	post(map[string]any{"vendor_id": "14", "gudang_id": "2", "tgl": "2026-11-14", "items": []any{item(116, "2", "100")}})
	post(map[string]any{"vendor_id": 15, "gudang_id": 3, "tgl": "2026-11-15", "items": []any{map[string]any{"kd_brg": 117, "harga": "100"}}})
	post(map[string]any{"vendor_id": 16, "gudang_id": 4, "tgl": "2026-11-16", "items": []any{map[string]any{"kd_brg": 118, "jumlah": "5"}}})
	post(map[string]any{"vendor_id": 17, "gudang_id": 5, "tgl": "2026-11-17", "items": []any{item(119, "-2", "1500")}})
	post(map[string]any{"vendor_id": 18, "gudang_id": 6, "tgl": "2026-11-18", "items": []any{}})
	post(map[string]any{"vendor_id": 19, "gudang_id": 1, "tgl": "2026-11-19"})
	post(map[string]any{"vendor_id": 20, "gudang_id": 2, "tgl": "2026-11-20", "items": "bukan-array"})
	post(map[string]any{"vendor_id": 21, "gudang_id": 3, "tgl": "2026-11-21", "items": []any{item(120, "abc", "100")}})
	post(map[string]any{"vendor_id": 22, "gudang_id": 4, "tgl": "2026-13-45", "items": []any{item(121, "1", "100")}})
	post(map[string]any{"vendor_id": 23, "gudang_id": 5, "tgl": "31/12/2026", "items": []any{item(122, "1", "100")}})
	post(map[string]any{"vendor_id": 24, "gudang_id": 6, "tgl": "2026-11-24", "items": []any{map[string]any{"jumlah": "1", "harga": "100"}}})
	post(map[string]any{"tgl": "2026-11-25", "items": []any{item(123, "1", "100")}})
	post(map[string]any{"vendor_id": 26, "gudang_id": 1, "tgl": "2026-11-26", "items": []any{item(124, "1", "0.01"), item(125, "1", "0.01"), item(126, "1", "0.01")}})
	post(map[string]any{"vendor_id": 27, "gudang_id": 2, "tgl": "2026-11-27", "items": []any{item(127, "12.5", "8000.40"), item(128, "0.25", "16000.80")}})
	post(map[string]any{"vendor_id": 28, "gudang_id": 3, "tgl": "2026-11-28", "no_dok": "", "items": []any{item(129, "1", "100")}})
	post(map[string]any{"vendor_id": 29, "gudang_id": 4, "tgl": "2026-11-29", "ket": "", "items": []any{item(130, "1", "100")}})
	post(map[string]any{"vendor_id": 30, "gudang_id": 5, "tgl": "2026-11-30", "items": []any{item(131, "2", "2.675")}})

	gets()

	for i := 1; i <= 30; i++ {
		post(map[string]any{
			"vendor_id": 30 + i,
			"gudang_id": 1 + i%6,
			"tgl":       fmt.Sprintf("2026-12-%02d", 1+i%28),
			"items": []any{
				item(1000+i*37, fmt.Sprintf("%d.5", i), fmt.Sprintf("%d.25", 1000*i)),
				item(2000+i*11, fmt.Sprint(i%4+1), "1500"),
			},
		})
	}

	return out
}
