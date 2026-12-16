# ADR-021 — Cutover Asistido de Engram, E2E Bidireccional PC ↔ Portátil y Runbook Multi-Equipo

| Campo | Valor |
|---|---|
| **ID** | ADR-021 |
| **Título** | Cutover Asistido de Engram, E2E Bidireccional PC ↔ Portátil y Runbook Multi-Equipo |
| **Estado** | `en implementación — borrador incremental; MS1 registrado` |
| **Fecha** | 2026-12-16 |
| **PDR de origen** | [`pdr-021-verificacion-cutover-y-runbook-multi-equipo.md`](pdr-021-verificacion-cutover-y-runbook-multi-equipo.md), aprobado tras revisión `v2` |
| **Decisiones relacionadas** | [`../pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`v2`, `aprobado`); [`../020/adr-020-migracion-engram-converter-y-cuarentena.md`](../020/adr-020-migracion-engram-converter-y-cuarentena.md) (`implementado`, `86e1179`/`6207f7c`); [`../../014-memoria-portable/014/adr-014-portabilidad-json-export-import.md`](../../014-memoria-portable/014/adr-014-portabilidad-json-export-import.md) (`Snapshot JSON v1`, sin cambios); [`../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion.md`](../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion.md) (roles/MCP, sin cambios) |

---

## 1. Contexto

El PDR Funcional [`pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`v2`, `aprobado`) cerró el `Sprint 020` con `ADR-020` (`86e1179`/`6207f7c`), entregando el converter `engrammigrate` y la CLI standalone `engram-migrate` (`convert`, `scrub-check`). El `Sprint 021` cierra la iniciativa cubriendo `RF-05` (verificación por roles/MCP/UI), `RF-06` (cutover asistido de clientes MCP e instrucciones/reglas de agente, archivando sin borrar `~/.engram/engram.db`) y `RF-07` (runbook algorítmico repetible y unificación bidireccional PC ↔ portátil vía `Snapshot JSON v1`).

---

## 2. Decisión

Se mantiene el aislamiento total sin modificar `skills-memory`, `setupmcp`, `portable`, `store`, `domain`, `query`, `ui`, `mcp`, `go.mod`, `install.sh` ni `skills/`:

- **MS1:** motor `memory/internal/engrammigrate/cutover.go` + `cutover_test.go` y subcomando `disable-engram` en `memory/cmd/engram-migrate/{main.go,main_test.go}`:
  - Coincidencia estricta de claves (`engram`, `gentle-ai-engram`, `gentle-ai-engram_engram`, prefijo `gentle-ai-engram_`; sin `contains("engram")`), preservando equivalencia semántica de `context7`, `skills-memory-*`, señuelos (`my-engram-notes`) y claves raíz mediante `json.RawMessage`.
  - Preflight global en `--client all` (`Client == ""` ⇒ `ClientAll`): fallo de cualquier cliente implica `0` escrituras y `0` backups globales.
  - Defaults alineados con `setupmcp` (`${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json` y `$HOME/.gemini/config/mcp_config.json`).
  - Política única de symlinks: resuelve symlinks válidos con `filepath.EvalSymlinks` escribiendo/respaldando el target real y preservando el enlace; symlink roto o target no-regular falla cerrado sin escrituras ni backups.
  - Guardia obligatoria `--dry-run` o `--yes` (`exit 2` si faltan ambos) y backup `.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` `0600` con `O_CREATE|O_EXCL` y reintentos ante colisión.
  - Test E2E `TestE2EBidirectionalUnification` sobre dos `*store.Store` (`portable.Export` → `ScanSnapshot` → `portable.Import --on-conflict newest`, `store.AddRepo` para `unlinked_repos`, preservación de `root_path`, proyecciones en `query.New(*store.Store)` e idempotencia).
