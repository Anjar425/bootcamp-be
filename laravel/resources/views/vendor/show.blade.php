@extends('layouts.app')

@section('judul', 'Detail Vendor')

@section('aksi')
    <a href="{{ url('/vendor/' . $vendor->id . '/edit') }}" class="btn btn-outline-primary"><i class="bi bi-pencil"></i> Ubah</a>
@endsection

@section('isi')
@php $nonaktif = trim($vendor->sts) === 'N'; @endphp
<div class="row g-3">
    <div class="col-lg-5">
        <div class="kartu card h-100"><div class="card-body">
            <div class="d-flex justify-content-between align-items-start mb-3">
                <div><div class="text-muted small">{{ $vendor->kd_vdr }}</div><h2 class="h5 fw-bold mb-0">{{ $vendor->nama }}</h2></div>
                <span class="badge text-bg-{{ $nonaktif ? 'secondary' : 'success' }}">{{ $nonaktif ? 'Nonaktif' : 'Aktif' }}</span>
            </div>
            <dl class="row mb-3">
                <dt class="col-4 text-muted fw-normal">Kota</dt><dd class="col-8">{{ $vendor->kota ?: '-' }}</dd>
                <dt class="col-4 text-muted fw-normal">Telepon</dt><dd class="col-8">{{ $vendor->telp ?: '-' }}</dd>
                <dt class="col-4 text-muted fw-normal">Alamat</dt><dd class="col-8">{{ $vendor->alamat ?: '-' }}</dd>
            </dl>
            @if(! $nonaktif)
            <form method="post" action="{{ url('/vendor/' . $vendor->id . '/nonaktifkan') }}" onsubmit="return confirm('Nonaktifkan vendor ini?')">
                @csrf
                <button class="btn btn-outline-danger btn-sm"><i class="bi bi-slash-circle"></i> Nonaktifkan</button>
            </form>
            @endif
        </div></div>
    </div>
    <div class="col-lg-7">
        <div class="kartu card h-100">
            <div class="card-header bg-white fw-bold border-0 pt-3">Kontak</div>
            <div class="table-responsive"><table class="table align-middle mb-0">
                <thead><tr><th>Nama</th><th>Telepon</th><th>Email</th><th></th></tr></thead>
                <tbody>
                @forelse($vendor->kontak as $k)
                    <tr>
                        <td>{{ $k->nama }}</td><td>{{ $k->telp }}</td><td>{{ $k->email }}</td>
                        <td class="text-end">
                            <form method="post" action="{{ url('/vendor/' . $vendor->id . '/kontak/' . $k->id) }}" onsubmit="return confirm('Hapus kontak ini?')">
                                @csrf @method('DELETE')
                                <button class="btn btn-sm btn-outline-danger"><i class="bi bi-trash"></i></button>
                            </form>
                        </td>
                    </tr>
                @empty
                    <tr><td colspan="4" class="text-center text-muted py-3">Belum ada kontak.</td></tr>
                @endforelse
                </tbody>
            </table></div>
            <form method="post" action="{{ url('/vendor/' . $vendor->id . '/kontak') }}" class="card-body border-top">
                @csrf
                <div class="row g-2">
                    <div class="col-md-4"><input class="form-control" name="nama" placeholder="Nama kontak" required></div>
                    <div class="col-md-3"><input class="form-control" name="telp" placeholder="Telepon"></div>
                    <div class="col-md-3"><input class="form-control" name="email" placeholder="Email"></div>
                    <div class="col-md-2"><button class="btn btn-primary w-100"><i class="bi bi-plus-lg"></i></button></div>
                </div>
            </form>
        </div>
    </div>
</div>
<a href="{{ url('/vendor') }}" class="btn btn-link mt-3 ps-0"><i class="bi bi-arrow-left"></i> Kembali ke daftar</a>
@endsection
