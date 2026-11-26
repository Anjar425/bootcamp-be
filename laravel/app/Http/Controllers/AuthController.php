<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AuthController extends Controller
{
    public function login(Request $request): JsonResponse
    {
        $username = (string) $request->input('username', '');
        $sandi = (string) $request->input('sandi', '');

        $row = DB::selectOne('SELECT fn_login(?, ?) AS ok', [$username, $sandi]);
        if (! $row || ! $row->ok) {
            return response()->json(['message' => 'Kredensial tidak valid'], 401);
        }

        $user = DB::table('pengguna')->where('username', $username)->first(['id', 'username', 'nama', 'peran']);

        $claims = json_encode([
            'user_id' => (int) $user->id,
            'username' => (string) $user->username,
            'peran' => (string) $user->peran,
            'exp' => time() + 86400,
        ]);
        $payloadB64 = rtrim(strtr(base64_encode($claims), '+/', '-_'), '=');
        $secret = (string) env('AUTH_SHARED_SECRET', 'rahasia-sesi-inventori-2026');
        $sigHex = hash_hmac('sha256', $payloadB64, $secret);
        $token = $payloadB64 . '.' . $sigHex;

        return response()->json([
            'status' => 'ok',
            'token' => $token,
            'pengguna' => $user,
        ])->cookie('auth_token', $token, 1440, '/', null, false, true);
    }
}
