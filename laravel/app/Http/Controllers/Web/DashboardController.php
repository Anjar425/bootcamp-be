<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;

class DashboardController extends Controller
{
    public function index()
    {
        $kpi = Cache::remember('dashboard.kpi', 300, function () {
            $row = DB::selectOne('SELECT * FROM v_dashboard');

            return $row ? (array) $row : [];
        });

        $grafik = Cache::remember('dashboard.grafik', 300, function () {
            $mutasi = DB::select(
                "SELECT tgl::date AS hari, jenis, SUM(jumlah) AS total
                 FROM mutasi_stok
                 WHERE tgl >= (current_date - 29) AND tgl < (current_date + 1)
                 GROUP BY 1, 2 ORDER BY 1"
            );
            $wo = DB::select('SELECT status, COUNT(*) AS jumlah FROM v_wo_terbuka GROUP BY status ORDER BY status');

            $label = [];
            for ($i = 29; $i >= 0; $i--) {
                $label[] = date('Y-m-d', strtotime("-$i days"));
            }
            $seri = [];
            foreach ($mutasi as $m) {
                $seri[trim((string) $m->jenis)][$m->hari] = (float) $m->total;
            }
            $dataset = [];
            foreach ($seri as $jenis => $nilai) {
                $dataset[] = [
                    'jenis' => $jenis,
                    'data' => array_map(function ($hari) use ($nilai) {
                        return $nilai[$hari] ?? 0;
                    }, $label),
                ];
            }

            return [
                'label' => array_map(function ($h) {
                    return date('d/m', strtotime($h));
                }, $label),
                'mutasi' => $dataset,
                'wo' => [
                    'label' => array_map(function ($r) {
                        return trim((string) $r->status);
                    }, $wo),
                    'data' => array_map(function ($r) {
                        return (int) $r->jumlah;
                    }, $wo),
                ],
            ];
        });

        $tabel = Cache::remember('dashboard.tabel', 300, function () {
            return [
                'terlambat' => DB::select('SELECT id, no_wo, aset_id, tgl_rencana, hari_terlambat FROM v_wo_terlambat ORDER BY hari_terlambat DESC LIMIT 10'),
                'minimum' => DB::select('SELECT id, kd_brg, nama, stok_min, stok_total FROM v_stok_minimum ORDER BY (stok_min - stok_total) DESC LIMIT 10'),
            ];
        });

        return view('dashboard.index', [
            'kpi' => $kpi,
            'grafik' => $grafik,
            'terlambat' => $tabel['terlambat'],
            'minimum' => $tabel['minimum'],
        ]);
    }
}
