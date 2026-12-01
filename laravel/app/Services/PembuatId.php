<?php

namespace App\Services;

use Illuminate\Support\Facades\DB;

class PembuatId
{
    /**
     * ID berikutnya untuk tabel yang kolom id-nya bisa tanpa sequence.
     * Panggil di dalam DB::transaction supaya kunci tabel berlaku sampai INSERT selesai.
     */
    public static function berikut(string $tabel): int
    {
        if (! in_array($tabel, ['barang', 'vendor', 'vendor_kontak'], true)) {
            throw new \InvalidArgumentException('Tabel tidak didukung: ' . $tabel);
        }

        $seq = DB::selectOne("SELECT pg_get_serial_sequence(?, 'id') AS seq", [$tabel])->seq;
        if ($seq) {
            // Sequence bisa tertinggal dari MAX(id); lewati id yang sudah dipakai.
            for ($i = 0; $i < 1000; $i++) {
                $id = (int) DB::selectOne('SELECT nextval(?) AS id', [$seq])->id;
                if (! DB::table($tabel)->where('id', $id)->exists()) {
                    return $id;
                }
            }
            throw new \RuntimeException('Sequence ' . $seq . ' terlalu tertinggal dari data');
        }

        DB::statement('LOCK TABLE ' . $tabel . ' IN SHARE ROW EXCLUSIVE MODE');

        return (int) DB::selectOne('SELECT COALESCE(MAX(id), 0) + 1 AS id FROM ' . $tabel)->id;
    }
}
