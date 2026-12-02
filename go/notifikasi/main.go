package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"go-notifikasi/controller"
	"go-notifikasi/repository"
	"go-notifikasi/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("gagal buka db: %v", err)
	}
	db.SetMaxOpenConns(10)
	defer db.Close()

	notifRepo := repository.NewNotifikasiRepository(db)
	notifSvc := service.NewNotifikasiService(ctx, notifRepo)
	notifCtrl := controller.NewNotifikasiController(notifSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /proses", notifCtrl.HandleProses)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}
	srv := &http.Server{Addr: ":" + port, Handler: mux}

	go func() {
		LogPekerja(fmt.Sprintf("go-notifikasi berjalan di :%s", port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server berhenti: %v", err)
		}
	}()

	go func() {
		if err := notifSvc.ProsesPeriode(ctx); err != nil {
			log.Printf("lanjutkan pengingat tertunda: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown server: %v", err)
	}

	selesai := make(chan struct{})
	go func() {
		notifSvc.Wait()
		close(selesai)
	}()

	select {
	case <-selesai:
		LogPekerja("shutdown")
	case <-shutdownCtx.Done():
		LogPekerja("shutdown time limit reached; some workers are still running.")
	}
}
