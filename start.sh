#!/usr/bin/env bash
if [ -z "${BASH_VERSION:-}" ]; then
  exec bash "$0" "$@"
fi
set -euo pipefail
#!/usr/bin/env bash
# Lanza la API (docker compose) en modo prod o dev.
#
#   prod -> usa .env          (credenciales reales)
#   dev  -> usa .env.example  (credenciales de ejemplo)
#
# Uso:
#   ./start.sh prod
#   ./start.sh dev
#
# Requiere que PostgreSQL (finai-pg) y MySQL (finai-mysql) estén corriendo
# y unidos a la red externa fin-network-db.

#set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

MODE="${1:-}"

case "$MODE" in
  prod)
    ENV_FILE=".env"
    COMPOSE_FILE="docker-compose.yml"
    ;;
  dev)
    ENV_FILE=".env.example"
    COMPOSE_FILE="docker-compose.local.yml"
    ;;
  *)
    echo "Uso: $(basename "$0") {prod|dev}" >&2
    echo "  prod -> .env" >&2
    echo "  dev  -> .env.example" >&2
    exit 1
    ;;
esac

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Error: no existe '$SCRIPT_DIR/$ENV_FILE'." >&2
  if [[ "$MODE" == "prod" ]]; then
    echo "Copia .env.example a .env y define las credenciales." >&2
  fi
  exit 1
fi

# El compose resuelve env_file con ${ENV_FILE:-.env}.
export ENV_FILE

# Aviso si las bases no están levantadas o no comparten la red.
if ! docker network inspect fin-network-db >/dev/null 2>&1; then
  echo "Aviso: no existe la red 'fin-network-db'." >&2
  echo "       Levántala con: cd ../postgres && ./start.sh prod" >&2
  echo "                      cd ../mysql    && ./start.sh prod" >&2
else
  for name in finai-pg finai-mysql; do
    if ! docker ps --format '{{.Names}}' | grep -qx "$name"; then
      echo "Aviso: el contenedor '$name' no está corriendo." >&2
      echo "       La API fallará al conectar a la base correspondiente." >&2
    fi
  done
fi

echo "-> Modo: $MODE (env-file: $ENV_FILE)"
docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" up -d --build
docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" ps
