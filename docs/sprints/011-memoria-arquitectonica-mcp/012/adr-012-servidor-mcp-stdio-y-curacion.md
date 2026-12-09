# ADR-012 — Servidor MCP `stdio`, Rol Inmutable Server-Side y Configuración *Opt-In* (`memory/`)

| Campo | Valor |
|---|---|
| **ID** | ADR-012 |
| **Título** | Servidor MCP `stdio`, Rol Inmutable Server-Side y Configuración *Opt-In* (`memory/`) |
| **Estado** | `en implementación` |
| **Fecha** | 2026-12-09 |
| **PDR de origen** | [`pdr-012-servidor-mcp-stdio-y-curacion.md`](pdr-012-servidor-mcp-stdio-y-curacion.md), aprobado tras auditoría `v0` e integración `v1` (`C1`, `I1`, `I2`, `M1`–`M4`) |
| **Decisiones relacionadas** | [`../pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2.1`, `aprobado limpio`); [`../011/adr-011-nucleo-datos-e-ingestor-go.md`](../011/adr-011-nucleo-datos-e-ingestor-go.md) (`implementado`, sin cambios) |

---

## 1. Contexto

`ADR-011` (`implementado`, `e2dd8f9`) entregó el núcleo Go aislado `memory/` (`CGO_ENABLED=0`, `modernc.org/sqlite` con FTS5, 3 capas, proyecciones estrictas por rol, ingestor incremental y CLI `skills-memory`). El PDR Técnico [`pdr-012-servidor-mcp-stdio-y-curacion.md`](pdr-012-servidor-mcp-stdio-y-curacion.md) (`v1`, `aprobado`) expone ese núcleo sobre **MCP `stdio`** con rol inmutable server-side (`I1`), cierra los 4 pulidos menores de `ADR-011` y entrega instalación/plantillas *opt-in* fuera de `$PATH` (`C1`) en **4 mini-sprints (`MS1`–`MS4`)**.

---

## 2. Decisión

