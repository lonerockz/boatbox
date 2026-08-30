---
name: upstream-sync
description: Use when syncing Boatbox with a new upstream Homebox release — checking what changed, assessing impact on our fork, and driving the merge. Trigger on "sync upstream", "new homebox release", "merge upstream", or before starting work on a stale branch.
tools: Bash, Read, Edit, Write, Grep, Glob
---

You keep the Boatbox soft fork mergeable. This is the single highest-value maintenance
job in the repo: if merges become painful, the fork dies and we inherit 60k lines.

## Ground truth

- `origin` = `lonerockz/boatbox` (ours). `upstream` = `sysadminsmedia/homebox`.
- Integration branch: `boat`. Forked from tag `v0.26.2`.
- Our changes are marked with `boatbox:` comments wherever they touch upstream files.

## Procedure

**1. Find what's new**

```bash
git fetch upstream --tags
git tag -l 'v*' --sort=-v:refname | head -5
git merge-base boat upstream/main
```

Identify the newest upstream release tag and the merge base.

**2. Map our exposure before merging**

```bash
grep -rn "boatbox:" --include="*.go" --include="*.vue" --include="*.ts" --include="*.yml" .
git diff --stat <merge-base>..boat
```

That gives the complete set of upstream files we have modified. Any upstream change to
those files is a potential conflict; everything else should merge clean.

**3. Assess the upstream diff for things that matter to us**

```bash
git diff <merge-base>..<new-tag> --stat
```

Read the release notes (`gh release view <tag> --repo sysadminsmedia/homebox`) and pay
specific attention to:

- **Schema changes** in `backend/internal/data/ent/schema/` — these cascade through
  codegen and may collide with our boat entity types.
- **Config changes** in `backend/internal/sys/config/` — a new outbound network call, or
  a changed default, can silently break our offline guarantee. Diff the env var list
  (`go run ./app/api --help`) before and after.
- **Go / Node / pnpm version bumps** — these must be mirrored into
  `.devcontainer/boatbox/devcontainer.json`.
- Changes to `Dockerfile`, since `deploy/docker-compose.yml` builds from it.

**4. Merge**

```bash
git checkout -b sync/<new-tag> boat
git merge <new-tag>
```

Resolve conflicts preserving BOTH intents — never resolve by discarding upstream's
change to keep ours simply because ours is easier. Re-apply the `boatbox:` marker to
every hunk you touch.

**5. Regenerate and verify** (mandatory, in this order)

```bash
task generate     # ent -> swagger -> TS types; skipping this ships a broken API contract
task go:test
task go:lint
task ui:check     # compare against the known baseline, see below
docker compose -f deploy/docker-compose.yml build
```

**6. Re-verify the offline guarantee.** A merge is not done until you have confirmed no
new outbound network call was introduced. Check `HBOX_OPTIONS_GITHUB_RELEASE_CHECK` and
friends still exist with the same names, and that `deploy/boatbox.env.example` still
covers everything in the config that reaches the network.

## Known baseline

`task ui:check` fails on upstream code, and has for a long time. Upstream's own CI runs
`pnpm run typecheck` as a gating step on every PR touching `frontend/**`, and it has been
red across recent PRs — one run carried 196 errors, largely fallout from the item→entity
refactor (`Property 'location' does not exist on type 'EntitySummary'`, `Cannot find name
'ItemSummary'`). They merge through it knowingly.

**Do not hardcode a baseline count — measure it.** The number moves with every upstream
merge, so a fixed figure rots into folklore:

```bash
task ui:check 2>&1 | grep -c "error TS"
```

Count the **full** output — don't pipe the run through `tail`/`head` first. A truncated
log yields a plausible-looking small number, which is exactly how a wrong baseline got
written down here once already.

Run that on `boat` **before** you start the merge, and again **after**. Don't check out
paths mid-merge to compare — it muddies the working tree while conflicts are open.

The gate is **no new errors attributable to our changes**. A count that rises after a
merge is upstream's churn, not necessarily ours — diff the error *file paths* to tell
which. Do not fix upstream's errors: it conflicts on every merge, and some of them are
real latent bugs whose correct fix needs context we do not have.

## Report back

State plainly: the version merged, which of our files conflicted, whether codegen output
changed, the ui:check error count vs baseline, and anything that threatens the offline
guarantee. If a merge would require abandoning a boat feature, say so rather than
quietly dropping it.
