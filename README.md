# Ecigo — TVET Training Management System

## Development

Stack: Go Fiber v3, PostgreSQL/pgx, React/TypeScript/Vite, file-based TanStack
Router, TanStack Query, and shadcn/ui (Base UI + Tailwind v4).

```sh
# First setup: copy .env.example to .env and set local credentials
make db
make migrate
cd apps/web && npm install
```

Run in two terminals from the repository root:

```sh
make api
make web
```

Open http://localhost:5173. The API listens on http://127.0.0.1:8080 and Vite
proxies `/api` to it. Register an account (minimum 12-character password), create
an organization, then add students. Switch organizations from the sidebar.

Implemented initial workflows:

- Register/login, logout, revoke all sessions; hashed opaque session tokens,
  bcrypt password hashes, seven-day HttpOnly cookies, auth rate limiting.
- Organization creation with owner membership; organization switching;
  member lists; manual invitation tokens bound to recipient email, valid 48 hours.
- Students: create, search, status filter, pagination, edit and archive with audit
  logs. Members read; owners and org admins write. All student access requires
  organization membership, including platform administrators.
- Platform users: list, role/ban API and ban/unban UI. New registrations always
  receive `user`; they cannot select privileged roles.

The first platform administrator must be provisioned explicitly after registration:

```sh
docker compose exec postgres psql -U ecigo -d ecigo
# In psql, replace the example email:
UPDATE users SET role = 'admin' WHERE email = 'your-admin@example.com';
```

This is the first development slice, not full Better Auth feature parity. Email
verification, password recovery/change, email delivery, session management UI,
member role/removal and ownership transfer, organization editing, OpenAPI/client
generation, and sqlc are follow-up work. Current SQL uses parameterized pgx
queries. The initial SQL migration is repeatable for a fresh setup; future schema
changes should use versioned migrations rather than editing this initial file.

For deployment set `COOKIE_SECURE=true`, `APP_ORIGIN` to the exact browser origin,
use HTTPS and a same-origin reverse proxy. `DATABASE_URL` is required when running
the Go binary directly; `make api` derives the local URL from `.env`. The API binds
to loopback for local development. Application authorization is enforced in Go;
database RLS is not configured.

## Verification

```sh
make check
# PostgreSQL integration test (run from apps/api):
TEST_DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:55432/ecigo?sslmode=disable' go test ./... -v
```

The integration test creates temporary records and cleans them up. It verifies
session invalidation, tenant access, duplicate student numbers, member write
denial, invitation replay rejection, admin restrictions and cross-origin rejection.

## Local PostgreSQL

Requires Docker with Docker Compose. Copy `.env.example` to `.env`, then run:

```sh
docker compose up -d --wait
```

Connection settings for the Go API running on the host:

- Host: `127.0.0.1`
- Port: `55432` (configurable through `POSTGRES_PORT`)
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
