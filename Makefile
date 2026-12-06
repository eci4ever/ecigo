.PHONY: db migrate api web check
db:
	docker compose up -d --wait
migrate:
	docker compose exec -T postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB" -v ON_ERROR_STOP=1' < apps/api/migrations/001_init.sql
api:
	@set -a; . ./.env; set +a; cd apps/api; DATABASE_URL="postgres://$$POSTGRES_USER:$$POSTGRES_PASSWORD@127.0.0.1:$$POSTGRES_PORT/$$POSTGRES_DB?sslmode=disable" go run ./cmd/server
web:
	cd apps/web && npm run dev
check:
	cd apps/api && go test ./... && go vet ./...
	cd apps/web && npm run build
	cd apps/web && npx vitest run
