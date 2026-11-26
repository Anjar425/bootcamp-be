<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\RateLimiter;

class LoginController extends Controller
{
    public function form(Request $request)
    {
        if ($request->session()->has('pengguna')) {
            return redirect('/dashboard');
        }

        return view('auth.login');
    }

    public function masuk(Request $request)
    {
        $username = is_string($request->input('username')) ? trim($request->input('username')) : '';
        $sandi = is_string($request->input('sandi')) ? $request->input('sandi') : '';
        $gagal = redirect('/login')->withInput(['username' => $username])
            ->with('gagal', 'Username atau sandi salah');

        if ($username === '' || $sandi === '') {
            return $gagal;
        }

        $kunci = 'login:' . strtolower($username) . '|' . $request->ip();
        if (RateLimiter::tooManyAttempts($kunci, 10)) {
            $menit = (int) ceil(RateLimiter::availableIn($kunci) / 60);

            return redirect('/login')->withInput(['username' => $username])
                ->with('gagal', 'Terlalu banyak percobaan masuk. Coba lagi dalam ' . $menit . ' menit.');
        }

        $row = DB::selectOne('SELECT fn_login(?, ?) AS ok', [$username, $sandi]);
        $user = ($row && $row->ok) ? DB::table('pengguna')->where('username', $username)->first() : null;
        if (! $user || ! $user->aktif) {
            RateLimiter::hit($kunci, 900);

            return $gagal;
        }
        RateLimiter::clear($kunci);

        DB::table('pengguna')->where('id', $user->id)->update(['login_terakhir' => now()]);

        $request->session()->regenerate();
        $request->session()->put('pengguna', [
            'id' => (int) $user->id,
            'username' => $user->username,
            'nama' => $user->nama,
            'peran' => $user->peran,
            'gudang_id' => $user->gudang_id,
        ]);

        return redirect('/dashboard');
    }

    public function keluar(Request $request)
    {
        $request->session()->invalidate();
        $request->session()->regenerateToken();

        return redirect('/login')->with('sukses', 'Anda sudah keluar.');
    }
}
