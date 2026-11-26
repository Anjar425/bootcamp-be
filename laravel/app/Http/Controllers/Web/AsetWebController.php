<?php

namespace App\Http\Controllers\Web;

use App\Http\Controllers\Controller;
use App\Models\Aset;
use App\Models\WorkOrder;
use Illuminate\Support\Facades\DB;

class AsetWebController extends Controller
{
    public function show($id)
    {
        $aset = Aset::with(['kategori', 'lokasi'])->findOrFail($id);
        $vendor = DB::table('vendor')->where('id', $aset->id_vendor)->value('nama');
        $garansi = DB::table('garansi as g')
            ->leftJoin('vendor as v', 'v.id', '=', 'g.id_vendor')
            ->where('g.id_aset', $aset->id)
            ->orderByDesc('g.selesai')
            ->get(['g.mulai', 'g.selesai', 'v.nama as vendor']);
        $workOrders = WorkOrder::where('aset_id', $aset->id)->orderByDesc('id')->limit(20)->get();

        return view('aset.show', compact('aset', 'vendor', 'garansi', 'workOrders'));
    }
}
