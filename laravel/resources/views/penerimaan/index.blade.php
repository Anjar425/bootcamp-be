@extends('layouts.app')

@section('judul', 'Penerimaan Barang')

@section('aksi')
    <a href="{{ url('/penerimaan/create') }}" class="btn btn-primary"><i class="bi bi-plus-lg"></i> Penerimaan Baru</a>
@endsection

@section('isi')
<form method="get" class="kartu card card-body mb-3">
    <div class="row g-2 align-items-end">
        <div class="col-md-4">
            <label class="form-label small mb-1" for="gudang_id">Gudang</label>
            <select class="form-select" id="gudang_id" name="gudang_id">
                <option value="">Semua</option>
                @foreach($gudangs as $g)
                    <option value="{{ $g->id }}" {{ (string) request('gudang_id') === (string) $g->id ? 'selected' : '' }}>{{ $g->nama }}</option>
                @endforeach
            </select>
        </div>
        <div class="col-md-2"><label class="form-label small mb-1" for="dari">Dari</label><input type="date" class="form-control" id="dari" name="dari" value="{{ request('dari') }}"></div>
        <div class="col-md-2"><label class="form-label small mb-1" for="sampai">Sampai</label><input type="date" class="form-control" id="sampai" name="sampai" value="{{ request('sampai') }}"></div>
        <div class="col-md-4 d-flex gap-2">
            <button class="btn btn-primary flex-fill"><i class="bi bi-funnel"></i> Terapkan</button>
            <a class="btn btn-outline-secondary" href="{{ url('/penerimaan') }}">Atur ulang</a>
        </div>
    </div>
</form>

<div class="kartu card">
    <div class="table-responsive"><table class="table table-hover align-middle mb-0">
        <thead><tr><th>No. Dokumen</th><th>Tanggal</th><th>Vendor</th><th>Gudang</th><th class="text-end">Total</th></tr></thead>
        <tbody>
        @forelse($daftar as $p)
            <tr>
                <td><a class="fw-semibold text-decoration-none" href="{{ url('/penerimaan/' . $p->id) }}">{{ $p->no_dok }}</a></td>
                <td>{{ $p->tgl ? date('d/m/Y', strtotime($p->tgl)) : '-' }}</td>
                <td>{{ $p->vendor }}</td>
                <td>{{ $p->gudang }}</td>
                <td class="text-end">Rp {{ number_format((float) ($total[$p->id] ?? 0), 2, ',', '.') }}</td>
            </tr>
        @empty
            <tr><td colspan="5" class="text-center text-muted py-4">Belum ada penerimaan.</td></tr>
        @endforelse
        </tbody>
    </table></div>
    <div class="card-footer bg-white d-flex flex-wrap justify-content-between align-items-center gap-2">
        <small class="text-muted">{{ number_format($daftar->total(), 0, ',', '.') }} dokumen</small>
        {{ $daftar->links() }}
    </div>
</div>
@endsection
