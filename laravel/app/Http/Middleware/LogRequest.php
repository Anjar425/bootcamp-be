<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;

class LogRequest
{
    public function handle(Request $request, Closure $next)
    {
        $reqId = (string) ($request->header('X-Request-ID') ?: Str::uuid());
        Log::withContext(['request_id' => $reqId]);

        $response = $next($request);
        $response->headers->set('X-Request-ID', $reqId);

        Log::info(json_encode([
            'ts' => now()->toIso8601String(),
            'request_id' => $reqId,
            'method' => $request->method(),
            'path' => $request->path(),
            'status' => $response->getStatusCode(),
        ]));

        return $response;
    }
}
