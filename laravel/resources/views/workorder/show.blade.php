@extends('layouts.app')

@section('judul', 'Detail Work Order')

@section('isi')
<div class="row g-3">
    <div class="col-lg-5">
        <div class="kartu card h-100"><div class="card-body">
            <div class="d-flex justify-content-between align-items-start mb-3">
                <div><div class="text-muted small">No. WO</div><h2 class="h5 fw-bold mb-0">{{ $wo->no_wo }}</h2></div>
                <span class="badge text-bg-primary" id="statusWo" data-status="{{ trim($wo->status) }}">{{ trim($wo->status) }}</span>
            </div>
            <dl class="row mb-0">
                <dt class="col-5 text-muted fw-normal">Aset</dt>
                <dd class="col-7">@if($aset)<a class="text-decoration-none" href="{{ url('/aset/' . $aset->id) }}">{{ $aset->kd_ast }}</a><br><small class="text-muted">{{ $aset->nama }}</small>@else - @endif</dd>
                <dt class="col-5 text-muted fw-normal">Lokasi</dt><dd class="col-7">{{ $lokasi ?? '-' }}</dd>
                <dt class="col-5 text-muted fw-normal">Jenis</dt><dd class="col-7">{{ $wo->jenis_wo }}</dd>
                <dt class="col-5 text-muted fw-normal">Prioritas</dt><dd class="col-7">P{{ $wo->prioritas }}</dd>
                <dt class="col-5 text-muted fw-normal">Biaya estimasi</dt><dd class="col-7">Rp {{ number_format((float) $wo->biaya_estimasi, 0, ',', '.') }}</dd>
                <dt class="col-5 text-muted fw-normal">Total biaya</dt><dd class="col-7">Rp {{ number_format($wo->total_biaya, 0, ',', '.') }}</dd>
            </dl>
        </div></div>
    </div>
    <div class="col-lg-7">
        <form method="post" action="{{ url('/work-order/' . $wo->id) }}" class="kartu card h-100"><div class="card-body">
            @csrf @method('PUT')
            <h2 class="h6 fw-bold mb-3">Perbarui Work Order</h2>
            <div class="row g-3">
                <div class="col-md-6">
                    <label class="form-label" for="status">Status</label>
                    <select class="form-select" id="status" name="status">
                        @foreach($daftarStatus as $st)<option value="{{ $st }}" {{ old('status', trim($wo->status)) === $st ? 'selected' : '' }}>{{ $st }}</option>@endforeach
                    </select>
                </div>
                <div class="col-md-6">
                    <label class="form-label" for="tgl_rencana">Tanggal rencana</label>
                    <input type="date" class="form-control" id="tgl_rencana" name="tgl_rencana" value="{{ old('tgl_rencana', $wo->tgl_rencana ? date('Y-m-d', strtotime($wo->tgl_rencana)) : '') }}">
                </div>
                <div class="col-12">
                    <label class="form-label" for="teknisi_id">Teknisi</label>
                    <select class="form-select" id="teknisi_id" name="teknisi_id">
                        <option value="">Belum ditugaskan</option>
                        @foreach($teknisis as $t)<option value="{{ $t->id }}" {{ (string) old('teknisi_id', $wo->teknisi_id) === (string) $t->id ? 'selected' : '' }}>{{ $t->nama }}</option>@endforeach
                    </select>
                </div>
                <div class="col-12">
                    <label class="form-label" for="keterangan">Keterangan</label>
                    <textarea class="form-control" id="keterangan" name="keterangan" rows="3" maxlength="255">{{ old('keterangan', $wo->keterangan) }}</textarea>
                </div>
            </div>
            <div class="mt-3"><button class="btn btn-primary"><i class="bi bi-check-lg"></i> Simpan</button>
                <a class="btn btn-outline-secondary" href="{{ url('/work-order') }}">Kembali</a></div>
        </div></form>
    </div>
</div>
@endsection