- **MS2:** runbook algorítmico repetible `docs/runbooks/migracion-engram-zmem.md` (con comandos copy-paste reales para PC y portátil, cuarentena, `repo add`/`ingest`, verificación por roles/MCP/UI, unificación bidireccional con `scrub-check` y confirmación humana previa a la nube, cutover MCP + reglas/instrucciones locales de agente y archivo sin borrar `~/.engram/engram.db`) + referencia aditiva en `memory/README.md`.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- `memory/internal/engrammigrate/cutover.go`: API exportada (`CutoverClient`, `ClientOpenCode`/`ClientAntigravity`/`ClientAll`, `ErrInvalidCutoverClient`, `DisableEngramOptions`, `ClientCutoverResult`, `DisableEngramReport`, `DefaultOpenCodeConfigPath`, `DefaultAntigravityConfigPath`, `DisableEngram`); selección determinista (vacío ⇒ `all`; solo clientes solicitados), defaults `XDG_CONFIG_HOME`/HOME alineados a `setupmcp`; coincidencia estricta de claves (`engram`, `gentle-ai-engram`, `gentle-ai-engram_engram`, prefijo `gentle-ai-engram_`, sin `contains`); política única de symlinks (`Lstat`/`EvalSymlinks`, target regular, escritura/backup sobre target real preservando el enlace; roto/no-regular fail-closed incluso en `--dry-run`); preflight global todo-o-nada sobre todos los clientes seleccionados antes de cualquier backup/escritura; backup `.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` `0600` con `O_EXCL` y hasta 8 reintentos usando `opts.Now`; escritura atómica preservando modo; preservación semántica de claves ajenas vía `json.RawMessage`.
- `memory/internal/engrammigrate/cutover_test.go`: 7 tests sociables `GIVEN/WHEN/THEN/WHY` (OpenCode/Antigravity + backups, idempotencia, dry-run, preflight global, symlinks válido/roto/dir, fail-closed/not_found/unchanged, selección de clientes) + test de colisión `O_EXCL`.
- `memory/cmd/engram-migrate/main.go`: subcomando `disable-engram` (`--client`, `--opencode-config`, `--antigravity-config`, `--dry-run`, `--yes`, `--json`; ayuda raíz/subcomando); guardia `!dryRun && !yes` → `exit 2`; cliente inválido/posicionales/flag inválido → `exit 2`; I/O/symlink/JSON/contenedor inválido → `exit 1`; salida humana/JSON y `exit 0`; `convert`/`scrub-check` intactos.
- `memory/cmd/engram-migrate/main_test.go`: tests CLI de `disable-engram` (guardia, dry-run JSON/humano, apply `--yes` con backup 0600, `not_found` `removed_keys: []`, corrupto exit 1, cliente inválido/posicional exit 2) + `TestE2EBidirectionalUnification` sobre dos `*store.Store` (`AddRepo`, `portable.Export` → `ScanSnapshot` → `portable.Import --on-conflict newest` en ambos sentidos, `UnlinkedRepos` exacto, `root_path` preservado, capas L1 locales, convergencia `query.New(st).Recall` por rol e idempotencia).

### 3.1.2 Cobertura revisada en código
- Evidencia determinista reportada (2026-12-16, MS1-021): focused 46 PASS/0 FAIL (`go test -v ./internal/engrammigrate/... ./cmd/engram-migrate/...`); `go test -race ./...` 11/11; `go test ./...` 11/11; `go vet ./...` sin hallazgos; línea base `cf9be19` verde (11/11 + vet); suites Bash `test_install.sh` 50/50 (bwrap+script), `test_install_memory.sh` 83/83, `test_zpoller.sh` 26/26, `test_validate_skills.sh` 43/43, `test_triad_skills.sh` 40/40, `test_remote_poller.sh` 840/840, `validate_skills.sh` 3 skills; `gofmt -l` vacío.
- Auditoría estática del `git diff --cached`: exactamente 4 archivos (2 nuevos `cutover*.go`, 2 modificados `main*.go`; +1740/−3), `worktree == index`, 0 untracked; `migrate.go`/`scrub.go`/`adr_promote.go`/`migrate_test.go`, `cmd/skills-memory/**`, `internal/{domain,portable,store,query,ui,mcp,setupmcp}`, `go.mod`/`go.sum`, scripts y docs intactos.
- `MS2` (runbook `docs/runbooks/migracion-engram-zmem.md` + `memory/README.md`) permanece **pendiente**; `Estado` no se sella `implementado`.

---

## 4. Motivo y alternativas descartadas

- **Usar coincidencia por subcadena `contains("engram")`:** descartada (`I2`) por el riesgo de borrar servidores MCP ajenos del usuario (p. ej. `my-engram-notes` o `engram-archive`).
- **Aplicar `--client all` por cliente sin preflight global:** descartada (`I3`) porque ante un config corrupto dejaría el otro cliente ya mutado en estado parcial.
- **Reemplazar symlinks por archivos regulares en `os.Rename`:** descartada (`I1`); resolver el target real con `filepath.EvalSymlinks` conserva el symlink intacto y falla cerrado en symlinks rotos.
- **Añadir `disable-engram` a `skills-memory setup-mcp`:** descartada para no contaminar el binario productivo estable con lógica *one-off* de retiro de Engram.

