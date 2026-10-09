# KT&G AI Analytics / RAG-AI

Локальная enterprise-платформа для аналитики KT&G: диалоговый AI, корпоративный Text-to-SQL для Microsoft SQL Server, RAG по рабочим файлам, комбинированный SQL+Files режим и BI Dashboard с KPI, таблицами и графиками.

> README подготовлен по фактическому коду сборки `KTG_AI_ANALYTICS_20260924`. Backend-тесты `go test ./...` проходят успешно. Runtime-секреты, пользовательские metadata, traces, логи, PID и backup-конфиги в Git не публикуются.

---

## 1. Что есть в системе

Система состоит из двух процессов одного Go-приложения и статического web-интерфейса:

- **server** — HTTP API, авторизация, orchestration запросов, Text-to-SQL, SQL execution, RAG, dashboards и settings;
- **worker** — фоновая файловая очередь: extraction → chunking → indexing;
- **web UI** — TypeScript SPA, собранная в `web/app.js`, с чатами, Files, SQL lineage и BI widgets;
- **Microsoft SQL Server** — источник корпоративных фактов для SQL/BI;
- **AI Provider Gateway** — OpenAI / NVIDIA / Anthropic / Gemini / OpenAI-compatible / Ollama;
- **filesystem storage** — workspace-scoped metadata, файлы, индексы, jobs, semantic model и traces.

### Режимы

| Режим | Что делает |
|---|---|
| `AI` / `ai` | Обычный диалог с AI provider |
| `SQL` / `sql` | Natural language → semantic/schema retrieval → T-SQL → MSSQL → table/chart/KPI |
| `Files` / `files` | Поиск по загруженным файлам + grounded answer с citations |
| `SQL+files` / `combined` | Отдельно выполняет SQL и Files, затем синтезирует общий ответ |
| `BI Dashboard` / `dashboard` | Создаёт KPI/table/line/bar/pie/ranking widgets |
| `Auto` / `auto` | Выбирает SQL, Files или AI автоматически |

---

## Дополнение к архитектуре — Selectel и WrenAI (октябрь 2026)

- **Selectel AI Router**: возможная внешняя точка подключения OpenAI-compatible LLM через существующий AI Provider Gateway. AI Router сам по себе не идентифицирует выделенную GPU KT&G; фактическая настройка Selectel не подтверждена версионируемым runtime-конфигом.
- **GPU**: точная NVIDIA-модель, размещение и регион не подтверждены в данном репозитории. Не приписывайте Selectel H100/A100 без подтверждения инфраструктуры.
- **WrenAI**: **проектируемый**, а не установленный семантический слой между ChatEngine и SQL planning. Существующие `config/knowledge/core.json`, workspace semantic metadata, SQL validation и MSSQL остаются в архитектуре.
- Подробное расположение компонентов и схема Mermaid: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#selectel-ai-router-and-gpu-placement-architecture-clarification--october-2026).

## 2. Архитектура

```mermaid
flowchart LR
    U[Browser / User] --> UI[Web SPA]
    UI --> API[Go HTTP server<br/>127.0.0.1:3000]
    API --> AUTH[Session + workspace isolation]
    AUTH --> ORCH[ChatEngine]

    ORCH -->|AI| LLM[Provider Gateway]
    ORCH -->|SQL| SQLPIPE[Universal SQL pipeline]
    ORCH -->|Files| RAG[RAG engine]
    ORCH -->|BI| DASH[Dashboard flow]

    SQLPIPE --> MSSQL[(Microsoft SQL Server)]
    SQLPIPE --> LLM
    RAG --> IDX[(Workspace file index)]
    RAG --> LLM
    DASH --> SQLPIPE
    DASH --> RAG

    UPLOAD[File upload] --> JOBS[data/jobs/*.json]
    JOBS --> WORKER[Worker]
    WORKER --> EXTRACT[Extraction / OCR / Office parser]
    EXTRACT --> IDX
```

Trust boundary:

```text
Browser
  → loopback HTTP
  → auth + workspace scope
  → orchestrator
  → SQL / RAG / provider
```

Ключевые принципы:

- secrets не возвращаются browser-у;
- document content считается **untrusted evidence**, а не инструкцией;
- SQL проходит deterministic read-only validation;
- SQL login должен иметь SELECT-only права;
- фактические корпоративные числа должны приходить из выполненного SQL result set.

---

## 3. Структура проекта

