package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"go-stok/controller"
	"go-stok/repository"
	"go-stok/service"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("gagal buka db: %v", err)
	}
	defer db.Close()

	upstreamURL := os.Getenv("UPSTREAM_RINGKASAN_URL")

	asetRepo := repository.NewAsetRepository(db)
	asetSvc := service.NewAsetService(asetRepo)
	asetCtrl := controller.NewAsetController(asetSvc)

	stokRepo := repository.NewStokRepository(db)
	stokSvc := service.NewStokService(stokRepo, upstreamURL)
	stokCtrl := controller.NewStokController(stokSvc)

	woRepo := repository.NewWorkOrderRepository(db)
	woSvc := service.NewWorkOrderService(woRepo)
	woCtrl := controller.NewWorkOrderController(woSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /stok/{kd_brg}", stokCtrl.HandleCekStok)
	mux.HandleFunc("GET /ringkasan", stokCtrl.HandleRingkasan)
	mux.HandleFunc("GET /api/aset", asetCtrl.HandleDaftarAset)
	mux.HandleFunc("GET /api/work-order/{id}", woCtrl.HandleGetWorkOrder)
	mux.HandleFunc("PUT /api/work-order/{id}", woCtrl.HandlePutWorkOrder)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	log.Printf("go-stok berjalan di :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
