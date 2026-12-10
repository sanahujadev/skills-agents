# PDR-015 — Dashboard Web Local de Solo Lectura (`skills-memory ui`)

> Propuesta de Decisión de Diseño. Documento previo al ADR-015.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — `I1`–`I2` y `M1`–`M7` de `.minisprints/pdr-015-review.md` integrados; habilita `ADR-015` y `MS1`–`MS2`)
> Fecha de propuesta: 2026-12-10
> Última iteración: 2026-12-10
> Requerimientos relacionados: [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.2`, `aprobado limpio`)

---

## Contexto

Cerrado el `Sprint 014` (`ADR-014`, `c0e886d`), `skills-memory` ya cuenta con portabilidad JSON segura portátil ↔ PC. La segunda fricción declarada en [`pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`RF-03`, `RF-04`) es la visibilidad humana de la base de conocimiento durante el uso diario: explorar repositorios, nodos por capa/estado, aristas de impacto y hechos marcados `needs_review` exclusivamente mediante comandos CLI o SQL manual frena la auditoría visual.

Este `Sprint 015` incorpora el subcomando **`skills-memory --role human ui`** dentro del binario único Go `skills-memory`, sirviendo un **Dashboard web local 100% solo lectura**, efímero (bajo demanda, sin daemon permanente), vinculado estrictamente a `127.0.0.1` y con todos los activos HTML/CSS/JS embebidos vía `embed.FS` (cero `node_modules`, cero Docker, cero dependencias externas de red/CDN).

---

## Decisión propuesta

1. **Paquete autocontenido `memory/internal/ui` con `embed.FS` (sin modificar `memory/internal/query` ni `memory/internal/store`, `I2`):** encapsula el router HTTP solo lectura (`net/http` de biblioteca estándar Go 1.24+), la capa de consultas de solo lectura sobre `*store.Store` (`st.DB()` + `query.New(st)`), y los activos estáticos embebidos en `memory/internal/ui/web/` (`index.html`, `styles.css`, `app.js` vanilla sin frameworks ni CDNs).
2. **Frontera explícita de consultas (`I2`):**
   - **Vía `query.Service` (en rol `domain.RoleHuman`):** `GET /api/search` (usando `query.Service.Recall`, heredando sanitización FTS5) y el campo `impact` de `GET /api/node` (usando `query.Service.Impact`).
   - **Vía `SELECT` puros parametrizados (`?`) en transacción `ReadOnly: true` sobre `st.DB()` (cero DML):** `GET /api/summary`, `GET /api/repos`, `GET /api/nodes`, `GET /api/edges`, `GET /api/needs-review`, y la carga de nodo + aristas `outgoing`/`incoming` en `GET /api/node`.
   - No se modifican `memory/internal/query` ni `memory/internal/store`.
3. **Solo lectura enforced en 3 capas (`M1`):**
   - **Capa HTTP:** únicamente se aceptan `GET` y `HEAD` (`HEAD` responde cabeceras sin body). Cualquier otro método (`POST`, `PUT`, `PATCH`, `DELETE`) sobre rutas registradas devuelve `405 Method Not Allowed` con cabecera `Allow: GET, HEAD`; las rutas inexistentes devuelven `404 Not Found`.
   - **Capa SQL:** exclusivamente `SELECT` parametrizados en transacciones `ReadOnly: true` o `query.Service` (cero `INSERT`/`UPDATE`/`DELETE`).
   - **Capa UI:** cero formularios de edición o botones de mutación; en hechos `needs_review` únicamente se muestra el comando CLI cotizado (`--id '<id>'`, `M6`) listo para copiar.
