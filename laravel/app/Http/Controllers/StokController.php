<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\DB;

class StokController extends Controller
{
    public function show(string $kdBrg): JsonResponse
    {
        $row = DB::selectOne(
            'SELECT b.kd_brg, b.nama, b.satuan,
                    COALESCE(SUM(s.qty), 0)::numeric(14,2) AS qty,
                    fn_konversi_satuan(b.id, COALESCE(SUM(s.qty), 0))::numeric(14,2) AS qty_pcs
             FROM barang b
             LEFT JOIN saldo_stok s ON s.barang_id = b.id
             WHERE b.kd_brg = ?
             GROUP BY b.id, b.kd_brg, b.nama, b.satuan',
            [$kdBrg]
        );

        if (! $row) {
            return response()->json(['message' => 'Barang tidak ditemukan'], 404);
        }

        return response()->json([
            'kd_brg' => $row->kd_brg,
            'nama' => $row->nama,
            'satuan' => $row->satuan,
            'qty' => (string) $row->qty,
            'qty_pcs' => (string) $row->qty_pcs,
        ])->header('X-Backend', 'laravel');
    }
}
