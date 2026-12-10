# ADR-015 — Dashboard Web Local de Solo Lectura (`skills-memory ui`)

| Campo | Valor |
|---|---|
| **ID** | ADR-015 |
| **Título** | Dashboard Web Local de Solo Lectura (`skills-memory ui`) |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-10 |
| **PDR de origen** | [`pdr-015-dashboard-web-local-solo-lectura.md`](pdr-015-dashboard-web-local-solo-lectura.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.2`, `aprobado limpio`); [`../014/adr-014-portabilidad-json-export-import.md`](../014/adr-014-portabilidad-json-export-import.md) (`Store.DB()`), sin cambios |

---

## 1. Contexto

El PDR Funcional [`pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.2`, `aprobado limpio`) requiere una interfaz web local efímera y 100% solo lectura para explorar repositorios, nodos, aristas, búsqueda FTS5 y hechos `needs_review` sin depender de `node_modules`, Docker ni servicios externos. El PDR Técnico [`pdr-015-dashboard-web-local-solo-lectura.md`](pdr-015-dashboard-web-local-solo-lectura.md) (`v1`, `aprobado`) define la arquitectura de `memory/internal/ui` y su integración en el CLI `skills-memory`.

---

## 2. Decisión

Se incorpora el paquete `memory/internal/ui` (stdlib `net/http` + `embed.FS`, sin tocar `memory/internal/query`, `memory/internal/store` ni `memory/go.mod`) y el subcomando `skills-memory --role human ui`:

- **MS1:** paquete `memory/internal/ui` (`NewHandler`, `Serve` con `net.Listen` en `127.0.0.1:<port>`, endpoints `/api/summary`, `/api/repos`, `/api/nodes`, `/api/edges`, `/api/node?id=...`, `/api/search` con filtros `layer`/`status`, `/api/needs-review` con `cli_hint` cotizado, `HEAD`/`405`/`404`/`403`, CSP sin inline, activos embebidos en `web/`) + suite sociable `ui_test.go`.
- **MS2:** subcomando CLI `ui` en `memory/cmd/skills-memory/main.go` (`--role human` obligatorio `exit 2`, `--port`, DB inexistente `exit 1` sin crearla, shutdown limpio en `SIGINT`/`SIGTERM`, `--help`) + tests CLI en `main_test.go` + documentación en `memory/README.md`.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- Nuevo paquete `memory/internal/ui`: `NewHandler(st *store.Store) http.Handler` (router testeable con `httptest`, sin socket) y `Serve(ctx, st, port, out)` que abre `net.Listen("tcp","127.0.0.1:<port>")`, imprime la URL con el puerto real (`--port 0`) y ejecuta `Shutdown` (3s) al cancelar `ctx`.
- Solo lectura en 3 capas: `GET`/`HEAD` únicamente (405 + `Allow` en rutas registradas; 404 en inexistentes; `HEAD` sin body), SELECT parametrizados en transacciones `ReadOnly` y `query.Service` (`Recall`/`Impact`) en rol `human`. Cero DML.
- Endpoints: `/api/summary`, `/api/repos` (incl. `node_count`), `/api/nodes`, `/api/edges`, `/api/node?id=...` (IDs con `/`/`:`, aristas entrantes/salientes + `impact`), `/api/search` (FTS5 + filtro explícito `layer`/`status`, techo 200 documentado) y `/api/needs-review` (`cli_hint` POSIX-cotizado).
- Endurecimiento: `Host` loopback exacto `{127.0.0.1, localhost}` (403 el resto), `nosniff`, CSP `default-src 'self'; script-src 'self'; style-src 'self'`, `Cache-Control: no-store` en `/api/*` y assets; activos `embed.FS` sin `<style>`/`style=`/`innerHTML` (DOM vía `createElement`/`textContent`/`classList`).
- `handleNode` cierra la tx `ReadOnly` antes de `query.Impact` (pool `SetMaxOpenConns(1)`), evitando el deadlock.

### 3.1.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS1-015): `go test -v ./internal/ui/...` 7 tests PASS, `go test ./...` 8/8, `go vet` sin hallazgos, `CGO_ENABLED=1 go test -race ./internal/ui/...` OK.
- Suites del repositorio 6/6 verdes: `test_install.sh` 38/38 (vía overlay de `script`), `test_validate_skills.sh` 43/43, `test_triad_skills.sh` 40/40, `test_remote_poller.sh` 840/840, `test_install_memory.sh` 31/31; `query`/`store`/`go.mod`/`cmd`/`README` intactos.
- Tests sociables `GIVEN/WHEN/THEN/WHY` con `store.Open` real + `httptest`: summary/listados/filtros/paginación, `/api/node` con deadline (verifica no-deadlock) e `impact`, `/api/search` con `layer`/`status`, `needs-review` + `cli_hint` cotizado, 405/404/403/`HEAD` y assets sin `innerHTML`/inline, `Serve` `--port 0` + shutdown.
- `MS2` (CLI `ui`) pendiente; `Estado` permanece `en implementación — MS1 registrado` (sin sellar `implementado`).

---

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- Subcomando `ui` cableado en `memory/cmd/skills-memory/main.go`: `run` delega en `runWithContext` con `signal.NotifyContext(os.Interrupt, syscall.SIGTERM)`; `runWithIO` = `runWithContext(context.Background(), ...)` (firmas/tests previos intactos); `dispatch` recibe el `ctx`.
- Pre-validación *fail-fast* en `runWithContext` **antes** de `store.Open`: `ui` añadido a `roleAllowedForSubcommand` (`human` solo) y un `case "ui"` valida `--port`/posicionales/`--json` (`parseUIOptions`) y `os.Stat(dbPath)`; rol prohibido → `exit 2`, DB ausente → `exit 1` sin crear archivo. Chequeo defensivo en `cmdUI`.
- `cmdUI` reutiliza el `*store.Store` de `dispatch` y llama `ui.Serve(ctx, st, port, stdout)` (sin reabrir store); `--port` default `8787` (`0..65535`), `--json` rechazado, posicionales rechazados; cierre limpio al cancelar `ctx` → `exit 0`.
- `printUsage` y `memory/README.md` documentan `ui` (solo lectura, `--role human`, `--port`, `Ctrl+C`/SIGTERM, vistas y curación vía CLI).

### 3.2.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS2-015): `go test -v ./cmd/skills-memory/...` 9 tests PASS (7 previos + 2 nuevos), `go test ./...` 8/8, `go vet` sin hallazgos, `CGO_ENABLED=1 go test -race ./cmd/skills-memory/... ./internal/ui/...` OK.
- Suites del repositorio 6/6 verdes (`test_install.sh` 38/38 vía overlay de `script`; `test_remote_poller.sh` 840/840; `test_install_memory.sh` 31/31; triad/validate 40/40 y 43/43). `memory/internal/ui`, `query`, `store`, `go.mod`/`go.sum` intactos; comandos/tests previos sin cambio de comportamiento.
- Tests sociables: `TestCLIUIGuards` (roles/`--port`/`--json`/posicionales/DB ausente sobre el binario: `exit 2`/`exit 1`, sin crear DB; `--help`) y `TestCLIUIEndToEnd` (`runWithContext` + `--port 0` + `io.Pipe` race-safe: URL real, `GET /`/`/api/summary` 200, `POST /api/nodes` 405, `exit 0` al cancelar).
- `MS2` es el último mini-sprint de `Sprint 015`: `§7` completo al cerrar; `ADR-015` sellado `implementado`.

---

## 4. Motivo y alternativas descartadas

- **React/Vite con `node_modules`:** descartado por contradecir binario único Go zero-deps.
- **CRUD de `needs_review` en la UI:** descartado por contrato `RF-03` (100% solo lectura; curación vía CLI).
- **Ruta `/api/nodes/{id}`:** descartada frente a `/api/node?id=...` por colisión de IDs con `/` y `:` en Capa 1.

---

## 5. Consecuencias

**Positivas:**
- Exploración visual instantánea de la memoria local con superficie de ataque mínima (`127.0.0.1`, `Host` loopback, `GET`/`HEAD`, `--role human`, CSP sin estilos inline, DOM seguro sin `innerHTML`).
- Cero dependencias externas en `go.mod` y cero impacto sobre `query`/`store`/`install.sh`/`skills/`.

**Restricciones y riesgos:**
- Curación de hechos `needs_review` realizada desde terminal usando el `cli_hint` cotizado que muestra la UI.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/ui/ui.go` | Nuevo (`MS1` registrado) — router HTTP solo lectura, `/api/*`, `embed.FS`, `Serve` |
| `memory/internal/ui/web/index.html` | Nuevo (`MS1` registrado) — frontend embebido sin estilos inline |
| `memory/internal/ui/web/styles.css` | Nuevo (`MS1` registrado) — estilos embebidos |
| `memory/internal/ui/web/app.js` | Nuevo (`MS1` registrado) — lógica cliente con DOM seguro (`textContent`/`classList`) |
| `memory/internal/ui/ui_test.go` | Nuevo (`MS1` registrado) — suite sociable `httptest` + `store.Open` |
| `memory/cmd/skills-memory/main.go` | Modificado (`MS2` registrado) — subcomando `ui`, `--port`, `runWithContext` y pre-validación *fail-fast* |
| `memory/cmd/skills-memory/main_test.go` | Modificado (`MS2` registrado) — `TestCLIUIGuards` + `TestCLIUIEndToEnd` |
| `memory/README.md` | Modificado (`MS2` registrado) — sección Dashboard (`skills-memory ui`) |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `memory/internal/ui` (API + `embed.FS` + `ui_test.go`) verificado en verde (`go test ./... && go vet ./...`) — registrado en `## 3.1`.
- [x] `MS2`: subcomando CLI `ui`, `main_test.go` y `memory/README.md` verificados en verde (`go test ./...`) — registrado en `## 3.2`.
- [x] `memory/go.mod`, `memory/internal/query` y `memory/internal/store` intactos, y las 6 suites del repositorio en verde sin regresiones (`MS1`+`MS2`; `test_install.sh` 38/38 vía overlay de `script`).

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Paquete `memory/internal/ui` (HTTP solo lectura, `/api/*`, `embed.FS`, `web/*`) + suite sociable `ui_test.go` | Código revisado; registrado en ADR (`MS1`) |
| MS2 | Subcomando CLI `ui` (`--role human` `exit 2`, `--port`, `127.0.0.1`) + `main_test.go` + `memory/README.md` | Código revisado; registrado en ADR (`MS2`) |

---

## 9. Features resueltos en este incremento

`Sprint 015` entrega el Dashboard Web Local completo: el paquete `memory/internal/ui` (router HTTP 100% solo lectura, endpoints `/api/*` con frontera `query.Service` vs SELECT parametrizado en `ReadOnly`, `/api/search` con filtros `layer`/`status`, `/api/node?id=` para IDs con `/`/`:`, `cli_hint` cotizado, `Host` loopback exacto, CSP + DOM seguro, `embed.FS` y `Serve` en `127.0.0.1`) más el subcomando CLI `skills-memory --role human ui` (`--port` `0..65535`, DB inexistente `exit 1` sin crearla, `runWithContext` con `signal.NotifyContext`, pre-validación de rol/flags/DB antes de `store.Open`, cierre limpio en `SIGINT`/`SIGTERM`). Curación de `needs_review` sigue por CLI.

---

## 10. Fuera del incremento actual

- Integración `--with-memory` en `install.sh`, DX de Go (`RN-1`), conexión MCP asistida (`RF-08`) y alias `zmem` (`Sprint 016`).
- Embeddings / búsqueda vectorial (`Sprint 017` opcional).

---

## Historial

- **2026-12-10 — `Arquitecto`**: inicialización de `ADR-015` tras sellar `PDR-015` `v1` (`aprobado`); estado `en implementación`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (`ui.go`, `ui_test.go`, `web/*`); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–9` e `Historial`. Evidencia: 7 tests UI PASS, `go test ./...` 8/8, `go vet` OK, `-race` OK; suites repo 6/6. I1 (tx cerrada antes de `query.Impact`) e I2 (`Host` `{127.0.0.1, localhost}`) integrados. `MS2` (CLI) pendiente; sin sellar `implementado`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS2` tras `APROBADO para merge` en `git diff --cached` (`main.go`, `main_test.go`, `README.md`); anexado `## 3.2`, `§6–9` e `Historial` actualizados y `Estado` sellado `implementado` (último mini-sprint de `Sprint 015`, `§7` completo). Evidencia: 9 tests CLI PASS (7 previos + 2 nuevos), `go test ./...` 8/8, `go vet` OK, `-race` cmd+ui OK; suites repo 6/6. I1 (pre-validación `ui` antes de `store.Open`) e I2 (`runWithContext` + `signal.NotifyContext`) integrados. Deuda menor: N+1 en `/api/node` y techo 200 de `/api/search` (documentados).
