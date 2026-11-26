<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use App\Models\Vendor;
use App\Models\VendorKontak;
use App\Services\Param;
use App\Services\PembuatId;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;

class VendorController extends Controller
{
    public function index(Request $request)
    {
        $query = Vendor::select('id', 'kd_vdr', 'nama', 'kota', 'telp', 'sts')->orderBy('nama');

        $q = Param::teks($request, 'q');
        if ($q !== '') {
            $pola = '%' . addcslashes($q, '%_\\') . '%';
            $query->where(function ($w) use ($pola) {
                $w->whereRaw('kd_vdr ILIKE ?', [$pola])->orWhereRaw('nama ILIKE ?', [$pola])->orWhereRaw('kota ILIKE ?', [$pola]);
            });
        }
        if ($request->query('status') === 'aktif') {
            $query->whereRaw("COALESCE(sts, '') <> 'N'");
        } elseif ($request->query('status') === 'nonaktif') {
            $query->where('sts', 'N');
        }

        return view('vendor.index', ['vendors' => $query->paginate(25)->withQueryString()]);
    }

    public function show($id)
    {
        $vendor = Vendor::with('kontak')->findOrFail($id);

        return view('vendor.show', compact('vendor'));
    }

    public function create()
    {
        return view('vendor.form', ['vendor' => new Vendor()]);
    }

    public function store(Request $request)
    {
        $data = $this->validasi($request);

        $id = DB::transaction(function () use ($data) {
            $id = PembuatId::berikut('vendor');
            DB::table('vendor')->insert([
                'id' => $id,
                'kd_vdr' => $data['kd_vdr'],
                'nama' => $data['nama'],
                'kota' => $data['kota'] ?? null,
                'alamat' => $data['alamat'] ?? null,
                'telp' => $data['telp'] ?? null,
                'sts' => $this->nilaiAktif(),
            ]);

            return $id;
        });

        return redirect('/vendor/' . $id)->with('sukses', 'Vendor berhasil ditambahkan.');
    }

    public function edit($id)
    {
        return view('vendor.form', ['vendor' => Vendor::findOrFail($id)]);
    }

    public function update(Request $request, $id)
    {
        $vendor = Vendor::findOrFail($id);
        $vendor->fill($this->validasi($request, $vendor->id));
        $vendor->save();

        return redirect('/vendor/' . $vendor->id)->with('sukses', 'Vendor berhasil diubah.');
    }

    public function nonaktifkan($id)
    {
        $vendor = Vendor::findOrFail($id);
        $vendor->sts = 'N';
        $vendor->save();

        return redirect('/vendor/' . $vendor->id)->with('sukses', 'Vendor dinonaktifkan.');
    }

    public function tambahKontak(Request $request, $id)
    {
        $vendor = Vendor::findOrFail($id);
        $data = $request->validate([
            'nama' => ['required', 'max:100'],
            'telp' => ['nullable', 'max:30'],
            'email' => ['nullable', 'email', 'max:100'],
        ], [
            'nama.required' => 'Nama kontak wajib diisi.',
            'nama.max' => 'Nama kontak maksimal 100 karakter.',
            'telp.max' => 'Telepon maksimal 30 karakter.',
            'email.email' => 'Email tidak valid.',
            'email.max' => 'Email maksimal 100 karakter.',
        ]);

        DB::transaction(function () use ($vendor, $data) {
            DB::table('vendor_kontak')->insert([
                'id' => PembuatId::berikut('vendor_kontak'),
                'id_vendor' => $vendor->id,
                'nama' => $data['nama'],
                'telp' => $data['telp'] ?? null,
                'email' => $data['email'] ?? null,
            ]);
        });

        return redirect('/vendor/' . $vendor->id)->with('sukses', 'Kontak ditambahkan.');
    }

    public function hapusKontak($id, $kontak)
    {
        $vendor = Vendor::findOrFail($id);
        $baris = VendorKontak::where('id_vendor', $vendor->id)->findOrFail($kontak);
        DB::table('vendor_kontak')->where('id', $baris->id)->where('id_vendor', $vendor->id)->delete();

        return redirect('/vendor/' . $vendor->id)->with('sukses', 'Kontak dihapus.');
    }

    // Nilai sts aktif = yang paling banyak dipakai selain 'N'.
    private function nilaiAktif(): string
    {
        $nilai = DB::table('vendor')->whereRaw("COALESCE(sts, '') <> 'N'")->whereNotNull('sts')->groupBy('sts')->orderByRaw('COUNT(*) DESC')->value('sts');

        return $nilai ? trim($nilai) : 'A';
    }

    private function validasi(Request $request, $abaikanId = null): array
    {
        return $request->validate([
            'kd_vdr' => ['required', 'max:20', Rule::unique('vendor', 'kd_vdr')->ignore($abaikanId)],
            'nama' => ['required', 'max:100'],
            'kota' => ['nullable', 'max:50'],
            'alamat' => ['nullable', 'max:500'],
            'telp' => ['nullable', 'max:30'],
        ], [
            'kd_vdr.required' => 'Kode vendor wajib diisi.',
            'kd_vdr.max' => 'Kode vendor maksimal 20 karakter.',
            'kd_vdr.unique' => 'Kode vendor sudah dipakai vendor lain.',
            'nama.required' => 'Nama vendor wajib diisi.',
            'nama.max' => 'Nama vendor maksimal 100 karakter.',
            'kota.max' => 'Kota maksimal 50 karakter.',
            'alamat.max' => 'Alamat maksimal 500 karakter.',
            'telp.max' => 'Telepon maksimal 30 karakter.',
        ]);
    }
}
