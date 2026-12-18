# Backend Fin-AI

API REST del proyecto Fin/FinPlus. Expone autenticación, gestión de usuarios, perfiles y permisos, catálogos, publicidad, pagos con PayPal, sesiones/cursos (Chamilo) y carga de archivos.

## Stack

| Componente | Tecnología |
|---|---|
| Lenguaje | Go 1.26 |
| Router | [`chi/v5`](https://github.com/go-chi/chi) (no cobra/gin) |
| Acceso a datos | `sqlx` con SQL crudo (sin ORM) |
| PostgreSQL | `pgx/v5/stdlib` (driver `pgx`) para la BD `fin` |
| MySQL | `go-sql-driver/mysql` para `fondoint_chamilo` |
| Autenticación | JWT HS256 (`golang-jwt/jwt/v5`), contraseñas con `bcrypt` |
| Validación | `go-playground/validator/v10` |
| Logging | `log/slog` (JSON en stdout) |
| Migraciones | golang-migrate (`migrations/`) |
| Tests | `testify` + `testcontainers-go` (tags `integration`) |

## Estructura

```
cmd/api/                 punto de entrada: config → repos → services → handlers → router
internal/config/         configuración desde variables de entorno (.env)
internal/model/          structs de dominio y DTOs
internal/repository/     SQL por motor; ctx context.Context como primer parámetro
internal/service/        lógica de negocio (auth, captcha, permisos, archivos, mail, PayPal)
internal/handler/        handlers HTTP; respondJSON/respondError desde helpers.go
internal/middleware/     Auth, OptionalAuth, CORS, rate limit, security headers, logging
internal/router/         todas las rutas /api
migrations/              esquema versionado de PostgreSQL (000001_init)
deploy/                  scripts de migración/backup
```

Convenciones: `snake_case.go`, errores envueltos con `fmt.Errorf("contexto: %w", err)`, `ctx := r.Context()` en handlers, respuestas tipadas (nunca `map[string]interface{}`) y mensajes de error al cliente en español y genéricos.

## Bases de datos

La API abre **ambas** conexiones al arrancar (`repository.NewRepositories`): si alguna no es alcanzable, el proceso no inicia.

| BD | Motor | Repo que la gestiona | Host interno | Host (publicado) | Uso |
|---|---|---|---|---|---|
| `fin` | PostgreSQL 16 | [`../postgres`](../postgres) (`fin-pg`) | `finai-pg:5432` | `localhost:54322` | Toda la aplicación, excepto cursos/sesiones |
| `fondoint_chamilo` | MySQL 8.4 | [`../mysql`](../mysql) (`fin-mysql`) | `finai-mysql:3306` | `localhost:3307` | LMS de terceros, solo `session_repo.go` y `course_repo.go` |

Ambas comparten la red externa `fin-network-db`; la API se une a `fin-network-db` y `fin-network-code`. **Usar siempre los hosts internos** (`finai-pg:5432`, `finai-mysql:3306`), nunca los puertos publicados.

Dialecto por motor:

| | PostgreSQL (`fin`) | MySQL (`chamilo`) |
|---|---|---|
| Placeholders | `$1, $2, …` | `?` |
| Identificadores | `"col"` | `` `col` `` |
| Identity | `INSERT … RETURNING id` | `LastInsertId()` |
| Upsert | `ON CONFLICT … DO UPDATE` | `ON DUPLICATE KEY UPDATE` |
| Fechas | `TIMESTAMPTZ` en UTC | `DATETIME` |

Los cambios de esquema de `fin` van en **migraciones nuevas** (`migrations/NNNNN_*.up.sql` / `.down.sql`); nunca se edita `000001_init`. El esquema local de `fondoint_chamilo` arranca vacío: los endpoints de cursos/sesiones devuelven 500 hasta importar el esquema real de Chamilo.

## Configuración

Copiar `.env.example` a `.env` y ajustar. Variables principales:

- Servidor: `PORT`, `LOG_LEVEL`, `BASE_URL`, `RATE_LIMIT_RPS`, `FILE_UPLOAD_PATH`.
- PostgreSQL: `DB_FIN_HOST`, `DB_FIN_PORT`, `DB_FIN_USER`, `DB_FIN_PASSWORD`, `DB_FIN_NAME`.
- MySQL: `DB_CHAMILO_HOST`, `DB_CHAMILO_PORT`, `DB_CHAMILO_USER`, `DB_CHAMILO_PASSWORD`, `DB_CHAMILO_NAME`.
- Seguridad: `JWT_SECRET` (si se omite se genera uno aleatorio en memoria; los tokens dejarían de ser válidos al reiniciar).
- Captcha: `CAPTCHA_SECRET`, `CAPTCHA_PROJECT_ID`, `CAPTCHA_API_KEY`, `CAPTCHA_SITE_KEY`, `CAPTCHA_MIN_SCORE`.
- PayPal: `PAYPAL_CLIENT_ID`, `PAYPAL_SECRET`, `PAYPAL_MODE`.
- Correo: `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`.
- Docker: `DB_UID`, `DB_GID` (usuario del contenedor) y `MYQL_PASSWORD` (compose de despliegue; el typo es real).

## Arranque local

Script único desde la raíz del workspace (no versionado, precede a los repos):

```bash
cd /srv/http/gits/fin
./start.sh start dev      # o: ./start.sh dev
./start.sh restart dev
./start.sh stop           # no borra volúmenes
```

Orden: PostgreSQL → MySQL → API → frontend. En `dev` el frontend es `ng serve` en `:4200`; en `prod` es SSR + nginx en `:80`.

Scripts por repositorio (equivalentes):

```bash
cd postgres && ./start.sh prod     # finai-pg
cd mysql    && ./start.sh prod     # finai-mysql
cd backend  && ./start.sh prod     # usa .env + docker-compose.yml
cd backend  && ./start.sh dev      # usa .env.example + docker-compose.local.yml
```

`docker-compose.local.yml` levanta **solo la API** y es la variante verificada en local: monta `./uploads:/app/uploads`, usa el `env_file` indicado por `start.sh`, fija `DB_UID:DB_GID` y sobrescribe el healthcheck con `/api/health` (el `Dockerfile` comprueba `/`, que devuelve 404). `docker-compose.yml` es el layout de despliegue y requiere rutas del host (`/var/www/html/uploads`, `/var/lib/pgsql`, `/var/lib/mysql`), por lo que no levanta tal cual en este entorno.

Verificación:

```bash
curl http://localhost:8080/api/health
# {"status":"ok","version":"1.0.0"}
```

## API

Todo bajo `/api`. Rutas públicas: `/health`, `/usuarios/login`, `/usuarios/add`, `/usuarios/perfilProfesional[/{id}]`, catálogos (`/pais`, `/ciudades`, `/perfiles`, `/profesiones`, `/aasesoria`, `/pages`, `/course`, `/session`, `/publicity-*`), `/contact`, `/suscripciones`, `/agendas` y `/api/files/*` (archivos servidos desde `FILE_UPLOAD_PATH`). El resto está tras `middleware.Auth` (Bearer JWT).

Algunas rutas exigen además un permiso de menú vía `RequirePermission(idMenu, acción)`:

- `23` → listado/búsqueda/borrado de usuarios (`visibility`, `delete`).
- `17` → altas/edición/reordenación de menús (`add`, `edit`).
- `18` → perfiles y permisos (`add`, `edit`, `visibility`, `delete`).

`Auth` renueva silenciosamente el JWT cuando queda menos de la mitad de su vida útil y devuelve el nuevo token en la cabecera `X-Renewed-Token`.

### Alta de usuarios: panel vs. registro público

`POST /api/usuarios/add` usa `OptionalAuth`: adjunta los claims si hay un Bearer válido, pero **no rechaza** peticiones anónimas.

- **Panel (con JWT válido):** no pide captcha. Acepta `clave` como alias de `password`, guarda además `tfijo`, `ciudad`, `direccion`, `soy`, `idciudad` e `idprofesion`, y la respuesta devuelve el usuario creado en `data` para cerrar el modal con la fila nueva.
- **Registro público (sin sesión):** sigue exigiendo captcha; sin token válido responde `400 {"success":false,"message":"captcha inválido"}`.

En ambos casos se incluye siempre el perfil por defecto `"Usuario"` (ID `9` en la BD actual), aunque el formulario no lo envíe. Si el frontend omite `perfilesActivos`, el backend lo añade antes de asignar perfiles.

### RBAC y sincronización de permisos

Modelo:

- `uperfiles`: definición de permisos por **perfil + menú** (`permisos` es JSON con `add`/`edit`/`delete`/`visibility`).
- `musuarios`: permisos efectivos por **usuario + menú**; es lo que consume `/api/permisos/me`.

`PermisosService.SynchronizeUser(ctx, userID, profileIDs, removedProfileIDs)` recalcula `musuarios`:

1. Los menús de todos los perfiles activos se combinan con **OR** por acción (si cualquier perfil da `true`, queda `true`).
2. Los menús que venían solo de perfiles eliminados se borran, salvo que otro perfil activo los otorgue.
3. Las filas asignadas **manualmente** (overrides) se conservan intactas; al recombinar se mantienen claves propias como `verified`.
4. Se llama internamente desde `RegisterUser` (alta) y `UpdateUser` (edición), calculando los perfiles eliminados como `anteriores − nuevos`.

También existe `POST /api/permisos/sincronizar-usuario` con `{"idusuario": N}`, protegido por `RequirePermission(18, "edit")`, para recalcular un usuario ya creado. Endpoints auxiliares: `GET /permisos/me`, `GET /permisos/overrides/{idUsuario}`, `POST /permisos/overrides`, `DELETE /permisos/overrides/{idUsuario}/{idMenu}` y `GET /menu/listByUser/{idUsuario}`.

Tras cambiar perfiles o permisos, el frontend necesita solo **recargar la página**: `RbacService` guarda el contexto en `localStorage` con la clave `rbac` ligada al token y lo reutiliza durante la sesión.

## Verificación

```bash
make build                                  # go build ./...
make vet                                    # go vet ./...
make test                                   # go test ./... -count=1 -race -timeout 60s
make test-integration                       # -tags=integration (testcontainers/Docker)
make lint                                   # golangci-lint run ./...
```

La API se compila y testea con `go build ./... && go vet ./... && go test -count=1 ./...`; la suite de integración (`-tags=integration`) requiere Docker.

## Referencias

- [`PLAN_MIGRACION_POSTGRESQL.md`](PLAN_MIGRACION_POSTGRESQL.md) — decisión y fases de la migración MySQL → PostgreSQL.
- [`PLAN_MEJORAS_4_8.md`](PLAN_MEJORAS_4_8.md) — roadmap pendiente.
- [`migrations/000001_init.up.sql`](migrations/000001_init.up.sql) — esquema base de `fin`.
- [`deploy/migrate-mysql-to-pg.py`](deploy/migrate-mysql-to-pg.py) — migrador idempotente de datos.
- [`deploy/backup-pg.sh`](deploy/backup-pg.sh) — backup diario `pg_dump -Fc`.
- [`.env.example`](.env.example) — plantilla de variables de entorno.
