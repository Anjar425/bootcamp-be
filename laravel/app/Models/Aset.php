<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

class Aset extends Model
{
    protected $table = 'aset';
    public $timestamps = false;

    protected static function booted(): void
    {
        static::addGlobalScope('bukan_dihapuskan', function (Builder $builder) {
            $builder->where('status', '!=', 'DIHAPUSKAN');
        });
    }

    public function kategori()
    {
        return $this->belongsTo(KategoriAset::class, 'id_kat');
    }

    public function lokasi()
    {
        return $this->belongsTo(Lokasi::class, 'lokasi_id');
    }

    public function workOrders()
    {
        return $this->hasMany(WorkOrder::class, 'aset_id');
    }

    public function workOrderTerakhir()
    {
        return $this->hasOne(WorkOrder::class, 'aset_id')->orderByDesc('id');
    }
}
