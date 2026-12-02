package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"go-penerimaan/model"
	"net/http"
	"strings"
	"time"
)

type keyClaim struct{}

func Auth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claim, err := TokenVerification(getToken(r), secret, time.Now())
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message": "sesi tidak valid"}`))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), keyClaim{}, claim)))
	})
}

func getToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}

	if c, err := r.Cookie("auth_token"); err == nil {
		return c.Value
	}

	return ""
}

func TokenVerification(token, secret string, now time.Time) (model.Claim, error) {
	payload, sigHex, ok := strings.Cut(token, ".")
	if !ok || payload == "" || sigHex == "" {
		return model.Claim{}, model.ErrTokenRusak
	}

	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return model.Claim{}, model.ErrTokenRusak
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return model.Claim{}, model.ErrTokenRusak
	}

	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return model.Claim{}, model.ErrTokenRusak
	}

	var k model.Claim
	if err := json.Unmarshal(raw, &k); err != nil {
		return model.Claim{}, model.ErrTokenRusak
	}
	if now.Unix() >= k.Exp {
		return model.Claim{}, model.ErrTokenKedaluwarsa
	}

	return k, nil
}
