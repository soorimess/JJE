# Systems Design Document — JJE (Judge, Jury, Executioner)

*Author: Soroush Mesgari · Written 2026-05-05 · Describes the v0.1.0 design*

> This is the design document the platform was built from. It is kept as a
> record of the reasoning — the trade-offs considered, the alternatives
> rejected, and why the architecture looks the way it does. For current
> behaviour, the [READMEs](../README.md) are the authority.

---

# Project Description and Overview

**JJE (Judge, Jury, Executioner)** is a platform for evaluating LLM-based agents and chains of agents using a multi-judge jury voting system with detailed, per-item scoring and full reasoning traces.

- **Project Description**: A full-stack evaluation platform composed of a React SPA frontend, a Go microservices backend (8 services communicating via gRPC), NATS JetStream for async evaluation processing, PostgreSQL for persistent storage, and MinIO for scenario file storage. Users register agents backed by any OpenAI-compatible LLM endpoint, define test scenarios with expected outcomes, assemble judge panels (multiple jury judges + a final arbitrator judge), and run evaluations that score agent responses against expected information using the jury voting system.
- **Purpose**: Provide a structured, reproducible, and transparent evaluation framework for LLM agents. Replace ad-hoc manual testing with automated multi-judge evaluation that produces quantitative scores with per-item reasoning trails, enabling teams to objectively compare agent quality.
- **Scope**: Covers agent registration, agent chain building (visual flow builder), LLM provider configuration with parameterized defaults, scenario management (UI creation and JSON upload), judge management, reusable judge panel assembly, single-agent and chain evaluation execution, parallel jury voting, final judge arbitration, and detailed result visualization.

---

# Goals

- Provide automated, reproducible evaluation of LLM agents using a multi-judge jury system.
- Support both single-agent and chain-of-agents evaluation workflows.
- Enable per-item scoring — each expected information item is independently voted on by multiple juries and a final judge.
- Deliver full transparency: every evaluation produces jury votes with confidence scores, reasoning trails, and the final judge's decision.
- Allow flexible LLM configuration through LLM Providers with parameterized defaults (temperature, top_p, max_tokens, top_k, frequency_penalty, repetition_penalty, presence_penalty) and per-agent/judge overrides.
- Support scenario management via both a UI-based builder and JSON file upload, with inline editing.
- Enable horizontal scaling of evaluation workers for concurrent evaluation processing.

**Target:**

- Deliver a production-ready evaluation platform.
- Support evaluation of agents connected to any OpenAI-compatible LLM endpoint.
- Process multiple evaluations concurrently with parallel test case execution.

---

# Non-Goals

- Hosting or serving LLM models directly — the platform calls external LLM endpoints.
- Fine-tuning or training LLM models.
- Providing a general-purpose chatbot or conversation interface.
- Supporting non-OpenAI-compatible LLM APIs (custom protocol adapters).
- Real-time streaming evaluation results — evaluations are async and results are viewed after completion.

---

# Limitations

- Evaluation speed is bounded by the response latency of the external LLM endpoints being tested and judged.
- The jury voting system requires N+1 LLM calls per expected information item (N juries + 1 final judge), which multiplies LLM costs proportionally.
- Judge quality is dependent on the LLM models backing the jury and final judge — the platform does not guarantee judge correctness.
- Scenario files must conform to the expected JSON schema — arbitrary evaluation formats are not supported.

---

# Challenges

- **LLM Latency Variability**: External LLM endpoints have unpredictable response times, requiring configurable timeouts and retry logic per agent and judge.
- **Parallel Evaluation Correctness**: Multiple test cases are processed concurrently per evaluation — results must be correctly aggregated without race conditions.
- **Judge Panel Enforcement**: The system must strictly enforce that every evaluation uses an explicitly selected judge panel with no implicit fallback to default judges.
- **Multi-Byte Character Support**: Scenario files may contain Persian, Arabic, CJK, or other multi-byte characters — the entire pipeline (frontend upload, base64 encoding, MinIO storage, backend parsing) must handle UTF-8 correctly.
- **LLM Parameter Compatibility**: Different LLM providers support different subsets of parameters (top_k, repetition_penalty, presence_penalty may not be supported by all models) — unsupported parameters must be gracefully ignored.
- **Provider Resolution Consistency**: When an agent or judge is linked to an LLM Provider, default parameters must be correctly resolved at evaluation time while allowing per-entity overrides.

---

# Clients, User Personas, Use Cases

