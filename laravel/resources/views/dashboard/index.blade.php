@extends('layouts.app')

@section('judul', 'Dashboard')

@section('isi')
@php
    $rp = function ($n) { return 'Rp ' . number_format((float) $n, 0, ',', '.'); };
    $angka = function ($n) { return number_format((float) $n, 0, ',', '.'); };
    $kartu = [
        ['Mutasi Bulan Ini', $angka($kpi['mutasi_bulan_ini'] ?? 0), 'bi-arrow-left-right', 'primary'],
        ['Keluar Bulan Ini', $angka($kpi['keluar_bulan_ini'] ?? 0), 'bi-box-arrow-up', 'warning'],
        ['Nilai Persediaan', $rp($kpi['nilai_persediaan'] ?? 0), 'bi-cash-stack', 'success'],
        ['WO Terbuka', $angka($kpi['wo_terbuka'] ?? 0), 'bi-tools', 'info'],
        ['Di Bawah Minimum', $angka($kpi['barang_di_bawah_minimum'] ?? 0), 'bi-exclamation-diamond', 'danger'],
        ['Aset Bermasalah', $angka($kpi['aset_bermasalah'] ?? 0), 'bi-pc-display', 'secondary'],
    ];
@endphp

<div class="row g-3 mb-3">
    @foreach($kartu as [$nama, $nilai, $ikon, $warna])
    <div class="col-6 col-xl-4 col-xxl-2">
        <div class="kartu card kpi h-100"><div class="card-body d-flex align-items-center gap-3">
            <div class="ikon bg-{{ $warna }}-subtle text-{{ $warna }}-emphasis"><i class="bi {{ $ikon }}"></i></div>
            <div class="min-w-0"><div class="text-muted small">{{ $nama }}</div><div class="nilai text-nowrap">{{ $nilai }}</div></div>
        </div></div>
    </div>
    @endforeach
</div>

<div class="row g-3 mb-3">
    <div class="col-lg-8">
        <div class="kartu card h-100"><div class="card-body">
            <h2 class="h6 fw-bold mb-3">Mutasi Stok 30 Hari Terakhir</h2>
            <div style="height:280px"><canvas id="grafikMutasi"></canvas></div>
        </div></div>
    </div>
    <div class="col-lg-4">
        <div class="kartu card h-100"><div class="card-body">
            <h2 class="h6 fw-bold mb-3">Work Order Terbuka per Status</h2>
            <div style="height:280px"><canvas id="grafikWo"></canvas></div>
        </div></div>
    </div>
</div>

<div class="row g-3">
    <div class="col-lg-6">
        <div class="kartu card h-100">
            <div class="card-header bg-white fw-bold border-0 pt-3">WO Terlambat <small class="text-muted fw-normal">10 teratas</small></div>
            <div class="table-responsive"><table class="table table-hover mb-0">
                <thead><tr><th>No. WO</th><th>Rencana</th><th class="text-end">Terlambat</th></tr></thead>
                <tbody>
                @forelse($terlambat as $w)
                    <tr>
                        <td><a class="text-decoration-none fw-semibold" href="{{ url('/work-order/' . $w->id) }}">{{ $w->no_wo }}</a></td>
                        <td>{{ $w->tgl_rencana ? date('d/m/Y', strtotime($w->tgl_rencana)) : '-' }}</td>
                        <td class="text-end"><span class="badge text-bg-danger">{{ $w->hari_terlambat }} hari</span></td>
                    </tr>
                @empty
                    <tr><td colspan="3" class="text-center text-muted py-4">Tidak ada WO terlambat.</td></tr>
                @endforelse
                </tbody>
            </table></div>
        </div>
    </div>
    <div class="col-lg-6">
        <div class="kartu card h-100">
            <div class="card-header bg-white fw-bold border-0 pt-3">Stok Minimum <small class="text-muted fw-normal">10 teratas</small></div>
            <div class="table-responsive"><table class="table table-hover mb-0">
                <thead><tr><th>Barang</th><th class="text-end">Stok</th><th class="text-end">Minimum</th></tr></thead>
                <tbody>
                @forelse($minimum as $b)
                    <tr>
                        <td><a class="text-decoration-none fw-semibold" href="{{ url('/barang/' . $b->id) }}">{{ $b->kd_brg }}</a> <span class="text-muted">{{ $b->nama }}</span></td>
                        <td class="text-end text-danger fw-semibold">{{ $angka($b->stok_total) }}</td>
                        <td class="text-end">{{ $angka($b->stok_min) }}</td>
                    </tr>
                @empty
                    <tr><td colspan="3" class="text-center text-muted py-4">Semua stok di atas minimum.</td></tr>
                @endforelse
                </tbody>
            </table></div>
        </div>
    </div>
</div>
@endsection

@section('skrip')
<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.4/dist/chart.umd.js"></script>
<script>
    var data = @json($grafik);
    var warna = ['#2a9d8f', '#e76f51', '#3a86ff', '#f4a261', '#8d99ae'];
    new Chart(document.getElementById('grafikMutasi'), {
        type: 'line',
        data: {
            labels: data.label,
            datasets: data.mutasi.map(function (s, i) {
                return { label: s.jenis, data: s.data, borderColor: warna[i % warna.length], backgroundColor: warna[i % warna.length] + '22', fill: true, tension: .3, pointRadius: 2 };
            })
        },
        options: { maintainAspectRatio: false, interaction: { mode: 'index', intersect: false }, scales: { y: { beginAtZero: true } } }
    });
    new Chart(document.getElementById('grafikWo'), {
        type: 'doughnut',
        data: { labels: data.wo.label, datasets: [{ data: data.wo.data, backgroundColor: warna }] },
        options: { maintainAspectRatio: false, plugins: { legend: { position: 'bottom' } } }
    });
</script>
@endsection
