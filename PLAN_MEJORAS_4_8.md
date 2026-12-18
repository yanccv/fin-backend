# Plan de Mejoras — Puntos 4 al 8

> Generado con Go skills: error-handling, structs-interfaces, database, security, design-patterns, code-style, naming.
> Fecha: 2026-06-04

## Contexto

Basado en el análisis completo del backend (`/srv/http/gits/fin-ai/backend`), 69 handlers, 24 repositorios, 5 servicios,
5 middlewares. Se completaron los puntos 1-3 (context propagation, silent error handling, hardening seguridad).
Este plan cubre los puntos 4 al 8.

---

## Punto 4 — Error Wrapping y Manejo de Errores

### Objetivo
Eliminar errores sin contexto, errores tragados (`_ = err`), y estandarizar el wrapping en todas las capas.

### Subtareas

#### 4.1 Repositorios: agregar `fmt.Errorf("context: %w", err)`

Actualmente ~70% de los repositorios retornan `err` sin wrapping. Los que ya lo hacen bien:
`UsuarioRepository`, `SuscripcionRepository`, `CiudadRepository`, `CourseRepository`.

Archivos a modificar (20 repositorios):

| Archivo | Patrón actual | Reemplazo |
|---|---|---|
| `categoria_repo.go` | `return err` | `return fmt.Errorf("listar categorias: %w", err)` |
| `menu_repo.go` | `return err` | Idem |
| `agenda_repo.go` | `return err` | Idem |
| `servicio_repo.go` | `return err` | Idem |
| `perfil_repo.go` | `return err` | Idem |
| `pagina_repo.go` | `return err` | Idem |
| `publicidad_repo.go` | `return err` | Idem |
| `publicity_type_repo.go` | `return err` | Idem |
| `publicity_price_repo.go` | `return err` | Idem |
| `publicity_seccion_repo.go` | `return err` | Idem |
| `formacion_repo.go` | `return err` | Idem |
| `experiencia_repo.go` | `return err` | Idem |
| `rsociales_repo.go` | `return err` | Idem |
| `aasesoria_repo.go` | `return err` | Idem |
| `profesion_repo.go` | `return err` | Idem |
| `entes_repo.go` | `return err` | Idem |
| `estado_repo.go` | `return err` | Idem |
| `contacto_repo.go` | `return err` | Idem |
| `pedido_repo.go` | `return err` | Idem |
| `session_repo.go` | `return err` | Idem |
| `course_repo.go` | revisar si ya tiene wrapping | Idem |

Referencia: golang-error-handling — *"Errors MUST be wrapped with context using `fmt.Errorf("{context}: %w", err)`"*

#### 4.2 Eliminar errores tragados (`_ = err`)

Buscar en handlers con `rg '_ = err'` y reemplazar con logging `slog.Warn` + manejo adecuado.

Ubicaciones conocidas:

| Archivo | Línea | Contexto |
|---|---|---|
| `pay.go:112` | `_ = h.repos.Pedido.UpdateStatus(...)` | Ignora fallo al actualizar estado del pedido |
| `pay.go:279` | `_ = err` en AssignTax | Ignora error al asignar impuesto |
| `usuario.go` | varias líneas en SaveProfessionalProfile | Errores de formacion/experiencia/redes —
  *ya resuelto en Punto 2*, verificar estado actual |
| `publicidad.go:476` | `h.repos.Publicidad.UpdateImage` | Ignora error de actualización de imagen |
| `categoria.go` | revisar línea de `ListSubcategories` | Posible `interface{}` sin validación |

Referencia: golang-error-handling — *"Returned errors MUST always be checked — NEVER discard with `_`"*

#### 4.3 Transacciones: patrón rollback

Actualmente usan `defer tx.Rollback()` descartando el error. Mejor patrón:

```go
tx, err := db.BeginTxx(ctx, nil)
if err != nil { return fmt.Errorf("begin tx: %w", err) }
defer func() {
    if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
        slog.Warn("rollback falló", "error", rbErr)
    }
}()
```

Archivos a revisar: `usuario_repo.go`, `menu_repo.go`, `entes_repo.go` (y cualquier otro con transacciones).

#### 4.4 Separar `sql.ErrNoRows` de errores reales

Asegurar que todas las repos usen `errors.Is(err, sql.ErrNoRows)` para distinguir "no encontrado"
de errores técnicos. Actualmente solo `UsuarioRepository`, `CiudadRepository`, `SuscripcionRepository`
lo hacen correctamente.

Referencia: golang-database — *"sql.ErrNoRows MUST be handled explicitly"*

---

## Punto 5 — Validación de Input y Tipado Fuerte

