package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	appadviser "github.com/BerkAkipek/incident-investigator/internal/app/adviser"
	appevents "github.com/BerkAkipek/incident-investigator/internal/app/events"
	appinvestigations "github.com/BerkAkipek/incident-investigator/internal/app/investigations"
	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/BerkAkipek/incident-investigator/internal/investigations"
	"github.com/jackc/pgx/v5"
)

type eventService interface {
	Create(ctx context.Context, event events.Event) (events.Event, error)
	GetByID(ctx context.Context, id string) (events.Event, error)
	List(ctx context.Context, filter events.EventFilter) ([]events.Event, error)
}

type investigationService interface {
	Create(ctx context.Context, input appinvestigations.CreateInput) (investigations.Investigation, error)
	Get(ctx context.Context, id string) (investigations.Investigation, error)
	List(ctx context.Context, filter investigations.Filter) ([]investigations.Investigation, error)
	Update(ctx context.Context, id string, input appinvestigations.UpdateInput) (investigations.Investigation, error)
	BuildContext(ctx context.Context, id string) (appinvestigations.Context, error)
	ListEvents(ctx context.Context, investigationID string, filter events.EventFilter) ([]events.Event, investigations.Investigation, error)
}

type adviserService interface {
	Respond(ctx context.Context, request appadviser.ChatRequest) (appadviser.ChatResponse, error)
}

type router struct {
	events         eventService
	investigations investigationService
	adviser        adviserService
	mux            *http.ServeMux
}

var uuidPattern = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[1-5][a-fA-F0-9]{3}-[89abAB][a-fA-F0-9]{3}-[a-fA-F0-9]{12}$")

const (
	maxListLimit               = 100
	maxInvestigationSummaryLen = 2000
)

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type eventResponse struct {
	Data events.Event `json:"data"`
}

type eventsResponse struct {
	Data       []events.Event    `json:"data"`
	Pagination paginationDetails `json:"pagination"`
}

type investigationResponse struct {
	Data investigations.Investigation `json:"data"`
}

type investigationsResponse struct {
	Data       []investigations.Investigation `json:"data"`
	Pagination paginationDetails              `json:"pagination"`
}

type adviceRequest struct {
	UserMessage    string                   `json:"user_message"`
	RecentMessages []appadviser.ChatMessage `json:"recent_messages"`
}

type adviceResponse struct {
	Data appadviser.ChatResponse `json:"data"`
}

type paginationDetails struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Count  int `json:"count"`
}

type createEventRequest struct {
	Timestamp     time.Time              `json:"timestamp"`
	Source        string                 `json:"source"`
	Service       string                 `json:"service"`
	Environment   string                 `json:"environment"`
	Severity      events.Severity        `json:"severity"`
	Type          events.EventType       `json:"type"`
	Message       string                 `json:"message"`
	CorrelationID *string                `json:"correlation_id,omitempty"`
	DeploymentID  *string                `json:"deployment_id,omitempty"`
	ParentEventID *string                `json:"parent_event_id,omitempty"`
	Metadata      map[string]interface{} `json:"metadata"`
}

type createInvestigationRequest struct {
	Title            string                 `json:"title"`
	Status           investigations.Status  `json:"status"`
	Trigger          investigations.Trigger `json:"trigger"`
	Service          string                 `json:"service"`
	Environment      string                 `json:"environment"`
	StartedAt        time.Time              `json:"started_at"`
	EndedAt          *time.Time             `json:"ended_at,omitempty"`
	TimeWindowFrom   time.Time              `json:"time_window_from"`
	TimeWindowTo     time.Time              `json:"time_window_to"`
	TriggerEventID   *string                `json:"trigger_event_id,omitempty"`
	CorrelationID    *string                `json:"correlation_id,omitempty"`
	DeploymentID     *string                `json:"deployment_id,omitempty"`
	Severity         *events.Severity       `json:"severity,omitempty"`
	Summary          *string                `json:"summary,omitempty"`
	PrimarySignal    *string                `json:"primary_signal,omitempty"`
	ResolutionReason *string                `json:"resolution_reason,omitempty"`
}

