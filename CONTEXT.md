# Website Speed & SEO Checker

A web application that wraps the PageSpeed Insights API to monitor and track performance, accessibility, best practices, and SEO scores over time.

## Tech Stack
- **Backend:** Go (Gin)
- **Frontend:** Vue 3 (TypeScript, Tailwind CSS, Pinia)
- **Database:** PostgreSQL
- **Scheduler:** Goroutine-based in-process scheduler

## Development Guidelines
- Follow clean architecture patterns.
- Business logic in `backend/internal/services`.
- Database actions in `backend/internal/database`.
- Handlers in `backend/internal/handlers`.
- Keep frontend components modular and clean.