### Objetivo
Eliminar todos los `map[string]interface{}` en handlers, agregar `validate.Struct()` donde falte,
y usar tipos concretos en todas las request/response.

### Subtareas

#### 5.1 Handlers sin `validate.Struct()`

| Handler | Archivo | Acción |
|---|---|---|
| `CreateMenu` | `menu.go` | Agregar struct con tags `validate` + `validate.Struct()` |
| `UpdateMenu` | `menu.go` | Idem |
| `ReorderMenu` | `menu.go` | Idem |
| `SaveProfile` | `misc.go` | Idem |
| `CreatePayPalPayment` | `pay.go` | Usar `validate.Struct()` en `createPaymentRequest` (ya existe struct) |
| `RegisterPayment` | `pay.go` | Idem en `registerPaymentRequest` |
| `UpdateSubcategory` | `categoria.go` | Migrar de `map` a struct con tags |
| `ListSubcategories` | `categoria.go` | Cambiar `interface{}` por tipo concreto |
| `SaveUserSocialLinks` | `social.go` | Agregar `validate.Struct()` |
| `UpdateAd` | `publicidad.go` | Migrar campos `interface{}` a tipos concretos |
| `AddAgendaDates` | `agenda.go` | Agregar struct validation |
| `UpdateCoursePrice` | `session.go` | Agregar `validate.Struct()` |
| `CreateAdType` | `publicidad.go` | Agregar struct + `validate.Struct()` |

Referencia: golang-structs-interfaces — *"Avoid `any` / `interface{}` When a Specific Type Will Do"*

#### 5.2 Handlers con multipart/form-data sin validación

Revisar `SaveProfessionalProfile` (ruta multipart) y `AddExperience` (ruta multipart en `usuario.go`).
Agregar validación de campos del formulario después de parsear.

#### 5.3 Eliminar `map[string]interface{}` en respuestas

Reemplazar usos de `Data: map[string]interface{}{...}` con structs tipados en:

| Archivo | Handler |
|---|---|
| `auth.go` | `Login` (response) |
| `pay.go` | `CreatePayPalPayment`, `RegisterPayment` |
| `publicidad.go` | varios |
| `contacto.go` | `Subscribe` |
| `usuario.go` | `GetProfessionalProfile`, `SaveProfessionalProfile` |

Crear `internal/model/response.go` con tipos reutilizables.

---

## Punto 6 — Consistencia en Repositorios

### Objetivo
Unificar nomenclatura, estructura de archivos, y patrones en todos los repositorios.

### Subtareas

#### 6.1 Separar SubcategoriaRepository en su propio archivo

Actualmente `SubcategoriaRepository` está en `categoria_repo.go`. Crear `subcategoria_repo.go`.

#### 6.2 Separar UrsocialesRepository en su propio archivo

Actualmente `UrsocialesRepository` está en `rsociales_repo.go`. Crear `ursociales_repo.go`.

#### 6.3 Separar ImpuestoRepository en su propio archivo

Actualmente `ImpuestoRepository` está en `entes_repo.go`. Crear `impuesto_repo.go`.

#### 6.4 Unificar nomenclatura de métodos

| Inconsistencia | Estandarizar a |
|---|---|
| `ListarX` vs `FindAll` vs `GetAll` | Usar `FindAll`, `FindByID`, `Create`, `Update`, `Delete` |
| `guardar` vs `save` vs `crear` | Usar `Create` / `Update` |
| `buscar` vs `search` | Usar `Search` |
| Parámetros posicionales vs struct | Usar struct para >2 params |

Referencia: golang-naming — *"package-level naming conventions"*

#### 6.5 Verificar CloseContext en queries

Asegurar que todas las funciones que usan `QueryxContext` tengan `defer rows.Close()`.

Referencia: golang-database — *"Rows MUST be closed after iteration"*

---

## Punto 7 — Gestión de Secretos y Configuración

### Objetivo
Eliminar secretos hardcodeados, asegurar defaults seguros, y centralizar configuración.

### Subtareas

#### 7.1 Limpiar `.env.example`

Eliminar credenciales reales del archivo. Reemplazar con placeholders seguros:

```
DB_FIN_PASSWORD=changeme
DB_CHAMILO_PASSWORD=changeme
JWT_SECRET=generate-a-random-256-bit-key
PAYPAL_CLIENT_ID=your-paypal-client-id
PAYPAL_SECRET=your-paypal-secret
CAPTCHA_SECRET=your-captcha-secret
```

⚠️ **CRITICAL**: Rotar todas las claves actuales (PayPal, reCAPTCHA) ya que estuvieron expuestas.

Referencia: golang-security — *"Hardcoded secrets — use env vars or secret managers"*

#### 7.2 PayPal mode default a sandbox

