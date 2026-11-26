<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

class HanyaParameterTeks
{
    // Parameter query berbentuk array (?q[]=x) tidak dipakai layar mana pun; buang saja.
    public function handle(Request $request, Closure $next)
    {
        $request->query->replace(array_filter($request->query->all(), 'is_scalar'));

        return $next($request);
    }
}
