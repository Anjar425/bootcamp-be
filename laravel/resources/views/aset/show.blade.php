@extends('layouts.app')

@section('judul', 'Detail Aset')

@section('isi')
<div class="row g-3">
    <div class="col-lg-5">
        <div class="kartu card h-100"><div class="card-body">
            <div class="d-flex justify-content-between align-items-start mb-3">
                <div><div class="text-muted small">{{ $aset->kd_ast }}</div><h2 class="h5 fw-bold mb-0">{{ $aset->nama }}</h2></div>
                @php $warna = ['AKTIF' => 'success', 'RUSAK' => 'danger'][$aset->status] ?? 'secondary'; @endphp
                <span class="badge text-bg-{{ $warna }}">{{ $aset->status }}</span>
            </div>
            <dl class="row mb-0">
                <dt class="col-5 text-muted fw-normal">Kategori</dt><dd class="col-7">{{ optional($aset->kategori)->nama ?? '-' }}</dd>
                <dt class="col-5 text-muted fw-normal">Lokasi</dt><dd class="col-7">{{ optional($aset->lokasi)->nama ?? '-' }}</dd>
                <dt class="col-5 text-muted fw-normal">Vendor</dt><dd class="col-7">{{ $vendor ?? '-' }}</dd>
                <dt class="col-5 text-muted fw-normal">Nilai beli</dt><dd class="col-7">Rp {{ number_format((float) $aset->nilai_beli, 0, ',', '.') }}</dd>
                <dt class="col-5 text-muted fw-normal">Kondisi</dt><dd class="col-7">{{ trim((string) $aset->kd_kond) ?: '-' }}</dd>
            </dl>
        </div></div>
    </div>
    <div class="col-lg-7">
        <div class="kartu card h-100">
            <div class="card-header bg-white fw-bold border-0 pt-3">Garansi</div>
            <div class="table-responsive"><table class="table mb-0">
                <thead><tr><th>Vendor</th><th>Mulai</th><th>Selesai</th><th>Status</th></tr></thead>
                <tbody>
                @forelse($garansi as $g)
                    @php $aktif = $g->selesai && $g->selesai >= date('Y-m-d'); @endphp
                    <tr>
                        <td>{{ $g->vendor ?? '-' }}</td>
                        <td>{{ $g->mulai ? date('d/m/Y', strtotime($g->mulai)) : '-' }}</td>
                        <td>{{ $g->selesai ? date('d/m/Y', strtotime($g->selesai)) : '-' }}</td>
                        <td><span class="badge text-bg-{{ $aktif ? 'success' : 'secondary' }}">{{ $aktif ? 'Berlaku' : 'Habis' }}</span></td>
                    </tr>
                @empty
                    <tr><td colspan="4" class="text-center text-muted py-4">Tidak ada data garansi.</td></tr>
                @endforelse
                </tbody>
            </table></div>
        </div>
    </div>
</div>

<div class="kartu card mt-3">
    <div class="card-header bg-white fw-bold border-0 pt-3">Work Order Terakhir <small class="text-muted fw-normal">20 terbaru</small></div>
    <div class="table-responsive"><table class="table table-hover mb-0">
        <thead><tr><th>No. WO</th><th>Jenis</th><th>Status</th><th>Rencana</th></tr></thead>
        <tbody>
        @forelse($workOrders as $w)
            <tr>
                <td><a class="fw-semibold text-decoration-none" href="{{ url('/work-order/' . $w->id) }}">{{ $w->no_wo }}</a></td>
                <td>{{ $w->jenis_wo }}</td>
                <td><span class="badge text-bg-{{ trim($w->status) === 'SELESAI' ? 'success' : 'primary' }}">{{ trim($w->status) }}</span></td>
                <td>{{ $w->tgl_rencana ? date('d/m/Y', strtotime($w->tgl_rencana)) : '-' }}</td>
            </tr>
        @empty
            <tr><td colspan="4" class="text-center text-muted py-4">Belum ada work order.</td></tr>
        @endforelse
        </tbody>
    </table></div>
</div>
<a href="{{ url('/aset') }}" class="btn btn-link mt-3 ps-0"><i class="bi bi-arrow-left"></i> Kembali ke daftar</a>
@endsection
