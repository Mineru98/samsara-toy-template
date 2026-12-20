.PHONY: backend frontend dev test test-backend test-frontend verify-api clean

PORT ?= 8080
DB_PATH ?= ./data/trello.db
SEED_DEMO ?= true
API_URL ?= http://localhost:$(PORT)

backend:
	cd apps/backend && PORT=$(PORT) DB_PATH=$(DB_PATH) SEED_DEMO=$(SEED_DEMO) go run ./cmd/server

frontend:
	cd apps/frontend && npm run dev

dev:
	@echo "Starting backend on $(API_URL) and frontend on http://localhost:5173"
	@trap 'kill 0' INT TERM EXIT; \
	(cd apps/backend && PORT=$(PORT) DB_PATH=$(DB_PATH) SEED_DEMO=$(SEED_DEMO) go run ./cmd/server) & \
	(cd apps/frontend && npm run dev) & \
	wait

test: test-backend test-frontend

test-backend:
	cd apps/backend && go vet ./... && go test -race ./...

test-frontend:
	cd apps/frontend && npm run typecheck && npm test && npm run build

verify-api:
	API_URL=$(API_URL) ./scripts/verify-api.sh

clean:
	rm -rf apps/backend/data apps/frontend/dist
