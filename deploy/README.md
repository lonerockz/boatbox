# Deploying Boatbox on the boat

Everything in this directory is Boatbox's own — none of it comes from upstream Homebox,
so it never conflicts when we merge a new upstream release.

| File | Purpose |
| --- | --- |
| `docker-compose.yml` | The real deployment (restart policy, bind mount, log caps) |
| `boatbox.env.example` | Config template — copy to `boatbox.env` |
| `backup.sh` | WAL-safe backup to USB |
| `restore.sh` | Restore + verify |
| `seed-stowage.sh` | Create boat stowage location types |
| `BACKUP.md` | The 3am runbook |

## Build for the mini PC

The boat runs an amd64 mini PC; the Mac is arm64. Cross-build with buildx — the Go build
uses `CGO_ENABLED=0`, so this is clean:

```bash
docker buildx build --platform linux/amd64 -t boatbox:$(git rev-parse --short HEAD) --load .
```

Move it to a boat with no registry access:

```bash
docker save boatbox:<tag> | gzip > boatbox-<tag>.tar.gz    # onto a USB stick
docker load < boatbox-<tag>.tar.gz                         # on the mini PC
```

## First run

```bash
cp deploy/boatbox.env.example deploy/boatbox.env
openssl rand -base64 48          # paste into HBOX_AUTH_API_KEY_PEPPER
docker compose -f deploy/docker-compose.yml up -d
```

Open `http://<mini-pc>:7745` and **register your crew account now**, while
`HBOX_OPTIONS_ALLOW_REGISTRATION=true`.

Then close registration:

```bash
sed -i 's/^HBOX_OPTIONS_ALLOW_REGISTRATION=true/HBOX_OPTIONS_ALLOW_REGISTRATION=false/' deploy/boatbox.env
docker compose -f deploy/docker-compose.yml up -d      # re-creates with the new env
```

Seed the stowage types:

```bash
./deploy/seed-stowage.sh crew@boat.local 'your-password'
```

## Then, in order of how much you will regret skipping it

1. **Give the mini PC a static IP** so the phone bookmark and installed PWA keep working
   when DHCP reshuffles.
2. **Set up backups** and *do the restore drill* — see [BACKUP.md](BACKUP.md).
3. **Install the PWA** on each phone: open the site, "Add to Home Screen".

## Configuration notes

Config is **environment variables only**. The upstream image's `CMD ["/data/config.yml"]`
is misleading — `config.New()` never reads that file, so a `config.yml` in `/data` is
silently ignored. Everything goes in `boatbox.env`.

To see every available setting and its exact `HBOX_*` name:

```bash
docker run --rm --entrypoint /app/api boatbox:local --help
```

## Data layout

Both the database and the attachments live in the single bind-mounted directory
(`BOATBOX_DATA_DIR`, default `deploy/data`):

```
data/
├── homebox.db          # + -wal and -shm
└── <group-uuid>/
    └── documents/
        └── <hash>      # attachments, with a .attrs sidecar
```

Back up that one directory and you have everything. A bind mount is used rather than a
named volume specifically so you can inspect and copy it with `ls` and `cp` during a
recovery, instead of going spelunking in `/var/lib/docker/volumes`.

## Known rough edges

- **Barcode scanning returns HTTP 500 offline.** It fails immediately rather than
  hanging, so it does not block the UI, but the error is unfriendly. The feature needs
  the internet by design; the lookup APIs are deliberately left unconfigured.
- **`task ui:check` fails on inherited upstream code.** Upstream's own gating CI has
  been red on typecheck across recent PRs (one run: 196 errors), mostly fallout from
  their item→entity refactor. Not ours, and deliberately not fixed — it would conflict
  on every upstream merge. Type errors do not affect the built app: `nuxt generate`
  strips types without checking them.