4. **Aislamiento de red, `net.Listen` para `--port 0` (`M2`, `M3`) y rol (`ADR-012 C5`):**
   - `--role` es **obligatorio sin default** y únicamente permite **`human`** (`architect`, `reviewer`, `engineer`, ausente o desconocido → **`exit 2`** antes de abrir DB o socket).
   - El servidor abre listener explícito `net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))` (default `8787`; sin flag `--host`), obtiene el puerto real de `ln.Addr()`, imprime `http://127.0.0.1:<realPort>` en `stdout` y ejecuta `srv.Serve(ln)`.
   - Validación defensiva de cabecera `Host` (`M3`): acepta únicamente `127.0.0.1` o `localhost` (con o sin puerto); rechaza cualquier otro `Host` con `403 Forbidden` (anti DNS-rebinding).
   - Si la DB no existe en disco, `ui` falla con **`exit 1`** sin crear una base vacía (coherente con `export` en `ADR-014`).
5. **Endurecimiento de navegador (anti-XSS + CSP sin estilos inline, `M4`):** cabeceras `X-Content-Type-Options: nosniff`, `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'` y `Cache-Control: no-store` en `/api/*`; todo renderizado dinámico en `app.js` usa `document.createElement`, `textContent` y `classList` (prohibido `innerHTML` con datos de SQLite y prohibido `style=` / `<style>` inline).

---

## Especificaciones Técnicas

### 1. Configuración y Arranque

- **Sin migraciones SQL nuevas:** opera sobre `001_init.sql` (`repos`, `nodes`, `edges`, `nodes_fts`).
- **Timeouts del servidor HTTP:** `ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 15s`, `IdleTimeout: 60s`.
- **Ciclo de vida (`M2`):** `Serve(ctx, st, port, out)` abre `net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))`, imprime `http://127.0.0.1:<realPort>\n` en `out`, sirve con `srv.Serve(ln)` y al cancelarse `ctx` (`SIGINT`/`SIGTERM`) ejecuta `srv.Shutdown` con timeout de 3 segundos.

### 2. Dominio e Invariantes

- **Rol único `human`:** `ui` rechaza cualquier rol distinto de `human` con `exit 2`. Al operar exclusivamente bajo `human` en `127.0.0.1`, expone las 3 capas (`1`, `2`, `3`) y metadatos locales de repos (`root_path`, `last_ingested_sha`, aceptable bajo `127.0.0.1`+`human`, `M7`).
- **Paginación acotada (`M5`):** todo endpoint paginado acepta `limit` (default `50`; valores `<= 0` o no numéricos → `400 Bad Request`; valores `> 200` se **acotan/clamp a `200`**) y `offset` (default `0`; valores `< 0` o no numéricos → `400 Bad Request`). El campo `total` refleja el total de filas que cumplen el filtro antes de paginar.
- **Ordenamiento determinista:**
  - `repos`: `slug ASC`.
  - `nodes`: `updated_at DESC, id ASC`.
  - `edges`: `created_at DESC, id ASC`.
  - `needs-review`: `updated_at DESC, id ASC`.
- **Búsqueda FTS5 con filtrado explícito (`I1`, `M6`):** `GET /api/search` invoca `query.Service.Recall` en rol `human` pasando `Query`, `RepoSlug`, `Kind` e `IncludeSuperseded` (`true` si `status=superseded` o `include_superseded=true`, `false` en otro caso). Cuando el cliente especifica `layer` (`1|2|3`) o `status` (`active|needs_review|superseded`), `ui` aplica filtrado explícito determinista sobre el resultado devuelto (solicitando un techo interno acotado a `Recall` — p. ej. `200` — antes de aplicar `layer`/`status` y recortar al `limit` pedido), preservando intacta la sanitización FTS5 de `store`/`query`. Valores inválidos de `layer`/`status` → `400 Bad Request`. Si `q` está vacío/blanco → `items: []`, `total: 0`. `total` en `/api/search` equivale a `len(items)` (sin `offset`, `M6`).

### 3. Contrato de API HTTP (Solo Lectura — `GET` / `HEAD`)

Todas las respuestas `/api/*` devuelven `Content-Type: application/json; charset=utf-8` y `Cache-Control: no-store`. Todas las rutas aplican validación de `Host` loopback (`M3`), `HEAD` sin body y `405` únicamente en rutas registradas (`404` en rutas inexistentes, `M1`).

