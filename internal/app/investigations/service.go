package investigations

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/BerkAkipek/incident-investigator/internal/app/analysis"
	domainevents "github.com/BerkAkipek/incident-investigator/internal/events"
	domaininvestigations "github.com/BerkAkipek/incident-investigator/internal/investigations"
)

const (
	maxTitleLength            = 200
	maxSummaryLength          = 2000
	maxPrimarySignalLength    = 120
	maxResolutionReasonLength = 1000
)

var uuidPattern = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[1-5][a-fA-F0-9]{3}-[89abAB][a-fA-F0-9]{3}-[a-fA-F0-9]{12}$")

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

func IsValidationError(err error) bool {
	var target ValidationError
	return errors.As(err, &target)
}

type InvestigationRepository interface {
	Create(ctx context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error)
	GetByID(ctx context.Context, id string) (domaininvestigations.Investigation, error)
	List(ctx context.Context, filter domaininvestigations.Filter) ([]domaininvestigations.Investigation, error)
	Update(ctx context.Context, investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error)
}

type EventRepository interface {
	GetByID(ctx context.Context, id string) (domainevents.Event, error)
	List(ctx context.Context, filter domainevents.EventFilter) ([]domainevents.Event, error)
}

type Context = analysis.Context

type Service interface {
	Create(ctx context.Context, input CreateInput) (domaininvestigations.Investigation, error)
	Get(ctx context.Context, id string) (domaininvestigations.Investigation, error)
	List(ctx context.Context, filter domaininvestigations.Filter) ([]domaininvestigations.Investigation, error)
	Update(ctx context.Context, id string, input UpdateInput) (domaininvestigations.Investigation, error)
	BuildContext(ctx context.Context, id string) (Context, error)
	ListEvents(ctx context.Context, investigationID string, filter domainevents.EventFilter) ([]domainevents.Event, domaininvestigations.Investigation, error)
}

type service struct {
	investigations InvestigationRepository
	events         EventRepository
}

type CreateInput struct {
	Title            string
	Status           domaininvestigations.Status
	Trigger          domaininvestigations.Trigger
	Service          string
	Environment      string
	StartedAt        time.Time
	EndedAt          *time.Time
	TimeWindowFrom   time.Time
	TimeWindowTo     time.Time
	TriggerEventID   *string
	CorrelationID    *string
	DeploymentID     *string
	Severity         *domainevents.Severity
	Summary          *string
	PrimarySignal    *string
	ResolutionReason *string
}

type UpdateInput struct {
	Title               *string
	Status              *domaininvestigations.Status
	Trigger             *domaininvestigations.Trigger
	Service             *string
	Environment         *string
	StartedAt           *time.Time
	EndedAt             *time.Time
	EndedAtSet          bool
	TimeWindowFrom      *time.Time
	TimeWindowTo        *time.Time
	TriggerEventID      *string
	TriggerEventIDSet   bool
	CorrelationID       *string
	CorrelationIDSet    bool
	DeploymentID        *string
	DeploymentIDSet     bool
	Severity            *domainevents.Severity
	SeveritySet         bool
	Summary             *string
	SummarySet          bool
	PrimarySignal       *string
	PrimarySignalSet    bool
	ResolutionReason    *string
	ResolutionReasonSet bool
}

func NewService(investigationRepo InvestigationRepository, eventRepo EventRepository) Service {
	return &service{investigations: investigationRepo, events: eventRepo}
}

func (s *service) Create(ctx context.Context, input CreateInput) (domaininvestigations.Investigation, error) {
	validatedInput, err := NormalizeCreateInput(input)
	if err != nil {
		return domaininvestigations.Investigation{}, err
	}
	return s.investigations.Create(ctx, validatedInput.toInvestigation())
}

func (s *service) Get(ctx context.Context, id string) (domaininvestigations.Investigation, error) {
	return s.investigations.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context, filter domaininvestigations.Filter) ([]domaininvestigations.Investigation, error) {
	return s.investigations.List(ctx, filter)
}

