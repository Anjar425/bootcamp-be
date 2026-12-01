<?php

namespace App\Services;

use Illuminate\Http\Request;

class Param
{
    public static function teks(Request $request, string $kunci): string
    {
        $nilai = $request->query($kunci);

        return is_string($nilai) ? trim($nilai) : '';
    }

    // Bilangan bulat positif yang muat di kolom integer; selain itu dianggap tidak diisi.
    public static function bilangan(Request $request, string $kunci, int $maks = 2147483647): ?int
    {
        $nilai = $request->query($kunci);
        if (! is_string($nilai) || ! preg_match('/^[0-9]{1,10}$/', $nilai) || (int) $nilai > $maks) {
            return null;
        }

        return (int) $nilai;
    }
}
