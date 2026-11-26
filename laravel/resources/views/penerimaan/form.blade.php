@extends('layouts.app')

@section('judul', 'Tambah Penerimaan')

@section('isi')
@php $baris = old('items', [['kd_brg' => '', 'jumlah' => '', 'harga' => '']]); @endphp
<form method="post" action="{{ url('/penerimaan') }}" class="kartu card"><div class="card-body">
    @csrf
    <div class="row g-3 mb-4">
        <div class="col-md-4">
            <label class="form-label" for="vendor_id">Vendor</label>
            <select class="form-select" id="vendor_id" name="vendor_id" required>
                <option value="">Pilih vendor</option>
                @foreach($vendors as $v)<option value="{{ $v->id }}" {{ (string) old('vendor_id') === (string) $v->id ? 'selected' : '' }}>{{ $v->nama }}</option>@endforeach
            </select>
        </div>
        <div class="col-md-3">
            <label class="form-label" for="gudang_id">Gudang</label>
            <select class="form-select" id="gudang_id" name="gudang_id" required>
                <option value="">Pilih gudang</option>
                @foreach($gudangs as $g)<option value="{{ $g->id }}" {{ (string) old('gudang_id') === (string) $g->id ? 'selected' : '' }}>{{ $g->nama }}</option>@endforeach
            </select>
        </div>
        <div class="col-md-2"><label class="form-label" for="tgl">Tanggal</label><input type="date" class="form-control" id="tgl" name="tgl" value="{{ old('tgl', date('Y-m-d')) }}" required></div>
        <div class="col-md-3"><label class="form-label" for="ket">Keterangan</label><input class="form-control" id="ket" name="ket" maxlength="200" value="{{ old('ket') }}"></div>
    </div>

    <div class="d-flex justify-content-between align-items-center mb-2">
        <h2 class="h6 fw-bold mb-0">Barang yang diterima</h2>
        <button type="button" class="btn btn-sm btn-outline-primary" id="tambahBaris"><i class="bi bi-plus-lg"></i> Tambah baris</button>
    </div>
    <div class="table-responsive"><table class="table align-middle">
        <thead><tr><th style="width:36%">Kode barang</th><th>Jumlah</th><th>Harga satuan</th><th style="width:3rem"></th></tr></thead>
        <tbody id="barisBarang">
        @foreach($baris as $i => $b)
            <tr>
                <td><input class="form-control" name="items[{{ $i }}][kd_brg]" value="{{ $b['kd_brg'] ?? '' }}" placeholder="mis. BRG00001" required></td>
                <td><input class="form-control" type="number" step="any" min="0" name="items[{{ $i }}][jumlah]" value="{{ $b['jumlah'] ?? '' }}" required></td>
                <td><input class="form-control" type="number" step="any" min="0" name="items[{{ $i }}][harga]" value="{{ $b['harga'] ?? '' }}" required></td>
                <td><button type="button" class="btn btn-sm btn-outline-danger hapusBaris"><i class="bi bi-x-lg"></i></button></td>
            </tr>
        @endforeach
        </tbody>
    </table></div>
    <div class="d-flex gap-2">
        <button class="btn btn-primary"><i class="bi bi-check-lg"></i> Simpan penerimaan</button>
        <a class="btn btn-outline-secondary" href="{{ url('/penerimaan') }}">Batal</a>
    </div>
</div></form>
@endsection

@section('skrip')
<script>
    var tubuh = document.getElementById('barisBarang');
    var nomor = tubuh.children.length;
    document.getElementById('tambahBaris').addEventListener('click', function () {
        var tr = document.createElement('tr');
        tr.innerHTML =
            '<td><input class="form-control" name="items[' + nomor + '][kd_brg]" placeholder="mis. BRG00001" required></td>' +
            '<td><input class="form-control" type="number" step="any" min="0" name="items[' + nomor + '][jumlah]" required></td>' +
            '<td><input class="form-control" type="number" step="any" min="0" name="items[' + nomor + '][harga]" required></td>' +
            '<td><button type="button" class="btn btn-sm btn-outline-danger hapusBaris"><i class="bi bi-x-lg"></i></button></td>';
        tubuh.appendChild(tr);
        nomor++;
    });
    tubuh.addEventListener('click', function (e) {
        var tombol = e.target.closest('.hapusBaris');
        if (tombol && tubuh.children.length > 1) { tombol.closest('tr').remove(); }
    });
</script>
@endsection
