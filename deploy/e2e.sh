#!/bin/bash
set -euo pipefail

BASE="${1:-http://backend.finplusca.local:8081}"
PASS=0
FAIL=0

check() {
    local desc="$1" method="$2" path="$3" expected="$4"
    shift 4
    status=$(curl -s -o /dev/null -w "%{http_code}" -X "$method" "$BASE$path" "$@" 2>/dev/null || echo "000")
    if [ "$status" = "$expected" ]; then
        echo "  PASS  $method $path → $status  ($desc)"
        PASS=$((PASS + 1))
    else
        local body
        body=$(curl -s -X "$method" "$BASE$path" "$@" 2>/dev/null)
        echo "  FAIL  $method $path → $status (expected $expected): $desc"
        echo "        body: $body"
        FAIL=$((FAIL + 1))
    fi
}

echo "=== E2E: Full API Flow ==="
echo

# === Login with pre-created test user ===
echo "--- Login ---"
LOGIN=$(curl -s -X POST "$BASE/api/usuarios/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"e2e-test@finplusca.local","password":"TestPass123!"}')
TOKEN=$(echo "$LOGIN" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
if [ -n "$TOKEN" ]; then
    echo "  PASS  Login → token obtained"
    PASS=$((PASS + 1))
else
    echo "  FAIL  Login → no token: $LOGIN"
    FAIL=$((FAIL + 1))
    echo "Cannot proceed without token. Exiting."
    exit 1
fi

AUTH="Authorization: Bearer $TOKEN"

# === Search users ===
echo
echo "--- User Operations ---"
check "search users" GET "/api/usuarios/searchUsers" 200 -H "$AUTH"
check "get asesores" GET "/api/usuarios/getAsesores" 200 -H "$AUTH"
check "list users" GET "/api/usuarios/list" 200 -H "$AUTH"

# === Pages ===
echo
echo "--- Pages ---"
check "list all pages" GET "/api/pages/listall" 200 -H "$AUTH"
check "search pages" GET "/api/pages/search?searchPhrase=&page=1&numRows=10" 200 -H "$AUTH"

PAGE_SAVE=$(curl -s -X POST "$BASE/api/pages/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"pagina":"E2E Test Page","estatus":1}')
echo "  Create page: $PAGE_SAVE"

# === Categories ===
echo
echo "--- Categories ---"
check "list categories" POST "/api/categorias/listall" 200 -H "$AUTH" -H "Content-Type: application/json" -d '{}'
check "search categories" GET "/api/categorias/search" 200 -H "$AUTH"

CAT_SAVE=$(curl -s -X POST "$BASE/api/categorias/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"categoria":"E2E Test Cat","estatus":1}')
echo "  Create category: $CAT_SAVE"

# === Subcategories ===
echo
echo "--- Subcategories ---"
check "list subcategories" POST "/api/subcategorias/list" 200 -H "$AUTH" -H "Content-Type: application/json" -d '{}'

# === Services ===
echo
echo "--- Services ---"
check "list all servicios" GET "/api/servicios/listall" 200 -H "$AUTH"
check "search servicios" GET "/api/servicios/search?searchPhrase=&page=1&numRows=10" 200 -H "$AUTH"

SERV_SAVE=$(curl -s -X POST "$BASE/api/servicios/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"servicio":"E2E Test Service","estatus":1}')
echo "  Create service: $SERV_SAVE"

# === Professions ===
echo
echo "--- Professions ---"
check "list all profesiones" GET "/api/profesiones/listall" 200 -H "$AUTH"
check "search profesiones" GET "/api/profesiones/search?searchPhrase=&page=1&numRows=10" 200 -H "$AUTH"

PROF_SAVE=$(curl -s -X POST "$BASE/api/profesiones/save" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"profesion":"E2E Test Prof","estatus":1}')
echo "  Create profession: $PROF_SAVE"

# === Advisory Areas ===
echo
echo "--- Advisory Areas ---"
check "list all aasesoria" GET "/api/aasesoria/listall" 200 -H "$AUTH"
check "search aasesoria" GET "/api/aasesoria/search?searchPhrase=&page=1&numRows=10" 200 -H "$AUTH"

AAS_SAVE=$(curl -s -X POST "$BASE/api/aasesoria/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"aasesoria":"E2E Test Area","estatus":1}')
echo "  Create advisory area: $AAS_SAVE"

# === Profiles ===
echo
echo "--- Profiles ---"
check "get profile menus" GET "/api/perfiles/getMenus/1" 200 -H "$AUTH"

PROF_SAVE=$(curl -s -X POST "$BASE/api/perfiles/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"perfil":"E2E Test Profile","estatus":1,"admin":0}')
echo "  Create profile: $PROF_SAVE"

# === Social Networks ===
echo
echo "--- Social Networks ---"
check "list all rsociales" GET "/api/rsociales/listall" 200 -H "$AUTH"
check "list by user" GET "/api/rsociales/1" 200 -H "$AUTH"

RSS_SAVE=$(curl -s -X POST "$BASE/api/rsociales/save" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"idUsuario":1,"link":"https://test.com/e2e","nombre":"E2E Test","idRsocial":1}')
echo "  Create social network: $RSS_SAVE"

# === Menu ===
echo
echo "--- Menu ---"
check "list menus" GET "/api/menu/list" 200 -H "$AUTH"
check "list by user" GET "/api/menu/listByUser/1" 200 -H "$AUTH"

# === Entes (Entities) ===
echo
echo "--- Entes ---"
ENTE_SAVE=$(curl -s -X POST "$BASE/api/entes/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"nombre":"E2E Test Ente","siglas":"E2E","tipo":"Prueba","rif":"J-123456789","idpais":1}')
echo "  Create ente: $ENTE_SAVE"
check "list entes" GET "/api/entes/list" 200 -H "$AUTH"

# === Impuestos (Taxes) ===
echo
echo "--- Taxes ---"
TAX_SAVE=$(curl -s -X POST "$BASE/api/impuestos/add" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"descripcion":"E2E Test Tax","tasa":16,"estatus":1}')
echo "  Create tax: $TAX_SAVE"
check "list impuestos" GET "/api/impuestos/list" 200 -H "$AUTH"

# === Publicity Types ===
echo
echo "--- Publicity Types ---"
check "list all types" GET "/api/publicity-type/listall" 200 -H "$AUTH"
check "search types" GET "/api/publicity-type/search" 200 -H "$AUTH"

# === Publicity Prices ===
echo
echo "--- Publicity Prices ---"
check "list all prices" GET "/api/publicity-price/listall" 200 -H "$AUTH"
check "search prices" GET "/api/publicity-price/search" 200 -H "$AUTH"

# === Publicity Secciones ===
echo
echo "--- Publicity Secciones ---"
check "list all secciones" GET "/api/publicity-seccion/listall" 200 -H "$AUTH"
check "search secciones" GET "/api/publicity-seccion/search" 200 -H "$AUTH"

# === Estados (States) ===
echo
echo "--- Estados ---"
check "list estados by pais" GET "/api/estados/list/1" 200 -H "$AUTH"

# === Permisos ===
echo
echo "--- Permisos ---"
check "list permisos by profile" GET "/api/permisos/list/1" 200 -H "$AUTH"

# === Session Operations ===
echo
echo "--- Session ---"
check "session details" GET "/api/session/details/1" 200 -H "$AUTH"
check "renew token" POST "/api/session/renew" 200 -H "$AUTH" -H "Content-Type: application/json" -d "{\"token\":\"$TOKEN\"}"

# === PayPal Prices ===
echo
echo "--- PayPal ---"
check "list formatted prices" GET "/api/pay/prices" 200 -H "$AUTH"

# === Publicidad ===
echo
echo "--- Publicidad ---"
check "list all ads" GET "/api/publicidad/listall" 200 -H "$AUTH"
check "list active ads" GET "/api/publicidad/list" 200 -H "$AUTH"
check "search ads" GET "/api/publicidad/search" 200 -H "$AUTH"

# === Password Update ===
echo
echo "--- Password Update ---"
PW_SAVE=$(curl -s -X PUT "$BASE/api/usuarios/updatepass" -H "Content-Type: application/json" -H "$AUTH" \
  -d '{"id":1,"clave":"NewTestPass456!","rclave":"NewTestPass456!"}')
echo "  Update password: $PW_SAVE"

# === Submit Contact ===
echo
echo "--- Contact ---"
check "submit contact" POST "/api/contact/add" 400 -H "Content-Type: application/json" -d '{"nombre":"Test"}'

# === Subscribe ===
echo
echo "--- Subscribe ---"
check "subscribe" POST "/api/suscripciones/add" 400 -H "Content-Type: application/json" -d '{}'

echo
echo "============================="
echo "  PASS: $PASS   FAIL: $FAIL"
echo "============================="

# === Cleanup ===
curl -s -X POST "$BASE/api/usuarios/login" -H "Content-Type: application/json" \
  -d '{"email":"e2e-test@finplusca.local","password":"TestPass123!"}' > /dev/null 2>&1
docker exec newfin-db mysql -uroot -p'kt9%W.dxdX=92^%K' fin \
  -e "DELETE FROM pages WHERE titulo = 'E2E Test Page'" 2>/dev/null
docker exec newfin-db mysql -uroot -p'kt9%W.dxdX=92^%K' fin \
  -e "DELETE FROM entes WHERE rif LIKE 'J-123456789%' OR rif = 'J-111111111'" 2>/dev/null
docker exec newfin-db mysql -uroot -p'kt9%W.dxdX=92^%K' fin \
  -e "DELETE FROM impuestos WHERE descripcion LIKE 'E2E%'" 2>/dev/null

exit $((FAIL > 0 ? 1 : 0))
