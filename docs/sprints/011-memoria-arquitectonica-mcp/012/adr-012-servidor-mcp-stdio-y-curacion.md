# ADR-012 — Servidor MCP `stdio`, Rol Inmutable Server-Side y Configuración *Opt-In* (`memory/`)

| Campo | Valor |
|---|---|
| **ID** | ADR-012 |
| **Título** | Servidor MCP `stdio`, Rol Inmutable Server-Side y Configuración *Opt-In* (`memory/`) |
| **Estado** | `implementado` |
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

### 3.1. MS1 — Pulidos `ADR-011` + transporte MCP JSON-RPC 2.0 `stdio` (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`11` archivos, todos bajo `memory/`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.1.1 Construido:**

- `memory/internal/store`, `ingest`, `query`: `DeleteEdge` idempotente (no-op si falta); rename puro (crea `applies_to`→new y elimina la vieja); `doc:placeholder` para el ADR superador ausente de commits; `ImpactResult.Layer1 *Layer1View`/`Layer2 *Layer2View` con `omitempty` y `nil` para `architect` (se usó punteros a los tipos existentes, no `*Layer1Impact`/`*Layer2Impact` del texto de §2.4); `relatedDocs` acotado a los ADRs/PDRs vinculados por commits que tocaron el `file` (`M4`).
- `memory/cmd/skills-memory`: nil-guard en la salida texto de `cmdImpact` (`I1`).
- `memory/internal/mcp` (nuevo, solo stdlib): servidor JSON-RPC 2.0 `stdio` con rol inmutable validado (`NewServer` rechaza `""`/`engineer`/`ingestor`/desconocido), framing `<4 MB` con drenado, `initialize` con negociación de versión e idempotencia, guarda `-32002` antes de `initialize`, `tools/list` ordenado, `tools/call` que rechaza `arguments.role` sin invocar el handler, códigos `-32700/-32600/-32601/-32602/-32603`, notificaciones silenciosas y `stdout` solo JSON-RPC.
- Tests: transporte (roles, ciclo de vida, negociación, orden, inyección de `role`, borde JSON, frame `> 4 MB`, notificación) + regresiones de los pulidos (rename puro, `doc:placeholder`, `omitempty`, `relatedDocs`).

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `CGO_ENABLED=0 go test ./...` (cmd/domain/ingest/mcp/query/store) + `go vet` OK; binario estático `9.8 MB`; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked; `go.mod`/`go.sum` intactos (sin deps nuevas); `0` cambios fuera de `memory/`.
- Verificación: `A1` (`*Layer1View`/`*Layer2View` `omitempty`; `architect` omite L1/L2), `A2` (`DeleteEdge` no-op + rename puro), `I1` (nil-guard), `M1`/`M3` (casos borde JSON-RPC + `-32002`), `M4` (`relatedDocs` acotado), `C1`-aislamiento preparado (subcomando `mcp` inmutable queda en `MS2`).

**Estado tras MS1:** pulidos `ADR-011` y transporte JSON-RPC `stdio` certificados; pendientes `MS2`–`MS4`. `ADR-012` permanece `en implementación`.

---

### 3.2. MS2 — Catálogo de tools MCP por rol + subcomando `skills-memory mcp` (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS2 (`8` archivos, todos bajo `memory/`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.2.1 Construido:**

- `memory/internal/domain`: helper aditivo `EdgeLayerFor(rel, fromLayer, toLayer)` (`I3`) que deriva la capa de la relación y revalida con `ValidateEdgeEndpoints`; `supersedes` exige endpoints en la misma capa válida. Sin cambios semánticos en `ADR-011`.
- `memory/internal/mcp` (nuevo `tools.go`): `RegisterMemoryTools` con catálogo filtrado por construcción (`architect` 8 / `reviewer` 9 / `human` 10), enums exactos (`C1`/`C2`/`C3`: 6/4/10 kinds, `cross_repo_contract` en L3, `active|needs_review|superseded`), sin propiedad `role`; `memory_repos` oculta `root_path` a no-`human` (`I2`); `memory_remember`/`memory_link`/`memory_status`/`memory_delete` delegan en `store.*As` con defensa en profundidad; ids `kind-<16 hex>` con `crypto/rand` (`I4`); `memory_ingest` (`repo`|`all:true`) sobre `ingest.IngestRepo`/`IngestAll` (`M1`).
- `memory/internal/mcp/server.go`: cierra `M2` (`tools/call` sin `id` no invoca el handler).
- `memory/cmd/skills-memory`: `runWithIO` (preserva `run`), subcomando `mcp` (`NewServer` `0.2.0` + `RegisterMemoryTools` + `Serve`, rol validado antes de abrir DB/leer `stdin`), reutiliza `domain.EdgeLayerFor` (elimina el helper local) y `usageText` actualizado.
- Tests: `tools_test.go` (catálogo/enums/proyecciones/guardas/ingest/delete), `server_test.go` (`M2`), `domain_test.go` (`EdgeLayerFor`), `main_test.go` (E2E `stdin`/`stdout` del binario).

