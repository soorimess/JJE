# JJE Frontend

React 19 + TypeScript + Vite 6 SPA for [JJE](../README.md).

New here? Start at the [root README](../README.md) — `make up` from the repository root runs the frontend, the backend and the infrastructure together. This document covers frontend development on its own.

## Quick start

Requires Node 22+ and a JJE backend running on `http://localhost:8080`.

```bash
npm install
npm run dev
```

The dev server listens on `http://localhost:4200` and proxies `/api` to the backend.

## Build

```bash
npm run build        # development build
npm run build:prod   # production build
npx tsc --noEmit     # type-check only
```

Output goes to `dist/`.

## Docker

```bash
docker build -t jje-frontend .
docker run -p 3000:80 -e API_URL=http://localhost:8080/api jje-frontend
```

`docker-entrypoint.sh` regenerates `env.js` from `API_URL` at container startup, so the same image works across environments without a rebuild.

`API_URL` is resolved by the **browser**, not by Docker's internal DNS. Inside Compose it must be an address the host can reach — `http://localhost:8080/api`, not `http://api-gateway:8080/api`.

## Configuration

| Environment | API routing |
|-------------|-------------|
| **Development** | Vite proxies `/api` to `http://127.0.0.1:8080` (see `vite.config.ts`) |
| **Production** | `docker-entrypoint.sh` writes `env.js` from `API_URL`; Nginx serves the static build |

If you point the SPA at a backend on a different origin, add that origin to the gateway's `CORS_ALLOWED_ORIGINS`.

## Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| `react` | ^19.0.0 | UI framework |
| `react-dom` | ^19.0.0 | DOM rendering |
| `react-router-dom` | ^7.1.0 | Client-side routing |
| `axios` | ^1.7.0 | HTTP client |
| `@xyflow/react` | ^12.10.2 | Visual chain builder (drag-and-drop flow graphs) |
| `typescript` | ~5.6.0 | Type safety |
| `vite` | ^6.0.0 | Build tool & dev server |

## Features

### Authentication
- Email/password login and registration
- LDAP/Active Directory login (when backend LDAP is enabled)
- JWT token management with auto-logout on 401

### Dashboard
- Overview statistics: agents, chains, evaluations, judges, LLM providers, judge panels, scenarios
- Recent evaluations with status and quick navigation

### LLM Providers
- CRUD for LLM provider configurations (base URL, API token, OpenAI compatibility, timeout)
- Default LLM parameters per provider: temperature, top_p, max_tokens, top_k, frequency_penalty, repetition_penalty, presence_penalty
- Used as base configuration for agents and judges

### Agents
- CRUD with LLM Provider selector
- LLM model fetcher (queries provider endpoint for available models)
- System prompt editor
- Parameter overrides — provider defaults shown as gray placeholders; explicit overrides appear as regular values
- All parameters support full float precision

### Agent Chains
- Visual drag-and-drop chain builder using React Flow
- Add agents as nodes, reorder by drawing connection arrows between them
- Duplicate/remove agents from the chain
- Chain description field

### Judges
- CRUD for jury judges and final judges
- LLM Provider selector with parameter overrides (same pattern as agents)
- Role selection: Jury or Final
- System prompt editor for judge behavior

### Judge Panels
- Create reusable judge panels: select multiple jury judges + one final judge
- Name and manage panels for use in evaluations
- Required for every evaluation — no fallback logic

### Scenarios
- **Create from scratch** — UI builder with questions and expected info (description + score per item)
- **Upload JSON** — drag-and-drop `.json` file upload
- **Inline editing** — expand any scenario to view/edit questions, add/remove questions and expected info items
- Full UTF-8 support (Persian, Arabic, CJK characters)
- Stored as JSON in MinIO via the backend

### Evaluations
- Create evaluations: select agent (or chain), saved scenario (or upload new file), judge panel
- Type selection: single agent or chain evaluation
- Real-time status tracking: pending → running → completed/failed
- Judge Panel is required (enforced in UI and backend)

### Results
- Detailed per-test-case results with scores
- Agent response display
- Per-expected-info scoring breakdown
- Jury vote details: judge name, vote (pass/fail), confidence, reasoning
- Final judge name and reasoning
- Error logs for failed test cases

## Project Structure

