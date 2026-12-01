<?php

namespace App\Services;

use Illuminate\Support\Facades\Http;

class KlienStokGo
{
    public function ringkasanStok(): array
    {
        $baseUrl = rtrim((string) env('GO_STOK_URL', 'http://go-stok:8081'), '/');
        try {
            $response = Http::withOptions(['timeout' => 0.5, 'connect_timeout' => 0.3])->get($baseUrl . '/ringkasan');
            if ($response->successful()) {
                return $response->json() ?? [];
            }
        } catch (\Throwable $e) {
            // fallback aman agar layout Laravel tidak terdampak
        }

        return ['total_barang' => 0, 'stok_kritis' => 0];
    }
}