type updateInvestigationRequest struct {
	Title            *string                 `json:"title,omitempty"`
	Status           *investigations.Status  `json:"status,omitempty"`
	Trigger          *investigations.Trigger `json:"trigger,omitempty"`
	Service          *string                 `json:"service,omitempty"`
	Environment      *string                 `json:"environment,omitempty"`
	StartedAt        *time.Time              `json:"started_at,omitempty"`
	EndedAt          optionalTime            `json:"ended_at,omitempty"`
	TimeWindowFrom   *time.Time              `json:"time_window_from,omitempty"`
	TimeWindowTo     *time.Time              `json:"time_window_to,omitempty"`
	TriggerEventID   optionalString          `json:"trigger_event_id,omitempty"`
	CorrelationID    optionalString          `json:"correlation_id,omitempty"`
	DeploymentID     optionalString          `json:"deployment_id,omitempty"`
	Severity         optionalSeverity        `json:"severity,omitempty"`
	Summary          optionalString          `json:"summary,omitempty"`
	PrimarySignal    optionalString          `json:"primary_signal,omitempty"`
	ResolutionReason optionalString          `json:"resolution_reason,omitempty"`
}

type optionalString struct {
	Set   bool
	Value *string
}

func (o *optionalString) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

type optionalTime struct {
	Set   bool
	Value *time.Time
}

func (o *optionalTime) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var value time.Time
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

type optionalSeverity struct {
	Set   bool
	Value *events.Severity
}

func (o *optionalSeverity) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var value events.Severity
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

func NewRouter(eventService eventService, investigationService investigationService, adviserServices ...adviserService) http.Handler {
	var adviser adviserService
	if len(adviserServices) > 0 {
		adviser = adviserServices[0]
	}

	r := &router{
		events:         eventService,
		investigations: investigationService,
		adviser:        adviser,
		mux:            http.NewServeMux(),
	}

	r.mux.HandleFunc("GET /healthz", r.handleHealth)
	r.mux.HandleFunc("GET /events", r.handleListEvents)
	r.mux.HandleFunc("POST /events", r.handleCreateEvent)
	r.mux.HandleFunc("GET /events/", r.handleGetEventByID)
	r.mux.HandleFunc("GET /investigations", r.handleListInvestigations)
	r.mux.HandleFunc("POST /investigations", r.handleCreateInvestigation)
	r.mux.HandleFunc("GET /investigations/", r.handleInvestigationRoutes)
	r.mux.HandleFunc("PATCH /investigations/", r.handleInvestigationRoutes)
	r.mux.HandleFunc("POST /investigations/", r.handleInvestigationRoutes)

	return r.mux
}

