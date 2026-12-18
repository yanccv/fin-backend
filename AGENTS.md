# Reglas para Agentes — Backend Fin-AI

## Principio fundamental

Todo el código Go generado, modificado o revisado DEBE seguir las guías de los **Go skills** disponibles en el sistema. Cada skill contiene reglas precisas de estilo, patrones, seguridad y convenciones.

## Skills obligatorios por tipo de tarea

### Generación de código nuevo
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-code-style` | Siempre — estilo, declaraciones, control de flujo |
| `golang-naming` | Siempre — paquetes, tipos, funciones, errores, tests |
| `golang-structs-interfaces` | Diseño de tipos, interfaces, tags, DI |
| `golang-design-patterns` | Constructores, opciones funcionales, lifecycle, shutdown |
| `golang-context` | Propagación de context.Context en todas las capas |
| `golang-error-handling` | Creación, wrapping, logging de errores |
| `golang-safety` | Prevención de nil panic, data races, bugs sutiles |

### Handlers HTTP
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-error-handling` | Errores: handle once, generic msgs al cliente, log detallado |
| `golang-structs-interfaces` | Request/response tipados, nunca `map[string]interface{}` |
| `golang-spf13-cobra` | NO aplica (usamos chi, no cobra) |

### Repositorios (SQL)
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-database` | Queries parametrizados, sqlx, transacciones, NULL handling |
| `golang-context` | context.Context primer parámetro, variantes *Context |
| `golang-error-handling` | `fmt.Errorf("contexto: %w", err)` siempre, `errors.Is(sql.ErrNoRows)` |

### Seguridad
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-security` | Validación input, path traversal, rate limiting, JWT, secrets |
| `golang-database` | SQL injection prevention |
| `golang-context` | Timeouts, cancelación |

### Middleware
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-security` | Security headers, CORS, rate limiting, auth |
| `golang-observability` | Request logging, métricas |

### Tests
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-testing` | Table-driven tests, parallel, fuzzing |
| `golang-stretchr-testify` | Si se usa testify (assert, require, mock, suite) |

### CI / Linter
| Skill | Cuándo aplicarlo |
|---|---|
| `golang-lint` | Configuración golangci-lint |
| `golang-continuous-integration` | GitHub Actions, GoReleaser |

## Proyecto: reglas específicas

### Stack
- Router: `chi` (NO cobra, NO gin, NO echo)
- DB: `sqlx` + raw SQL (NO ORMs)
- BD dual motor (desde 2026-08, ver `PLAN_MIGRACION_POSTGRESQL.md`):
  - `fin` → **PostgreSQL 16** — driver `pgx/v5/stdlib` (`sqlx.Connect("pgx", …)`)
  - `fondoint_chamilo` → **MySQL 8.4** — driver `go-sql-driver/mysql` (LMS de terceros, NO migrar)
- JWT: `golang-jwt/jwt/v5` HS256
- Passwords: `bcrypt`
- Validación: `go-playground/validator/v10`
- Logging: `log/slog` (estándar, NO zap/logrus/zerolog)

### Bases de datos — dialecto SQL por motor
| | `fin` (PostgreSQL) | `chamilo` (MySQL) |
|---|---|---|
| Archivos repo | todos EXCEPTO `session_repo.go` y `course_repo.go` | solo `session_repo.go`, `course_repo.go` |
| Placeholders | `$1, $2, …` — **NUNCA `?`** | `?` |
| Identificadores quoteados | `"col"` comillas dobles — **NUNCA backticks** | `` `col` `` backticks |
| Insert + PK identity | `INSERT … RETURNING id` + `GetContext` | `result.LastInsertId()` |
| Upsert | `ON CONFLICT (uk) DO UPDATE SET col = EXCLUDED.col` | `ON DUPLICATE KEY UPDATE col = VALUES(col)` |
| Fechas | `TIMESTAMPTZ` en UTC; sin `ON UPDATE CURRENT_TIMESTAMP` | `DATETIME` / `CURRENT_TIMESTAMP` |

- El esquema de `fin` está versionado en `migrations/` (formato golang-migrate); todo cambio
  de schema nuevo va en una migración incremental, NUNCA editando el baseline `000001`.
- La API abre AMBAS conexiones al arranque (`repository.NewRepositories`): si alguna BD no es
  alcanzable el server no inicia.

### Patrones obligatorios
1. `ctx := r.Context()` en handler, después de `decodeJSON`/`validate`, antes de llamar a service/repo
2. Todos los métodos de repositorio reciben `ctx context.Context` como primer parámetro
3. Todos los métodos de servicio reciben `ctx context.Context` como primer parámetro
4. `respondJSON`, `respondError`, `respondSuccess`, `respondSuccessMsg` de `helpers.go`
5. `decodeJSON` + `validate.Struct` + `handleValidationError` en handlers mutantes
6. `fmt.Errorf("contexto: %w", err)` en repositorios (NUNCA retornar `err` sin wrap)
7. Errores se loggean O se retornan, NUNCA ambos (single handling rule)
8. NUNCA `_ = err` — los errores no fatales se loggean con `slog.Warn`
9. Respuestas tipadas, nunca `map[string]interface{}` en `Data`

