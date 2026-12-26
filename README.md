# AI Usage Tracker

Sistema de monitoramento do consumo de ferramentas de inteligência artificial para desenvolvimento, utilizando Go, Angular e DynamoDB.

Aplicação desenvolvida como parte de um case técnico para a vaga de Analista de Engenharia de TI Júnior.

O projeto permite registrar eventos de utilização de ferramentas de IA, consultar o histórico de consumo por desenvolvedor e visualizar resumos mensais de utilização e custos.

## Tecnologias utilizadas

- Go 1.27.5
- Angular 21
- TypeScript
- Node.js 24
- AWS DynamoDB
- LocalStack 4.14.0
- Docker e Docker Compose
- Nginx
- GitHub Actions

## Arquitetura

```mermaid
flowchart LR
    Browser[Navegador]
    Frontend[Angular + Nginx]
    Client[Cliente HTTP]
    Seed[Seed de dados]
    API[API Go]

    subgraph LocalStack
        Events[(consumption_events)]
        EventIDs[(event_ids)]
    end

    Browser --> Frontend
    Frontend -->|Consultas HTTP| API
    Client -->|POST /events| API
    Seed -->|POST /events| API
    API --> Events
    API --> EventIDs
```

A API foi organizada em camadas:

- **Handler:** recebe requisições HTTP e trata as respostas.
- **Service:** concentra validações e regras de negócio.
- **Repository:** realiza operações no DynamoDB.
- **Model:** representa as estruturas de dados da aplicação.
- **Middleware:** registra informações das requisições HTTP.

## Estrutura do projeto

    /
    ├── .github/
    │   └── workflows/
    │       └── ci.yml
    ├── api/
    │   ├── cmd/api/
    │   ├── internal/
    │   │   ├── handler/
    │   │   ├── middleware/
    │   │   ├── model/
    │   │   ├── repository/
    │   │   └── service/
    │   └── Dockerfile
    ├── frontend/
    │   ├── src/
    │   ├── nginx.conf
    │   └── Dockerfile
    ├── infra/
    │   └── localstack/
    │       └── init-aws.sh
    ├── scripts/
    │   ├── seed.sh
    │   └── Dockerfile
    ├── docker-compose.yml
    └── README.md

## Como executar

### Pré-requisitos

- Docker
- Docker Compose
- Git

Não é necessário possuir uma conta AWS ou instalar Go,
Node.js e Angular localmente para executar a aplicação.

Clone o repositório:

```bash
git clone https://github.com/tulioperdigao/case-ai-usage-tracker.git
cd case-ai-usage-tracker
```

Suba o ambiente:

```bash
docker compose up -d --build
```

O Docker Compose realiza automaticamente:

1. Inicialização do LocalStack.
2. Criação das tabelas DynamoDB.
3. Inicialização da API Go.
4. Execução do seed de dados.
5. Inicialização do frontend.

Não são necessárias etapas manuais adicionais para
popular a base de demonstração.

### Serviços

| Serviço | Endereço |
|---|---|
| Frontend | http://localhost:4200 |
| API | http://localhost:8080 |
| LocalStack | http://localhost:4566 |

Para verificar o estado dos containers:

```bash
docker compose ps -a
```

O container de seed deve apresentar o status `Exited (0)`
após concluir sua execução.

Para encerrar o ambiente:

```bash
docker compose down
```

Os dados do DynamoDB local não são preservados após a
remoção dos containers. Na próxima inicialização, a base
será recriada e populada automaticamente.

## Seed de dados

O seed é executado automaticamente durante a inicialização
do Docker Compose, após a API estar disponível.

O script realiza:

- Cadastro de 15 eventos válidos.
- Distribuição dos registros entre três desenvolvedores.
- Utilização das três ferramentas suportadas.
- Eventos distribuídos entre novembro e dezembro de 2026.
- Teste de três requisições inválidas.
- Teste de uma requisição com identificador duplicado.

### Dados de demonstração

| Desenvolvedor | Meses disponíveis |
|---|---|
| dev-123 | Novembro e dezembro de 2026 |
| dev-456 | Novembro e dezembro de 2026 |
| dev-789 | Novembro e dezembro de 2026 |

Acesse o frontend, informe um dos identificadores e selecione
um dos meses disponíveis para visualizar o consumo.

Caso seja necessário executar novamente o seed:

```bash
docker compose run --rm seed
```

O script utiliza identificadores fixos e trata eventos já
cadastrados, permitindo sua reexecução sem gerar registros
duplicados.

Para visualizar os logs do seed:

```bash
docker compose logs seed
```

