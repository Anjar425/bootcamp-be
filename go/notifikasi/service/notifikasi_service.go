package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"

	"go-notifikasi/model"
	"go-notifikasi/repository"
)

type NotifikasiService struct {
	repo *repository.NotifikasiRepository
}

func NewNotifikasiService(repo *repository.NotifikasiRepository) *NotifikasiService {
	return &NotifikasiService{repo: repo}
}

func (s *NotifikasiService) ProsesPeriode() error {
	daftar, err := s.repo.DaftarMenunggu()
	if err != nil {
		return err
	}

	for _, n := range daftar {
		go func(item model.Notifikasi) {
			_ = s.repo.TandaiTerkirim(item.ID)
			_ = s.KirimEmail(item.Untuk, item.Pesan)
		}(n)
	}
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