### Errores a cliente
- Todos los mensajes de error al cliente en **español**, genéricos
- `handleValidationError` para errores de validación (≤4 campos → detallado, >4 → genérico)
- NUNCA exponer detalles técnicos (SQL, stack traces, internals)

### Convenciones de nombres
- Archivos: `snake_case.go`
- Handlers: `ListX`, `CreateX`, `UpdateX`, `DeleteX`, `GetX`, `SearchX`
- Repos: `FindAll`, `FindByID`, `Create`, `Update`, `Delete`, `Search`
- Servicios: métodos con nombre descriptivo, sin prefijo `Get`/`Set` innecesario
- Paquetes: sin `utils`, `helpers`, `common` (excepto `handler/helpers.go` existente)

## Ejecución local con Docker

Hay dos compose distintos; usa el que corresponda al entorno:

| Archivo | Cuándo usarlo | Estado verificado |
|---|---|---|
| `docker-compose.local.yml` | Dev local: solo API; PostgreSQL (`../postgres`, repo `fin-pg`) y MySQL (`../mysql`, repo `fin-mysql`) viven en sus propios compose | **Verificado** en esta máquina |
| `docker-compose.yml` | Layout de despliegue con bind mounts del host | **No funciona tal cual** en este entorno local |

### `docker-compose.local.yml` (recomendado en dev local)

Requisitos: `backend/.env` con las credenciales (copiar desde `.env.example`). PostgreSQL y MySQL se levantan aparte:

```bash
cd postgres && ./start.sh prod            # se une a la red externa fin-network-db
cd mysql    && ./start.sh prod            # usa la misma red externa
cd backend  && ./start.sh prod              # usa backend/.env
# o en modo dev con credenciales de ejemplo:
cd backend  && ./start.sh dev               # usa backend/.env.example
```

Verificación:

```bash
curl http://localhost:8080/api/health
# {"status":"ok","version":"1.0.0"}
```

Servicios/puertos: API `:8080`, PostgreSQL `finai-pg:5432` (host `:54322`), MySQL `finai-mysql:3306` (host `:3307`, BD `fondoint_chamilo`).

Notas:
- `finai-pg` corre con el UID/GID definido en `postgres/.env` (`DB_UID`/`DB_GID`); `postgres/fix-perms.sh` lo detecta del dueño de `data/`.
- `finai-mysql` corre con el UID/GID definido en `mysql/.env` (`DB_UID`/`DB_GID`); `mysql/fix-perms.sh` lo detecta del dueño de `data/`.
- PostgreSQL y MySQL comparten la red externa `fin-network-db`; el backend se une a esa red más `fin-network-code`. `DB_FIN_HOST=finai-pg` (`:5432` interno, `:54322` en el host) y `DB_CHAMILO_HOST=finai-mysql` (`:3306` interno, `:3307` en el host).
- PostgreSQL usa bind mount a `/srv/http/gits/fin/postgres/data`; MySQL a `/srv/http/gits/fin/mysql/data`.
- Uploads usa bind mount a `/srv/http/gits/backend/uploads` (crear si no existe).
- Sobreescribe el healthcheck de la API a `/api/health` (el Dockerfile chequea `/` y devuelve 404).
- `fondoint_chamilo` arranca vacía: endpoints de cursos/sesiones devuelven 500 hasta importar el esquema Chamilo real.
- Para apagar: `docker compose -f docker-compose.local.yml down` (sin `-v`).

### `docker-compose.yml` (repo/despliegue)

Define los mismos 3 servicios, pero en esta máquina no levanta tal cual porque:

- Usa bind mounts a rutas del host que deben existir: `/var/www/html/uploads`, `/var/lib/pgsql`, `/var/lib/mysql` (`chown 70:70` para PG).
- Apunta PostgreSQL a `/var/lib/pgsql`, no al cluster local `../postgres/data`.
- Requiere que `8080`, `5433`, `3307` estén libres.
- No sobreescribe el healthcheck de la API a `/api/health`.

## Referencias locales
- `PLAN_MIGRACION_POSTGRESQL.md` — Migración MySQL→PostgreSQL: decisiones, fases y estado
- `migrations/000001_init.up.sql` — Esquema PostgreSQL vigente de la BD `fin`
- `deploy/migrate-mysql-to-pg.py` — Migrador de datos MySQL→PG (re-ejecutable, idempotente)
- `deploy/backup-pg.sh` — Backup diario `pg_dump -Fc` (cron)
- `PLAN_MEJORAS_4_8.md` — Roadmap de mejoras pendientes (puntos 4 al 8)
- `internal/handler/helpers.go` — Funciones helper estándar
- `internal/config/config.go` — Config centralizada
- `.env.example` — Variables de entorno requeridas

## Verificación
Después de cualquier cambio, ejecutar:
```bash
cd /srv/http/gits/fin-ai/backend
go build ./... && go vet ./... && go test ./...
golangci-lint run ./...   # si está configurado
```
