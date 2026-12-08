package concierge

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

func setStr(q url.Values, k, v string) {
	if v != "" {
		q.Set(k, v)
	}
}

func setInt(q url.Values, k string, v int) {
	if v != 0 {
		q.Set(k, strconv.Itoa(v))
	}
}

// TicketListParams filters Tickets.List. Zero values are omitted.
type TicketListParams struct {
	Status, AgentID, UserID string
	Limit, Offset           int
}

// TicketList is one page of Tickets.List.
type TicketList struct {
	Tickets []Ticket `json:"tickets"`
	Total   int      `json:"total"`
}

// TicketsService covers /tickets.
type TicketsService struct{ c *Client }

// List returns one page of tickets matching the filters, plus the total count.
func (s *TicketsService) List(ctx context.Context, p *TicketListParams) (*TicketList, error) {
	q := url.Values{}
	if p != nil {
		setStr(q, "status", p.Status)
		setStr(q, "agentId", p.AgentID)
		setStr(q, "userId", p.UserID)
		setInt(q, "limit", p.Limit)
		setInt(q, "offset", p.Offset)
	}
	var out TicketList
	return &out, s.c.rest(ctx, http.MethodGet, "/tickets", q, nil, &out)
}

// ListAll pages through every matching ticket using offset pagination,
// starting at p.Offset with page size p.Limit (server default if 0).
func (s *TicketsService) ListAll(ctx context.Context, p *TicketListParams) ([]Ticket, error) {
	var page TicketListParams
	if p != nil {
		page = *p
	}
	var all []Ticket
	for {
		res, err := s.List(ctx, &page)
		if err != nil {
			return all, err
		}
		all = append(all, res.Tickets...)
		page.Offset += len(res.Tickets)
		if len(res.Tickets) == 0 || page.Offset >= res.Total {
			return all, nil
		}
	}
}

// Search runs a full-text ticket search. limit 0 uses the server default.
func (s *TicketsService) Search(ctx context.Context, query string, limit int) ([]Ticket, error) {
	q := url.Values{"q": {query}}
	setInt(q, "limit", limit)
	var out []Ticket
	return out, s.c.rest(ctx, http.MethodGet, "/tickets/search", q, nil, &out)
}

// Get fetches one ticket.
func (s *TicketsService) Get(ctx context.Context, ticketID string) (*Ticket, error) {
	var out Ticket
	return &out, s.c.rest(ctx, http.MethodGet, "/tickets/"+url.PathEscape(ticketID), nil, nil, &out)
}

// Update patches a ticket.
func (s *TicketsService) Update(ctx context.Context, ticketID string, u *TicketUpdate) (*Ticket, error) {
	var out Ticket
	return &out, s.c.rest(ctx, http.MethodPatch, "/tickets/"+url.PathEscape(ticketID), nil, u, &out)
}

// AgentsService covers /agents.
type AgentsService struct{ c *Client }

// List returns all agents.
func (s *AgentsService) List(ctx context.Context) ([]Agent, error) {
	var out []Agent
	return out, s.c.rest(ctx, http.MethodGet, "/agents", nil, nil, &out)
}

// Get fetches one agent.
func (s *AgentsService) Get(ctx context.Context, agentID string) (*Agent, error) {
	var out Agent
	return &out, s.c.rest(ctx, http.MethodGet, "/agents/"+url.PathEscape(agentID), nil, nil, &out)
}

// CustomerListParams filters Customers.List.
type CustomerListParams struct {
	Q     string
	VIP   *bool
	Limit int
}

// CustomerList is the Customers.List response.
type CustomerList struct {
	Customers []Customer `json:"customers"`
	Total     int        `json:"total"`
}

// CustomerDetail is the Customers.Get response.
type CustomerDetail struct {
	Customer Customer `json:"customer"`
	Tickets  []Ticket `json:"tickets"`
}

// CustomersService covers /customers.
type CustomersService struct{ c *Client }

// List returns customers.
func (s *CustomersService) List(ctx context.Context, p *CustomerListParams) (*CustomerList, error) {
	q := url.Values{}
	if p != nil {
		setStr(q, "q", p.Q)
		if p.VIP != nil {
			q.Set("vip", strconv.FormatBool(*p.VIP))
		}
		setInt(q, "limit", p.Limit)
	}
	var out CustomerList
	return &out, s.c.rest(ctx, http.MethodGet, "/customers", q, nil, &out)
}

// Get fetches a customer by Discord user ID.
func (s *CustomersService) Get(ctx context.Context, userID string) (*CustomerDetail, error) {
	var out CustomerDetail
	return &out, s.c.rest(ctx, http.MethodGet, "/customers/"+url.PathEscape(userID), nil, nil, &out)
}

// TagsService covers /tags.
type TagsService struct{ c *Client }

// List returns ticket tags.
func (s *TagsService) List(ctx context.Context) ([]TicketTag, error) {
	var out []TicketTag
	return out, s.c.rest(ctx, http.MethodGet, "/tags", nil, nil, &out)
}