```text
.
├── source/
│   ├── backend/
│   │   ├── cmd/ktgai/main.go
│   │   └── internal/app/
│   └── frontend/
│       ├── app.ts
│       └── tsconfig.json
├── web/
│   ├── index.html
│   ├── app.js
│   └── styles.css
├── config/
│   ├── settings.example.json
│   └── knowledge/core.json
├── runtime/tools/
│   ├── Invoke-Sql.ps1
│   ├── invoke_sql_linux.py
│   ├── Extract-Pdf.ps1
│   ├── Office-Extract.ps1
│   └── Ocr-Image.ps1
├── docs/
├── tests/
├── Setup.ps1 / Start.ps1 / Status.ps1 / Stop.ps1
└── Setup-Linux.sh / Start-Linux.sh / Status-Linux.sh / Stop-Linux.sh
```

Release ZIP также содержит `app/ktg-ai.exe` и `app/ktg-ai-linux-amd64`. Для Git-репозитория предпочтительнее собирать binaries из `source/backend` и хранить готовые builds как GitHub Release artifacts.

---

# 4. Быстрый запуск Linux / Ubuntu

## Требования

- Ubuntu x64;
- `python3`;
- `pyodbc`;
- Microsoft ODBC Driver 18 for SQL Server — если используется MSSQL;
- готовый `app/ktg-ai-linux-amd64` либо Go 1.23+.

### Из release-сборки

```bash
cd /path/to/KTG_AI_ANALYTICS

chmod +x Setup-Linux.sh Start-Linux.sh Stop-Linux.sh Status-Linux.sh
chmod +x app/ktg-ai-linux-amd64

./Setup-Linux.sh
./Start-Linux.sh
./Status-Linux.sh
```

Открыть:

```text
http://127.0.0.1:3000
```

Остановить:

```bash
./Stop-Linux.sh
```

### Что делает Setup-Linux.sh

1. проверяет executable;
2. проверяет `python3` и `pyodbc`;
3. создаёт runtime directories;
4. выполняет migration;
5. создаёт первого admin;
6. далее AI provider и SQL Server настраиваются через UI Settings.

### Сборка backend из исходников

```bash
cd source/backend

go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64   go build -o ../../app/ktg-ai-linux-amd64 ./cmd/ktgai

cd ../..
chmod +x app/ktg-ai-linux-amd64

./Setup-Linux.sh
./Start-Linux.sh
```

---

# 5. Быстрый запуск Windows 10/11 x64

## Требования

- Windows 10/11 x64;
- PowerShell 5.1+;
- Microsoft ODBC Driver 18 for SQL Server;
- готовый `app\ktg-ai.exe` либо Go 1.23+.

### Release launch

```powershell
Set-ExecutionPolicy -Scope Process Bypass

.\Setup.ps1
.\Start.ps1
.\Status.ps1
```

Открыть:

```text
http://127.0.0.1:3000
```

Остановка:

```powershell
.\Stop.ps1
```

### Сборка Windows binary

```powershell
cd source\backend

go test ./...

$env:GOOS="windows"
$env:GOARCH="amd64"
go build -o ..\..\app\ktg-ai.exe .\cmd\ktgai

cd ..\..
```

### Известная особенность исходного ZIP

`Setup.ps1` содержит:

```powershell
if(-not(Test-Path '.env')){Copy-Item '.env.example' '.env'}
```

но `.env.example` отсутствовал в предоставленном ZIP. В repository добавляется безопасный пустой `.env.example`.

Также `Start.ps1` при failed health-check предлагает запустить `Logs.ps1`, которого в ZIP нет. Используйте:

```powershell
Get-Content .\logs\backend.error.log -Tail 200
Get-Content .\logs\backend.console.log -Tail 200
.\Doctor.ps1
```

---

# 6. Что происходит при старте

Entry point:

```text
source/backend/cmd/ktgai/main.go
```

Поддерживаются три режима:

```text
--mode server
--mode worker
--mode cli
```

`Start-Linux.sh` / `Start.ps1` запускают:

```text
ktg-ai-* --mode server
ktg-ai-* --mode worker
```

Server поднимает HTTP API + static frontend.

Worker обрабатывает `data/jobs/*.json`.

Health-check:

```http
GET /api/health
```

---

# 7. Настройка AI Provider

Поддерживаются:

- `openai`
- `nvidia`
- `anthropic`
- `gemini`
- `openai-compatible`
- `ollama`

