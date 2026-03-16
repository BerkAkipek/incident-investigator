# Incident Investigator

`incident-investigator` is a Go service intended to become an AI-powered incident investigation agent for pipelines, deployments, and runtime failures.

The target product is an agent that correlates deployment, test, and runtime evidence into a probable root-cause timeline during incidents.

Today, the repository is at the data-ingestion foundation stage:

- A PostgreSQL-backed `events` table exists for storing normalized incident evidence.
- A PostgreSQL-backed `investigations` table exists for storing incident investigation scope and lifecycle state.
- The codebase defines locked vocabularies for event severities, event types, and investigation triggers.
- Postgres repositories support event and investigation creation, lookup by ID, listing, and investigation updates.
- The API entrypoint starts an HTTP server that exposes event and investigation endpoints.
- The adviser layer can call Gemini when `GEMINI_API_KEY` is configured.

## Current Architecture

### Runtime

- Language: Go `1.25.5`
- Database: PostgreSQL `16` via Docker Compose
- Driver/pool: `pgx/v5`
- Environment loading: `.env` via `godotenv`

### Code Layout

- [cmd/api/main.go](/home/berk/may-softworks/incident-investigator/cmd/api/main.go): application entrypoint; loads `.env`, requires `DATABASE_URL`, opens the Postgres pool.
- [internal/database/postgres.go](/home/berk/may-softworks/incident-investigator/internal/database/postgres.go): connection pool configuration and initialization.
- [internal/events/model.go](/home/berk/may-softworks/incident-investigator/internal/events/model.go): normalized event types, severities, and query filter structure.
- [internal/events/repository.go](/home/berk/may-softworks/incident-investigator/internal/events/repository.go): Postgres persistence for events.
- [internal/investigations/model.go](/home/berk/may-softworks/incident-investigator/internal/investigations/model.go): investigation domain model, statuses, and trigger vocabulary.
- [internal/investigations/repository.go](/home/berk/may-softworks/incident-investigator/internal/investigations/repository.go): Postgres persistence for investigations.
- [internal/http/router.go](/home/berk/may-softworks/incident-investigator/internal/http/router.go): HTTP API routes, request validation, and JSON response contracts.
- [migrations/001_create_events_table.sql](/home/berk/may-softworks/incident-investigator/migrations/001_create_events_table.sql): schema for the `events` table and indexes.
- [migrations/002_create_investigations_table.sql](/home/berk/may-softworks/incident-investigator/migrations/002_create_investigations_table.sql): schema for the `investigations` table and indexes.
- [compose.yaml](/home/berk/may-softworks/incident-investigator/compose.yaml): local PostgreSQL service.
- [Makefile](/home/berk/may-softworks/incident-investigator/Makefile): local development, migration, and test commands.

## Locked Vocabulary

The following vocabularies are treated as canonical for the current product direction and should be kept consistent across:

- Go enums and validation
- SQL check constraints
- API request validation
- documentation and ingestion normalization

### Event Severity

- `debug`
- `info`
- `warn`
- `error`
- `fatal`

Severity is one-dimensional and represents operational intensity only.

### Event Type

- `app_log`
- `alert`
- `metric`
- `deployment`
- `build`
- `test`
- `infra`
- `pod_restart`
- `anomaly`
- `change`
- `unknown`

Event type represents the category of evidence, not the impact level.

### Investigation Trigger

- `anomaly`
- `alert`
- `deployment`
- `test`
- `metric`
- `manual`
- `change`
- `infra`
- `unknown`

Investigation trigger describes what opened the investigation, not every signal found inside it.

## Event Model

Each stored event captures the common fields needed to reconstruct an incident timeline:

- `timestamp`: when the event happened
- `source`: where the evidence came from
- `service`: affected service or component
- `environment`: target environment such as development or production
- `severity`: `debug`, `info`, `warn`, `error`, `fatal`
- `type`: `app_log`, `alert`, `metric`, `deployment`, `build`, `test`, `infra`, `pod_restart`, `anomaly`, `change`, `unknown`
- `message`: human-readable evidence summary
- `correlation_id`: optional UUID for cross-system linkage
- `deployment_id`: optional deployment identifier
- `parent_event_id`: optional event relationship for causal chains
- `metadata`: flexible JSON payload for tool-specific details

This schema is a good base for incident analysis because it lets future agent logic correlate CI/CD, deploy, alerting, and runtime evidence using a single timeline-oriented record format.

## Investigation Model

Each investigation captures the first-class case that scopes and organizes relevant proof:

