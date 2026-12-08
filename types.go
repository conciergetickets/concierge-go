// Types mirror openapi.json components.schemas (REST resources).

package concierge

import (
	"encoding/json"
	"time"
)

// Ticket — Concierge Ticket record.
type Ticket struct {
	ID                 string          `json:"id"`
	Number             int             `json:"number"`
	GuildID            string          `json:"guildId"`
	ThreadID           *string         `json:"threadId"`
	UserChannelID      *string         `json:"userChannelId"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
	ClosedAt           *time.Time      `json:"closedAt"`
	UserID             string          `json:"userId"`
	Username           string          `json:"username"`
	UserAvatar         *string         `json:"userAvatar"`
	AgentID            *string         `json:"agentId"`
	Status             string          `json:"status"`
	Priority           string          `json:"priority"`
	CategoryID         *string         `json:"categoryId"`
	Tags               []string        `json:"tags"`
	SnoozedUntil       *time.Time      `json:"snoozedUntil"`
	MergedIntoID       *string         `json:"mergedIntoId"`
	SplitFromID        *string         `json:"splitFromId"`
	Locked             bool            `json:"locked"`
	GithubIssueURL     *string         `json:"githubIssueUrl"`
	AISummary          *string         `json:"aiSummary"`
	AISentiment        *string         `json:"aiSentiment"`
	AIIntent           *string         `json:"aiIntent"`
	PanelID            *string         `json:"panelId"`
	AIConfidence       *float64        `json:"aiConfidence"`
	AIHandled          bool            `json:"aiHandled"`
	AIResponseCount    int             `json:"aiResponseCount"`
	NudgeCount         int             `json:"nudgeCount"`
	LastNudgeAt        *time.Time      `json:"lastNudgeAt"`
	CSATRemindersSent  int             `json:"csatRemindersSent"`
	FirstResponseAt    *time.Time      `json:"firstResponseAt"`
	SlaBreached        bool            `json:"slaBreached"`
	AnonymousID        *string         `json:"anonymousId"`
	AgentDifficulty    *int            `json:"agentDifficulty"`
	IsVip              bool            `json:"isVip"`
	ExternalID         *string         `json:"externalId"`
	ExternalProvider   *string         `json:"externalProvider"`
	LastSyncedAt       *time.Time      `json:"lastSyncedAt"`
	AIPaused           bool            `json:"aiPaused"`
	ExtractedData      json.RawMessage `json:"extractedData"`
	FormData           json.RawMessage `json:"formData"`
	TranscriptURL      *string         `json:"transcriptUrl"`
	MessagesPurgeAt    *time.Time      `json:"messagesPurgeAt"`
	CSATResponse       *CSATResponse   `json:"csatResponse"`
	Activities         json.RawMessage `json:"activities"`
	Messages           json.RawMessage `json:"messages"`
	Transcript         *Transcript     `json:"transcript"`
	ScheduledResponses json.RawMessage `json:"scheduledResponses"`
	FollowUps          json.RawMessage `json:"followUps"`
}

// Agent — Concierge Agent record.
type Agent struct {
	ID              string          `json:"id"`
	GuildID         string          `json:"guildId"`
	UserID          string          `json:"userId"`
	Username        string          `json:"username"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
	Role            string          `json:"role"`
	Status          string          `json:"status"`
	WorkloadCap     int             `json:"workloadCap"`
	Skills          []string        `json:"skills"`
	TotalResolved   int             `json:"totalResolved"`
	AvgResponseTime int             `json:"avgResponseTime"`
	AvgCsatScore    float64         `json:"avgCsatScore"`
	Schedule        json.RawMessage `json:"schedule"`
	Timezone        string          `json:"timezone"`
	Tickets         json.RawMessage `json:"tickets"`
}

// KBArticle — Concierge KBArticle record.
type KBArticle struct {
	ID           string    `json:"id"`
	GuildID      string    `json:"guildId"`
	Slug         *string   `json:"slug"`
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	Tags         []string  `json:"tags"`
	Status       string    `json:"status"`
	ViewCount    int       `json:"viewCount"`
	SourceURL    *string   `json:"sourceUrl"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	EmbeddingRef *string   `json:"embeddingRef"`
}

// KBArticleCreate — Payload for creating a KBArticle. Server-managed fields are omitted.
type KBArticleCreate struct {
	Slug         *string  `json:"slug,omitempty"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	Tags         []string `json:"tags,omitempty"`
	Status       string   `json:"status,omitempty"`
	SourceURL    *string  `json:"sourceUrl,omitempty"`
	EmbeddingRef *string  `json:"embeddingRef,omitempty"`
}

