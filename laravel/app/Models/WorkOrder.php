<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class WorkOrder extends Model
{
    protected $table = 'work_order';
    public $timestamps = false;

    protected $fillable = [
        'status',
        'keterangan',
        'tgl_rencana',
        'teknisi_id',
        'biaya_estimasi',
    ];

    protected $appends = ['total_biaya'];

    public function getTotalBiayaAttribute(): float
    {
        $raw = (float) ($this->attributes['biaya_estimasi'] ?? 0);
        return round($raw / 1000) * 1000;
    }
}
