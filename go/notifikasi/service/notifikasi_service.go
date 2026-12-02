package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"go-notifikasi/model"
	"go-notifikasi/repository"
)

const (
	maxWorker  = 10
	batasKirim = 4 * time.Second
	batasDB    = 2 * time.Second
)

var errBelumTerkirim = errors.New("email belum terkirim")

type NotifikasiService struct {
	ctx  context.Context
	repo *repository.NotifikasiRepository
	mu   sync.Mutex
	wg   sync.WaitGroup
}

func NewNotifikasiService(ctx context.Context, repo *repository.NotifikasiRepository) *NotifikasiService {
	return &NotifikasiService{ctx: ctx, repo: repo}
}

func (s *NotifikasiService) ProsesPeriode(ctx context.Context) error {
	daftar, err := s.repo.DaftarMenunggu(ctx)
	if err != nil {
		return err
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.runWorker(s.ctx, daftar)
	}()

	return nil
}

func (s *NotifikasiService) KirimEmail(ctx context.Context, untuk, pesan string) error {
	gwURL := os.Getenv("GATEWAY_EMAIL_URL")
	if gwURL == "" {
		gwURL = "http://gateway-email:8090"
	}
	body, err := json.Marshal(map[string]string{"untuk": untuk, "pesan": pesan})
	if err != nil {
		return err
	}

	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("%w: %w", errBelumTerkirim, err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, gwURL+"/kirim", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("kirim ke gateway: %w", err)
		}
		_ = resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
			return nil
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			return fmt.Errorf("gateway membalas %s", resp.Status)
		}

		select {
		case <-ctx.Done():
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *NotifikasiService) runWorker(ctx context.Context, daftar []model.Notifikasi) {
	s.mu.Lock()
	defer s.mu.Unlock()

	jobs := make(chan model.Notifikasi)
	var wg sync.WaitGroup

	for range maxWorker {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				if ctx.Err() != nil {
					continue
				}

				dbCtx, cancel := context.WithTimeout(context.Background(), batasDB)
				diklaim, err := s.repo.UbahStatus(dbCtx, item.ID, "MENUNGGU", "DIPROSES")
				cancel()
				if err != nil {
					log.Printf("notifikasi %d: gagal klaim MENUNGGU -> DIPROSES: %v", item.ID, err)
					continue
				}
				if !diklaim {
					continue
				}

				kirimCtx, cancel := context.WithTimeout(context.Background(), batasKirim)
				err = s.KirimEmail(kirimCtx, item.Untuk, item.Pesan)
				cancel()

				status := "TERKIRIM"
				if errors.Is(err, errBelumTerkirim) {
					status = "MENUNGGU"
				} else if err != nil {
					status = "GAGAL"
				}

				dbCtx, cancel = context.WithTimeout(context.Background(), batasDB)
				if _, err := s.repo.UbahStatus(dbCtx, item.ID, "DIPROSES", status); err != nil {
					log.Printf("notifikasi %d: gagal ubah status DIPROSES -> %s: %v", item.ID, status, err)
				}
				cancel()
			}
		}()
	}

bagikan:
	for _, item := range daftar {
		select {
		case <-ctx.Done():
			break bagikan
		case jobs <- item:
		}
	}
	close(jobs)
	wg.Wait()
}

func (s *NotifikasiService) Wait() {
	s.wg.Wait()
}