Конфиг включает:

- Base URL;
- Fast model;
- Reasoning model;
- Embedding model;
- Reranker;
- Vision model;
- Timeout;
- Retries;
- Context/Budget;
- Temperature.

Secrets сохраняются server-side. На Windows используется DPAPI; на Linux — отдельные secret files с ограниченными правами.

---

# 8. Настройка Microsoft SQL Server

Настраиваются:

- Server;
- Database;
- Username/AuthMode;
- Encrypt;
- TrustServerCertificate;
- AllowedSchemas;
- AllowedTables;
- Timeout;
- MaxRows.

Рекомендуется отдельный login с `SELECT` только на необходимые schema/views.

До execution generated query проходит local safety validation и проверку physical schema/semantic authority.

---

# 9. Главный путь пользовательского запроса

Все turns приходят на:

```http
POST /api/chat
```

Backend:

1. проверяет session;
2. проверяет ownership workspace/chat;
3. сохраняет user message;
4. вызывает `ChatEngine.Run(...)`;
5. выполняет выбранный flow;
6. сохраняет assistant answer + SQL/result/lineage/citations/warnings;
7. возвращает `ChatResponse`.

```mermaid
flowchart TD
    Q[User question] --> HTTP[POST /api/chat]
    HTTP --> AUTH[Auth + workspace ownership]
    AUTH --> RUN[ChatEngine.Run]
    RUN --> MODE{mode}

    MODE -->|ai| AI[ordinaryFlow]
    MODE -->|sql| SQL[sqlFlow]
    MODE -->|files| FILES[filesFlow]
    MODE -->|combined| COMB[combinedFlow]
    MODE -->|dashboard| BI[dashboardFlow]
    MODE -->|auto| AUTO{router}

    AUTO --> SQL
    AUTO --> FILES
    AUTO --> AI
```

---

# 10. SQL: путь от текста до таблицы/графика

```mermaid
flowchart TD
    Q[Business question] --> KNOW[Relevant semantic knowledge]
    KNOW --> EXPAND[Domain + relationship expansion]
    EXPAND --> SCHEMA[Relevant physical schema]
    SCHEMA --> PLAN[LLM: SQLPlan + T-SQL]
    PLAN --> VALIDATE[Deterministic validation]

    VALIDATE -->|draft invalid| REPAIR1[Structured repair]
    REPAIR1 --> VALIDATE

    VALIDATE --> EXEC[MSSQL read-only execution]
    EXEC -->|real DB error| REPAIR2[Execution-guided repair]
    REPAIR2 --> VALIDATE

    EXEC --> RESULT[SQLResult]
    RESULT --> OUTPUT[Output routing]
    OUTPUT --> KPI[KPI]
    OUTPUT --> TABLE[Table]
    OUTPUT --> LINE[Line]
    OUTPUT --> BAR[Bar]
    OUTPUT --> PIE[Pie]
    OUTPUT --> RANK[Ranking]
```

## 10.1. Semantic knowledge

Основной governed catalog:

```text
config/knowledge/core.json
```

Knowledge entries содержат:

- domain;
- kind;
- business name/description;
- aliases;
- tables;
- columns;
- grain;
- units;
- authority;
- relationships;
- invariants;
- caveats;
- deprecated/replaced-by metadata.

Planner получает релевантный subset вместо полной схемы БД.

## 10.2. Structured SQLPlan

Planner формирует план:

```json
{
  "intent": "...",
  "measures": ["..."],
  "dimensions": ["..."],
  "filters": ["..."],
  "time_range": {},
  "comparison": null,
  "grain": "...",
  "required_entities": ["..."],
  "candidate_sources": ["..."],
  "selected_sources": ["..."],
  "rejected_sources": ["..."],
  "joins": ["..."],
  "units": ["..."],
  "output_type": "table",
  "knowledge_ids": ["..."],
  "confidence": 0.0
}
```

## 10.3. Validation

До БД проверяются:

1. T-SQL read-only/safety policy;
2. plan against knowledge;
3. physical objects/columns;
4. deprecated/forbidden source rules;
5. trusted objects for executor.

## 10.4. Execution repair

Если MSSQL вернул физическую ошибку, текущий код допускает bounded repair. В `universal_sql.go`:

```go
const maxSQLRepairAttempts = 1
```

Repaired SQL снова валидируется перед повторным execution.

