@extends('layouts.app')

@section('judul', 'Laporan Mutasi Stok')

@section('aksi')
    <a class="btn btn-outline-success" href="{{ url('/ekspor/mutasi') }}?awal={{ $dari }}&akhir={{ $sampai }}"><i class="bi bi-download"></i> Unduh CSV</a>
@endsection

@section('isi')
<form method="get" class="kartu card card-body mb-3">
    <div class="row g-2 align-items-end">
        <div class="col-6 col-md-2"><label class="form-label small mb-1" for="dari">Dari</label><input type="date" class="form-control" id="dari" name="dari" value="{{ $dari }}"></div>
        <div class="col-6 col-md-2"><label class="form-label small mb-1" for="sampai">Sampai</label><input type="date" class="form-control" id="sampai" name="sampai" value="{{ $sampai }}"></div>
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="gudang_id">Gudang</label>
            <select class="form-select" id="gudang_id" name="gudang_id">
                <option value="">Semua</option>
                @foreach($gudangs as $g)<option value="{{ $g->id }}" {{ (string) request('gudang_id') === (string) $g->id ? 'selected' : '' }}>{{ $g->nama }}</option>@endforeach
            </select>
        </div>
        <div class="col-6 col-md-2">
            <label class="form-label small mb-1" for="jenis">Jenis</label>
            <select class="form-select" id="jenis" name="jenis">
                <option value="">Semua</option>
                @foreach($jenisList as $j)<option value="{{ $j }}" {{ request('jenis') === $j ? 'selected' : '' }}>{{ $j }}</option>@endforeach
            </select>
        </div>
        <div class="col-md-2"><label class="form-label small mb-1" for="kd_brg">Kode barang</label><input class="form-control" id="kd_brg" name="kd_brg" value="{{ request('kd_brg') }}" placeholder="awalan kode"></div>
        <div class="col-md-2 d-flex gap-2">
            <button class="btn btn-primary flex-fill"><i class="bi bi-funnel"></i> Tampilkan</button>
        </div>
    </div>
    <div class="form-text mt-2">Rentang maksimal 92 hari. Unduhan CSV mengikuti rentang tanggal saja; filter gudang, jenis, dan barang tidak ikut.</div>
</form>

<div class="row g-3 mb-3">
    @forelse($ringkas as $jenis => $r)
    <div class="col-6 col-lg-3"><div class="kartu card kpi"><div class="card-body">
        <div class="text-muted small">{{ $jenis }}</div>
        <div class="nilai">{{ number_format($r['jumlah'], 0, ',', '.') }}</div>
        <div class="small text-muted">{{ number_format($r['transaksi'], 0, ',', '.') }} transaksi</div>
    </div></div></div>
    @empty
    <div class="col-12"><div class="alert alert-light border mb-0">Tidak ada mutasi pada rentang ini.</div></div>
    @endforelse
</div>

<div class="kartu card mb-3"><div class="card-body">
    <h2 class="h6 fw-bold mb-3">Jumlah Mutasi per Hari</h2>
    <div style="height:260px"><canvas id="grafikLaporan"></canvas></div>
</div></div>

<div class="kartu card">
    <div class="table-responsive"><table class="table table-hover align-middle mb-0">
        <thead><tr><th>Waktu</th><th>Barang</th><th>Jenis</th><th class="text-end">Jumlah</th><th class="text-end">Harga</th><th>Gudang</th></tr></thead>
        <tbody>
        @forelse($baris as $m)
            <tr>
                <td class="text-nowrap">{{ date('d/m/Y H:i', strtotime($m->tgl)) }}</td>
                <td><span class="fw-semibold">{{ $m->kd_brg }}</span> <span class="text-muted">{{ $m->nama }}</span></td>
                <td><span class="badge text-bg-{{ trim($m->jenis) === 'MASUK' ? 'success' : 'warning' }}">{{ trim($m->jenis) }}</span></td>
                <td class="text-end">{{ number_format((float) $m->jumlah, 0, ',', '.') }}</td>
                <td class="text-end">{{ $m->harga !== null ? 'Rp ' . number_format((float) $m->harga, 0, ',', '.') : '-' }}</td>
                <td>{{ $m->gudang_id }}</td>
            </tr>
        @empty
            <tr><td colspan="6" class="text-center text-muted py-4">Tidak ada data.</td></tr>
        @endforelse
        </tbody>
    </table></div>
    <div class="card-footer bg-white d-flex flex-wrap justify-content-between align-items-center gap-2">
        <small class="text-muted">Halaman {{ $baris->currentPage() }}</small>
        {{ $baris->links() }}
    </div>
</div>
@endsection

@section('skrip')
<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.4/dist/chart.umd.js"></script>
<script>
    var data = @json($grafik);
    var warna = ['#2a9d8f', '#e76f51', '#3a86ff', '#f4a261', '#8d99ae'];
    new Chart(document.getElementById('grafikLaporan'), {
        type: 'bar',
        data: {
            labels: data.label,
            datasets: data.seri.map(function (s, i) { return { label: s.jenis, data: s.data, backgroundColor: warna[i % warna.length] }; })
        },
        options: { maintainAspectRatio: false, scales: { y: { beginAtZero: true } } }
    });
</script>
@endsection
