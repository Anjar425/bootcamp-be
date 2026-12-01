@extends('layouts.app')

@section('judul', $vendor->exists ? 'Ubah Vendor' : 'Tambah Vendor')

@section('isi')
<div class="kartu card" style="max-width:720px"><div class="card-body">
    <form method="post" action="{{ $vendor->exists ? url('/vendor/' . $vendor->id) : url('/vendor') }}">
        @csrf
        @if($vendor->exists) @method('PUT') @endif
        <div class="row g-3">
            <div class="col-md-4"><label class="form-label" for="kd_vdr">Kode vendor</label><input class="form-control" id="kd_vdr" name="kd_vdr" maxlength="20" value="{{ old('kd_vdr', $vendor->kd_vdr) }}" required></div>
            <div class="col-md-8"><label class="form-label" for="nama">Nama</label><input class="form-control" id="nama" name="nama" maxlength="100" value="{{ old('nama', $vendor->nama) }}" required></div>
            <div class="col-md-6"><label class="form-label" for="kota">Kota</label><input class="form-control" id="kota" name="kota" maxlength="50" value="{{ old('kota', $vendor->kota) }}"></div>
            <div class="col-md-6"><label class="form-label" for="telp">Telepon</label><input class="form-control" id="telp" name="telp" maxlength="30" value="{{ old('telp', $vendor->telp) }}"></div>
            <div class="col-12"><label class="form-label" for="alamat">Alamat</label><textarea class="form-control" id="alamat" name="alamat" rows="2" maxlength="500">{{ old('alamat', $vendor->alamat) }}</textarea></div>
        </div>
        <div class="mt-4 d-flex gap-2">
            <button class="btn btn-primary"><i class="bi bi-check-lg"></i> Simpan</button>
            <a class="btn btn-outline-secondary" href="{{ $vendor->exists ? url('/vendor/' . $vendor->id) : url('/vendor') }}">Batal</a>
        </div>
    </form>
</div></div>
@endsection