1. **Transporte MCP `stdio` puro en stdlib Go (`memory/internal/mcp`):** JSON-RPC 2.0 delimitado por `\n` (`initialize`, `notifications/initialized`, `ping`, `tools/list`, `tools/call`), `stdout` estricto JSON-RPC, logs a `stderr`, guarda de `initialize` (`-32002`, `M3`), límite `4 MB` por trama y casos borde (`id` raw, batches `-32600`, `-32603`, `M1`), cero SDK externo.
2. **Rol inmutable server-side (`I1`, `I2`):** `skills-memory mcp --role <architect|reviewer|human>` falla cerrado con `exit 2` antes de leer `stdin` si falta el rol o es `engineer`; `tools/list` filtra tools y enums por rol; `tools/call` rechaza cualquier parámetro `"role"` inyectado; `memory_repos` oculta `root_path` a no-`human` (`I2`); `memory_ingest` no se expone a `architect`; `memory_delete` es exclusivo de `human`.
3. **Aislamiento de `@Ingeniero` y binario fuera de `$PATH` (`C1`, `M2`):** `memory/scripts/install-memory.sh` instala por defecto en `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory` (fuera de `$PATH`), con plantillas MCP separadas (`skills-memory-architect` / `skills-memory-reviewer`) y `AGENT_CONFIG_SEED` de `run:ingeniero` sin MCP.
4. **Pulidos `ADR-011` (`I1`, `M4`):** `store.DeleteEdge` + rename puro, `doc:placeholder`, `*Layer1Impact`/`*Layer2Impact` `omitempty` con nil-guard en `cmdImpact` texto y `relatedDocs` acotado a commits del archivo.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.4` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar `MS4`.

<!-- Los registros incrementales ## 3.1 .. ## 3.4 serán anexados por @Revisor Técnico tras cada APROBADO para merge. -->

---

## 4. Motivo y alternativas descartadas

- **SDK MCP Go externo:** descartado para evitar dependencias volátiles en un protocolo `stdio` JSON-RPC 2.0 simple y mantener `CGO_ENABLED=0` ligero.
- **Instalar `skills-memory` en `~/.local/bin` (en `$PATH`):** descartado (`C1`) porque expondría la CLI `--role human` a un `@Ingeniero` con `bash`.
- **Parámetro `role` en cada tool MCP:** descartado (`I1`) para impedir escalada de privilegios por *prompt injection*.

---

## 5. Consecuencias

**Positivas:**
- Conexión MCP nativa para `opencode` y Antigravity con aislamiento real de rol y sin procesos daemon.
- Cero dependencias nuevas en `go.mod` y cero impacto en `install.sh` y las 5 suites Bash.

**Restricciones y riesgos:**
- Sin `bwrap`/aislamiento por UID (`AGENT_SANDBOX_CMD`), un agente no confinado con `bash` podría invocar el binario por ruta absoluta si la conoce (límite residual documentado `C1`).
- Integración de `arquitecto-sprint` y `arquitecto-revisor` con el MCP queda para `Sprint 013`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/mcp/` | Pendiente (`MS1`–`MS2`) — transporte JSON-RPC 2.0 `stdio` y catálogo de tools por rol |
| `memory/cmd/skills-memory/` | Pendiente (`MS1`–`MS2`) — nil-guard `cmdImpact` texto (`I1`) y subcomando `mcp` |
| `memory/internal/store/`, `ingest/`, `query/` | Pendiente (`MS1`) — `DeleteEdge`, rename puro, `doc:placeholder`, `omitempty` L1/L2 y `relatedDocs` acotado |
| `memory/scripts/`, `memory/examples/`, `memory/README.md` | Pendiente (`MS3`) — instalador *opt-in* fuera de `$PATH`, plantillas MCP y docs |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: pulidos `ADR-011` (`DeleteEdge`, rename puro, `doc:placeholder`, `omitempty` L1/L2 + nil-guard `cmdImpact` `I1`, `relatedDocs` `M4`) y transporte JSON-RPC 2.0 `stdio` (`M1`/`M3`) verificados en verde.
- [ ] `MS2`: catálogo de tools MCP filtrado por rol (`I1`/`I2`, rechazo de `"role"` inyectado) y subcomando `skills-memory mcp` + tests E2E stdin/stdout verificados en verde.
- [ ] `MS3`: `memory/scripts/install-memory.sh` (fuera de `$PATH` `C1`/`M2`), plantillas `opencode`/`antigravity` y `memory/README.md` verificados en verde.
- [ ] `MS4`: validación real en caliente de `skills-memory mcp` (`architect` y `reviewer` sobre `skills-agents` con DB temporal), aislamiento de `@Ingeniero` y `0` regresiones en Go + 5 suites Bash.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Pulidos `ADR-011` (`I1`/`M4`) + transporte JSON-RPC 2.0 `stdio` (`internal/mcp/server.go`) + tests | Pendiente de implementación y registro |
| MS2 | Tools MCP por rol (`internal/mcp/tools.go`) + subcomando `skills-memory mcp` + tests E2E | Pendiente de implementación y registro |
| MS3 | Instalador *opt-in* fuera de `$PATH` (`C1`), plantillas `opencode`/`antigravity` y `memory/README.md` | Pendiente de implementación y registro |
| MS4 | Validación real en caliente MCP (`architect`/`reviewer`) + cierre | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de certificación incremental por `@Revisor Técnico` en `MS1`–`MS4`.)*

---

## 10. Fuera del incremento actual

- Integración del contrato MCP con degradación elegante en `arquitecto-sprint` y `arquitecto-revisor` (`Sprint 013`).
- Embeddings locales opcionales y auditoría asistida de vigencia (`Sprint 014`).

---

## Historial

- **2026-12-09 — `Arquitecto`**: inicialización de `ADR-012` tras aprobar `PDR-012` `v1` (con `C1`, `I1`, `I2` y `M1`–`M4` integrados); estado `en implementación`.
