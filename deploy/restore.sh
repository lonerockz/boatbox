#!/usr/bin/env bash
#
# Boatbox restore — rebuild the boat's inventory from a backup archive.
#
#   ./deploy/restore.sh /media/usb/boatbox-backups/boatbox-20260829-185955.tar.gz
#
# Practise this BEFORE you need it. A backup you have never restored is a guess.
# Restore into a scratch directory to rehearse without touching live data:
#   BOATBOX_DATA_DIR=/tmp/drill ./deploy/restore.sh <archive>
#
# This script never deletes your current data. It moves it aside to
# <data-dir>.replaced-<timestamp> so a botched restore is always reversible.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

ARCHIVE="${1:-}"
DATA_DIR="${BOATBOX_DATA_DIR:-$SCRIPT_DIR/data}"
COMPOSE="$SCRIPT_DIR/docker-compose.yml"
RESTORE_ENV="${BOATBOX_RESTORE_ENV:-ask}"

log()  { printf '[restore] %s\n' "$*"; }
fail() { printf '[restore] ERROR: %s\n' "$*" >&2; exit 1; }

[ -n "$ARCHIVE" ] || fail "usage: $0 <archive.tar.gz>"
[ -f "$ARCHIVE" ] || fail "archive not found: $ARCHIVE"
command -v sqlite3 >/dev/null 2>&1 || fail "sqlite3 not installed. Debian/Ubuntu: sudo apt install sqlite3"

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

# --- 1. unpack and validate BEFORE touching anything live -----------------

log "unpacking $ARCHIVE"
tar -xzf "$ARCHIVE" -C "$STAGE" || fail "archive is unreadable — try an older backup"

[ -f "$STAGE/homebox.db" ] || fail "archive contains no homebox.db"

integrity="$(sqlite3 "$STAGE/homebox.db" "PRAGMA integrity_check;" 2>&1)"
[ "$integrity" = "ok" ] || fail "database in archive is corrupt: $integrity"
log "integrity_check: ok"

if [ -f "$STAGE/MANIFEST.txt" ]; then
  printf '\n'; cat "$STAGE/MANIFEST.txt"; printf '\n'
else
  log "WARNING: no MANIFEST.txt — cannot verify counts after restore"
fi

exp_entities="$(sqlite3 "$STAGE/homebox.db" "SELECT count(*) FROM entities;")"
exp_users="$(sqlite3 "$STAGE/homebox.db" "SELECT count(*) FROM users;")"

# --- 2. confirm ------------------------------------------------------------

if [ "${BOATBOX_FORCE:-}" != "1" ]; then
  printf '[restore] This will replace the contents of: %s\n' "$DATA_DIR"
  printf '[restore] Current data is moved aside, not deleted. Continue? [y/N] '
  read -r reply
  case "$reply" in [yY]*) ;; *) fail "aborted by user" ;; esac
fi

# --- 3. stop the service ---------------------------------------------------
# SQLite must not be written while we swap files underneath it.

if [ -f "$COMPOSE" ] && command -v docker >/dev/null 2>&1; then
  if docker compose -f "$COMPOSE" ps --status running 2>/dev/null | grep -q boatbox; then
    log "stopping boatbox"
    docker compose -f "$COMPOSE" down || fail "could not stop the container"
    STOPPED=1
  fi
fi

# --- 4. move the old data aside, never delete it --------------------------

if [ -d "$DATA_DIR" ] && [ -n "$(ls -A "$DATA_DIR" 2>/dev/null)" ]; then
  ASIDE="$DATA_DIR.replaced-$(date +%Y%m%d-%H%M%S)"
  log "moving existing data aside: $ASIDE"
  mv "$DATA_DIR" "$ASIDE"
fi
mkdir -p "$DATA_DIR"

# --- 5. restore ------------------------------------------------------------
# Only the .db is restored: -wal and -shm are rebuilt by SQLite on open, and the
# snapshot is already fully checkpointed. Copying stale WAL files over a fresh
# database is a classic way to corrupt it.

log "restoring database"
cp "$STAGE/homebox.db" "$DATA_DIR/homebox.db"

if [ -d "$STAGE/attachments" ]; then
  log "restoring attachments"
  find "$STAGE/attachments" -mindepth 1 -maxdepth 1 -exec cp -R {} "$DATA_DIR/" \; 2>/dev/null || true
fi

if [ -f "$STAGE/boatbox.env" ]; then
  case "$RESTORE_ENV" in
    yes) cp "$STAGE/boatbox.env" "$SCRIPT_DIR/boatbox.env"; log "config restored" ;;
    no)  log "config in archive skipped (BOATBOX_RESTORE_ENV=no)" ;;
    *)
      if [ -f "$SCRIPT_DIR/boatbox.env" ]; then
        cp "$STAGE/boatbox.env" "$SCRIPT_DIR/boatbox.env.from-backup"
        log "existing config kept; archived copy saved as deploy/boatbox.env.from-backup"
        log "NOTE: if HBOX_AUTH_API_KEY_PEPPER differs between them, previously issued"
        log "      API keys will stop working. Compare the two before discarding."
      else
        cp "$STAGE/boatbox.env" "$SCRIPT_DIR/boatbox.env"; log "config restored"
      fi
      ;;
  esac
fi

# --- 6. restart and verify -------------------------------------------------

if [ "${STOPPED:-0}" = "1" ]; then
  log "starting boatbox"
  docker compose -f "$COMPOSE" up -d || fail "restored data is in place, but the container failed to start"

  log "waiting for health"
  for i in $(seq 1 30); do
    if curl -sf http://localhost:7745/api/v1/status >/dev/null 2>&1; then
      log "service healthy"
      break
    fi
    [ "$i" = "30" ] && fail "service did not become healthy — check: docker compose -f $COMPOSE logs"
    sleep 2
  done
fi

got_entities="$(sqlite3 "$DATA_DIR/homebox.db" "SELECT count(*) FROM entities;")"
got_users="$(sqlite3 "$DATA_DIR/homebox.db" "SELECT count(*) FROM users;")"

printf '\n[restore] verification\n'
printf '  entities: expected %s, got %s\n' "$exp_entities" "$got_entities"
printf '  users:    expected %s, got %s\n' "$exp_users" "$got_users"

if [ "$exp_entities" != "$got_entities" ] || [ "$exp_users" != "$got_users" ]; then
  fail "restored counts do not match the archive — do NOT delete the .replaced- directory"
fi

log "restore complete and verified"
log "log in and spot-check a few items with photos before trusting this."
