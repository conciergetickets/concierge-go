// Package webhook verifies and parses Concierge outgoing webhooks.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// Header names sent by Concierge.
const (
	SignatureHeader = "X-Concierge-Signature"
	EventHeader     = "X-Concierge-Event"
)

// DefaultTolerance is the maximum accepted age of body.timestamp.
const DefaultTolerance = 5 * time.Minute

// Errors returned by Verify and ConstructEvent.
var (
	ErrMissingSignature = errors.New("webhook: missing signature")
	ErrInvalidSignature = errors.New("webhook: invalid signature")
	ErrTimestamp        = errors.New("webhook: timestamp outside tolerance")
)

// Event is a webhook payload.
type Event struct {
	Event     string          `json:"event"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// Verify checks signature (hex HMAC-SHA256 of the raw body) in constant time.
func Verify(body []byte, signature, secret string) error {
	if signature == "" {
		return ErrMissingSignature
	}
	got, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return ErrInvalidSignature
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	if !hmac.Equal(got, m.Sum(nil)) {
		return ErrInvalidSignature
	}
	return nil
}

// ConstructEvent verifies the signature, parses the body and rejects events whose
// timestamp is further than tolerance from now. tolerance 0 means DefaultTolerance;
// a negative tolerance disables the check.
func ConstructEvent(body []byte, signature, secret string, tolerance time.Duration) (*Event, error) {
	if err := Verify(body, signature, secret); err != nil {
		return nil, err
	}
	var ev Event
	if err := json.Unmarshal(body, &ev); err != nil {
		return nil, err
	}
	if tolerance == 0 {
		tolerance = DefaultTolerance
	}
	if tolerance > 0 {
		if d := time.Since(ev.Timestamp); d > tolerance || d < -tolerance {
			return nil, ErrTimestamp
		}
	}
	return &ev, nil
}

type ctxKey struct{}

// FromContext returns the verified event stored by Middleware.
func FromContext(ctx context.Context) (*Event, bool) {
	ev, ok := ctx.Value(ctxKey{}).(*Event)
	return ev, ok
}

// Middleware verifies each request (DefaultTolerance) and responds 400 on failure.
// On success the event is available via FromContext and r.Body is still readable.
func Middleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
			if err != nil {
				http.Error(w, "bad body", http.StatusBadRequest)
				return
			}
			ev, err := ConstructEvent(body, r.Header.Get(SignatureHeader), secret, 0)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, ev)))
		})
	}
}