**3.2.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `CGO_ENABLED=0 go test ./...` (cmd/domain/ingest/mcp/query/store) + `go vet` OK; binario estático `10 MB`; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked; `go.mod`/`go.sum` intactos; `0` cambios fuera de `memory/`.
- Verificación: `C1`/`C2`/`C3` (enums sin `contradiction`/`archived`, con `cross_repo_contract`), `I1` (`query.*Params`), `I2` (`memory_repos` oculta `root_path`; `UpsertEdgeAs`/`DeleteNodeAs(layer)`), `I3` (`domain.EdgeLayerFor`), `I4` (ids `crypto/rand`), `M1` (`IngestAll`), `M2` (notificación `tools/call` sin efectos), `M3` (conteos 8/9/10).
- Ajuste de trazabilidad: `memory/internal/domain/` incorporado a `§6` (aditivo; `ADR-011` sin cambio de contrato).

**Estado tras MS2:** transporte y catálogo de tools MCP por rol certificados; pendientes `MS3`–`MS4`. `ADR-012` permanece `en implementación`.

---

### 3.3. MS3 — Instalador *opt-in*, plantillas MCP y documentación (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS3 (`5` archivos, todos bajo `memory/`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.3.1 Construido:**

- `memory/scripts/install-memory.sh`: instalador *opt-in* atómico e idempotente (`mktemp` + `mv -f` + `trap`), compila `CGO_ENABLED=0` e instala por defecto en `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory` (fuera de `$PATH`, `C1`/`M2`); `--bin-dir`, `--dry-run`, `--help`; flags inválidos `exit 2`, sin `go` `exit 1`.
- `memory/examples/opencode-mcp.json` (esquema **V1** `mcp.<nombre>` + `enabled` + `type:"local"` + `command:[...]`, verificado para opencode `1.17.10`) y `memory/examples/antigravity-mcp.json` (`mcpServers` + `command`/`args`): dos instancias `skills-memory-architect`/`skills-memory-reviewer`, sin `engineer`/`human`.
- `memory/README.md`: build/instalación *opt-in*, `skills-memory mcp`, matriz de **10 tools** (8/9/10), client setup, aislamiento de `@Ingeniero` en 3 capas con la advertencia `C1` de que el seed es `~/.config/opencode` (registrar fuera del seed o seed curado), notas Antigravity/V1→V2 y dependencia `jq`.
- `memory/scripts/test_install_memory.sh`: suite sociable (`GIVEN/WHEN/THEN/WHY`, `trap`) con 31 aserciones sobre ayuda, flags, `--dry-run` sin mutar, instalación real `0755` fuera de `$PATH`, `mcp --role engineer` → `exit 2`, sesión `initialize`+`tools/list` → 8 tools, reinstalación idempotente desde `/tmp` y validación de plantillas con `jq`.

