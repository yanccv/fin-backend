#!/usr/bin/env bash
if [ -z "${BASH_VERSION:-}" ]; then
  exec bash "$0" "$@"
fi
set -euo pipefail

TARGET_DIR="."
ENV_FILE="./.env"

if [[ ! -d "$TARGET_DIR" ]]; then
  echo "Error: el directorio '$TARGET_DIR' no existe." >&2
  exit 1
fi

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Error: no se encontro el archivo '$ENV_FILE'." >&2
  exit 1
fi

# Obtener UID y GID numericos del directorio actual (soporta GNU/Linux y macOS/BSD)
if stat -c '%u:%g' "$TARGET_DIR" >/dev/null 2>&1; then
  IFS=':' read -r DIR_UID DIR_GID < <(stat -c '%u:%g' "$TARGET_DIR")
else
  IFS=':' read -r DIR_UID DIR_GID < <(stat -f '%u:%g' "$TARGET_DIR")
fi

# Respaldo rapido antes de modificar ./.env
cp "$ENV_FILE" "${ENV_FILE}.bak"

upsert_env_var() {
  local key="$1"
  local val="$2"
  local file="$3"
  local tmp_file

  tmp_file="$(mktemp)"

  if grep -qE "^${key}=" "$file"; then
    awk -v k="$key" -v v="$val" '
      BEGIN { FS=OFS="=" }
      $1 == k { $2 = v }
      { print }
    ' "$file" > "$tmp_file"
  else
    cat "$file" > "$tmp_file"
    printf '%s=%s\n' "$key" "$val" >> "$tmp_file"
  fi

  mv "$tmp_file" "$file"
}

upsert_env_var "DB_UID" "$DIR_UID" "$ENV_FILE"
upsert_env_var "DB_GID" "$DIR_GID" "$ENV_FILE"

echo "Actualizado $ENV_FILE -> DB_UID=$DIR_UID, DB_GID=$DIR_GID (respaldo en ${ENV_FILE}.bak)"