#!/usr/bin/env bash
#
# Boatbox offline backup.
#
# Produces ONE self-contained, timestamped tarball holding everything needed to
# rebuild the boat's inventory from nothing: the database, every attachment, the
# config, and a manifest to verify the restore against.
#
#   ./deploy/backup.sh /media/usb/boatbox-backups
#
# Runs on the HOST (the mini PC), not inside the container. Requires sqlite3:
#   Debian/Ubuntu:  sudo apt install sqlite3
#   macOS:          preinstalled
#
# Safe to run while Boatbox is live. It never stops the container.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

DATA_DIR="${BOATBOX_DATA_DIR:-$SCRIPT_DIR/data}"
BACKUP_DIR="${1:-${BOATBOX_BACKUP_DIR:-$SCRIPT_DIR/backups}}"
ENV_FILE="${BOATBOX_ENV_FILE:-$SCRIPT_DIR/boatbox.env}"
RETAIN="${BOATBOX_BACKUP_RETAIN:-14}"

STAMP="$(date +%Y%m%d-%H%M%S)"
ARCHIVE="$BACKUP_DIR/boatbox-$STAMP.tar.gz"

log()  { printf '[backup] %s\n' "$*"; }
fail() { printf '[backup] ERROR: %s\n' "$*" >&2; exit 1; }

# --- preflight ------------------------------------------------------------
# Fail loudly and early. A backup script that half-works is worse than none,
# because you find out when you are already in trouble.

command -v sqlite3 >/dev/null 2>&1 || fail "sqlite3 not installed. Debian/Ubuntu: sudo apt install sqlite3"
[ -d "$DATA_DIR" ] || fail "data directory not found: $DATA_DIR"

DB="$DATA_DIR/homebox.db"
[ -f "$DB" ] || fail "database not found: $DB"

mkdir -p "$BACKUP_DIR" || fail "cannot create backup directory: $BACKUP_DIR"
[ -w "$BACKUP_DIR" ] || fail "backup directory not writable: $BACKUP_DIR (USB mounted read-only?)"

# Refuse to start if the destination clearly cannot hold the data.
data_kb=$(du -sk "$DATA_DIR" | awk '{print $1}')
free_kb=$(df -Pk "$BACKUP_DIR" | awk 'NR==2 {print $4}')
if [ "$free_kb" -lt "$data_kb" ]; then
  fail "not enough free space at $BACKUP_DIR (need ~${data_kb}KB, have ${free_kb}KB)"
fi

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

log "data:   $DATA_DIR"
log "target: $ARCHIVE"

# --- 1. database ----------------------------------------------------------
# VACUUM INTO, never `cp`. The database runs in WAL mode, so most recent writes
# live in homebox.db-wal, not homebox.db. Copying the .db file alone can capture
# an almost-empty database — on a fresh install the .db is 4KB while the WAL
# holds 1.8MB. VACUUM INTO takes a proper read lock and writes a consistent,
# fully-checkpointed, defragmented snapshot while the server keeps running.

log "snapshotting database (VACUUM INTO)"
sqlite3 "$DB" "VACUUM INTO '$STAGE/homebox.db'" \
  || fail "database snapshot failed"

# Prove the snapshot is readable before we build a backup around it.
integrity="$(sqlite3 "$STAGE/homebox.db" "PRAGMA integrity_check;" 2>&1)"
[ "$integrity" = "ok" ] || fail "snapshot failed integrity_check: $integrity"
log "integrity_check: ok"

# --- 2. attachments -------------------------------------------------------
# Attachments live alongside the DB as <group-uuid>/documents/<hash>, verified
# against a running instance. Everything in DATA_DIR that is not the sqlite
# files is attachment data.

log "collecting attachments"
mkdir -p "$STAGE/attachments"
find "$DATA_DIR" -mindepth 1 -maxdepth 1 -not -name 'homebox.db*' -exec cp -R {} "$STAGE/attachments/" \; 2>/dev/null || true
attach_files=$(find "$STAGE/attachments" -type f ! -name '*.attrs' | wc -l | tr -d ' ')
log "attachments: $attach_files file(s)"

# --- 3. config ------------------------------------------------------------
# Includes HBOX_AUTH_API_KEY_PEPPER, which MUST survive a restore — without the
# original pepper every issued API key becomes unverifiable. This is also why
# the archive is sensitive; see the encryption note in BACKUP.md.

if [ -f "$ENV_FILE" ]; then
  cp "$ENV_FILE" "$STAGE/boatbox.env"
  log "config: included (contains the API key pepper)"
else
  log "config: WARNING - $ENV_FILE not found, not included"
fi

# --- 4. manifest ----------------------------------------------------------
# What restore.sh checks against, and what a human reads at 3am.

counts="$(sqlite3 "$STAGE/homebox.db" \
  "SELECT (SELECT count(*) FROM entities)||'|'||(SELECT count(*) FROM attachments)||'|'||(SELECT count(*) FROM users)||'|'||(SELECT count(*) FROM groups);")"
entities="${counts%%|*}"; rest="${counts#*|}"
attachments="${rest%%|*}"; rest="${rest#*|}"
users="${rest%%|*}"; groups="${rest##*|}"

db_sha="$(sha256sum "$STAGE/homebox.db" 2>/dev/null | awk '{print $1}' \
  || shasum -a 256 "$STAGE/homebox.db" | awk '{print $1}')"

cat > "$STAGE/MANIFEST.txt" <<EOF
Boatbox backup
created:            $(date -u +%Y-%m-%dT%H:%M:%SZ)
host:               $(hostname)
source:             $DATA_DIR
schema_version:     $(sqlite3 "$STAGE/homebox.db" "SELECT max(version_id) FROM goose_db_version;" 2>/dev/null || echo unknown)
sqlite_version:     $(sqlite3 --version | awk '{print $1}')
integrity_check:    ok

entities:           $entities
attachments_rows:   $attachments
attachment_files:   $attach_files
users:              $users
groups:             $groups

homebox.db sha256:  $db_sha

Restore with:  ./deploy/restore.sh <this-archive>
EOF

# --- 5. archive -----------------------------------------------------------
log "writing archive"
tar -czf "$ARCHIVE" -C "$STAGE" . || fail "archive creation failed"

# Verify the archive actually reads back. An unverified backup is a rumour.
tar -tzf "$ARCHIVE" >/dev/null 2>&1 || fail "archive failed verification: $ARCHIVE"

# Flush to physical media before anyone yanks the USB stick.
sync

size="$(du -h "$ARCHIVE" | awk '{print $1}')"
log "archive verified: $ARCHIVE ($size)"

# --- 6. retention ---------------------------------------------------------
# Keep the newest RETAIN archives. Only ever touches files matching our own
# naming pattern, so pointing this at a shared drive cannot eat anything else.

if [ "$RETAIN" -gt 0 ]; then
  # Portable: mapfile is bash 4+, and macOS still ships bash 3.2.
  ls -1t "$BACKUP_DIR"/boatbox-*.tar.gz 2>/dev/null | tail -n +$((RETAIN + 1)) | while IFS= read -r f; do
    [ -n "$f" ] || continue
    log "pruning old backup: $(basename "$f")"
    rm -f "$f"
  done
fi

log "done"
printf '\n'
cat "$STAGE/MANIFEST.txt"
