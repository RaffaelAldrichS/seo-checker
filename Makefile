.PHONY: dev-backend dev-frontend db-up db-down test-backend smoke

dev-backend:
	cd backend && go run cmd/server/main.go

dev-frontend:
	cd frontend && npm run dev

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

test-backend:
	cd backend && go test ./... -v -p 1

smoke:
	bash scripts/smoke-test.sh