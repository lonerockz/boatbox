#!/usr/bin/env bash
#
# Seed boat stowage location types into a running Boatbox instance.
#
#   ./deploy/seed-stowage.sh crew@boat.local 'your-password'
#   ./deploy/seed-stowage.sh crew@boat.local 'your-password' http://boatbox.local:7745
#
# Driven entirely through the public API rather than Go seeding code, on purpose:
# it adds ZERO merge-conflict surface against upstream, runs against any instance,
# and is re-runnable. Existing types are skipped, so it is safe to run repeatedly.
#
# Homebox models items and locations in one `entities` table, distinguished by
# EntityType.is_location — so boat stowage is DATA, not a schema change.
#
# Icons come from a fixed allowlist of 16 in frontend/lib/icons.ts. An unknown
# icon name does NOT error; it silently falls back to a generic tag icon. Only
# names from that list are used below.

set -euo pipefail

EMAIL="${1:-}"
PASSWORD="${2:-}"
BASE="${3:-${BOATBOX_URL:-http://localhost:7745}}"

[ -n "$EMAIL" ] && [ -n "$PASSWORD" ] || {
  echo "usage: $0 <email> <password> [base-url]" >&2
  exit 1
}

command -v node >/dev/null 2>&1 || { echo "ERROR: node is required" >&2; exit 1; }

log() { printf '[seed] %s\n' "$*"; }

# name|icon  — icon MUST be one of the 16 in frontend/lib/icons.ts
STOWAGE="Cockpit Locker|dresser-outline
Lazarette|dresser-outline
Sail Locker|bag-suitcase-outline
Chain Locker|toolbox-outline
Anchor Well|toolbox-outline
Bilge|toolbox-outline
Engine Bay|wrench-outline
Under-berth|bed-outline
Galley Stowage|kitchen-counter-outline
Hanging Locker|dresser-outline
Chart Table|book-open-variant-outline
Electrical Panel|power-plug-outline
Saloon Stowage|sofa-outline
Deck Locker|dresser-outline"

log "logging in to $BASE"
TOKEN="$(curl -sf -X POST "$BASE/api/v1/users/login" \
  -H 'Content-Type: application/json' \
  -d "$(node -e 'console.log(JSON.stringify({username:process.argv[1],password:process.argv[2]}))' "$EMAIL" "$PASSWORD")" \
  | node -e "let d='';process.stdin.on('data',c=>d+=c).on('end',()=>{try{process.stdout.write(JSON.parse(d).token)}catch(e){process.exit(1)}})")" \
  || { echo "ERROR: login failed" >&2; exit 1; }

[ -n "$TOKEN" ] || { echo "ERROR: no token returned" >&2; exit 1; }
log "authenticated"

EXISTING="$(curl -sf "$BASE/api/v1/entity-types" -H "Authorization: $TOKEN" \
  | node -e "let d='';process.stdin.on('data',c=>d+=c).on('end',()=>{const j=JSON.parse(d);console.log((Array.isArray(j)?j:[]).map(t=>t.name).join('\n'))})")"

created=0
skipped=0

while IFS='|' read -r name icon; do
  [ -n "$name" ] || continue

  if printf '%s\n' "$EXISTING" | grep -qxF "$name"; then
    log "skip (exists): $name"
    skipped=$((skipped + 1))
    continue
  fi

  payload="$(node -e 'console.log(JSON.stringify({name:process.argv[1],icon:process.argv[2],isLocation:true}))' "$name" "$icon")"

  if curl -sf -X POST "$BASE/api/v1/entity-types" \
      -H "Authorization: $TOKEN" \
      -H 'Content-Type: application/json' \
      -d "$payload" >/dev/null; then
    log "created: $name ($icon)"
    created=$((created + 1))
  else
    log "FAILED:  $name"
  fi
done <<EOF
$STOWAGE
EOF

printf '\n[seed] %s created, %s already present\n' "$created" "$skipped"
printf '[seed] These are location TYPES. Now create your actual lockers as locations\n'
printf '[seed] in the UI and pick the matching type.\n'
