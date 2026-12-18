#!/bin/sh
# Backup diario de PostgreSQL (BD fin) — Fase 5 del PLAN_MIGRACION_POSTGRESQL.md
# Instalacion en VPS (crontab -e):
#   0 3 * * * /opt/fin-api/deploy/backup-pg.sh >> /var/log/fin-backup.log 2>&1
set -eu

BACKUP_DIR="${BACKUP_DIR:-/var/backups/fin-pg}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"
CONTAINER="${CONTAINER:-finai-pg}"
PGUSER="${DB_FIN_USER:-postgres}"
PGDB="${DB_FIN_NAME:-fin}"

mkdir -p "$BACKUP_DIR"
STAMP="$(date +%Y%m%d_%H%M%S)"
FILE="$BACKUP_DIR/${PGDB}-${STAMP}.dump"

docker exec "$CONTAINER" pg_dump -U "$PGUSER" -d "$PGDB" -Fc -Z6 > "$FILE"
echo "$(date '+%F %T') backup OK -> $FILE ($(du -h "$FILE" | cut -f1))"

find "$BACKUP_DIR" -name "${PGDB}-*.dump" -mtime "+$RETENTION_DAYS" -delete
echo "$(date '+%F %T') retencion aplicada: ${RETENTION_DAYS} dias"

# Restauracion de emergencia:
#   docker exec -i finai-pg pg_restore -U postgres -d fin --clean --if-exists < archivo.dump
