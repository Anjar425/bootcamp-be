<?php

namespace App\Http\Controllers;

use App\Models\WorkOrder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

class WorkOrderController extends Controller
{
    public function show(int $id): JsonResponse
    {
        $wo = WorkOrder::findOrFail($id);
        return response()->json($wo);
    }

    public function update(Request $request, int $id): JsonResponse
    {
        $wo = WorkOrder::findOrFail($id);
        $wo->fill($request->only(['status', 'keterangan', 'tgl_rencana', 'teknisi_id', 'biaya_estimasi']));
        $wo->save();

        return response()->json($wo->fresh());
    }
}
