# HTTP API

Base: `http://127.0.0.1:3000`. JSON unless noted. Session cookie is HttpOnly/SameSite Strict.

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | health/version/setup state |
| GET | `/api/setup/status` | provider/SQL/admin setup summary without secrets |
| POST | `/api/auth/login` | create session |
| POST | `/api/auth/logout` | invalidate session |
| GET | `/api/me` | current user |
| GET/POST | `/api/workspaces` | list/create workspaces |
| GET/POST | `/api/chats` | list/create chats for workspace |
| DELETE | `/api/chats/{id}` | scoped chat delete |
| POST | `/api/chat` | execute one chat turn (`ai/sql/files/combined/dashboard/auto`) |
| GET | `/api/files?workspace_id=...` | list workspace files/status |
| POST | `/api/files/upload` | raw bytes; headers `X-Workspace-Id`, `X-File-Name` |
| DELETE | `/api/files/{id}` | delete source/index and mark deleted |
| POST | `/api/files/{id}/reindex` | queue reindex |
| POST | `/api/feedback` | up/down + optional correction |
| GET | `/api/dashboards?workspace_id=...` | saved dashboards |
| GET/POST | `/api/semantic` | load/publish versioned semantic model |
| POST | `/api/data-source/introspect` | SQL Server schema introspection/cache |
| GET | `/api/settings` | redacted settings |
| POST | `/api/settings/provider` | admin provider settings + optional secret key |
| POST | `/api/settings/sql` | admin SQL settings + optional password |
| POST | `/api/evaluations/run` | offline guard/retrieval evaluations |
| GET | `/api/traces` | local sanitized traces |

Errors use HTTP status plus structured code/message/trace ID. Mutation calls from a browser with a foreign Origin are rejected.
