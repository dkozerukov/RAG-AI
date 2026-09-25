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
