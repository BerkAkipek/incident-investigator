package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, event Event) (Event, error)
	GetByID(ctx context.Context, id string) (Event, error)
	List(ctx context.Context, filter EventFilter) ([]Event, error)
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, event Event) (Event, error) {
	if event.Metadata == nil {
		event.Metadata = map[string]interface{}{}
	}

	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		return Event{}, fmt.Errorf("marshal metadata: %w", err)
	}

	query := `
		INSERT INTO events (
			timestamp,
			source,
			service,
			environment,
			severity,
			type,
			message,
			correlation_id,
			deployment_id,
			parent_event_id,
			metadata
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING id, created_at
	`

	err = r.db.QueryRow(
		ctx,
		query,
		event.Timestamp,
		event.Source,
		event.Service,
		event.Environment,
		event.Severity,
		event.Type,
		event.Message,
		event.CorrelationID,
		event.DeploymentID,
		event.ParentEventID,
		metadataJSON,
	).Scan(&event.ID, &event.CreatedAt)
	if err != nil {
		return Event{}, fmt.Errorf("insert event: %w", err)
	}

	return event, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Event, error) {
	query := `
		SELECT
			id,
			timestamp,
			source,
			service,
			environment,
			severity,
			type,
			message,
			correlation_id,
			deployment_id,
			parent_event_id,
			metadata,
			created_at
		FROM events
		WHERE id = $1
	`

	var event Event
	var metadataBytes []byte

	err := r.db.QueryRow(ctx, query, id).Scan(
		&event.ID,
		&event.Timestamp,
		&event.Source,
		&event.Service,
		&event.Environment,
		&event.Severity,
		&event.Type,
		&event.Message,
		&event.CorrelationID,
		&event.DeploymentID,
		&event.ParentEventID,
		&metadataBytes,
		&event.CreatedAt,
	)
	if err != nil {
		return Event{}, fmt.Errorf("get event by id: %w", err)
	}

	if len(metadataBytes) > 0 {
		if err := json.Unmarshal(metadataBytes, &event.Metadata); err != nil {
			return Event{}, fmt.Errorf("unmarshal metadata: %w", err)
		}
	} else {
		event.Metadata = map[string]interface{}{}
	}

	return event, nil
}

func (r *PostgresRepository) List(ctx context.Context, filter EventFilter) ([]Event, error) {
	query, args := buildListQuery(filter)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	var result []Event

	for rows.Next() {
		var event Event
		var metadataBytes []byte

		err := rows.Scan(
			&event.ID,
			&event.Timestamp,
			&event.Source,
			&event.Service,
			&event.Environment,
			&event.Severity,
			&event.Type,
			&event.Message,
			&event.CorrelationID,
			&event.DeploymentID,
			&event.ParentEventID,
			&metadataBytes,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}

		if len(metadataBytes) > 0 {
			if err := json.Unmarshal(metadataBytes, &event.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal metadata: %w", err)
			}
		} else {
			event.Metadata = map[string]interface{}{}
		}

		result = append(result, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}

	return result, nil
}

func buildListQuery(filter EventFilter) (string, []interface{}) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}

	var query strings.Builder
	query.WriteString(`
		SELECT
			id,
			timestamp,
			source,
			service,
			environment,
			severity,
			type,
			message,
			correlation_id,
			deployment_id,
			parent_event_id,
			metadata,
			created_at
		FROM events
	`)

	args := make([]interface{}, 0, 10)
	conditions := make([]string, 0, 8)

	appendCondition := func(condition string, value interface{}) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	if filter.Service != nil {
		appendCondition("service = $%d", *filter.Service)
	}
	if filter.Environment != nil {
		appendCondition("environment = $%d", *filter.Environment)
	}
	if filter.Severity != nil {
		appendCondition("severity = $%d", *filter.Severity)
	}
	if filter.Type != nil {
		appendCondition("type = $%d", *filter.Type)
	}
	if filter.CorrelationID != nil {
		appendCondition("correlation_id = $%d", *filter.CorrelationID)
	}
	if filter.DeploymentID != nil {
		appendCondition("deployment_id = $%d", *filter.DeploymentID)
	}
	if filter.From != nil {
		appendCondition("timestamp >= $%d", *filter.From)
	}
	if filter.To != nil {
		appendCondition("timestamp <= $%d", *filter.To)
	}

	if len(conditions) > 0 {
		query.WriteString("WHERE ")
		query.WriteString(strings.Join(conditions, " AND "))
		query.WriteString("\n")
	}

	args = append(args, limit)
	limitPlaceholder := len(args)
	args = append(args, filter.Offset)
	offsetPlaceholder := len(args)

	query.WriteString(fmt.Sprintf("ORDER BY timestamp DESC, id DESC\nLIMIT $%d OFFSET $%d\n", limitPlaceholder, offsetPlaceholder))

	return query.String(), args
}
