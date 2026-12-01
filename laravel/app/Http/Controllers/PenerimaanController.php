<?php

namespace App\Http\Controllers;

use DateTime;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class PenerimaanController extends Controller
{
    public function index(Request $request): JsonResponse
    {
        $limit = min((int) $request->query('limit', 50), 200);
        $rows = DB::select(
            'SELECT p.id, p.no_dok, p.vendor_id, p.gudang_id, p.tgl, p.sts, p.ket,
                    COALESCE(SUM(COALESCE(d.jumlah, d.jml) * d.harga), 0)::numeric(16,2) AS total
             FROM penerimaan p
             LEFT JOIN penerimaan_detail d ON d.penerimaan_id = p.id
             GROUP BY p.id
             LIMIT ?',
            [$limit]
        );

        $data = array_map(function ($r) {
            $tgl = $r->tgl ? (new DateTime($r->tgl))->format('d/m/Y') : null;
            return [
                'id' => (int) $r->id,
                'no_dok' => $r->no_dok,
                'vendor_id' => (int) $r->vendor_id,
                'gudang_id' => (int) $r->gudang_id,
                'tgl' => $tgl,
                'sts' => trim((string) $r->sts),
                'ket' => $r->ket,
                'total' => number_format((float) $r->total, 2, '.', ''),
            ];
        }, $rows);

        return response()->json($data)->header('X-Backend', 'laravel');
    }

    public function store(Request $request): JsonResponse
    {
        $items = $request->input('items', []);
        if (! is_array($items) || count($items) === 0) {
            return response()->json(['message' => 'Item penerimaan wajib diisi'], 422);
        }

        $tgl = (string) $request->input('tgl', date('Y-m-d'));
        $vendorId = (int) $request->input('vendor_id');
        $gudangId = (int) $request->input('gudang_id');
        $ket = $request->input('ket');

        $result = DB::transaction(function () use ($request, $vendorId, $gudangId, $tgl, $ket, $items) {
            $nextSeq = DB::selectOne("SELECT nextval('penerimaan_id_seq') AS id")->id;
            $noDok = (string) $request->input('no_dok', sprintf('PNR/%s/%06d', date('ym'), $nextSeq));

            DB::insert(
                'INSERT INTO penerimaan (id, no_dok, vendor_id, gudang_id, tgl, sts, ket)
                 VALUES (?, ?, ?, ?, ?, ?, ?)',
                [$nextSeq, $noDok, $vendorId, $gudangId, $tgl, 'S', $ket]
            );

            $total = '0.00';
            foreach ($items as $item) {
                $qty = (string) ($item['jumlah'] ?? '0');
                $harga = (string) ($item['harga'] ?? '0');
                DB::insert(
                    'INSERT INTO penerimaan_detail (penerimaan_id, kd_brg, jumlah, harga)
                     VALUES (?, ?, ?, ?)',
                    [$nextSeq, (int) $item['kd_brg'], $qty, $harga]
                );
                $sub = DB::selectOne('SELECT (?::numeric * ?::numeric)::numeric(16,2) AS s', [$qty, $harga])->s;
                $total = DB::selectOne('SELECT (?::numeric + ?::numeric)::numeric(16,2) AS t', [$total, $sub])->t;
            }

            return [
                'id' => (int) $nextSeq,
                'no_dok' => $noDok,
                'vendor_id' => $vendorId,
                'gudang_id' => $gudangId,
                'tgl' => (new DateTime($tgl))->format('d/m/Y'),
                'sts' => 'S',
                'total' => (string) $total,
                'dibuat_pada' => now()->toIso8601String(),
            ];
        });

        return response()->json($result, 201)->header('X-Backend', 'laravel');
    }
}
