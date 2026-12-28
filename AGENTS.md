# Guia para agentes de IA

Instruções para quem (pessoa ou agente) for alterar este projeto.

## O que é

API em Go que registra eventos de consumo de ferramentas de IA no DynamoDB (LocalStack) e uma tela em Angular que consulta o consumo por developer.

Versões: Go 1.27, Node 24.15+ ou 26, Angular 22. Siga o estilo do código existente: `net/http` sem framework; componentes com `signal`, `input()`, `@if` e `@for`.

## Comandos

| Comando | Faz |
|---|---|
| `make up` | sobe todo o ambiente |
| `make seed` | envia os dados de demonstração |
| `make check` | formatação, vet, testes e build (backend e frontend) |
| `make test-integration` | testa o repositório contra o LocalStack |
| `make e2e` | testes de ponta a ponta (ambiente no ar) |
| `make check-openapi` | valida `docs/openapi.yaml` |
| `make hooks` | liga o hook que roda `make check` antes de cada push |

Antes do primeiro `make check`, rode `npm ci` em `frontend/`.
Um teste só: `cd api && go test ./internal/service -run TestValidateFields`.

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
- Todo campo de entrada tem limites e teste dos limites: entrada ruim é 400, nunca 500.
- O `POST` devolve todos os erros de validação, não apenas o primeiro.
- Chaves: `PK = DEV#<id>`, `SK = TS#<data>#<event_id>`; trava `PK = SK = EVENT#<id>`.
- `event_id` repetido responde 409 e não grava nada.

## Como trabalhar

- Commits pequenos, em português, no padrão Conventional Commits.
- Mudança de comportamento vem com teste. Em bug, escreva primeiro o teste que falha.
- `handler` e `service`: teste com banco falso. `repository`: teste de integração.
- Pergunte antes de adicionar dependência, mudar as chaves do DynamoDB, quebrar o contrato da API ou enfraquecer um teste.
- Nunca grave credencial real. `test` só serve para o LocalStack.

## Nova ferramenta: arquivos que mudam juntos

`domain/event.go`, `service/validation.go`, `service/summary.go`, `docs/openapi.yaml`, `usage/usage.models.ts` e `usage/tool-table.ts`.

## Antes de concluir

| Mudou | Faça |
|---|---|
| qualquer coisa | `make check` |
| `repository` | `make test-integration` |
| endpoint, campo ou status | atualize `docs/openapi.yaml` e a seção "API" do README; rode `make check-openapi` |
| chaves ou gravação | atualize a modelagem no README |
| tela, seed ou Compose | `make up`, `make seed` e `make e2e` |
| item de "Limitações" ou "Próximos passos" | remova-o do README |

No resumo final, diga o que rodou, o que falhou e o que não foi testado.

## Erros que já cometemos

| Erro | O que protege hoje |
|---|---|
| Nome de variável de ambiente digitado errado | o CI sobe o ambiente e roda o seed e o e2e |
| Fim de linha do Windows quebrando o `gofmt` | `.gitattributes` e `gofmt` no `make check` |
| Valor gigante respondendo 500 | limites na validação, com teste |
| Envios simultâneos do mesmo evento | nova tentativa da transação, com teste de integração |
| Data extrema quebrando a listagem | data mínima, com teste |
| ID com barra sumindo atrás do nginx | caracteres permitidos, com teste |
| Seed rodando no Windows e falhando no CI | `#!` no script; o CI roda `make seed` |
| Frontend fora do padrão sem ninguém notar | Prettier no `make check` |
| README desatualizado | tabela "Antes de concluir" (conferência manual) |
