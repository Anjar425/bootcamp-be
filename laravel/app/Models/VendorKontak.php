<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class VendorKontak extends Model
{
    protected $table = 'vendor_kontak';
    public $timestamps = false;

    protected $fillable = ['id_vendor', 'nama', 'telp', 'email'];

    public function vendor()
    {
        return $this->belongsTo(Vendor::class, 'id_vendor');
    }
}
