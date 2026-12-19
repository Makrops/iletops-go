package iletops

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type call struct {
	Method, Path, Query string
	Header              http.Header
	Body                map[string]any
}

type fake struct {
	mu        sync.Mutex
	calls     []call
	responses []func(http.ResponseWriter)
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.calls = append(f.calls, call{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Clone(), body})
	next := f.responses[0]
	if len(f.responses) > 1 {
		f.responses = f.responses[1:]
	}
	next(w)
}

func ok(v any) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) { _ = json.NewEncoder(w).Encode(v) }
}

func fail(status int, name string, headers map[string]string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"name": name, "message": "Türkçe mesaj"})
	}
}

func setup(t *testing.T, responses ...func(http.ResponseWriter)) (*Client, *fake, *[]time.Duration) {
	t.Helper()
	f := &fake{responses: responses}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	c := NewClient("il_test", WithBaseURL(srv.URL))
	slept := &[]time.Duration{}
	c.sleep = func(_ context.Context, d time.Duration) error { *slept = append(*slept, d); return nil }
	return c, f, slept
}

func TestSendSerializesFields(t *testing.T) {
	c, f, _ := setup(t, ok(map[string]string{"id": "e1"}))
	at := time.Date(2026, 12, 18, 9, 0, 0, 0, time.FixedZone("TRT", 3*3600))
	res, err := c.Emails.Send(context.Background(), &SendEmailRequest{
		From:        "Mağaza <a@ornek.com.tr>",
		To:          []string{"ayşe@ornek.com"},
		Subject:     "Siparişiniz",
		HTML:        "<p>Merhaba</p>",
		Tags:        []Tag{{"kategori", "siparis"}},
		ScheduledAt: &at,
		Attachments: []Attachment{{Filename: "fatura.pdf", Content: []byte("%PDF")}},
	}, nil)
	if err != nil || res.ID != "e1" {
		t.Fatalf("beklenmeyen sonuç: %v %v", res, err)
	}
	got := f.calls[0]
	if got.Method != "POST" || got.Path != "/emails" || got.Header.Get("Authorization") != "Bearer il_test" {
		t.Fatalf("istek yanlış: %+v", got)
	}
	if len(got.Header.Get("Idempotency-Key")) != 36 {
		t.Fatalf("idempotency anahtarı yok")
	}
	want := `{"attachments":[{"content":"JVBERg==","filename":"fatura.pdf"}],"from":"Mağaza <a@ornek.com.tr>","html":"<p>Merhaba</p>","scheduled_at":"2026-12-18T09:00:00+03:00","subject":"Siparişiniz","tags":[{"name":"kategori","value":"siparis"}],"to":["ayşe@ornek.com"]}`
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(got.Body)
	if b := strings.TrimSpace(buf.String()); b != want {
		t.Fatalf("gövde:\n%s\nbeklenen:\n%s", b, want)
	}
}

func TestRetryKeepsIdempotencyKey(t *testing.T) {
	c, f, _ := setup(t, fail(500, "internal", nil), ok(map[string]string{"id": "e1"}))
	if _, err := c.Emails.Send(context.Background(), &SendEmailRequest{To: []string{"a@b.c"}}, nil); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 2 || f.calls[0].Header.Get("Idempotency-Key") != f.calls[1].Header.Get("Idempotency-Key") {
		t.Fatalf("yeniden deneme aynı anahtarla olmalı: %d çağrı", len(f.calls))
	}
}

func TestDomainRegion(t *testing.T) {
	c, f, _ := setup(t, ok(map[string]string{"id": "d1", "region": "eu"}))
	if _, err := c.Domains.Create(context.Background(), "ornek.com"); err != nil {
		t.Fatal(err)
	}
	d, err := c.Domains.CreateInRegion(context.Background(), "ornek.com", RegionFrankfurt)
	if err != nil || d.Region != RegionFrankfurt {
		t.Fatalf("bölge okunamadı: %+v, %v", d, err)
	}
	if _, sent := f.calls[0].Body["region"]; sent || f.calls[1].Body["region"] != "eu" {
		t.Fatalf("gövdeler: %v, %v", f.calls[0].Body, f.calls[1].Body)
	}
}

func TestNonIdempotentPostNotRetried(t *testing.T) {
	c, f, _ := setup(t, fail(503, "unavailable", nil), ok(map[string]string{}))
	_, err := c.Domains.Create(context.Background(), "ornek.com")
	if !errors.Is(err, ErrServer) || len(f.calls) != 1 {
		t.Fatalf("hata %v, çağrı %d", err, len(f.calls))
	}
}

