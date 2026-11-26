<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Vendor extends Model
{
    protected $table = 'vendor';
    public $timestamps = false;

    protected $fillable = ['kd_vdr', 'nama', 'kota', 'alamat', 'telp', 'sts'];

    public function kontak()
    {
        return $this->hasMany(VendorKontak::class, 'id_vendor')->orderBy('id');
    }
}
