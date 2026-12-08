package concierge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// AccountService calls dashboard routes (/api/v1/auth/*, /api/v1/guilds/{guildId}/*)
// as the user who owns the account token (cpat_...).
type AccountService struct{ c *Client }

// AccountToken is a personal access token. Token is only set on Create.
type AccountToken struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Token     string `json:"token,omitempty"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"createdAt"`
}

// Request calls any dashboard route. path is relative to /api/v1 (e.g. "/guilds/123/panels").
// body is JSON-encoded if non-nil; the response is decoded into out if non-nil.
func (s *AccountService) Request(ctx context.Context, method, path string, body any, query url.Values, out any) error {
	if s.c.accountToken == "" {
		return errors.New("concierge: account token missing (WithAccountToken or CONCIERGE_ACCOUNT_TOKEN)")
	}
	return s.c.do(ctx, method, "/api/v1/"+strings.TrimLeft(path, "/"), s.c.accountToken, query, body, out)
}

// Me returns the token owner's profile.
func (s *AccountService) Me(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	return out, s.Request(ctx, http.MethodGet, "/auth/me", nil, nil, &out)
}

// Guilds returns the servers the owner manages (502 if their Discord session expired).
func (s *AccountService) Guilds(ctx context.Context) (json.RawMessage, error) {
	var out json.RawMessage
	return out, s.Request(ctx, http.MethodGet, "/auth/guilds", nil, nil, &out)
}

// Tokens manages the owner's account tokens.
func (s *AccountService) Tokens() *AccountTokensService { return &AccountTokensService{s} }

// AccountTokensService covers /auth/tokens.
type AccountTokensService struct{ s *AccountService }

// List returns the owner's account tokens (without secrets).
func (t *AccountTokensService) List(ctx context.Context) ([]AccountToken, error) {
	var out []AccountToken
	return out, t.s.Request(ctx, http.MethodGet, "/auth/tokens", nil, nil, &out)
}

// Create makes a new token. The secret is in Token and is shown only once.
func (t *AccountTokensService) Create(ctx context.Context, name string) (*AccountToken, error) {
	var out AccountToken
	return &out, t.s.Request(ctx, http.MethodPost, "/auth/tokens", map[string]string{"name": name}, nil, &out)
}

// Revoke deletes a token.
func (t *AccountTokensService) Revoke(ctx context.Context, id string) error {
	return t.s.Request(ctx, http.MethodDelete, "/auth/tokens/"+url.PathEscape(id), nil, nil, nil)
}
