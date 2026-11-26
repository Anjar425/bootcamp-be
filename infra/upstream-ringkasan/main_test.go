package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRingkasanNormal(t *testing.T) {
	srv := httptest.NewServer((&server{}).routes())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/ringkasan")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestFaultDelayDanPulih(t *testing.T) {
	srv := httptest.NewServer((&server{}).routes())
	defer srv.Close()

	if _, err := http.Post(srv.URL+"/_fault?delay_ms=300", "", nil); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/ringkasan", nil)
	if _, err := http.DefaultClient.Do(req); err == nil {
		t.Fatal("expected timeout while delay is active")
	}

	resp, err := http.Post(srv.URL+"/_fault?delay_ms=0", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	start := time.Now()
	resp, err = http.Get(srv.URL + "/ringkasan")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if time.Since(start) > 100*time.Millisecond {
		t.Fatal("expected fast response after delay reset")
	}
}

func TestFaultDelayTidakValid(t *testing.T) {
	srv := httptest.NewServer((&server{}).routes())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/_fault?delay_ms=-5", "", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