- `title`: human-readable incident label
- `status`: investigation lifecycle state
- `trigger`: what opened the investigation
- `service`: affected service or component
- `environment`: target environment
- `started_at`: when impact is believed to begin
- `ended_at`: optional end of impact
- `time_window_from`: lower bound for scoped event retrieval
- `time_window_to`: upper bound for scoped event retrieval
- `trigger_event_id`: optional anchor event
- `correlation_id`: optional cross-system grouping key
- `deployment_id`: optional deploy linkage
- `severity`: optional investigation-level severity summary
- `summary`: optional analyst or system summary
- `primary_signal`: optional short label for the strongest observed signal
- `resolution_reason`: optional closure reason

Investigations do not duplicate raw proof. Instead, they define scope over the `events` table.

## What Exists vs. What Is Planned

### Implemented

- Postgres connection management with defaults for pool sizing and timeouts
- SQL migrations for the core `events` and `investigations` tables
- Repository methods:
  - events: `Create`, `GetByID`, `List`
  - investigations: `Create`, `GetByID`, `List`, `Update`
- HTTP API endpoints:
  - `POST /events`
  - `GET /events`
  - `GET /events/{id}`
  - `POST /investigations`
  - `GET /investigations`
  - `GET /investigations/{id}`
  - `PATCH /investigations/{id}`
  - `GET /investigations/{id}/events`
- Unit tests for database configuration
- Unit tests for event and investigation query building and HTTP handlers
- Smoke tests for live Postgres connectivity, repositories, and HTTP flows
- Local developer workflow through `make`

### Not Implemented Yet

- Application service layer above repositories
- Correlation engine across deployment, test, and runtime evidence
- Timeline builder for investigation context
- Deterministic investigation summary generation
- Root-cause ranking or timeline generation
- LLM integration
- Authentication, authorization, and multi-tenant concerns

## Local Development

### Prerequisites

- Go `1.25.5`
- Docker and Docker Compose

### Environment

Create a `.env` file with at least:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/incident_investigator?sslmode=disable
GEMINI_API_KEY=your-gemini-api-key
# Optional:
# GEMINI_MODEL=gemini-2.5-flash
# GEMINI_BASE_URL=https://generativelanguage.googleapis.com
```

### Common Commands

```bash
make dev
```

Starts PostgreSQL, waits for readiness, runs migrations, and starts the API process.

```bash
make db-up
```

Starts PostgreSQL and applies migrations without launching the API.

```bash
make run
```

Runs the Go API locally on `:8080` by default.

When `GEMINI_API_KEY` is set, the API also enables:

```bash
POST /investigations/{id}/advice
```

Request body:

```json
{
  "user_message": "What should I inspect first?",
  "recent_messages": []
}
```

The route builds the investigation analysis context, sends the adviser prompt to Gemini, validates the model output, and falls back to deterministic adviser logic if Gemini fails or returns invalid JSON.

```bash
make test
```

Runs the Go test suite.

```bash
make test-db
```

Starts PostgreSQL, applies all migrations, and runs live database and HTTP smoke tests.

```bash
make test-ai-smoke
```

Starts PostgreSQL, applies all migrations, and runs the live Gemini-backed advice smoke test. This requires `GEMINI_API_KEY` in `.env`. The test is opt-in and only runs when `GEMINI_SMOKE_TEST=1`.

## Database Schema Notes

The `events` table includes indexes for the access patterns an incident investigation workflow is likely to need:

- timeline queries by `timestamp`
- service-scoped lookups
- environment-scoped lookups
- severity and type filtering
- correlation by `correlation_id`
- deployment tracing by `deployment_id`
- parent-child event traversal
- JSONB metadata search through a GIN index

The `investigations` table includes indexes for:

- service/environment case lookup
- status-oriented case browsing
- trigger event lookup
- correlation and deployment lookup
- time-window-oriented analysis

The repository layer already translates filter objects into SQL conditions for both events and investigations.

## Testing

The current test surface includes:

- fast unit tests for Postgres config behavior
- fast unit tests for event query building
- fast unit tests for investigation query building
- fast unit tests for HTTP handlers and validation
- opt-in smoke tests for live Postgres connectivity
- opt-in smoke tests for event repository create/read/list flows
- opt-in smoke tests for investigation repository create/read/list/update flows
- opt-in smoke tests for end-to-end HTTP API flows

Verified in the current repository state:

```bash
go test ./...
```

## Suggested Next Milestones

To move this project from storage foundation to a real incident-investigation agent, the next concrete steps are:

1. Add an application service layer above repositories for investigation orchestration.
2. Build timeline correlation logic around `deployment_id`, `correlation_id`, and temporal proximity.
3. Generate deterministic investigation summaries and signals before any LLM usage.
4. Add analysis modules that generate probable root-cause hypotheses from the evidence graph.
5. Integrate an LLM only after the evidence pipeline and deterministic correlation layer are reliable.

## Status Summary

This repository is currently the persistence layer plus API surface for an incident investigation system. It can ingest and query normalized evidence, create and manage investigation records, and retrieve scoped proof for an investigation, but it is not yet an AI agent and does not yet perform root-cause investigation automatically.
