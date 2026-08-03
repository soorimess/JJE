# Contributing to JJE

Thanks for taking the time. Bug reports, docs fixes and features are all welcome.

By participating you agree to the [Code of Conduct](CODE_OF_CONDUCT.md).

## Before you start

- **Found a bug?** Open an issue with the steps to reproduce, what you expected, and what happened.
- **Found a security problem?** Do not open a public issue — see [SECURITY.md](SECURITY.md).
- **Planning something large?** Open an issue first so we can agree on the approach before you spend time on it.
- **Small fix?** Just send the PR. Typos, broken links and clearer error messages need no discussion.

## Development setup

You need Go 1.25+, Node 22+, Docker, and [`gow`](https://github.com/mitranim/gow) for auto-reload.

```bash
git clone https://github.com/soorimess/JJE.git
cd JJE

make infra-up                     # Postgres, NATS, MinIO in Docker
cp backend/.env.example backend/.env
make dev                          # all 8 Go services, auto-reloading

# in another shell
make frontend-install
make frontend-dev                 # Vite on :4200
```

Verify before you push:

```bash
make test              # Go unit tests
make vet
make fmt
make frontend-typecheck
```

Integration tests need the whole stack running:

```bash
make up
make test-integration
```

## Project layout

| Path | What lives there |
|------|-----------------|
| `backend/services/<name>/cmd/` | Service entrypoint |
| `backend/services/<name>/internal/handler/` | gRPC or HTTP handlers — transport only |
| `backend/services/<name>/internal/service/` | Business logic |
| `backend/services/<name>/internal/repository/` | SQL access |
| `backend/pkg/` | Code shared across services |
| `backend/proto/` | Protobuf definitions — the source of truth for service contracts |
| `backend/scripts/migrations/` | Numbered SQL migrations |
| `frontend/src/pages/` | One file per route |
| `frontend/src/services/` | Axios API clients |

## Conventions

**Go.** Standard `gofmt`. Handlers translate transport to domain calls and nothing more; put logic in `service/` and SQL in `repository/`. Errors travel as `pkg/errors.AppError` so the gateway can map them to HTTP status codes. Logging is structured — `logger.Log.Infow("what happened", "key", value)`, never `fmt.Println`.

**TypeScript.** No `any`. Types for API payloads go in `src/types/`, one file per domain object. Components stay presentational; API calls belong in `src/services/`.

**Protobuf.** After editing anything in `backend/proto/`, run `make proto` and commit the regenerated `.pb.go` files alongside your change.

**Migrations.** Add a new numbered file — never edit an applied one. Keep them forward-only and idempotent where you can (`IF NOT EXISTS`), because they also run as Postgres init scripts on a fresh volume.

**Commits.** [Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`. Present tense, no trailing period.

```
feat(judge): let the final judge see jury confidence scores
fix(gateway): return 404 instead of 500 for a missing evaluation
```

## Pull requests

1. Branch from `main`.
2. Keep it focused — one concern per PR.
3. Add tests for behaviour changes. Anything in `pkg/` or a `service/` package should be unit-testable without infrastructure.
4. Update the docs when you change behaviour: the relevant README, `.env.example` for new config, and `docs/` for anything architectural.
5. Make sure CI is green.
6. Describe *why*, not just *what*. Link the issue it closes.

Reviews aim to be quick. If a PR sits untouched for a week, feel free to nudge it.

## Adding an example

Examples in [`examples/`](examples/) are how most people learn the scoring model. A good one is self-contained and generic:

- One directory, containing every agent and judge system prompt plus a scenario JSON file.
- No real company names, no proprietary prompts, no personal data.
- Each `expected_info` item asserts exactly one verifiable claim.
- A short note in [`examples/README.md`](examples/README.md) explaining what it demonstrates.

## Things that would genuinely help

The [Roadmap](README.md#roadmap) lists the known gaps. The most impactful right now:

- A provider-adapter layer so non-OpenAI-compatible APIs (Anthropic, Gemini) work without a proxy.
- Encryption for stored LLM API tokens.
- A side-by-side evaluation comparison view.
- Token and cost accounting per evaluation.