---

## 5. Consecuencias

**Positivas:**
- Cutover reproducible, reversible (`.bak.*` `0600`) y seguro (preflight global, fail-closed, confirmación explícita `--yes`).
- Flujo multi-equipo PC ↔ portátil probado de punta a punta en código real y documentado como runbook copy-pasteable.

**Restricciones y riesgos:**
- El re-marshal JSON preserva equivalencia semántica de claves ajenas, pero reformatea indentación/orden de claves (mitigado con backup previo).
- La retirada de reglas/instrucciones locales de agente fuera del repo (ej. `~/.gemini/config/rules/*engram*`) se realiza siguiendo el checklist del runbook con confirmación humana.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/engrammigrate/cutover.go` | Nuevo (`MS1` registrado) — motor fail-closed `DisableEngram` con preflight global, symlinks y backup `O_EXCL` |
| `memory/internal/engrammigrate/cutover_test.go` | Nuevo (`MS1` registrado) — tests sociables de `DisableEngram` |
| `memory/cmd/engram-migrate/main.go` | Modificado (`MS1` registrado) — subcomando `disable-engram` |
| `memory/cmd/engram-migrate/main_test.go` | Modificado (`MS1` registrado) — tests CLI `disable-engram` + `TestE2EBidirectionalUnification` |
| `docs/runbooks/migracion-engram-zmem.md` | Nuevo (`MS2` pendiente) — runbook algorítmico repetible PC ↔ portátil y cutover |
| `memory/README.md` | Modificado (`MS2` pendiente) — enlace aditivo al runbook |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `cutover.go`, `cutover_test.go`, `disable-engram` en `main.go` y tests CLI + `TestE2EBidirectionalUnification` en `main_test.go` verificados en verde — registrado en `## 3.1`.
- [ ] `MS2`: `docs/runbooks/migracion-engram-zmem.md` y enlace aditivo en `memory/README.md` verificados contra comandos reales del CLI — pendiente de registro en `## 3.2`.
- [ ] Todas las suites del repositorio (`go test -race ./...`, `go vet ./...`, `test_install.sh`, `test_install_memory.sh`, `test_zpoller.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `memory/internal/engrammigrate/{cutover.go,cutover_test.go}` + `memory/cmd/engram-migrate/{main.go,main_test.go}` | Código revisado; registrado en ADR (`MS1`) |
| MS2 | `docs/runbooks/migracion-engram-zmem.md` + `memory/README.md` | Pendiente |

---

## 9. Features resueltos en este incremento

- **MS1** — cutover asistido + E2E bidireccional: `cutover.go` (`DisableEngram`, symlinks preservados, preflight global, claves estrictas, backups `O_EXCL` 0600), subcomando CLI `disable-engram` con guardia `--dry-run`/`--yes` y tests sociables (46 PASS) + `TestE2EBidirectionalUnification` sobre dos `*store.Store` (PC ↔ portátil, `AddRepo`, `UnlinkedRepos`, `root_path`, `query.New` por rol e idempotencia).
- **MS2** — pendiente: runbook `docs/runbooks/migracion-engram-zmem.md` y enlace aditivo en `memory/README.md`.

---

## 10. Fuera del incremento actual

- Embeddings locales opcionales (`PDR-019`, diferido hasta cumplir 3 semanas de uso real post-migración y 3 casos reales donde FTS5 falle).
- Automatización de subida/descarga a proveedores cloud (el canal de nube es elección manual del usuario).

---

## Historial

- **2026-12-16 — `Arquitecto`**: inicialización de `ADR-021` tras sellar `PDR-021` `v2` (`aprobado`, `I1`–`I3`, `I1-v1` y `M1`–`M5` integrados); estado `en implementación`.
- **2026-12-16 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (4 archivos: 2 nuevos `memory/internal/engrammigrate/cutover*.go`, 2 modificados `memory/cmd/engram-migrate/main*.go`; +1740/−3); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–10` e `Historial`. Evidencia reportada: focused 46 PASS, `go test -race ./...` 11/11, `go test ./...` 11/11, `go vet` OK, baseline `cf9be19` verde, `test_install` 50/50 (bwrap+script), `test_install_memory` 83/83, `test_zpoller` 26/26, `test_validate_skills` 43/43, `test_triad_skills` 40/40, `test_remote_poller` 840/840, `validate_skills` 3 skills, `gofmt -l` vacío. `MS2` pendiente; sin sellar `implementado`.
