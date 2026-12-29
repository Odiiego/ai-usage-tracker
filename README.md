# AI Usage Tracker

Registra eventos de consumo de ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) e mostra o consumo de cada pessoa desenvolvedora.

[![CI](https://github.com/Odiiego/ai-usage-tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/Odiiego/ai-usage-tracker/actions/workflows/ci.yml)

![Consumo do dev-demo em dezembro de 2026: custo total, total de eventos, última atividade, gráfico do ano e uso por ferramenta](docs/images/tela.png)

- **API em Go** com `net/http`, **DynamoDB** no LocalStack e **tela em Angular**. Tudo sobe com `docker compose up`.
- **Nenhum evento é contado duas vezes**, mesmo com envios simultâneos: o repetido responde 409.
- **Soma exata de custos**, em micro-dólares inteiros.
- **Testes do unitário ao navegador**, repetidos no CI com o ambiente completo no ar.
- **Diferenciais do case:** 409, paginação, logs em JSON, graceful shutdown, imagem multi-stage, CI, OpenAPI, Makefile e testes de integração.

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

O script envia 92 eventos válidos e 3 inválidos, que respondem 400:

- `dev-123`, `dev-456` e `dev-789`: 17 eventos das 3 ferramentas, de outubro a dezembro de 2026.
- `dev-demo`: 75 eventos ao longo de 2026, para mostrar o gráfico e o "Carregar mais".

Rodar o seed de novo não duplica nada: os eventos repetidos respondem 409.

Com `make` instalado, há atalhos: `make up`, `make seed`, `make logs`, `make down` e `make docs` (Swagger UI em http://localhost:8081).

## Veja funcionando em 2 minutos

Com o ambiente no ar e o seed executado, consulte `dev-123` em dezembro de 2026 na [tela](http://localhost:4200): são **4 eventos e US$ 91,31**.

**1. Envie um evento válido.** Responde `201`. Consulte de novo: agora são **5 eventos e US$ 119,44**.

```bash
curl -i -X POST http://localhost:8080/events -d '{"event_id":"9b2d7c1e-4f3a-4b8e-9c6d-1a2b3c4d5e6f","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
```

**2. Repita o mesmo comando.** Responde `409`, e o total na tela não muda.

**3. Envie um evento inválido.** Responde `400` com todos os erros de uma vez:

```bash
curl -i -X POST http://localhost:8080/events -d '{"event_id":"4d1f6a2b-8c3e-4f5a-9b7d-2e1c0a9f8b7d","developer_id":"dev-123","tool":"cursor","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
```

```json
{
  "errors": [
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    {
      "field": "quantity",
      "message": "deve ser um número entre 0,000001 e 1 trilhão"
    }
  ]
}
```

## Como testar

```bash
# Backend (Go 1.27)
cd api && go test ./...

# Frontend (Node 24.15+ ou 26)
cd frontend && npm ci && npm test -- --watch=false
```

| Comando                 | O que verifica                                                                                              |
| ----------------------- | ----------------------------------------------------------------------------------------------------------- |
| `make check`            | formatação, `go vet`, testes unitários e build (rode `npm ci` em `frontend/` antes)                         |
| `make test-integration` | repositório contra o DynamoDB do LocalStack                                                                 |
| `make e2e`              | fluxo completo no navegador, com o ambiente no ar (antes, `npx playwright install chromium` em `frontend/`) |
| `make check-openapi`    | contrato em `docs/openapi.yaml`                                                                             |

O CI (GitHub Actions) roda tudo isso a cada push na `main` e em pull requests.

### O que os testes garantem

| Garantia                                                     | Onde é testada                                                                                             |
| ------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------- |
| Dez envios simultâneos do mesmo evento gravam um só          | [integração](api/internal/repository/events_integration_test.go), no DynamoDB do LocalStack                |
| Um evento de 31/12 às 22h em Brasília conta em janeiro (UTC) | [integração](api/internal/repository/events_integration_test.go)                                           |
| Um evento enviado pela API aparece na tela                   | [navegador](frontend/e2e/usage.spec.ts)                                                                    |
| Uma falha no gráfico não esconde o resumo nem a lista        | [unitário](frontend/src/app/app.spec.ts) e [navegador](frontend/e2e/usage.spec.ts)                         |
| O log de um 400 diz quais campos foram recusados             | [unitário](api/internal/handler/logging_test.go)                                                           |
| "Carregar mais" traz o restante, sem repetir                 | [integração](api/internal/repository/events_integration_test.go) e [navegador](frontend/e2e/usage.spec.ts) |
| Um valor absurdo responde 400, nunca 500                     | [unitário](api/internal/service/validation_test.go) e [ponta a ponta](frontend/e2e/usage.spec.ts)          |
| Desligar a API não interrompe uma requisição em andamento    | [unitário](api/internal/server/server_test.go)                                                             |

## Arquitetura

```mermaid
flowchart LR
    pessoa([Navegador]) -->|":4200"| nginx["nginx<br/>serve a tela Angular"]
    cliente([curl / seed.sh]) -->|":8080"| handler
    nginx -->|"/api"| handler
    subgraph api["API Go"]
        handler["handler<br/>HTTP"] --> service["service<br/>regras"]
        service --> repository["repository<br/>chaves e consultas"]
    end
    repository --> dynamo[("DynamoDB<br/>LocalStack :4566")]
```

```
api/internal/       handler (HTTP), service (regras), repository (DynamoDB)
api/cmd/api/        monta as dependências e sobe o servidor
frontend/src/app/   app.ts (estados da tela) e usage/ (service e componentes)
frontend/e2e/       testes no navegador (Playwright)
infra/localstack/   criação da tabela
scripts/seed.sh     dados de demonstração
docs/openapi.yaml   contrato da API
```

O `service` acessa o banco por uma interface, o que permite testar sem o DynamoDB.

## API

| Método e rota                                | Respostas          |
| -------------------------------------------- | ------------------ |
| `POST /events`                               | 201, 400, 409, 500 |
| `GET /developers/{id}/events?limit=20`       | 200, 400, 404, 500 |
| `GET /developers/{id}/summary?month=2026-12` | 200, 400, 404, 500 |
| `GET /developers/{id}/activity?year=2026`    | 200, 400, 404, 500 |
| `GET /health`                                | 200, 503           |

O contrato completo está em [docs/openapi.yaml](docs/openapi.yaml).

Exemplos de consulta (Bash):

```bash
curl -i "http://localhost:8080/developers/dev-123/events?limit=2"

curl -i "http://localhost:8080/developers/dev-123/summary?month=2026-12"

curl -i "http://localhost:8080/developers/dev-demo/activity?year=2026"

curl -i http://localhost:8080/health
```

Quando há mais eventos, a listagem devolve `next_token`. Para a página seguinte, envie-o em `?next_token=`.

## Modelagem do DynamoDB

Uma tabela (`usage_events`), sem índices secundários, com dois tipos de item:

| Item   | `PK`                 | `SK`                          | Para que serve                                                                           |
| ------ | -------------------- | ----------------------------- | ---------------------------------------------------------------------------------------- |
| Evento | `DEV#<developer_id>` | `TS#<data em UTC>#<event_id>` | a `PK` agrupa por pessoa; a `SK` ordena por data, e o id evita colisão no mesmo instante |
| Trava  | `EVENT#<event_id>`   | `EVENT#<event_id>`            | garante que cada `event_id` seja gravado uma única vez                                   |

| Consulta                              | Operação                                                                        |
| ------------------------------------- | ------------------------------------------------------------------------------- |
| Gravar evento                         | `TransactWriteItems`: trava com `attribute_not_exists(PK)` e evento             |
| Listar do mais recente ao mais antigo | `Query` na `PK` com `ScanIndexForward=false`, `Limit` e `ExclusiveStartKey`     |
| Eventos de um mês ou de um ano        | `Query` com `begins_with(SK, "TS#2026-12")` ou `"TS#2026"`, em todas as páginas |

**Por que a trava?** A chave do evento contém a pessoa e a data. O mesmo `event_id` enviado com outra data teria outra chave e seria contado duas vezes. Na transação, ou os dois itens são gravados ou nenhum é. O custo é uma escrita a mais por evento.

```mermaid
sequenceDiagram
    participant C as Cliente
    participant A as API
    participant D as DynamoDB
    C->>A: POST /events
    A->>A: valida todos os campos
    alt evento inválido
        A-->>C: 400 com todos os erros
    else evento válido
        A->>D: transação: trava + evento
        alt event_id novo
            D-->>A: grava os dois itens
            A-->>C: 201 Created
        else event_id já registrado
            D-->>A: cancela, nada é gravado
            A-->>C: 409 Conflict
        end
    end
```

**Alternativa descartada:** usar o `event_id` como chave da tabela, com um índice secundário por pessoa e data. A gravação dispensaria a transação, mas o índice é atualizado depois da tabela, e um evento recém-gravado poderia demorar a aparecer. Preferi pagar mais na escrita e ler direto da tabela.

A data é gravada em UTC com largura fixa, para que a ordem do texto seja a ordem do tempo.

## Decisões

- **`net/http` sem framework:** são poucas rotas, e o roteador padrão já aceita método e parâmetro.
- **Dinheiro em micro-dólares (`int64`):** a soma é exata. O valor é arredondado para 6 casas na entrada.
- **Meses em UTC:** um evento às 22h de 30/11 em Brasília pertence a dezembro.
- **404:** somente quando a pessoa não tem nenhum evento. Um mês sem consumo devolve 200 com zeros.
- **`limit` fora de 1 a 100:** 400, em vez de ajustar em silêncio.
- **`cost_usd` ausente é erro;** zero é válido.
- **Limites além do enunciado:** `quantity` de 0,000001 a 1 trilhão, `cost_usd` até 1 bilhão e `timestamp` a partir de 2020. Sem limites, valores extremos falhariam na gravação ou distorceriam os cálculos.
- **`developer_id`:** até 128 caracteres, com letras sem acento, números, `.`, `-`, `_` e `@`. Outros caracteres poderiam mudar no caminho: uma barra, por exemplo, é decodificada pelo nginx e a consulta daria 404.
- **Paginação:** o `next_token` é a `SK` do último item em base64. A pessoa vem sempre da URL, então um token não dá acesso aos eventos de outra.
- **Gráfico de atividade (além do enunciado):** mostra o consumo por dia no ano. Reaproveita a consulta por período, sem mudar as chaves.
- **Falha no gráfico não derruba a tela:** o resumo e a lista, pedidos no enunciado, continuam visíveis.
- **Log do 400 com campo e motivo:** fica na mesma linha da requisição, sem copiar o valor recusado.
- **Frontend e API:** proxy em `/api` (nginx no Docker, `proxy.conf.json` no desenvolvimento), sem necessidade de CORS.
- **Sem filtro nem ordenação na lista:** ordenar só a página já carregada mostraria um resultado errado.
- **Imagem da API em duas etapas (distroless, sem root):** caiu de 457 MB para 13,4 MB.
- **LocalStack 4.14.0:** as versões mais novas exigem token de autenticação.
- **Configuração:** `PORT`, `DYNAMODB_ENDPOINT` e `TABLE_NAME`.

## Limitações conhecidas

- O resumo e o gráfico leem todos os eventos do período a cada consulta. Com muito volume, ficariam lentos.
- A tela espera resumo, lista e gráfico terminarem para mostrar os três: um gráfico lento atrasa o resto.
- Os dados não persistem entre reinicializações (a persistência do LocalStack é paga). Rode o seed novamente.
- Não há autenticação: quem acessa a API consulta qualquer developer.
- A lista de eventos da tela mostra os mais recentes de todos os meses; o mês filtra apenas o resumo.

## Próximos passos

1. Autenticação, para cada pessoa ver apenas o próprio consumo.
2. Totais por mês atualizados na gravação, para o resumo não reler todos os eventos.
3. Um identificador por requisição no log, para ligar a resposta ao registro.
4. Mostrar cada parte da tela assim que ela chegar.

## Como usei IA

Usei o Claude em todo o projeto. Primeiro discutimos a arquitetura, estabelecemos parâmetros e definimos a prioridade das entregas. A partir daí, implementamos camada por camada, e eu validei cada etapa e verifiquei o resultado dos testes antes de seguir. As regras que os agentes seguem estão em [AGENTS.md](AGENTS.md).

**Verificação:** as principais regras têm teste automático, do unitário ao navegador, e o CI repete todos. Também pedi revisões a outro agente.

**O que passou pela primeira versão e foi corrigido depois:**

| Problema                                            | Como apareceu                                  | O que aprendi                                             |
| --------------------------------------------------- | ---------------------------------------------- | --------------------------------------------------------- |
| Valor gigante respondia 500                         | revisão com outro agente, reproduzido com curl | testar os limites, não só o caso normal                   |
| Envios simultâneos do mesmo evento colidiam         | revisão com outro agente e teste de integração | concorrência pede um teste próprio                        |
| Data extrema quebrava a listagem                    | revisão com outro agente                       | todo campo precisa de mínimo e máximo                     |
| `developer_id` com barra não era encontrado na tela | revisão com outro agente                       | testar passando pelo proxy, não só direto na API          |
| O seed funcionava no Windows e falhava no CI        | CI                                             | rodar localmente o mesmo comando do CI                    |
| Campos sobrepostos no celular                       | captura de tela                                | olhar a tela, não só os testes                            |
| README descrevia uma versão antiga                  | revisão                                        | a regra para o agente precisa dizer "mudou X, atualize Y" |
