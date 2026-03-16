package adviser

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

type inMemoryStoreStub struct {
	createSessionFn func(context.Context, string) (ChatSession, error)
	getSessionFn    func(context.Context, string) (ChatSession, error)
	listSessionsFn  func(context.Context, string, int) ([]ChatSession, error)
	appendMessageFn func(context.Context, StoredChatMessage) (StoredChatMessage, error)
	listMessagesFn  func(context.Context, MessageFilter) ([]StoredChatMessage, error)
}

func (s inMemoryStoreStub) CreateSession(ctx context.Context, investigationID string) (ChatSession, error) {
	return s.createSessionFn(ctx, investigationID)
}

func (s inMemoryStoreStub) GetSession(ctx context.Context, sessionID string) (ChatSession, error) {
	return s.getSessionFn(ctx, sessionID)
}

func (s inMemoryStoreStub) ListSessions(ctx context.Context, investigationID string, limit int) ([]ChatSession, error) {
	return s.listSessionsFn(ctx, investigationID, limit)
}

func (s inMemoryStoreStub) AppendMessage(ctx context.Context, message StoredChatMessage) (StoredChatMessage, error) {
	return s.appendMessageFn(ctx, message)
}

func (s inMemoryStoreStub) ListMessages(ctx context.Context, filter MessageFilter) ([]StoredChatMessage, error) {
	return s.listMessagesFn(ctx, filter)
}

func TestChatSessionJSONShape(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)
	session := ChatSession{
		ID:              "session-1",
		InvestigationID: "investigation-1",
		CreatedAt:       now,
		UpdatedAt:       now.Add(5 * time.Minute),
	}

	data, err := json.Marshal(session)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded["id"] != "session-1" {
		t.Fatalf("id = %#v, want %q", decoded["id"], "session-1")
	}
	if decoded["investigation_id"] != "investigation-1" {
		t.Fatalf("investigation_id = %#v, want %q", decoded["investigation_id"], "investigation-1")
	}
	if _, ok := decoded["created_at"]; !ok {
		t.Fatal("created_at missing")
	}
	if _, ok := decoded["updated_at"]; !ok {
		t.Fatal("updated_at missing")
	}
}

func TestStoredChatMessageJSONShape(t *testing.T) {
	t.Parallel()

	message := StoredChatMessage{
		ID:              "msg-1",
		SessionID:       "session-1",
		InvestigationID: "investigation-1",
		Role:            MessageRoleAssistant,
		Content:         "Fatal evidence followed the deployment.",
		CreatedAt:       time.Date(2026, time.March, 16, 10, 2, 0, 0, time.UTC),
	}

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded["session_id"] != "session-1" {
		t.Fatalf("session_id = %#v, want %q", decoded["session_id"], "session-1")
	}
	if decoded["investigation_id"] != "investigation-1" {
		t.Fatalf("investigation_id = %#v, want %q", decoded["investigation_id"], "investigation-1")
	}
	if decoded["role"] != string(MessageRoleAssistant) {
		t.Fatalf("role = %#v, want %q", decoded["role"], MessageRoleAssistant)
	}
}

func TestMemoryStoreInterfaceSupportsIncidentScopedFlow(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 16, 10, 0, 0, 0, time.UTC)
	store := inMemoryStoreStub{
		createSessionFn: func(_ context.Context, investigationID string) (ChatSession, error) {
			return ChatSession{
				ID:              "session-1",
				InvestigationID: investigationID,
				CreatedAt:       now,
				UpdatedAt:       now,
			}, nil
		},
		getSessionFn: func(_ context.Context, sessionID string) (ChatSession, error) {
			return ChatSession{
				ID:              sessionID,
				InvestigationID: "investigation-1",
				CreatedAt:       now,
				UpdatedAt:       now,
			}, nil
		},
		listSessionsFn: func(_ context.Context, investigationID string, limit int) ([]ChatSession, error) {
			return []ChatSession{{
				ID:              "session-1",
				InvestigationID: investigationID,
				CreatedAt:       now,
				UpdatedAt:       now,
			}}, nil
		},
		appendMessageFn: func(_ context.Context, message StoredChatMessage) (StoredChatMessage, error) {
			message.ID = "msg-1"
			return message, nil
		},
		listMessagesFn: func(_ context.Context, filter MessageFilter) ([]StoredChatMessage, error) {
			return []StoredChatMessage{{
				ID:              "msg-1",
				SessionID:       filter.SessionID,
				InvestigationID: filter.InvestigationID,
				Role:            MessageRoleUser,
				Content:         "What changed?",
				CreatedAt:       now,
			}}, nil
		},
	}

	session, err := store.CreateSession(context.Background(), "investigation-1")
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	if session.InvestigationID != "investigation-1" {
		t.Fatalf("session.InvestigationID = %q, want %q", session.InvestigationID, "investigation-1")
	}

	saved, err := store.AppendMessage(context.Background(), StoredChatMessage{
		SessionID:       session.ID,
		InvestigationID: session.InvestigationID,
		Role:            MessageRoleUser,
		Content:         "What changed?",
	})
	if err != nil {
		t.Fatalf("AppendMessage() error = %v", err)
	}
	if saved.ID != "msg-1" {
		t.Fatalf("saved.ID = %q, want %q", saved.ID, "msg-1")
	}

	messages, err := store.ListMessages(context.Background(), MessageFilter{
		SessionID:       session.ID,
		InvestigationID: session.InvestigationID,
		Limit:           20,
	})
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("len(messages) = %d, want %d", len(messages), 1)
	}
	if messages[0].SessionID != session.ID {
		t.Fatalf("messages[0].SessionID = %q, want %q", messages[0].SessionID, session.ID)
	}
}

var _ MemoryStore = inMemoryStoreStub{}
