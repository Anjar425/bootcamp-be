<!doctype html>
<html lang="id">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Masuk — SIMIN</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.3/dist/css/bootstrap.min.css" rel="stylesheet">
    <link href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/font/bootstrap-icons.min.css" rel="stylesheet">
    <style>
        body { min-height: 100vh; background: linear-gradient(135deg, #14213d 0%, #2a4a8a 55%, #3a86ff 100%); }
        .kartu-masuk { max-width: 400px; border: 0; border-radius: 1rem; box-shadow: 0 20px 50px rgba(0,0,0,.3); }
        .logo { width: 3.5rem; height: 3.5rem; border-radius: 1rem; background: #14213d; color: #5ec2ff; font-size: 1.7rem; }
    </style>
</head>
<body class="d-flex align-items-center justify-content-center p-3">
<div class="card kartu-masuk w-100">
    <div class="card-body p-4 p-sm-5">
        <div class="text-center mb-4">
            <div class="logo d-inline-flex align-items-center justify-content-center mb-3"><i class="bi bi-box-seam-fill"></i></div>
            <h1 class="h4 fw-bold mb-0">SIMIN</h1>
            <p class="text-muted small mb-0">Sistem Inventori &amp; Maintenance</p>
        </div>
        @if(session('gagal'))
            <div class="alert alert-danger py-2 small"><i class="bi bi-exclamation-triangle me-1"></i> {{ session('gagal') }}</div>
        @endif
        <form method="post" action="{{ url('/login') }}">
            @csrf
            <div class="mb-3">
                <label class="form-label small fw-semibold" for="username">Username</label>
                <div class="input-group"><span class="input-group-text"><i class="bi bi-person"></i></span>
                    <input class="form-control" id="username" name="username" value="{{ old('username') }}" autofocus required></div>
            </div>
            <div class="mb-4">
                <label class="form-label small fw-semibold" for="sandi">Sandi</label>
                <div class="input-group"><span class="input-group-text"><i class="bi bi-lock"></i></span>
                    <input class="form-control" id="sandi" name="sandi" type="password" required></div>
            </div>
            <button class="btn btn-primary w-100 py-2 fw-semibold">Masuk</button>
        </form>
    </div>
</div>
</body>
</html>
