package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	domainevents "github.com/BerkAkipek/incident-investigator/internal/events"
)

const (
	maxMessageLength = 4000
	maxMetadataBytes = 16 * 1024
)

type Repository interface {
	Create(ctx context.Context, event domainevents.Event) (domainevents.Event, error)
	GetByID(ctx context.Context, id string) (domainevents.Event, error)
	List(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, event domainevents.Event) (domainevents.Event, error) {
	validated, err := ValidateEvent(event)
	if err != nil {
		return domainevents.Event{}, err
	}
	return s.repo.Create(ctx, validated)
}

func (s *Service) GetByID(ctx context.Context, id string) (domainevents.Event, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error) {
	return s.repo.List(ctx, filter)
}

func ValidateEvent(event domainevents.Event) (domainevents.Event, error) {
	if event.Timestamp.IsZero() {
		return domainevents.Event{}, fmt.Errorf("timestamp is required")
	}
	if strings.TrimSpace(event.Source) == "" {
		return domainevents.Event{}, fmt.Errorf("source is required")
	}
	if strings.TrimSpace(event.Service) == "" {
		return domainevents.Event{}, fmt.Errorf("service is required")
	}
	if strings.TrimSpace(event.Environment) == "" {
		return domainevents.Event{}, fmt.Errorf("environment is required")
	}
	if !domainevents.ValidEnvironment(strings.TrimSpace(event.Environment)) {
		return domainevents.Event{}, fmt.Errorf("environment must be one of: %s", strings.Join(domainevents.AllowedEnvironments(), ", "))
	}
	if !domainevents.ValidSeverity(event.Severity) {
		return domainevents.Event{}, fmt.Errorf("severity must be one of: %s", joinValues(domainevents.AllowedSeverities()))
	}
	if !domainevents.ValidEventType(event.Type) {
		return domainevents.Event{}, fmt.Errorf("type must be one of: %s", joinValues(domainevents.AllowedEventTypes()))
	}
	message := strings.TrimSpace(event.Message)
	if message == "" {
		return domainevents.Event{}, fmt.Errorf("message is required")
	}
	if len(message) > maxMessageLength {
		return domainevents.Event{}, fmt.Errorf("message must be less than or equal to %d characters", maxMessageLength)
	}
	if event.Metadata == nil {
		event.Metadata = map[string]interface{}{}
	}
	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		return domainevents.Event{}, fmt.Errorf("metadata must be a valid JSON object")
	}
	if len(metadataJSON) > maxMetadataBytes {
		return domainevents.Event{}, fmt.Errorf("metadata must be less than or equal to %d bytes", maxMetadataBytes)
	}

	event.Source = strings.TrimSpace(event.Source)
	event.Service = strings.TrimSpace(event.Service)
	event.Environment = strings.TrimSpace(event.Environment)
	event.Message = message

	return event, nil
}

func joinValues[T ~string](values []T) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, string(value))
	}
	return strings.Join(parts, ", ")
}
