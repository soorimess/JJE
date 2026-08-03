# JJE Platform - Architecture Design

## Overview

JJE (Judge, Jury, Executioner) is a platform for evaluating LLM-based agents and chains of agents using a multi-judge jury voting system. Users register agents backed by any OpenAI-compatible LLM, define test scenarios with expected outcomes, assemble judge panels (a group of jury judges + a final judge), and run evaluations that produce detailed, per-item scoring with full reasoning traces.

---

## 1. High-Level Architecture

```mermaid
flowchart TB
    subgraph Users
        U[Platform Users]
    end

    subgraph Platform["JJE Platform"]
        UI[Web UI — React SPA]
        GW[API Gateway — Go / Gin / REST]
        subgraph Services["Go Microservices — gRPC"]
            AS[Agent Service]
            JS[Judge Service]
            ES[Evaluation Service]
            TS[Test Service]
            RS[Result Service]
            AUTH[Auth Service]
        end
        EW[Eval Worker — NATS Consumer]
        DB[(PostgreSQL)]
        OBJ[(MinIO — Object Storage)]
        Q[NATS JetStream]
    end

    subgraph External["External LLM Endpoints"]
        TA[Tested Agents]
        JA[Jury Judges]
        FJ[Final Judge]
    end

    U --> UI
    UI --> GW
    GW -->|gRPC| AS & JS & ES & TS & RS & AUTH
    AS & JS & TS & RS & ES --> DB
    TS --> OBJ
    ES --> Q
    Q --> EW
    EW -->|gRPC| AS & JS & TS & RS
    EW --> TA
    EW --> JA
    EW --> FJ
```

---

## 2. Container Diagram (C4 Level 2)

```mermaid
flowchart TB
    subgraph Users
        PU[Platform User<br/>Registers agents, manages scenarios,<br/>configures judge panels, runs evaluations]
    end

    subgraph Platform["JJE Platform"]
        subgraph Frontend
            WA[React SPA<br/>Vite + TypeScript<br/>User interface for all<br/>platform operations]
        end

        subgraph APILayer["API Layer"]
            API[API Gateway<br/>Go — Gin REST<br/>Auth middleware, routing,<br/>validation, CORS]
        end

        subgraph CoreServices["Core Services — Go gRPC"]
            AUTH[Auth Service :50051<br/>JWT + LDAP authentication]
            AS[Agent Service :50052<br/>Agent & Chain CRUD<br/>LLM Provider resolution]
            TS[Test Service :50053<br/>Scenario CRUD, test case parsing<br/>MinIO file management]
            ES[Evaluation Service :50054<br/>Evaluation lifecycle<br/>NATS task publishing]
            JS[Judge Service :50055<br/>Judge CRUD, Judge Panel CRUD<br/>Jury voting & final judgement]
            RS[Result Service :50056<br/>Score storage & retrieval]
        end

        subgraph Workers["Worker Layer"]
            TQ[NATS JetStream<br/>eval.single / eval.chain]
            EW[Eval Worker<br/>Go — parallel goroutines<br/>Executes evaluations]
        end

        subgraph DataLayer["Data Layer"]
            PG[(PostgreSQL<br/>All entities & results)]
            S3[(MinIO<br/>Scenario JSON files)]
        end
    end

    subgraph External["External LLM Services"]
        TEA[Tested Agent Endpoints<br/>Any OpenAI-compatible LLM]
        JAS[Jury Judge Endpoints<br/>Multiple jury LLMs]
        FJS[Final Judge Endpoint<br/>Arbitration LLM]
    end

    PU --> WA
    WA --> API

    API --> AUTH
    API --> AS
    API --> TS
    API --> ES
    API --> JS
    API --> RS

    AUTH & AS & JS --> PG
    TS --> PG & S3
    ES --> PG & TQ
    RS --> PG

    TQ --> EW
    EW --> TEA & JAS & FJS
    EW -->|gRPC| AS & JS & TS & RS
```

---

## 3. Data Flow Diagrams

