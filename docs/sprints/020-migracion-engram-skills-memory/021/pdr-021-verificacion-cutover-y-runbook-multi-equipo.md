# PDR Técnico — Sprint 021: Verificación por Roles/MCP, Cutover Asistido de Engram y Runbook Multi-Equipo (PC ↔ Portátil)

> **Tipo de documento:** PDR Técnico de Sprint
> **Estado:** `aprobado` — v2 sellada (`Aprobado limpio` por `@Revisor Técnico`)
> **Fecha de creación:** 2026-12-16
> **Última actualización:** 2026-12-16
> **PDR Funcional padre:** [`pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`aprobado`, v2; Sprint `020` `implementado` en `86e1179`/`6207f7c`)
> **ADR objetivo:** [`adr-021-cutover-engram-y-runbook-multi-equipo.md`](adr-021-cutover-engram-y-runbook-multi-equipo.md) (`en implementación`)

---

## 1. Objetivo del Sprint 021

Cerrar la iniciativa `020-migracion-engram-skills-memory` entregando las piezas operativas, deterministas y verificables para completar el cutover de Engram y repetir la migración/unificación entre PC y portátil sin tocar el producto estable `skills-memory`:

1. **Retiro asistido y seguro de Engram en clientes MCP (`engram-migrate disable-engram`):** subcomando *one-off* en `memory/cmd/engram-migrate` respaldado por `memory/internal/engrammigrate/cutover.go` que elimina únicamente las entradas exactas de Engram en OpenCode (`${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json`, contenedor `"mcp"`) y Antigravity (`$HOME/.gemini/config/mcp_config.json`, contenedor `"mcpServers"`), con confirmación explícita (`--yes` o `--dry-run`), preflight global en `--client all` (fallo de uno ⇒ `0` escrituras/backups), resolución segura de symlinks preservando el enlace, backup `O_EXCL` `.bak.<ts>.<4hex>` `0600`, equivalencia semántica garantizada para `context7`, `skills-memory-*`, señuelos y toda clave ajena (`json.RawMessage`), idempotencia y *fail-closed* ante JSON inválido/`.jsonc` o contenedor no-objeto.
2. **Prueba E2E de unificación bidireccional PC ↔ portátil (`main_test.go`):** demuestra sobre dos `*store.Store` SQLite independientes (`pcStore`, `laptopStore`) el ciclo completo `portable.Export` → `engrammigrate.ScanSnapshot` (`scrub-check`) → `portable.Import --on-conflict newest` en ambas direcciones (`PC → portátil` y `portátil → PC`), verificando convergencia de nodos/aristas L2–L3, `UnlinkedRepos` exacto, vinculación real vía `store.AddRepo(ctx, domain.Repo{Slug, RootPath})` sobre un directorio de `t.TempDir()`, preservación de `root_path` locales, proyecciones con `query.New(pcStore)`/`query.New(laptopStore)` e idempotencia (`0` duplicados en segunda corrida).
3. **Runbook algorítmico repetible (`docs/runbooks/migracion-engram-zmem.md`):** procedimiento determinista paso a paso con comandos copy-paste reales (`cd memory && go run ./cmd/engram-migrate ...`, `skills-memory --role human ...`) para PC y portátil que cubre exportación de Engram, `convert` + revisión de cuarentena, importación con `--dry-run`/backup/idempotencia, vinculación `repo add <local-path> --slug <owner/repo>` + `ingest` de `unlinked_repos`, verificación en vivo por rol (`zmem`, `zmem ui`, `skills-memory-architect`, `skills-memory-reviewer`, rechazo `engineer`), unificación bidireccional PC ↔ portátil con `scrub-check` y confirmación humana previa a la nube, cutover asistido de MCP + auditoría/retirada de reglas/instrucciones locales que invocan Engram, y archivo seguro sin borrar nunca `~/.engram/engram.db`.
4. **Referencia aditiva en `memory/README.md`:** enlace conciso al runbook `docs/runbooks/migracion-engram-zmem.md`.

**Invariante de aislamiento:** `memory/cmd/skills-memory/**`, `memory/internal/{domain,portable,store,query,ui,mcp,setupmcp}/**`, `memory/go.mod`, `memory/go.sum`, `install.sh`, `memory/scripts/**`, `remote/**` y `skills/**` **no se modifican**.

---

## 2. Trazabilidad Requisito Funcional → Diseño Técnico

| Requisito padre | Decisión técnica en Sprint 021 | Módulo / Evidencia |
|---|---|---|
| **RF-05** Verificación por rol (`zmem`, `zmem ui`, MCPs, FTS5, `0` prompts/`session_summary`) | Checklist ejecutable en `docs/runbooks/migracion-engram-zmem.md` con comandos exactos por rol (`architect`, `reviewer`, `human`, `engineer` → `exit 2`), comprobación FTS5 y `zmem ui` (`Needs Review`); verificación E2E automatizada sobre `query.New(*store.Store)` y `portable.Import`. | `docs/runbooks/migracion-engram-zmem.md`, `cmd/engram-migrate/main_test.go` |
| **RF-06** Cutover de clientes MCP, instrucciones/reglas de agente y archivo sin borrar `engram.db` | Subcomando `engram-migrate disable-engram` (preflight global, symlinks preservados, backup `O_EXCL` `0600` + `--dry-run` + `--yes` obligatorio, fail-closed, coincidencia exacta sin borrar señuelos, preserva `context7`/`skills-memory-*`) + checklist explícito de retiro de reglas/instrucciones locales de agente (p. ej. `~/.gemini/config/rules/*engram*`) + verificación de que `setup-mcp` no reintroduce `engram` + procedimiento de archivo privado `0700` preservando `~/.engram/engram.db`. | `engrammigrate/cutover.go`, `cmd/engram-migrate/main.go`, `docs/runbooks/migracion-engram-zmem.md` |
| **RF-07** Runbook algorítmico repetible PC ↔ portátil + unificación vía `Snapshot JSON v1` + `scrub-check` | Runbook versionado con secuencia bidireccional (`PC → portátil` y `portátil → PC`), `skills-memory --role human export` → `cd memory && go run ./cmd/engram-migrate scrub-check` (`exit 0`) → confirmación humana → canal manual de nube → `skills-memory --role human import --on-conflict newest` → `repo add` + `ingest` para `unlinked_repos` → verificación `repo list` e idempotencia; validado con test E2E de dos `*store.Store`. | `docs/runbooks/migracion-engram-zmem.md`, `cmd/engram-migrate/main_test.go` |

---

## 3. Arquitectura y Módulos Afectados

### 3.1 Archivos nuevos y modificados (único alcance de escritura)

| Archivo | Tipo | Responsabilidad |
|---|---|---|
| `memory/internal/engrammigrate/cutover.go` | Nuevo (`MS1`) | Motor puro y fail-closed para retirar únicamente entradas exactas de Engram en configs JSON de OpenCode (`mcp`) y Antigravity (`mcpServers`), con preflight global, defaults alineados a `setupmcp` (`XDG_CONFIG_HOME`), resolución segura de symlinks, preservación semántica de todas las claves ajenas (`json.RawMessage`), backup `O_EXCL` `.bak.<ts>.<4hex>` `0600`, escritura atómica e idempotencia. |
| `memory/internal/engrammigrate/cutover_test.go` | Nuevo (`MS1`) | Tests sociables (`GIVEN/WHEN/THEN/WHY`) de `DisableEngram`: OpenCode (`XDG_CONFIG_HOME`), Antigravity, idempotencia (2.ª corrida `unchanged` sin backup), equivalencia semántica de `context7`/`skills-memory-*`/claves raíz y clave señuelo `my-engram-notes`, `--dry-run` sin mutación, preflight global (`--client all` con 1 inválido + 1 válido ⇒ `0` mutaciones/backups), symlink válido (enlace preservado) + symlink roto (fail-closed), fail-closed en `.jsonc`/JSON corrupto/contenedor no-objeto/raíz no-objeto y archivo ausente (`not_found` con `RemovedKeys: []`). |
| `memory/cmd/engram-migrate/main.go` | Modificado (`MS1`) | Agrega subcomando `disable-engram` (`--client`, `--opencode-config`, `--antigravity-config`, `--dry-run`, `--yes`, `--json`) manteniendo intactos `convert` y `scrub-check`. |
| `memory/cmd/engram-migrate/main_test.go` | Modificado (`MS1`) | Tests CLI de `disable-engram` (rechazo sin `--yes` ni `--dry-run` → `exit 2`, `--dry-run`, `--yes`, `--json` con `removed_keys: []` no-nulo y solo clientes solicitados, fail-closed → `exit 1`) + test E2E `TestE2EBidirectionalUnification` sobre dos `*store.Store` SQLite (`portable.Export` → `ScanSnapshot` → `portable.Import --on-conflict newest` → `UnlinkedRepos` + vinculación real `AddRepo` + preservación `root_path` + `query.New` + idempotencia). |
| `docs/runbooks/migracion-engram-zmem.md` | Nuevo (`MS2`) | Runbook algorítmico repetible con comandos copy-paste reales para migración PC y portátil, revisión de cuarentena, verificación por roles/MCP/UI, unificación bidireccional vía nube (con `scrub-check` y confirmación humana), cutover asistido de MCP + reglas/instrucciones locales de agente y archivo sin borrar `engram.db`. |
| `memory/README.md` | Modificado (`MS2`) | Enlace aditivo breve al runbook `docs/runbooks/migracion-engram-zmem.md` (sin alterar contratos ni comandos existentes). |

**Cero nuevas dependencias externas:** `memory/go.mod` y `memory/go.sum` permanecen intactos.

---

## 4. Contratos Técnicos Detallados

### 4.1 Contrato de `cutover.go` (`DisableEngram`, `I1`–`I3`, `M1`–`M2`)

```go
package engrammigrate

type CutoverClient string

const (
	ClientOpenCode    CutoverClient = "opencode"
	ClientAntigravity CutoverClient = "antigravity"
	ClientAll         CutoverClient = "all"
)

type DisableEngramOptions struct {
	Client            CutoverClient // "" equivale a ClientAll
	OpenCodeConfig    string        // default ${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json
	AntigravityConfig string        // default $HOME/.gemini/config/mcp_config.json
	DryRun            bool
	Now               func() time.Time
}

type ClientCutoverResult struct {
	Client       CutoverClient `json:"client"`
	ConfigPath   string        `json:"config_path"`          // ruta solicitada/efectiva del cliente
	ContainerKey string        `json:"container_key"`        // "mcp" o "mcpServers"
	Action       string        `json:"action"`               // "updated" | "unchanged" | "would_update" | "not_found"
	RemovedKeys  []string      `json:"removed_keys"`         // ordenado lexicográficamente; siempre [] no-nulo
	BackupPath   string        `json:"backup_path,omitempty"` // ruta real del backup (sobre target resuelto)
}

type DisableEngramReport struct {
	DryRun  bool                  `json:"dry_run"`
	Results []ClientCutoverResult `json:"results"` // solo los clientes solicitados
}

func DefaultOpenCodeConfigPath() (string, error)
func DefaultAntigravityConfigPath() (string, error)
func DisableEngram(opts DisableEngramOptions) (*DisableEngramReport, error)
```

- **Selección de clientes y defaults alineados con `setupmcp` (`I3`, `M2`):**
  - `opts.Client == ""` se normaliza a `ClientAll`; cualquier valor fuera de `{"", "opencode", "antigravity", "all"}` retorna error de uso.
  - `--client opencode` procesa y reporta **únicamente** `opencode`; `--client antigravity` **únicamente** `antigravity`; `all` ambos en orden determinista (`opencode`, `antigravity`).
  - Defaults de rutas:
    - OpenCode: `${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json` (si `XDG_CONFIG_HOME` está definido y no vacío, usa `$XDG_CONFIG_HOME/opencode/opencode.json`; si no, `$HOME/.config/opencode/opencode.json`).
    - Antigravity: `$HOME/.gemini/config/mcp_config.json`.
- **Regla estricta de coincidencia de claves a retirar (`I2` — cero `contains("engram")`):**
  - Dentro del contenedor (`"mcp"` / `"mcpServers"`), una clave `k` se retira **únicamente** si `lk := strings.ToLower(k)` cumple:
    - `lk == "engram"` || `lk == "gentle-ai-engram"` || `lk == "gentle-ai-engram_engram"` || `strings.HasPrefix(lk, "gentle-ai-engram_")`.
  - Cualquier otra clave —incluidas `skills-memory-architect`, `skills-memory-reviewer`, `context7`, señuelos como `my-engram-notes` o `engram-archive`, y todas las claves de la raíz del JSON— se conserva mediante `map[string]json.RawMessage`.
  - **Nota de equivalencia semántica (`M1`):** `json.MarshalIndent` garantiza **equivalencia semántica** de todos los valores ajenos (no igualdad byte-a-byte de formato/orden del archivo original); los tests verifican equivalencia semántica tras `json.Unmarshal`.
- **Política única de symlinks (`I1`):**
  - Antes de leer, se comprueba `os.Lstat(configPath)`:
    - Si `os.IsNotExist(err)` → `Action: "not_found"`, `RemovedKeys: []string{}`, `BackupPath: ""` (no es error).
    - Si es symlink (`ModeSymlink`): se resuelve el destino real con `filepath.EvalSymlinks(configPath)`. Si el symlink está roto o el target resuelto no es un archivo regular (`!info.Mode().IsRegular()`) → **error fail-closed** sin escribir ni crear backup (aplica también en `--dry-run`). Si es válido, toda lectura, backup `.bak.<ts>.<4hex>` y escritura atómica (`CreateTemp` + `Rename`) se ejecutan sobre la **ruta resuelta (target real)**, **conservando el symlink original intacto**.
    - Si no es symlink y tampoco es archivo regular (ej. directorio) → **error fail-closed**.
  - `ClientCutoverResult.ConfigPath` reporta la ruta configurada del cliente y `BackupPath` la ruta real del backup creado junto al target resuelto.
- **Preflight global fail-closed (`I3` — cero mutaciones parciales):**
  - Fase 1 (**preflight**): para **todos** los clientes seleccionados, se resuelve symlink/stat, se lee el archivo, se valida JSON estricto (rechazando `.jsonc`, truncado, raíz `null`/array/primitivo), se valida que el contenedor (`"mcp"`/`"mcpServers"`) si existe sea un objeto JSON (no `null`/array/primitivo), y se calcula `removedKeys` (ordenado; `[]string{}` si vacío) + el payload JSON re-serializado. Si **cualquier** cliente falla en preflight, `DisableEngram` retorna error inmediatamente con **0 escrituras y 0 backups en todos los clientes**.
  - Fase 2 (**apply**, solo si preflight fue 100% exitoso):
    - Si `len(removedKeys) == 0` → `Action: "unchanged"`, 0 escrituras, 0 backup.
    - Si `opts.DryRun` y `len(removedKeys) > 0` → `Action: "would_update"`, 0 escrituras, 0 backup.
    - Si `!opts.DryRun` y `len(removedKeys) > 0`:
      1. Crea backup `<targetPath>.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` con `os.OpenFile(..., os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)` y hasta 8 reintentos con nuevo sufijo aleatorio si colisiona `os.ErrExist`.
      2. Escribe vía `os.CreateTemp` en `filepath.Dir(targetPath)`, preserva modo original (`stat.Mode().Perm()`, default `0600`), `Sync`, `Close` y `os.Rename(tmpPath, targetPath)` atómico (con limpieza del temp en error).
      3. `Action: "updated"`.

### 4.2 Subcomando CLI `engram-migrate disable-engram` (`main.go`)

```text
cd memory && go run ./cmd/engram-migrate disable-engram \
  [--client opencode|antigravity|all] \
  [--opencode-config <path>] \
  [--antigravity-config <path>] \
  [--dry-run] \
  [--yes] \
  [--json]
```

- **Guardia de confirmación explícita (nunca muta en silencio):**
  - Si `!dryRun && !yes` → imprime error claro en `stderr` exigiendo `--dry-run` (previsualizar) o `--yes` (confirmar escritura con backup) y retorna **`exit 2`** sin tocar ningún archivo.
- **Flags inválidos / `--client` desconocido / argumentos posicionales sobrantes** → `stderr` + **`exit 2`**.
- **Error de I/O, symlink roto o JSON/contenedor inválido (fail-closed)** → `stderr` + **`exit 1`**.
- **Éxito** → salida humana legible (o JSON de `DisableEngramReport` con `--json`) + **`exit 0`**.

### 4.3 Test E2E de Unificación Bidireccional PC ↔ Portátil (`main_test.go`, `M4`)

El test sociable `TestE2EBidirectionalUnification` valida en `t.TempDir()` el contrato completo de `RF-07`:
1. Abre `pcStore` (`*store.Store`) y registra `sanahujadev/skills-agents` con `root_path` real en `t.TempDir()` (`pcSkillsDir`). Importa un snapshot convertido de Engram del PC (nodos L2/L3 + arista `supersedes` + un 2.º repo `sanahujadev/agentes-n8n`).
2. Abre `laptopStore` (`*store.Store`) con `sanahujadev/skills-agents` registrado en `laptopSkillsDir` (`!= pcSkillsDir`) y un hecho L3 nuevo creado solo en el portátil (`updated_at` más reciente o ID nuevo).
3. **Sentido `PC → portátil`:**
   - `portable.Export(ctx, pcStore.DB(), portable.ExportOptions{Layers: []int{2, 3}})` → pasa `engrammigrate.ScanSnapshot` (`0` hallazgos).
   - `portable.Import(ctx, laptopStore.DB(), snapPC, portable.ImportOptions{OnConflict: portable.ConflictNewest})`:
     - Verifica que `laptopStore` incorpora los nodos del PC y que `UnlinkedRepos` es **exactamente `["sanahujadev/agentes-n8n"]`**.
     - Verifica que el `root_path` de `sanahujadev/skills-agents` en `laptopStore` sigue siendo **exactamente `laptopSkillsDir`** (no sobrescrito).
     - Vincula `sanahujadev/agentes-n8n` en `laptopStore` con `laptopStore.AddRepo(ctx, domain.Repo{Slug: "sanahujadev/agentes-n8n", RootPath: laptopN8nDir})` (paso real equivalente a `repo add`, que además crea el nodo L1 `repo:sanahujadev/agentes-n8n`) y verifica `root_path == laptopN8nDir`.
4. **Sentido `portátil → PC`:**
   - `portable.Export(ctx, laptopStore.DB(), portable.ExportOptions{Layers: []int{2, 3}})` → pasa `engrammigrate.ScanSnapshot` (`0` hallazgos); aunque `portable.Export` puede incluir nodos L1 `ref_only` por cierre referencial (`ADR-014`), en este fixture el nodo `repo:sanahujadev/agentes-n8n` no tiene aristas y se omite (solo exporta L2–L3).
   - `portable.Import(ctx, pcStore.DB(), snapLaptop, portable.ImportOptions{OnConflict: portable.ConflictNewest})`:
     - Verifica que `pcStore` incorpora el hecho nuevo del portátil y conserva `root_path == pcSkillsDir`.
5. **Convergencia, proyecciones e idempotencia:**
   - Re-importar `snapLaptop` en `pcStore` y `snapPC` en `laptopStore` devuelve `Nodes.Inserted == 0`, `Nodes.Updated == 0`, `Edges.Inserted == 0`, `Edges.Updated == 0`.
   - `query.New(pcStore).Recall` y `query.New(laptopStore).Recall` devuelven el mismo conjunto de nodos L3 para `domain.RoleArchitect` (sin exponer ningún nodo L1 `repo:<slug>` ni L2) y el mismo conjunto de nodos L2–L3 para `domain.RoleReviewer`/`domain.RoleHuman` (teniendo en cuenta que los nodos L1 `repo:<slug>` creados localmente por `AddRepo` son propios de cada máquina).

### 4.4 Estructura obligatoria del Runbook (`docs/runbooks/migracion-engram-zmem.md`, `M3`)

El runbook debe ser **algorítmico, copy-pasteable y autónomo** usando comandos reales exactos (`cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate ...` y `skills-memory --role human ...`, sin asumir `engram-migrate` en `$PATH`), con criterios de parada explícitos:
1. **Prerrequisitos y variables de sesión** (`REPO_DIR`, `MIG_DIR` con `chmod 700` fuera del repo, `DB_PATH`).
2. **Paso 1 — Backup preventivo y export read-only de Engram** (`cp` con `chmod 600` de `memory.db` si existe; `engram export "$MIG_DIR/engram-export.json" --all`).
3. **Paso 2 — Conversión dry-run y real (`cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate convert ...`)** con `--repo-root` para cada repo local disponible, verificación de ambas ecuaciones de cuadre en `report.json` (`total_export`, `total_relations`, `scrub`, `promotions`) y revisión asistida de `quarantine.md` (`gentle-ai-engram` y `feature`/ambiguas).
4. **Paso 3 — Validación en scratch, importación real e idempotencia (`skills-memory --role human import`)** (`--dry-run` sobre scratch, import real con `--on-conflict newest`, segunda corrida confirmando `inserted=0, updated=0`).
5. **Paso 4 — Vinculación obligatoria de `unlinked_repos`** (`skills-memory --role human repo add <local-path> --slug <owner/repo>` + `skills-memory ingest --repo <slug>`) y verificación con `skills-memory --role human repo list` (comprobando `root_path` locales y reconciliación de `ref_only` de Capa 1).
6. **Paso 5 — Verificación en vivo por rol, FTS5, `zmem ui` y MCPs (`RF-05`)**: comandos exactos para `architect` (solo L3), `reviewer` (L1–L3), `human` (L1–L3), `engineer` (`exit 2`), consulta FTS5, arranque de `skills-memory --role human ui` (`127.0.0.1:8787`, pestaña `Needs Review`) y prueba en OpenCode/Antigravity.
7. **Paso 6 — Unificación bidireccional PC ↔ portátil vía nube (`RF-07`)**:
   - Subpaso `PC → portátil` y subpaso `portátil → PC`: `skills-memory --role human export --out "$MIG_DIR/snap-<host>.json"` → **`cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate scrub-check --in "$MIG_DIR/snap-<host>.json"` (`exit 0` obligatorio)** → **revisión y confirmación humana explícita** (recordando que `export` no hace scrub y el scrub es *best-effort*) → traslado por canal manual de nube elegido por el usuario → `--dry-run` + backup + `skills-memory --role human import <snap.json> --on-conflict newest` → `repo add` + `ingest` para `unlinked_repos` → verificación `repo list` + 2.ª corrida idempotente.
8. **Paso 7 — Cutover asistido de Engram y archivo (`RF-06`, `M2`)**:
   - Previsualización: `cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate disable-engram --dry-run`.
   - Aplicación confirmada: `cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate disable-engram --yes` (crea `.bak.<ts>.<4hex>` `0600`, preserva `context7`, `skills-memory-*` y claves ajenas).
   - Comprobación de que `skills-memory --role human setup-mcp --dry-run` no reintroduce `engram`.
   - Checklist de retiro de reglas/instrucciones locales de agente que invocan Engram (ej. `~/.gemini/config/rules/gentle-ai-02-engram-protocol.md` o reglas equivalentes en OpenCode/Antigravity) para operar solo contra `skills-memory`.
   - Archivo de `engram-export.json`, `report.json` y `quarantine.md` en `$MIG_DIR` (`0700`, fuera del árbol Git); recordatorio explícito de **no borrar `~/.engram/engram.db`** (y procedimiento de rollback desde `.bak.*` si hiciera falta).

---

## 5. Plan de Mini-Sprints (Sprint 021)

| MS | Alcance | Archivos | Verificación obligatoria |
|---|---|---|---|
| **MS1** | Motor `cutover.go` + `cutover_test.go`, subcomando `disable-engram` en `memory/cmd/engram-migrate/main.go` + tests CLI y test E2E `TestE2EBidirectionalUnification` en `main_test.go`. | `memory/internal/engrammigrate/{cutover.go,cutover_test.go}`, `memory/cmd/engram-migrate/{main.go,main_test.go}` | `go test -v ./internal/engrammigrate/... ./cmd/engram-migrate/...`, `go test -race ./...`, `go vet ./...`, suites Bash del repo |
| **MS2** | Runbook algorítmico `docs/runbooks/migracion-engram-zmem.md` + referencia aditiva en `memory/README.md`. | `docs/runbooks/migracion-engram-zmem.md`, `memory/README.md` | Revisión de comandos reales contra CLI actual + suites Go y Bash del repo en verde |

---

## 6. Criterios de Aceptación del Sprint 021

- [ ] `engram-migrate disable-engram` exige `--dry-run` o `--yes` (`exit 2` si faltan ambos), usa `${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json` para OpenCode y `$HOME/.gemini/config/mcp_config.json` para Antigravity, ejecuta preflight global en `--client all` (fallo de un cliente ⇒ `0` escrituras/backups en todos), retira únicamente claves exactas de Engram preservando equivalencia semántica de `context7`, `skills-memory-*`, señuelos (`my-engram-notes`) y claves raíz, resuelve symlinks válidos preservando el enlace y rechaza fail-closed symlinks rotos/JSON inválido/`.jsonc`/contenedor no-objeto, y crea backup `O_EXCL` `.bak.<ts>.<4hex>` `0600` solo cuando hay cambios (idempotente).
- [ ] Test E2E `TestE2EBidirectionalUnification` demuestra la unificación bidireccional PC ↔ portátil sobre dos `*store.Store` (`portable.Export` → `ScanSnapshot` → `portable.Import --on-conflict newest` en ambas direcciones) con `UnlinkedRepos` exacto, vinculación real (`store.AddRepo`), preservación de `root_path` locales, convergencia L2–L3 en `query.New(*store.Store)` (considerando nodos L1 `repo:<slug>` locales) e idempotencia (`0` duplicados).
- [ ] `docs/runbooks/migracion-engram-zmem.md` documenta el procedimiento algorítmico completo y repetible con comandos copy-paste reales (PC, portátil, cuarentena, `repo add`/`ingest`, verificación por roles/MCP/UI, unificación bidireccional con `scrub-check` y confirmación humana previa a la nube, cutover MCP + reglas/instrucciones locales de agente y archivo sin borrar `~/.engram/engram.db`).
- [ ] `memory/README.md` referencia el runbook de forma aditiva sin alterar contratos existentes.
- [ ] `skills-memory`, `store`, `portable`, `domain`, `query`, `ui`, `mcp`, `setupmcp`, `go.mod`, `install.sh` y `skills/` permanecen intactos y todas las suites Go y Bash del repositorio pasan al 100%.

---

## 7. Historial de Iteraciones

- **2026-12-16 — v0 (`Arquitecto`):** borrador técnico inicial del Sprint `021` tras cierre de `ADR-020` (`6207f7c`). Define `engrammigrate/cutover.go` + subcomando `disable-engram`, test E2E de unificación bidireccional PC ↔ portátil, runbook algorítmico `docs/runbooks/migracion-engram-zmem.md` y referencia aditiva en `memory/README.md`.
- **2026-12-16 — Revisión v0 (`Revisor Técnico`):** `Aprobado con condiciones` (`.minisprints/pdr-021-review.md`, `0` bloqueantes, `I1`–`I3` y `M1`–`M5`).
- **2026-12-16 — v1 (`Arquitecto`):** integradas `I1`–`I3` y `M1`–`M5`: política única de symlinks (resuelve válido escribiendo el target real y preservando el enlace; roto/no-regular fail-closed sin backup ni escritura) (`I1`); coincidencia estricta de claves de Engram (`engram`, `gentle-ai-engram`, `gentle-ai-engram_engram`, prefijo `gentle-ai-engram_`) eliminando `contains("engram")` y protegiendo señuelos (`my-engram-notes`) (`I2`); preflight global en `--client all` (fallo de uno ⇒ `0` mutaciones), `Client == ""` ⇒ `ClientAll`, default OpenCode con `XDG_CONFIG_HOME` y backup `O_EXCL` con reintento (`I3`); aclaración de equivalencia semántica JSON, `RemovedKeys: []` no-nulo, comandos reales del runbook, vinculación `UpsertRepo` + `query.New(*store.Store)` en el E2E y criterios `§6` actualizados (`M1`–`M5`).
- **2026-12-16 — Revisión v1 (`Revisor Técnico`):** `Aprobado con condiciones` (`.minisprints/pdr-021-review.md`, `I1`–`I3` y `M1`–`M3`/`M5` verificados; 1 condición residual `I1-v1`: `store.UpsertRepo` no existe, usar `store.AddRepo(ctx, domain.Repo{Slug, RootPath})`).
- **2026-12-16 — v2 (`Arquitecto`):** corregida `I1-v1` reemplazando las 4 referencias de `UpsertRepo` por `store.AddRepo(ctx, domain.Repo{Slug, RootPath})` y ajustando las expectativas del E2E respecto al nodo L1 `repo:<slug>` creado localmente por `AddRepo`.
- **2026-12-16 — Cierre v2 (`Revisor Técnico` + `Arquitecto`):** re-auditoría `Aprobado limpio` (`.minisprints/pdr-021-review.md`, `I1-v1` verificada). Precisada nota de cierre sobre `ref_only` L1 por cierre referencial (`ADR-014`); PDR técnico sellado `aprobado`, abierto `ADR-021` y emitida orden `MS1`.
