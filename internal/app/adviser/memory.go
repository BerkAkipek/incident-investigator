package adviser

import (
	"context"
	"time"
)

type ChatSession struct {
	ID              string    `json:"id"`
	InvestigationID string    `json:"investigation_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type StoredChatMessage struct {
	ID              string      `json:"id"`
	SessionID       string      `json:"session_id"`
	InvestigationID string      `json:"investigation_id"`
	Role            MessageRole `json:"role"`
	Content         string      `json:"content"`
	CreatedAt       time.Time   `json:"created_at"`
}

type MessageFilter struct {
	SessionID       string
	InvestigationID string
	Limit           int
	Before          *time.Time
}

type MemoryStore interface {
	CreateSession(ctx context.Context, investigationID string) (ChatSession, error)
	GetSession(ctx context.Context, sessionID string) (ChatSession, error)
	ListSessions(ctx context.Context, investigationID string, limit int) ([]ChatSession, error)
	AppendMessage(ctx context.Context, message StoredChatMessage) (StoredChatMessage, error)
	ListMessages(ctx context.Context, filter MessageFilter) ([]StoredChatMessage, error)
}
