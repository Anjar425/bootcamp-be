package service

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"

	"go-notifikasi/model"
	"go-notifikasi/repository"
)

const maxWorker = 10

type NotifikasiService struct {
	repo *repository.NotifikasiRepository
	mu   sync.Mutex
}

func NewNotifikasiService(repo *repository.NotifikasiRepository) *NotifikasiService {
	return &NotifikasiService{repo: repo}
}

func (s *NotifikasiService) ProsesPeriode(ctx context.Context) error {
	daftar, err := s.repo.DaftarMenunggu(ctx)
	if err != nil {
		return err
	}
	go s.runWorker(daftar)
	return nil
}

func (s *NotifikasiService) KirimEmail(untuk string, pesan string) error {
	gwURL := os.Getenv("GATEWAY_EMAIL_URL")
	if gwURL == "" {
		gwURL = "http://gateway-email:8090"
	}
	body, _ := json.Marshal(map[string]string{
		"untuk": untuk,
		"pesan": pesan,
	})

	for {
		resp, err := http.DefaultClient.Post(gwURL+"/kirim", "application/json", bytes.NewReader(body))
		if err != nil {
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusServiceUnavailable {
			continue
		}
		return nil
	}
}

func (s *NotifikasiService) runWorker(daftar []model.Notifikasi) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	jobs := make(chan model.Notifikasi)
	var wg sync.WaitGroup

	for range maxWorker {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				diklaim, err := s.repo.UbahStatus(ctx, item.ID, "MENUNGGU", "DIPROSES")
				if err != nil {
					log.Printf("notifikasi %d: gagal klaim MENUNGGU -> DIPROSES: %v", item.ID, err)
					continue
				}
				if !diklaim {
					continue
				}

				status := "TERKIRIM"
				if err := s.KirimEmail(item.Untuk, item.Pesan); err != nil {
					status = "GAGAL"
				}

				if _, err := s.repo.UbahStatus(ctx, item.ID, "DIPROSES", status); err != nil {
					log.Printf("notifikasi %d: gagal ubah status DIPROSES -> %s: %v", item.ID, status, err)
				}
			}
		}()
	}

	for _, item := range daftar {
		jobs <- item
	}
	close(jobs)
	wg.Wait()
}
