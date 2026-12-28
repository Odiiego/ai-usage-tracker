.PHONY: up down logs seed hooks check check-api check-web e2e test-integration docs check-openapi

up: ## sobe todo o ambiente
	docker compose up -d --build

down: ## derruba o ambiente
	docker compose --profile docs down

logs: ## acompanha os logs da API
	docker compose logs -f api

seed: ## envia os dados de demonstração
	sh -c ./scripts/seed.sh

hooks: ## roda o make check antes de cada push
	git config core.hooksPath .githooks

check: check-api check-web ## tudo o que precisa passar antes de um commit

check-api:
	cd api && files="$$(gofmt -l .)"; if [ -n "$$files" ]; then echo "Rode gofmt -w em: $$files"; exit 1; fi
	cd api && go vet ./...
	cd api && go test ./...

check-web:
	cd frontend && npx prettier --check --end-of-line auto "src/**/*.{ts,html,scss}" "e2e/**/*.ts"
	cd frontend && npm test -- --watch=false
	cd frontend && npm run build

e2e: ## testes de ponta a ponta (ambiente precisa estar no ar)
	cd frontend && npx playwright test

test-integration: ## testa o repositorio contra o LocalStack
	docker compose up -d --wait localstack
	cd api && go test -tags=integration -count=1 ./internal/repository

docs: ## abre a documentação da API em http://localhost:8081
	docker compose --profile docs up -d swagger

check-openapi: ## valida o contrato da API
	npx --yes @redocly/cli@2.99.0 lint docs/openapi.yaml
