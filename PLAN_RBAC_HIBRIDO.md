# Plan — Módulo RBAC Híbrido (Full-stack)

## Estado actual del esquema

| Tabla | Rol | Estado |
|---|---|---|
| `perfiles` | Roles (Asesor, Operador, Administrador General, Usuario…) con flag `admin` | ✅ |
| `menu` | Árbol de menús + template de permisos JSON por menú | ✅ |
| `uperfiles` | Perfil×Menú con permisos JSON por perfil (núcleo RBAC) | ⚠️ sin UNIQUE (idperfil,idmenu) |
| `musuarios` | Usuario×Uperfil con permisos JSON (override por-usuario) | ⚠️ solo lectura, sin API |
| `dtusuarios` | Usuario→Perfiles (asignación de roles) | ✅ |
| `permisos` | Legado perfil→permiso | ⚠️ vacía (código muerto) |
| `permisosa` | Catálogo: add, edit, visibility, delete, verified | ✅ |

---

## Fase A — Base de datos

**Archivo:** `docker/mysql/init/02-fin.sql` + VPS vía SQL directo (sin recrear contenedor)

### A1. UNIQUE KEY en uperfiles
```sql
ALTER TABLE uperfiles ADD UNIQUE KEY uq_perfil_menu (idperfil, idmenu);
```
- Corrige `AssignToProfile` (hoy usa `ON DUPLICATE KEY UPDATE` sobre PK auto-increment → puede duplicar filas).

### A2. Verificar PK compuesta en musuarios
- Ya es `(idusuario, iduperfiles)` — OK.

### A3. No tocar perfiles, menu, dtusuarios, permisosa
- Tabla legacy `permisos` se deja vacía; `ListPermisos` se reorienta a `permisosa`.

---

## Fase B — Backend

### B1. Extender claims JWT

**Archivos:** `internal/service/auth_service.go`, `internal/middleware/auth.go`

- `TokenPayload` y `UserClaims` agregan:
  - `Perfiles []Perfil` (roles del usuario)
  - `Admin bool` (flag admin del perfil con mayor jerarquía)
  - `Permisos map[int]map[string]bool` (menuID → {add, edit, delete, verified, visibility})
- `Login` resuelve el mapa de permisos del usuario (fusionando `uperfiles` + `musuarios`) y lo embebe en el token.
- `RenewToken` re-resuelve el mapa.

### B2. Resolución de permisos

**Archivo:** `internal/repository/menu_repo.go`

Nuevo método:
```go
func (r *MenuRepository) FindPermissionsByUser(ctx context.Context, userID int) (map[int]map[string]bool, error)
```
- Base por perfil: `uperfiles` → menú + permisos JSON.
- Override por usuario: `musuarios` sobre `uperfiles` del usuario.
- Sin `ANY_VALUE`/`GROUP BY` arbitrario: por menú, default del perfil primero, override del usuario gana.

Mantener `FindByUser` para el árbol de navegación.

### B3. Middleware RequirePermission

**Archivo:** `internal/middleware/permission.go` (nuevo)

- Lee `claims.Permisos` y valida `permisos[menuID][action]`.
- Fallback: si el claim no trae permisos (token viejo), resuelve desde DB.
- Se aplica con:
  ```go
  r.With(auth, middleware.RequirePermission(menuID, "edit"))
  ```

### B4. Aplicar a rutas sensibles

**Archivo:** `internal/router/router.go`

- Rutas de `configuracion/*` (menu, perfiles, impuestos, entes, profesiones, páginas, categorías, servicios, publicidad, RSS): exigir `visibility` para GET y `add/edit/delete` para mutaciones.
- `perfiles/saveMenus`, `perfiles/add|edit|delete`, `menu/add|edit|move`: exigir permiso correspondiente.
- `usuarios/list`, `usuarios/update`: exigir `edit`/`visibility` del menú "Listado de Usuarios" (id 23).
- Solo `admin=true` (o perfil Administrador General id=8) puede gestionar perfiles/menús/permisos.

### B5. Gestión de overrides por-usuario (musuarios)

