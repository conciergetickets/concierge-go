package concierge

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func newTest(t *testing.T, h http.HandlerFunc) *Client {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return NewClient(WithBaseURL(srv.URL), WithAPIKey("conc_k"), WithMCPKey("mk"), WithGuildID("g1"))
}

func TestTicketsListAndHeaders(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ext/g1/tickets" || r.URL.Query().Get("status") != "OPEN" ||
			r.Header.Get("Authorization") != "Bearer conc_k" || r.Header.Get("User-Agent") != "concierge-go/"+Version {
			t.Errorf("bad request %s %v", r.URL, r.Header)
		}
		w.Write([]byte(`{"tickets":[{"id":"t1","number":7,"status":"OPEN","createdAt":"2026-01-01T00:00:00Z"}],"total":1}`))
	})
	ts, err := c.Tickets.List(context.Background(), &TicketListParams{Status: "OPEN"})
	if err != nil || ts.Total != 1 || ts.Tickets[0].Number != 7 {
		t.Fatal(ts, err)
	}
}

func TestTicketsListAllPages(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("limit") != "2" || q.Get("userId") != "u1" {
			t.Errorf("bad query %s", r.URL.RawQuery)
		}
		switch q.Get("offset") {
		case "":
			w.Write([]byte(`{"tickets":[{"number":1},{"number":2}],"total":3}`))
		case "2":
			w.Write([]byte(`{"tickets":[{"number":3}],"total":3}`))
		default:
			t.Errorf("unexpected offset %s", q.Get("offset"))
		}
	})
	all, err := c.Tickets.ListAll(context.Background(), &TicketListParams{UserID: "u1", Limit: 2})
	if err != nil || len(all) != 3 || all[2].Number != 3 {
		t.Fatal(all, err)
	}
}

func TestCSATSummary(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ext/g1/csat" || r.URL.RawQuery != "" {
			t.Errorf("bad request %s", r.URL)
		}
		w.Write([]byte(`{"average":4.5,"count":2,"distribution":{"4":1,"5":1}}`))
	})
	s, err := c.CSAT.Summary(context.Background())
	if err != nil || s.Average != 4.5 || s.Count != 2 || s.Distribution["5"] != 1 {
		t.Fatal(s, err)
	}
}

func TestKBCreateAndDelete(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(204)
			return
		}
		var in KBArticleCreate
		json.NewDecoder(r.Body).Decode(&in)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(KBArticle{ID: "a1", Title: in.Title})
	})
	a, err := c.KB.Create(context.Background(), &KBArticleCreate{Title: "Hi", Content: "x"})
	if err != nil || a.Title != "Hi" {
		t.Fatal(a, err)
	}
	if err := c.KB.Delete(context.Background(), "a1"); err != nil {
		t.Fatal(err)
	}
}

func TestRetryThenTypedErrors(t *testing.T) {
	var n atomic.Int32
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			return
		}
		w.WriteHeader(404)
		w.Write([]byte(`{"error":"Ticket not found","code":"NOT_FOUND"}`))
	})
	_, err := c.Tickets.Get(context.Background(), "nope")
	var e *Error
	if !errors.Is(err, ErrNotFound) || !errors.As(err, &e) || e.Code != "NOT_FOUND" || n.Load() != 2 {
		t.Fatal(err, n.Load())
	}
	if errors.Is(err, ErrAuthentication) || !errors.Is(err, ErrAPI) {
		t.Fatal("sentinel mismatch")
	}
}

func TestToolsSessionAndSSE(t *testing.T) {
	var inits atomic.Int32
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		var msg struct {
			ID     any    `json:"id"`
			Method string `json:"method"`
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &msg)
		switch msg.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "s"+string(rune('0'+inits.Add(1))))
			w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
		case "notifications/initialized":
			w.WriteHeader(202)
		case "tools/call":
			// first call with s1 fails as an expired session
			if r.Header.Get("Mcp-Session-Id") == "s1" {
				w.WriteHeader(404)
				w.Write([]byte(`{"error":"Session not found"}`))
				return
			}
			if msg.Params.Name != "add_tag" || msg.Params.Arguments["ticketId"] != "t1" {
				t.Errorf("bad call %s", b)
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.Write([]byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":3,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"{\\\"ok\\\":true}\"}]}}\n\n"))
		}
	})
	res, err := c.Tools.AddTag(context.Background(), AddTagParams{TicketID: "t1", Tag: "vip"})
	if err != nil {
		t.Fatal(err)
	}
	var out struct{ OK bool }
	if err := res.Decode(&out); err != nil || !out.OK || inits.Load() != 2 {
		t.Fatal(out, err, inits.Load())
	}
}

func TestToolIsError(t *testing.T) {
	c := newTest(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"nope"}],"isError":true}}`))
	})
	_, err := c.Tools.Call(context.Background(), "close_ticket", map[string]any{"ticketId": "x"})
	var te *ToolError
	if !errors.As(err, &te) || te.Message != "nope" {
		t.Fatal(err)
	}
}
