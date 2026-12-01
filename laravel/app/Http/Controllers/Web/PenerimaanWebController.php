<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use App\Http\Controllers\PenerimaanController;
use App\Services\Param;
use Illuminate\Http\Request;
use Illuminate\Database\QueryException;
use Illuminate\Support\Facades\DB;

class PenerimaanWebController extends Controller
{
    public function index(Request $request)
    {
        $query = DB::table('penerimaan as p')
            ->leftJoin('vendor as v', 'v.id', '=', 'p.vendor_id')
            ->leftJoin('gudang as g', 'g.id', '=', 'p.gudang_id')
            ->select('p.id', 'p.no_dok', 'p.tgl', 'p.sts', 'p.ket', 'v.nama as vendor', 'g.nama as gudang')
            ->orderByDesc('p.tgl')
            ->orderByDesc('p.id');

        if (Param::bilangan($request, 'gudang_id') !== null) {
            $query->where('p.gudang_id', Param::bilangan($request, 'gudang_id'));
        }
        if ($this->tanggalValid($request->query('dari'))) {
            $query->where('p.tgl', '>=', $request->query('dari'));
        }
        if ($this->tanggalValid($request->query('sampai'))) {
            $query->where('p.tgl', '<=', $request->query('sampai'));
        }

        $daftar = $query->paginate(25)->withQueryString();

        $total = [];
        if ($daftar->count() > 0) {
            $rows = DB::table('penerimaan_detail')
                ->whereIn('penerimaan_id', $daftar->pluck('id')->all())
                ->groupBy('penerimaan_id')
                ->selectRaw('penerimaan_id, COALESCE(SUM(COALESCE(jumlah, jml) * harga), 0)::numeric(16,2) AS total')
                ->get();
            foreach ($rows as $r) {
                $total[$r->penerimaan_id] = $r->total;
            }
        }

        return view('penerimaan.index', [
            'daftar' => $daftar,
            'total' => $total,
            'gudangs' => DB::table('gudang')->orderBy('nama')->get(['id', 'nama']),
        ]);
    }

    public function show($id)
    {
        $p = DB::table('penerimaan as p')
            ->leftJoin('vendor as v', 'v.id', '=', 'p.vendor_id')
            ->leftJoin('gudang as g', 'g.id', '=', 'p.gudang_id')
            ->where('p.id', (int) $id)
            ->first(['p.id', 'p.no_dok', 'p.tgl', 'p.sts', 'p.ket', 'v.nama as vendor', 'g.nama as gudang']);
        abort_if(! $p, 404);

        $baris = DB::table('penerimaan_detail as d')
            ->leftJoin('barang as b', 'b.id', '=', 'd.kd_brg')
            ->where('d.penerimaan_id', $p->id)
            ->orderBy('d.id')
            ->selectRaw('b.kd_brg, b.nama, b.satuan, COALESCE(d.jumlah, d.jml) AS qty, d.harga,
                         (COALESCE(d.jumlah, d.jml) * d.harga)::numeric(16,2) AS subtotal')
            ->get();
        $total = DB::selectOne(
            'SELECT COALESCE(SUM(COALESCE(jumlah, jml) * harga), 0)::numeric(16,2) AS total
             FROM penerimaan_detail WHERE penerimaan_id = ?',
            [$p->id]
        )->total;

        return view('penerimaan.show', compact('p', 'baris', 'total'));
    }

    public function create()
    {
        return view('penerimaan.form', $this->opsi());
    }

    public function store(Request $request)
    {
        $data = $request->validate([
            'vendor_id' => ['required', 'integer', 'exists:vendor,id'],
            'gudang_id' => ['required', 'integer', 'exists:gudang,id'],
            'tgl' => ['required', 'date_format:Y-m-d'],
            'ket' => ['nullable', 'max:200'],
            'items' => ['required', 'array', 'min:1'],
            'items.*.kd_brg' => ['required', 'string'],
            'items.*.jumlah' => ['required', 'numeric', 'gt:0', 'max:999999'],
            'items.*.harga' => ['required', 'numeric', 'min:0', 'max:9999999'],
        ], [
            'vendor_id.required' => 'Vendor wajib dipilih.',
            'vendor_id.exists' => 'Vendor tidak dikenal.',
            'gudang_id.required' => 'Gudang wajib dipilih.',
            'gudang_id.exists' => 'Gudang tidak dikenal.',
            'tgl.required' => 'Tanggal wajib diisi.',
            'tgl.date_format' => 'Tanggal harus berformat tahun-bulan-hari.',
            'items.required' => 'Isi minimal satu baris barang.',
            'items.min' => 'Isi minimal satu baris barang.',
            'items.*.kd_brg.required' => 'Kode barang pada setiap baris wajib diisi.',
            'items.*.jumlah.required' => 'Jumlah pada setiap baris wajib diisi.',
            'items.*.jumlah.numeric' => 'Jumlah harus berupa angka.',
            'items.*.jumlah.gt' => 'Jumlah harus lebih dari 0.',
            'items.*.jumlah.max' => 'Jumlah maksimal 999.999 per baris.',
            'items.*.harga.max' => 'Harga maksimal 9.999.999 per baris.',
            'items.*.harga.required' => 'Harga pada setiap baris wajib diisi.',
            'items.*.harga.numeric' => 'Harga harus berupa angka.',
            'items.*.harga.min' => 'Harga tidak boleh negatif.',
        ]);

        // Baris form memakai kode barang; tabel detail menyimpan id barang.
        $kode = array_values(array_unique(array_map('trim', array_column($data['items'], 'kd_brg'))));
        $peta = DB::table('barang')->whereIn('kd_brg', $kode)->pluck('id', 'kd_brg')->all();
        $hilang = array_values(array_diff($kode, array_keys($peta)));
        if ($hilang) {
            return back()->withInput()->withErrors(['items' => 'Kode barang tidak ditemukan: ' . implode(', ', $hilang)]);
        }
        $items = [];
        foreach ($data['items'] as $item) {
            $items[] = [
                'kd_brg' => $peta[trim($item['kd_brg'])],
                'jumlah' => $item['jumlah'],
                'harga' => $item['harga'],
            ];
        }
        $request->merge(['items' => $items]);
        $request->request->remove('no_dok');

        try {
            $resp = app(PenerimaanController::class)->store($request);
        } catch (QueryException $e) {
            return back()->withInput()->with('gagal', 'Penerimaan gagal disimpan. Periksa angka yang dimasukkan.');
        }
        if ($resp->status() !== 201) {
            return back()->withInput()->with('gagal', 'Penerimaan gagal disimpan.');
        }

        return redirect('/penerimaan/' . $resp->getData()->id)->with('sukses', 'Penerimaan berhasil disimpan.');
    }

    private function opsi(): array
    {
        return [
            'vendors' => DB::table('vendor')->whereRaw("COALESCE(sts, '') <> 'N'")->orderBy('nama')->get(['id', 'nama']),
            'gudangs' => DB::table('gudang')->where('aktif', true)->orderBy('nama')->get(['id', 'nama']),
        ];
    }

    private function tanggalValid($nilai): bool
    {
        return is_string($nilai) && preg_match('/^\d{4}-\d{2}-\d{2}$/', $nilai) && checkdate((int) substr($nilai, 5, 2), (int) substr($nilai, 8, 2), (int) substr($nilai, 0, 4));
    }
}