## User Personas

| Persona | Description |
|---|---|
| AI/ML Engineer | Registers agents, creates scenarios, configures judge panels, runs evaluations, and analyzes results to improve agent quality |
| QA Engineer | Defines test scenarios with expected outcomes, runs regression evaluations against agent updates |
| Team Lead / Manager | Reviews evaluation results and scores to make decisions about agent readiness for production |
| Platform Admin | Manages user accounts, LLM provider configurations, and system infrastructure |

## Use Cases

1. **Agent Quality Assessment**: An ML engineer registers a customer support agent, creates a scenario with 20 questions and expected information, assembles a judge panel with 3 jury judges and a final judge, runs an evaluation, and reviews detailed per-question scores with jury reasoning.
2. **Agent Comparison**: A team tests two different agents (backed by different LLM models) against the same scenario and judge panel, comparing total scores and per-item breakdowns to select the better performer.
3. **Chain Evaluation**: An engineer builds a 3-agent chain (Retriever → Summarizer → Formatter) using the visual flow builder, runs an evaluation that tests the final chain output against expected information.
4. **Regression Testing**: After updating an agent's system prompt, a QA engineer re-runs the same scenario to verify scores haven't degraded.
5. **Multi-Language Testing**: A team uploads a scenario with Persian questions and expected answers, evaluates a bilingual agent, and verifies UTF-8 content is correctly processed end-to-end.
6. **Judge Calibration**: A team creates multiple judge panels with different jury configurations (strict vs. lenient prompts) and runs the same evaluation to calibrate judge behavior.

---

# Engineering Systems Design

## High-Level Architecture

```mermaid
flowchart TD
    subgraph Users["Platform Users"]
        U1[AI/ML Engineers]
        U2[QA Engineers]
    end

    subgraph Frontend["Frontend — React SPA"]
        UI[React 19 + TypeScript + Vite]
    end

    subgraph Gateway["API Layer"]
        GW[API Gateway\nGo — Gin REST :8080\nJWT Auth + CORS]
    end

    subgraph Services["Core Services — Go gRPC"]
        AUTH[Auth Service :50051\nJWT + LDAP]
        AGENT[Agent Service :50052\nAgents, Chains, LLM Providers]
        TEST[Test Service :50053\nScenarios, Test Cases, MinIO]
        EVAL[Evaluation Service :50054\nLifecycle, NATS Publishing]
        JUDGE[Judge Service :50055\nJudges, Panels, Voting]
        RESULT[Result Service :50056\nScores, Details]
    end

    subgraph Workers["Async Workers"]
        NATS[NATS JetStream\neval.single / eval.chain]
        WORKER[Eval Workers\nGo — Parallel Goroutines]
    end

    subgraph Data["Data Layer"]
        PG[(PostgreSQL 16)]
        MINIO[(MinIO\nScenario Files)]
    end

    subgraph External["External LLM Endpoints"]
        AGENTS_LLM[Tested Agent LLMs]
        JURY_LLM[Jury Judge LLMs]
        FINAL_LLM[Final Judge LLMs]
    end

    U1 & U2 --> UI
    UI --> GW
    GW -->|gRPC| AUTH & AGENT & TEST & EVAL & JUDGE & RESULT
    AUTH & AGENT & JUDGE & EVAL & RESULT --> PG
    TEST --> PG & MINIO
    EVAL --> NATS
    NATS --> WORKER
    WORKER -->|gRPC| AGENT & JUDGE & TEST & RESULT & EVAL
    WORKER --> AGENTS_LLM & JURY_LLM & FINAL_LLM
```

## Evaluation Data Flow — Sequence Diagram

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant UI as React SPA
    participant GW as API Gateway
    participant EVAL as Evaluation Service
    participant TEST as Test Service
    participant NATS as NATS JetStream
    participant WORKER as Eval Worker
    participant AGENT as Tested Agent LLM
    participant JUDGE as Judge Service
    participant JURY as Jury LLMs
    participant FINAL as Final Judge LLM
    participant RESULT as Result Service

    User->>UI: Select agent, scenario, judge panel
    UI->>GW: POST /api/evaluations
    GW->>EVAL: gRPC CreateEvaluation
    EVAL->>EVAL: Validate judge_panel_id (required)
    EVAL->>TEST: Load scenario → create test cases
    EVAL->>NATS: Publish eval task

    Note over WORKER: Async — parallel processing

    NATS->>WORKER: Dequeue task
    WORKER->>WORKER: Load agent (resolve LLM provider)

    loop For each test case (worker pool)
        WORKER->>AGENT: Send prompt + LLM params
        AGENT-->>WORKER: Agent response

        WORKER->>JUDGE: JudgeBatch (response, expected_info, panel_id)

        par For each expected_info item
            JUDGE->>JURY: Jury votes (parallel)
            JURY-->>JUDGE: pass/fail + confidence + reasoning
            JUDGE->>FINAL: Aggregate votes → final decision
            FINAL-->>JUDGE: pass/fail + reasoning
        end

        JUDGE-->>WORKER: Scores per item
    end

    WORKER->>RESULT: Store all results
    WORKER->>EVAL: UpdateStatus → COMPLETED
    User->>UI: View detailed results