func (r *router) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (r *router) handleCreateEvent(w http.ResponseWriter, req *http.Request) {
	var payload createEventRequest
	if err := decodeJSONBody(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	event, err := payload.toEvent()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := r.events.Create(req.Context(), event)
	if err != nil {
		writeInternalError(w)
		return
	}

	writeJSON(w, http.StatusCreated, eventResponse{Data: created})
}

func (r *router) handleGetEventByID(w http.ResponseWriter, req *http.Request) {
	id := strings.TrimPrefix(req.URL.Path, "/events/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, req)
		return
	}
	if !isUUID(id) {
		writeAPIError(w, http.StatusBadRequest, "validation_error", "event id must be a UUID")
		return
	}

	event, err := r.events.GetByID(req.Context(), id)
	if err != nil {
		writeNotFoundOrInternal(w, err, "event")
		return
	}

	writeJSON(w, http.StatusOK, eventResponse{Data: event})
}

func (r *router) handleListEvents(w http.ResponseWriter, req *http.Request) {
	filter, err := parseEventFilter(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := r.events.List(req.Context(), filter)
	if err != nil {
		writeInternalError(w)
		return
	}

	writeJSON(w, http.StatusOK, eventsResponse{
		Data: result,
		Pagination: paginationDetails{
			Limit:  normalizedLimit(filter.Limit),
			Offset: filter.Offset,
			Count:  len(result),
		},
	})
}

func (r *router) handleCreateInvestigation(w http.ResponseWriter, req *http.Request) {
	var payload createInvestigationRequest
	if err := decodeJSONBody(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	investigation, err := payload.toCreateInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := r.investigations.Create(req.Context(), investigation)
	if err != nil {
		writeInternalError(w)
		return
	}

	writeJSON(w, http.StatusCreated, investigationResponse{Data: created})
}

func (r *router) handleListInvestigations(w http.ResponseWriter, req *http.Request) {
	filter, err := parseInvestigationFilter(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := r.investigations.List(req.Context(), filter)
	if err != nil {
		writeInternalError(w)
		return
	}

	writeJSON(w, http.StatusOK, investigationsResponse{
		Data: result,
		Pagination: paginationDetails{
			Limit:  normalizedLimit(filter.Limit),
			Offset: filter.Offset,
			Count:  len(result),
		},
	})
}

func (r *router) handleInvestigationRoutes(w http.ResponseWriter, req *http.Request) {
	path := strings.TrimPrefix(req.URL.Path, "/investigations/")
	if path == "" {
		http.NotFound(w, req)
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, req)
		return
	}

	id := parts[0]
	if !isUUID(id) {
		writeAPIError(w, http.StatusBadRequest, "validation_error", "investigation id must be a UUID")
		return
	}

	if len(parts) == 1 {
		switch req.Method {
		case http.MethodGet:
			r.handleGetInvestigationByID(w, req, id)
		case http.MethodPatch:
			r.handleUpdateInvestigation(w, req, id)
		default:
			http.NotFound(w, req)
		}
		return
	}

	if len(parts) == 2 && parts[1] == "events" && req.Method == http.MethodGet {
		r.handleListInvestigationEvents(w, req, id)
		return
	}
	if len(parts) == 2 && parts[1] == "advice" && req.Method == http.MethodPost {
		r.handleInvestigationAdvice(w, req, id)
		return
	}

	http.NotFound(w, req)
}

func (r *router) handleGetInvestigationByID(w http.ResponseWriter, req *http.Request, id string) {
	investigation, err := r.investigations.Get(req.Context(), id)
	if err != nil {
		writeNotFoundOrInternal(w, err, "investigation")
		return
	}

	writeJSON(w, http.StatusOK, investigationResponse{Data: investigation})
}

func (r *router) handleUpdateInvestigation(w http.ResponseWriter, req *http.Request, id string) {
	var payload updateInvestigationRequest
	if err := decodeJSONBody(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	saved, err := r.investigations.Update(req.Context(), id, payload.toUpdateInput())
	if err != nil {
		if appinvestigations.IsValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeNotFoundOrInternal(w, err, "investigation")
		return
	}

	writeJSON(w, http.StatusOK, investigationResponse{Data: saved})
}

func (r *router) handleListInvestigationEvents(w http.ResponseWriter, req *http.Request, investigationID string) {
	filter, err := parseEventFilter(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, _, err := r.investigations.ListEvents(req.Context(), investigationID, filter)
	if err != nil {
		writeNotFoundOrInternal(w, err, "investigation")
		return
	}

	writeJSON(w, http.StatusOK, eventsResponse{
		Data: result,
		Pagination: paginationDetails{
			Limit:  normalizedLimit(filter.Limit),
			Offset: filter.Offset,
			Count:  len(result),
		},
	})
}

func (r *router) handleInvestigationAdvice(w http.ResponseWriter, req *http.Request, investigationID string) {
	if r.adviser == nil {
		writeAPIError(w, http.StatusNotImplemented, "not_implemented", "adviser service is not configured")
		return
	}

	var payload adviceRequest
	if err := decodeJSONBody(req, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(payload.UserMessage) == "" {
		writeAPIError(w, http.StatusBadRequest, "validation_error", "user_message is required")
		return
	}

	context, err := r.investigations.BuildContext(req.Context(), investigationID)
	if err != nil {
		writeNotFoundOrInternal(w, err, "investigation")
		return
	}

	response, err := r.adviser.Respond(req.Context(), appadviser.ChatRequest{
		InvestigationID: investigationID,
		UserMessage:     payload.UserMessage,
		Context:         context,
		RecentMessages:  payload.RecentMessages,
	})
	if err != nil {
		writeInternalError(w)
		return
	}

	writeJSON(w, http.StatusOK, adviceResponse{Data: response})
}

func parseEventFilter(req *http.Request) (events.EventFilter, error) {
	query := req.URL.Query()
	filter := events.EventFilter{}

	if service := query.Get("service"); service != "" {
		filter.Service = &service
	}
	if environment := query.Get("environment"); environment != "" {
		if !events.ValidEnvironment(environment) {
			return events.EventFilter{}, fmt.Errorf("environment must be one of: %s", strings.Join(events.AllowedEnvironments(), ", "))
		}
		filter.Environment = &environment
	}
	if severity := query.Get("severity"); severity != "" {
		value := events.Severity(severity)
		if !events.ValidSeverity(value) {
			return events.EventFilter{}, fmt.Errorf("severity must be one of: %s", joinValues(events.AllowedSeverities()))
		}
		filter.Severity = &value
	}
	if eventType := query.Get("type"); eventType != "" {
		value := events.EventType(eventType)
		if !events.ValidEventType(value) {
			return events.EventFilter{}, fmt.Errorf("type must be one of: %s", joinValues(events.AllowedEventTypes()))
		}
		filter.Type = &value
	}
	if correlationID := query.Get("correlation_id"); correlationID != "" {
		if !isUUID(correlationID) {
			return events.EventFilter{}, fmt.Errorf("correlation_id must be a UUID")
		}
		filter.CorrelationID = &correlationID
	}
	if deploymentID := query.Get("deployment_id"); deploymentID != "" {
		filter.DeploymentID = &deploymentID
	}

	from, to, err := parseTimeRange(query.Get("from"), query.Get("to"), query.Get("start_time"), query.Get("end_time"))
	if err != nil {
		return events.EventFilter{}, err
	}
	filter.From = from
	filter.To = to

	limit, offset, err := parsePagination(query.Get("limit"), query.Get("offset"))
	if err != nil {
		return events.EventFilter{}, err
	}
	filter.Limit = limit
	filter.Offset = offset

	return filter, nil
}

func parseInvestigationFilter(req *http.Request) (investigations.Filter, error) {
	query := req.URL.Query()
	filter := investigations.Filter{}

	if service := query.Get("service"); service != "" {
		filter.Service = &service
	}
	if environment := query.Get("environment"); environment != "" {
		if !events.ValidEnvironment(environment) {
			return investigations.Filter{}, fmt.Errorf("environment must be one of: %s", strings.Join(events.AllowedEnvironments(), ", "))
		}
		filter.Environment = &environment
	}
	if status := query.Get("status"); status != "" {
		value := investigations.Status(status)
		if !investigations.ValidStatus(value) {
			return investigations.Filter{}, fmt.Errorf("status must be one of: %s", joinValues(investigations.AllowedStatuses()))
		}
		filter.Status = &value
	}
	if trigger := query.Get("trigger"); trigger != "" {
		value := investigations.Trigger(trigger)
		if !investigations.ValidTrigger(value) {
			return investigations.Filter{}, fmt.Errorf("trigger must be one of: %s", joinValues(investigations.AllowedTriggers()))
		}
		filter.Trigger = &value
	}

	from, to, err := parseTimeRange(query.Get("from"), query.Get("to"), query.Get("start_time"), query.Get("end_time"))
	if err != nil {
		return investigations.Filter{}, err
	}
	filter.From = from
	filter.To = to

	limit, offset, err := parsePagination(query.Get("limit"), query.Get("offset"))
	if err != nil {
		return investigations.Filter{}, err
	}
	filter.Limit = limit
	filter.Offset = offset

	return filter, nil
}

func (r createEventRequest) toEvent() (events.Event, error) {
	if r.CorrelationID != nil && !isUUID(*r.CorrelationID) {
		return events.Event{}, fmt.Errorf("correlation_id must be a UUID")
	}
	if r.ParentEventID != nil && !isUUID(*r.ParentEventID) {
		return events.Event{}, fmt.Errorf("parent_event_id must be a UUID")
	}

	return appevents.ValidateEvent(events.Event{
		Timestamp:     r.Timestamp,
		Source:        strings.TrimSpace(r.Source),
		Service:       strings.TrimSpace(r.Service),
		Environment:   strings.TrimSpace(r.Environment),
		Severity:      r.Severity,
		Type:          r.Type,
		Message:       strings.TrimSpace(r.Message),
		CorrelationID: r.CorrelationID,
		DeploymentID:  r.DeploymentID,
		ParentEventID: r.ParentEventID,
		Metadata:      r.Metadata,
	})
}

func (r createInvestigationRequest) toCreateInput() (appinvestigations.CreateInput, error) {
	if r.TriggerEventID != nil && !isUUID(*r.TriggerEventID) {
		return appinvestigations.CreateInput{}, fmt.Errorf("trigger_event_id must be a UUID")
	}
	if r.CorrelationID != nil && !isUUID(*r.CorrelationID) {
		return appinvestigations.CreateInput{}, fmt.Errorf("correlation_id must be a UUID")
	}

	input := appinvestigations.CreateInput{
		Title:            r.Title,
		Status:           r.Status,
		Trigger:          r.Trigger,
		Service:          r.Service,
		Environment:      r.Environment,
		StartedAt:        r.StartedAt,
		EndedAt:          r.EndedAt,
		TimeWindowFrom:   r.TimeWindowFrom,
		TimeWindowTo:     r.TimeWindowTo,
		TriggerEventID:   r.TriggerEventID,
		CorrelationID:    r.CorrelationID,
		DeploymentID:     r.DeploymentID,
		Severity:         r.Severity,
		Summary:          r.Summary,
		PrimarySignal:    r.PrimarySignal,
		ResolutionReason: r.ResolutionReason,
	}

	return appinvestigations.NormalizeCreateInput(input)
}

func (r updateInvestigationRequest) toUpdateInput() appinvestigations.UpdateInput {
	return appinvestigations.UpdateInput{
		Title:               r.Title,
		Status:              r.Status,
		Trigger:             r.Trigger,
		Service:             r.Service,
		Environment:         r.Environment,
		StartedAt:           r.StartedAt,
		EndedAt:             r.EndedAt.Value,
		EndedAtSet:          r.EndedAt.Set,
		TimeWindowFrom:      r.TimeWindowFrom,
		TimeWindowTo:        r.TimeWindowTo,
		TriggerEventID:      r.TriggerEventID.Value,
		TriggerEventIDSet:   r.TriggerEventID.Set,
		CorrelationID:       r.CorrelationID.Value,
		CorrelationIDSet:    r.CorrelationID.Set,
		DeploymentID:        r.DeploymentID.Value,
		DeploymentIDSet:     r.DeploymentID.Set,
		Severity:            r.Severity.Value,
		SeveritySet:         r.Severity.Set,
		Summary:             r.Summary.Value,
		SummarySet:          r.Summary.Set,
		PrimarySignal:       r.PrimarySignal.Value,
		PrimarySignalSet:    r.PrimarySignal.Set,
		ResolutionReason:    r.ResolutionReason.Value,
		ResolutionReasonSet: r.ResolutionReason.Set,
	}
}

func decodeJSONBody(req *http.Request, target interface{}) error {
	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode request body: %w", err)
	}
	if decoder.More() {
		return fmt.Errorf("decode request body: multiple JSON values are not allowed")
	}
	return nil
}

func parseTimeRange(fromValue, toValue, startValue, endValue string) (*time.Time, *time.Time, error) {
	if fromValue == "" {
		fromValue = startValue
	}
	if toValue == "" {
		toValue = endValue
	}

	var from *time.Time
	if fromValue != "" {
		parsed, err := time.Parse(time.RFC3339, fromValue)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid start_time value: %w", err)
		}
		from = &parsed
	}

	var to *time.Time
	if toValue != "" {
		parsed, err := time.Parse(time.RFC3339, toValue)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid end_time value: %w", err)
		}
		to = &parsed
	}

	if from != nil && to != nil && from.After(*to) {
		return nil, nil, fmt.Errorf("start_time must be before or equal to end_time")
	}

	return from, to, nil
}

func parsePagination(limitValue, offsetValue string) (int, int, error) {
	limit := 0
	offset := 0

	if limitValue != "" {
		parsed, err := strconv.Atoi(limitValue)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid limit value: %w", err)
		}
		if parsed <= 0 {
			return 0, 0, fmt.Errorf("limit must be greater than 0")
		}
		if parsed > maxListLimit {
			return 0, 0, fmt.Errorf("limit must be less than or equal to %d", maxListLimit)
		}
		limit = parsed
	}

	if offsetValue != "" {
		parsed, err := strconv.Atoi(offsetValue)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid offset value: %w", err)
		}
		if parsed < 0 {
			return 0, 0, fmt.Errorf("offset must be greater than or equal to 0")
		}
		offset = parsed
	}

	return limit, offset, nil
}

func normalizedLimit(limit int) int {
	if limit <= 0 {
		return maxListLimit
	}
	return limit
}

func isUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

func joinValues[T ~string](values []T) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, string(value))
	}
	return strings.Join(parts, ", ")
}

func writeError(w http.ResponseWriter, status int, message string) {
	code := "request_error"
	if status == http.StatusBadRequest {
		code = "validation_error"
	}
	writeAPIError(w, status, code, message)
}

func writeNotFoundOrInternal(w http.ResponseWriter, err error, resource string) {
	if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "no rows") {
		writeAPIError(w, http.StatusNotFound, "not_found", resource+" not found")
		return
	}
	writeInternalError(w)
}

func writeInternalError(w http.ResponseWriter) {
	writeAPIError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{
		Error: apiError{
			Code:    code,
			Message: message,
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
