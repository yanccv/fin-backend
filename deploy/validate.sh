#!/bin/bash
set -euo pipefail

BASE_URL="${1:-http://backend.finplusca.local}"
PASS=0
FAIL=0

check() {
    local desc="$1"
    local method="$2"
    local path="$3"
    local expected="$4"
    shift 4

    status=$(curl -s -o /dev/null -w "%{http_code}" -X "$method" "$BASE_URL$path" "$@" 2>/dev/null || echo "000")
    if [ "$status" = "$expected" ]; then
        echo "  PASS  $method $path → $status"
        PASS=$((PASS + 1))
    else
        echo "  FAIL  $method $path → $status (expected $expected): $desc"
        FAIL=$((FAIL + 1))
    fi
}

echo "=== Phase 3 Validation: Go API Proxy ==="
echo

echo "--- Public Endpoints ---"
check "health" GET /api/health 200

check "list countries" GET /api/pais/list 200
check "list cities" GET "/api/ciudades?idPais=1" 200
check "list advisory areas" GET /api/aasesoria 200
check "list professions" GET /api/profesiones 200
check "list profiles" GET /api/perfiles 200
check "list pages" GET /api/pages 200
check "list courses" GET /api/course/list 200
check "list published courses" GET /api/course/publish 200
check "list published sessions" GET /api/session/publish 200
check "list ad types" GET /api/publicity-type 200
check "list ad prices" GET /api/publicity-price 200
check "list ad sections" GET /api/publicity-seccion 200

echo
echo "--- Contact & Subscribe ---"
check "submit contact" POST /api/contact 400
check "subscribe" POST /api/suscripciones 400

echo
echo "--- Auth (expect error without body) ---"
check "login (no body)" POST /api/usuarios/login 400
check "register (no body)" POST /api/usuarios/add 400

echo
echo "--- Protected Endpoints (expect 401 without token) ---"
check "list users" GET /api/usuarios 401
check "update user" POST /api/usuarios/update 401
check "list all ads" GET /api/publicidad/listall 401
check "create ad" POST /api/publicidad/add 401
check "list categories" POST /api/categorias/list 401
check "renew token" POST /api/session/renew 401
check "create payment" POST /api/pay 401
check "list menus" GET /api/menu/list 401
check "list social" GET /api/rsociales/1 401
check "list services" GET /api/servicios 401
check "list prices all" GET /api/publicity-price-all 401
check "formatted prices" GET /api/pay/prices 401

echo
echo "--- Angular Path Rewriting (non-/api/ → Go) ---"
check "health via rewrite" GET /health 200
check "pages via rewrite" GET /pages 200
check "professions via rewrite" GET /profesiones 200

echo
echo "--- Services Running? ---"
echo "  Check Go container: docker ps | grep newfinapi-go"
echo "  Check nginx config:  nginx -t"

echo
echo "============================="
echo "  PASS: $PASS   FAIL: $FAIL"
echo "============================="

exit $((FAIL > 0 ? 1 : 0))