**Archivos:** `internal/repository/musuario_repo.go` (nuevo), `internal/handler/permiso.go` (nuevo)

- `GET /api/permisos/overrides/{idUsuario}` — lista overrides actuales.
- `POST /api/permisos/overrides` — upsert de overrides:
  ```json
  {
    "idusuario": 8,
    "overrides": [
      { "idmenu": 23, "permisos": { "add": true, "edit": true, "delete": true, "verified": true, "visibility": true } }
    ]
  }
  ```
- `DELETE /api/permisos/overrides` — limpiar override de un menú para un usuario.

### B6. Fix ListPermisos

**Archivo:** `internal/handler/misc.go:925`

- Leer de `permisosa` (catálogo de claves) en vez de `permisos` (vacía).

### B7. Default profile en registro

**Archivo:** `internal/handler/auth.go` — `RegisterUser`

- Insertar en `dtusuarios` el perfil "Usuario" (id=9) al crear la cuenta.

---

## Fase C — Frontend

### C1. RbacService

**Archivo:** `src/app/servicios/rbac.service.ts` (nuevo)

- Al login/dashboard: `GET /api/permisos/me` que devuelve `{perfiles, admin, permisos, menu}` (los mismos del token + menú completo).
- Cache en memoria + `localStorage['rbac']`.
- Métodos: `can(menuId|link, action)`, `isAdmin()`, `getMenu()`, `getPerfiles()`.
- Guarda `userInfo` actualizado tras login (agregar perfiles).

### C2. PermisosGuard

**Archivo:** `src/app/utils/permisos.guard.ts` (nuevo)

- Recibe `data.permiso = { link: string, action: string }` por ruta.
- Resuelve el `menuId` vía `RbacService` (match por `link` de la lista de menús).
- Llama `can()`.
- Se aplica a las rutas de `dashboard-routing.module.ts` y módulos hijos.

### C3. PermisoDirective

**Archivo:** `src/app/directives/permiso.directive.ts` (nuevo)

- `*appPermiso="'usuarios/usuarios-list:edit'"` → oculta el elemento si `!can(link, action)`.

### C4. Navbar

**Archivo:** `src/app/componentes/common/share-dashboard/navbar-dashboard/navbar-dashboard.component.ts`

- Consumir menú cacheado del `RbacService` en vez de re-fetch en cada constructor.

### C5. UI de overrides por-usuario

**Archivos:** `src/app/componentes/dashboard/perfil/perfil.component.ts/html`

- Nueva pestaña/diálogo "Permisos del usuario".
- Lista el árbol de menús con permisos resueltos.
- Toggle por acción.
- Guarda vía `POST /api/permisos/overrides`.

### C6. Limpieza legacy

**Archivo:** `src/app/componentes/dashboard/view-menus/view-menus.component.ts`

- Eliminar envío de `permisosm: '[{}]'`; usar solo `permisosp`.

---

## Verificación

### Backend
```bash
cd /srv/http/gits/fin-ai/backend
go build ./... && go vet ./... && go test ./...
golangci-lint run ./...
```

### Frontend
```bash
cd /srv/http/gits/fin-ai/frontend
npx ng build
```

### VPS
```bash
# SQL sin recrear contenedor
ssh -i ~/.ssh/fin/key_vps -p 2222 ubuntu@144.217.85.242 \
  "docker exec -i finai-db mysql -u root -p'...' fin < /dev/stdin" < ALTER.sql

# Backend
rsync -avz --exclude='uploads' --exclude='mysql' -e "ssh -i ~/.ssh/fin/key_vps -p 2222" \
  /srv/http/gits/fin-ai/backend/ ubuntu@144.217.85.242:/opt/finai-backend/
ssh -i ~/.ssh/fin/key_vps -p 2222 ubuntu@144.217.85.242 \
  "cd /opt/finai-backend && sudo docker compose build api && sudo docker compose up -d --force-recreate --no-deps api"

# Frontend
rsync -avz --exclude='node_modules' -e "ssh -i ~/.ssh/fin/key_vps -p 2222" \
  /srv/http/gits/fin-ai/frontend/ ubuntu@144.217.85.242:/opt/finai-frontend/src/app/
```
