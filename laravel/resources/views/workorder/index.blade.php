@extends('layouts.app')

@section('judul', 'Work Order Terbuka')

@section('isi')
<form method="get" class="kartu card card-body mb-3">
    <div class="row g-2 align-items-end">
        <div class="col-md-4">
            <label class="form-label small mb-1" for="status">Status</label>
            <select class="form-select" id="status" name="status">
                <option value="">Semua</option>
                @foreach($daftarStatus as $st)<option value="{{ $st }}" {{ request('status') === $st ? 'selected' : '' }}>{{ $st }}</option>@endforeach
            </select>
        </div>
        <div class="col-md-3">
            <label class="form-label small mb-1" for="prioritas">Prioritas</label>
            <select class="form-select" id="prioritas" name="prioritas">
                <option value="">Semua</option>
                @foreach([1 => '1 — Tinggi', 2 => '2 — Sedang', 3 => '3 — Rendah'] as $nilai => $label)
                    <option value="{{ $nilai }}" {{ (string) request('prioritas') === (string) $nilai ? 'selected' : '' }}>{{ $label }}</option>
                @endforeach
            </select>
        </div>
        <div class="col-md-5 d-flex gap-2">
            <button class="btn btn-primary flex-fill"><i class="bi bi-funnel"></i> Terapkan</button>
            <a class="btn btn-outline-secondary" href="{{ url('/work-order') }}">Atur ulang</a>
        </div>
    </div>
</form>

<div class="kartu card">
    <div class="table-responsive"><table class="table table-hover align-middle mb-0">
        <thead><tr><th>No. WO</th><th>Aset</th><th>Jenis</th><th>Prioritas</th><th>Rencana</th><th>Status</th></tr></thead>
        <tbody>
        @forelse($daftar as $w)
            @php
                $lewat = $w->tgl_rencana && $w->tgl_rencana < date('Y-m-d');
                $pr = [1 => 'danger', 2 => 'warning'][$w->prioritas] ?? 'secondary';
            @endphp
            <tr>
                <td><a class="fw-semibold text-decoration-none" href="{{ url('/work-order/' . $w->id) }}">{{ $w->no_wo }}</a></td>
                <td>{{ $w->nama_aset }}</td>
                <td>{{ $w->jenis_wo }}</td>
                <td><span class="badge text-bg-{{ $pr }}">P{{ $w->prioritas }}</span></td>
                <td class="{{ $lewat ? 'text-danger fw-semibold' : '' }}">{{ $w->tgl_rencana ? date('d/m/Y', strtotime($w->tgl_rencana)) : '-' }}@if($lewat) <i class="bi bi-exclamation-circle"></i>@endif</td>
                <td><span class="badge text-bg-primary">{{ trim($w->status) }}</span></td>
            </tr>
        @empty
            <tr><td colspan="6" class="text-center text-muted py-4">Tidak ada work order yang cocok.</td></tr>
        @endforelse
        </tbody>
    </table></div>
    <div class="card-footer bg-white">{{ $daftar->links() }}</div>
</div>
@endsection
