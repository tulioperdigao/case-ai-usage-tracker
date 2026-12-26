# case-ai-usage-tracker
Sistema de monitoramento e gestão do consumo de ferramentas de inteligência artificial para desenvolvimento, utilizando Go, Angular e DynamoDB.
# AI Usage Tracker

Aplicação desenvolvida como parte de um case técnico para
a vaga de Analista de Engenharia de TI Júnior.

O projeto tem como objetivo acompanhar o consumo de
ferramentas de inteligência artificial por desenvolvedores,
permitindo registrar eventos de utilização, consultar
o histórico e visualizar um resumo mensal de consumo e custos.

## Tecnologias utilizadas

- Go 1.27.5
- Angular 21
- TypeScript
- Node.js 24
- AWS DynamoDB
- LocalStack
- Docker e Docker Compose
- Nginx

## Arquitetura

```mermaid
flowchart LR
    Client[Cliente / Seed]
    Frontend[Angular + Nginx]
    API[API Go]
    DB[(DynamoDB / LocalStack)]

    Client -->|POST /events| API
    Frontend -->|Consultas HTTP| API
    API --> DB
```

A API foi organizada em camadas:

- **Handler:** recebe requisições HTTP e trata as respostas.
- **Service:** concentra validações e regras de negócio.
- **Repository:** realiza operações no DynamoDB.
- **Model:** representa as estruturas de dados da aplicação.
- **Middleware:** registra informações das requisições HTTP.

## Estrutura do projeto

    /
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
    ├── infra/localstack/
    ├── scripts/seed.sh
    ├── docker-compose.yml
    └── README.md

## Como executar

### Pré-requisitos

- Docker
- Docker Compose
- Git
- Bash e curl para execução do seed

Não é necessário possuir uma conta AWS ou instalar Go e
Node.js localmente para executar a aplicação pelo Docker.

Clone o repositório:

```bash
git clone https://github.com/tulioperdigao/case-ai-usage-tracker.git

cd case-ai-usage-tracker
```

Suba o ambiente:

```bash
docker compose up -d --build
```

A tabela do DynamoDB será criada automaticamente durante
a inicialização do LocalStack.

### Serviços

| Serviço | Endereço |
|---|---|
| Frontend | http://localhost:4200 |
| API | http://localhost:8080 |
| LocalStack | http://localhost:4566 |

Para encerrar o ambiente:

```bash
docker compose down
```

## Seed de dados

Para popular a base de dados:

```bash
bash scripts/seed.sh
```

No Windows, o script pode ser executado pelo Git Bash.

O seed realiza:

- Cadastro de 15 eventos válidos.
- Cadastro de eventos para três desenvolvedores.
- Utilização das três ferramentas suportadas.
- Distribuição dos eventos entre novembro e dezembro de 2026.
- Teste de três requisições inválidas.

Os desenvolvedores disponíveis para consulta são:

- dev-123
- dev-456
- dev-789

Selecione novembro ou dezembro de 2026 no frontend
para visualizar os dados de demonstração.

## API

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /events | Registra evento de consumo |
| GET | /developers/{id}/events | Lista eventos recentes |
| GET | /developers/{id}/summary | Consulta resumo mensal |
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

Retorna HTTP 201 quando o evento é persistido e HTTP 400
quando existem erros de validação.

### Listar eventos

```bash
curl "http://localhost:8080/developers/dev-123/events?limit=20"
```

Os eventos são retornados do mais recente ao mais antigo.

O limite padrão é 20, sendo permitido consultar
entre 1 e 100 eventos.

### Consultar resumo mensal

```bash
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
```

Quando o mês não é informado, utiliza-se o mês atual em UTC.

Um desenvolvedor que possui registros em outros meses,
mas não no mês consultado, recebe um resumo com valores
zerados.

Desenvolvedores sem registros recebem HTTP 404.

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

Caso o DynamoDB esteja indisponível, a API retorna HTTP 503.

## Modelagem do DynamoDB

Tabela: `consumption_events`.

| Chave | Atributo | Tipo |
|---|---|---|
| Partition Key | developer_id | String |
| Sort Key | event_key | String |

A sort key é composta pelo timestamp normalizado em UTC
concatenado ao identificador do evento:

    2026-12-15T10:30:00.000000000Z#event_id

A partition key permite agrupar os registros de um mesmo
desenvolvedor.

A sort key permite ordenar cronologicamente os eventos e
diferenciar eventos que possuem o mesmo timestamp, mas
identificadores distintos.

As consultas utilizam a operação Query do DynamoDB,
evitando a necessidade de percorrer toda a tabela.

Para o resumo mensal, é utilizada uma condição de prefixo
no formato YYYY-MM sobre a sort key.

## Decisões técnicas

### Separação de responsabilidades

A divisão entre Handler, Service e Repository permite
organizar o código e testar regras de negócio sem
dependência direta do banco de dados.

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
e evita a necessidade de configurar CORS para o ambiente local.

### Docker multi-stage

Os Dockerfiles separam as etapas de compilação e testes
do ambiente final de execução, evitando incluir
dependências de desenvolvimento nos containers finais.

## Configuração da API

A aplicação utiliza variáveis de ambiente:

| Variável | Finalidade |
|---|---|
| PORT | Porta da API |
| DYNAMODB_ENDPOINT | Endereço do DynamoDB |
| DYNAMODB_TABLE | Nome da tabela |
| AWS_REGION | Região AWS |

Os valores necessários para execução local estão
configurados no docker-compose.yml.

## Integração contínua

O projeto utiliza GitHub Actions para validar automaticamente
alterações enviadas ao repositório.

A pipeline é composta por três jobs:

- Backend: execução dos testes unitários e compilação da API.
- Frontend: execução dos testes unitários e build da aplicação.
- Integration: inicialização dos serviços pelo Docker Compose
  e validação da comunicação entre os componentes.

Em caso de falha, os logs dos containers são disponibilizados
para auxiliar na investigação.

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

Os testes também são executados durante o build das imagens
Docker do backend e do frontend.

## Limitações e melhorias futuras

- Implementação de autenticação e autorização.
- Paginação por cursor na listagem de eventos.
- Estratégia de unicidade global e idempotência por event_id.
- Utilização de representação decimal para valores monetários,
  evitando limitações de precisão do float64.
- Persistência dos dados do LocalStack após a remoção
  dos containers.
- Ampliação da cobertura de testes de integração.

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