### 3.1 Agent Registration Flow

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant UI as React SPA
    participant API as API Gateway
    participant AS as Agent Service
    participant DB as PostgreSQL

    User->>UI: Navigate to Agent form
    User->>UI: Select LLM Provider, enter name,<br/>system prompt, model, optional<br/>parameter overrides
    UI->>API: POST /api/agents
    API->>API: Validate JWT
    API->>AS: gRPC CreateAgent
    AS->>DB: INSERT agent (with llm_provider_id,<br/>parameter overrides)
    DB-->>AS: Agent ID
    AS-->>API: AgentResponse
    API-->>UI: JSON response
    UI-->>User: Display registered agent
```

### 3.2 Scenario Creation Flow

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant UI as React SPA
    participant API as API Gateway
    participant TS as Test Service
    participant DB as PostgreSQL
    participant S3 as MinIO

    alt Create from UI
        User->>UI: Add questions & expected info<br/>using scenario builder
        UI->>UI: Build JSON array, base64-encode
    else Upload JSON
        User->>UI: Upload .json scenario file
        UI->>UI: Read file, base64-encode
    end

    UI->>API: POST /api/scenarios {name, file_content}
    API->>API: Decode base64
    API->>TS: gRPC CreateScenario (name, bytes)
    TS->>TS: Validate JSON structure
    TS->>S3: Upload user-scenarios/{userId}/{id}.json
    TS->>DB: INSERT scenario row (minio_object_key)
    TS-->>API: ScenarioResponse
    API-->>UI: JSON response
    UI-->>User: Scenario saved
```

### 3.3 Single Agent Evaluation Flow

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant UI as React SPA
    participant API as API Gateway
    participant ES as Evaluation Service
    participant TS as Test Service
    participant TQ as NATS JetStream
    participant EW as Eval Worker
    participant TA as Tested Agent
    participant JS as Judge Service
    participant RS as Result Service
    participant DB as Database

    User->>UI: Select agent, scenario, judge panel
    UI->>API: POST /api/evaluations
    API->>ES: gRPC CreateEvaluation
    ES->>ES: Validate judge_panel_id required
    ES->>TS: Load scenario (by ID or parse file)
    TS->>TS: Create test cases in DB
    ES->>DB: INSERT evaluation (status=PENDING)
    ES->>TQ: Publish eval.single task
    TQ-->>API: Evaluation ID
    API-->>UI: Evaluation started

    Note over EW: Async Processing

    TQ->>EW: Dequeue task
    EW->>EW: Load agent (resolve LLM provider)

    loop For each test case (parallel worker pool)
        EW->>TA: Send input prompt<br/>(with LLM params: temp, top_p,<br/>max_tokens, top_k, freq/rep/pres penalty)
        TA-->>EW: Agent response

        EW->>JS: JudgeBatch (response, expected_info,<br/>judge_panel_id)
        JS->>JS: Load panel juries + final judge
        JS->>JS: Resolve LLM provider per judge

        par For each expected_info item
            loop For each jury judge (parallel)
                JS->>JS: Call jury LLM<br/>(vote: pass/fail + confidence)
            end
            JS->>JS: Call final judge LLM<br/>(aggregate votes → final decision)
        end
        JS-->>EW: BatchItemResults (scores + reasoning)
    end

    EW->>RS: StoreResult (all score details)
    RS->>DB: INSERT evaluation_results + score_details
    EW->>ES: UpdateStatus → COMPLETED
```

### 3.4 Chain of Agents Evaluation Flow

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant UI as React SPA
    participant API as API Gateway
    participant ES as Evaluation Service
    participant TQ as NATS JetStream
    participant EW as Eval Worker
    participant A1 as Agent 1
    participant A2 as Agent 2
    participant AN as Agent N
    participant JS as Judge Service
    participant RS as Result Service
    participant DB as Database

    User->>UI: Define chain (visual flow builder),<br/>select scenario & judge panel
    UI->>API: POST /api/evaluations (type=chain)
    API->>ES: gRPC CreateEvaluation
    ES->>TQ: Publish eval.chain task
    TQ-->>UI: Evaluation started

    Note over EW: Chain Execution

    TQ->>EW: Dequeue chain task

    loop For each test case
        EW->>A1: Input scenario prompt
        A1-->>EW: Response 1
        EW->>A2: Response 1 as input
        A2-->>EW: Response 2
        EW->>AN: Response N-1 as input
        AN-->>EW: Final response

        Note over EW: Evaluate final chain output

        EW->>JS: JudgeBatch (final response,<br/>expected_info, judge_panel_id)
        JS-->>EW: Scores + reasoning
    end

    EW->>RS: Store chain results
    EW->>ES: UpdateStatus → COMPLETED
```

