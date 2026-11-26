<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;

class EksporMutasiController extends Controller
{
    public function ekspor(Request $request): Response
    {
        $awal = (string) $request->query('awal', date('Y-01-01'));
        $akhir = (string) $request->query('akhir', date('Y-m-d'));

        $rows = DB::table('mutasi_stok')
            ->selectRaw("id, barang_id, gudang_id, to_char(tgl, 'DD/MM/YYYY HH24:MI:SS') AS tgl, jenis, jumlah, harga, ref_tipe, ref_id")
            ->where('tgl', '>=', $awal)
            ->whereRaw('tgl < (?::date + 1)', [$akhir])
            ->orderBy('tgl')
            ->orderBy('id')
            ->get()
            ->toArray();

        $lines = ["id,barang_id,gudang_id,tgl,jenis,jumlah,harga,ref_tipe,ref_id"];
        foreach ($rows as $r) {
            $lines[] = implode(',', [
                $r->id,
                $r->barang_id,
                $r->gudang_id,
                $r->tgl,
                $r->jenis,
                $r->jumlah,
                $r->harga ?? '',
                $r->ref_tipe ?? '',
                $r->ref_id ?? '',
            ]);
        }

        return response(implode("\n", $lines) . "\n", 200, [
            'Content-Type' => 'text/csv; charset=utf-8',
            'Content-Disposition' => 'attachment; filename="mutasi_stok.csv"',
            'X-Backend' => 'laravel',
        ]);
    }
}
