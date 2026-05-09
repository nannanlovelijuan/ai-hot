.PHONY: dev-infra stop-infra migrate go-build flutter-analyze lint-api

dev-infra:
	docker compose up -d mysql redis asynqmon

stop-infra:
	docker compose down

migrate:
	docker compose exec mysql mysql -u root -paihot aihot < scripts/init.sql

go-build:
	cd backend && go build ./...

flutter-analyze:
	cd frontend && flutter analyze

lint-api:
	redocly lint openapi/openapi.yaml