| Operación | Ruta | Fuente | Parámetros / Respuesta |
|---|---|---|---|
| Frontend embebido | `GET /`, `GET /assets/*` | `embed.FS` | Sirve `index.html`, `styles.css`, `app.js` (`404` si no existe). |
| Resumen global | `GET /api/summary` | `SELECT` `ReadOnly` | `{ "repos": N, "nodes_total": N, "edges_total": N, "nodes_by_layer": {"1":..,"2":..,"3":..}, "nodes_by_status": {"active":..,"needs_review":..,"superseded":..} }` |
| Repositorios | `GET /api/repos` | `SELECT` `ReadOnly` | Query: `limit`, `offset`. Respuesta: `{ "items": [{ "slug", "root_path", "last_ingested_sha", "created_at", "updated_at", "node_count" }], "total", "limit", "offset" }` |
| Nodos | `GET /api/nodes` | `SELECT` `ReadOnly` | Query: `layer` (`1\|2\|3`), `kind`, `status` (`active\|needs_review\|superseded`), `repo` (`slug` o `__none__` para `repo_slug IS NULL`), `limit`, `offset`. Respuesta: `{ "items": [...], "total", "limit", "offset" }` |
| Aristas | `GET /api/edges` | `SELECT` `ReadOnly` | Query: `layer` (`1\|2\|3`), `relation`, `from_id`, `to_id`, `limit`, `offset`. Respuesta: `{ "items": [...], "total", "limit", "offset" }` |
| Ficha concepto + grafo | `GET /api/node` | `SELECT` `ReadOnly` + `query.Impact` | Query obligatorio: `id` (URL-encoded; soporta IDs con `/` y `:`). Devuelve `{ "node": {...}, "outgoing": [{ "edge": {...}, "target": {...} }], "incoming": [{ "edge": {...}, "source": {...} }], "impact": <query.ImpactResult> }` (`400` si falta `id`, `404` si no existe). |
| Búsqueda FTS5 | `GET /api/search` | `query.Recall` + filtro `layer`/`status` (`I1`) | Query: `q`, `layer`, `status`, `kind`, `repo`, `include_superseded`, `limit` (default `50`, clamp `200`). Respuesta: `{ "query": q, "items": [...], "total": len(items) }`. |
| Auditoría `needs_review` | `GET /api/needs-review` | `SELECT` `ReadOnly` | Query: `repo`, `layer`, `limit`, `offset`. Respuesta: `{ "items": [{ ...node, "cli_hint": "skills-memory --role human status --id '<id>' --set active" }], "total", "limit", "offset" }` (`id` cotizado con escape POSIX de comillas simples, `M6`). |

### 4. Contrato CLI (`skills-memory`)

| Subcomando | Flags | Comportamiento |
|---|---|---|
| `ui` | `--role human` **(obligatorio)**, `--db <path>`, `--port <int>` (default `8787`, rango `0..65535`) | Valida `--role human` (`exit 2` si falta o es otro), valida `--port` (`exit 2` si fuera de rango o no numérico), rechaza posicionales sobrantes (`exit 2`), comprueba existencia de DB (`exit 1` sin crearla si falta), abre `net.Listen` en `127.0.0.1:<port>`, imprime `http://127.0.0.1:<realPort>` en `stdout` y sirve hasta `SIGINT`/`SIGTERM` (`exit 0`). |

### 5. Vistas del Dashboard (`memory/internal/ui/web/`)

1. **Barra superior fija:** nombre (`skills-memory` / `zmem`), contadores globales (`/api/summary` con badge destacado de `needs_review`) y buscador FTS5 instantáneo (`/api/search`).
2. **Pestañas de exploración:**
   - **`Needs Review`** (vista focalizada de hechos desactualizados con `source`, `verified_commit`, comando `cli_hint` cotizado listo para copiar y clic para abrir ficha de concepto).
   - **`Nodos`** (tabla filtrable por capa `1/2/3`, `kind`, `status`, `repo` + paginación).
   - **`Aristas`** (tabla filtrable por capa y `relation` + paginación, con `from_id` y `to_id` clickeables).
   - **`Repositorios`** (tabla de repos con `root_path`, `last_ingested_sha`, conteo de nodos y filtro rápido hacia `Nodos`).