func (s *service) Update(ctx context.Context, id string, input UpdateInput) (domaininvestigations.Investigation, error) {
	current, err := s.investigations.GetByID(ctx, id)
	if err != nil {
		return domaininvestigations.Investigation{}, err
	}

	if input.Title != nil {
		current.Title = *input.Title
	}
	if input.Status != nil {
		current.Status = *input.Status
	}
	if input.Trigger != nil {
		current.Trigger = *input.Trigger
	}
	if input.Service != nil {
		current.Service = *input.Service
	}
	if input.Environment != nil {
		current.Environment = *input.Environment
	}
	if input.StartedAt != nil {
		current.StartedAt = *input.StartedAt
	}
	if input.EndedAtSet {
		current.EndedAt = input.EndedAt
	}
	if input.TimeWindowFrom != nil {
		current.TimeWindowFrom = *input.TimeWindowFrom
	}
	if input.TimeWindowTo != nil {
		current.TimeWindowTo = *input.TimeWindowTo
	}
	if input.TriggerEventIDSet {
		current.TriggerEventID = input.TriggerEventID
	}
	if input.CorrelationIDSet {
		current.CorrelationID = input.CorrelationID
	}
	if input.DeploymentIDSet {
		current.DeploymentID = input.DeploymentID
	}
	if input.SeveritySet {
		current.Severity = input.Severity
	}
	if input.SummarySet {
		current.Summary = input.Summary
	}
	if input.PrimarySignalSet {
		current.PrimarySignal = input.PrimarySignal
	}
	if input.ResolutionReasonSet {
		current.ResolutionReason = input.ResolutionReason
	}

	validated, err := ValidateInvestigation(current)
	if err != nil {
		return domaininvestigations.Investigation{}, err
	}

	return s.investigations.Update(ctx, validated)
}

func (s *service) ListEvents(ctx context.Context, investigationID string, filter domainevents.EventFilter) ([]domainevents.Event, domaininvestigations.Investigation, error) {
	investigation, err := s.investigations.GetByID(ctx, investigationID)
	if err != nil {
		return nil, domaininvestigations.Investigation{}, err
	}

	filter.Service = &investigation.Service
	filter.Environment = &investigation.Environment
	filter.From = &investigation.TimeWindowFrom
	filter.To = &investigation.TimeWindowTo
	if investigation.Severity != nil {
		filter.Severity = investigation.Severity
	}
	if investigation.CorrelationID != nil {
		filter.CorrelationID = investigation.CorrelationID
	}
	if investigation.DeploymentID != nil {
		filter.DeploymentID = investigation.DeploymentID
	}

	proof, err := s.events.List(ctx, filter)
	if err != nil {
		return nil, domaininvestigations.Investigation{}, err
	}

	return proof, investigation, nil
}

func (s *service) BuildContext(ctx context.Context, investigationID string) (Context, error) {
	proof, investigation, err := s.ListEvents(ctx, investigationID, domainevents.EventFilter{})
	if err != nil {
		return Context{}, err
	}

	var triggerEvent *domainevents.Event
	if investigation.TriggerEventID != nil {
		event, err := s.events.GetByID(ctx, *investigation.TriggerEventID)
		if err != nil {
			return Context{}, fmt.Errorf("get trigger event: %w", err)
		}
		triggerEvent = &event
	}

	return analysis.BuildContext(investigation, triggerEvent, proof), nil
}

func (i CreateInput) toInvestigation() domaininvestigations.Investigation {
	return domaininvestigations.Investigation{
		Title:            i.Title,
		Status:           i.Status,
		Trigger:          i.Trigger,
		Service:          i.Service,
		Environment:      i.Environment,
		StartedAt:        i.StartedAt,
		EndedAt:          i.EndedAt,
		TimeWindowFrom:   i.TimeWindowFrom,
		TimeWindowTo:     i.TimeWindowTo,
		TriggerEventID:   i.TriggerEventID,
		CorrelationID:    i.CorrelationID,
		DeploymentID:     i.DeploymentID,
		Severity:         i.Severity,
		Summary:          i.Summary,
		PrimarySignal:    i.PrimarySignal,
		ResolutionReason: i.ResolutionReason,
	}
}

func NormalizeCreateInput(input CreateInput) (CreateInput, error) {
	validated, err := ValidateInvestigation(input.toInvestigation())
	if err != nil {
		return CreateInput{}, err
	}

	return CreateInput{
		Title:            validated.Title,
		Status:           validated.Status,
		Trigger:          validated.Trigger,
		Service:          validated.Service,
		Environment:      validated.Environment,
		StartedAt:        validated.StartedAt,
		EndedAt:          validated.EndedAt,
		TimeWindowFrom:   validated.TimeWindowFrom,
		TimeWindowTo:     validated.TimeWindowTo,
		TriggerEventID:   validated.TriggerEventID,
		CorrelationID:    validated.CorrelationID,
		DeploymentID:     validated.DeploymentID,
		Severity:         validated.Severity,
		Summary:          validated.Summary,
		PrimarySignal:    validated.PrimarySignal,
		ResolutionReason: validated.ResolutionReason,
	}, nil
}

