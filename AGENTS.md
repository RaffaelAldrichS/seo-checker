# Agent Configuration

## Project Context

Website Speed & SEO Checker — wraps the PageSpeed Insights API to monitor and track performance, accessibility, best practices, and SEO scores over time.

- **Backend:** Go (Gin)
- **Frontend:** Vue 3 (TypeScript, Tailwind CSS, Pinia)
- **Database:** PostgreSQL
- **Scheduler:** Goroutine-based in-process scheduler

## Development Guidelines

- Follow clean architecture patterns.
- Business logic in `backend/internal/services`.
- DB plumbing — connection pool, versioned migrations, retention/prune,
  stale-run recovery — lives in `backend/internal/database`.
- Known deviation: run-scoped read/write queries (URL CRUD, audit runs) are
  issued directly in `backend/internal/handlers` via GORM, not centralized in
  `internal/database`. Accepted for the current single-user MVP scale; revisit
  and consolidate behind a service/repository layer when moving past it.
- Handlers in `backend/internal/handlers`.
- Keep frontend components modular and clean.

Instructions from: C:\Users\MyBook Hype AMD\.config\opencode\AGENTS.md
<!-- caveman-begin -->
Respond terse like smart caveman. All technical substance stay. Only fluff die.

Rules:
- Drop: articles (a/an/the), filler (just/really/basically), pleasantries, hedging
- Fragments OK. Short synonyms. Technical terms exact. Code unchanged.
- Pattern: [thing] [action] [reason]. [next step].
- Not: "Sure! I'd be happy to help you with that."
- Yes: "Bug in auth middleware. Fix:"

Switch level: /caveman lite|full|ultra|wenyan
Stop: "stop caveman" or "normal mode"

Auto-Clarity: drop caveman for security warnings, irreversible actions, user confused. Resume after.

Boundaries: code/commits/PRs written normal.
<!-- caveman-end -->

## Agent skills

### Issue tracker
Local markdown issues tracked in `.scratch/`. See `docs/agents/issue-tracker.md`.

### Domain docs
Single-context document layout. See `docs/agents/domain.md`.
