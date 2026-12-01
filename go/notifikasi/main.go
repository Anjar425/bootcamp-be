package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"go-notifikasi/controller"
	"go-notifikasi/repository"
	"go-notifikasi/service"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("gagal buka db: %v", err)
	}
	db.SetMaxOpenConns(10)
	defer db.Close()

	notifRepo := repository.NewNotifikasiRepository(db)
	notifSvc := service.NewNotifikasiService(notifRepo)
	notifCtrl := controller.NewNotifikasiController(notifSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /proses", notifCtrl.HandleProses)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}
	LogPekerja(fmt.Sprintf("go-notifikasi berjalan di :%s", port))
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
