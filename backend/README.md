# JJE Backend

Go microservices monorepo for [JJE](../README.md) — 8 services communicating over gRPC behind a REST gateway.

New here? Start at the [root README](../README.md) — `make up` from the repository root runs the whole platform. This document is the service, API and configuration reference.

## Services

| Service | Port | Responsibility |
|---------|------|----------------|
| `auth-service` | gRPC 50051 | JWT authentication, user registration, optional LDAP/AD login |
| `agent-service` | gRPC 50052 | Agent, Chain and LLM Provider CRUD; provider parameter resolution |
| `test-service` | gRPC 50053 | Scenario CRUD (MinIO-backed), test-case parsing and validation |
| `evaluation-service` | gRPC 50054 | Evaluation lifecycle, judge-panel validation, NATS task publishing |
| `judge-service` | gRPC 50055 | Judge and Judge Panel CRUD, jury voting, final-judge arbitration |
| `result-service` | gRPC 50056 | Score storage, retrieval and aggregation |
| `eval-worker` | — | NATS JetStream consumer; runs evaluations in parallel |
| `api-gateway` | HTTP 8080 | REST API for the frontend (Gin, JWT middleware, CORS) |

### Communication

- **Frontend ↔ API Gateway** — REST/JSON over HTTP
- **API Gateway ↔ Services** — gRPC with Protocol Buffers
- **Evaluation Service → Eval Worker** — NATS JetStream, subjects `eval.single` and `eval.chain`
- **Eval Worker → Services** — gRPC, to fetch agents, invoke judges and store results

## Local development

Run infrastructure in Docker and the services natively with auto-reload. All commands below are run from this directory; the root `Makefile` wraps them if you prefer working from the repository root.

```bash
# 1. Infrastructure — Postgres, NATS, MinIO
make -C .. infra-up

# 2. Configuration
cp .env.example .env

# 3. All 8 services with auto-reload (requires github.com/mitranim/gow)
make dev

# ...or one at a time
make run-auth
make run-agent
make run-test-svc
make run-eval
make run-judge
make run-result
make run-worker
make run-gateway
```

The gateway comes up on `http://localhost:8080`. Migrations are applied automatically the first time the Postgres volume is created; `make migrate` re-applies them to a running container.

Regenerate the gRPC stubs after editing anything under `proto/`:

```bash
make proto
```

## Docker

The root `Dockerfile` builds all 8 binaries into one image. Each container picks which to run by overriding the entrypoint:

```yaml
auth-service:
  image: jje-backend:latest
  entrypoint: ["/bin/auth-service"]

api-gateway:
  image: jje-backend:latest
  entrypoint: ["/bin/api-gateway"]
```

```bash
docker build -t jje-backend:latest .
```

The full stack — infrastructure, all services and the frontend — is defined in [`../docker-compose.yml`](../docker-compose.yml). See the root [Makefile](../Makefile) for `up`, `down`, `logs` and friends.

## Configuration

Every service reads its configuration from environment variables via Viper, falling back to a `.env` file in the working directory. Copy [`.env.example`](.env.example) to `.env` for local development; in Kubernetes, inject a ConfigMap and Secret.

