# Security Policy

## Reporting a vulnerability

**Please do not open a public issue for security problems.**

Report privately through GitHub: go to the [Security tab](https://github.com/soorimess/JJE/security/advisories/new) and open a draft security advisory. That channel is private between you and the maintainers.

Please include:

- What the issue is and roughly how bad you think it is
- Steps to reproduce, or a proof of concept
- Which version or commit you tested
- Anything you already know about a fix

You can expect an acknowledgement within a few days and an assessment within two weeks. Fixes ship as soon as they are ready; you will be credited in the advisory unless you would rather not be.

## Supported versions

JJE is pre-1.0. Only the latest release on `main` receives security fixes.

## Known limitations

These are documented design gaps in the current release, not vulnerabilities. They are listed so nobody deploys JJE assuming otherwise.

| Area | Current state |
|------|--------------|
| Registration | `POST /api/auth/register` is public with no approval or rate limit |
| LLM API tokens | Stored unencrypted in the `llm_providers.api_token` column; protection relies on database-level encryption at rest |
| Internal gRPC | No TLS between services; assumes a trusted network or pod-to-pod traffic |
| Authorization | No roles or permissions — every authenticated user can read and modify every resource |
| Rate limiting | None at the API gateway |
| Default credentials | The Postgres, MinIO and JWT values in `docker-compose.yml` are development placeholders |

Setting `APP_ENV=production` makes the services refuse to start with the placeholder JWT secret. It does not address the rest of this table.

## Hardening checklist

Before exposing an instance beyond localhost:

- [ ] Generate a real `JWT_SECRET` (`openssl rand -base64 48`) and set `APP_ENV=production`
- [ ] Replace the Postgres and MinIO credentials
- [ ] Set `CORS_ALLOWED_ORIGINS` to your actual frontend origin — never `*`
- [ ] Terminate TLS in front of the API gateway
- [ ] Block or gate `/api/auth/register`
- [ ] Enable encryption at rest on the database
- [ ] Keep the gRPC ports (50051–50056) off any public interface