func ValidateInvestigation(investigation domaininvestigations.Investigation) (domaininvestigations.Investigation, error) {
	title := strings.TrimSpace(investigation.Title)
	if title == "" {
		return domaininvestigations.Investigation{}, ValidationError{Message: "title is required"}
	}
	if len(title) > maxTitleLength {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("title must be less than or equal to %d characters", maxTitleLength)}
	}
	if !domaininvestigations.ValidStatus(investigation.Status) {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("status must be one of: %s", joinValues(domaininvestigations.AllowedStatuses()))}
	}
	if !domaininvestigations.ValidTrigger(investigation.Trigger) {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("trigger must be one of: %s", joinValues(domaininvestigations.AllowedTriggers()))}
	}

	service := strings.TrimSpace(investigation.Service)
	if service == "" {
		return domaininvestigations.Investigation{}, ValidationError{Message: "service is required"}
	}
	environment := strings.TrimSpace(investigation.Environment)
	if environment == "" {
		return domaininvestigations.Investigation{}, ValidationError{Message: "environment is required"}
	}
	if !domainevents.ValidEnvironment(environment) {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("environment must be one of: %s", strings.Join(domainevents.AllowedEnvironments(), ", "))}
	}
	if investigation.StartedAt.IsZero() {
		return domaininvestigations.Investigation{}, ValidationError{Message: "started_at is required"}
	}
	if investigation.TimeWindowFrom.IsZero() {
		return domaininvestigations.Investigation{}, ValidationError{Message: "time_window_from is required"}
	}
	if investigation.TimeWindowTo.IsZero() {
		return domaininvestigations.Investigation{}, ValidationError{Message: "time_window_to is required"}
	}
	if investigation.TimeWindowFrom.After(investigation.TimeWindowTo) {
		return domaininvestigations.Investigation{}, ValidationError{Message: "time_window_from must be before or equal to time_window_to"}
	}
	if investigation.EndedAt != nil && investigation.EndedAt.Before(investigation.StartedAt) {
		return domaininvestigations.Investigation{}, ValidationError{Message: "ended_at must be after or equal to started_at"}
	}
	if investigation.TriggerEventID != nil && !uuidPattern.MatchString(*investigation.TriggerEventID) {
		return domaininvestigations.Investigation{}, ValidationError{Message: "trigger_event_id must be a UUID"}
	}
	if investigation.CorrelationID != nil && !uuidPattern.MatchString(*investigation.CorrelationID) {
		return domaininvestigations.Investigation{}, ValidationError{Message: "correlation_id must be a UUID"}
	}
	if investigation.Severity != nil && !domainevents.ValidSeverity(*investigation.Severity) {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("severity must be one of: %s", joinValues(domainevents.AllowedSeverities()))}
	}
	if investigation.Summary != nil && len(strings.TrimSpace(*investigation.Summary)) > maxSummaryLength {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("summary must be less than or equal to %d characters", maxSummaryLength)}
	}
	if investigation.PrimarySignal != nil && len(strings.TrimSpace(*investigation.PrimarySignal)) > maxPrimarySignalLength {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("primary_signal must be less than or equal to %d characters", maxPrimarySignalLength)}
	}
	if investigation.ResolutionReason != nil && len(strings.TrimSpace(*investigation.ResolutionReason)) > maxResolutionReasonLength {
		return domaininvestigations.Investigation{}, ValidationError{Message: fmt.Sprintf("resolution_reason must be less than or equal to %d characters", maxResolutionReasonLength)}
	}

	investigation.Title = title
	investigation.Service = service
	investigation.Environment = environment
	if investigation.Summary != nil {
		value := strings.TrimSpace(*investigation.Summary)
		investigation.Summary = &value
	}
	if investigation.PrimarySignal != nil {
		value := strings.TrimSpace(*investigation.PrimarySignal)
		investigation.PrimarySignal = &value
	}
	if investigation.ResolutionReason != nil {
		value := strings.TrimSpace(*investigation.ResolutionReason)
		investigation.ResolutionReason = &value
	}

	return investigation, nil
}

func joinValues[T ~string](values []T) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, string(value))
	}
	return strings.Join(parts, ", ")
}