3. **Panel lateral / vista concepto a concepto (`/api/node?id=...`):**
   - Metadatos completos (`id`, `layer`, `kind`, `status`, `repo_slug`, `source`, `verified_commit`, `created_at`, `updated_at`), cuerpo completo (`body`) en texto plano (`textContent`), aristas entrantes y salientes clickeables para navegar salto a salto, y resumen de impacto por capas (`L1`/`L2`/`L3`).
   - Cero `<style>`/`style=` inline en HTML/JS (`M4`); toda visibilidad y diseño manejado con clases CSS y `classList`.

### Gates de Migración y Dependencias

- **Cero impacto sobre `install.sh`, `skills/`, `remote/`, `memory/internal/query` y `memory/internal/store`** (`I2`).
- **Cero dependencias externas nuevas:** `memory/go.mod` permanece intacto.
- **No regresión:** `go test ./...` + `go vet ./...` en `memory/` y las 6 suites del repositorio deben permanecer en verde.

### Criterios de Aceptación

- [ ] `GET /api/summary`, `/api/repos`, `/api/nodes`, `/api/edges`, `/api/node?id=...`, `/api/search` (incluyendo filtros `layer` y `status`, `I1`) y `/api/needs-review` (con `cli_hint` cotizado, `M6`) responden JSON válido con paginación acotada (`clamp 200`, `M5`) y orden determinista sobre SQLite real.
- [ ] IDs con `/` y `:` se consultan sin ambigüedad vía `/api/node?id=...` y muestran aristas entrantes, salientes e `impact`.
- [ ] `POST`/`PUT`/`PATCH`/`DELETE` sobre rutas registradas devuelven `405` con `Allow: GET, HEAD`; rutas inexistentes devuelven `404`; `HEAD` devuelve cabeceras sin body (`M1`); `Host` no loopback devuelve `403` (`M3`).
- [ ] CSP estricto sin estilos inline (`M4`) y frontend libre de `innerHTML` con datos de SQLite.
- [ ] `skills-memory --role human ui --port 0` enlaza exclusivamente en `127.0.0.1` vía `net.Listen` (`M2`), imprime el puerto real asignado, sirve `/` y `/api/summary`, y se detiene limpiamente al cancelar contexto/`SIGINT`.
- [ ] `ui` rechaza rol ausente, `architect`, `reviewer`, `engineer` o desconocido con **`exit 2`** antes de abrir DB o puerto, y falla con **`exit 1`** sin crear archivo si la DB no existe.
- [ ] `memory/go.mod`, `memory/internal/query` y `memory/internal/store` permanecen intactos y todas las suites están en verde.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Paquete `memory/internal/ui` (`NewHandler`, `Serve` con `net.Listen`, endpoints `/api/*` con frontera `query.Service` vs `SELECT` `ReadOnly`, filtros `layer`/`status` en `/api/search`, `HEAD`/`405`/`404`/`403`, CSP sin inline, activos embebidos `web/index.html`, `web/styles.css`, `web/app.js`) + suite sociable `memory/internal/ui/ui_test.go` (`httptest` + `store.Open`). | Aprobación de `PDR-015` `v1` y apertura de `ADR-015`. |
| **MS2** | Subcomando CLI `ui` en `memory/cmd/skills-memory/main.go` (`--role human` obligatorio `exit 2`, `--port`, bind `127.0.0.1`, DB inexistente `exit 1`, shutdown limpio, `--help`) + tests CLI en `memory/cmd/skills-memory/main_test.go` + actualización de `memory/README.md`. | `MS1` completado y certificado en `ADR-015`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **Frontend React/Vite con `node_modules`** | Rechazada | Contradice la postura de binario único Go sin `node_modules` ni Docker; HTML/CSS/JS vanilla embebido con `embed.FS` es instantáneo y de mantenimiento mínimo. |
| **Habilitar CRUD en el Dashboard para `needs_review`** | Rechazada | Decisión explícita del producto (`RF-03`): 100% solo lectura elimina riesgos de CSRF/mutaciones y preserva los gates de `ADR-012`. |
| **Ruta `/api/nodes/{id}` en vez de `/api/node?id=...`** | Rechazada | Los IDs reales de Capa 1 contienen `/` y `:`, que rompen el enrutamiento por segmentos; query param `id` es 100% inequívoco. |