---

## 4. Judge Voting System

```mermaid
flowchart TB
    subgraph Input
        TR[Agent Response]
        EI[Expected Info Items<br/>with Max Scores]
    end

    subgraph JuryPanel["Jury Judges (from Judge Panel)"]
        J1[Jury 1<br/>Vote: pass/fail<br/>+ confidence + reasoning]
        J2[Jury 2<br/>Vote: pass/fail<br/>+ confidence + reasoning]
        JN[Jury N<br/>Vote: pass/fail<br/>+ confidence + reasoning]
    end

    subgraph FinalDecision["Final Judge (from Judge Panel)"]
        FJ[Final Judge<br/>Reviews all jury votes<br/>+ original context<br/>Makes final pass/fail decision<br/>+ detailed reasoning]
    end

    subgraph Output
        SC[Score Assignment<br/>Award or deny points<br/>per expected_info item]
        DR[Detailed Result<br/>Per-item pass/fail, reasoning,<br/>jury vote breakdown,<br/>final judge name & reasoning]
    end

    TR --> J1 & J2 & JN
    EI --> J1 & J2 & JN

    J1 & J2 & JN --> FJ
    TR --> FJ
    EI --> FJ

    FJ --> SC
    FJ --> DR
```

**Key rules:**
- Judge Panels are **required** for evaluations — no fallback or default jury logic exists.
- Each Judge Panel consists of 1+ jury judges and exactly 1 final judge.
- Jury judges vote in parallel on each expected info item.
- The final judge receives all jury votes, the original agent response, and the expected info, then makes the final pass/fail decision.
- Each judge's LLM parameters are resolved from its linked LLM Provider (with optional per-judge overrides).

---

## 5. Data Model (Entity Relationship)

