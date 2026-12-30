# AGENTS.md

LumiPulse is a self-hosted status page and uptime-monitoring system: a Go backend serves the API and embeds the built Vue 3 frontend.

## Repository layout

- `backend/` — Go 1.26 API server (Gin, sqlx, SQLite via pure-Go `modernc.org/sqlite`, no CGO).
  - `main.go` — entrypoint, wiring, middleware, graceful shutdown, and the `Version` constant.
  - `internal/handler/http/` — Gin handlers, routes (`router.go`), auth and API-key middleware.
  - `internal/checker/` — background probes, incident lifecycle, alerting, escalation, reports.
  - `internal/repository/sqlite/` — schema (`InitSchema`) and persistence.
  - `internal/model/` — shared structs; `internal/pkg/` — utils (mail, webhook, i18n, settings).
- `frontend/` — Vue 3 + TypeScript + Vite + Tailwind; public status page and admin dashboard.
- `doc/` — Chinese API reference (`api.md`) and database design (`data_table.md`).
- `README.md` / `README.en.md` — Chinese / English docs; `CHANGELOG.md` is bilingual (Chinese first, then English).

## Commands

Backend, from `backend/`:
- `go run main.go` — dev server on `:3000`; creates `./data/data.db` and `./config/config.yaml`.
- `go test ./...` — run all tests (colocated `*_test.go`, using temp-file SQLite).
- `gofmt -l .` — must print nothing; run `gofmt -w .` before committing.

Frontend, from `frontend/`:
- `pnpm install`
- `pnpm dev` — Vite on `:5173`, proxying `/api` and `/feed` to `:3000`.
- `pnpm build` — runs `vue-tsc --noEmit`, then builds to `dist/`.

`frontend/dist` and `backend/public` are generated build artifacts (CI copies `dist` into `public`); never hand-edit them.

## Conventions

- Preserve existing API contracts; document them in `doc/api.md`.
- JSON responses use `{ "code": 200, "message": "ok", "data": ... }`; errors return a non-200 HTTP status with a matching `code`.
- Public endpoints address services and incidents by `public_hash`, never auto-increment IDs.
- API keys carry a `read`/`write` scope and per-minute rate limit; deleting a service, importing data, and changing the admin profile are session-only (403 for API keys).
- The server time zone is fixed to UTC+8 (`time.Local = time.FixedZone("CST", 8*3600)`).
- Server-generated text (emails, feeds, reports, auto-created incident copy) goes through `internal/pkg/i18n`; `LANG` (`zh-CN` / `en-US`) controls it.
- Every user-visible frontend string must exist in both `zh-CN` and `en-US` locales under `frontend/src/locales/` (including the split domain files).
- Frontend auth uses a Bearer token in `localStorage`; API calls go through `frontend/src/api/client.ts`.
- Existing code comments and log messages are often Chinese; match local style.
- Never commit `data/`, `config/`, `*.db` files, or secrets; config is `backend/config/config.yaml` (gitignored), port overridable via `PORT`.

## Change checklist

- For releases, bump the version in both `backend/main.go` (`Version`) and `frontend/package.json` (SemVer) and update `CHANGELOG.md`.
- Update `doc/api.md` and `doc/data_table.md` when the API or schema changes.
- Add `*_test.go` coverage for checker, handler, and repository changes; then run `go test ./...` and `gofmt -l .`.
- Run `pnpm build` after frontend changes to type-check.
- CI triggers on `v*` tags: builds the frontend, checks gofmt, builds Go binaries (linux/windows amd64), and publishes Docker images and release archives.
