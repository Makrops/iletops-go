package iletops

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"testing"
	"time"
)

type vector struct {
	Secret  string `json:"secret"`
	NowUnix int64  `json:"now_unix"`
	Body    string `json:"body"`
	Valid   []struct {
		Headers map[string]string `json:"headers"`
	} `json:"valid"`
	Invalid []struct {
		Neden   string            `json:"neden"`
		Headers map[string]string `json:"headers"`
		Body    *string           `json:"body"`
		NowUnix *int64            `json:"now_unix"`
	} `json:"invalid"`
}

func header(m map[string]string) http.Header {
	h := http.Header{}
	for k, v := range m {
		h.Set(k, v)
	}
	return h
}

func TestWebhookSharedVector(t *testing.T) {
	raw, err := os.ReadFile("testdata/webhook-test-vektoru.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vector
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(v.NowUnix, 0)
	for _, c := range v.Valid {
		event, err := VerifyWebhook(v.Secret, header(c.Headers), []byte(v.Body), VerifyOptions{Now: now})
		if err != nil || event.Type != "email.delivered" || event.Data["to"].([]any)[0] != "ayşe@örnek.com.tr" {
			t.Fatalf("geçerli vektör reddedildi: %v", err)
		}
	}
	for _, c := range v.Invalid {
		body, at := v.Body, now
		if c.Body != nil {
			body = *c.Body
		}
		if c.NowUnix != nil {
			at = time.Unix(*c.NowUnix, 0)
		}
		if _, err := VerifyWebhook(v.Secret, header(c.Headers), []byte(body), VerifyOptions{Now: at}); !errors.Is(err, ErrWebhookVerification) {
			t.Fatalf("%s: geçersiz vektör kabul edildi (%v)", c.Neden, err)
		}
	}
}