```

## Component Justification

| Component | Role | Justification |
|---|---|---|
| React 19 + Vite | Frontend SPA | Modern, fast build tooling; React Flow for visual chain builder; lazy-loaded pages |
| Go (Gin) API Gateway | REST-to-gRPC bridge | Lightweight HTTP framework; JWT middleware; CORS; single entry point for frontend |
| Go gRPC Services | Domain services | Strong typing via Protocol Buffers; efficient binary serialization; Go's concurrency model |
| NATS JetStream | Async evaluation queue | Durable message delivery; at-least-once processing; no Redis dependency |
| PostgreSQL 16 | Primary data store | ACID transactions; UUID support; JSONB for flexible config; mature ecosystem |
| MinIO | Scenario file storage | S3-compatible; keeps large JSON files out of PostgreSQL; K8s-native |
| Monorepo Docker image | Deployment artifact | Single build produces all 8 binaries; version consistency; entrypoint-based selection |

## Entity Relationship Summary

| Entity | Key Relationships |
|---|---|
| **User** | Owns agents, judges, chains, scenarios, LLM providers, judge panels, evaluations |
| **LLM Provider** | Defines base URL, API token, timeout, and 7 default LLM parameters; linked to agents and judges |
| **Agent** | Linked to an LLM Provider; has optional parameter overrides; belongs to chains |
| **Agent Chain** | Ordered list of agents; evaluated as a pipeline |
| **Judge** | Role: jury or final; linked to an LLM Provider; member of judge panels |
| **Judge Panel** | Groups 1+ jury judges + 1 final judge; required for every evaluation |
| **Scenario** | Questions + expected info with scores; JSON stored in MinIO |
| **Evaluation** | Links agent/chain + scenario + judge panel; status lifecycle: pending → running → completed/failed |
| **Test Case** | One question per evaluation; has expected info items |
| **Score Detail** | Per-expected-info result: pass/fail, score, jury votes, final judge reasoning |

---

# Design Alternatives, Trade-offs, Cost Optimizations

| Alternative Considered | Decision | Rationale |
|---|---|---|
| Monolithic backend | Rejected | Microservices allow independent scaling (especially eval workers) and clear domain boundaries |
| Redis for async messaging | Rejected in favor of NATS JetStream | NATS provides durable delivery, consumer groups, and replay without a separate Redis dependency |
| REST for inter-service communication | Rejected in favor of gRPC | Protobuf contracts ensure type safety; binary serialization is more efficient; streaming support |
| Single Docker image per service | Rejected in favor of monorepo image | Simpler CI/CD; guaranteed version consistency across all services; smaller maintenance overhead |
| Angular frontend | Migrated to React | Smaller bundle size; better ecosystem for React Flow (visual chain builder); faster dev iteration with Vite |
| Store scenario content in PostgreSQL | Rejected in favor of MinIO | Large JSON files would bloat the database; MinIO provides S3-compatible object storage |
| Implicit default judges (fallback jury) | Removed | Explicit judge panel selection prevents hidden behavior and ensures evaluation reproducibility |
| Fixed LLM parameters | Replaced with layered override system | Provider defaults → agent/judge overrides → omitempty for unset values ensures flexibility without breaking diverse LLMs |

**Cost Optimizations:**
- Jury judges vote in parallel (goroutines), minimizing wall-clock time per evaluation.
- Eval workers use a bounded worker pool for parallel test case processing — configurable concurrency.
- Unset LLM parameters are omitted from API calls (`omitempty`), avoiding errors with LLMs that don't support certain parameters.
- MinIO stores scenario files outside PostgreSQL, keeping the database lean and queries fast.
- Monorepo Docker image eliminates per-service build overhead.

---

# API Design

## Protocol

- **External (Frontend ↔ Gateway)**: REST/JSON over HTTP
- **Internal (Gateway ↔ Services)**: gRPC with Protocol Buffers
- **Async (Evaluation Service → Workers)**: NATS JetStream
- **Authentication**: JWT Bearer token (`Authorization: Bearer <token>`)
- **LDAP**: Optional Active Directory direct-bind authentication

## API Endpoints

### Authentication

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/auth/register` | User registration (email, password, name) |
| `POST` | `/api/auth/login` | Email/password login → JWT token |
| `POST` | `/api/auth/ldap-login` | LDAP/AD login → JWT token |