func TestRateLimit(t *testing.T) {
	c, _, slept := setup(t, fail(429, "rate_limit_exceeded", map[string]string{"Retry-After": "3"}), ok(map[string]string{}))
	if _, err := c.Domains.Create(context.Background(), "x.com"); err != nil {
		t.Fatal(err)
	}
	if len(*slept) != 1 || (*slept)[0] != 3*time.Second {
		t.Fatalf("Retry-After uyulmadı: %v", *slept)
	}

	c2, f2, _ := setup(t, fail(429, "daily_quota_exceeded", nil))
	_, err := c2.Emails.Send(context.Background(), &SendEmailRequest{To: []string{"a@b.c"}}, nil)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != "daily_quota_exceeded" || !errors.Is(err, ErrRateLimit) || len(f2.calls) != 1 {
		t.Fatalf("günlük sınır yeniden denenmemeli: %v", err)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := map[int]error{401: ErrAuthentication, 403: ErrPermission, 404: ErrNotFound, 409: ErrConflict, 422: ErrValidation}
	for status, sentinel := range cases {
		c, _, _ := setup(t, fail(status, "kod", nil))
		_, err := c.Domains.Get(context.Background(), "d1")
		var apiErr *Error
		if !errors.Is(err, sentinel) || !errors.As(err, &apiErr) || apiErr.Code != "kod" || apiErr.Message != "Türkçe mesaj" {
			t.Fatalf("%d: %v", status, err)
		}
	}
}

func TestConnectionError(t *testing.T) {
	c := NewClient("il_x", WithBaseURL("http://127.0.0.1:1"))
	c.sleep = func(context.Context, time.Duration) error { return nil }
	_, err := c.Domains.List(context.Background())
	var connErr *ConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("bağlantı hatası bekleniyordu: %v", err)
	}
}

func TestContextCancel(t *testing.T) {
	c, _, _ := setup(t, ok(map[string]string{}))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Domains.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("iptal bekleniyordu: %v", err)
	}
}

func TestAPIKeyFromEnv(t *testing.T) {
	t.Setenv(APIKeyEnv, "il_ortam")
	f := &fake{responses: []func(http.ResponseWriter){ok(map[string]any{"data": []any{}})}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	if _, err := NewClient("", WithBaseURL(srv.URL)).Domains.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.calls[0].Header.Get("Authorization") != "Bearer il_ortam" {
		t.Fatal("ortam değişkeni okunmadı")
	}
	os.Unsetenv(APIKeyEnv)
	if err := NewClient("").Do(context.Background(), "GET", "/domains", nil, nil, nil); err == nil {
		t.Fatal("anahtarsız istek hata vermeli")
	}
}

func TestPathsAndTypedResponses(t *testing.T) {
	health := map[string]any{"domain": "ornek.com", "score": 88, "dmarc": map[string]any{"policy": "none", "pct": 100, "rua": []string{}, "subdomain_policy": nil},
		"window_days": 30, "sent": 120, "bounce_rate": 0.01, "complaint_rate": nil, "findings": []map[string]string{{"code": "dmarc_policy_none", "severity": "info", "message": "m"}},
		"checked_at": "2026-12-17T10:00:00Z"}
	c, f, _ := setup(t, ok(map[string]any{"data": []any{}, "has_more": false}), ok(map[string]any{}), ok(health), ok(map[string]any{}), ok(map[string]any{"subject": "s"}), ok(map[string]any{"score": 100}))
	ctx := context.Background()
	_, _ = c.Emails.List(ctx, &ListEmailsParams{Limit: 10, Query: "fatura"})
	_ = c.Emails.Cancel(ctx, "e/1")
	h, err := c.Domains.Health(ctx, "d1")
	if err != nil || h.Score != 88 || h.DMARC.Policy != "none" || *h.BounceRate != 0.01 || h.ComplaintRate != nil || h.Findings[0].Code != "dmarc_policy_none" {
		t.Fatalf("sağlık raporu çözülemedi: %+v %v", h, err)
	}
	_ = c.Templates.Publish(ctx, "siparis-onayi")
	_, _ = c.Templates.Render(ctx, "siparis-onayi", nil, 0)
	_, _ = c.Deliverability.Check(ctx, &DeliverabilityCheckRequest{TemplateID: "siparis-onayi"})
	want := []string{"GET /emails limit=10&q=fatura", "POST /emails/e%2F1/cancel ", "GET /domains/d1/health ", "POST /templates/siparis-onayi/publish ", "POST /templates/siparis-onayi/render ", "POST /deliverability/check "}
	for i, w := range want {
		if got := f.calls[i].Method + " " + f.calls[i].Path + " " + f.calls[i].Query; got != w {
			t.Fatalf("%d: %q, beklenen %q", i, got, w)
		}
	}
	if b, _ := json.Marshal(f.calls[4].Body); string(b) != `{"variables":{}}` {
		t.Fatalf("boş değişkenler nesne olmalı: %s", b)
	}
	if b, _ := json.Marshal(f.calls[5].Body); string(b) != `{"template_id":"siparis-onayi"}` {
		t.Fatalf("denetim gövdesi: %s", b)
	}
}
