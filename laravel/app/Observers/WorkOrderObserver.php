<?php

namespace App\Observers;

use App\Models\WorkOrder;

class WorkOrderObserver
{
    public function saving(WorkOrder $wo): void
    {
        if ($wo->getOriginal('status') === 'SELESAI') {
            return;
        }
        if ($wo->isDirty(['tgl_rencana', 'teknisi_id']) && ! $wo->isDirty('status')) {
            $wo->status = 'BARU';
        }
    }
}
