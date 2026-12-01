<?php

namespace App\Http\Controllers;

use App\Models\Aset;
use App\Models\Lokasi;
use App\Services\Param;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Cache;

class AsetController extends Controller
{
    public function index(Request $request)
    {
        $limit = min((int) $request->query('limit', 100), 500);
        $query = Aset::with(['kategori', 'lokasi', 'workOrderTerakhir'])->orderBy('id');

        if (! $request->session()->has('pengguna')) {
            return view('aset.index', [
                'asets' => $query->limit($limit)->get(),
                'login' => false,
            ]);
        }

        if (Param::teks($request, 'status') !== '') {
            $query->where('status', Param::teks($request, 'status'));
        }
        if (Param::bilangan($request, 'lokasi_id') !== null) {
            $query->where('lokasi_id', Param::bilangan($request, 'lokasi_id'));
        }

        return view('aset.index', [
            'asets' => $query->simplePaginate(25)->withQueryString(),
            'login' => true,
            'daftarStatus' => Cache::remember('aset.daftar_status', 3600, function () {
                return Aset::query()->distinct()->orderBy('status')->pluck('status')->all();
            }),
            'daftarLokasi' => Lokasi::orderBy('nama')->get(['id', 'nama']),
        ]);
    }

    public function apiIndex(Request $request): JsonResponse
    {
        $limit = min((int) $request->query('limit', 100), 500);
        $asets = Aset::with(['kategori', 'lokasi', 'workOrderTerakhir'])
            ->orderBy('id')
            ->limit($limit)
            ->get()
            ->map(function (Aset $a) {
                return [
                    'id' => (int) $a->id,
                    'kd_ast' => $a->kd_ast,
                    'nama' => $a->nama,
                    'status' => $a->status,
                    'kategori' => $a->kategori ? $a->kategori->nama : null,
                    'lokasi' => $a->lokasi ? $a->lokasi->nama : null,
                    'wo_terakhir' => $a->workOrderTerakhir ? $a->workOrderTerakhir->no_wo : null,
                ];
            })
            ->values();

        return response()->json($asets)->header('X-Backend', 'laravel');
    }
}