En `config.go:78`, cambiar `"live"` a `"sandbox"`:

```go
PayPalMode: getEnv("PAYPAL_MODE", "sandbox"),
```

Mover a `"live"` explícitamente en el `.env` de producción.

#### 7.3 Usar WriteTimeout de Config en http.Server

En `main.go`, el `http.Server` tiene hardcodeado `WriteTimeout: 15 * time.Second`.
Cambiar para usar `cfg.WriteTimeout` (que se carga de env `WRITE_TIMEOUT_SECONDS`).

También agregar `WriteTimeout` en `config.Load()` actualmente falta (solo está `ReadTimeout`).

#### 7.4 Revisión de DBO permisos default

`DB_FIN_USER` y `DB_CHAMILO_USER` default a `"root"`. Documentar que en producción
deben usarse usuarios con menos privilegios.

#### 7.5 Verificar .gitignore

Confirmar que `.env` está en `.gitignore` y que `.env.example` no contiene secretos reales.

---

## Punto 8 — Middleware y Seguridad Adicional

### Objetivo
Endurecer middlewares existentes, agregar protección CSRF, y mejorar rate limiting.

### Subtareas

#### 8.1 Revisar CSP en security middleware

Actualmente `default-src 'self'`. Puede ser muy restrictivo para producción.
Verificar con frontend qué recursos externos necesita (Google Fonts, reCAPTCHA, analytics, etc.)
y ajustar CSP policy.

Referencia: golang-security checklist — HTTP headers review

#### 8.2 Rate limiter: configuración por ruta

Actualmente hay rate limiter global (30 RPS) y específico para login/register (5 RPS) usando
dos instancias de `RateLimiter` en rutas diferentes.

Mejora propuesta: implementar rate limiting por método+ruta completo, con un map de límites
configurables:

```go
var routeLimits = map[string]int{
    "POST /api/usuarios/login":  5,
    "POST /api/usuarios/add":    5,
    "POST /api/pay/pay":        10,
    "POST /api/contact":        20,
    "default":                  30,
}
```

Referencia: golang-security — *"Rate limiting prevents brute-force and resource exhaustion"*

#### 8.3 CSRF Protection

Aunque el uso de JWT Bearer token (no cookies) elimina el vector CSRF clásico,
considerar agregar:

1. Cookie `SameSite=Lax` si se implementa refresh token en cookie
2. Middleware de verificación de `Origin`/`Referer` header en mutaciones
3. Documentar que el esquema actual (Bearer token sin cookies) es inherentemente CSRF-safe

Referencia: golang-security cookies reference — SameSite, Secure, HttpOnly

#### 8.4 Token renewal `nbf` fix

En `middleware/auth.go`, el token renovado tiene `nbf` (Not Before) 1 segundo en el futuro.
Si el reloj del cliente está ligeramente atrasado, el token puede ser rechazado intermitentemente.

Cambiar `nbf` a `now` (o `now - 5s` leeway) para evitar falsos rechazos.

#### 8.5 Agregar `-race` a CI

Ejecutar `go test -race ./...` en CI para detectar race conditions.

Referencia: golang-security — *"Ignoring -race findings causes data corruption"*

---

## Resumen de Prioridades

| Punto | Prioridad | Esfuerzo estimado | Impacto |
|---|---|---|---|
| 4.1 Wrapping en repos | Alta | 2-3h | Debugging, observabilidad |
| 4.2 Errores tragados | Alta | 1h | Corrección de bugs silenciosos |
| 4.3 Transacciones | Media | 30min | Consistencia de datos |
| 5.1 Validation faltante | Alta | 2-3h | Seguridad, integridad datos |
| 5.2 Response structs | Media | 2h | Mantenibilidad, typing |
| 6.1-6.3 Separar repos | Baja | 1h | Organización código |
| 6.4 Nomenclatura | Media | 1h | Consistencia |
| 7.1 Secrets cleanup | 🔴 Crítica | 30min | Seguridad |
| 7.2 PayPal sandbox | Alta | 5min | Prevención costos |
| 7.3 WriteTimeout | Media | 10min | Config consistente |
| 8.1 CSP revisión | Media | 30min | Compatibilidad frontend |
| 8.2 Rate limit routing | Media | 1h | Anti-abuse |
| 8.4 nbf fix | Baja | 5min | Estabilidad auth |

---

## Verificación

Para cada punto completado, ejecutar:

```bash
go build ./... && go vet ./... && go test ./... && go test -race ./...
```

Verificar lint:

```bash
golangci-lint run ./...
```

---

*Última actualización: 2026-06-04*
*Basado en: golang-error-handling, golang-structs-interfaces, golang-database, golang-security skills*
