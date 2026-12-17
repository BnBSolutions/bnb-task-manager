#!/bin/sh
# Weekly PostgreSQL backup. Every hour it checks the newest dump in /backups;
# when there is none, or it is older than BACKUP_EVERY_DAYS days, it makes a
# new one. Restarts never cause a missed or doubled backup. Keeps the newest
# BACKUP_KEEP dumps.
#   Run one now:  docker compose -f docker-compose.prod.yml exec backup sh /backup.sh now
set -eu
EVERY=${BACKUP_EVERY_DAYS:-7}
KEEP=${BACKUP_KEEP:-8}
DIR=${BACKUP_DIR:-/backups}

backup() {
	name="$DIR/bnb-$(date -u +%Y-%m-%d_%H%M).dump"
	if pg_dump --format=custom --no-owner --file="$name.part"; then
		mv "$name.part" "$name"
		echo "backup: wrote $name ($(du -h "$name" | cut -f1))"
	else
		rm -f "$name.part"
		echo "backup: FAILED" >&2
		return 1
	fi
	ls -1t "$DIR"/bnb-*.dump 2>/dev/null | tail -n +"$((KEEP + 1))" | xargs -r rm -f
}

mkdir -p "$DIR"
if [ "${1:-}" = "now" ]; then
	backup
	exit
fi

while true; do
	recent=$(find "$DIR" -name 'bnb-*.dump' -mtime -"$EVERY" | head -n 1)
	if [ -z "$recent" ]; then
		backup || true
	fi
	sleep 3600
done
