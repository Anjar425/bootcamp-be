@extends('layouts.app')

@section('judul', 'Barang')

@section('aksi')
    <a href="{{ url('/barang/create') }}" class="btn btn-primary"><i class="bi bi-plus-lg"></i> Tambah Barang</a>
@endsection

@section('isi')
<form method="get" class="kartu card card-body mb-3">
    <div class="row g-2 align-items-end">
        <div class="col-md-4">
            <label class="form-label small mb-1" for="q">Cari kode atau nama</label>
            <input class="form-control" id="q" name="q" value="{{ request('q') }}" placeholder="mis. BRG0001 atau Baut">
        </div>
        <div class="col-md-3">
            <label class="form-label small mb-1" for="id_kat">Kategori</label>
            <select class="form-select" id="id_kat" name="id_kat">
                <option value="">Semua</option>
                @foreach($kategoris as $k)
                    <option value="{{ $k->id }}" {{ (string) request('id_kat') === (string) $k->id ? 'selected' : '' }}>{{ $k->nama }}</option>
                @endforeach
            </select>
        </div>
        <div class="col-md-2">
            <label class="form-label small mb-1" for="status">Status</label>
            <select class="form-select" id="status" name="status">
                <option value="">Semua</option>
                <option value="aktif" {{ request('status') === 'aktif' ? 'selected' : '' }}>Aktif</option>
                <option value="nonaktif" {{ request('status') === 'nonaktif' ? 'selected' : '' }}>Nonaktif</option>
            </select>
        </div>
        <div class="col-md-3 d-flex gap-2">
            <button class="btn btn-primary flex-fill"><i class="bi bi-search"></i> Cari</button>
            <a class="btn btn-outline-secondary" href="{{ url('/barang') }}">Atur ulang</a>
        </div>
    </div>
</form>

<div class="kartu card">
    <div class="table-responsive">
        <table class="table table-hover align-middle mb-0">
            <thead><tr><th>Kode</th><th>Nama</th><th>Kategori</th><th>Satuan</th><th class="text-end">Stok</th><th class="text-end">Minimum</th><th>Status</th></tr></thead>
            <tbody>
            @forelse($barangs as $b)
                <tr>
                    <td><a class="fw-semibold text-decoration-none" href="{{ url('/barang/' . $b->id) }}">{{ $b->kd_brg }}</a></td>
                    <td>{{ $b->nama }}</td>
                    <td>{{ $b->kategori }}</td>
                    <td>{{ $b->satuan }}</td>
                    <td class="text-end {{ $b->stok_total < $b->stok_min ? 'text-danger fw-semibold' : '' }}">{{ number_format((float) $b->stok_total, 0, ',', '.') }}</td>
                    <td class="text-end">{{ number_format((float) $b->stok_min, 0, ',', '.') }}</td>
                    <td><span class="badge text-bg-{{ $b->aktif ? 'success' : 'secondary' }}">{{ $b->aktif ? 'Aktif' : 'Nonaktif' }}</span></td>
                </tr>
            @empty
                <tr><td colspan="7" class="text-center text-muted py-4">Tidak ada barang yang cocok.</td></tr>
            @endforelse
            </tbody>
        </table>
    </div>
    <div class="card-footer bg-white d-flex flex-wrap justify-content-between align-items-center gap-2">
        <small class="text-muted">{{ number_format($barangs->total(), 0, ',', '.') }} barang</small>
        {{ $barangs->links() }}
    </div>
</div>
@endsection
