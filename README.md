# Incident Investigator

`incident-investigator` is a Go service intended to become an AI-powered incident investigation agent for pipelines, deployments, and runtime failures.

The target product is an agent that correlates deployment, test, and runtime evidence into a probable root-cause timeline during incidents.

Today, the repository is at the data-ingestion foundation stage:

- A PostgreSQL-backed `events` table exists for storing normalized incident evidence.
- The codebase defines an event model for deployments, tests, app logs, infrastructure signals, alerts, pod restarts, and builds.
- A Postgres repository supports event creation, lookup by ID, and event listing.
- The API entrypoint currently validates database connectivity and starts the service process, but it does not expose investigation endpoints yet.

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
- [migrations/001_create_events_table.sql](/home/berk/may-softworks/incident-investigator/migrations/001_create_events_table.sql): schema for the `events` table and indexes.
- [compose.yaml](/home/berk/may-softworks/incident-investigator/compose.yaml): local PostgreSQL service.
- [Makefile](/home/berk/may-softworks/incident-investigator/Makefile): local development, migration, and test commands.

## Event Model

Each stored event captures the common fields needed to reconstruct an incident timeline:

- `timestamp`: when the event happened
- `source`: where the evidence came from
- `service`: affected service or component
- `environment`: target environment such as development or production
- `severity`: `debug`, `info`, `warn`, `error`, `fatal`
- `type`: `app_log`, `deployment`, `test`, `infra`, `alert`, `pod_restart`, `build`, `unknown`
- `message`: human-readable evidence summary
- `correlation_id`: optional UUID for cross-system linkage
- `deployment_id`: optional deployment identifier
- `parent_event_id`: optional event relationship for causal chains
- `metadata`: flexible JSON payload for tool-specific details

This schema is a good base for incident analysis because it lets future agent logic correlate CI/CD, deploy, alerting, and runtime evidence using a single timeline-oriented record format.

## What Exists vs. What Is Planned

### Implemented

- Postgres connection management with defaults for pool sizing and timeouts
- SQL migration for the core `events` table
- Repository methods:
  - `Create`
  - `GetByID`
  - `List`
- Unit tests for database configuration
- Smoke tests for live Postgres connectivity and repository behavior
- Local developer workflow through `make`

### Not Implemented Yet

- HTTP routes and handlers
- Event ingestion API
- Incident objects or investigation sessions
- Correlation engine across deployment, test, and runtime evidence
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

Runs the Go API locally. At the moment this only verifies database connectivity and logs startup messages.

```bash
make test
```

Runs the Go test suite.

```bash
make test-db
```

Starts PostgreSQL, applies migrations, and runs live database smoke tests.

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

At the moment, the repository `List` method only applies `LIMIT` and `OFFSET`. The richer filter fields already exist in the Go model but are not yet translated into SQL conditions.

## Testing

The current test surface includes:

- fast unit tests for Postgres config behavior
- opt-in smoke tests for live Postgres connectivity
- opt-in smoke tests for event repository create/read/list flows

Verified in the current repository state:

```bash
go test ./...
```

## Suggested Next Milestones

To move this project from storage foundation to a real incident-investigation agent, the next concrete steps are:

1. Add HTTP endpoints to ingest and query normalized events.
2. Implement SQL filtering in `EventFilter` for service, environment, severity, type, and time windows.
3. Introduce an `incident` or `investigation` domain model that groups relevant events.
4. Build timeline correlation logic around `deployment_id`, `correlation_id`, and temporal proximity.
5. Add analysis modules that generate probable root-cause hypotheses from the evidence graph.
6. Integrate an LLM only after the evidence pipeline and deterministic correlation layer are reliable.

## Status Summary

This repository is currently the persistence layer and local runtime scaffold for an incident investigation system. It already models the right kinds of evidence for deployment and runtime analysis, but it is not yet an AI agent and does not yet perform root-cause investigation automatically.
