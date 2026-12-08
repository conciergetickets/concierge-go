package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func sign(b, secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(b))
	return hex.EncodeToString(m.Sum(nil))
}

func body(ts time.Time) string {
	return `{"event":"ticket_created","timestamp":"` + ts.UTC().Format(time.RFC3339) + `","data":{"id":"t1"}}`
}

func TestConstructEvent(t *testing.T) {
	b := body(time.Now())
	ev, err := ConstructEvent([]byte(b), sign(b, "s"), "s", 0)
	if err != nil || ev.Event != "ticket_created" {
		t.Fatal(ev, err)
	}
	if _, err := ConstructEvent([]byte(b), sign(b, "x"), "s", 0); !errors.Is(err, ErrInvalidSignature) {
		t.Fatal(err)
	}
	if err := Verify([]byte(b), "", "s"); !errors.Is(err, ErrMissingSignature) {
		t.Fatal(err)
	}
	old := body(time.Now().Add(-time.Hour))
	if _, err := ConstructEvent([]byte(old), sign(old, "s"), "s", 0); !errors.Is(err, ErrTimestamp) {
		t.Fatal(err)
	}
	if _, err := ConstructEvent([]byte(old), sign(old, "s"), "s", -1); err != nil {
		t.Fatal(err)
	}
}

func TestMiddleware(t *testing.T) {
	h := Middleware("s")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, _ := FromContext(r.Context())
		w.Write([]byte(ev.Event))
	}))
	b := body(time.Now())
	for _, tc := range []struct {
		sig  string
		code int
	}{{sign(b, "s"), 200}, {"deadbeef", 400}} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(b))
		r.Header.Set(SignatureHeader, tc.sig)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatal(tc, w.Code, w.Body)
		}
	}
}