```mermaid
erDiagram
    USER ||--o{ AGENT : registers
    USER ||--o{ JUDGE : creates
    USER ||--o{ EVALUATION : creates
    USER ||--o{ LLM_PROVIDER : configures
    USER ||--o{ JUDGE_PANEL : creates
    USER ||--o{ SCENARIO : creates
    USER ||--o{ AGENT_CHAIN : defines
    LLM_PROVIDER ||--o{ AGENT : used_by
    LLM_PROVIDER ||--o{ JUDGE : used_by
    AGENT ||--o{ AGENT_CHAIN_MEMBER : belongs_to
    AGENT_CHAIN ||--o{ AGENT_CHAIN_MEMBER : contains
    AGENT_CHAIN ||--o{ EVALUATION : tested_by
    JUDGE_PANEL ||--o{ JUDGE_PANEL_JURY : contains
    JUDGE ||--o{ JUDGE_PANEL_JURY : member_of
    JUDGE ||--o{ JUDGE_PANEL : final_judge_of
    JUDGE_PANEL ||--o{ EVALUATION : used_by
    SCENARIO ||--o{ EVALUATION : used_by
    EVALUATION ||--o{ TEST_CASE : contains
    TEST_CASE ||--o{ EXPECTED_INFO : has
    EVALUATION ||--o{ EVALUATION_RESULT : produces
    EXPECTED_INFO ||--o{ SCORE_DETAIL : scored_in

    USER {
        uuid id PK
        string email
        string password_hash
        string name
        timestamp created_at
        timestamp updated_at
    }

    LLM_PROVIDER {
        uuid id PK
        uuid user_id FK
        string name
        string base_url
        string api_token
        boolean openai_compatible
        int timeout_seconds
        float default_temperature
        float default_top_p
        int default_max_tokens
        float default_frequency_penalty
        int default_top_k
        float default_repetition_penalty
        float default_presence_penalty
        timestamp created_at
        timestamp updated_at
    }

    AGENT {
        uuid id PK
        uuid user_id FK
        uuid llm_provider_id FK
        string name
        string llm_address
        string model
        text system_prompt
        json config
        int timeout_seconds
        float temperature
        float top_p
        int max_tokens
        float frequency_penalty
        int top_k
        float repetition_penalty
        float presence_penalty
        timestamp created_at
        timestamp updated_at
    }

    AGENT_CHAIN {
        uuid id PK
        uuid user_id FK
        string name
        text description
        timestamp created_at
        timestamp updated_at
    }

    AGENT_CHAIN_MEMBER {
        uuid chain_id FK
        uuid agent_id FK
        int position
    }

    JUDGE {
        uuid id PK
        uuid user_id FK
        uuid llm_provider_id FK
        string name
        enum role "jury | final"
        string endpoint
        string model
        string token
        text system_prompt
        json config
        boolean openai_compatible
        int timeout_seconds
        float temperature
        float top_p
        int max_tokens
        float frequency_penalty
        int top_k
        float repetition_penalty
        float presence_penalty
        timestamp created_at
        timestamp updated_at
    }

    JUDGE_PANEL {
        uuid id PK
        uuid user_id FK
        string name
        uuid final_judge_id FK
        timestamp created_at
        timestamp updated_at
    }

    JUDGE_PANEL_JURY {
        uuid panel_id FK
        uuid judge_id FK
    }

    SCENARIO {
        uuid id PK
        uuid user_id FK
        string name
        string minio_object_key
        timestamp created_at
        timestamp updated_at
    }

    EVALUATION {
        uuid id PK
        uuid user_id FK
        uuid agent_id FK
        uuid chain_id FK
        uuid judge_panel_id FK
        uuid scenario_id FK
        enum type "single_agent | chain"
        enum status "pending | running | completed | failed"
        timestamp created_at
        timestamp updated_at
        timestamp completed_at
    }

    TEST_CASE {
        uuid id PK
        uuid evaluation_id FK
        text input_prompt
        int sequence_order
    }

    EXPECTED_INFO {
        uuid id PK
        uuid test_case_id FK
        uuid agent_id FK
        text info_description
        int max_score
    }

    EVALUATION_RESULT {
        uuid id PK
        uuid evaluation_id FK
        int total_score
        int max_possible_score
        json summary
        timestamp created_at
    }

    SCORE_DETAIL {
        uuid id PK
        uuid result_id FK
        uuid expected_info_id FK
        string expected_info_description
        int max_score
        boolean passed
        int score_awarded
        text judge_reasoning
        json vote_breakdown
        text input_prompt
        text agent_response
        text error_log
    }
```

---

## 6. LLM Parameter Resolution

LLM parameters flow through a layered override system:

```
LLM Provider Defaults  →  Agent/Judge Overrides  →  LLM API Call
```

| Parameter | Type | Description |
|-----------|------|-------------|
| `temperature` | float | Sampling temperature |
| `top_p` | float | Nucleus sampling |
| `max_tokens` | int | Maximum response tokens |
| `top_k` | int | Top-K sampling |
| `frequency_penalty` | float | Frequency penalty |
| `repetition_penalty` | float | Repetition penalty |
| `presence_penalty` | float | Presence penalty |

**Resolution rules:**
1. If an agent/judge has an explicit override for a parameter, that value is used.
2. Otherwise, the linked LLM Provider's default value is used.
3. If neither is set (null/zero), the parameter is **omitted** from the LLM API request, letting the model use its own defaults.
4. Parameters unsupported by a particular LLM are sent with `omitempty` JSON tags — the LLM simply ignores unknown fields.

---

## 7. Component Interaction Overview

