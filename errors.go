package iletops

import (
	"errors"
	"fmt"
	"time"
)

// Error, API'nin hata yanıtı. Code makine tarafından okunabilir kod, ör. "domain_not_verified".
//
//	var apiErr *iletops.Error
//	if errors.As(err, &apiErr) && apiErr.Code == "domain_not_verified" { ... }
type Error struct {
	Code       string
	Message    string
	StatusCode int
	// RetryAfter, 429 yanıtında sunucunun önerdiği bekleme süresi; yoksa sıfır.
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	return fmt.Sprintf("iletops: %s (%d %s)", e.Message, e.StatusCode, e.Code)
}

// Is, errors.Is(err, iletops.ErrNotFound) gibi durum karşılaştırmalarını sağlar.
func (e *Error) Is(target error) bool {
	sentinel, ok := target.(*statusError)
	if !ok {
		return false
	}
	switch sentinel.kind {
	case "auth":
		return e.StatusCode == 401
	case "permission":
		return e.StatusCode == 403
	case "not_found":
		return e.StatusCode == 404
	case "conflict":
		return e.StatusCode == 409
	case "validation":
		return e.StatusCode == 400 || e.StatusCode == 422
	case "rate_limit":
		return e.StatusCode == 429
	case "server":
		return e.StatusCode >= 500
	}
	return false
}

type statusError struct{ kind string }

func (s *statusError) Error() string { return "iletops: " + s.kind }

var (
	// ErrAuthentication: API anahtarı eksik, geçersiz ya da iptal edilmiş (401).
	ErrAuthentication error = &statusError{"auth"}
	// ErrPermission: anahtarın bu işlem için yetkisi yok ya da alan adı doğrulanmamış (403).
	ErrPermission error = &statusError{"permission"}
	ErrNotFound   error = &statusError{"not_found"}
	ErrConflict   error = &statusError{"conflict"}
	// ErrValidation: istek geçersiz; Message hangi alanın hatalı olduğunu söyler (400, 422).
	ErrValidation error = &statusError{"validation"}
	ErrRateLimit  error = &statusError{"rate_limit"}
	ErrServer     error = &statusError{"server"}
)

// ConnectionError: sunucuya ulaşılamadı ya da istek zaman aşımına uğradı.
type ConnectionError struct{ Err error }

func (e *ConnectionError) Error() string { return "iletops: sunucuya ulaşılamadı: " + e.Err.Error() }
func (e *ConnectionError) Unwrap() error { return e.Err }

// ErrWebhookVerification: webhook imzası doğrulanamadı. Ayrıntı için hata metnine bakın.
var ErrWebhookVerification = errors.New("iletops: webhook doğrulanamadı")