| Variable | Default | Description |
|----------|---------|-------------|
| **Environment** | | |
| `APP_ENV` | `development` | `production` makes services refuse to start with placeholder secrets |
| **Database** | | |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `jje` | Database user |
| `DB_PASSWORD` | `jje_secret` | Database password |
| `DB_NAME` | `jje_platform` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode |
| **NATS** | | |
| `NATS_URL` | `nats://localhost:4222` | NATS server URL |
| **JWT** | | |
| `JWT_SECRET` | `change-me-in-production` | Signing secret — generate with `openssl rand -base64 48` |
| `JWT_ISSUER` | `jje-platform` | Token issuer |
| `JWT_EXPIRE_HOURS` | `24` | Token lifetime |
| **MinIO** | | |
| `MINIO_ENDPOINT` | `localhost:9000` | MinIO endpoint |
| `MINIO_ACCESS_KEY` | `jje_minio` | Access key |
| `MINIO_SECRET_KEY` | `jje_minio_secret` | Secret key |
| `MINIO_BUCKET` | `jje-scenarios` | Bucket name (created on startup if missing) |
| `MINIO_USE_SSL` | `false` | Use TLS for MinIO |
| **gRPC listeners** | | |
| `AUTH_GRPC_PORT` | `50051` | Port auth-service listens on |
| `AGENT_GRPC_PORT` | `50052` | Port agent-service listens on |
| `TEST_GRPC_PORT` | `50053` | Port test-service listens on |
| `EVALUATION_GRPC_PORT` | `50054` | Port evaluation-service listens on |
| `JUDGE_GRPC_PORT` | `50055` | Port judge-service listens on |
| `RESULT_GRPC_PORT` | `50056` | Port result-service listens on |
| **Service addresses** (dialled by the gateway, worker and evaluation-service) | | |
| `AUTH_SERVICE_ADDR` | `localhost:50051` | auth-service address |
| `AGENT_SERVICE_ADDR` | `localhost:50052` | agent-service address |
| `TEST_SERVICE_ADDR` | `localhost:50053` | test-service address |
| `EVALUATION_SERVICE_ADDR` | `localhost:50054` | evaluation-service address |
| `JUDGE_SERVICE_ADDR` | `localhost:50055` | judge-service address |
| `RESULT_SERVICE_ADDR` | `localhost:50056` | result-service address |
| **API Gateway** | | |
| `API_HTTP_PORT` | `8080` | HTTP port for the REST API |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:4200,http://localhost:5173` | Comma-separated origins. `*` allows all and disables credentialed requests |
| **Eval Worker** | | |
| `WORKER_CONCURRENCY` | `5` | Test cases evaluated in parallel per evaluation |
| **LDAP** (optional) | | |
| `LDAP_ENABLED` | `false` | Enable LDAP/AD authentication |
| `LDAP_URL` | `ldap://localhost:389` | LDAP server URL |
| `LDAP_BASE_DN` | `DC=example,DC=COM` | Base DN |
| `LDAP_BIND_DN` | — | Service-account DN. Empty means direct-bind mode |
| `LDAP_BIND_PASSWORD` | — | Service-account password |
| `LDAP_USER_FILTER` | `(sAMAccountName=%s)` | User search filter |
| `LDAP_EMAIL_ATTR` | `mail` | Attribute holding the email address |
| `LDAP_NAME_ATTR` | `cn` | Attribute holding the display name |
| `LDAP_USE_TLS` | `false` | StartTLS on connect |
| **Logging** | | |
| `LOG_LEVEL` | `debug` | `debug`, `info`, `warn`, `error` |

### LDAP modes

`LDAP_BIND_DN` selects the flow:

- **Direct bind** (empty `LDAP_BIND_DN`) — binds as `username@domain`, where the domain is derived from `LDAP_BASE_DN`. This is the usual Active Directory setup.
- **Service account** (`LDAP_BIND_DN` containing `CN=`) — binds with the service account, searches for the user, then re-binds as that user to verify the password.

## Database migrations

Migrations live in `scripts/migrations/`, numbered sequentially. They are mounted as Postgres init scripts, so a fresh volume is migrated automatically.

| Migration | Contents |
|-----------|----------|
| `001_initial_schema.sql` | Users, agents, chains, evaluations, test cases, expected info, results, score details |
| `002_judges.sql` | Judges table with role enum (jury/final) |
| `003_openai_compatible.sql` | OpenAI-compatibility flag on judges |
| `004_result_detail_and_timeout.sql` | Score detail fields (input/response/error); timeouts on agents and judges |
| `005_expected_info_desc.sql` | Expected-info description; max_score on score details |
| `006_rename_chain_type.sql` | Evaluation type `chain_end_only` → `chain` |
| `007_chain_description.sql` | Description field on agent chains |
| `008_llm_providers_panels_scenarios.sql` | LLM providers, judge panels, scenarios; foreign keys on agents, judges and evaluations |
| `009_additional_llm_params.sql` | `top_k`, `repetition_penalty`, `presence_penalty` on providers, agents and judges |

### Running them manually