```mermaid
flowchart LR
    subgraph UI["React SPA"]
        Login[Login / Register]
        Dashboard[Dashboard]
        Providers[LLM Providers]
        Agents[Agents & Chains]
        Judges[Judges & Panels]
        Scenarios[Scenarios]
        Evals[Evaluations]
        Results[Results]
    end

    subgraph APILayer["API Gateway — Gin REST :8080"]
        AuthAPI[Auth Routes]
        ProviderAPI[Provider Routes]
        AgentAPI[Agent Routes]
        JudgeAPI[Judge Routes]
        ScenarioAPI[Scenario Routes]
        EvalAPI[Evaluation Routes]
        ResultAPI[Result Routes]
    end

    subgraph Services["gRPC Services"]
        AuthSvc[Auth :50051]
        AgentSvc[Agent :50052]
        TestSvc[Test :50053]
        EvalSvc[Eval :50054]
        JudgeSvc[Judge :50055]
        ResultSvc[Result :50056]
    end

    subgraph Infra["Infrastructure"]
        Queue[(NATS JetStream)]
        Storage[(MinIO)]
        Database[(PostgreSQL)]
    end

    Login --> AuthAPI -->|gRPC| AuthSvc
    Dashboard & Providers --> ProviderAPI -->|gRPC| AgentSvc
    Agents --> AgentAPI -->|gRPC| AgentSvc
    Judges --> JudgeAPI -->|gRPC| JudgeSvc
    Scenarios --> ScenarioAPI -->|gRPC| TestSvc
    Evals --> EvalAPI -->|gRPC| EvalSvc
    Results --> ResultAPI -->|gRPC| ResultSvc

    AuthSvc & AgentSvc & JudgeSvc & EvalSvc & ResultSvc --> Database
    TestSvc --> Database & Storage
    EvalSvc --> Queue
```

---

## 8. Deployment Architecture

```mermaid
flowchart TB
    subgraph Internet
        Users[Users]
    end

    subgraph Cluster["Kubernetes / Docker Compose"]
        subgraph Edge["Edge"]
            LB[Load Balancer / Ingress]
        end

        subgraph WebTier["Web Tier"]
            W1[Nginx + React SPA]
        end

        subgraph APITier["API Tier"]
            GW1[API Gateway :8080]
        end

        subgraph ServiceTier["Service Tier — Go gRPC"]
            S1[Auth :50051]
            S2[Agent :50052]
            S3s[Test :50053]
            S4[Evaluation :50054]
            S5[Judge :50055]
            S6[Result :50056]
        end

        subgraph WorkerTier["Worker Tier"]
            WK1[Eval Worker 1]
            WK2[Eval Worker 2]
            WK3[Eval Worker N]
        end

        subgraph DataTier["Data Tier"]
            PG[(PostgreSQL)]
            NATS[(NATS JetStream)]
            MINIO[(MinIO)]
        end
    end

    subgraph LLMs["External LLM Providers"]
        LLM1[OpenAI-compatible endpoints]
        LLM2[Self-hosted models]
        LLM3[Any HTTP LLM API]
    end

    Users --> LB --> W1
    W1 --> GW1
    GW1 --> S1 & S2 & S3s & S4 & S5 & S6
    S1 & S2 & S3s & S4 & S5 & S6 --> PG
    S3s --> MINIO
    S4 --> NATS
    NATS --> WK1 & WK2 & WK3
    WK1 & WK2 & WK3 --> LLM1 & LLM2 & LLM3
    WK1 & WK2 & WK3 --> PG
```

**Monorepo Docker image:** A single `Dockerfile` builds all 8 Go service binaries into one image. Each container/pod overrides the `entrypoint` to select which binary to run. Eval workers can be scaled horizontally for parallel evaluation processing.

---

## 9. Test Case & Scoring Data Structures

```mermaid
classDiagram
    class Scenario {
        +string ID
        +string Name
        +string MinioObjectKey
        +[]ScenarioQuestion Questions
    }

    class ScenarioQuestion {
        +string Input
        +[]ExpectedInfoWithScore ExpectedInfo
    }

    class ExpectedInfoWithScore {
        +string Info
        +int Score
        +string AgentID (optional, for chains)
    }

    class EvaluationResult {
        +string ID
        +string EvaluationID
        +int TotalScore
        +int MaxPossibleScore
        +float64 Percentage
        +[]ScoreDetail Details
    }

    class ScoreDetail {
        +string ExpectedInfoID
        +string ExpectedInfoDescription
        +int MaxScore
        +bool Passed
        +int ScoreAwarded
        +string JudgeReasoning
        +string InputPrompt
        +string AgentResponse
        +string ErrorLog
        +[]JuryVote Votes
    }

    class JuryVote {
        +string JudgeID
        +string JudgeName
        +bool Vote
        +float64 Confidence
        +string Reasoning
    }

    Scenario "1" --> "*" ScenarioQuestion
    ScenarioQuestion "1" --> "*" ExpectedInfoWithScore
    EvaluationResult "1" --> "*" ScoreDetail
    ScoreDetail "1" --> "*" JuryVote
```

