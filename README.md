# Ecigo — TVET Training Management System

## Local PostgreSQL

Requires Docker with Docker Compose. Copy `.env.example` to `.env`, then run:

```sh
docker compose up -d --wait
```

Connection settings for the Go API running on the host:

- Host: `127.0.0.1`
- Port: `5432` (configurable through `POSTGRES_PORT`)
- Database/user: `ecigo`
- Password: configured in `.env`
- SSL mode: `disable` for local development

When the API runs in the same Compose network, use `postgres:5432` instead.

```sh
docker compose ps
docker compose exec postgres psql -U ecigo -d ecigo
docker compose down
```

Data persists in a named Docker volume after `docker compose down`. Avoid
`docker compose down -v` unless you intend to permanently delete local data.
Changing initialization credentials in `.env` does not change an existing database;
use SQL to rotate credentials on an initialized volume.

The supplied credentials are for local development only. The port is bound to
localhost. Database migrations for auth, organizations, and students will be
managed by the Go application tooling.
