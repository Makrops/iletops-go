package iletops

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const secretPrefix = "whsec_"

// VerifyOptions, webhook doğrulama ayarları.
type VerifyOptions struct {
	// Tolerance, zaman damgası için kabul edilen sapma. Sıfırsa 5 dakika.
	Tolerance time.Duration
	// Now, test için; sıfırsa time.Now().
	Now time.Time
}

func verifyFail(reason string) error { return fmt.Errorf("%w: %s", ErrWebhookVerification, reason) }

// VerifyWebhook, imzayı doğrular ve olayı döner. body isteğin ham gövdesi olmalıdır; ayrıştırılıp
// yeniden yazılmış JSON imzayı tutmaz.
//
//	body, _ := io.ReadAll(r.Body)
//	event, err := iletops.VerifyWebhook(os.Getenv("ILETOPS_WEBHOOK_SECRET"), r.Header, body, iletops.VerifyOptions{})
func VerifyWebhook(secret string, header http.Header, body []byte, opts VerifyOptions) (*WebhookEvent, error) {
	if !strings.HasPrefix(secret, secretPrefix) {
		return nil, verifyFail("imza sırrı geçersiz biçimde")
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, secretPrefix))
	if err != nil {
		return nil, verifyFail("imza sırrı geçersiz biçimde")
	}
	id := header.Get("webhook-id")
	timestamp := header.Get("webhook-timestamp")
	given := header.Get("webhook-signature")
	if id == "" || timestamp == "" || given == "" {
		return nil, verifyFail("imza başlıkları eksik")
	}
	sent, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || sent < 0 {
		return nil, verifyFail("zaman damgası geçersiz")
	}
	tolerance := opts.Tolerance
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	if diff := now.Unix() - sent; diff > int64(tolerance.Seconds()) || -diff > int64(tolerance.Seconds()) {
		return nil, verifyFail("zaman damgası kabul edilen aralığın dışında")
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(body)
	expected := []byte(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	for _, candidate := range strings.Split(given, " ") {
		version, value, ok := strings.Cut(candidate, ",")
		if ok && version == "v1" && subtle.ConstantTimeCompare([]byte(value), expected) == 1 {
			var event WebhookEvent
			if err := json.Unmarshal(body, &event); err != nil {
				return nil, verifyFail("gövde JSON değil")
			}
			return &event, nil
		}
	}
	return nil, verifyFail("imza doğrulanamadı")
}
