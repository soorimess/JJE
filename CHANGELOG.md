# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] — 2026-08-02

First public release. JJE was developed internally and is published here as open source.

### Added

- **Multi-judge evaluation** — jury judges vote per expected-info item with confidence and reasoning; a final judge arbitrates and may overrule the majority.
- **Agents and chains** — evaluate a single agent or a multi-agent pipeline built in a drag-and-drop flow editor.
- **LLM Providers** — named endpoints with default sampling parameters (`temperature`, `top_p`, `max_tokens`, `top_k`, `frequency_penalty`, `repetition_penalty`, `presence_penalty`), overridable per agent and per judge. Unset parameters are omitted from the request rather than zero-filled.
- **Scenarios** — build them in the UI or upload JSON; stored in MinIO, full UTF-8 support end to end.
- **Judge Panels** — reusable sets of jury judges plus one final judge, required for every evaluation.
- **Results** — per-test-case scores, per-claim breakdown, every jury vote with its reasoning, and error logs for failed cases.
- **Auth** — JWT with email/password, plus optional LDAP / Active Directory login in both direct-bind and service-account modes.
- **Backend** — 8 Go services over gRPC behind a Gin REST gateway, with NATS JetStream for async evaluation and a bounded worker pool for parallel test-case execution.
- **Frontend** — React 19 + TypeScript + Vite SPA with runtime API-URL injection, so one image works across environments.
- **Deployment** — single monorepo Docker image containing all 8 binaries, selected by entrypoint override; Docker Compose stack for the whole system.
- **Examples** — two complete, ready-to-run setups: a content guardrail agent and a two-agent sport-advice chain.

### Security

- Services refuse to start with the placeholder `JWT_SECRET` when `APP_ENV=production`, and warn about it in development.
- CORS origins are configurable via `CORS_ALLOWED_ORIGINS` instead of being hardcoded to `*`. Wildcard mode now correctly disables credentialed requests, which browsers reject when paired with `*`.
- Backend containers run as a non-root user.

[Unreleased]: https://github.com/soorimess/JJE/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/soorimess/JJE/releases/tag/v0.1.0
