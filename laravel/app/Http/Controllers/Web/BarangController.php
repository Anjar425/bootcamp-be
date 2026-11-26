<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use App\Models\Barang;
use App\Services\Param;
use App\Services\PembuatId;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;

class BarangController extends Controller
{
    public function index(Request $request)
    {
        $query = Barang::leftJoin('kategori_barang as k', 'k.id', '=', 'barang.id_kat')
            ->select('barang.id', 'barang.kd_brg', 'barang.nama', 'barang.satuan', 'barang.stok_min',
                'barang.stok_total', 'barang.aktif', 'k.nama as kategori')
            ->orderBy('barang.kd_brg');

        $q = Param::teks($request, 'q');
        if ($q !== '') {
            $pola = '%' . addcslashes($q, '%_\\') . '%';
            $query->where(function ($w) use ($pola) {
                $w->whereRaw('barang.kd_brg ILIKE ?', [$pola])->orWhereRaw('barang.nama ILIKE ?', [$pola]);
            });
        }
        if (Param::bilangan($request, 'id_kat') !== null) {
            $query->where('barang.id_kat', Param::bilangan($request, 'id_kat'));
        }
        if ($request->query('status') === 'aktif') {
            $query->where('barang.aktif', true);
        } elseif ($request->query('status') === 'nonaktif') {
            $query->where('barang.aktif', false);
        }

        return view('barang.index', [
            'barangs' => $query->paginate(25)->withQueryString(),
            'kategoris' => DB::table('kategori_barang')->orderBy('nama')->get(['id', 'nama']),
        ]);
    }

    public function show($id)
    {
        $barang = Barang::findOrFail($id);
        $kategori = DB::table('kategori_barang')->where('id', $barang->id_kat)->value('nama');
        $stok = DB::table('saldo_stok as s')
            ->join('gudang as g', 'g.id', '=', 's.gudang_id')
            ->where('s.barang_id', $barang->id)
            ->orderBy('g.nama')
            ->get(['g.nama as gudang', 's.qty', 's.harga_rata']);

        return view('barang.show', compact('barang', 'kategori', 'stok'));
    }

    public function create()
    {
        return view('barang.form', ['barang' => new Barang(['aktif' => true]), 'opsi' => $this->opsi()]);
    }

    public function store(Request $request)
    {
        $data = $this->validasi($request);

        $id = DB::transaction(function () use ($data) {
            $id = PembuatId::berikut('barang');
            DB::table('barang')->insert([
                'id' => $id,
                'kd_brg' => $data['kd_brg'],
                'nama' => $data['nama'],
                'id_kat' => $data['id_kat'],
                'satuan' => $data['satuan'],
                'stok_min' => $data['stok_min'],
                'stok_total' => 0,
                'sts' => 'A',
                'aktif' => true,
                'tgl_input' => now(),
            ]);

            return $id;
        });

        return redirect('/barang/' . $id)->with('sukses', 'Barang berhasil ditambahkan.');
    }

    public function edit($id)
    {
        return view('barang.form', ['barang' => Barang::findOrFail($id), 'opsi' => $this->opsi()]);
    }

    public function update(Request $request, $id)
    {
        $barang = Barang::findOrFail($id);
        $data = $this->validasi($request, $barang->id);
        if ($request->has('aktif')) {
            $data['aktif'] = $request->boolean('aktif');
        }
        $barang->fill($data);
        $barang->save();
        DB::table('barang')->where('id', $barang->id)->update(['diubah_pada' => now()]);

        return redirect('/barang/' . $barang->id)->with('sukses', 'Barang berhasil diubah.');
    }

    public function nonaktifkan($id)
    {
        $barang = Barang::findOrFail($id);
        $barang->aktif = false;
        $barang->save();

        return redirect('/barang/' . $barang->id)->with('sukses', 'Barang dinonaktifkan.');
    }

    private function opsi(): array
    {
        return [
            'kategoris' => DB::table('kategori_barang')->orderBy('nama')->get(['id', 'nama']),
            'satuans' => DB::table('satuan')->orderBy('kode')->get(['kode', 'nama']),
        ];
    }

    private function validasi(Request $request, $abaikanId = null): array
    {
        return $request->validate([
            'kd_brg' => ['required', 'max:20', Rule::unique('barang', 'kd_brg')->ignore($abaikanId)],
            'nama' => ['required', 'max:100'],
            'id_kat' => ['required', 'integer', 'exists:kategori_barang,id'],
            'satuan' => ['required', 'exists:satuan,kode'],
            'stok_min' => ['required', 'numeric', 'min:0'],
        ], [
            'kd_brg.required' => 'Kode barang wajib diisi.',
            'kd_brg.max' => 'Kode barang maksimal 20 karakter.',
            'kd_brg.unique' => 'Kode barang sudah dipakai barang lain.',
            'nama.required' => 'Nama barang wajib diisi.',
            'nama.max' => 'Nama barang maksimal 100 karakter.',
            'id_kat.required' => 'Kategori wajib dipilih.',
            'id_kat.exists' => 'Kategori tidak dikenal.',
            'satuan.required' => 'Satuan wajib dipilih.',
            'satuan.exists' => 'Satuan tidak dikenal.',
            'stok_min.required' => 'Stok minimum wajib diisi.',
            'stok_min.numeric' => 'Stok minimum harus berupa angka.',
            'stok_min.min' => 'Stok minimum tidak boleh negatif.',
        ]);
    }
}
