<div align="center">

# JJE — Judge, Jury, Executioner

**An LLM agent evaluation platform that scores agents with a panel of judges instead of a single grader.**

[![CI](https://github.com/soorimess/JJE/actions/workflows/ci.yml/badge.svg)](https://github.com/soorimess/JJE/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

[Quick start](#quick-start) · [How it works](#how-it-works) · [Concepts](#core-concepts) · [Configuration](#configuration) · [Development](#development) · [Roadmap](#roadmap)

</div>

---

## Why JJE

"Ask GPT-4 to grade the output" is where most LLM evaluation stops. One model, one opinion, one number, no way to see where it came from.

JJE replaces that with a **jury**. Every claim you expect in a response is voted on independently by several judge models, each with its own system prompt and its own confidence score. A final judge then arbitrates the votes — and is free to overrule a majority it thinks is wrong. What you get back is not a number but a trail: who voted how, how sure they were, and why.

- **Per-item scoring** — you assert individual facts, not whole answers, so a partially-correct response scores partially.
- **Full reasoning traces** — every jury vote and the final verdict carry written reasoning.
- **Bring your own models** — anything speaking the OpenAI chat-completions API: Ollama, vLLM, OpenAI, OpenRouter, Together, LM Studio.
- **Agents and chains** — evaluate a single agent, or a multi-agent pipeline built in a drag-and-drop flow editor.
- **Reproducible** — scenarios, judges and panels are saved objects, so re-running after a prompt change is one click.

---

## Quick start

Requires Docker and Docker Compose. Nothing else.

```bash
git clone https://github.com/soorimess/JJE.git
cd JJE
make up          # or: docker compose up -d --build
```

| Service | URL |
|---------|-----|
| Frontend | http://localhost:3000 |
| REST API | http://localhost:8080 |
| MinIO console | http://localhost:9001 (`jje_minio` / `jje_minio_secret`) |

Database migrations run automatically on first boot. Register an account at http://localhost:3000, then:

1. **LLM Provider** → point it at your endpoint, e.g. `http://host.docker.internal:11434/v1` for a local Ollama.
2. **Agent** → pick the provider, paste a system prompt.
3. **Judges** → create two with role *Jury* and one with role *Final*.
4. **Judge Panel** → group them.
5. **Scenario** → upload [`examples/sport/sport_dad_scenario.json`](examples/sport/sport_dad_scenario.json).
6. **Evaluation** → pick agent + scenario + panel, and run it.

Ready-made prompts and scenarios for two complete setups live in [`examples/`](examples/).

Tear down with `make down`, or `make clean` to also drop the volumes.

---

## How it works

```mermaid
flowchart LR
    UI[React SPA] -->|REST| GW[API Gateway :8080]

    GW -->|gRPC| AUTH[auth-service]
    GW -->|gRPC| AGENT[agent-service]
    GW -->|gRPC| TEST[test-service]
    GW -->|gRPC| EVAL[evaluation-service]
    GW -->|gRPC| JUDGE[judge-service]
    GW -->|gRPC| RESULT[result-service]

    EVAL -->|NATS JetStream| WORKER[eval-worker]
    WORKER -->|gRPC| AGENT
    WORKER -->|gRPC| JUDGE
    WORKER -->|gRPC| RESULT

    AGENT -.-> PG[(PostgreSQL)]
    JUDGE -.-> PG
    RESULT -.-> PG
    AUTH -.-> PG
    TEST -.-> MINIO[(MinIO)]

    WORKER -->|chat completions| LLM([Your LLM endpoints])
    JUDGE -->|chat completions| LLM
```

An evaluation run, end to end:

1. **evaluation-service** validates the judge panel, loads the scenario from MinIO, creates test cases, and publishes a task to NATS JetStream.
2. **eval-worker** picks up the task and resolves each agent's LLM parameters (provider defaults, overridden per agent).
3. Test cases run **in parallel** through a bounded worker pool. For a chain, the response is piped agent to agent before it gets judged.
4. **judge-service** fans out: every jury judge votes on every expected-info item concurrently, returning pass/fail, a confidence score and reasoning.
5. The **final judge** receives all jury votes plus the original context and issues the verdict. It is explicitly allowed to disagree with the majority.
6. **result-service** persists the scores and the whole reasoning trail.

### LLM parameter resolution

Parameters cascade, and anything left unset is simply omitted from the request so the model applies its own default:

```text
LLM Provider defaults  →  Agent / Judge override  →  chat completions call
```

Supported across providers, agents and judges: `temperature`, `top_p`, `max_tokens`, `top_k`, `frequency_penalty`, `repetition_penalty`, `presence_penalty`. Sending an unsupported parameter breaks some backends, so unset values are dropped rather than zero-filled.

---

## Core concepts

| Concept | What it is |
|---------|-----------|
| **LLM Provider** | A named endpoint plus API token and default sampling parameters. Everything else points at one. |
| **Agent** | The thing under test: a provider, a model, a system prompt, optional parameter overrides. |
| **Chain** | An ordered pipeline of agents, wired in a visual flow editor. Only the final output is judged. |
| **Scenario** | A JSON list of test cases. Each has an `input` and a set of `expected_info` claims with point values. |
| **Judge** | An LLM with a grading prompt. Role *Jury* votes on individual claims; role *Final* arbitrates. |
| **Judge Panel** | A reusable set of jury judges plus exactly one final judge. Required for every evaluation. |
| **Evaluation** | One run of one agent or chain against one scenario, graded by one panel. |
| **Result** | Per-test-case scores, per-claim breakdown, every jury vote with confidence and reasoning. |

A scenario is just JSON, so it lives happily in your own repo next to the agent it tests:

```json
[
  {
    "input": "What should I eat before a marathon?",
    "expected_info_with_score": [
      { "info": "recommends carbohydrate loading", "score": 10 },
      { "info": "mentions hydration", "score": 5 },
      { "info": "warns against trying new foods on race day", "score": 10 }
    ]
  }
]
```

UTF-8 is handled end to end — Persian, Arabic and CJK scenarios round-trip correctly through upload, storage and parsing.

---

## Configuration

Everything is environment variables. For Docker they are set in [`docker-compose.yml`](docker-compose.yml); for native development, copy the template:

```bash
cp backend/.env.example backend/.env
```

Frequently changed settings:

| Variable | Default | Notes |
|----------|---------|-------|
| `APP_ENV` | `development` | Set to `production` to make services refuse placeholder secrets |
| `JWT_SECRET` | `change-me-in-production` | Generate with `openssl rand -base64 48` |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:4200,http://localhost:5173` | Comma-separated. `*` allows all and disables credentials |
| `WORKER_CONCURRENCY` | `5` | Test cases evaluated in parallel per evaluation |
| `LDAP_ENABLED` | `false` | Enables Active Directory login alongside email/password |
| `LOG_LEVEL` | `debug` | `debug`, `info`, `warn`, `error` |

The full list is in [`backend/.env.example`](backend/.env.example) and [`backend/README.md`](backend/README.md#configuration).

### Before you deploy this anywhere public

The MVP was built for a trusted internal network. Read this list first:

- **Registration is open.** `POST /api/auth/register` has no invite, approval or rate limit. Put it behind a proxy or disable it.
- **LLM API tokens are stored in plaintext** in the `llm_providers.api_token` column. Encryption at rest is your database's job today — see [SECURITY.md](SECURITY.md).
- **Internal gRPC has no TLS.** Services assume a trusted network or pod-to-pod traffic.
- **No RBAC.** Every authenticated user can see and edit every resource.
- **Change every default credential** in `docker-compose.yml` — Postgres, MinIO and the JWT secret are all placeholders.

---

## Development

Run the infrastructure in Docker and the services natively, with auto-reload:

```bash
make infra-up                    # Postgres, NATS, MinIO
cp backend/.env.example backend/.env
make dev                         # all 8 Go services (needs github.com/mitranim/gow)
make frontend-install
make frontend-dev                # Vite on :4200, proxying /api to :8080
```

`make dev-all` runs the backend and frontend together. `make help` lists everything.

```bash
make test              # Go unit tests
make test-integration  # needs the stack running
make frontend-typecheck
make proto             # regenerate gRPC stubs after editing .proto files
```

### Layout

```text
JJE/
├── backend/            Go monorepo — 8 services, gRPC + REST
│   ├── services/       auth · agent · test · evaluation · judge · result · eval-worker · api-gateway
│   ├── pkg/            shared: config, db, jwt, llmclient, logger, queue, retry, storage, workerpool
│   ├── proto/          protobuf service definitions
│   └── scripts/        migration runner + SQL migrations
├── frontend/           React 19 + TypeScript + Vite SPA
├── docs/               architecture and systems design documents
├── examples/           ready-to-run agent, judge and scenario configurations
└── docker-compose.yml  full stack
```

| Layer | Stack |
|-------|-------|
| Frontend | React 19, TypeScript, Vite 6, React Flow, Axios |
| Backend | Go 1.25, gRPC, Protocol Buffers, Gin, Viper, Zap |
| Storage | PostgreSQL 16, MinIO (S3-compatible) |
| Messaging | NATS JetStream |
| Auth | JWT, optional LDAP / Active Directory |

Deeper reading: [`backend/README.md`](backend/README.md) for the API and service reference, [`frontend/README.md`](frontend/README.md) for the UI, [`docs/architecture_design.md`](docs/architecture_design.md) for diagrams and the data model.

---

## Roadmap

Known gaps, roughly in the order they hurt:

- **Only OpenAI-compatible endpoints are supported.** There are no native adapters for the Anthropic or Gemini APIs — you need a translating proxy such as LiteLLM to use them today. A provider-adapter layer is the intended fix.
- **No RBAC or multi-tenancy** — all authenticated users share one workspace.
- **No cost or token accounting.** A panel of N juries costs N+1 LLM calls per expected-info item; the platform does not currently surface the bill.
- **No result comparison view.** Comparing two evaluations means opening two tabs.
- **No streaming or live progress** — evaluations are async, and you poll for status.
- **API tokens are stored unencrypted** — see the deployment warnings above.

Issues and pull requests are welcome for any of these.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, coding conventions and the PR process. Everyone participating is expected to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

Security issues should **not** be filed as public issues — see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE) © 2026 Soroush Mesgari

<sub>The name is a metaphor for the grading architecture — a jury of judges votes, a final judge decides. Nothing about the platform is destructive; it reads model output and writes scores.</sub>