```bash
# Re-apply everything to the local Docker container
make migrate

# Against any PostgreSQL host
./scripts/migrate.sh -h <host> -p <port> -U <user> -d <database>

# A single migration, or a range
./scripts/migrate.sh -h <host> -p <port> -U <user> -d <database> -m 009
./scripts/migrate.sh -h <host> -p <port> -U <user> -d <database> -m 007:009

# What is applied and what is pending
./scripts/migrate.sh -h <host> -p <port> -U <user> -d <database> --status

# Skip the confirmation prompt
./scripts/migrate.sh -h <host> -p <port> -U <user> -d <database> -s

# Configuration via environment instead of flags
PGHOST=localhost PGPORT=5432 PGUSER=jje PGDATABASE=jje_platform PGPASSWORD=secret ./scripts/migrate.sh
```

Applied migrations are tracked in the `schema_migrations` table.

## REST API

### Public

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `POST` | `/api/auth/register` | User registration |
| `POST` | `/api/auth/login` | Email/password login |
| `POST` | `/api/auth/ldap-login` | LDAP/AD login |

> Registration is unauthenticated and unthrottled. Gate it before exposing an instance publicly — see [SECURITY.md](../SECURITY.md).

### Protected — `Authorization: Bearer <jwt>`

**LLM Providers**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/llm-providers` | Create provider |
| `GET` | `/api/llm-providers` | List providers |
| `GET` | `/api/llm-providers/:id` | Get provider |
| `PUT` | `/api/llm-providers/:id` | Update provider |
| `DELETE` | `/api/llm-providers/:id` | Delete provider |

**Agents**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/agents` | Create agent |
| `GET` | `/api/agents` | List agents |
| `GET` | `/api/agents/:id` | Get agent with its resolved LLM provider |
| `PUT` | `/api/agents/:id` | Update agent |
| `DELETE` | `/api/agents/:id` | Delete agent |
| `POST` | `/api/llm/models` | List models available at an LLM endpoint |

**Chains**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/chains` | Create chain |
| `GET` | `/api/chains` | List chains |
| `GET` | `/api/chains/:id` | Get chain |
| `PUT` | `/api/chains/:id` | Update chain |
| `DELETE` | `/api/chains/:id` | Delete chain |

**Judges**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/judges` | Create judge |
| `GET` | `/api/judges` | List judges |
| `GET` | `/api/judges/:id` | Get judge |
| `PUT` | `/api/judges/:id` | Update judge |
| `DELETE` | `/api/judges/:id` | Delete judge |

**Judge Panels**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/judge-panels` | Create panel |
| `GET` | `/api/judge-panels` | List panels |
| `GET` | `/api/judge-panels/:id` | Get panel |
| `PUT` | `/api/judge-panels/:id` | Update panel |
| `DELETE` | `/api/judge-panels/:id` | Delete panel |

**Scenarios**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/scenarios` | Create scenario (name + base64 JSON content) |
| `GET` | `/api/scenarios` | List scenarios (metadata only) |
| `GET` | `/api/scenarios/:id` | Get scenario with parsed questions |
| `PUT` | `/api/scenarios/:id` | Update name and/or content |
| `DELETE` | `/api/scenarios/:id` | Delete from both Postgres and MinIO |

**Evaluations**

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/evaluations` | Create an evaluation (agent or chain + scenario + judge panel) |
| `GET` | `/api/evaluations` | List evaluations |
| `GET` | `/api/evaluations/:id` | Get evaluation status |

**Results**

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/results/:id` | Get a result by ID |
| `GET` | `/api/results/evaluation/:evalId` | Get all results for an evaluation |

## LLM parameter resolution

Parameters resolve in layers: **LLM Provider defaults → agent/judge override → the chat-completions call.**

| Parameter | Type | Description |
|-----------|------|-------------|
| `temperature` | float64 | Sampling temperature |
| `top_p` | float64 | Nucleus sampling threshold |
| `max_tokens` | int32 | Maximum response tokens |
| `top_k` | int32 | Top-K sampling |
| `frequency_penalty` | float64 | Frequency-based penalty |
| `repetition_penalty` | float64 | Repetition penalty |
| `presence_penalty` | float64 | Presence penalty |

Rules:

1. An explicit agent or judge override always wins.
2. Otherwise the linked LLM Provider's default applies.
3. Values that remain unset are **omitted** from the request (`omitempty`) rather than sent as zero, so the model applies its own default.
4. Omission also protects backends that reject parameters they do not implement — `top_k` and `repetition_penalty` are not universally supported.

## Evaluation flow

