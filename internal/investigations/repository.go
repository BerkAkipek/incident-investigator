package investigations

import (
	"context"
	"fmt"
	"strings"

	"github.com/BerkAkipek/incident-investigator/internal/events"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, investigation Investigation) (Investigation, error)
	GetByID(ctx context.Context, id string) (Investigation, error)
	List(ctx context.Context, filter Filter) ([]Investigation, error)
	Update(ctx context.Context, investigation Investigation) (Investigation, error)
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, investigation Investigation) (Investigation, error) {
	query := `
		INSERT INTO investigations (
			title,
			status,
			trigger,
			service,
			environment,
			started_at,
			ended_at,
			time_window_from,
			time_window_to,
			trigger_event_id,
			correlation_id,
			deployment_id,
			severity,
			summary,
			primary_signal,
			resolution_reason
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		investigation.Title,
		investigation.Status,
		investigation.Trigger,
		investigation.Service,
		investigation.Environment,
		investigation.StartedAt,
		investigation.EndedAt,
		investigation.TimeWindowFrom,
		investigation.TimeWindowTo,
		investigation.TriggerEventID,
		investigation.CorrelationID,
		investigation.DeploymentID,
		investigation.Severity,
		investigation.Summary,
		investigation.PrimarySignal,
		investigation.ResolutionReason,
	).Scan(&investigation.ID, &investigation.CreatedAt, &investigation.UpdatedAt)
	if err != nil {
		return Investigation{}, fmt.Errorf("insert investigation: %w", err)
	}

	return investigation, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Investigation, error) {
	query := `
		SELECT
			id,
			title,
			status,
			trigger,
			service,
			environment,
			started_at,
			ended_at,
			time_window_from,
			time_window_to,
			trigger_event_id,
			correlation_id,
			deployment_id,
			severity,
			summary,
			primary_signal,
			resolution_reason,
			created_at,
			updated_at
		FROM investigations
		WHERE id = $1
	`

	investigation, err := scanInvestigation(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return Investigation{}, fmt.Errorf("get investigation by id: %w", err)
	}

	return investigation, nil
}

func (r *PostgresRepository) List(ctx context.Context, filter Filter) ([]Investigation, error) {
	query, args := buildListQuery(filter)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list investigations: %w", err)
	}
	defer rows.Close()

	result := make([]Investigation, 0)
	for rows.Next() {
		investigation, err := scanInvestigation(rows)
		if err != nil {
			return nil, fmt.Errorf("scan investigation: %w", err)
		}
		result = append(result, investigation)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate investigations: %w", err)
	}

	return result, nil
}

func (r *PostgresRepository) Update(ctx context.Context, investigation Investigation) (Investigation, error) {
	query := `
		UPDATE investigations
		SET
			title = $2,
			status = $3,
			trigger = $4,
			service = $5,
			environment = $6,
			started_at = $7,
			ended_at = $8,
			time_window_from = $9,
			time_window_to = $10,
			trigger_event_id = $11,
			correlation_id = $12,
			deployment_id = $13,
			severity = $14,
			summary = $15,
			primary_signal = $16,
			resolution_reason = $17,
			updated_at = NOW()
		WHERE id = $1
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRow(
		ctx,
		query,
		investigation.ID,
		investigation.Title,
		investigation.Status,
		investigation.Trigger,
		investigation.Service,
		investigation.Environment,
		investigation.StartedAt,
		investigation.EndedAt,
		investigation.TimeWindowFrom,
		investigation.TimeWindowTo,
		investigation.TriggerEventID,
		investigation.CorrelationID,
		investigation.DeploymentID,
		investigation.Severity,
		investigation.Summary,
		investigation.PrimarySignal,
		investigation.ResolutionReason,
	).Scan(&investigation.CreatedAt, &investigation.UpdatedAt)
	if err != nil {
		return Investigation{}, fmt.Errorf("update investigation: %w", err)
	}

	return investigation, nil
}

type investigationScanner interface {
	Scan(dest ...interface{}) error
}

func scanInvestigation(scanner investigationScanner) (Investigation, error) {
	var investigation Investigation
	var severity *events.Severity

	err := scanner.Scan(
		&investigation.ID,
		&investigation.Title,
		&investigation.Status,
		&investigation.Trigger,
		&investigation.Service,
		&investigation.Environment,
		&investigation.StartedAt,
		&investigation.EndedAt,
		&investigation.TimeWindowFrom,
		&investigation.TimeWindowTo,
		&investigation.TriggerEventID,
		&investigation.CorrelationID,
		&investigation.DeploymentID,
		&severity,
		&investigation.Summary,
		&investigation.PrimarySignal,
		&investigation.ResolutionReason,
		&investigation.CreatedAt,
		&investigation.UpdatedAt,
	)
	if err != nil {
		return Investigation{}, err
	}

	investigation.Severity = severity

	return investigation, nil
}

func buildListQuery(filter Filter) (string, []interface{}) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}

	var query strings.Builder
	query.WriteString(`
		SELECT
			id,
			title,
			status,
			trigger,
			service,
			environment,
			started_at,
			ended_at,
			time_window_from,
			time_window_to,
			trigger_event_id,
			correlation_id,
			deployment_id,
			severity,
			summary,
			primary_signal,
			resolution_reason,
			created_at,
			updated_at
		FROM investigations
	`)

	args := make([]interface{}, 0, 8)
	conditions := make([]string, 0, 6)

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
	if filter.Status != nil {
		appendCondition("status = $%d", *filter.Status)
	}
	if filter.Trigger != nil {
		appendCondition("trigger = $%d", *filter.Trigger)
	}
	if filter.From != nil {
		appendCondition("started_at >= $%d", *filter.From)
	}
	if filter.To != nil {
		appendCondition("started_at <= $%d", *filter.To)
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

	query.WriteString(fmt.Sprintf("ORDER BY started_at DESC, id DESC\nLIMIT $%d OFFSET $%d\n", limitPlaceholder, offsetPlaceholder))

	return query.String(), args
}
