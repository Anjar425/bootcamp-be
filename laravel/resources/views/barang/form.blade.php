@extends('layouts.app')

@section('judul', $barang->exists ? 'Ubah Barang' : 'Tambah Barang')

@section('isi')
<div class="kartu card" style="max-width:720px"><div class="card-body">
    <form method="post" action="{{ $barang->exists ? url('/barang/' . $barang->id) : url('/barang') }}">
        @csrf
        @if($barang->exists) @method('PUT') @endif
        <div class="row g-3">
            <div class="col-md-4">
                <label class="form-label" for="kd_brg">Kode barang</label>
                <input class="form-control" id="kd_brg" name="kd_brg" maxlength="20" value="{{ old('kd_brg', $barang->kd_brg) }}" required>
            </div>
            <div class="col-md-8">
                <label class="form-label" for="nama">Nama</label>
                <input class="form-control" id="nama" name="nama" maxlength="100" value="{{ old('nama', $barang->nama) }}" required>
            </div>
            <div class="col-md-5">
                <label class="form-label" for="id_kat">Kategori</label>
                <select class="form-select" id="id_kat" name="id_kat" required>
                    <option value="">Pilih kategori</option>
                    @foreach($opsi['kategoris'] as $k)
                        <option value="{{ $k->id }}" {{ (string) old('id_kat', $barang->id_kat) === (string) $k->id ? 'selected' : '' }}>{{ $k->nama }}</option>
                    @endforeach
                </select>
            </div>
            <div class="col-md-4">
                <label class="form-label" for="satuan">Satuan</label>
                <select class="form-select" id="satuan" name="satuan" required>
                    <option value="">Pilih satuan</option>
                    @foreach($opsi['satuans'] as $s)
                        <option value="{{ $s->kode }}" {{ old('satuan', $barang->satuan) === $s->kode ? 'selected' : '' }}>{{ $s->kode }} — {{ $s->nama }}</option>
                    @endforeach
                </select>
            </div>
            <div class="col-md-3">
                <label class="form-label" for="stok_min">Stok minimum</label>
                <input class="form-control" id="stok_min" name="stok_min" type="number" min="0" step="any" value="{{ old('stok_min', $barang->stok_min ?? 0) }}" required>
            </div>
            @if($barang->exists)
            <div class="col-12">
                <input type="hidden" name="aktif" value="0">
                <div class="form-check form-switch">
                    <input class="form-check-input" type="checkbox" role="switch" id="aktif" name="aktif" value="1" {{ old('aktif', $barang->aktif ? '1' : '0') ? 'checked' : '' }}>
                    <label class="form-check-label" for="aktif">Barang aktif</label>
                </div>
            </div>
            @endif
        </div>
        <div class="mt-4 d-flex gap-2">
            <button class="btn btn-primary"><i class="bi bi-check-lg"></i> Simpan</button>
            <a class="btn btn-outline-secondary" href="{{ $barang->exists ? url('/barang/' . $barang->id) : url('/barang') }}">Batal</a>
        </div>
    </form>
</div></div>
@endsection
