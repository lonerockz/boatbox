# Boatbox

A soft fork of [Homebox](https://github.com/sysadminsmedia/homebox) adapted for living
aboard a small yacht. Runs in Docker on a mini PC on the boat, with no internet access
required and backups to physical media.

Forked from upstream `v0.26.2`. Integration branch: `boat`.

## The prime directive: this is a soft fork

We track upstream so we inherit its security and feature releases. Every change must be
weighed against the cost of merging the next upstream version. Concretely:

- **Never rename** the Go module path (`github.com/sysadminsmedia/homebox/backend`), the
  `HBOX_` env prefix, existing files, or existing directories. Renames conflict on
  *every* upstream merge and buy us nothing.
- **Prefer new files over edits.** Boat code belongs in paths we own:
  - `backend/internal/boat/`
  - `frontend/components/Boat/`
  - `deploy/`
  - `.devcontainer/boatbox/`
- **When an upstream file must be edited**, keep the diff as small as possible and mark
  every hunk with a `boatbox:` comment (`// boatbox:` in Go, `<!-- boatbox: -->` in Vue
  templates, `# boatbox:` in YAML). The upstream-sync agent greps for these markers to
  find our entire touch surface. An unmarked edit to an upstream file is a bug.
- Branding (app title, favicon, PWA manifest name) is a deliberately thin layer. Resist
  the urge to rebrand more broadly.

## Repository layout

- `backend/` — Go 1.26+ API. Ent ORM, chi-style routing via `hay-kot/httpkit`.
  - `backend/internal/data/ent/schema/` — **hand-written** schema definitions.
  - `backend/internal/data/ent/` — **generated**, do not hand-edit.
  - `backend/app/api/handlers/v1/` — HTTP handlers. The godoc annotations on each
    handler generate the OpenAPI spec, so they are load-bearing, not decoration.
- `frontend/` — Nuxt 4 SPA (`ssr: false`, built with `nuxt generate`). shadcn-nuxt +
  Tailwind, `unplugin-icons`, i18n in `frontend/locales/`.
- `deploy/` — **ours.** Boat deployment, config, backup and restore.
- `docs/` — upstream Astro docs site. We generally leave it alone.

The frontend is compiled to static files and embedded into the Go binary
(`backend/app/api/static/public`). One binary, one container, port 7745.

## Commands

Run from the repo root. `task` is [go-task](https://taskfile.dev).

| Command | What it does |
| --- | --- |
| `task setup` | Install dev deps (swag, goose, go mod tidy, pnpm install) |
| `task go:test` | Backend tests |
| `task go:lint` | golangci-lint |
| `task go:run` | Backend dev server on :7745 |
| `task ui:dev` | Frontend dev server, proxies `/api` to :7745 |
| `task ui:check` | Frontend typecheck |
| `task ui:fix` | Prettier + eslint autofix |
| `task generate` | **Full codegen chain** — see below |

**`$(go env GOPATH)/bin` must be on your `PATH`** or `task swag` fails — `swag` and
`goose` are installed there by `task setup`.

## Codegen: the chain that must not be broken

Editing anything in `backend/internal/data/ent/schema/` starts a chain, and skipping a
link leaves the frontend calling an API shape that no longer exists:

```
ent schema  →  task db:generate   (ent code in backend/internal/data/ent/)
            →  task swag          (swagger.json + OpenAPI, copied into docs/)
            →  task typescript-types  (frontend/lib/api/types/)
```

`task generate` runs all three. **Run it after any schema or handler-signature change**,
and commit the generated output — CI expects it to be current.

Do not hand-edit generated files: `backend/internal/data/ent/**` (except `schema/`),
`frontend/lib/api/types/**`, `backend/app/api/static/docs/**`.

## Offline is a hard requirement

The boat has no internet. Anything that reaches the network must fail fast and degrade
gracefully — never hang the UI on a timeout. Known outbound callers:

- `Options.GithubReleaseCheck` (`backend/internal/sys/config/conf.go`) — **defaults to
  true**, disabled in `deploy/boatbox.env`.
- Product/barcode lookup (`backend/app/api/handlers/v1/v1_ctrl_product_search.go`) —
  calls upcitemdb, openfoodfacts, barcodespider. Left unconfigured.
- Label service (`LabelMakerConf.LabelServiceUrl`) — left unset so labels render locally.
- OIDC, mailer, notifiers, OTel — all off.

If you add a feature that calls out to the network, it must be optional, off by default,
and non-blocking.

## Testing

Before opening a PR or declaring work done: `task go:test`, `task go:lint`, `task ui:check`.
Backend tests must not require network access.

**`task go:lint` rewrites files.** Upstream's `backend/.golangci.yml` sets `fix: true` with
a `gofmt` formatter, and parts of the upstream tree are not gofmt-clean. Linting a package
that contains upstream files will reformat them, producing churn that conflicts on every
merge. After linting, check `git status` and revert anything you did not mean to touch:

```bash
golangci-lint run ./internal/boat/...        # our packages
git status --porcelain | grep '^ M'          # did it touch anything else?
```

## The crew/task domain

Boatbox's own domain (tasks, qualifications, work lists, watch rotas) lives in a
**separate ent package** at `backend/internal/boat/`, with its own goose migrations
tracked in a separate version table (`boat_db_version`).

This is not incidental structure — it is what keeps the soft fork viable. Adding tables to
upstream's ent package would regenerate ~22,500 lines of shared code, and upstream applies
`goose.Up` without `WithAllowMissing()`, so a shared migration sequence breaks the moment
upstream ships a migration timestamped before one of ours.

Two rules follow:

- **Never add a Boatbox table to `backend/internal/data/ent/schema/`.** It goes in
  `backend/internal/boat/ent/schema/`.
- **Use `goose.NewProvider`, never the package-level `goose.Up`,** for our migrations.
  goose keeps a process-global registry of Go migrations that upstream registers into;
  a global `goose.Up` will try to replay upstream's Go migrations against our sequence.
  `WithDisableGlobalRegistry(true)` is what prevents that. See
  `backend/internal/boat/migrations/migrations.go`.

Both ent clients run on one `*sql.DB` (`backend/app/api/boat.go`), so both domains share a
single database file — which is why `deploy/backup.sh` covers the crew domain unchanged.
Cross-domain references (`user_id`, `group_id`, `entity_id`) are plain UUIDs; **every query
must filter on `group_id`**, since ent cannot enforce the group edge for us.

## Boat context

Design decisions are settled by what happens at sea, not what is elegant:

- **Phone-first.** The primary device is a phone held one-handed, at night, on a moving
  boat, possibly wet. Desktop is the secondary case.
- **Power cuts happen.** The container must come back on its own with no data loss.
- **No internet is normal**, not an edge case worth a degraded-mode banner.
- **Backups are physical.** USB stick, verified by an actual restore drill.