// KBService covers /kb.
type KBService struct{ c *Client }

// List returns knowledge-base articles.
func (s *KBService) List(ctx context.Context) ([]KBArticle, error) {
	var out []KBArticle
	return out, s.c.rest(ctx, http.MethodGet, "/kb", nil, nil, &out)
}

// Create adds an article.
func (s *KBService) Create(ctx context.Context, a *KBArticleCreate) (*KBArticle, error) {
	var out KBArticle
	return &out, s.c.rest(ctx, http.MethodPost, "/kb", nil, a, &out)
}

// Update patches an article.
func (s *KBService) Update(ctx context.Context, id string, a *KBArticleUpdate) (*KBArticle, error) {
	var out KBArticle
	return &out, s.c.rest(ctx, http.MethodPatch, "/kb/"+url.PathEscape(id), nil, a, &out)
}

// Delete removes an article.
func (s *KBService) Delete(ctx context.Context, id string) error {
	return s.c.rest(ctx, http.MethodDelete, "/kb/"+url.PathEscape(id), nil, nil, nil)
}

// TranscriptsService covers /transcripts.
type TranscriptsService struct{ c *Client }

// List returns recent transcripts. limit 0 uses the server default.
func (s *TranscriptsService) List(ctx context.Context, limit int) ([]Transcript, error) {
	q := url.Values{}
	setInt(q, "limit", limit)
	var out []Transcript
	return out, s.c.rest(ctx, http.MethodGet, "/transcripts", q, nil, &out)
}

// Get fetches the transcript for a ticket.
func (s *TranscriptsService) Get(ctx context.Context, ticketID string) (*Transcript, error) {
	var out Transcript
	return &out, s.c.rest(ctx, http.MethodGet, "/transcripts/"+url.PathEscape(ticketID), nil, nil, &out)
}

// AnalyticsSummary is the Analytics.Summary response.
type AnalyticsSummary struct {
	Volumes          map[string]int     `json:"volumes"`
	ResponseTimes    map[string]float64 `json:"responseTimes"`
	AgentLeaderboard []struct {
		AgentID         string  `json:"agentId"`
		Resolved        int     `json:"resolved"`
		AvgResponseTime float64 `json:"avgResponseTime"`
	} `json:"agentLeaderboard"`
	CSAT struct {
		Avg   float64 `json:"avg"`
		Count int     `json:"count"`
	} `json:"csat"`
}

// PeakHour is one bucket of Analytics.PeakHours.
type PeakHour struct {
	DayOfWeek int `json:"dayOfWeek"`
	Hour      int `json:"hour"`
	Count     int `json:"count"`
}

// AnalyticsService covers /analytics. days 0 uses the server default (30).
type AnalyticsService struct{ c *Client }

func daysQ(days int) url.Values {
	q := url.Values{}
	setInt(q, "days", days)
	return q
}

// Summary returns volumes, response times, leaderboard and CSAT.
func (s *AnalyticsService) Summary(ctx context.Context, days int) (*AnalyticsSummary, error) {
	var out AnalyticsSummary
	return &out, s.c.rest(ctx, http.MethodGet, "/analytics", daysQ(days), nil, &out)
}

// PeakHours returns ticket counts by weekday and hour.
func (s *AnalyticsService) PeakHours(ctx context.Context, days int) ([]PeakHour, error) {
	var out []PeakHour
	return out, s.c.rest(ctx, http.MethodGet, "/analytics/peak-hours", daysQ(days), nil, &out)
}

// Export returns the raw export body. format is "csv" or "json" ("" = server default).
func (s *AnalyticsService) Export(ctx context.Context, days int, format string) ([]byte, error) {
	q := daysQ(days)
	setStr(q, "format", format)
	var out []byte
	return out, s.c.rest(ctx, http.MethodGet, "/analytics/export", q, nil, &out)
}

// CSATSummary is the CSAT.Summary response. Distribution maps rating ("1".."5") to count.
type CSATSummary struct {
	Average      float64        `json:"average"`
	Count        int            `json:"count"`
	Distribution map[string]int `json:"distribution"`
}

// CSATService covers /csat.
type CSATService struct{ c *Client }

// Summary returns aggregate CSAT.
func (s *CSATService) Summary(ctx context.Context) (*CSATSummary, error) {
	var out CSATSummary
	return &out, s.c.rest(ctx, http.MethodGet, "/csat", nil, nil, &out)
}

// Responses lists CSAT responses. Zero limit/minRating are omitted.
func (s *CSATService) Responses(ctx context.Context, limit, minRating int) ([]CSATResponse, error) {
	q := url.Values{}
	setInt(q, "limit", limit)
	setInt(q, "minRating", minRating)
	var out []CSATResponse
	return out, s.c.rest(ctx, http.MethodGet, "/csat/responses", q, nil, &out)
}