```
src/
├── main.tsx                      # App entry point
├── App.tsx                       # Router configuration (lazy-loaded pages)
├── context/
│   └── AuthContext.tsx            # Auth state management (JWT, user ID)
├── types/
│   ├── user.ts                   # Auth types
│   ├── agent.ts                  # Agent, Chain, LLMModel types
│   ├── judge.ts                  # Judge types
│   ├── llmProvider.ts            # LLM Provider types
│   ├── judgePanel.ts             # Judge Panel types
│   ├── scenario.ts               # Scenario, Question, ExpectedInfo types
│   ├── evaluation.ts             # Evaluation types
│   └── result.ts                 # Result, ScoreDetail, JuryVote types
├── services/
│   ├── api.ts                    # Shared Axios client (base URL, JWT interceptor)
│   ├── auth.service.ts           # Login, register, LDAP login, token helpers
│   ├── agent.service.ts          # Agent & Chain CRUD, LLM model fetching
│   ├── judge.service.ts          # Judge CRUD, LLM model fetching
│   ├── llmProvider.service.ts    # LLM Provider CRUD
│   ├── judgePanel.service.ts     # Judge Panel CRUD
│   ├── scenario.service.ts       # Scenario CRUD
│   ├── evaluation.service.ts     # Evaluation CRUD
│   └── result.service.ts         # Result fetching
├── components/
│   ├── Layout.tsx / .css         # Sidebar navigation, app layout
│   ├── ProtectedRoute.tsx        # Auth guard (redirects to login)
│   ├── ConfirmDialog.tsx / .css  # Reusable confirmation modal
│   ├── FileUpload.tsx / .css     # JSON file picker with drag-and-drop
│   └── ChainBuilder/
│       ├── ChainBuilder.tsx / .css  # React Flow visual chain editor
│       └── AgentNode.tsx            # Custom node component for chain builder
├── pages/
│   ├── Login.tsx / .css          # Login page
│   ├── Register.tsx / .css       # Registration page
│   ├── Dashboard.tsx / .css      # Dashboard with statistics
│   ├── LLMProviderList.tsx       # LLM Provider listing
│   ├── LLMProviderForm.tsx       # LLM Provider create/edit form
│   ├── AgentList.tsx             # Agent listing with provider name column
│   ├── AgentForm.tsx / .css      # Agent create/edit form
│   ├── ChainList.tsx             # Chain listing
│   ├── ChainForm.tsx / .css      # Chain create/edit with visual builder
│   ├── JudgeList.tsx / .css      # Judge listing (jury + final tables)
│   ├── JudgeForm.tsx             # Judge create/edit form
│   ├── JudgePanelList.tsx        # Judge Panel listing
│   ├── JudgePanelForm.tsx        # Judge Panel create/edit form
│   ├── ScenarioList.tsx          # Scenario list with expand/edit/add/remove
│   ├── ScenarioForm.tsx / .css   # Scenario create (UI builder or JSON upload)
│   ├── EvalList.tsx / .css       # Evaluation listing with status
│   ├── EvalCreate.tsx / .css     # Evaluation creation form
│   ├── ResultList.tsx / .css     # Result listing
│   └── ResultDetail.tsx / .css   # Detailed result view
└── styles/
    └── global.css                # Design system, tables, buttons, utilities
```

## Routes

### Public
| Path | Page |
|------|------|
| `/auth/login` | Login |
| `/auth/register` | Register |

### Protected (requires authentication)
| Path | Page |
|------|------|
| `/dashboard` | Dashboard |
| `/llm-providers` | LLM Provider list |
| `/llm-providers/new` | Create LLM Provider |
| `/llm-providers/edit/:id` | Edit LLM Provider |
| `/agents` | Agent list |
| `/agents/new` | Create Agent |
| `/agents/edit/:id` | Edit Agent |
| `/chains` | Chain list |
| `/chains/new` | Create Chain |
| `/chains/edit/:id` | Edit Chain |
| `/judges` | Judge list |
| `/judges/new` | Create Judge |
| `/judges/edit/:id` | Edit Judge |
| `/judge-panels` | Judge Panel list |
| `/judge-panels/new` | Create Judge Panel |
| `/judge-panels/edit/:id` | Edit Judge Panel |
| `/scenarios` | Scenario list |
| `/scenarios/new` | Create Scenario |
| `/evaluations` | Evaluation list |
| `/evaluations/new` | Create Evaluation |
| `/results` | Result list |
| `/results/:evalId` | Result detail |
