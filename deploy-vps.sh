#!/usr/bin/env bash
if [ -z "${BASH_VERSION:-}" ]; then
  exec bash "$0" "$@"
fi
set -euo pipefail

# ─── Config ─────────────────────────────────────────────────────────────
VPS_HOST="${VPS_HOST:-}"
VPS_USER="${VPS_USER:-root}"
VPS_DIR="/opt/finai-backend"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="$SCRIPT_DIR"

# ─── Colores ────────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*"; exit 1; }

# ─── Validaciones ───────────────────────────────────────────────────────
if [ -z "$VPS_HOST" ]; then
    read -rp "IP o dominio del VPS: " VPS_HOST
    [ -z "$VPS_HOST" ] && error "Debes proporcionar la IP del VPS"
fi

SSH_CMD="ssh -o StrictHostKeyChecking=accept-new ${VPS_USER}@${VPS_HOST}"
SCP_CMD="scp -o StrictHostKeyChecking=accept-new"

info "Conectando a ${VPS_USER}@${VPS_HOST}..."

# ─── Paso 1: Preparar archivos localmente ───────────────────────────────
info "1/5 Preparando archivos..."

# Usar .env como .env.production si no existe uno diferente
if [ ! -f "$BACKEND_DIR/.env" ]; then
    cp "$BACKEND_DIR/.env.production" "$BACKEND_DIR/.env"
    warn "Se creó .env desde .env.production — ¡EDITÁ los valores!"
fi

# ─── Paso 2: Crear directorio remoto ────────────────────────────────────
info "2/5 Preparando VPS..."
$SSH_CMD "mkdir -p ${VPS_DIR}"

# ─── Paso 3: Subir archivos ─────────────────────────────────────────────
info "3/5 Subiendo archivos al VPS..."
$SCP_CMD -r \
    "$BACKEND_DIR/Dockerfile" \
    "$BACKEND_DIR/docker-compose.yml" \
    "$BACKEND_DIR/go.mod" \
    "$BACKEND_DIR/go.sum" \
    "$BACKEND_DIR/.env" \
    "${VPS_USER}@${VPS_HOST}:${VPS_DIR}/"

$SCP_CMD -r \
    "$BACKEND_DIR/cmd" \
    "$BACKEND_DIR/internal" \
    "${VPS_USER}@${VPS_HOST}:${VPS_DIR}/"

# ─── Paso 4: Crear directorio uploads ───────────────────────────────────
info "4/5 Configurando uploads..."
$SSH_CMD "mkdir -p ${VPS_DIR}/uploads && chmod 755 ${VPS_DIR}/uploads"

# ─── Paso 5: Levantar servicios ─────────────────────────────────────────
info "5/5 Levantando servicios..."
$SSH_CMD <<REMOTE_EOF
cd ${VPS_DIR}

# Detener contenedores anteriores si existen
docker compose down 2>/dev/null || true

# Construir y levantar
docker compose up -d --build

# Verificar estado
sleep 5
docker compose ps
echo ""
echo "Logs recientes:"
docker compose logs --tail=20 api
REMOTE_EOF

# ─── Resumen ────────────────────────────────────────────────────────────
echo ""
echo "=============================================="
info "¡Despliegue completado!"
echo "=============================================="
echo ""
echo "  API:    http://${VPS_HOST}:8080"
echo "  MySQL:  ${VPS_HOST}:3307 (solo desde VPS)"
echo ""
echo "  Directorio: ${VPS_DIR}"
echo ""
echo "  Comandos útiles:"
echo "    ssh ${VPS_USER}@${VPS_HOST}"
echo "    cd ${VPS_DIR}"
echo "    docker compose logs -f api      # ver logs"
echo "    docker compose restart api       # reiniciar"
echo "    docker compose down              # detener"
echo "    docker compose up -d --build     # reconstruir"
echo ""