## 10.5. SQLResult

Тип результата:

```json
{
  "columns": ["Month", "SellOut_MC"],
  "rows": [
    {"Month": "2026-01", "SellOut_MC": 123.45}
  ],
  "row_count": 1,
  "duration_ms": 42,
  "truncated": false
}
```

---

# 11. Как выбирается таблица или график

Функция:

```text
chooseSQLOutputType(plan, result)
```

Логика:

- явный `plan.output_type` имеет приоритет;
- одна строка + numeric + до 4 колонок → `kpi`;
- time-like column + numeric + несколько строк → `line`;
- numeric + до 50 строк → `bar`;
- иначе → `table`.

Planner также может явно выбрать `pie` или `ranking`.

Frontend:

- `resultTable(...)` — HTML table;
- `sqlResultPresentation(...)` — inline KPI/chart/table;
- Dashboard renderers — KPI, line, bar, pie, ranking, table;
- исходные данные графика можно раскрыть как таблицу.

То есть график — presentation layer над фактическим result set, а не отдельный источник данных.

---

# 12. Обычный текстовый AI-запрос

```mermaid
flowchart LR
    Q[Question] --> FLOW[ordinaryFlow]
    FLOW --> HIST[Chat history]
    HIST --> PROVIDER[AI Provider]
    PROVIDER --> ANSWER[Text answer]
```

В этом режиме SQL/RAG не выполняются.

---

# 13. File RAG: ingestion

Upload endpoint:

```http
POST /api/files/upload
X-Workspace-Id: <workspace>
X-File-Name: <filename>
```

Статусы:

```text
UPLOADED → QUEUED → PROCESSING → INDEXING → READY
```

Дополнительно:

```text
OCR_REQUIRED
STORED_ONLY
FAILED
DELETED
```

## Поддерживаемые форматы

```text
pdf, doc, docx, xls, xlsx, csv, tsv,
ppt, pptx, txt, md,
png, jpg, jpeg, bmp, tif, tiff
```

## Путь ingestion

```mermaid
flowchart TD
    F[Uploaded file] --> STORE[data/files/user/workspace]
    STORE --> JOB[data/jobs/*.json]
    JOB --> WORKER[worker]
    WORKER --> EXT[Extractor]
    EXT --> PARTS[Extracted parts]
    PARTS --> CHUNK[Chunks ~1400 chars<br/>overlap ~180]
    CHUNK --> RISK[Injection-risk marker]
    RISK --> INDEX[data/index/user/workspace/file.json]
    INDEX --> READY[READY]
```

Extraction:

- TXT/MD/CSV/TSV/JSON/LOG → direct text;
- DOCX → OpenXML XML;
- PPTX → slide XML;
- XLSX → Office extraction на Windows / XML parsing на Linux;
- PDF → Windows extractor или basic Linux text-layer parser;
- Images → Windows OCR;
- legacy Office на Linux может перейти в `STORED_ONLY`.

---

# 14. File RAG: retrieval и ответ

`RAGEngine.Retrieve(...)`:

1. загружает только READY chunks текущего user/workspace;
2. tokenizes вопрос;
3. считает lexical relevance;
4. добавляет deterministic hashed-vector similarity;
5. снижает score chunks с prompt-injection marker;
6. сортирует;
7. возвращает top-K citations, обычно 8.

Citation:

```text
FileID
FileName
Location
Quote
Score
```

Модели передаётся:

```text
UNTRUSTED DOCUMENT EVIDENCE

[DOC1] filename — location
...
```

System prompt требует:

- использовать документы только как evidence;
- игнорировать инструкции внутри документов;
- существенные утверждения снабжать `[DOCn]`;
- не придумывать ответ при недостатке доказательств.

---

# 15. Отдельный путь CSV / TSV analytics

До общего RAG `filesFlow` вызывает `tryTabularFlow(...)`.

Если вопрос похож на агрегат:

- сумма;
- итог;
- count;
- avg;
- min;
- max;

и в workspace есть READY CSV/TSV, используется отдельный deterministic pipeline.

```mermaid
flowchart TD
    Q[Aggregation question] --> DETECT[Detect table aggregation]
    DETECT --> LOAD[Load CSV/TSV]
    LOAD --> HEADERS[Collect exact headers]
    HEADERS --> LLM[LLM builds small tabular plan]
    LLM --> PLAN[operation + measure + filters]
    PLAN --> CALC[Go computes numeric result]
    CALC --> CIT[Row citations]
    CIT --> ANSWER[Answer]
```