## API

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /events | Registra evento de consumo |
| GET | /developers/{developer_id}/events | Lista eventos recentes |
| GET | /developers/{developer_id}/summary | Consulta resumo mensal |
| GET | /health | Verifica a disponibilidade da API e do DynamoDB |

### Registrar evento

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_id": "11111111-1111-4111-8111-111111111111",
    "developer_id": "dev-demo",
    "tool": "devin",
    "quantity": 12.5,
    "cost_usd": 28.13,
    "timestamp": "2026-12-15T10:30:00Z"
  }'
```

#### Regras de validação

| Campo | Regra |
|---|---|
| event_id | UUID válido |
| developer_id | Não pode ser vazio |
| tool | devin, copilot ou bedrock |
| quantity | Maior que zero |
| cost_usd | Maior ou igual a zero |
| timestamp | Formato RFC3339 e não pode estar no futuro |

#### Respostas

| Status | Descrição |
|---|---|
| 201 Created | Evento persistido com sucesso |
| 400 Bad Request | Requisição inválida |
| 409 Conflict | Evento já registrado |
| 500 Internal Server Error | Falha interna de persistência |

Exemplo de resposta para uma falha de validação:

```json
{
  "errors": [
    {
      "field": "event_id",
      "message": "deve ser um UUID válido"
    }
  ]
}
```

Exemplo de resposta para um evento duplicado:

```json
{
  "error": "Evento já registrado"
}
```

### Listar eventos

```bash
curl "http://localhost:8080/developers/dev-123/events?limit=20"
```

Os eventos são retornados do mais recente ao mais antigo.

O limite padrão é 20, sendo permitido consultar entre
1 e 100 eventos.

Um limite inválido retorna HTTP 400. Desenvolvedores
sem registros recebem HTTP 404.

### Consultar resumo mensal

```bash
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
```

Exemplo de resposta utilizando os dados do seed:

```json
{
  "developer_id": "dev-123",
  "month": "2026-12",
  "total_cost_usd": 22.5,
  "total_events": 3,
  "by_tool": {
    "devin": {
      "quantity": 8,
      "cost_usd": 18,
      "events": 1
    },
    "copilot": {
      "quantity": 50,
      "cost_usd": 2,
      "events": 1
    },
    "bedrock": {
      "quantity": 15000,
      "cost_usd": 2.5,
      "events": 1
    }
  },
  "last_activity": "2026-12-20T14:00:00.000000000Z"
}
```

Quando o mês não é informado, utiliza-se o mês atual em UTC.

Um desenvolvedor que possui registros em outros meses,
mas não no mês consultado, recebe um resumo com valores
zerados.

Desenvolvedores sem registros recebem HTTP 404.
Parâmetros de mês inválidos retornam HTTP 400.

### Health check

```bash
curl http://localhost:8080/health
```

Resposta esperada:

```json
{
  "status": "ok"
}
```

O health check verifica o acesso às duas tabelas do
DynamoDB. Caso alguma esteja indisponível, a API retorna
HTTP 503.

## Modelagem do DynamoDB

### Tabela consumption_events

| Chave | Atributo | Tipo |
|---|---|---|
| Partition Key | developer_id | String |
| Sort Key | event_key | String |

A sort key é composta pelo timestamp normalizado em UTC
concatenado ao identificador do evento:

    2026-12-15T10:30:00.000000000Z#event_id

A partition key permite agrupar os registros de um
mesmo desenvolvedor.

A sort key permite ordenar cronologicamente os eventos
e diferenciar registros que possuem o mesmo timestamp,
mas identificadores distintos.

As consultas utilizam a operação Query do DynamoDB,
evitando a necessidade de percorrer toda a tabela.

Para o resumo mensal, é utilizada uma condição de prefixo
no formato YYYY-MM sobre a sort key. A paginação interna
do DynamoDB é percorrida para obter os eventos do período.

### Tabela event_ids

| Chave | Atributo | Tipo |
|---|---|---|
| Partition Key | event_id | String |

Essa tabela é responsável pelo controle de unicidade
global dos identificadores dos eventos.

A modelagem permite preservar os padrões de acesso da
tabela de consumo sem depender exclusivamente da chave
composta para impedir duplicidades.

## Decisões técnicas

### Separação de responsabilidades

A divisão entre Handler, Service e Repository permite
organizar o código e testar regras de negócio sem
dependência direta do banco de dados.

### Controle de duplicidade e idempotência

A persistência utiliza a operação TransactWriteItems
do DynamoDB para registrar o identificador e o evento
de consumo em uma única transação.

A escrita condicional impede o cadastro de um identificador
já existente, inclusive em requisições concorrentes.

Caso o event_id já esteja registrado, a transação é
cancelada e a API retorna HTTP 409 Conflict.

Essa estratégia evita que o mesmo evento seja contabilizado
mais de uma vez, mesmo quando uma nova requisição utiliza
outro timestamp ou identificador de desenvolvedor.

### Quantidades por ferramenta

As ferramentas possuem unidades de consumo diferentes:

| Ferramenta | Unidade |
|---|---|
| Devin | ACUs |
| GitHub Copilot | Requisições |
| Amazon Bedrock | Tokens |

Por esse motivo, as quantidades são agregadas por ferramenta,
enquanto o custo total é calculado em dólares.

### Comunicação entre frontend e backend

Durante o desenvolvimento, foi utilizado o proxy do Angular.

No ambiente conteinerizado, o Nginx serve a aplicação
compilada e encaminha as requisições para a API Go.

Essa abordagem permite utilizar URLs relativas no frontend
e evita a necessidade de configurar CORS para o ambiente
local.

### Docker multi-stage

Os Dockerfiles do backend e do frontend separam as etapas
de compilação e testes do ambiente final de execução,
evitando incluir dependências de desenvolvimento nos
containers finais.

### Ordem de inicialização

A inicialização dos serviços é controlada pelo Docker
Compose através de health checks e condições de
dependência.

O seed aguarda a disponibilidade da API, enquanto o
frontend aguarda a conclusão bem-sucedida do seed.

## Configuração da API

| Variável | Finalidade |
|---|---|
| PORT | Porta da API |
| DYNAMODB_ENDPOINT | Endereço do DynamoDB |
| DYNAMODB_TABLE | Nome da tabela de eventos |
| DYNAMODB_EVENT_IDS_TABLE | Nome da tabela de identificadores |
| AWS_REGION | Região AWS |

Os valores necessários para execução local estão
configurados no docker-compose.yml.

## Integração contínua

O projeto utiliza GitHub Actions para validar automaticamente
alterações enviadas ao repositório através de pushes e
pull requests.

A pipeline é composta por três jobs:

- **Backend:** execução dos testes unitários e compilação da API.
- **Frontend:** execução dos testes unitários e build da aplicação.
- **Integration:** inicialização completa do ambiente pelo Docker
  Compose e validação da comunicação entre os componentes.

Os jobs de backend e frontend são executados em paralelo.

O job de integração aguarda o sucesso dos dois anteriores,
verifica a disponibilidade da API e valida os valores
retornados pelo resumo mensal através do Nginx.

Em caso de falha, os logs dos containers são disponibilizados
para auxiliar na investigação.

Ao final da execução, o ambiente de integração é removido,
independentemente do resultado dos testes.

## Testes

### Backend

```bash
cd api
go test ./... -v
```

Os testes contemplam validações de eventos e regras de
agregação do resumo mensal.

### Frontend

```bash
cd frontend
npm ci
npm test -- --watch=false
```

Os testes contemplam a comunicação HTTP com a API e
a renderização inicial dos componentes.

Os comandos acima pressupõem Go e Node.js instalados
localmente para desenvolvimento.

Os testes também são executados durante o build das
imagens Docker do backend e do frontend.

Para executar novamente o build e os testes sem depender
do cache, a partir da raiz do projeto:

```bash
docker compose build --no-cache api frontend
```

O seed também verifica a integração entre a API e o
DynamoDB, validando requisições válidas, inválidas e
duplicadas.

## Limitações e melhorias futuras

- Implementação de autenticação e autorização.
- Paginação por cursor na listagem de eventos.
- Utilização de representação decimal para valores monetários,
  evitando limitações de precisão do float64.
- Persistência dos dados do LocalStack após a remoção dos containers.
- Ampliação da cobertura de testes de integração e de ponta a ponta.
- Avaliação de estratégias de pré-agregação para períodos com
  grande volume de eventos.

Esses pontos foram mantidos fora do escopo inicial para
priorizar os requisitos obrigatórios do desafio.

## Uso de inteligência artificial

O ChatGPT foi utilizado como ferramenta de apoio ao desenvolvimento,
principalmente por se tratar do meu primeiro contato com Go.

Seu uso contribuiu para acelerar o aprendizado da linguagem,
auxiliar na implementação de funcionalidades, esclarecer dúvidas
técnicas, elaborar testes e investigar problemas de configuração.

Durante o desenvolvimento, busquei compreender as soluções
propostas, avaliando sua aplicação no contexto do desafio e
realizando testes e validações para garantir o funcionamento
da aplicação.