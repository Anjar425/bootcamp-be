<!doctype html>
<html lang="id">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>@yield('judul', 'SIMIN') — SIMIN</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.3/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/font/bootstrap-icons.min.css" rel="stylesheet">
    <style>
        :root { --simin-gelap: #14213d; --simin-aksen: #3a86ff; --simin-latar: #f4f6fb; }
        body { background: var(--simin-latar); font-size: .92rem; }
        .sisi { width: 250px; min-height: 100vh; background: linear-gradient(180deg, #14213d 0%, #1d2f5a 100%); }
        .sisi .merek { color: #fff; padding: 1.1rem 1.25rem; border-bottom: 1px solid rgba(255,255,255,.08); }
        .sisi .merek small { display: block; color: #9fb1d6; font-size: .68rem; letter-spacing: .02em; }
        .sisi .nav-link { color: #c3cfe8; border-radius: .5rem; margin: .1rem .75rem; padding: .55rem .8rem; }
        .sisi .nav-link i { width: 1.4rem; display: inline-block; }
        .sisi .nav-link:hover { background: rgba(255,255,255,.08); color: #fff; }
        .sisi .nav-link.active { background: var(--simin-aksen); color: #fff; box-shadow: 0 4px 12px rgba(58,134,255,.35); }
        .atas { background: #fff; box-shadow: 0 1px 6px rgba(20,33,61,.08); }
        .kartu { border: 0; border-radius: .75rem; box-shadow: 0 2px 10px rgba(20,33,61,.06); }
        .kpi .ikon { width: 2.8rem; height: 2.8rem; border-radius: .7rem; display: flex; align-items: center; justify-content: center; font-size: 1.3rem; }
        .kpi .nilai { font-size: 1.45rem; font-weight: 700; color: var(--simin-gelap); }
        .table > :not(caption) > * > * { padding: .6rem .75rem; }
        .table thead th { font-size: .75rem; text-transform: uppercase; letter-spacing: .04em; color: #6b7a99; background: #f8f9fd; white-space: nowrap; }
        @media (min-width: 992px) { .sisi { position: sticky; top: 0; height: 100vh; overflow-y: auto; } }
    </style>
</head>
<body>
@php $pengguna = session('pengguna'); @endphp
<div class="d-flex">
    <aside class="sisi offcanvas-lg offcanvas-start flex-shrink-0" tabindex="-1" id="menuSisi">
        <div class="merek d-flex justify-content-between align-items-start">
            <div>
                <span class="fs-5 fw-bold"><i class="bi bi-box-seam-fill text-info me-1"></i> SIMIN</span>
                <small>Sistem Inventori &amp; Maintenance</small>
            </div>
            <button type="button" class="btn-close btn-close-white d-lg-none" data-bs-dismiss="offcanvas" data-bs-target="#menuSisi"></button>
        </div>
        <nav class="nav flex-column py-3">
        @if($pengguna)
            <a class="nav-link {{ request()->is('dashboard') ? 'active' : '' }}" href="{{ url('/dashboard') }}"><i class="bi bi-speedometer2"></i> Dashboard</a>
            <a class="nav-link {{ request()->is('barang*') ? 'active' : '' }}" href="{{ url('/barang') }}"><i class="bi bi-boxes"></i> Barang</a>
            <a class="nav-link {{ request()->is('penerimaan*') ? 'active' : '' }}" href="{{ url('/penerimaan') }}"><i class="bi bi-truck"></i> Penerimaan</a>
            <a class="nav-link {{ request()->is('aset*') ? 'active' : '' }}" href="{{ url('/aset') }}"><i class="bi bi-pc-display"></i> Aset</a>
            <a class="nav-link {{ request()->is('work-order*') ? 'active' : '' }}" href="{{ url('/work-order') }}"><i class="bi bi-tools"></i> Work Order</a>
            <a class="nav-link {{ request()->is('vendor*') ? 'active' : '' }}" href="{{ url('/vendor') }}"><i class="bi bi-building"></i> Vendor</a>
            <a class="nav-link {{ request()->is('laporan*') ? 'active' : '' }}" href="{{ url('/laporan/mutasi') }}"><i class="bi bi-graph-up-arrow"></i> Laporan Mutasi</a>
        @else
            <a class="nav-link" href="{{ url('/login') }}"><i class="bi bi-box-arrow-in-right"></i> Masuk</a>
        @endif
        </nav>
    </aside>

    <div class="flex-grow-1 min-vh-100" style="min-width:0">
        <header class="atas d-flex align-items-center px-3 px-lg-4 py-2">
            <button class="btn btn-light d-lg-none me-2" type="button" data-bs-toggle="offcanvas" data-bs-target="#menuSisi"><i class="bi bi-list fs-5"></i></button>
            <nav aria-label="breadcrumb" class="me-auto">
                <ol class="breadcrumb mb-0 small">
                    <li class="breadcrumb-item"><a href="{{ url($pengguna ? '/dashboard' : '/login') }}" class="text-decoration-none">SIMIN</a></li>
                    <li class="breadcrumb-item active">@yield('judul', 'Halaman')</li>
                </ol>
            </nav>
            @if($pengguna)
                <div class="text-end me-3 d-none d-sm-block lh-sm">
                    <div class="fw-semibold">{{ $pengguna['nama'] }}</div>
                    <small class="text-muted text-uppercase">{{ $pengguna['peran'] }}</small>
                </div>
                <form method="post" action="{{ url('/logout') }}">
                    @csrf
                    <button class="btn btn-outline-secondary btn-sm"><i class="bi bi-box-arrow-right"></i> Keluar</button>
                </form>
            @else
                <a class="btn btn-primary btn-sm" href="{{ url('/login') }}">Masuk</a>
            @endif
        </header>

        <main class="p-3 p-lg-4">
            <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
                <h1 class="h4 fw-bold mb-0" style="color:var(--simin-gelap)">@yield('judul', 'Halaman')</h1>
                <div>@yield('aksi')</div>
            </div>
            @if(session('sukses'))
                <div class="alert alert-success alert-dismissible fade show"><i class="bi bi-check-circle me-1"></i> {{ session('sukses') }}<button type="button" class="btn-close" data-bs-dismiss="alert"></button></div>
            @endif
            @if(session('gagal'))
                <div class="alert alert-danger alert-dismissible fade show"><i class="bi bi-exclamation-triangle me-1"></i> {{ session('gagal') }}<button type="button" class="btn-close" data-bs-dismiss="alert"></button></div>
            @endif
            @if(isset($errors) && $errors->any())
                <div class="alert alert-danger"><ul class="mb-0 ps-3">@foreach($errors->all() as $pesan)<li>{{ $pesan }}</li>@endforeach</ul></div>
            @endif
            @yield('isi')
        </main>
    </div>
</div>
<script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.3/dist/js/bootstrap.bundle.min.js"></script>
@yield('skrip')
</body>
</html>
