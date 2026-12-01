@extends('layouts.app')

@section('judul', 'Vendor')

@section('aksi')
    <a href="{{ url('/vendor/create') }}" class="btn btn-primary"><i class="bi bi-plus-lg"></i> Tambah Vendor</a>
@endsection

@section('isi')
<form method="get" class="kartu card card-body mb-3">
    <div class="row g-2 align-items-end">
        <div class="col-md-6"><label class="form-label small mb-1" for="q">Cari kode, nama, atau kota</label><input class="form-control" id="q" name="q" value="{{ request('q') }}"></div>
        <div class="col-md-3">
            <label class="form-label small mb-1" for="status">Status</label>
            <select class="form-select" id="status" name="status">
                <option value="">Semua</option>
                <option value="aktif" {{ request('status') === 'aktif' ? 'selected' : '' }}>Aktif</option>
                <option value="nonaktif" {{ request('status') === 'nonaktif' ? 'selected' : '' }}>Nonaktif</option>
            </select>
        </div>
        <div class="col-md-3 d-flex gap-2">
            <button class="btn btn-primary flex-fill"><i class="bi bi-search"></i> Cari</button>
            <a class="btn btn-outline-secondary" href="{{ url('/vendor') }}">Atur ulang</a>
        </div>
    </div>
</form>
<div class="kartu card">
    <div class="table-responsive"><table class="table table-hover align-middle mb-0">
        <thead><tr><th>Kode</th><th>Nama</th><th>Kota</th><th>Telepon</th><th>Status</th></tr></thead>
        <tbody>
        @forelse($vendors as $v)
            <tr>
                <td><a class="fw-semibold text-decoration-none" href="{{ url('/vendor/' . $v->id) }}">{{ $v->kd_vdr }}</a></td>
                <td>{{ $v->nama }}</td><td>{{ $v->kota }}</td><td>{{ $v->telp }}</td>
                <td><span class="badge text-bg-{{ trim($v->sts) === 'N' ? 'secondary' : 'success' }}">{{ trim($v->sts) === 'N' ? 'Nonaktif' : 'Aktif' }}</span></td>
            </tr>
        @empty
            <tr><td colspan="5" class="text-center text-muted py-4">Tidak ada vendor yang cocok.</td></tr>
        @endforelse
        </tbody>
    </table></div>
    <div class="card-footer bg-white d-flex flex-wrap justify-content-between align-items-center gap-2">
        <small class="text-muted">{{ number_format($vendors->total(), 0, ',', '.') }} vendor</small>
        {{ $vendors->links() }}
    </div>
</div>
@endsection
