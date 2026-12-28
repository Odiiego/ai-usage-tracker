# Guia para agentes de IA

Instruções para quem (pessoa ou agente) for alterar este projeto.

## O que é

API em Go que registra eventos de consumo de ferramentas de IA no DynamoDB (LocalStack) e uma tela em Angular que consulta o consumo por developer.

## Comandos

| Comando | Faz |
|---|---|
| `make up` | sobe todo o ambiente |
| `make seed` | envia os dados de demonstração |
| `make check` | formatação, vet, testes e build (backend e frontend) |
| `make test-integration` | testa o repositório contra o LocalStack |
| `make e2e` | testes de ponta a ponta (ambiente no ar) |
| `make check-openapi` | valida `docs/openapi.yaml` |

Antes do primeiro `make check`, rode `npm ci` em `frontend/`.

## Arquitetura

- `api/internal/handler`: somente HTTP (ler, validar parâmetros, responder).
- `api/internal/service`: regras de negócio. Acessa o banco por interface.
- `api/internal/repository`: somente DynamoDB. As chaves ficam aqui.
- `frontend/src/app/app.ts`: busca os dados e controla o estado da tela.
- `frontend/src/app/usage`: service, tipos e componentes de exibição.

## Regras do domínio

- `tool` é `devin`, `copilot` ou `bedrock`.
- Dinheiro é `int64` em micro-dólares. Só vira decimal na resposta.
- Datas são gravadas e agrupadas em UTC.
- Toda entrada tem limite (`developer_id`, `quantity`, `cost_usd`, `timestamp`): valor que o banco recusaria é 400, nunca 500.
- A validação devolve todos os erros, não apenas o primeiro.
- Chaves: `PK = DEV#<id>`, `SK = TS#<data>#<event_id>`; trava `PK = SK = EVENT#<id>`.
- `event_id` repetido responde 409 e não grava nada.

## Convenções

- Commits pequenos, em português, no padrão Conventional Commits.
- Mudança de comportamento vem com teste.
- Testes do backend não dependem do DynamoDB (use um banco falso).
- Evite dependências novas sem justificativa.

## Antes de concluir uma tarefa

1. `make check` passa.
2. Se a mudança envolve a API, o banco ou o Compose: `make up && make seed` funciona.
3. Mudou um endpoint? `docs/openapi.yaml` acompanha.
4. O README continua correto.
