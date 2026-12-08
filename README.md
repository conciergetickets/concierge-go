# concierge-go

Go client for [Concierge](https://conciergetickets.net): the REST API, the Tools API (all 208 operations, typed), and webhook verification. Standard library only, Go 1.22+.

## Install

```sh
go get github.com/conciergetickets/concierge-go
```

## Auth

| Surface | Key | Where to create it | Env var |
| --- | --- | --- | --- |
| REST (`c.Tickets`, `c.KB`, ...) | `conc_...` API key | Dashboard → Settings → API Keys | `CONCIERGE_API_KEY` |
| Tools (`c.Tools`) | MCP key | Dashboard → panel → MCP / AI agents | `CONCIERGE_MCP_KEY` |

Both keys are scoped to one Discord server: set `CONCIERGE_GUILD_ID` (or `WithGuildID`).

## Quickstart (REST)

```go
c := concierge.NewClient(
	concierge.WithAPIKey("conc_..."),
	concierge.WithGuildID("123456789012345678"),
)
ctx := context.Background()

open, err := c.Tickets.List(ctx, &concierge.TicketListParams{Status: "OPEN", Limit: 20})
t, err := c.Tickets.Get(ctx, open.Tickets[0].ID) // open.Total has the full count
all, err := c.Tickets.ListAll(ctx, &concierge.TicketListParams{UserID: "1109876543210987654"}) // follows offset pagination
prio := "HIGH"
t, err = c.Tickets.Update(ctx, t.ID, &concierge.TicketUpdate{Priority: &prio})

art, err := c.KB.Create(ctx, &concierge.KBArticleCreate{Title: "Refunds", Content: "..."})
sum, err := c.Analytics.Summary(ctx, 30)
csv, err := c.Analytics.Export(ctx, 30, "csv")
```

Services: `Tickets` (List, ListAll, Search, Get, Update), `Agents` (List, Get), `Customers` (List, Get), `Tags` (List), `KB` (List, Create, Update, Delete), `Transcripts` (List, Get), `Analytics` (Summary, PeakHours, Export), `CSAT` (Summary, Responses).

## Tools API

Every tool has a typed method generated from `internal/gen/tools.json`:

```go
res, err := c.Tools.AddTag(ctx, concierge.AddTagParams{TicketID: id, Tag: "vip"})
fmt.Println(res.Text())        // raw text content
var v map[string]any
err = res.Decode(&v)            // text is usually JSON

// Generic call and discovery
res, err = c.Tools.Call(ctx, "close_ticket", map[string]any{"ticketId": id})
tools, err := c.Tools.List(ctx)
```

The client handles the MCP handshake and session header, parses JSON or SSE responses, and re-initialises once if the session expires. A tool result with `isError` comes back as `*concierge.ToolError`. Optional numeric and boolean params are pointers.

Regenerate after updating `internal/gen/tools.json`: `go generate ./...`

## Webhooks

```go
import "github.com/conciergetickets/concierge-go/webhook"

// As middleware: verifies X-Concierge-Signature and the timestamp (5 min tolerance)
http.Handle("/webhooks", webhook.Middleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	ev, _ := webhook.FromContext(r.Context())
	switch ev.Event {
	case "ticket_created": // json.Unmarshal(ev.Data, &...)
	}
})))

// Or by hand, on the raw body:
ev, err := webhook.ConstructEvent(body, r.Header.Get(webhook.SignatureHeader), secret, 0)
err = webhook.Verify(body, sig, secret) // signature only
```

Events: `ticket_created`, `ticket_closed`, `ticket_assigned`, `ticket_escalated`, `ticket_message`, `csat_received`, `agent_status_changed`, `test`. Pass a negative tolerance to `ConstructEvent` to skip the timestamp check.

## Account token (full account access)

An account token (`cpat_...`, created in the dashboard or via `Account.Tokens().Create`) acts as you on every dashboard route (`/api/v1/auth/*`, `/api/v1/guilds/{guildId}/*`) across all servers you manage. It is used only by `Client.Account`; the REST services keep using the `conc_` key. Set it with `WithAccountToken` or `CONCIERGE_ACCOUNT_TOKEN` (no guild ID needed).

```go
c := concierge.NewClient(concierge.WithAccountToken("cpat_..."))
me, _ := c.Account.Me(ctx)
guilds, _ := c.Account.Guilds(ctx) // 502 if your Discord session expired
tok, _ := c.Account.Tokens().Create(ctx, "ci") // tok.Token is shown once
_ = c.Account.Tokens().Revoke(ctx, tok.ID)

// Any dashboard route, path relative to /api/v1 (see openapi.json):
var panels []map[string]any
err := c.Account.Request(ctx, "GET", "/guilds/123/panels", nil, nil, &panels)
```

## Errors

Non-2xx responses return `*concierge.Error` (`StatusCode`, `Message`, `Code`, `RetryAfter`). Match with sentinels:

```go
switch {
case errors.Is(err, concierge.ErrAuthentication): // 401
case errors.Is(err, concierge.ErrPermission):     // 403, key belongs to another guild
case errors.Is(err, concierge.ErrNotFound):       // 404
case errors.Is(err, concierge.ErrRateLimit):      // 429
case errors.Is(err, concierge.ErrAPI):            // any other API error
}
```

## Retries and config

429 and 5xx responses are retried with exponential backoff and jitter, honouring `Retry-After`.

| Option | Default |
| --- | --- |
| `WithBaseURL` | `$CONCIERGE_BASE_URL` or `https://api.conciergetickets.net` |
| `WithTimeout` | 30s |
| `WithMaxRetries` | 2 |
| `WithHTTPClient` | `&http.Client{}` |

Every call takes a `context.Context`; cancelling it also cancels backoff waits.

## Examples

See `examples/rest`, `examples/tools`, `examples/webhook`.

## License

MIT
