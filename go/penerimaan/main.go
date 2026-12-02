package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"

	_ "github.com/lib/pq"

	"go-penerimaan/controller"
	"go-penerimaan/middleware"
	"go-penerimaan/repository"
	"go-penerimaan/service"
)

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func dsnDB() string {
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL != "" {
		return dbURL
	}

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5433")
	dbUsername := getEnv("DB_USERNAME", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbDatabase := getEnv("DB_DATABASE", "inventori_dev")

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(dbUsername, dbPassword),
		Host:     net.JoinHostPort(dbHost, dbPort),
		Path:     "/" + dbDatabase,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

func main() {
	db, err := sql.Open("postgres", dsnDB())
	if err != nil {
		log.Fatalf("gagal buka koneksi db: %v", err)
	}
	defer db.Close()

	secret := getEnv("AUTH_SHARED_SECRET", "rahasia-sesi-inventori-2026")

	penerimaanRepo := repository.NewPenerimaanRepository(db)
	// saldoRepo := repository.NewSaldoRepository(db)
	penerimaanSvc := service.NewPenerimaanService(penerimaanRepo)
	penerimaanCtrl := controller.NewPenerimaanController(penerimaanSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/penerimaan", penerimaanCtrl.DaftarPenerimaan)
	mux.HandleFunc("POST /api/penerimaan", penerimaanCtrl.SimpanPenerimaan)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	log.Printf("go-penerimaan berjalan di :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.LogPermintaan(middleware.Auth(secret, mux))))
}