1. The user creates an evaluation. `evaluation-service` validates that `judge_panel_id` is present, loads the scenario, creates test cases, and publishes a NATS task.
2. `eval-worker` dequeues the task and loads the agent (or chain) with its resolved LLM provider configuration.
3. Each test case is processed in parallel through a bounded worker pool:
   - the agent is called with the input prompt and all resolved parameters;
   - the response plus the expected-info items go to `judge-service` via the `JudgeBatch` RPC.
4. `judge-service` loads the panel and resolves each judge's provider:
   - every jury judge votes on every expected-info item in parallel, returning pass/fail, a confidence score and reasoning;
   - the final judge receives all jury votes plus context and issues the verdict, free to disagree with the majority.
5. `result-service` stores the scores and the full reasoning trail.
6. The evaluation moves to `COMPLETED`, or `FAILED` with the error recorded in `score_detail.error_log`.

Chain evaluations follow the same path, except the response is piped through each agent in order and only the chain's final output is judged.

## Layout

```
backend/
├── Dockerfile                    # Builds all 8 binaries into one image
├── Makefile                      # Go, test and dev-loop targets
├── go.mod / go.sum               # Go 1.25, module github.com/soorimess/JJE
├── .env.example                  # Configuration template
├── .golangci.yml                 # Lint configuration
│
├── proto/                        # Protobuf service definitions
│   ├── agent/agent.proto         # Agent & Chain RPCs
│   ├── auth/auth.proto           # Register, login, LDAP, validate
│   ├── evaluation/evaluation.proto
│   ├── judge/judge.proto         # Judge, panel and voting RPCs
│   ├── llm_provider/llm_provider.proto
│   ├── result/result.proto
│   └── test/test.proto           # Scenario and test-case RPCs
│
├── pkg/                          # Shared packages
│   ├── config/                   # Viper configuration (.env + environment)
│   ├── database/                 # pgx pool, NATS and JetStream connections
│   ├── errors/                   # AppError type and gRPC status mapping
│   ├── jwt/                      # Token issue, parse and validate
│   ├── llmclient/                # OpenAI-compatible chat-completions client
│   ├── logger/                   # Zap structured JSON logging
│   ├── queue/                    # JetStream subjects and task messages
│   ├── retry/                    # Exponential backoff
│   ├── storage/                  # MinIO client
│   └── workerpool/               # Bounded goroutine pool with ordered Map
│
├── scripts/
│   ├── migrate.sh                # Migration runner (apply, range, status)
│   └── migrations/               # SQL migrations 001–009
│
├── services/
│   ├── api-gateway/              # REST API, JWT middleware, CORS, routing
│   ├── auth-service/             # JWT and LDAP authentication
│   ├── agent-service/            # Agents, chains, LLM providers
│   ├── test-service/             # Scenarios and test cases
│   ├── evaluation-service/       # Evaluation lifecycle and NATS publishing
│   ├── judge-service/            # Judges, panels, voting, arbitration
│   ├── result-service/           # Result storage
│   └── eval-worker/              # Async evaluation executor
│
└── tests/
    └── integration/              # End-to-end API tests
```

Each service follows the same internal shape:

```
services/<name>/
├── cmd/main.go            # Entrypoint: config, connections, graceful shutdown
└── internal/
    ├── config/            # Service-specific configuration
    ├── handler/           # gRPC or HTTP transport
    ├── service/           # Business logic
    ├── repository/        # SQL access
    └── model/             # Domain types
```

## Testing

```bash
make test              # Unit tests, no infrastructure required
make test-unit         # Same, verbose
make test-coverage     # With a coverage report
make test-integration  # Requires the full stack to be running
make vet
make fmt
```

## Make targets

| Target | Description |
|--------|-------------|
| `help` | List all documented targets |
| `dev` | Run all 8 services in parallel with auto-reload |
| `dev-all` | Same, plus the frontend dev server |
| `run-*` | Run a single service with auto-reload |
| `build` | Build all binaries into `bin/` |
| `proto` | Regenerate Go code from the protobuf definitions |
| `migrate` | Re-apply SQL migrations to the running Postgres container |
| `test`, `test-unit`, `test-integration`, `test-coverage`, `test-all` | Test suites |
| `tidy`, `vet`, `fmt` | Go module and static checks |
| `frontend-*` | Install, run, build or type-check the frontend |
| `clean` | Remove binaries, coverage output and the frontend build |
