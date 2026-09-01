# ── Build ────────────────────────────────────────────────
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# All 8 service binaries go into one image. Each deployment picks which one
# to run by overriding the entrypoint.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth-service       ./services/auth-service/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/agent-service      ./services/agent-service/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/test-service       ./services/test-service/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/evaluation-service ./services/evaluation-service/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/judge-service      ./services/judge-service/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/result-service     ./services/result-service/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/eval-worker        ./services/eval-worker/cmd/ && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api-gateway        ./services/api-gateway/cmd/

# ── Runtime ──────────────────────────────────────────────
FROM alpine:3.20

# ca-certificates is required for outbound HTTPS calls to LLM endpoints.
RUN apk add --no-cache ca-certificates && \
    adduser -D -u 10001 jje

COPY --from=builder /out/ /bin/

USER 10001

ENTRYPOINT ["/bin/api-gateway"]
