# ADR-021 — Cutover Asistido de Engram, E2E Bidireccional PC ↔ Portátil y Runbook Multi-Equipo

| Campo | Valor |
|---|---|
| **ID** | ADR-021 |
| **Título** | Cutover Asistido de Engram, E2E Bidireccional PC ↔ Portátil y Runbook Multi-Equipo |
| **Estado** | `en implementación` |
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

*(Pendiente de registro incremental por `@Revisor Técnico` tras aprobación de MS1 y MS2.)*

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
| `memory/internal/engrammigrate/cutover.go` | Nuevo (`MS1` pendiente) — motor fail-closed `DisableEngram` con preflight global, symlinks y backup `O_EXCL` |
| `memory/internal/engrammigrate/cutover_test.go` | Nuevo (`MS1` pendiente) — tests sociables de `DisableEngram` |
| `memory/cmd/engram-migrate/main.go` | Modificado (`MS1` pendiente) — subcomando `disable-engram` |
| `memory/cmd/engram-migrate/main_test.go` | Modificado (`MS1` pendiente) — tests CLI `disable-engram` + `TestE2EBidirectionalUnification` |
| `docs/runbooks/migracion-engram-zmem.md` | Nuevo (`MS2` pendiente) — runbook algorítmico repetible PC ↔ portátil y cutover |
| `memory/README.md` | Modificado (`MS2` pendiente) — enlace aditivo al runbook |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `cutover.go`, `cutover_test.go`, `disable-engram` en `main.go` y tests CLI + `TestE2EBidirectionalUnification` en `main_test.go` verificados en verde — pendiente de registro en `## 3.1`.
- [ ] `MS2`: `docs/runbooks/migracion-engram-zmem.md` y enlace aditivo en `memory/README.md` verificados contra comandos reales del CLI — pendiente de registro en `## 3.2`.
- [ ] Todas las suites del repositorio (`go test -race ./...`, `go vet ./...`, `test_install.sh`, `test_install_memory.sh`, `test_zpoller.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `memory/internal/engrammigrate/{cutover.go,cutover_test.go}` + `memory/cmd/engram-migrate/{main.go,main_test.go}` | Pendiente |
| MS2 | `docs/runbooks/migracion-engram-zmem.md` + `memory/README.md` | Pendiente |

---

## 9. Features resueltos en este incremento

*(Pendiente de actualización tras cierre de MS1 y MS2.)*

---

## 10. Fuera del incremento actual

- Embeddings locales opcionales (`PDR-019`, diferido hasta cumplir 3 semanas de uso real post-migración y 3 casos reales donde FTS5 falle).
- Automatización de subida/descarga a proveedores cloud (el canal de nube es elección manual del usuario).

---

## Historial

- **2026-12-16 — `Arquitecto`**: inicialización de `ADR-021` tras sellar `PDR-021` `v2` (`aprobado`, `I1`–`I3`, `I1-v1` y `M1`–`M5` integrados); estado `en implementación`.
