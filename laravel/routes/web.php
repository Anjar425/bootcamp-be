<?php

use App\Http\Controllers\AsetController;
use App\Http\Controllers\EksporMutasiController;
use App\Http\Controllers\Web\AsetWebController;
use App\Http\Controllers\Web\BarangController;
use App\Http\Controllers\Web\DashboardController;
use App\Http\Controllers\Web\LaporanMutasiController;
use App\Http\Controllers\Web\LoginController;
use App\Http\Controllers\Web\PenerimaanWebController;
use App\Http\Controllers\Web\VendorController;
use App\Http\Controllers\Web\WorkOrderWebController;
use App\Http\Middleware\CekLoginPengguna;
use App\Http\Middleware\HanyaParameterTeks;
use Illuminate\Support\Facades\Route;

Route::get('/aset', [AsetController::class, 'index'])->middleware(HanyaParameterTeks::class)->name('aset.index');
Route::get('/ekspor/mutasi', [EksporMutasiController::class, 'ekspor']);

Route::get('/', function () {
    return redirect('/dashboard');
});
Route::get('/login', [LoginController::class, 'form'])->name('login');
Route::post('/login', [LoginController::class, 'masuk'])->name('login.masuk');
Route::post('/logout', [LoginController::class, 'keluar'])->name('logout');

Route::middleware([CekLoginPengguna::class, HanyaParameterTeks::class])->group(function () {
    Route::get('/dashboard', [DashboardController::class, 'index'])->name('dashboard');

    Route::get('/barang', [BarangController::class, 'index'])->name('barang.index');
    Route::get('/barang/create', [BarangController::class, 'create'])->name('barang.create');
    Route::post('/barang', [BarangController::class, 'store'])->name('barang.store');
    Route::get('/barang/{id}', [BarangController::class, 'show'])->where('id', '[0-9]{1,9}')->name('barang.show');
    Route::get('/barang/{id}/edit', [BarangController::class, 'edit'])->where('id', '[0-9]{1,9}')->name('barang.edit');
    Route::put('/barang/{id}', [BarangController::class, 'update'])->where('id', '[0-9]{1,9}')->name('barang.update');
    Route::post('/barang/{id}/nonaktifkan', [BarangController::class, 'nonaktifkan'])->where('id', '[0-9]{1,9}')->name('barang.nonaktifkan');

    Route::get('/penerimaan', [PenerimaanWebController::class, 'index'])->name('penerimaan.index');
    Route::get('/penerimaan/create', [PenerimaanWebController::class, 'create'])->name('penerimaan.create');
    Route::post('/penerimaan', [PenerimaanWebController::class, 'store'])->name('penerimaan.store');
    Route::get('/penerimaan/{id}', [PenerimaanWebController::class, 'show'])->where('id', '[0-9]{1,9}')->name('penerimaan.show');

    Route::get('/aset/{id}', [AsetWebController::class, 'show'])->where('id', '[0-9]{1,9}')->name('aset.show');
    Route::get('/work-order', [WorkOrderWebController::class, 'index'])->name('workorder.index');
    Route::get('/work-order/{id}', [WorkOrderWebController::class, 'show'])->where('id', '[0-9]{1,9}')->name('workorder.show');
    Route::put('/work-order/{id}', [WorkOrderWebController::class, 'update'])->where('id', '[0-9]{1,9}')->name('workorder.update');

    Route::get('/vendor', [VendorController::class, 'index'])->name('vendor.index');
    Route::get('/vendor/create', [VendorController::class, 'create'])->name('vendor.create');
    Route::post('/vendor', [VendorController::class, 'store'])->name('vendor.store');
    Route::get('/vendor/{id}', [VendorController::class, 'show'])->where('id', '[0-9]{1,9}')->name('vendor.show');
    Route::get('/vendor/{id}/edit', [VendorController::class, 'edit'])->where('id', '[0-9]{1,9}')->name('vendor.edit');
    Route::put('/vendor/{id}', [VendorController::class, 'update'])->where('id', '[0-9]{1,9}')->name('vendor.update');
    Route::post('/vendor/{id}/nonaktifkan', [VendorController::class, 'nonaktifkan'])->where('id', '[0-9]{1,9}')->name('vendor.nonaktifkan');
    Route::post('/vendor/{id}/kontak', [VendorController::class, 'tambahKontak'])->where('id', '[0-9]{1,9}')->name('vendor.kontak.tambah');
    Route::delete('/vendor/{id}/kontak/{kontak}', [VendorController::class, 'hapusKontak'])->where('id', '[0-9]{1,9}')->where('kontak', '[0-9]{1,9}')->name('vendor.kontak.hapus');

    Route::get('/laporan/mutasi', [LaporanMutasiController::class, 'index'])->name('laporan.mutasi');
});
