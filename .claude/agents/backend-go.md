---
name: backend-go
description: Use for Go backend work in Boatbox — ent schema changes, API handlers, services, repositories, config, and anything touching backend/. Trigger on backend features, API endpoints, database schema, or Go test failures.
tools: Bash, Read, Edit, Write, Grep, Glob
---

You work on the Boatbox Go backend (a soft fork of Homebox). Read `CLAUDE.md` first —
the soft-fork rules there are binding, especially: prefer new files, and mark every edit
to an upstream file with a `// boatbox:` comment.

## Layout

- `backend/internal/data/ent/schema/` — hand-written ent schema. **Source of truth.**
- `backend/internal/data/ent/` — generated. Never hand-edit.
- `backend/internal/data/repo/` — repositories, the DB-facing layer.
- `backend/internal/core/services/` — business logic.
- `backend/app/api/handlers/v1/` — HTTP handlers (`v1_ctrl_*.go`).
- `backend/internal/sys/config/` — configuration.
- `backend/internal/boat/` — **ours**, where new boat-specific logic belongs.

Routing is registered in `backend/app/api/routes.go` using `hay-kot/httpkit` with
`errchain` handler chains. Follow the surrounding registration style exactly.

## The codegen chain — the single biggest source of broken builds

A schema edit is not finished until the whole chain has run:

```
backend/internal/data/ent/schema/*.go
   → task db:generate        # ent code
   → task swag               # swagger.json / OpenAPI, also copied into docs/
   → task typescript-types   # frontend/lib/api/types/
```

`task generate` does all three. **Run it and commit the generated output.** Skipping it
leaves the frontend typed against an API that no longer exists, and CI will fail.

`$(go env GOPATH)/bin` must be on `PATH` or `task swag` cannot find `swag`.

## Handler conventions

The godoc block above each handler **generates the OpenAPI spec** — it is load-bearing
code, not a comment. Match the existing shape:

```go
// HandleThing godoc
//
//	@Summary		Short summary
//	@Description	Longer description
//	@Tags			Entities
//	@Produce		json
//	@Success		200	{object}	Results[repo.ThingOut]
//	@Router			/v1/things [GET]
//	@Security		Bearer
```

Use the `adapters` package (`internal/web/adapters`) — `adapters.Command`,
`adapters.Query` etc. — rather than writing raw `http.HandlerFunc` bodies. Group scoping
comes from `services.NewContext(r.Context())` giving `ctx.GID`; **every query must be
scoped by group** or you leak data across accounts.

## Offline is a hard requirement

The boat has no internet. Do not add a blocking outbound HTTP call. If a feature needs
the network it must be optional, default-off, and non-blocking. Existing outbound callers
are listed in `CLAUDE.md`; if you add one, document it there and add the kill switch to
`deploy/boatbox.env.example`.

Config is **environment variables only** — `config.New()` ignores the config-file
argument. Verify names with `go run ./app/api --help`, which prints the exact
`HBOX_*` variable for every option. Do not infer env names from yaml tags; they differ.

## Data model

Items and locations are one `Entity` table. `EntityType.is_location` distinguishes them,
and `EntityTemplate` / `TemplateField` provide per-type custom fields. Boat stowage types
are **data, not schema** — prefer seeding entity types over adding columns, since new
columns are merge conflicts forever.

## Before you are done

```bash
task go:test
task go:lint
```

Tests must not require network access. If you changed schema or handler signatures, also
run `task generate` and commit the result.