**3.3.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `bash -n` OK; suite del instalador `31/31` desde raíz y `/tmp` (ruta absoluta); `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `git diff install.sh README.md memory/go.mod memory/go.sum` vacío; `worktree == index`; `0` untracked; `0` cambios fuera de `memory/`.
- Verificación: `C1`/`M2` (fuera de `$PATH`, atómico, aislamiento con seed explícito), `I2` (dos instancias con roles fijos), `M1`–`M3` integrados (`jq`, `/tmp` por ruta absoluta, nota V1→V2); plantilla opencode V1 correcta para el entorno.
- Observaciones no bloqueantes (opcionales): `mkdir -p` en el build manual del README; aseverar el token `--role` en las plantillas; no contar el preflight de `jq` como test.

**Estado tras MS3:** instalador, plantillas y documentación certificados; pendiente `MS4`. `ADR-012` permanece `en implementación`.

---

### 3.4. MS4 — Validación en caliente y cierre (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el reporte de validación en caliente de MS4 (`0` cambios de código). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites). `ADR-012` sellado `implementado`.

**3.4.1 Construido (validación, sin código):**

- Instalación *opt-in* aislada con `XDG_DATA_HOME` temporal y DB en `mktemp -d`; DB real (`~/.local/share/skills-agents-memory/memory.db`) ausente antes y después; binario `10 MB`, `0755`, fuera de `$PATH` (`C1`). Repo real registrado con slug canónico `sanahujadev/skills-agents`.
- Sesión **reviewer** real (JSON-RPC 2.0): `initialize` (`skills-memory`/`0.2.0`) → `notifications/initialized` (sin respuesta) → `tools/list` 9 tools (sin propiedad `role`) → `memory_repos` sin `root_path` → `memory_ingest` 56 commits/255 files/24 docs `Incomplete=false` (1.0 s) e idempotente (0 en re-ingesta) → `memory_remember` `invariant-12f6fa64a762729e` con `applies_to` → `memory_context_pack` con invariante, bloque de Capa 2 y `related_docs` 6<12 (`M4`); `remember` L3 y `role` inyectado → `isError`.
- Sesión **architect** real (misma DB): `tools/list` 8 tools (sin `memory_ingest`/`memory_delete`), `memory_remember` `contract-d94d03936967b283`, `memory_impact` sin `layer1`/`layer2`, `memory_context_pack` Capa 3-only, `memory_ingest {"all":true}` → `-32602`, `remember` L2 → `isError`.
- Guardrails `C1`: `mcp` sin rol, `mcp --role engineer` y `--role engineer recall` → `exit 2`. `stdout` de ambas sesiones estrictamente JSON-RPC 2.0; sin fugas.

**3.4.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: Go `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; instalador `31/31` desde raíz y `/tmp`; 5 suites Bash `840`/`43`/`39`/`38`/`3` desde raíz y `/tmp` (rutas absolutas); `/tmp` efímero eliminado; DB real ausente; `git status`/`git diff --cached` vacíos; `ADR-012` intacto por `@Ingeniero`; sin `commit`/`push`.
- Verificación: `ADR-012 §7` completo (`MS1`–`MS4`); `C1`/`M2` (aislamiento e instalación fuera de `$PATH`), `I1`/`I2` (proyecciones), `M4` (`related_docs` acotado), defensa en profundidad (`role` inyectado / fuera de capa / tool no registrada) y `0` regresiones.

**Estado tras MS4:** `ADR-012` **`implementado`** (Sprint 012 cerrado). Integración con las skills y embeddings opcionales quedan fuera del incremento (Sprints 013/014).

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
| `memory/internal/mcp/` | Implementado (`MS1` transporte; `MS2` tools por rol) — servidor JSON-RPC 2.0 `stdio` con rol inmutable y catálogo 8/9/10 |
| `memory/cmd/skills-memory/` | Implementado (`MS1` nil-guard `cmdImpact` `I1`; `MS2` subcomando `mcp` + `runWithIO`) |
| `memory/internal/domain/` | Implementado (`MS2`) — helper aditivo `EdgeLayerFor` (`I3`), sin cambio semántico en `ADR-011` |
| `memory/internal/store/`, `ingest/`, `query/` | Implementado (`MS1`) — `DeleteEdge`, rename puro, `doc:placeholder`, `omitempty` L1/L2 y `relatedDocs` acotado |
| `memory/scripts/`, `memory/examples/`, `memory/README.md` | Implementado (`MS3`) — instalador *opt-in* fuera de `$PATH` (`C1`/`M2`), plantillas `opencode`/`antigravity` y docs |

---

## 7. Criterio de implementación completa