### LLM Providers

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/llm-providers` | Create provider (base_url, token, defaults) |
| `GET` | `/api/llm-providers` | List providers |
| `GET/PUT/DELETE` | `/api/llm-providers/:id` | Get, update, or delete provider |

### Agents & Chains

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/agents` | Create agent (name, provider, prompt, overrides) |
| `GET` | `/api/agents` | List agents |
| `GET/PUT/DELETE` | `/api/agents/:id` | Get (with resolved provider), update, delete |
| `POST` | `/api/llm/models` | Fetch available models from an LLM endpoint |
| `POST` | `/api/chains` | Create chain (name, ordered agent_ids) |
| `GET/PUT/DELETE` | `/api/chains/:id` | Get, update, delete chain |

### Judges & Panels

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/judges` | Create judge (role: jury/final, provider, prompt) |
| `GET/PUT/DELETE` | `/api/judges/:id` | Get, update, delete judge |
| `POST` | `/api/judge-panels` | Create panel (name, jury_judge_ids, final_judge_id) |
| `GET/PUT/DELETE` | `/api/judge-panels/:id` | Get, update, delete panel |

### Scenarios

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/scenarios` | Create scenario (name + base64 JSON content) |
| `GET` | `/api/scenarios` | List scenarios (metadata only) |
| `GET` | `/api/scenarios/:id` | Get scenario with parsed questions |
| `PUT` | `/api/scenarios/:id` | Update scenario (name and/or content) |
| `DELETE` | `/api/scenarios/:id` | Delete scenario (DB + MinIO) |

