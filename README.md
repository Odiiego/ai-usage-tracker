# AI Usage Tracker

Registra eventos de consumo de ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) e mostra o consumo de cada pessoa desenvolvedora.

## Como rodar

Pré-requisito: Docker com Docker Compose.

```bash
docker compose up
```

| Serviço               | Endereço              |
| --------------------- | --------------------- |
| Frontend              | http://localhost:4200 |
| API                   | http://localhost:8080 |
| LocalStack (DynamoDB) | http://localhost:4566 |

A tabela é criada automaticamente. Para popular com dados de demonstração (Bash e curl; no Windows, use o Git Bash):

```bash
./scripts/seed.sh
```

O script envia 17 eventos válidos (3 developers, 3 ferramentas, outubro a dezembro de 2026) e 3 inválidos.

## Como testar

```bash
# Backend (Go 1.27)
cd api && go test ./...

# Frontend (Node 24.15+ ou 26)
cd frontend && npm ci && npm test -- --watch=false
```

## Arquitetura

```
Navegador -> nginx (Angular) --/api--> API Go -> DynamoDB (LocalStack)
```

```
api/
  cmd/api/            monta as dependências e sobe o servidor
  internal/config/    variáveis de ambiente
  internal/domain/    o evento de consumo
  internal/handler/   HTTP: leitura, status, resposta e log
  internal/service/   validação e cálculo do resumo
  internal/repository/ acesso ao DynamoDB
frontend/src/app/
  app.ts              busca os dados e controla os estados da tela
  usage/              service, tipos e componentes de exibição
infra/localstack/     criação da tabela
scripts/seed.sh       dados de demonstração
```

O `service` acessa o banco por uma interface, o que permite testar sem o DynamoDB.

## API

| Método e rota                                | Respostas          |
| -------------------------------------------- | ------------------ |
| `POST /events`                               | 201, 400, 500      |
| `GET /developers/{id}/events?limit=20`       | 200, 400, 404, 500 |
| `GET /developers/{id}/summary?month=2026-12` | 200, 400, 404, 500 |
| `GET /health`                                | 200, 503           |

Exemplos (Bash):

```bash
curl -i -X POST http://localhost:8080/events -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'

curl -i "http://localhost:8080/developers/dev-123/events?limit=2"

curl -i "http://localhost:8080/developers/dev-123/summary?month=2026-12"

curl -i http://localhost:8080/health
```

Um evento inválido devolve todos os erros de uma vez:

```json
{
  "errors": [
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity", "message": "deve ser maior que 0" }
  ]
}
```

## Modelagem do DynamoDB

Uma tabela (`usage_events`), sem índices secundários.

| Chave | Formato                       | Motivo                                                |
| ----- | ----------------------------- | ----------------------------------------------------- |
| `PK`  | `DEV#<developer_id>`          | agrupa os eventos de uma pessoa                       |
| `SK`  | `TS#<data em UTC>#<event_id>` | ordena por data; o id evita colisão no mesmo instante |

| Consulta                              | Operação                                                            |
| ------------------------------------- | ------------------------------------------------------------------- |
| Gravar evento                         | `PutItem`                                                           |
| Listar do mais recente ao mais antigo | `Query` na `PK` com `ScanIndexForward=false` e `Limit`              |
| Eventos de um mês                     | `Query` com `begins_with(SK, "TS#2026-12")`, lendo todas as páginas |

A data é gravada em UTC com largura fixa, para que a ordem do texto seja a ordem do tempo.

## Decisões

- **`net/http` sem framework:** são poucas rotas, e o roteador padrão já aceita método e parâmetro.
- **Dinheiro em micro-dólares (`int64`):** a soma é exata. O valor é arredondado para 6 casas na entrada.
- **Meses em UTC:** um evento às 22h de 30/11 em Brasília pertence a dezembro.
- **404:** somente quando a pessoa não tem nenhum evento. Um mês sem consumo devolve 200 com zeros.
- **`limit` fora de 1 a 100:** 400, em vez de ajustar em silêncio.
- **`cost_usd` ausente é erro;** zero é válido. Há um teto de 1 bilhão.
- **Frontend e API:** proxy em `/api` (nginx no Docker, `proxy.conf.json` no desenvolvimento), sem necessidade de CORS.
- **LocalStack 4.14.0:** as versões mais novas exigem token de autenticação.
- **Configuração:** `PORT`, `DYNAMODB_ENDPOINT` e `TABLE_NAME`.

## Limitações conhecidas

- Eventos duplicados não são rejeitados: o mesmo `event_id` com a mesma data sobrescreve o item; com outra data, é contado duas vezes.
- A listagem traz no máximo 100 eventos, sem paginação.
- Os dados não persistem entre reinicializações (a persistência do LocalStack é paga). Rode o seed novamente.
- Não há autenticação: quem acessa a API consulta qualquer developer.
- A lista de eventos da tela mostra os mais recentes de todos os meses; o mês filtra apenas o resumo.

## Próximos passos

Evento duplicado (409), CI, testes de ponta a ponta e de integração, graceful shutdown, imagem menor para a API, paginação, OpenAPI e melhorias de usabilidade na tela (seleção de mês e lista de developers).