- [x] `MS1`: pulidos `ADR-011` (`DeleteEdge`, rename puro, `doc:placeholder`, `omitempty` L1/L2 + nil-guard `cmdImpact` `I1`, `relatedDocs` `M4`) y transporte JSON-RPC 2.0 `stdio` (`M1`/`M3`) verificados en verde.
- [x] `MS2`: catálogo de tools MCP filtrado por rol (`I1`/`I2`, rechazo de `"role"` inyectado) y subcomando `skills-memory mcp` + tests E2E stdin/stdout verificados en verde.
- [x] `MS3`: `memory/scripts/install-memory.sh` (fuera de `$PATH` `C1`/`M2`), plantillas `opencode`/`antigravity` y `memory/README.md` verificados en verde.
- [x] `MS4`: validación real en caliente de `skills-memory mcp` (`architect` y `reviewer` sobre `skills-agents` con DB temporal), aislamiento de `@Ingeniero` y `0` regresiones en Go + 5 suites Bash.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Pulidos `ADR-011` (`I1`/`M4`) + transporte JSON-RPC 2.0 `stdio` (`internal/mcp/server.go`) + tests | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | Tools MCP por rol (`internal/mcp/tools.go`) + subcomando `skills-memory mcp` + tests E2E | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2` |
| MS3 | Instalador *opt-in* fuera de `$PATH` (`C1`), plantillas `opencode`/`antigravity` y `memory/README.md` | Implementado; auditado `APROBADO para merge`; registrado en `## 3.3` |
| MS4 | Validación real en caliente MCP (`architect`/`reviewer`) + cierre | Implementado; auditado `APROBADO para merge`; registrado en `## 3.4`; ADR sellado `implementado` |

---

## 9. Features resueltos en este incremento

*(Certificación incremental completa: `MS1`–`MS4`. `ADR-012` sellado `implementado`.)*

**MS1 (registrado):**

- `memory/internal/{store,ingest,query}`: `DeleteEdge` idempotente, rename puro, `doc:placeholder`, `*Layer1View`/`*Layer2View` `omitempty` (nil en `architect`) y `relatedDocs` acotado (`M4`). `cmd/skills-memory`: nil-guard `cmdImpact` (`I1`). `memory/internal/mcp` (nuevo, stdlib): servidor JSON-RPC 2.0 `stdio` con rol inmutable, framing `4 MB`, `-32002`, casos borde `M1`, rechazo de `role` inyectado; tests. Sin deps nuevas.

**MS2 (registrado):**

- `memory/internal/domain`: `EdgeLayerFor` aditivo (`I3`). `memory/internal/mcp`: `RegisterMemoryTools` con catálogo por rol `8/9/10`, enums exactos (`C1`/`C2`/`C3`), sin propiedad `role`, `memory_repos` sin `root_path` a no-`human` (`I2`), `memory_ingest` (`M1`), ids `crypto/rand` (`I4`); `server.go` cierra `M2`. `cmd/skills-memory`: subcomando `mcp` + `runWithIO` + reutilización de `domain.EdgeLayerFor`. Tests sociables + E2E del binario. Sin deps nuevas.

**MS3 (registrado):**

- `memory/scripts/install-memory.sh`: instalador *opt-in* atómico/idempotente, `CGO_ENABLED=0`, fuera de `$PATH` por defecto (`C1`/`M2`). `memory/examples/opencode-mcp.json` (V1) y `antigravity-mcp.json` (`mcpServers`), instancias `architect`/`reviewer` sin `engineer`/`human`. `memory/README.md`: opt-in install, `skills-memory mcp`, matriz de 10 tools, client setup, aislamiento de `@Ingeniero` en 3 capas (seed `~/.config/opencode`), `jq`, notas Antigravity/V1→V2. `memory/scripts/test_install_memory.sh`: suite de 31 aserciones con E2E del binario instalado. Sin deps Go nuevas.

**MS4 (registrado — cierre):**

- Validación en caliente real y aislada de `skills-memory mcp` (`reviewer` 9 tools / `architect` 8 tools) sobre `sanahujadev/skills-agents` con DB/`XDG` temporales (DB real ausente antes/después); ingest 56 commits/255 files/24 docs `Incomplete=false` e idempotente (re-ingesta 0); `related_docs` 6<12 (`M4`); guardrails `C1` `2/2/2`; `0` regresiones (Go 6 paquetes + `go vet`; instalador `31/31`; 5 suites `840`/`43`/`39`/`38`/`3` raíz+`/tmp`). Cero cambios de código. **`ADR-012` sellado `implementado`.**

