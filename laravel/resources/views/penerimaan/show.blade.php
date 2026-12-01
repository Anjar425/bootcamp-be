@extends('layouts.app')

@section('judul', 'Detail Penerimaan')

@section('isi')
<div class="kartu card mb-3"><div class="card-body">
    <div class="row g-3">
        <div class="col-md-3"><div class="text-muted small">No. Dokumen</div><div class="fw-bold">{{ $p->no_dok }}</div></div>
        <div class="col-md-2"><div class="text-muted small">Tanggal</div><div>{{ $p->tgl ? date('d/m/Y', strtotime($p->tgl)) : '-' }}</div></div>
        <div class="col-md-3"><div class="text-muted small">Vendor</div><div>{{ $p->vendor }}</div></div>
        <div class="col-md-2"><div class="text-muted small">Gudang</div><div>{{ $p->gudang }}</div></div>
        <div class="col-md-2"><div class="text-muted small">Total</div><div class="fw-bold fs-5">Rp {{ number_format((float) $total, 2, ',', '.') }}</div></div>
    </div>
    @if($p->ket)<hr><div class="text-muted small">Keterangan</div><div>{{ $p->ket }}</div>@endif
</div></div>

<div class="kartu card">
    <div class="card-header bg-white fw-bold border-0 pt-3">Rincian Barang</div>
    <div class="table-responsive"><table class="table mb-0">
        <thead><tr><th>Kode</th><th>Nama</th><th class="text-end">Jumlah</th><th class="text-end">Harga</th><th class="text-end">Subtotal</th></tr></thead>
        <tbody>
        @foreach($baris as $r)
            <tr>
                <td>{{ $r->kd_brg }}</td><td>{{ $r->nama }}</td>
                <td class="text-end">{{ rtrim(rtrim(number_format((float) $r->qty, 3, ',', '.'), '0'), ',') }} {{ $r->satuan }}</td>
                <td class="text-end">Rp {{ number_format((float) $r->harga, 2, ',', '.') }}</td>
                <td class="text-end">Rp {{ number_format((float) $r->subtotal, 2, ',', '.') }}</td>
            </tr>
        @endforeach
        </tbody>
    </table></div>
</div>
<a href="{{ url('/penerimaan') }}" class="btn btn-link mt-3 ps-0"><i class="bi bi-arrow-left"></i> Kembali ke daftar</a>
@endsection
