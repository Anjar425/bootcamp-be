@extends('layouts.app')

@section('judul', 'Daftar Aset')

@section('isi')
<p class="text-muted"><i class="bi bi-boxes me-1"></i> Ringkasan stok: <strong>{{ $ringkasanStok['total_barang'] ?? 0 }}</strong> barang</p>

@if($login)
<form method="get" class="kartu card card-body mb-3">
    <div class="row g-2 align-items-end">
        <div class="col-sm-4">
            <label class="form-label small mb-1" for="status">Status</label>
            <select class="form-select" id="status" name="status">
                <option value="">Semua</option>
                @foreach($daftarStatus as $st)
                    <option value="{{ $st }}" {{ request('status') === $st ? 'selected' : '' }}>{{ $st }}</option>
                @endforeach
            </select>
        </div>
        <div class="col-sm-5">
            <label class="form-label small mb-1" for="lokasi_id">Lokasi</label>
            <select class="form-select" id="lokasi_id" name="lokasi_id">
                <option value="">Semua</option>
                @foreach($daftarLokasi as $lk)
                    <option value="{{ $lk->id }}" {{ (string) request('lokasi_id') === (string) $lk->id ? 'selected' : '' }}>{{ $lk->nama }}</option>
                @endforeach
            </select>
        </div>
        <div class="col-sm-3 d-flex gap-2">
            <button class="btn btn-primary flex-fill"><i class="bi bi-funnel"></i> Terapkan</button>
            <a class="btn btn-outline-secondary" href="{{ url('/aset') }}">Atur ulang</a>
        </div>
    </div>
</form>
@endif

<div class="kartu card">
    <div class="table-responsive">
        <table class="table table-hover align-middle mb-0">
            <thead>
                <tr>
                    <th>Kode</th>
                    <th>Nama</th>
                    <th>Kategori</th>
                    <th>Lokasi</th>
                    <th>Status</th>
                    <th>WO Terakhir</th>
                </tr>
            </thead>
            <tbody>
            @forelse($asets as $aset)
                <tr>
                    <td>
                        @if($login)<a href="{{ url('/aset/' . $aset->id) }}" class="fw-semibold text-decoration-none">{{ $aset->kd_ast }}</a>@else{{ $aset->kd_ast }}@endif
                    </td>
                    <td>{{ $aset->nama }}</td>
                    <td>{{ optional($aset->kategori)->nama }}</td>
                    <td>{{ optional($aset->lokasi)->nama }}</td>
                    <td>
                        @php $warna = ['AKTIF' => 'success', 'RUSAK' => 'danger'][$aset->status] ?? 'secondary'; @endphp
                        <span class="badge text-bg-{{ $warna }}">{{ $aset->status }}</span>
                    </td>
                    <td>{{ optional($aset->workOrderTerakhir)->no_wo ?? '-' }}</td>
                </tr>
            @empty
                <tr><td colspan="6" class="text-center text-muted py-4">Tidak ada aset yang cocok.</td></tr>
            @endforelse
            </tbody>
        </table>
    </div>
    @if($login && method_exists($asets, 'links'))
        <div class="card-footer bg-white">{{ $asets->links() }}</div>
    @endif
</div>
@endsection
