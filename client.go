// Package iletops, İletops işlem e-postası API'si için Go istemcisidir. Yalnızca standart kütüphaneyi kullanır.
//
//	client := iletops.NewClient("") // EPOSTA_API_ANAHTARI ortam değişkenini okur
//	sent, err := client.Emails.Send(ctx, &iletops.SendEmailRequest{
//		From:    "Mağaza <siparis@ornek.com.tr>",
//		To:      []string{"ayse@ornek.com"},
//		Subject: "Siparişiniz alındı",
//		HTML:    "<p>Merhaba</p>",
//	})
package iletops

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"

	"fmt"
	"io"
	"math"
	mathrand "math/rand"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	Version = "0.1.0"
	// DefaultBaseURL, `@app/config` içindeki BRAND.apiUrl ile aynı olmalıdır; packages/config testleri denetler.
	DefaultBaseURL = "https://api.iletops.com"
	// APIKeyEnv, anahtar verilmezse okunan ortam değişkeni.
	APIKeyEnv = "EPOSTA_API_ANAHTARI"
)

// Client, API istemcisi. Eşzamanlı kullanım için güvenlidir.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int
	sleep      func(context.Context, time.Duration) error

	Emails         *EmailsService
	Domains        *DomainsService
	Templates      *TemplatesService
	Suppressions   *SuppressionsService
	Webhooks       *WebhooksService
	Deliverability *DeliverabilityService
}

// Option, istemci ayarı.
type Option func(*Client)

// WithBaseURL, API adresini değiştirir (ör. kendi kurulumunuz).
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }

// WithHTTPClient, özel http.Client (proxy, zaman aşımı vb.) kullanır. Varsayılan zaman aşımı 30 saniyedir.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.httpClient = h } }

// WithMaxRetries, başarısız isteğin en fazla kaç kez yeniden deneneceği. Varsayılan 2.
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// NewClient, istemci oluşturur. apiKey boşsa EPOSTA_API_ANAHTARI ortam değişkeni okunur.
func NewClient(apiKey string, opts ...Option) *Client {
	if apiKey == "" {
		apiKey = os.Getenv(APIKeyEnv)
	}
	c := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		maxRetries: 2,
		sleep: func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Emails = &EmailsService{c}
	c.Domains = &DomainsService{c}
	c.Templates = &TemplatesService{c}
	c.Suppressions = &SuppressionsService{c}
	c.Webhooks = &WebhooksService{c}
	c.Deliverability = &DeliverabilityService{c}
	return c
}

// RequestOptions, Do için ek ayarlar.
type RequestOptions struct {
	Query   url.Values
	Headers map[string]string
	// Idempotent nil ise GET, PATCH, PUT ve DELETE güvenli sayılır; POST yalnızca Idempotency-Key varsa.
	// Güvenli olmayan istek bağlantı ve sunucu hatalarında yeniden denenmez, çünkü sunucuda işlenmiş olabilir.
	Idempotent *bool
}

// Do, herhangi bir uç noktayı çağırır; SDK'da henüz yöntemi olmayan uç noktalar için. out nil olabilir.
func (c *Client) Do(ctx context.Context, method, path string, body, out any, opts *RequestOptions) error {
	if c.apiKey == "" {
		return fmt.Errorf("iletops: API anahtarı gerekli: NewClient(\"il_...\") ya da %s ortam değişkeni", APIKeyEnv)
	}
	if opts == nil {
		opts = &RequestOptions{}
	}
	var payload []byte
	if body != nil {
		// HTML kaçışlanmaz; panelin istek günlüklerinde içerik okunur kalır.
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(body); err != nil {
			return fmt.Errorf("iletops: gövde JSON'a çevrilemedi: %w", err)
		}
		payload = bytes.TrimRight(buf.Bytes(), "\n")
	}
	target := c.baseURL + path
	if len(opts.Query) > 0 {
		target += "?" + opts.Query.Encode()
	}
	_, hasKey := opts.Headers["Idempotency-Key"]
	idempotent := method == http.MethodGet || method == http.MethodPatch || method == http.MethodPut || method == http.MethodDelete || hasKey
	if opts.Idempotent != nil {
		idempotent = *opts.Idempotent
	}

	for attempt := 0; ; attempt++ {
		canRetry := attempt < c.maxRetries
		req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "iletops-go/"+Version)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if canRetry && idempotent {
				if err := c.sleep(ctx, backoff(attempt)); err != nil {
					return err
				}
				continue
			}
			return &ConnectionError{Err: err}
		}
		data, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return &ConnectionError{Err: readErr}
		}

		if res.StatusCode >= 200 && res.StatusCode < 300 {
			if out == nil || len(data) == 0 {
				return nil
			}
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("iletops: yanıt çözümlenemedi: %w", err)
			}
			return nil
		}

		apiErr := errorFromResponse(res.StatusCode, data, res.Header.Get("Retry-After"))
		// Hız sınırında istek işlenmemiştir; güvenle yeniden denenir. Günlük sınır gün bitmeden açılmaz.
		retryable := (res.StatusCode == 429 && apiErr.Code != "daily_quota_exceeded") ||
			(idempotent && res.StatusCode >= 500 && res.StatusCode != 501)
		if !canRetry || !retryable {
			return apiErr
		}
		wait := backoff(attempt)
		if apiErr.RetryAfter > 0 {
			wait = apiErr.RetryAfter
		}
		if err := c.sleep(ctx, wait); err != nil {
			return err
		}
	}
}

func errorFromResponse(status int, data []byte, retryAfter string) *Error {
	var body struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(data, &body)
	e := &Error{Code: body.Name, Message: body.Message, StatusCode: status}
	if e.Code == "" {
		e.Code = "unknown_error"
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("İstek %d koduyla başarısız oldu.", status)
	}
	if seconds, err := strconv.ParseFloat(retryAfter, 64); err == nil && seconds > 0 {
		e.RetryAfter = time.Duration(seconds * float64(time.Second))
	}
	return e
}

// backoff: 0,5 sn, 1 sn, 2 sn... Aynı anda yeniden deneyen istemciler üst üste binmesin diye rastgelelik eklenir.
func backoff(attempt int) time.Duration {
	base := math.Min(8, 0.5*math.Pow(2, float64(attempt)))
	return time.Duration(base * (0.75 + mathrand.Float64()*0.5) * float64(time.Second))
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func pathID(v string) string { return url.PathEscape(v) }

func ptr[T any](v T) *T { return &v }
