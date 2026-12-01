package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"go-ekspor/controller"
	"go-ekspor/repository"
	"go-ekspor/service"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("gagal buka db: %v", err)
	}
	defer db.Close()

	eksporRepo := repository.NewEksporRepository(db)
	eksporSvc := service.NewEksporService(eksporRepo)
	eksporCtrl := controller.NewEksporController(eksporSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ekspor/mutasi", eksporCtrl.HandleEksporMutasi)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}
	log.Printf("go-ekspor berjalan di :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
