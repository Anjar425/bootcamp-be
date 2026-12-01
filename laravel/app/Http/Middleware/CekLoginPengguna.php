<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

class CekLoginPengguna
{
    public function handle(Request $request, Closure $next)
    {
        if (! $request->session()->has('pengguna')) {
            return redirect('/login');
        }

        return $next($request);
    }
}
