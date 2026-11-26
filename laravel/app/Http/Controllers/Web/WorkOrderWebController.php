<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use App\Models\WorkOrder;
use App\Services\Param;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;

class WorkOrderWebController extends Controller
{
    public function index(Request $request)
    {
        $query = DB::table('v_wo_terbuka')
            ->select('id', 'no_wo', 'nama_aset', 'jenis_wo', 'status', 'prioritas', 'tgl_rencana', 'teknisi_id')
            ->orderByRaw('tgl_rencana ASC NULLS LAST')
            ->orderBy('id');

        if (Param::teks($request, 'status') !== '') {
            $query->where('status', Param::teks($request, 'status'));
        }
        if (Param::bilangan($request, 'prioritas', 32767) !== null) {
            $query->where('prioritas', Param::bilangan($request, 'prioritas', 32767));
        }

        return view('workorder.index', [
            'daftar' => $query->simplePaginate(25)->withQueryString(),
            'daftarStatus' => $this->daftarStatus(),
        ]);
    }

    public function show($id)
    {
        $wo = WorkOrder::findOrFail($id);

        return view('workorder.show', $this->dataForm($wo));
    }

    public function update(Request $request, $id)
    {
        $wo = WorkOrder::findOrFail($id);
        $data = $request->validate([
            'status' => ['required', Rule::in($this->daftarStatus())],
            'teknisi_id' => ['nullable', 'integer', 'exists:teknisi,id'],
            'tgl_rencana' => ['nullable', 'date_format:Y-m-d'],
            'keterangan' => ['nullable', 'max:255'],
        ], [
            'status.required' => 'Status wajib dipilih.',
            'status.in' => 'Status tidak dikenal.',
            'teknisi_id.exists' => 'Teknisi tidak dikenal.',
            'tgl_rencana.date_format' => 'Tanggal rencana harus berformat tahun-bulan-hari.',
            'keterangan.max' => 'Keterangan maksimal 255 karakter.',
        ]);

        $wo->fill($data);
        $wo->save();

        return redirect('/work-order/' . $wo->id)->with('sukses', 'Work order diperbarui.');
    }

    private function dataForm(WorkOrder $wo): array
    {
        return [
            'wo' => $wo,
            'aset' => DB::table('aset')->where('id', $wo->aset_id)->first(['id', 'kd_ast', 'nama']),
            'lokasi' => DB::table('lokasi')->where('id', $wo->lokasi_id)->value('nama'),
            'teknisis' => DB::table('teknisi')->where(function ($w) use ($wo) {
                $w->where('aktif', true)->orWhere('id', $wo->teknisi_id);
            })->orderBy('nama')->get(['id', 'nama']),
            'daftarStatus' => array_values(array_unique(array_merge($this->daftarStatus(), [trim((string) $wo->status)]))),
        ];
    }

    private function daftarStatus(): array
    {
        return Cache::remember('workorder.daftar_status', 3600, function () {
            $ada = DB::table('work_order')->distinct()->pluck('status')->map(function ($s) {
                return trim((string) $s);
            })->filter()->all();

            return array_values(array_unique(array_merge(['BARU', 'PROSES', 'SELESAI'], $ada)));
        });
    }
}
