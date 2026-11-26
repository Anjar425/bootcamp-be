<?php

namespace App\Providers;

use App\Models\WorkOrder;
use App\Observers\WorkOrderObserver;
use App\Services\KlienStokGo;
use Illuminate\Pagination\Paginator;
use Illuminate\Support\Facades\View;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function register(): void
    {
    }

    public function boot(): void
    {
        WorkOrder::observe(WorkOrderObserver::class);
        Paginator::useBootstrap();

        View::composer('*', function ($view) {
            $klien = app(KlienStokGo::class);
            $view->with('ringkasanStok', $klien->ringkasanStok());
        });
    }
}