---

## Consecuencias

**Positivas:**
- Exploración visual instantánea de repos, nodos, aristas, búsqueda FTS5 filtrable y hechos `needs_review` sin SQL ni flags CLI.
- Superficie de seguridad mínima (`127.0.0.1`, validación de `Host`, `GET`/`HEAD`, `--role human` obligatorio, CSP sin estilos inline, DOM seguro sin `innerHTML`).
- Cero dependencias nuevas en `go.mod` y cero cambios en `query`/`store`/`install.sh`/`skills/`.

**Negativas o restricciones:**
- La curación de hechos `needs_review` se ejecuta desde terminal (apoyada por el `cli_hint` cotizado en la UI), no con edición directa en la web.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/ui/ui.go` | Nuevo (router HTTP solo lectura, endpoints `/api/*`, `embed.FS`, `net.Listen` + `Serve`) |
| `memory/internal/ui/web/index.html` | Nuevo (interfaz web vanilla embebida, sin `<style>`/`style=` inline) |
| `memory/internal/ui/web/styles.css` | Nuevo (estilos sobrios embebidos) |
| `memory/internal/ui/web/app.js` | Nuevo (pestañas, filtros, búsqueda FTS5 y ficha concepto con `textContent`/`classList`) |
| `memory/internal/ui/ui_test.go` | Nuevo (suite sociable `GIVEN/WHEN/THEN/WHY` con `httptest` + `store.Open`) |
| `memory/cmd/skills-memory/main.go` | Modificado (`MS2` — subcomando `ui`, flag `--port`, `--role human` obligatorio y `--help`) |
| `memory/cmd/skills-memory/main_test.go` | Modificado (`MS2` — tests CLI de `ui`, rechazo de roles `exit 2` y DB inexistente) |
| `memory/README.md` | Modificado (`MS2` — documentación de `ui`) |
| `docs/sprints/014-memoria-portable/015/adr-015-dashboard-web-local-solo-lectura.md` | Nuevo (inicializado tras aprobación de `PDR-015` `v1`) |

---

## Historial de revisión

- **2026-12-10 — `Arquitecto` (v0)**: propuesta técnica inicial a partir de `pdr-memoria-portable.md` (`v2.2`, `aprobado limpio`) y el código real de `memory/internal/query` + `memory/internal/store`.
- **2026-12-10 — `Revisor Técnico` (v0)**: `Aprobado con condiciones` (`.minisprints/pdr-015-review.md`, sin `🔴`). Condiciones `I1` (filtros `layer`/`status` de `/api/search` frente a `query.Recall`) e `I2` (frontera `query.Service` vs `SELECT` parametrizado en `st.DB()` sin tocar `query`/`store`) + `M1`–`M7`.
- **2026-12-10 — `Arquitecto` (v1)**: integración completa de `I1`, `I2` y `M1`–`M7` (filtrado explícito `layer`/`status` en `/api/search`, tabla de fuente por endpoint sin modificar `query`/`store`, `HEAD` sin body, `405` solo en rutas registradas, `net.Listen` para `--port 0`, validación de `Host` loopback, CSP sin estilos inline, clamp `limit > 200` y `cli_hint` cotizado). Sellado `aprobado`; se abre `ADR-015` y se emite orden `MS1`.