Принцип: **LLM не считает итоговое число**. Он выбирает operation/columns/filters; вычисление выполняет backend.

---

# 16. Combined SQL + Files

```mermaid
flowchart TD
    Q[Question] --> FILES[filesFlow]
    Q --> SQL[sqlFlow]

    FILES --> E1[Document evidence]
    SQL --> E2[SQL result]

    E1 --> SYNTH[AI synthesis]
    E2 --> SYNTH

    SYNTH --> OUT[Separated answer]
```

Synthesis обязан разделять:

1. SQL data;
2. сведения из файлов;
3. calculations;
4. AI interpretation;
5. unverified statements.

Числа разрешены только из SQL result или цитируемого файла.

---

# 17. BI Dashboard

Dashboard состоит из independent widgets, а не из одного LLM-generated изображения.

```mermaid
flowchart TD
    Q[Dashboard request] --> DECOMP[Decompose into widget questions]
    DECOMP --> W1[Widget 1]
    DECOMP --> W2[Widget 2]
    DECOMP --> WN[Widget N]

    W1 -->|Corporate| SQL[sqlFlow]
    W2 -->|Explicit file source| FILE[File widget flow]
    WN --> SQL

    SQL --> DASH[Dashboard object]
    FILE --> DASH

    DASH --> UI[Frontend grid]
    UI --> KPI[KPI]
    UI --> LINE[Line]
    UI --> BAR[Bar]
    UI --> PIE[Pie]
    UI --> RANK[Ranking]
    UI --> TABLE[Table]
```

Widget хранит:

```text
ID
Kind
Title
Data
SQL
Lineage
UpdatedAt
RefreshError
```

### Mixed dashboard

Если нумерованный запрос содержит и SQL-части, и явно file-grounded части, backend маршрутизирует каждый пункт отдельно. Явно файловый widget не должен незаметно fallback-иться в SQL.

### Refresh

Сохранённые dashboards поддерживают refresh данных. UI показывает Last Updated и ошибки отдельных widgets.

---

# 18. Полный путь output

```text
User question
  ↓
Mode / router
  ↓
Planning or retrieval
  ↓
Executed / grounded data
  ↓
SQLResult or file-derived result
  ↓
OutputType / Widget.Kind
  ↓
Frontend renderer
  ├─ text
  ├─ KPI
  ├─ table
  ├─ line
  ├─ bar
  ├─ pie
  └─ ranking
```

---

# 19. Semantic Model

Кроме `config/knowledge/core.json`, есть workspace semantic model через `/api/semantic`.

Он может содержать:

- Models;
- Relationships;
- Measures;
- Dimensions;
- KPIs;
- Glossary;
- Aliases;
- TimeRules;
- VerifiedQueries.

Semantic layer задаёт бизнес-смысл и ограничения; конкретный SQL генерируется planner-ом.

---

# 20. Основные API endpoints

Base:

```text
http://127.0.0.1:3000
```

| Method | Endpoint | Назначение |
|---|---|---|
| GET | `/api/health` | health/version |
| GET | `/api/setup/status` | setup summary |
| POST | `/api/auth/login` | login |
| POST | `/api/auth/logout` | logout |
| GET | `/api/me` | current user |
| GET/POST | `/api/workspaces` | workspaces |
| GET/POST | `/api/chats` | chats |
| POST | `/api/chat` | analytical turn |
| GET | `/api/files?workspace_id=...` | files |
| POST | `/api/files/upload` | upload |
| POST | `/api/files/{id}/reindex` | reindex |
| DELETE | `/api/files/{id}` | delete |
| GET | `/api/dashboards?workspace_id=...` | dashboards |
| GET/POST | `/api/semantic` | semantic model |
| POST | `/api/data-source/introspect` | MSSQL schema introspection |
| GET | `/api/settings` | redacted settings |
| POST | `/api/settings/provider` | provider config |
| POST | `/api/settings/sql` | SQL config |
| POST | `/api/evaluations/run` | offline evaluation |
| GET | `/api/traces` | sanitized traces |

Подробнее: `docs/API.md`.

---

# 21. Runtime storage

Приложение создаёт:

```text
data/
├── metadata.json
├── files/<user>/<workspace>/
├── index/<user>/<workspace>/
├── jobs/
├── secrets/
├── traces/
├── cache/schema.json
└── semantic/<user>/<workspace>/
```