---

## 10. Fuera del incremento actual

- Integración del contrato MCP con degradación elegante en `arquitecto-sprint` y `arquitecto-revisor` (`Sprint 013`).
- Embeddings locales opcionales y auditoría asistida de vigencia (`Sprint 014`).

---

## Historial

- **2026-12-09 — `Arquitecto`**: inicialización de `ADR-012` tras aprobar `PDR-012` `v1` (con `C1`, `I1`, `I2` y `M1`–`M4` integrados); estado `en implementación`.
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`11` archivos, todos bajo `memory/`; `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; binario `9.8 MB`; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked; `go.mod`/`go.sum` intactos). Verificados `A1` (`*Layer1View`/`*Layer2View` `omitempty`), `A2` (`DeleteEdge` no-op + rename puro), `I1` (nil-guard `cmdImpact`), `M1`/`M3` (casos borde JSON-RPC + `-32002`), `M4` (`relatedDocs` acotado); transporte MCP con role injection rechazado sin invocar handler. Observaciones no bloqueantes: `Serve` secuencial, `tools/call` sin `id` ejecuta handler, `writeJSON` ignora encode error. `ADR-012` permanece `en implementación` (pendientes MS2–MS4).
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.2` de **MS2** tras `APROBADO para merge` del `git diff --cached` (`8` archivos, todos bajo `memory/`; `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; binario `10 MB`; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked; `go.mod`/`go.sum` intactos). Verificados `C1`/`C2`/`C3` (enums sin `contradiction`/`archived`, con `cross_repo_contract`), `I1` (`query.*Params`), `I2` (`memory_repos` sin `root_path` a no-`human`; `UpsertEdgeAs`/`DeleteNodeAs(layer)`), `I3` (`domain.EdgeLayerFor`), `I4` (ids `crypto/rand`), `M1` (`IngestAll`), `M2` (`tools/call` sin `id` sin efectos), `M3` (catálogo 8/9/10). Ajuste de trazabilidad: `memory/internal/domain/` incorporado a `§6` (aditivo; `ADR-011` sin cambio de contrato). `ADR-012` permanece `en implementación` (pendientes MS3–MS4).
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.3` de **MS3** tras `APROBADO para merge` del `git diff --cached` (`5` archivos, todos bajo `memory/`; `bash -n` OK; suite del instalador `31/31` desde raíz y `/tmp` por ruta absoluta; `CGO_ENABLED=0 go test ./...` (6 paquetes) + `go vet` OK; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `install.sh`/`README.md` raíz y `go.mod`/`go.sum` intactos; `worktree == index`; `0` untracked). Verificados `C1`/`M2` (instalador atómico fuera de `$PATH`), plantillas `opencode` V1 (verificado para `1.17.10`) y Antigravity con dos instancias sin `engineer`/`human`; README con la advertencia `C1` de `AGENT_CONFIG_SEED` == `~/.config/opencode` y notas `jq`/V1→V2. Observaciones no bloqueantes (opcionales): `mkdir -p` en build manual, aseverar `--role`, preflight `jq` como test. `ADR-012` permanece `en implementación` (pendiente MS4).
- **2026-12-09 — `Revisor Técnico`**: cierre `## 3.4` y **sellado `implementado`** de `ADR-012` tras `APROBADO para merge` de la validación en caliente de **MS4** (`0` cambios de código). Evidencia: `skills-memory mcp` reviewer/architect sobre `sanahujadev/skills-agents` con DB/`XDG` temporales (DB real ausente antes/después); ingest 56 commits/255 files/24 docs `Incomplete=false` + re-ingesta 0; `related_docs` 6<12 (`M4`); guardrails `C1` `2/2/2`; Go `go test` (6 paquetes) + `go vet` OK; instalador `31/31` (raíz+`/tmp`); 5 suites `840`/`43`/`39`/`38`/`3` (raíz+`/tmp`); `worktree`/índice limpios; sin `commit` de código. `ADR-012` **`implementado`** (`Sprint 012` cerrado).