### Evaluations & Results

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/evaluations` | Create evaluation (agent/chain + scenario + judge panel) |
| `GET` | `/api/evaluations` | List evaluations with status |
| `GET` | `/api/evaluations/:id` | Get evaluation details |
| `GET` | `/api/results/evaluation/:evalId` | Get results for an evaluation |

## Scenario JSON Contract

```json
[
  {
    "input": "What is the capital of France?",
    "expected_info_with_score": [
      { "info": "The capital is Paris", "score": 10 },
      { "info": "Located in northern France", "score": 5 }
    ]
  }
]
```

## LLM Parameter Override System

```
LLM Provider Defaults  →  Agent/Judge Overrides  →  LLM API Call (omitempty)
```

| Parameter | Type | Sent to LLM |
|---|---|---|
| `temperature` | float | Only if non-zero |
| `top_p` | float | Only if non-zero |
| `max_tokens` | int | Only if non-zero |
| `top_k` | int | Only if non-zero |
| `frequency_penalty` | float | Only if non-zero |
| `repetition_penalty` | float | Only if non-zero |
| `presence_penalty` | float | Only if non-zero |

---

# MVP, Milestones, Phases

| Phase | Milestone | Description | Status |
|---|---|---|---|
| Phase 1 — MVP | Core Evaluation | Auth, agent CRUD, scenario upload, judge voting, result storage, basic UI | Done |
| Phase 2 | Judge Panels & LLM Providers | Reusable judge panels, LLM Provider entity with defaults, parameter overrides | Done |
| Phase 3 | Enhanced UI | Visual chain builder (React Flow), dashboard stats, scenario UI builder, inline editing | Done |
| Phase 4 | LLM Parameter Expansion | 7 configurable parameters, layered override system, omitempty for compatibility | Done |
| Phase 5 | Hardening | Judge panel enforcement (no fallback), UTF-8 fix, evaluation bug fixes, migration tooling | Done |
| Phase 6 | Production Operations | CI/CD pipeline, load testing, monitoring dashboards, alerting | Planned |

---

# Success Metrics, Definition of Done

| Metric | Definition of Done |
|---|---|
| Platform Operational | All 8 backend services + frontend deployed, healthy, and serving traffic |
| Evaluation Pipeline | Single-agent and chain evaluations complete successfully with correct scoring |
| Judge Panel Enforcement | Evaluations without a judge panel are rejected; no fallback jury logic |
| LLM Parameter Flow | Provider defaults correctly resolve through agents/judges to LLM API calls |
| UTF-8 Support | Scenarios with multi-byte characters (Persian, Arabic, CJK) round-trip correctly |
| Test Suite | All unit tests pass (`make test`); integration tests pass (`make test-integration`) |
| Documentation | Architecture doc, design doc, and READMEs are current and comprehensive |

---

# Testing Strategy

| Test Type | Scope | Tool |
|---|---|---|
| Unit Tests — Go | Config, JWT, errors, LLM client, scenario parser, judge voting logic, majority decision | `go test` with `httptest` mock servers |
| Unit Tests — Frontend | TypeScript compilation, no lint errors | `tsc --noEmit`, `vite build` |
| Integration Tests | End-to-end API testing: auth flow, CRUD for agents/chains/judges/panels/providers/scenarios, evaluation panel enforcement, UTF-8 round-trip | `go test ./tests/integration/` against live services |
| Load Tests | Concurrent evaluation throughput, LLM timeout handling | Planned |

**Test commands:**

```bash
make test           # All unit tests (no infra needed)
make test-unit      # Targeted unit test packages
make test-integration  # Integration tests (requires running services)
make test-all       # Everything including integration
make test-coverage  # Unit tests with coverage report
```

---

# Security

| Aspect | Implementation |
|---|---|
| Authentication | JWT tokens (24h expiry) with email/password or LDAP/AD direct-bind |
| Authorization | All protected routes require a valid JWT; resources scoped to user_id |
| Secret hygiene | Services refuse to start with the placeholder `JWT_SECRET` when `APP_ENV=production` |
| API Token Storage | LLM Provider API tokens are stored **unencrypted** in the `llm_providers.api_token` column. There is no application-level encryption; protection depends entirely on database-level encryption at rest |
| CORS | Configurable on the API Gateway via `CORS_ALLOWED_ORIGINS`. A `*` origin disables credentialed requests, as the CORS spec requires |
| Input Validation | Request binding validation on all API endpoints (Gin `ShouldBindJSON`) |
| gRPC Security | Internal services communicate over gRPC with insecure credentials (assumes a trusted network / K8s pod-to-pod traffic) |
| Registration | `POST /api/auth/register` is public, with no approval step and no rate limit |
| Authorization granularity | No roles or permissions — every authenticated user can read and modify every resource |

The gaps above are known design limitations of v0.1.0, not oversights discovered
later. The deployment checklist in [SECURITY.md](../SECURITY.md) covers what to
do about them before exposing an instance.

---

# CI/CD & Deployment Strategy

| Aspect | Details |
|---|---|
| Backend Build | Monorepo `Dockerfile` builds all 8 Go binaries into a single image |
| Frontend Build | Multi-stage Docker build: Node build → Nginx serving `dist/` |
| Image Selection | Each container overrides `entrypoint` to select which binary to run |
| Database Migrations | `scripts/migrate.sh` — supports single, range, and status modes against any PostgreSQL host |
| Local Development | `make dev` runs all 8 services with `gow` (auto-reload); `make dev-all` includes the frontend |
| Full Stack | `make up` builds and starts all infrastructure, services and the frontend via Docker Compose |
| Continuous Integration | GitHub Actions: build, vet, gofmt, unit tests, frontend type-check and build, both Docker images, and a gitleaks secret scan |
| Kubernetes | Helm charts and Kustomize overlays supported; the monorepo image is deployed once per service |

---


## Metrics & Monitoring



| Aspect | Implementation |
|---|---|
| Structured Logging | All services use Zap JSON logger with service name, caller, and stack traces |
| Log Levels | Configurable via `LOG_LEVEL` env var (debug, info, warn, error) |
| Error Handling | gRPC errors mapped to HTTP status codes at gateway; eval worker retries with exponential backoff |
| Evaluation Failures | Failed evaluations set status to `FAILED` with error details in score_detail.error_log |
| Graceful Shutdown | All services handle SIGINT/SIGTERM for clean connection draining |
| Database Migrations | Tracked via `schema_migrations` table; `--status` flag shows applied vs. pending |
| Disaster Recovery | PostgreSQL backups; MinIO object versioning; NATS JetStream message replay |