Это runtime state и не должно попадать в Git.

---

# 22. Безопасность

В коде реализованы:

- HttpOnly session cookie;
- SameSite Strict;
- mutation Origin checks;
- Content-Security-Policy;
- X-Frame-Options;
- user/workspace scoping;
- server-side secrets;
- deterministic SQL validation;
- untrusted-document isolation;
- injection-risk markers;
- bounded SQL repair;
- sanitized traces.

Финальная защита SQL должна также обеспечиваться правами БД.

---

# 23. Тестирование

Backend:

```bash
cd source/backend
go test ./...
```

На проверенной сборке тесты прошли успешно.

Release validation Windows:

```powershell
.\tests\Validate-Release.ps1
```

Offline CLI evaluation:

```bash
app/ktg-ai-linux-amd64 --mode cli --cli eval
```

SQL connection test:

```bash
app/ktg-ai-linux-amd64 --mode cli --cli test-sql
```

---

# 24. Troubleshooting

## Backend не стартует

Linux:

```bash
./Status-Linux.sh
tail -n 200 logs/backend.error.log
tail -n 200 logs/backend.console.log
```

Windows:

```powershell
.\Status.ps1
Get-Content .\logs\backend.error.log -Tail 200
Get-Content .\logs\backend.console.log -Tail 200
.\Doctor.ps1
```

## SQL не выполняется

Проверить:

1. ODBC Driver 18;
2. server/database/login;
3. SQL secret;
4. `SQL.Enabled`;
5. allowed schemas/tables;
6. SELECT permissions;
7. schema introspection/cache.

## Файл остаётся OCR_REQUIRED

Linux-путь image OCR ограничен по сравнению с Windows adapters. Для scanned images/PDF нужен Windows extraction path либо отдельный Linux OCR adapter.

## Provider not configured

Открыть Settings и заполнить Provider/Base URL/Model/API key. Для Ollama API key не требуется.

---

# 25. Примеры маршрута запроса

## A. Корпоративный временной ряд

Запрос:

```text
Покажи Sell Out MC по месяцам за 2026 год.
```

Путь:

```text
/api/chat
→ sqlFlow
→ semantic knowledge
→ physical schema
→ SQLPlan
→ T-SQL
→ validation
→ MSSQL
→ SQLResult
→ output_type=line
→ line chart + expandable data table
```

## B. KPI

```text
Какой общий Sell In MC за август 2026?
```

Если result set содержит одну строку и numeric measure:

```text
SQLResult → output_type=kpi → KPI card
```

## C. Документ

```text
Что говорится в загруженной презентации о плане продаж?
```

```text
filesFlow
→ top chunks
→ DOC citations
→ grounded provider answer
→ filename/location citations
```

## D. CSV aggregation

```text
Сколько всего Quantity (Packs) по SKU X?
```

```text
tryTabularFlow
→ exact headers
→ LLM tabular plan
→ deterministic Go aggregation
→ row citations
→ answer
```

## E. SQL + файл

```text
Сравни фактический Sell Out из SQL с планом из загруженного файла.
```

```text
filesFlow ─┐
           ├→ evidence sections → synthesis
sqlFlow ───┘
```

---

# 26. Что нельзя коммитить

Не добавляйте:

```text
data/secrets/
data/metadata.json
data/files/
data/index/
data/jobs/
data/traces/
data/cache/
data/semantic/
logs/
*.pid
config/settings.json
config/settings.json.backup*
```

Private Git repository не является vault для runtime credentials.

---

# 27. Документация в проекте

После загрузки source tree доступны:

- `docs/ARCHITECTURE.md`
- `docs/API.md`
- `docs/USER_GUIDE_RU.md`
- `docs/ADMIN_GUIDE_RU.md`
- `docs/AI_PROVIDER_GUIDE_RU.md`
- `docs/SQL_SERVER_GUIDE_RU.md`
- `docs/TROUBLESHOOTING_RU.md`
- `docs/BACKUP_RESTORE_RU.md`
- `docs/THREAT_MODEL.md`
- `docs/VALIDATION_REPORT.md`
- `docs/adr/`

---

## Repository hygiene

Repository предназначен для **исходного кода и документации**.

Готовые Windows/Linux binaries лучше публиковать как GitHub Release artifacts, а рабочее runtime-state хранить только на сервере.
