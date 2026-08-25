# Plan de Migración MySQL → PostgreSQL (BD `fin`)

**Rama de trabajo:** `mejora/migracion-postgresql` → merge a `master` al comprobar éxito total
**Fecha inicio:** 2026-08-25
**Supuestos:**
1. Solo migra la BD `fin`; `fondoint_chamilo` permanece en MySQL (LMS de terceros) — la API mantiene doble conexión temporalmente.
2. Destino: VPS Docker con `postgres:16`.
3. Driver Go: `pgx v5` modo stdlib (compatible con sqlx existente).

---

## Fase 0 — Preparación y línea base

- [x] Snapshot completo mysqldump (`backups/fin-full-<fecha>.sql`) — respaldo previo
- [x] Snapshot solo-schema mysqldump (`backups/fin-schema-<fecha>.sql`) — insumo para conversión
- [x] Rama git `mejora/migracion-postgresql` creada desde `master`
- [x] Contenedor Postgres 16 local levantado (`finai-pg-dev`, puerto host 5433)
- [x] pgloader disponible vía imagen Docker (`dimitri/pgloader`)
- [x] Este plan versionado en el repo

## Fase 1 — Conversión de esquema

- [ ] Generar DDL PostgreSQL desde el snapshot (pgloader schema-only)
- [ ] Revisar mapeo de tipos: `AUTO_INCREMENT`→`IDENTITY`, `TINYINT estatus`→`SMALLINT`, `DATETIME`→`TIMESTAMPTZ`
- [ ] Verificar/crear índices UNIQUE requeridos por futuros `ON CONFLICT`:
  - [ ] `ursociales(idrsocial, idusuario)`
  - [ ] tabla de overrides de permisos usada en `musuario_repo.go:59`
  - [ ] tabla perfil-menu usada en `menu_repo.go:270`
  - [ ] `agendas(usuario, fecha)` según `agenda_repo.go:71`
- [ ] Baseline versionado: `migrations/000001_init.up.sql` + `.down.sql`
- [ ] DDL validado ejecutándose contra `finai-pg-dev`

## Fase 2 — Cambios de código

- [ ] Driver + DSN en `repository.go` (líneas 8, 48-51 fin / 58-61 chamilo sin cambios)
- [ ] `go.mod`: quitar `go-sql-driver/mysql`, añadir `jackc/pgx/v5/stdlib`
- [ ] Rewrites `ON DUPLICATE KEY UPDATE ... VALUES(col)` → `ON CONFLICT (...) DO UPDATE SET col = EXCLUDED.col`:
  - [ ] `musuario_repo.go:59`
  - [ ] `ursociales_repo.go:42`
  - [ ] `menu_repo.go:270`
  - [ ] `agenda_repo.go:71`
- [ ] Rewrites `LastInsertId()` → `RETURNING id` (22 call sites):
  - [ ] pedido_repo.go (2)
  - [ ] publicity_type_repo.go (2)
  - [ ] publicity_price_repo.go (2)
  - [ ] entes_repo.go (1)
  - [ ] formacion_repo.go (1)
  - [ ] servicio_repo.go (1)
  - [ ] suscripcion_repo.go (0 — crear usa otro patrón, verificar)
  - [ ] categoria_repo.go (1)
  - [ ] subcategoria_repo.go (1)
  - [ ] usuario_repo.go (2)
  - [ ] pagina_repo.go (1)
  - [ ] menu_repo.go (1)
  - [ ] agenda_repo.go (2)
  - [ ] contacto_repo.go (1)
  - [ ] rsociales_repo.go (1)
  - [ ] impuesto_repo.go (1)
  - [ ] profesion_repo.go (1)
  - [ ] publicidad_repo.go (1)
  - [ ] aasesoria_repo.go (1)
  - [ ] experiencia_repo.go (1)
  - [ ] perfil_repo.go (1)
  - [ ] course_repo.go (1) *(chamilo — verificar si aplica)*
- [ ] Config `.env.example`: variables DB apuntando a PG

## Fase 3 — Tests

- [ ] testcontainers mysql → postgres en `repository_integration_test.go`
- [ ] Suite completa verde: `go test ./... -race -tags=integration`
- [ ] Smoke manual: login/captcha, menús+RBAC (permisos y overrides), rsociales, publicidad, pedidos/PayPal

## Fase 4 — Migración de datos

- [ ] pgloader data-only contra PG local
- [ ] Validación conteos por tabla vs MySQL
- [ ] Validación FKs huérfanas / checksums de muestra

## Fase 5 — Infraestructura y cutover

- [ ] `docker-compose.yml`: servicio db → `postgres:16-alpine` + healthcheck `pg_isready`
- [ ] Backups: `pg_dump` programado reemplaza dump MySQL
- [ ] `install.md` actualizado para VPS (cPanel marcado legacy)
- [ ] Cutover en VPS: stop API → delta datos → start API→PG → smoke → tráfico
- [ ] Rollback documentado (MySQL intacto; revertir env vars)

---

### Registro de progreso

| Fecha | Fase | Avance |
|---|---|---|
| 2026-08-25 | 0 | Snapshots, rama, plan, Postgres local y pgloader listos |

> **Criterio de cierre de rama:** Fases 0–5 completas, suite de integración verde y smoke tests OK en entorno con datos reales migrados → merge a `master`.