---

## 10. Scenario JSON Format

Scenarios are stored as JSON files in MinIO. Whether created via the UI builder or uploaded as a file, they follow this structure:

```json
[
  {
    "input": "What is the capital of France?",
    "expected_info_with_score": [
      { "info": "The capital is Paris", "score": 10 },
      { "info": "Located in northern France", "score": 5 }
    ]
  },
  {
    "input": "Explain photosynthesis briefly.",
    "expected_info_with_score": [
      { "info": "Converts sunlight to energy", "score": 10 },
      { "info": "Produces oxygen", "score": 5 },
      { "info": "Occurs in chloroplasts", "score": 5 }
    ]
  }
]
```

For chain evaluations, each `expected_info_with_score` item can optionally include `"agent_id"` to scope the expectation to a specific agent in the chain.

---

## 11. Technology Stack

| Layer | Technology | Details |
|-------|-----------|---------|
| **Frontend** | React 19 + TypeScript + Vite 6 | SPA with react-router-dom v7, Axios, React Flow for visual chain builder |
| **API Gateway** | Go — Gin framework | REST API, JWT middleware, CORS, routes to all gRPC services |
| **Microservices** | Go 1.25 — gRPC | 6 domain services + 1 async worker + 1 gateway |
| **Inter-service** | gRPC + Protocol Buffers | Typed service contracts in `proto/` directory |
| **Task Queue** | NATS JetStream | Async evaluation processing (subjects: `eval.single`, `eval.chain`) |
| **Database** | PostgreSQL 16 | All entities, results, schema migrations |
| **Object Storage** | MinIO (S3-compatible) | Scenario JSON file storage |
| **Authentication** | JWT + optional LDAP | AD direct-bind with auto-provisioning |
| **LLM Client** | Custom Go HTTP client | OpenAI-compatible chat completions API |
| **Configuration** | Viper | `.env` files + OS environment variables |
| **Logging** | Zap | Structured JSON logging |
| **Containerization** | Docker | Monorepo multi-binary image |
| **Orchestration** | Docker Compose / Kubernetes | Helm charts and Kustomize overlays supported |

---

## 12. Key Architectural Decisions

1. **Monorepo backend** — All Go services share `pkg/` packages (config, database, errors, JWT, LLM client, storage, queue, worker pool, retry) while maintaining clear service boundaries.

2. **Monorepo Docker image** — Single build produces all binaries; deployments select which binary to run via entrypoint override. Simplifies CI/CD and ensures version consistency.

3. **No Redis** — NATS JetStream handles all async messaging. No cache layer is needed.

4. **Judge Panel enforcement** — No implicit fallback judges. Users must explicitly create a Judge Panel and select it when creating an evaluation.

5. **LLM parameter layering** — Provider defaults → agent/judge overrides → `omitempty` for unset values. Ensures maximum flexibility without breaking LLMs that don't support certain parameters.

6. **Parallel evaluation** — Eval workers use a bounded goroutine worker pool (`pkg/workerpool`) to process test cases in parallel. Multiple eval workers can run concurrently for horizontal scaling.

7. **MinIO for scenarios** — Scenario content lives in MinIO (not PostgreSQL), keeping the database lean. The DB stores only metadata and the MinIO object key.

8. **Frontend runtime config** — Production builds inject `API_URL` via `docker-entrypoint.sh` → `env.js` at container startup, requiring no rebuild to change the backend URL.

9. **UTF-8 safe encoding** — File uploads use `ArrayBuffer` → binary string → `btoa()` to correctly handle multi-byte characters (e.g., Persian, Arabic, CJK) in scenario files.
