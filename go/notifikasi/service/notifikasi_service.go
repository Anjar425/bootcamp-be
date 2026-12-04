package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"go-notifikasi/model"
	"go-notifikasi/repository"
)

const (
	maxWorkers = 10
	sendLimit  = 2 * time.Second
	dbLimit    = 2 * time.Second
)

type NotifikasiService struct {
	ctx    context.Context
	repo   *repository.NotifikasiRepository
	client *http.Client
	mu     sync.Mutex
	wg     sync.WaitGroup
}

func NewNotifikasiService(ctx context.Context, repo *repository.NotifikasiRepository) *NotifikasiService {
	return &NotifikasiService{
		ctx:    ctx,
		repo:   repo,
		client: &http.Client{Timeout: sendLimit},
	}
}

func (s *NotifikasiService) ProsesPeriode(ctx context.Context) error {
	if s.ctx.Err() != nil {
		return model.ErrSedangBerhenti
	}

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
			return fmt.Errorf("%w: %w", model.ErrBelumTerkirim, err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, gwURL+"/kirim", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := s.client.Do(req)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				return fmt.Errorf("%w: %w", model.ErrBelumTerkirim, err)
			}
			return fmt.Errorf("kirim ke gateway: %w", err)
		}

		isi, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
			return nil
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			return fmt.Errorf("%w: %s: %s", model.ErrDitolakGateway, resp.Status, strings.TrimSpace(string(isi)))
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
	var slowAddrs sync.Map

	for range maxWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				if ctx.Err() != nil {
					continue
				}
				if _, slow := slowAddrs.Load(item.Untuk); slow {
					continue
				}

				dbCtx, cancel := context.WithTimeout(context.Background(), dbLimit)
				diklaim, err := s.repo.UbahStatus(dbCtx, item.ID, "MENUNGGU", "DIPROSES", "")
				cancel()
				if err != nil {
					log.Printf("notifikasi %d: gagal klaim MENUNGGU -> DIPROSES: %v", item.ID, err)
					continue
				}
				if !diklaim {
					continue
				}

				kirimCtx, cancel := context.WithTimeout(context.Background(), sendLimit)
				err = s.KirimEmail(kirimCtx, item.Untuk, item.Pesan)
				cancel()

				status, penyebab := "TERKIRIM", ""
				if errors.Is(err, model.ErrBelumTerkirim) {
					status = "MENUNGGU"
					slowAddrs.Store(item.Untuk, true)
				} else if err != nil {
					status, penyebab = "GAGAL", err.Error()
				}

				dbCtx, cancel = context.WithTimeout(context.Background(), dbLimit)
				if _, err := s.repo.UbahStatus(dbCtx, item.ID, "DIPROSES", status, penyebab); err != nil {
					log.Printf("notifikasi %d: gagal ubah status DIPROSES -> %s: %v", item.ID, status, err)
				}
				cancel()
			}
		}()
	}

share:
	for _, item := range daftar {
		select {
		case <-ctx.Done():
			break share
		case jobs <- item:
		}
	}
	close(jobs)
	wg.Wait()
}

func (s *NotifikasiService) RunAutomatic(interval time.Duration) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			s.processOnce()
			select {
			case <-s.ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

func (s *NotifikasiService) processOnce() {
	if s.ctx.Err() != nil {
		return
	}
	dbCtx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	daftar, err := s.repo.DaftarMenunggu(dbCtx)
	cancel()
	if err != nil {
		if s.ctx.Err() == nil {
			log.Printf("ambil notifikasi MENUNGGU: %v", err)
		}
		return
	}
	if len(daftar) == 0 {
		return
	}
	log.Printf("memproses %d notifikasi MENUNGGU", len(daftar))
	s.runWorker(s.ctx, daftar)
}

func (s *NotifikasiService) Wait() {
	s.wg.Wait()
}
