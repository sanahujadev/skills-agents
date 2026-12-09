# PDR-012 — Servidor MCP `stdio`, Rol Inmutable Server-Side y Configuración *Opt-In* (`memory/`)

> Propuesta de Decisión de Diseño. Documento previo al ADR-012.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — integrados `C1`, `I1`, `I2` y `M1`–`M4` de `.minisprints/pdr-012-review.md`)
> Fecha de propuesta: 2026-12-09
> Última iteración: 2026-12-09
> Requerimientos relacionados: [`../pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2.1`, `aprobado limpio`); [`../011/adr-011-nucleo-datos-e-ingestor-go.md`](../011/adr-011-nucleo-datos-e-ingestor-go.md) (`implementado`, `e2dd8f9`)

---

## Contexto

`ADR-011` (`implementado`, `e2dd8f9`) completó y validó el núcleo Go aislado `memory/` (`CGO_ENABLED=0`, binario estático `9.8 MB`, `modernc.org/sqlite` con FTS5, 3 capas, proyecciones estrictas por rol, ingestor incremental con drift por ancestría y CLI `skills-memory`).

El siguiente paso del mapa (`pdr-memoria-arquitectonica-mcp.md` `§5`) es **`Sprint 012`**: exponer ese núcleo como un **servidor MCP sobre `stdio`** con **rol fijado e inmutable en el arranque del servidor (`I1`)**, listo para registrarse de forma *opt-in* en clientes locales (`opencode` y Antigravity), manteniendo el aislamiento total de `@Ingeniero` y cero impacto sobre `install.sh` y las 5 suites Bash.

