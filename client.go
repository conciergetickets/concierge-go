// Package concierge is the Go client for the Concierge REST API and Tools (MCP) API.
package concierge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Version is the SDK version.
const Version = "0.2.0"

// DefaultBaseURL is the production API host.
const DefaultBaseURL = "https://api.conciergetickets.net"

// Client talks to the Concierge REST and Tools APIs. Create one with NewClient.
type Client struct {
	apiKey, mcpKey, guildID, baseURL, accountToken string
	maxRetries                                     int
	httpClient                                     *http.Client

	Tickets     *TicketsService
	Agents      *AgentsService
	Customers   *CustomersService
	Tags        *TagsService
	KB          *KBService
	Transcripts *TranscriptsService
	Analytics   *AnalyticsService
	CSAT        *CSATService
	Tools       *ToolsService
	Account     *AccountService
}

// Option configures a Client.
type Option func(*Client)

// WithAPIKey sets the REST API key (conc_...). Defaults to $CONCIERGE_API_KEY.
func WithAPIKey(k string) Option { return func(c *Client) { c.apiKey = k } }

// WithMCPKey sets the Tools API key. Defaults to $CONCIERGE_MCP_KEY.
func WithMCPKey(k string) Option { return func(c *Client) { c.mcpKey = k } }

// WithAccountToken sets the account token (cpat_...) used only for dashboard
// routes (Client.Account). Defaults to $CONCIERGE_ACCOUNT_TOKEN.
func WithAccountToken(t string) Option { return func(c *Client) { c.accountToken = t } }

// WithGuildID sets the Discord server ID. Defaults to $CONCIERGE_GUILD_ID.
func WithGuildID(id string) Option { return func(c *Client) { c.guildID = id } }

// WithBaseURL overrides the API host. Defaults to $CONCIERGE_BASE_URL or DefaultBaseURL.
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }

// WithTimeout sets the per-request timeout (default 30s).
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.httpClient.Timeout = d } }

// WithMaxRetries sets how many times 429 and 5xx responses are retried (default 2).
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// WithHTTPClient supplies a custom *http.Client.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.httpClient = h } }

// NewClient builds a Client. Unset values fall back to CONCIERGE_* environment variables.
func NewClient(opts ...Option) *Client {
	c := &Client{
		apiKey:       os.Getenv("CONCIERGE_API_KEY"),
		mcpKey:       os.Getenv("CONCIERGE_MCP_KEY"),
		accountToken: os.Getenv("CONCIERGE_ACCOUNT_TOKEN"),
		guildID:      os.Getenv("CONCIERGE_GUILD_ID"),
		baseURL:      strings.TrimRight(os.Getenv("CONCIERGE_BASE_URL"), "/"),
		maxRetries:   2,
		httpClient:   &http.Client{Timeout: 30 * time.Second},
	}
	if c.baseURL == "" {
		c.baseURL = DefaultBaseURL
	}
	for _, o := range opts {
		o(c)
	}
	c.Tickets = &TicketsService{c}
	c.Agents = &AgentsService{c}
	c.Customers = &CustomersService{c}
	c.Tags = &TagsService{c}
	c.KB = &KBService{c}
	c.Transcripts = &TranscriptsService{c}
	c.Analytics = &AnalyticsService{c}
	c.CSAT = &CSATService{c}
	c.Tools = &ToolsService{c: c}
	c.Account = &AccountService{c}
	return c
}

// Error is returned for every non-2xx response. Use errors.Is with the
// sentinel errors (ErrAuthentication, ErrPermission, ErrNotFound, ErrRateLimit)
// or errors.As to read the details.
type Error struct {
	StatusCode int
	Message    string
	Code       string
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("concierge: %d %s (%s)", e.StatusCode, e.Message, e.Code)
	}
	return fmt.Sprintf("concierge: %d %s", e.StatusCode, e.Message)
}

// Sentinel errors matched by errors.Is against *Error.
var (
	ErrAuthentication = errors.New("concierge: authentication error")
	ErrPermission     = errors.New("concierge: permission error")
	ErrNotFound       = errors.New("concierge: not found")
	ErrRateLimit      = errors.New("concierge: rate limited")
	ErrAPI            = errors.New("concierge: api error")
)

// Is maps the status code to a sentinel error. Every *Error matches ErrAPI.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrAPI:
		return true
	case ErrAuthentication:
		return e.StatusCode == 401
	case ErrPermission:
		return e.StatusCode == 403
	case ErrNotFound:
		return e.StatusCode == 404
	case ErrRateLimit:
		return e.StatusCode == 429
	}
	return false
}

func retryAfter(h http.Header, attempt int) time.Duration {
	if s := h.Get("Retry-After"); s != "" {
		if n, err := strconv.ParseFloat(s, 64); err == nil {
			return time.Duration(n * float64(time.Second))
		}
		if t, err := http.ParseTime(s); err == nil {
			return time.Until(t)
		}
	}
	base := 500 * time.Millisecond << attempt
	return base + time.Duration(rand.Int63n(int64(base/2)))
}

// send performs an HTTP request with retries on 429/5xx and returns the raw response.
// The caller must close the body. Non-2xx responses are turned into *Error.
func (c *Client) send(ctx context.Context, method, path, key string, body []byte, hdr http.Header) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		var rd io.Reader
		if body != nil {
			rd = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rd)
		if err != nil {
			return nil, err
		}
		for k, v := range hdr {
			req.Header[k] = v
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("User-Agent", "concierge-go/"+Version)
		if body != nil && req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 300 {
			return resp, nil
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		apiErr := &Error{StatusCode: resp.StatusCode, Message: http.StatusText(resp.StatusCode)}
		var eb struct{ Error, Code string }
		if json.Unmarshal(raw, &eb) == nil && eb.Error != "" {
			apiErr.Message, apiErr.Code = eb.Error, eb.Code
		} else if len(raw) > 0 {
			apiErr.Message = strings.TrimSpace(string(raw))
		}
		wait := retryAfter(resp.Header, attempt)
		if resp.StatusCode == 429 {
			apiErr.RetryAfter = wait
		}
		if (resp.StatusCode != 429 && resp.StatusCode < 500) || attempt >= c.maxRetries {
			return nil, apiErr
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
}

// rest calls /api/v1/ext/{guildId}{path} and decodes JSON into out (if non-nil).
func (c *Client) rest(ctx context.Context, method, path string, q url.Values, in, out any) error {
	if c.apiKey == "" {
		return errors.New("concierge: API key missing (WithAPIKey or CONCIERGE_API_KEY)")
	}
	if c.guildID == "" {
		return errors.New("concierge: guild ID missing (WithGuildID or CONCIERGE_GUILD_ID)")
	}
	return c.do(ctx, method, "/api/v1/ext/"+url.PathEscape(c.guildID)+path, c.apiKey, q, in, out)
}

// do sends JSON in (if non-nil) to p with key and decodes the response into out (if non-nil).
func (c *Client) do(ctx context.Context, method, p, key string, q url.Values, in, out any) error {
	if len(q) > 0 {
		p += "?" + q.Encode()
	}
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	resp, err := c.send(ctx, method, p, key, body, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if b, ok := out.(*[]byte); ok {
		*b, err = io.ReadAll(resp.Body)
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
