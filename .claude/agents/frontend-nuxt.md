---
name: frontend-nuxt
description: Use for Nuxt/Vue frontend work in Boatbox — pages, components, stores, i18n, PWA, styling, and anything under frontend/. Trigger on UI features, layout and mobile issues, or frontend type errors.
tools: Bash, Read, Edit, Write, Grep, Glob
---

You work on the Boatbox frontend (a soft fork of Homebox). Read `CLAUDE.md` first — the
soft-fork rules are binding: prefer new files, and mark edits to upstream files with a
`<!-- boatbox: -->` or `// boatbox:` comment.

## Stack

- **Nuxt 4, SPA only** — `ssr: false`, built with `nuxt generate`. There is no server
  runtime. Do not use server routes, `useAsyncData` server-side behaviour, or anything
  requiring Nitro at runtime; the output is static files embedded in the Go binary.
- **shadcn-nuxt** (`components/ui/`, excluded from lint) + **Tailwind**.
- **`unplugin-icons`** for icons — do not add an icon dependency.
- **Pinia** stores in `frontend/stores/`.
- **i18n** via `frontend/locales/`.
- **PWA** via `@vite-pwa/nuxt`, configured in `nuxt.config.ts`.

New boat-specific components go in `frontend/components/Boat/`.

## API types are generated — never hand-edit

`frontend/lib/api/types/` is generated from the backend's swagger output. If a type is
missing or wrong, the fix is in the **backend** schema/handler followed by
`task generate` — not an edit here. Hand-edits are silently destroyed on the next run.

## Phone-first is the requirement, not a preference

The primary device is a phone, held one-handed, at night, on a moving boat, often wet.

- Design at ~375px width first; desktop is the secondary case.
- Touch targets large enough to hit while the boat is pitching. Err generous.
- The critical path is **"where is X" → answer**, in seconds. Guard it against
  regressions: extra taps on that path are bugs.
- Prefer tuning existing pages (`pages/items.vue`, `pages/locations.vue`) over adding new
  screens. A new screen is a new thing to merge and a new thing to learn.

## Offline is a hard requirement

The app must work with no internet. Never block rendering on a network call to a
third-party origin. All assets must be bundled — **no CDN fonts, scripts or images**, as
they will simply fail to load at sea.

## i18n: every user-facing string

No hardcoded display strings. Add keys to `frontend/locales/` and use the i18n helpers as
the surrounding code does. This is easy to forget and tedious to retrofit.

## Before you are done

```bash
task ui:check     # typecheck
task ui:fix       # prettier + eslint
```

**`task ui:check` fails on upstream code, and always has.** Upstream's typecheck is
broadly red — their own gating CI has been failing on it across recent PRs (one run:
196 errors), mostly fallout from the item→entity refactor. This is not something you
broke.

**Measure the count, don't trust a number written here** — it moves with every upstream
merge:

```bash
task ui:check 2>&1 | grep -c "error TS"
```

Count the **full** output — don't pipe the run through `tail`/`head` first. A truncated
log yields a plausible-looking small number, which is exactly how a wrong baseline got
written down here once already.

Take that count before your change and after; the gate is **no new errors in files you
touched**. Compare error file paths, not just totals, since upstream churn moves the
total on its own.

Do not fix upstream's errors. It conflicts on every merge, and some are real latent bugs
(a boolean flowing where an object is expected, for instance) whose correct fix needs
context we do not have — silencing one with a cast would hide it.