// KBArticleUpdate — Partial update for KBArticle. Every property is optional.
type KBArticleUpdate struct {
	Slug         *string  `json:"slug,omitempty"`
	Title        *string  `json:"title,omitempty"`
	Content      *string  `json:"content,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	Status       *string  `json:"status,omitempty"`
	SourceURL    *string  `json:"sourceUrl,omitempty"`
	EmbeddingRef *string  `json:"embeddingRef,omitempty"`
}

// TicketUpdate — Partial update for Ticket. Every property is optional.
type TicketUpdate struct {
	ThreadID         *string         `json:"threadId,omitempty"`
	UserChannelID    *string         `json:"userChannelId,omitempty"`
	UserID           *string         `json:"userId,omitempty"`
	Username         *string         `json:"username,omitempty"`
	UserAvatar       *string         `json:"userAvatar,omitempty"`
	AgentID          *string         `json:"agentId,omitempty"`
	Status           *string         `json:"status,omitempty"`
	Priority         *string         `json:"priority,omitempty"`
	CategoryID       *string         `json:"categoryId,omitempty"`
	Tags             []string        `json:"tags,omitempty"`
	SnoozedUntil     *time.Time      `json:"snoozedUntil,omitempty"`
	MergedIntoID     *string         `json:"mergedIntoId,omitempty"`
	SplitFromID      *string         `json:"splitFromId,omitempty"`
	Locked           *bool           `json:"locked,omitempty"`
	GithubIssueURL   *string         `json:"githubIssueUrl,omitempty"`
	AISummary        *string         `json:"aiSummary,omitempty"`
	AISentiment      *string         `json:"aiSentiment,omitempty"`
	AIIntent         *string         `json:"aiIntent,omitempty"`
	PanelID          *string         `json:"panelId,omitempty"`
	AIConfidence     *float64        `json:"aiConfidence,omitempty"`
	AnonymousID      *string         `json:"anonymousId,omitempty"`
	AgentDifficulty  *int            `json:"agentDifficulty,omitempty"`
	IsVip            *bool           `json:"isVip,omitempty"`
	ExternalID       *string         `json:"externalId,omitempty"`
	ExternalProvider *string         `json:"externalProvider,omitempty"`
	AIPaused         *bool           `json:"aiPaused,omitempty"`
	ExtractedData    json.RawMessage `json:"extractedData,omitempty"`
	FormData         json.RawMessage `json:"formData,omitempty"`
	TranscriptURL    *string         `json:"transcriptUrl,omitempty"`
	MessagesPurgeAt  *time.Time      `json:"messagesPurgeAt,omitempty"`
}

// Customer — Aggregated customer profile (denormalized from tickets).
type Customer struct {
	UserID       string    `json:"userId"`
	Username     string    `json:"username"`
	Vip          bool      `json:"vip"`
	Tier         string    `json:"tier"`
	Tags         []string  `json:"tags"`
	Notes        string    `json:"notes"`
	Timezone     string    `json:"timezone"`
	TotalTickets int       `json:"totalTickets"`
	LastSeen     time.Time `json:"lastSeen"`
}

// TicketTag — Concierge TicketTag record.
type TicketTag struct {
	ID          string  `json:"id"`
	GuildID     string  `json:"guildId"`
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Emoji       *string `json:"emoji"`
	Description *string `json:"description"`
}

// Transcript — Concierge Transcript record.
type Transcript struct {
	ID           string          `json:"id"`
	TicketID     string          `json:"ticketId"`
	CreatedAt    time.Time       `json:"createdAt"`
	Content      json.RawMessage `json:"content"`
	MessageCount int             `json:"messageCount"`
	Duration     int             `json:"duration"`
}

// CSATResponse — Concierge CSATResponse record.
type CSATResponse struct {
	ID           string    `json:"id"`
	TicketID     *string   `json:"ticketId"`
	GuildID      string    `json:"guildId"`
	TicketNumber int       `json:"ticketNumber"`
	UserID       string    `json:"userId"`
	Rating       int       `json:"rating"`
	Feedback     *string   `json:"feedback"`
	CreatedAt    time.Time `json:"createdAt"`
}
