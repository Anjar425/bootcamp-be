<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use App\Services\Param;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;

class LaporanMutasiController extends Controller
{
    private const MAKS_HARI = 92;

    public function index(Request $request)
    {
        [$dari, $sampai] = $this->rentang($request);

        $dasar = function () use ($request, $dari, $sampai) {
            $q = DB::table('mutasi_stok as m')
                ->join('barang as b', 'b.id', '=', 'm.barang_id')
                ->where('m.tgl', '>=', $dari)
                ->whereRaw('m.tgl < (?::date + 1)', [$sampai]);
            if (Param::bilangan($request, 'gudang_id') !== null) {
                $q->where('m.gudang_id', Param::bilangan($request, 'gudang_id'));
            }
            if (Param::teks($request, 'kd_brg') !== '') {
                $q->whereRaw('b.kd_brg ILIKE ?', [addcslashes(Param::teks($request, 'kd_brg'), '%_\\') . '%']);
            }

            return $q;
        };

        $kunciJenis = 'laporan.jenis.' . md5(json_encode([$dari, $sampai, $request->query('gudang_id'), $request->query('kd_brg')]));
        $jenisList = Cache::remember($kunciJenis, 600, function () use ($dasar) {
            return $dasar()->distinct()->orderBy('m.jenis')->pluck('m.jenis')->map(function ($j) {
                return trim((string) $j);
            })->all();
        });

        $filterJenis = function ($q) use ($request) {
            if (Param::teks($request, 'jenis') !== '') {
                $q->where('m.jenis', Param::teks($request, 'jenis'));
            }

            return $q;
        };

        $baris = $filterJenis($dasar())
            ->orderBy('m.tgl')->orderBy('m.id')
            ->select('m.id', 'm.tgl', 'm.jenis', 'm.jumlah', 'm.harga', 'm.gudang_id', 'b.kd_brg', 'b.nama')
            ->simplePaginate(50)->withQueryString();

        $harian = $filterJenis($dasar())
            ->groupByRaw('m.tgl::date, m.jenis')
            ->orderByRaw('m.tgl::date')
            ->selectRaw('m.tgl::date AS hari, m.jenis, SUM(m.jumlah) AS total, COUNT(*) AS transaksi')
            ->get();

        $label = [];
        for ($t = strtotime($dari); $t <= strtotime($sampai); $t += 86400) {
            $label[] = date('Y-m-d', $t);
        }
        $seri = [];
        $ringkas = [];
        foreach ($harian as $h) {
            $jenis = trim((string) $h->jenis);
            $seri[$jenis][$h->hari] = (float) $h->total;
            $ringkas[$jenis] = [
                'jumlah' => ($ringkas[$jenis]['jumlah'] ?? 0) + (float) $h->total,
                'transaksi' => ($ringkas[$jenis]['transaksi'] ?? 0) + (int) $h->transaksi,
            ];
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
        $grafik = [
            'label' => array_map(function ($h) {
                return date('d/m', strtotime($h));
            }, $label),
            'seri' => $dataset,
        ];

        return view('laporan.mutasi', [
            'dari' => $dari,
            'sampai' => $sampai,
            'baris' => $baris,
            'grafik' => $grafik,
            'ringkas' => $ringkas,
            'jenisList' => $jenisList,
            'gudangs' => DB::table('gudang')->orderBy('nama')->get(['id', 'nama']),
        ]);
    }

    private function rentang(Request $request): array
    {
        $awalBulan = date('Y-m-01');
        $hariIni = date('Y-m-d');
        $dari = $request->query('dari');
        $sampai = $request->query('sampai');

        if ($dari === null && $sampai === null) {
            return [$awalBulan, $hariIni];
        }

        $valid = $this->tanggalValid($dari) && $this->tanggalValid($sampai);
        if ($valid) {
            $selisih = (strtotime($sampai) - strtotime($dari)) / 86400;
            $valid = $selisih >= 0 && $selisih < self::MAKS_HARI;
        }
        if (! $valid) {
            $request->session()->now('gagal', 'Rentang tanggal tidak valid: tanggal akhir tidak boleh sebelum tanggal awal dan rentang maksimal 92 hari. Menampilkan bulan berjalan.');

            return [$awalBulan, $hariIni];
        }

        return [$dari, $sampai];
    }

    private function tanggalValid($nilai): bool
    {
        return is_string($nilai) && preg_match('/^\d{4}-\d{2}-\d{2}$/', $nilai)
            && checkdate((int) substr($nilai, 5, 2), (int) substr($nilai, 8, 2), (int) substr($nilai, 0, 4));
    }
}
