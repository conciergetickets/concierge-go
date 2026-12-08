package concierge

//go:generate go run ./internal/gen

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
)

// ToolsService calls the Tools API (MCP over Streamable HTTP). Typed wrappers for
// every tool live in tools_gen.go; Call is the generic escape hatch.
type ToolsService struct {
	c       *Client
	mu      sync.Mutex
	session string
	nextID  atomic.Int64
}

// Tool describes one tool from List.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// ToolResult is the result of a tools/call.
type ToolResult struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError,omitempty"`
}

// Text joins all text content blocks.
func (r *ToolResult) Text() string {
	var b strings.Builder
	for _, c := range r.Content {
		b.WriteString(c.Text)
	}
	return b.String()
}

// Decode unmarshals the text content (usually JSON) into v.
func (r *ToolResult) Decode(v any) error { return json.Unmarshal([]byte(r.Text()), v) }

// ToolError is returned when a tool reports isError or the JSON-RPC call fails.
type ToolError struct {
	Tool    string
	Code    int
	Message string
}

func (e *ToolError) Error() string { return fmt.Sprintf("concierge: tool %s: %s", e.Tool, e.Message) }

func (t *ToolsService) path() string {
	return "/api/v1/guilds/" + url.PathEscape(t.c.guildID) + "/mcp"
}

// post sends one JSON-RPC message. It returns the decoded "result" (nil for notifications).
func (t *ToolsService) post(ctx context.Context, method string, params any, notify bool) (json.RawMessage, http.Header, error) {
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	if !notify {
		msg["id"] = t.nextID.Add(1)
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, nil, err
	}
	h := http.Header{"Accept": {"application/json, text/event-stream"}}
	t.mu.Lock()
	if t.session != "" {
		h.Set("Mcp-Session-Id", t.session)
	}
	t.mu.Unlock()
	resp, err := t.c.send(ctx, http.MethodPost, t.path(), t.c.mcpKey, body, h)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil || notify {
		return nil, resp.Header, err
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = sseData(raw)
	}
	var rpc struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &rpc); err != nil {
		return nil, nil, fmt.Errorf("concierge: bad MCP response: %w", err)
	}
	if rpc.Error != nil {
		return nil, nil, &ToolError{Tool: method, Code: rpc.Error.Code, Message: rpc.Error.Message}
	}
	return rpc.Result, resp.Header, nil
}

// sseData returns the last JSON-RPC payload from an SSE body.
func sseData(b []byte) []byte {
	var last []byte
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if d, ok := bytes.CutPrefix(sc.Bytes(), []byte("data:")); ok {
			last = append([]byte(nil), bytes.TrimSpace(d)...)
		}
	}
	return last
}

func (t *ToolsService) ensureSession(ctx context.Context) error {
	t.mu.Lock()
	ok := t.session != ""
	t.mu.Unlock()
	if ok {
		return nil
	}
	if t.c.mcpKey == "" {
		return errors.New("concierge: MCP key missing (WithMCPKey or CONCIERGE_MCP_KEY)")
	}
	if t.c.guildID == "" {
		return errors.New("concierge: guild ID missing (WithGuildID or CONCIERGE_GUILD_ID)")
	}
	_, h, err := t.post(ctx, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "concierge-go", "version": Version},
	}, false)
	if err != nil {
		return err
	}
	t.mu.Lock()
	t.session = h.Get("Mcp-Session-Id")
	t.mu.Unlock()
	_, _, err = t.post(ctx, "notifications/initialized", nil, true)
	return err
}

func isSessionErr(err error) bool {
	var e *Error
	return errors.As(err, &e) && (e.StatusCode == 404 || e.StatusCode == 400) &&
		strings.Contains(strings.ToLower(e.Message), "session")
}

// rpc runs a request, re-initialising once if the session expired.
func (t *ToolsService) rpc(ctx context.Context, method string, params any) (json.RawMessage, error) {
	for i := 0; ; i++ {
		if err := t.ensureSession(ctx); err != nil {
			return nil, err
		}
		res, _, err := t.post(ctx, method, params, false)
		if i == 0 && isSessionErr(err) {
			t.mu.Lock()
			t.session = ""
			t.mu.Unlock()
			continue
		}
		return res, err
	}
}

// List returns every tool the server exposes.
func (t *ToolsService) List(ctx context.Context) ([]Tool, error) {
	res, err := t.rpc(ctx, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct{ Tools []Tool }
	return out.Tools, json.Unmarshal(res, &out)
}

// Call invokes a tool by name. args may be a map or any JSON-marshalable struct.
// A result with isError set is returned as *ToolError.
func (t *ToolsService) Call(ctx context.Context, name string, args any) (*ToolResult, error) {
	if args == nil {
		args = map[string]any{}
	}
	res, err := t.rpc(ctx, "tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return nil, err
	}
	var r ToolResult
	if err := json.Unmarshal(res, &r); err != nil {
		return nil, err
	}
	if r.IsError {
		return &r, &ToolError{Tool: name, Message: r.Text()}
	}
	return &r, nil
}
