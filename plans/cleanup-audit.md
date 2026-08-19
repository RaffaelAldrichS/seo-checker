# Cleanup Plan — Unused / Manageable Files

> Audit date: 2026-08-19 · Baseline: `go build ./...` PASS · frontend `vitest run` 20/20 PASS
> Repo state: **21 modified + 8 untracked files** (in-flight work — cleanup must NOT touch uncommitted work).

## Audit Summary

Repo is a Go (Gin/GORM) + Vue 3 + Tailwind v4 MVP. Build & tests green. Findings below are
dead weight, starter-template leftovers, stale docs, and on-disk build artifacts — nothing
functionally broken.

## Severity 1 — Safe to delete (dead code / unused)

| File | Why dead | Action |
|---|---|---|
| `backend/internal/database/seed.go` | `Seed()` has **zero callers** (only itself + test files reference it); main.go never seeds. Dev-only leftover. | Delete file + its `models`/`uuid` imports if unused elsewhere (they are used elsewhere). |
| `frontend/src/assets/logo.svg` | Not referenced by any `.vue`/`.ts`/`.html`. Starter-template leftover. | Delete. |
| `frontend/src/assets/base.css` | Not imported anywhere (`main.ts` imports only `main.css`). Vue default template CSS. | Delete. |
| `frontend/README.md` | 100% stock Vite/Vue template boilerplate ("This template should help…"). No project content. | Delete (root README covers project). |

## Severity 2 — Stale / redundant docs

| File | Issue | Action |
|---|---|---|
| `DESIGN.original.md` (2798 lines) | Superseded by `DESIGN.md` (326-line compact rewrite). Both tracked. | Archive or delete. Recommend delete `DESIGN.original.md` (kept in git history), or move to `docs/archive/` if wanted as reference. |
| `CONTEXT.md` | Overlaps with README (stack + dev guidelines). Low marginal value. | Keep or fold useful bits into README/AGENTS.md then delete. Decide: keep-as-is is acceptable. |
| `plans/website-speed-seo-checker-mvp.md` | Historical build plan (537 lines). | Keep (valuable history) — no action. |
| `docs/agents/*` | Active agent docs referenced by AGENTS.md. | Keep — no action. |

## Severity 3 — On-disk build artifacts (not git-tracked)

| File | Issue | Action |
|---|---|---|
| `backend/server.exe` | Compiled Windows binary sitting in repo root of backend/. Gitignored (`backend/*.exe`) but pollutes workspace. | Delete from disk. No git change needed. |
| `frontend/dist/` (852 KB) | Vite build output. Already gitignored. | Delete from disk (or add `make clean` / CI cleanup). |

## Severity 4 — Broken / stale references

| File | Issue | Action |
|---|---|---|
| `README.md:107-108` | References `docs/screenshots/dashboard.png` + `history.png` — directory does not exist. Marked "(placeholder)". | Either add screenshots or drop the image block. Recommend removing placeholder images until real ones exist. |
| `frontend/index.html:6` | `<title>Vite App</title>` and `lang=""` — never customized. | Fix to project title + `lang="en"` (small but user-facing). |
| `frontend/.vscode/settings.json` | Mentions `typed-router.d.ts` which does not exist (no unplugin-vue-router). Harmless but stale. | Update glob or remove line. (File is gitignored — local only.) |

## Severity 5 — Verify / optional tidy

| Item | Note | Action |
|---|---|---|
| `go.mod` indirect deps (`go-sql-driver/mysql`, `goccy/go-yaml`, etc.) | Pulled via golang-migrate; probably required. | Run `go mod tidy`; keep only if `git diff` is empty. |
| `frontend/tsconfig.json` `files: []` | Empty files array w/ references — normal composite setup. | No action. |
| `vite.config.ts` `manualChunks` → single `vendor` chunk | Works; large vendor chunk. | Optional perf improvement, out of scope. |

## Execution Order (when approved)

1. **Delete** Severity-1 files (4 files).
2. **Handle** Severity-2 docs: archive or delete `DESIGN.original.md`; decide CONTEXT.md fate.
3. **Remove** on-disk artifacts: `backend/server.exe`, `frontend/dist/`.
4. **Fix** Severity-4 references: README screenshots block, index.html title/lang.
5. **Verify**: `go build ./...`, `go test ./...` (needs TEST_DATABASE_URL), `npm run type-check`, `npm test`.
6. **Commit** as one `chore(cleanup): remove dead code and stale artifacts` (after user confirmation).

## Not touched (important)

- 8 untracked + 21 modified files = **in-flight uncommitted work** (`backend/internal/config/`,
  `backend/internal/database/migrations/`, `errors.go`, `requestid.go`, migration/prune/unique tests).
  Cleanup commits separately and only after/around committing WIP.
- All components/stores/utils/charts are referenced and used — no other frontend dead code.
