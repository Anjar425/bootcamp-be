<?php

namespace App\Http\Middleware;

use Closure;
use DateTime;
use Illuminate\Http\Request;

class NormalisasiTanggal
{
    public function handle(Request $request, Closure $next)
    {
        foreach (['tgl', 'tgl_rencana'] as $field) {
            $val = $request->input($field);
            if (is_string($val) && preg_match('/^\d{2}\/\d{2}\/\d{4}$/', $val)) {
                $dt = DateTime::createFromFormat('d/m/Y', $val);
                if ($dt !== false) {
                    $request->merge([$field => $dt->format('Y-m-d')]);
                }
            }
        }

        return $next($request);
    }
}
