<?php

use App\Http\Controllers\AsetController;
use App\Http\Controllers\AuthController;
use App\Http\Controllers\PenerimaanController;
use App\Http\Controllers\StokController;
use App\Http\Controllers\WorkOrderController;
use App\Http\Middleware\LogRequest;
use App\Http\Middleware\NormalisasiTanggal;
use Illuminate\Support\Facades\Route;

Route::middleware([LogRequest::class, NormalisasiTanggal::class])->group(function () {
    Route::post('/login', [AuthController::class, 'login']);
    Route::get('/stok/{kd_brg}', [StokController::class, 'show']);

    Route::get('/penerimaan', [PenerimaanController::class, 'index']);
    Route::post('/penerimaan', [PenerimaanController::class, 'store']);

    Route::get('/aset', [AsetController::class, 'apiIndex']);

    Route::get('/work-order/{id}', [WorkOrderController::class, 'show']);
    Route::put('/work-order/{id}', [WorkOrderController::class, 'update']);
});
