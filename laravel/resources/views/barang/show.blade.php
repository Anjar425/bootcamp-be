@extends('layouts.app')

@section('judul', 'Detail Barang')

@section('aksi')
    <a href="{{ url('/barang/' . $barang->id . '/edit') }}" class="btn btn-outline-primary"><i class="bi bi-pencil"></i> Ubah</a>
@endsection

@section('isi')
<div class="row g-3">
    <div class="col-lg-5">
        <div class="kartu card h-100"><div class="card-body">
            <div class="d-flex justify-content-between align-items-start mb-2">
                <div><div class="text-muted small">{{ $barang->kd_brg }}</div><h2 class="h5 fw-bold mb-0">{{ $barang->nama }}</h2></div>
                <span class="badge text-bg-{{ $barang->aktif ? 'success' : 'secondary' }}">{{ $barang->aktif ? 'Aktif' : 'Nonaktif' }}</span>
            </div>
            <dl class="row mb-3">
                <dt class="col-5 text-muted fw-normal">Kategori</dt><dd class="col-7">{{ $kategori ?? '-' }}</dd>
                <dt class="col-5 text-muted fw-normal">Satuan</dt><dd class="col-7">{{ $barang->satuan }}</dd>
                <dt class="col-5 text-muted fw-normal">Stok total</dt><dd class="col-7">{{ number_format((float) $barang->stok_total, 0, ',', '.') }}</dd>
                <dt class="col-5 text-muted fw-normal">Stok minimum</dt><dd class="col-7">{{ number_format((float) $barang->stok_min, 0, ',', '.') }}</dd>
                <dt class="col-5 text-muted fw-normal">Harga beli terakhir</dt><dd class="col-7">Rp {{ number_format((float) $barang->harga_beli_terakhir, 0, ',', '.') }}</dd>
            </dl>
            @if($barang->aktif)
            <form method="post" action="{{ url('/barang/' . $barang->id . '/nonaktifkan') }}" onsubmit="return confirm('Nonaktifkan barang ini?')">
                @csrf
                <button class="btn btn-outline-danger btn-sm"><i class="bi bi-slash-circle"></i> Nonaktifkan</button>
            </form>
            @endif
        </div></div>
    </div>
    <div class="col-lg-7">
        <div class="kartu card h-100">
            <div class="card-header bg-white fw-bold border-0 pt-3">Stok per Gudang</div>
            <div class="table-responsive"><table class="table mb-0">
                <thead><tr><th>Gudang</th><th class="text-end">Qty</th><th class="text-end">Harga rata-rata</th></tr></thead>
                <tbody>
                @forelse($stok as $s)
                    <tr><td>{{ $s->gudang }}</td><td class="text-end">{{ number_format((float) $s->qty, 0, ',', '.') }}</td><td class="text-end">Rp {{ number_format((float) $s->harga_rata, 0, ',', '.') }}</td></tr>
                @empty
                    <tr><td colspan="3" class="text-center text-muted py-4">Belum ada saldo di gudang mana pun.</td></tr>
                @endforelse
                </tbody>
            </table></div>
        </div>
    </div>
</div>
<a href="{{ url('/barang') }}" class="btn btn-link mt-3 ps-0"><i class="bi bi-arrow-left"></i> Kembali ke daftar</a>
@endsection