Además, `ADR-011` (`MS2`/`MS3`) dejó 4 ajustes menores de alta relación beneficio/costo que conviene cerrar antes de exponer el contrato MCP a clientes externos:
1. Migración pura en `rename` (`MS2` #1): retirar la arista `applies_to` vieja tras crear la nueva.
2. Placeholder de ADR superador con `source="doc:placeholder"` en vez de `"git:"` (`MS2` #2).
3. Omitir `layer1`/`layer2` vacíos en el JSON de `ImpactResult` para `architect` (`MS3` #3).
4. Acotar `relatedDocs` en `Impact` sobre un archivo a los ADRs/PDRs vinculados por commits que realmente tocaron ese archivo (`MS3` #2).

---

## Decisión propuesta

1. **Transporte MCP `stdio` puro en stdlib Go (cero SDK externo):**
   - Implementar `memory/internal/mcp` usando únicamente la biblioteca estándar de Go (`encoding/json`, `bufio`, `io`), soportando JSON-RPC 2.0 delimitado por nueva línea (`\n`): `initialize`, `notifications/initialized`, `ping`, `tools/list` y `tools/call`.
   - **Disciplina estricta de `stdio`:** `stdout` emite **exclusivamente** tramas JSON-RPC 2.0 válidas (una por línea); todo log o error operativo va estrictamente a `stderr`.
   - Preserva `CGO_ENABLED=0`, cero dependencias nuevas en `go.mod` y el tamaño de ~10 MB del binario `skills-memory`.
2. **Subcomando `skills-memory mcp` con rol obligatorio e inmutable server-side (`I1`):**
   - Arranque: `skills-memory mcp --role <architect|reviewer|human> [--db <path>]` (o vía `SKILLS_MEMORY_ROLE` / `SKILLS_MEMORY_DB`).
   - Si el rol falta, es desconocido o es `engineer`, el proceso termina inmediatamente con `exit 2` **antes** de leer `stdin` (fail-closed).
   - **Ninguna tool MCP expone un parámetro `role`:** si una llamada `tools/call` intenta inyectar `"role"` en `arguments`, el servidor la rechaza explícitamente (`isError: true`, defensa contra escalada por *prompt injection*).
   - **Menos privilegio por construcción en `tools/list` y re-validación en `tools/call`:**
     - Cada rol solo descubre en `tools/list` las tools y enums de `kind`/`relation` permitidos a su capa, y `tools/call` re-valida siempre contra `internal/domain` + `internal/store` + `internal/query`.
3. **Catálogo acotado de tools MCP (`RF-05`):**
   - Lectura: `memory_recall`, `memory_impact`, `memory_context_pack`, `memory_roadmap`, `memory_repos` (solo lectura de repos registrados).
   - Escritura tipada por capa: `memory_remember`, `memory_link`, `memory_status`.
   - Curación y sincronización: `memory_delete` (solo `human`, Capas 2–3), `memory_ingest` (`reviewer` y `human`; **no** expuesto a `architect`, preservando su aislamiento de Capa 1).
4. **Cierre de los 4 pulidos menores de `ADR-011` (`MS2`/`MS3`) en `MS1`:**
   - `store.DeleteEdge` + migración pura en `rename` (`ingest.go`) + `source="doc:placeholder"` (`docs.go`) + `*Layer1Impact`/`*Layer2Impact` con `omitempty` y `relatedDocs` preciso en `query.go`.
5. **Instalación fuera de `$PATH` y aislamiento de `@Ingeniero` (`RF-07`, `RF-08`, `C1`, `M2`):**
   - Script *opt-in* `memory/scripts/install-memory.sh`: compila e instala el binario por defecto en **`${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory`** (**fuera de `$PATH`** de los agentes, `C1`/`M2`), evitando que un `@Ingeniero` con `bash` lo descubra o invoque como `skills-memory --role human` desde `$PATH`. El operador humano lo invoca por ruta absoluta o alias propio, y los clientes MCP lo referencian por ruta absoluta.
   - Plantillas listas para copiar en `memory/examples/opencode-mcp.json` y `memory/examples/antigravity-mcp.json` declarando instancias separadas `skills-memory-architect` (`--role architect`) y `skills-memory-reviewer` (`--role reviewer`), con regla operativa explícita de **no** incluir la config MCP de memoria en el `AGENT_CONFIG_SEED` de `run:ingeniero`. Se documenta el límite residual a nivel SO (sin `bwrap`/aislamiento por UID, un proceso no confinado con `bash` podría invocar rutas absolutas si las conoce; `AGENT_SANDBOX_CMD` cierra ese vector a nivel SO).

---

## Especificaciones Técnicas

### 1. Protocolo MCP `stdio` (`memory/internal/mcp`)

- **Métodos JSON-RPC 2.0 soportados y casos borde (`M1`, `M3`):**
  - `id` preservado como `json.RawMessage` (soporta entero, string o `null`).
  - `initialize`: negocia `protocolVersion` (soporta `2024-11-05` y `2025-03-26`; si el cliente propone otra versión, responde con la versión soportada `2024-11-05` conforme a la spec MCP), devuelve `capabilities: {"tools":{}}` y `serverInfo: {"name":"skills-memory","version":"0.2.0"}`.
  - **Orden de ciclo de vida (`M3`):** `tools/list` y `tools/call` invocados antes de `initialize` retornan error JSON-RPC `-32002` (`Server not initialized`); `initialize` y `ping` siempre se permiten.
  - `notifications/initialized` (notificación sin `id`): aceptada sin emitir respuesta.
  - `ping`: responde `{}`.
  - `tools/list`: devuelve `{ "tools": [...] }` filtrado estrictamente por el `role` fijo del servidor.
  - `tools/call`: valida nombre de tool permitido para `role`, rechaza clave `"role"` en `arguments`, ejecuta contra `store`/`query`/`ingest` y devuelve `{ "content": [{"type":"text","text":"..."}], "isError": false|true }`.
  - Errores estándar (`M1`): JSON malformado → `-32700` (`Parse error`); batch JSON-RPC (`[...]`) o mensaje sin `"jsonrpc":"2.0"` → `-32600` (`Invalid Request`); método desconocido → `-32601` (`Method not found`); parámetros inválidos → `-32602` (`Invalid params`); error interno inesperado → `-32603` (`Internal error`).
- **Control de tamaño de línea (`M1`):** lectura mediante `bufio.Reader` con límite máximo de `4 MB` por mensaje; si una trama excede `4 MB`, se descarta limpiamente y se responde `-32600` sin colgar el servidor.

### 2. Matriz de Tools MCP por Rol (`I1`)

| Tool MCP | `architect` | `reviewer` | `human` | Restricción principal |
|---|---|---|---|---|
| `memory_recall` | ✅ (L3) | ✅ (L1–L3) | ✅ (L1–L3) | Proyección FTS5 por rol |
| `memory_impact` | ✅ (L3) | ✅ (L1–L3) | ✅ (L1–L3) | `architect` omite `layer1`/`layer2` |
| `memory_context_pack` | ✅ (L3) | ✅ (L1–L3 + Inv. L2) | ✅ (L1–L3 + Inv. L2) | `reviewer` incluye `Invariantes de Capa 2` (`I2`) |
| `memory_roadmap` | ✅ (L3) | ✅ (L3) | ✅ (L3) | `roadmap_item` y `dead_end` |
| `memory_repos` | ✅ | ✅ | ✅ | Solo `slug` y `last_ingested_sha` para `architect`/`reviewer` (`root_path` oculto salvo `human`, `I2`) |
| `memory_remember` | ✅ (solo L3) | ✅ (solo L2) | ✅ (L2–L3) | Schema `kind` acotado por rol; `--applies_to` solo L2 |
| `memory_link` | ✅ (solo L3) | ✅ (solo L2) | ✅ (L2–L3) | Schema `relation` acotado por rol; `supersedes` same-layer |
| `memory_status` | ✅ (solo L3) | ✅ (solo L2) | ✅ (L2–L3) | Capa 1 inmutable |
| `memory_ingest` | ❌ | ✅ | ✅ | Ingesta determinista Capa 1 (no expuesta a `architect`) |
| `memory_delete` | ❌ | ❌ | ✅ (L2–L3) | Solo `human`, nunca Capa 1 |

### 3. Pulidos de `ADR-011` Integrados en `MS1`

- **`internal/store/store.go`:** añadir `DeleteEdge(ctx, fromID, toID string, rel domain.EdgeRelation) error`.
- **`internal/ingest/ingest.go`:** en `R* <old> <new>`, tras añadir `applies_to` hacia `file:<slug>:<new>`, eliminar `applies_to` hacia `file:<slug>:<old>` (migración pura).
- **`internal/ingest/docs.go`:** placeholder de ADR superador aún no presente en `HEAD` usa `source = "doc:placeholder"` (en lugar de `"git:"`).
- **`internal/query/query.go` y `cmd/skills-memory/main.go` (`I1`, `M4`):** cambiar `Layer1`/`Layer2` de `ImpactResult` a punteros con `json:"layer1,omitempty"` y `json:"layer2,omitempty"` (eliminando bloques vacíos en el JSON de `architect`), añadir **nil-guard** (`res.Layer1 != nil`, `res.Layer2 != nil`) en la salida de texto de `cmdImpact` (cubierto con test `--role architect impact` en modo texto sin `--json` `I1`), y en `relatedDocs` sobre un nodo `file`, acotar a los ADRs/PDRs enlazados mediante los commits que tocaron ese archivo (`touches` + `implements`) más los vinculados directamente al archivo (con test verificando que ADRs no relacionados del mismo repo quedan excluidos `M4`).

### 4. Instalador y Plantillas *Opt-In* (`memory/scripts/` y `memory/examples/`, `C1`, `M2`)

- **`memory/scripts/install-memory.sh`:** script Bash simple e idempotente (bajo `memory/`, fuera de `install.sh` raíz) que valida `go`, compila `CGO_ENABLED=0 go build -o "${BIN_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin}/skills-memory" ./cmd/skills-memory` (fuera de `$PATH` por defecto `C1`/`M2`) y muestra la ruta absoluta instalada + las plantillas MCP.
- **`memory/examples/opencode-mcp.json`** y **`memory/examples/antigravity-mcp.json`:** ejemplos documentados declarando dos servidores separados (`skills-memory-architect` con `["mcp", "--role", "architect"]` y `skills-memory-reviewer` con `["mcp", "--role", "reviewer"]`) y advertencia explícita de **no** configurar el servidor en agentes `@Ingeniero`.

### Gates de Validación y Criterios de Aceptación

- [ ] `cd memory && CGO_ENABLED=0 go build ./cmd/skills-memory` compila sin CGO ni nuevas dependencias en `go.mod`.
- [ ] `cd memory && CGO_ENABLED=0 go test ./... && CGO_ENABLED=0 go vet ./...` pasan al 100% (incluyendo tests de transporte JSON-RPC 2.0, filtrado `tools/list`, rechazo de `role` inyectado, y E2E sobre stdin/stdout del binario compilado).
- [ ] `skills-memory mcp` sin `--role` o con `--role engineer` falla inmediatamente con `exit 2` sin abrir loop JSON-RPC.
- [ ] Validación real en caliente (`MS4`) ejecutando sesiones JSON-RPC reales contra `skills-memory mcp --role architect` y `--role reviewer` sobre DB temporal con `skills-agents` ingerido, verificando `0` fugas L1/L2 en `architect`, bloque `Invariantes de Capa 2` en `reviewer` y `0` impacto en `install.sh` + 5 suites Bash (`840`/`43`/`39`/`38`/`3`).

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Pulidos `ADR-011` (`DeleteEdge`, rename puro, `doc:placeholder`, `omitempty` L1/L2 y `relatedDocs` acotado) + transporte JSON-RPC 2.0 `stdio` en `memory/internal/mcp/server.go` (`initialize`, `ping`, framing, errores) + tests Go. | Sobre `ADR-011` (`e2dd8f9`); `0` dependencias nuevas en `go.mod`. |
| **MS2** | Catálogo de tools MCP con filtrado `tools/list` y re-validación `tools/call` por rol (`memory/internal/mcp/tools.go`) + subcomando `skills-memory mcp` en `cmd/skills-memory` + tests E2E JSON-RPC sobre stdin/stdout del binario compilado `CGO_ENABLED=0`. | `MS1` certificado y commiteado. |
| **MS3** | Script *opt-in* `memory/scripts/install-memory.sh`, plantillas `memory/examples/opencode-mcp.json` y `antigravity-mcp.json`, actualización de `memory/README.md` y test del instalador *opt-in*. | `MS2` certificado y commiteado. |
| **MS4** | Validación real en caliente de `skills-memory mcp` (`architect` y `reviewer` sobre `skills-agents` con DB temporal), verificación de aislamiento de `@Ingeniero` y 5 suites Bash + sellado de `ADR-012`. | `MS3` certificado y commiteado. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| Importar un SDK MCP Go de terceros | Rechazada | Agrega dependencias volátiles y complejidad para un protocolo `stdio` JSON-RPC 2.0 de 5 métodos que se implementa en ~300 líneas de stdlib puro con control total sobre `stdout`/`stderr` y el enforcement de rol. |
| Exponer un único servidor MCP que acepte `role` como parámetro de cada tool | Rechazada (`I1`) | Permite que un LLM o *prompt injection* escale de `architect` a `human`/`reviewer`; fijar el rol en los argumentos de arranque del servidor cierra el vector por construcción. |
| Exponer `memory_ingest` a `architect` | Rechazada (`RF-03`) | `architect` opera exclusivamente sobre Capa 3; `ingest` muta Capa 1 y pertenece a `reviewer`/`human` (o CLI). |
| Integrar la instalación de `skills-memory` dentro de `install.sh` raíz | Rechazada (`RF-08`) | Rompería el contrato Bash puro/zero-deps de `install.sh`; el instalador *opt-in* vive aislado en `memory/scripts/install-memory.sh`. |

---

## Consecuencias

**Positivas:**
- Permite conectar `opencode` y Antigravity a `skills-memory` vía MCP nativo con aislamiento real de rol y sin procesos daemon.
- Cero dependencias externas nuevas en Go y cero impacto en `install.sh` y las 5 suites Bash.

**Restricciones y riesgos:**
- Cada cliente MCP que use ambos roles registra dos entradas de servidor (`skills-memory-architect` y `skills-memory-reviewer`) apuntando al mismo binario y DB SQLite (coordinado por `WAL` + `busy_timeout=5000`).
- Las skills `arquitecto-sprint` y `arquitecto-revisor` aún no invocan el MCP automáticamente hasta `Sprint 013`.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/mcp/` | Nuevo (`MS1`–`MS2`) — servidor JSON-RPC 2.0 `stdio` y catálogo de tools filtrado por rol |
| `memory/cmd/skills-memory/` | Modificado (`MS2`) — subcomando `mcp` con `--role` obligatorio e inmutable |
| `memory/internal/store/`, `ingest/`, `query/` | Modificado (`MS1`) — `DeleteEdge`, rename puro, `doc:placeholder`, `omitempty` L1/L2 y `relatedDocs` acotado |
| `memory/scripts/`, `memory/examples/`, `memory/README.md` | Nuevo/Modificado (`MS3`) — instalador *opt-in*, plantillas MCP y documentación |

---

## Historial de revisión

- **2026-12-09 — `Arquitecto`**: `v0` inicial alineado a `pdr-memoria-arquitectonica-mcp.md` (`v2.1`) y `ADR-011` (`implementado`, `e2dd8f9`), con transporte MCP `stdio` puro stdlib Go, rol inmutable server-side (`I1`), cierre de pulidos de `ADR-011`, instalador/plantillas *opt-in* y plan `MS1`–`MS4`.
- **2026-12-09 — `Revisor Técnico`**: `v0` — `Aprobado con condiciones` (`.minisprints/pdr-012-review.md`): `C1` (binario fuera de `$PATH` + seed de `run:ingeniero` sin MCP + límite residual documentado), `I1` (nil-guard en `cmdImpact` texto), `I2` (`memory_repos` oculta `root_path` a no-`human`) y `M1`–`M4`.
- **2026-12-09 — `Arquitecto`**: `v1` (`aprobado`) — integración completa de `C1`, `I1`, `I2` y `M1`–`M4`; apertura de `ADR-012` y emisión de `MS1`.
