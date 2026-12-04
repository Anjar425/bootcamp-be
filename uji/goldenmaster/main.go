package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

type request struct {
	Method string
	Path   string
	Body   map[string]any
}

var client = &http.Client{Timeout: 30 * time.Second}

func main() {
	root := flag.String("root", "../..", "folder root repo")
	flag.Parse()

	laravelURL := env("LARAVEL_URL", "http://localhost:8000")
	targetURL := env("TARGET_URL", laravelURL)

	if os.Chdir(*root) != nil {
		exit(1)
	}
	want, err := record(laravelURL, laravelURL)
	if err != nil {
		exit(1)
	}
	got, err := record(laravelURL, targetURL)
	if err != nil || want != got {
		exit(1)
	}
	exit(0)
}

func exit(code int) {
	fmt.Println(code)
	os.Exit(code)
}

func record(laravelURL, targetURL string) (string, error) {
	if err := run("bash", "uji/reset_db.sh"); err != nil {
		return "", err
	}
	if err := clearRateLimit(); err != nil {
		return "", err
	}
	token, err := login(laravelURL)
	if err != nil {
		return "", err
	}

	var out strings.Builder
	for i, r := range requests() {
		if i > 0 && i%50 == 0 {
			if err := clearRateLimit(); err != nil {
				return "", err
			}
		}

		status, raw, err := send(targetURL, token, r)
		if err != nil {
			return "", err
		}
		if status == http.StatusTooManyRequests {
			return "", errors.New("kena batas request Laravel (429)")
		}

		fmt.Fprintf(&out, "%s %s\nstatus %d\n", r.Method, r.Path, status)
		for _, line := range normalize(r, status, raw) {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return out.String(), nil
}

func send(baseURL, token string, r request) (int, []byte, error) {
	var body io.Reader
	if r.Body != nil {
		body = strings.NewReader(compact(r.Body))
	}
	req, err := http.NewRequest(r.Method, baseURL+r.Path, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	if r.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp.StatusCode, raw, err
}

func login(laravelURL string) (string, error) {
	cred := compact(map[string]any{
		"username": env("GM_USERNAME", "admin"),
		"sandi":    env("GM_SANDI", "admin"),
	})
	req, _ := http.NewRequest(http.MethodPost, laravelURL+"/api/login", strings.NewReader(cred))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var res struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil || res.Token == "" {
		return "", errors.New("login Laravel gagal")
	}
	return res.Token, nil
}

func clearRateLimit() error {
	return run("docker", "compose", "exec", "-T", "laravel", "php", "artisan", "cache:clear")
}

var autoNoDok = regexp.MustCompile(`^PNR/\d{4}/`)

func normalize(r request, status int, raw []byte) []string {
	if status >= 500 {
		return []string{"<error server>"}
	}

	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return []string{"<bukan JSON>"}
	}

	switch x := v.(type) {
	case []any:
		sort.SliceStable(x, func(i, j int) bool { return idOf(x[i]) < idOf(x[j]) })
		lines := make([]string, 0, len(x))
		for _, item := range x {
			lines = append(lines, compact(item))
		}
		return lines
	case map[string]any:
		if _, ok := x["dibuat_pada"]; ok {
			x["dibuat_pada"] = "<waktu>"
		}

		if s, ok := x["no_dok"].(string); ok {
			x["no_dok"] = autoNoDok.ReplaceAllString(s, "PNR/<yymm>/")
		}

		if _, ok := x["tgl"]; ok && r.Body != nil && r.Body["tgl"] == nil {
			x["tgl"] = "<hari ini>"
		}
	}
	return []string{compact(v)}
}

func idOf(v any) int64 {
	if m, ok := v.(map[string]any); ok {
		if n, ok := m["id"].(json.Number); ok {
			id, _ := n.Int64()
			return id
		}
	}
	return 0
}

func compact(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return strings.TrimSuffix(buf.String(), "\n")
}

func run(name string, args ...string) error {
	return exec.Command(name, args...).Run()
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
