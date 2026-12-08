package concierge

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAccount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer cpat_x" {
			t.Errorf("bad auth %q", r.Header.Get("Authorization"))
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/auth/me":
			w.Write([]byte(`{"id":"u1"}`))
		case "POST /api/v1/auth/tokens":
			b, _ := io.ReadAll(r.Body)
			if string(b) != `{"name":"ci"}` {
				t.Errorf("bad body %s", b)
			}
			w.Write([]byte(`{"id":"k1","name":"ci","token":"cpat_new","prefix":"cpat_ne"}`))
		case "DELETE /api/v1/auth/tokens/k1":
			w.WriteHeader(204)
		case "GET /api/v1/guilds/g9/panels":
			if r.URL.Query().Get("x") != "1" {
				t.Errorf("bad query %s", r.URL.RawQuery)
			}
			w.Write([]byte(`[{"id":"p1"}]`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	c := NewClient(WithBaseURL(srv.URL), WithAccountToken("cpat_x"), WithAPIKey("conc_k"))
	if me, err := c.Account.Me(ctx); err != nil || me["id"] != "u1" {
		t.Fatal(me, err)
	}
	if tk, err := c.Account.Tokens().Create(ctx, "ci"); err != nil || tk.Token != "cpat_new" {
		t.Fatal(tk, err)
	}
	if err := c.Account.Tokens().Revoke(ctx, "k1"); err != nil {
		t.Fatal(err)
	}
	var panels []map[string]any
	if err := c.Account.Request(ctx, "GET", "/guilds/g9/panels", nil, url.Values{"x": {"1"}}, &panels); err != nil || panels[0]["id"] != "p1" {
		t.Fatal(panels, err)
	}
}

func TestAccountMissingToken(t *testing.T) {
	t.Setenv("CONCIERGE_ACCOUNT_TOKEN", "")
	_, err := NewClient().Account.Me(context.Background())
	if err == nil || !strings.Contains(err.Error(), "account token missing") {
		t.Fatal(err)
	}
}
