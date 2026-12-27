.PHONY: up down logs seed check check-api check-web

up: ## sobe todo o ambiente
	docker compose up -d --build

down: ## derruba o ambiente
	docker compose down

logs: ## acompanha os logs da API
	docker compose logs -f api

seed: ## envia os dados de demonstração
	./scripts/seed.sh

check: check-api check-web ## tudo o que precisa passar antes de um commit

check-api:
	cd api && test -z "$$(gofmt -l .)"
	cd api && go vet ./...
	cd api && go test ./...

check-web:
	cd frontend && npm test -- --watch=false
	cd frontend && npm run build
