# Boatbox backup and restore

Written to be followed by a tired person at 3am. Skip the reasoning, follow the commands.

---

## Take a backup

Plug in the USB stick, then:

```bash
cd ~/boatbox
./deploy/backup.sh /media/usb/boatbox-backups
```

It prints a manifest and exits. It is safe to run while Boatbox is running — it does not
stop the service or interrupt anyone using it.

## Restore a backup

```bash
cd ~/boatbox
./deploy/restore.sh /media/usb/boatbox-backups/boatbox-<timestamp>.tar.gz
```

It stops Boatbox, restores, restarts, and verifies the row counts against the manifest.

**Your current data is never deleted.** It is moved to `deploy/data.replaced-<timestamp>`.
If a restore goes wrong, that directory is your way back. Do not delete it until you have
logged in and confirmed everything is there.

---

## Rehearse it (do this before you need it)

A backup you have never restored is a guess. Restore into a scratch directory — your live
data is untouched:

```bash
BOATBOX_DATA_DIR=/tmp/drill ./deploy/restore.sh /media/usb/boatbox-backups/boatbox-<ts>.tar.gz
```

Then log in and open an item **with a photo** — matching row counts do not prove the
attachment files came across. Afterwards, put the service back on the real data:

```bash
docker compose -f deploy/docker-compose.yml down
docker compose -f deploy/docker-compose.yml up -d
```

Do this drill when you install the system, and again whenever you upgrade.

---

## Automate it

`crontab -e` on the mini PC — 03:00 daily:

```cron
0 3 * * * cd /home/<user>/boatbox && ./deploy/backup.sh /media/usb/boatbox-backups >> /var/log/boatbox-backup.log 2>&1
```

Cron runs with a minimal PATH; use absolute paths if `sqlite3` or `docker` are not found.
Check the log occasionally — silent cron failure is the classic way to discover, at the
worst possible moment, that you have no backups.

---

## What is in the archive

| | |
| --- | --- |
| `homebox.db` | The whole inventory. A checkpointed, integrity-checked snapshot. |
| `attachments/` | Every photo, manual and receipt (`<group-uuid>/documents/<hash>`). |
| `boatbox.env` | Config, **including `HBOX_AUTH_API_KEY_PEPPER`**. |
| `MANIFEST.txt` | Counts and checksums, used to verify the restore. |

**The archive is sensitive.** It holds the API key pepper and password hashes.

---

## Off-boat copies

The mini PC and the USB stick sink together. Keep a rotation:

- Two USB sticks, alternating — one stays ashore or in the ditch bag.
- Copy an archive to a laptop or phone when you have a connection you trust.

## Should I encrypt it?

Genuinely a trade-off, not an obvious yes:

- **Encrypt** if the stick travels, gets left in marinas, or is lent out.
- **Do not encrypt** if the only copy lives aboard in a locked locker.

An unencrypted backup you can actually restore beats an encrypted one whose passphrase
went down with the boat. If you do encrypt, the passphrase must live somewhere that is
not the boat:

```bash
age -p -o boatbox-<ts>.tar.gz.age boatbox-<ts>.tar.gz   # encrypt
age -d -o boatbox-<ts>.tar.gz boatbox-<ts>.tar.gz.age   # decrypt, then restore as normal
```

---

## When it goes wrong

**`sqlite3 not installed`** — `sudo apt install sqlite3`. Do this while you still have
internet; it is a hard prerequisite for both scripts.

**`backup directory not writable`** — the USB stick is mounted read-only or not mounted.
Check `lsblk` and `mount`.

**`archive is unreadable`** — that backup is gone. Use an older one. This is exactly why
retention keeps 14, and why you keep a second stick.

**`restored counts do not match the archive`** — the restore is NOT good. Your old data is
still in `deploy/data.replaced-<timestamp>`. Do not delete it. Try an older archive.

**Service will not start after a restore** — `docker compose -f deploy/docker-compose.yml logs`.
Most likely a schema mismatch: the archive came from a newer Boatbox than the image you
are running. Check `schema_version` in `MANIFEST.txt` and use a matching image.

**Everyone's API keys stopped working after a restore** — `HBOX_AUTH_API_KEY_PEPPER` in
`deploy/boatbox.env` no longer matches the one the keys were issued under. Compare against
`deploy/boatbox.env.from-backup`. Logins with a password are unaffected.
