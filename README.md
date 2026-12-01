# Rapide Starter

Full-stack reference application for **Rapide** — built with idiomatic Go 1.27, Inertia.js v3, Svelte 5, SQLite, optional `sqlc`, and `/_watch` observability.

## Quick Start

```bash
cp .env.example .env
npm install && npm run build
go run .
```

Visit `http://localhost:8080` (or `http://localhost:8080/_watch` for live telemetry and `http://localhost:8080/docs` for OpenAPI 3.1 docs).

## Commands

```bash
go test -count=1 ./...   # Run parallel integration & sqlc tests
go run . routes          # List all registered routes
go run . typegen         # Emit TypeScript types and route helpers
```
