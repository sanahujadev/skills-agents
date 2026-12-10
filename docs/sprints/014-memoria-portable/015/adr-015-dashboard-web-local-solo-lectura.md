# ADR-015 — Dashboard Web Local de Solo Lectura (`skills-memory ui`)

| Campo | Valor |
|---|---|
| **ID** | ADR-015 |
| **Título** | Dashboard Web Local de Solo Lectura (`skills-memory ui`) |
| **Estado** | `en implementación — inicializado; pendiente de MS1` |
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

<!-- Para mini-sprints certificados por @Revisor Técnico, añadir aquí:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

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
| `memory/internal/ui/ui.go` | Pendiente (`MS1`) — router HTTP solo lectura, `/api/*`, `embed.FS`, `Serve` |
| `memory/internal/ui/web/index.html` | Pendiente (`MS1`) — frontend embebido sin estilos inline |
| `memory/internal/ui/web/styles.css` | Pendiente (`MS1`) — estilos embebidos |
| `memory/internal/ui/web/app.js` | Pendiente (`MS1`) — lógica cliente con DOM seguro (`textContent`/`classList`) |
| `memory/internal/ui/ui_test.go` | Pendiente (`MS1`) — suite sociable `httptest` + `store.Open` |
| `memory/cmd/skills-memory/main.go` | Pendiente (`MS2`) — subcomando `ui` + `--port` + `--role human` |
| `memory/cmd/skills-memory/main_test.go` | Pendiente (`MS2`) — tests CLI `ui` |
| `memory/README.md` | Pendiente (`MS2`) — documentación de `ui` |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `memory/internal/ui` (API + `embed.FS` + `ui_test.go`) verificado en verde (`go test ./... && go vet ./...`).
- [ ] `MS2`: subcomando CLI `ui`, `main_test.go` y `memory/README.md` verificados en verde (`go test ./...`).
- [ ] `memory/go.mod`, `memory/internal/query` y `memory/internal/store` intactos, y las 6 suites del repositorio en verde sin regresiones.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Paquete `memory/internal/ui` (HTTP solo lectura, `/api/*`, `embed.FS`, `web/*`) + suite sociable `ui_test.go` | Pendiente de implementación y registro |
| MS2 | Subcomando CLI `ui` (`--role human` `exit 2`, `--port`, `127.0.0.1`) + `main_test.go` + `memory/README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*Pendiente de registro en `MS1`–`MS2` por `@Revisor Técnico`.*

---

## 10. Fuera del incremento actual

- Integración `--with-memory` en `install.sh`, DX de Go (`RN-1`), conexión MCP asistida (`RF-08`) y alias `zmem` (`Sprint 016`).
- Embeddings / búsqueda vectorial (`Sprint 017` opcional).

---

## Historial

- **2026-12-10 — `Arquitecto`**: inicialización de `ADR-015` tras sellar `PDR-015` `v1` (`aprobado`); estado `en implementación`.
