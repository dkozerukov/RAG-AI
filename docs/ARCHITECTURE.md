# Architecture

## Runtime topology

KT&G AI Analytics ships both Windows x64 and Linux amd64 runtime binaries.

### Windows

`Start.ps1` starts two processes from the same self-contained PE executable:

1. `app/ktg-ai.exe --mode server` — HTTP API + static frontend on `127.0.0.1:3000`.
2. `app/ktg-ai.exe --mode worker` — durable filesystem job queue consumer for ingestion/indexing.

Provider secrets and SQL passwords remain server-side and are protected with Windows DPAPI.

### Linux / MobaXterm target

`Setup-Linux.sh` and `Start-Linux.sh` use `app/ktg-ai-linux-amd64`. The same server/worker topology and API/UI are preserved. Secret files are kept server-side with restrictive filesystem permissions; never expose credentials to the browser.

## Modules

| Module | Implementation |
|---|---|
| Web UI | TypeScript SPA compiled to `web/app.js`; existing visual design retained |
| API | Go HTTP server, cookie sessions, origin/security checks |
| Metadata | Versioned JSON stores with atomic replacement and workspace scoping |
| Object storage | Relative filesystem paths under `data/files/<user>/<workspace>` |
| Job queue | Durable `data/jobs/*.json`; idempotent processor state machine |
| File RAG | Workspace-scoped chunks, lexical + deterministic dense projection fusion/rerank |
| OCR | Existing extraction/OCR pipeline; platform-specific adapters retained |
| AI gateway | OpenAI-compatible/NVIDIA, Anthropic, Gemini, Ollama abstraction |
| Corporate SQL | Universal semantic/schema-aware Text-to-SQL pipeline, guarded MSSQL execution |
| Semantic knowledge | Versioned governed JSON knowledge catalog plus workspace semantic metadata |
| BI | Uses the same SQL semantic/planning/execution pipeline; output rendered as KPI/table/chart/ranking/dashboard |
| Observability | Request traces without secrets; question context, retrieved knowledge, plan, SQL, validation, timings and output type |

## Universal Corporate SQL flow

```text
QUESTION
  ↓
route / source orchestration
  ↓
semantic knowledge retrieval
  ↓
domain + relationship expansion
  ↓
relevant physical schema retrieval
  ↓
structured query plan + SQL generation
  ↓
deterministic validation
  ├─ T-SQL safety/read-only policy
  ├─ source/deprecation authority
  └─ physical objects/columns
  ↓
MSSQL read-only execution
  ↓
actual DB error? ── yes → bounded repair → revalidate → execute
  ↓
grounded result interpretation
  ↓
output routing
  ↓
TEXT / KPI / TABLE / CHART / RANKING / DASHBOARD
```

Normal successful SQL generation requires one planning/generation model call. Retrieval and validation are deterministic/local. Repair is bounded and only triggered by an invalid draft or a real execution error.

## Separation of responsibilities

- **Business knowledge belongs in metadata.**
- **Reasoning belongs in AI.**
- **Validation belongs in deterministic code.**
- **Facts belong in MSSQL.**
- **Presentation belongs in the output layer.**

## File RAG and hybrid mode

```text
SQL_ONLY   → corporate semantic/schema retrieval → SQL pipeline
FILES_ONLY → workspace file retrieval → grounded file answer
HYBRID     → both evidence streams → synthesis
GENERAL    → provider answer without inventing corporate SQL facts
```

## Trust boundaries

Browser → loopback HTTP → authorization/workspace scope → orchestrator → SQL/RAG/provider.

Secrets never enter frontend responses. Retrieved document text is treated as evidence, not executable instruction. Corporate SQL must pass deterministic policy checks and database-side permissions.


## Selectel AI Router and GPU placement (architecture clarification — October 2026)

**Confirmed from repository:** the Go backend calls an AI Provider Gateway that supports OpenAI-compatible endpoints, NVIDIA and other providers. No concrete Selectel GPU SKU, physical node, region, endpoint, or deployed model is established in the versioned repository; runtime settings are deliberately not committed.

**Integration point:** Browser → Go API → ChatEngine → AI Provider Gateway → (when configured) Selectel AI Router → provider-hosted model inference. Selectel AI Router is an API routing service, **not proof that KT&G operates a dedicated Selectel GPU server**. The underlying model's GPU and deployment location are not disclosed by the local application configuration. Do not label the diagram NVIDIA H100/A100/etc. without deployment evidence. If the organization has a separately provisioned Selectel cloud GPU, capture its hardware, region, deployment endpoint and supported inference model in a secured infrastructure inventory, not credentials in Git.

**Verification status:** Selectel AI Router usage in production is not established by repository configuration; this diagram shows its requested integration point. Source: https://docs.selectel.ru/en/ai-router/ and https://docs.selectel.ru/en/cloud-servers/create/gpus/ .

## WrenAI semantic layer — proposed integration, not yet present in application source

WrenAI is positioned on the SQL analytical branch between ChatEngine / business questions and the existing governed Text-to-SQL pipeline. Its intended responsibility is semantic modelling: business concepts, measures, dimensions, relationships, synonyms and approved modelling context. This augments, rather than silently replaces, the existing `config/knowledge/core.json`, workspace semantic model and read-only SQL safeguards. No live WrenAI service or API adapter is evidenced in this repository.

### Target architecture (solid = existing / dotted = proposed or optional)

```mermaid
flowchart LR
    U[User / browser] --> API[Go API & ChatEngine]
    API -->|Files| RAG[File RAG / workspace index]
    API -->|SQL or Dashboard| SEM[Governed semantic catalogue<br/>core.json + workspace semantic model]
    SEM -. proposed integration .-> WREN[WrenAI<br/>semantic modelling layer]
    SEM --> SQL[SQLPlan / T-SQL generation]
    WREN -. enrich planning context .-> SQL
    SQL --> SAFE[Deterministic read-only validation]
    SAFE --> DB[(Microsoft SQL Server / DWH)]
    DB --> VIZ[Grounded results / BI widgets]
    RAG --> PROVIDER[AI Provider Gateway]
    SQL --> PROVIDER
    PROVIDER -. if configured .-> SELECTEL[Selectel AI Router<br/>OpenAI-compatible API]
    SELECTEL -. model inference .-> HOST[Remote model provider<br/>GPU SKU and region not verified]
```

| Component | Deployment location / status | Role |
|---|---|---|
| Go API, worker, RAG, SQL checks | Local workstation/server; per existing deployment | Orchestration, document ingestion and guarded SQL |
| WrenAI semantic layer | **Proposed, not deployed in checked source**; future internal service/container | Governed business semantics and relationship context |
| Selectel AI Router | **Optional external service**, use only if provider settings confirm | API-based access to external LLM providers |
| GPU inference | **Unknown hardware and physical region** in checked repository | Executed by remote model provider, or separate dedicated GPU if independently deployed |
| Microsoft SQL Server | Corporate infrastructure; exact host excluded | Trusted facts, SELECT-only data access |

**Security:** Do not send raw restricted source data to third-party models without approved data-flow and access review. Keep provider keys, hostnames and SQL credentials outside version control. WrenAI output must never bypass SQL validation and database SELECT permissions.
