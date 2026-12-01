<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Barang extends Model
{
    protected $table = 'barang';
    public $timestamps = false;

    protected $fillable = ['kd_brg', 'nama', 'id_kat', 'satuan', 'stok_min', 'aktif'];
}
