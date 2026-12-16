# ADR-020 — Converter *One-Off* Engram → `Snapshot JSON v1`, Cuarentena, Scrub y Promoción por ADRs

| Campo | Valor |
|---|---|
| **ID** | ADR-020 |
| **Título** | Converter *One-Off* Engram → `Snapshot JSON v1`, Cuarentena, Scrub y Promoción por ADRs |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-16 |
| **PDR de origen** | [`pdr-020-migracion-engram-converter-y-cuarentena.md`](pdr-020-migracion-engram-converter-y-cuarentena.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`v2`, `aprobado`); [`../../014-memoria-portable/014/adr-014-portabilidad-json-export-import.md`](../../014-memoria-portable/014/adr-014-portabilidad-json-export-import.md) (`Snapshot JSON v1`, sin cambios); [`../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion.md`](../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion.md) (matriz de roles y capas, sin cambios) |

---

## 1. Contexto

El PDR Funcional [`pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`v2`, `aprobado`) define la migración de memoria desde Engram hacia `skills-memory` (`zmem`) en dos carriles (automático + cuarentena), sin acceso directo DB→DB, reutilizando `Snapshot JSON v1` (`ADR-014`), aplicando scrub de secretos/PII en snapshot y cuarentena, y promoviendo de `needs_review` a `active` únicamente los hechos respaldados por un `ADR` en estado exacto `implementado` (**0 escaneo de código**).

---

## 2. Decisión

Se implementa la herramienta *one-off* de forma completamente aislada dentro del módulo Go `memory/` sin modificar `skills-memory`, `store`, `portable`, `domain`, `query`, `ui`, `mcp`, `setupmcp`, `go.mod`, `install.sh` ni `install-memory.sh`:

- **MS1:** paquete puro `memory/internal/engrammigrate` (`migrate.go`, `scrub.go`, `adr_promote.go`, `migrate_test.go`) que parsea `engram export` (`version 0.2.0`, incluyendo `relations`), aplica el mapa explícito verificado de slugs, separa exclusiones (`session_summary`, `deleted_at` defensivo) y cuarentena (`unmapped_project`, `unknown_or_ambiguous_type` incluido `feature`, `missing_title_or_content`, `invalid_timestamp`), genera IDs y procedencia (`sync_id`) deterministas cross-máquina, mapea relaciones `supersedes` válidas y reporta no soportadas/omitidas sin abortar, aplica scrub RE2 (con exclusión `@example.*` en Go) a snapshot y cuarentena, ejecuta promoción determinista por `docs/sprints/**/adr-*.md` en estado exacto `implementado` (0 código), y valida `portable.ValidateSnapshot` + ecuaciones de cuadre.
- **MS2:** CLI standalone `memory/cmd/engram-migrate` (`main.go`, `main_test.go`), invocable fuera de `$PATH` (`cd memory && go run ./cmd/engram-migrate ...`, preservando `C1`), con subcomandos `convert` (`--dry-run` con salidas opcionales, escrituras atómicas `0600` / dirs `0700`) y `scrub-check` (`exit 0` limpio / `exit 3` hallazgos), más test E2E sociable importando en DB scratch vía `portable.Import` (idempotencia `0` duplicados) y verificando proyecciones de rol en `query.Service` + rechazo de `engineer` vía `domain.ParseRole`.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- `memory/internal/engrammigrate/migrate.go`: API exportada (`DefaultSlugMap`, `ValidateSlugMap`, `ParseExport`, `ConvertBytes`, `Convert`, `RenderQuarantineMarkdown`) y DTOs/JSON tags exactos (`Report`, `QuarantineItem`, findings); parseo `engram export` 0.2.0 con `relations`; normalización de timestamps a RFC3339 UTC; mapa explícito verificado de slugs; filtrado determinista (`soft_deleted` defensivo, `session_summary`, `unmapped_project`, `missing_title_or_content`, `unknown_or_ambiguous_type`, `invalid_timestamp`); IDs/procedencia cross-máquina por `topic_key → sync_id → hash` y `sync_id`; cabecera `Snapshot v1` (`SchemaVersion`, `ExportedAt`, `Filters{Layers:[2,3]}`); orden determinista de Repos/Nodes/Edges/Quarantine/Promotions/SkippedDetails; mapeo `supersedes` (`source_id → FromID`, `target_id → ToID`) con validación de extremos/capa/timestamp/dedupe y reporte de no soportadas/omitidas; `portable.ValidateSnapshot` y ambas ecuaciones de cuadre.
- `memory/internal/engrammigrate/scrub.go`: `ScrubText`/`ScanSnapshot` con RE2 puro, 8 categorías, exclusión `@example.com`/`@example.org` en lógica Go, contadores por categoría y sin exponer valores secretos.
- `memory/internal/engrammigrate/adr_promote.go`: escáner restringido a `<repo_root>/docs/sprints/**/adr-*.md` (archivos regulares, 0 escaneo de código), parser estricto de estado exacto `implementado` en primeras 60 líneas y matcher determinista `ADR|PDR-S?NNN` por `repo_slug`; evidencia ordenada por `node_id` y `adr_corpus` ordenado.
- `memory/internal/engrammigrate/migrate_test.go`: 8 tests sociables `GIVEN/WHEN/THEN/WHY` (fixture 0.2.0 con `relations`, bordes de cuarentena, dirección/skips de relaciones, determinismo mismo-hash/reordenado, dedupe/`deleted_at`, scrub y `ScanSnapshot`, promoción ADR sin escaneo de código, API `DefaultSlugMap`/`ValidateSlugMap`/`ParseExport`/render).
- `MS2` (CLI `memory/cmd/engram-migrate` + `main_test.go` y E2E) permanece **pendiente**; `Estado` no se sella `implementado`.

### 3.1.2 Cobertura revisada en código
- Evidencia determinista reportada (2026-12-16, MS1-020): `cd memory && go test -v ./internal/engrammigrate/...` 8/8 PASS; `go test -race ./...` 10/10 paquetes ok; `go test ./...` 10/10; `go vet ./...` sin hallazgos; línea base `5d5b65f` verde; suites Bash `test_install.sh` 50/50 (bwrap+script), `test_install_memory.sh` 83/83, `test_zpoller.sh` 26/26, `test_remote_poller.sh` 840/840, `test_validate_skills.sh` 43/43, `test_triad_skills.sh` 40/40, `validate_skills.sh` 3 skills.
- Auditoría estática del `git diff --cached`: exactamente 4 archivos nuevos (+1983 líneas), `worktree == index`, 0 untracked, protected files (`go.mod`, `go.sum`, `store`, `portable`, `domain`, `skills-memory`, `install.sh`) intactos; `MS2` y suites de cierre final pendientes.
- Se corrigió en este registro el enlace de ADR-012 (referencia correcta `adr-012-servidor-mcp-stdio-y-curacion.md`); sin cambio de alcance.

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- `memory/cmd/engram-migrate/main.go`: CLI standalone invocable fuera de `$PATH`; `main()` delega en `run(args []string, stdout, stderr io.Writer) int` sin `os.Exit` en `run`/subcomandos; ayuda raíz/subcomandos (`-h/--help/help` → `exit 0`), errores a `stderr`.
- `convert`: flags `--in`, `--out`, `--report`, `--quarantine`, `--slug-map`, `--repo-root` repetible (`slug=dir` validado) y `--dry-run`; `--in` obligatorio y salidas obligatorias salvo `--dry-run`; `--slug-map` I/O → `exit 1`, JSON inválido/null/`ValidateSlugMap` inválido → `exit 2`; `ConvertBytes` con `SlugMap`/`RepoRoots`; serialización determinista `json.MarshalIndent(..., "", "  ") + "\n"` para Snapshot/Report y `RenderQuarantineMarkdown`; escritura atómica `writeFileAtomic0600` (`MkdirAll 0700`, temp en mismo dir, `Chmod 0600`, `Write`, `Sync`, `Close`, `Rename`, limpieza del temp), re-ejecutable por archivo; `--dry-run` sin escribir archivos ni crear directorios; resumen por contadores (sin títulos/contenidos/secretos) y `exit 0`.
- `scrub-check`: `--in` y `--json`; `portable.ReadSnapshotFile` (I/O/JSON/snapshot inválido → `exit 1`); `ScanSnapshot`; salida JSON `{clean, findings_count, findings}` con `findings` slice no-nulo (`[]` cuando limpio), salida humana solo `location`/`category`/`count`; `exit 0` limpio / `exit 3` con hallazgos; códigos `0/1/2/3` conforme al PDR.
- `memory/cmd/engram-migrate/main_test.go`: 5 tests sociables/E2E `GIVEN/WHEN/THEN/WHY` (`convert --dry-run` sin escrituras/dirs; `convert` real con permisos `0600`/`0700`, `portable.ReadSnapshotFile`, ecuaciones de cuadre, promoción ADR y sin secretos en salidas; E2E `portable.Import` dry-run/real/2.ª corrida idempotente + `query.New(st).Recall` para `architect`/`reviewer`/`human` + rechazo `engineer`; `scrub-check` limpio/sucio en texto/JSON; ayuda y errores `exit 1/2`, incluyendo `--slug-map` I/O vs JSON/validación).

### 3.2.2 Cobertura revisada en código
- Evidencia determinista reportada (2026-12-16, MS2-020): `cd memory && go test -v ./cmd/engram-migrate/...` 5/5 PASS; `go test -race ./...` 11/11 paquetes ok; `go test ./...` 11/11; `go vet ./...` sin hallazgos; línea base `86e1179` verde; suites Bash `test_install.sh` 50/50 (bwrap+script), `test_install_memory.sh` 83/83, `test_zpoller.sh` 26/26, `test_remote_poller.sh` 840/840, `test_validate_skills.sh` 43/43, `test_triad_skills.sh` 40/40, `validate_skills.sh` 3 skills.
- Auditoría estática del `git diff --cached`: exactamente 2 archivos nuevos (`memory/cmd/engram-migrate/main.go` y `main_test.go`, +935 líneas), `worktree == index`, 0 untracked; `memory/internal/engrammigrate/**`, `cmd/skills-memory`, `go.mod`/`go.sum`, scripts, `store`, `portable`, `domain` y `query` intactos.
- `MS2` es el último mini-sprint planificado de `ADR-020`: `§7` completo; `ADR-020` sellado `implementado` (Sprint `020` cerrado; verificación en vivo/cutover/runbook quedan en Sprint `021`).

---

## 4. Motivo y alternativas descartadas

- **Añadir subcomandos de Engram dentro del binario productivo `skills-memory`:** descartada para evitar acoplar el producto estable a una herramienta *one-off* que se retirará tras el cutover (Sprint `021`).
- **Escribir el converter en Bash/Python fuera de `memory/`:** descartada porque no permite validar en tiempo de compilación ni reutilizar `portable.ValidateSnapshot` y `domain.LayerForKind` directamente.
- **Ignorar `relations` del export `0.2.0`:** descartada (`I1`); `RF-02` exige mapear relaciones soportadas (`supersedes`) y reportar las no soportadas sin abortar.
- **Verificar proyecciones de rol solo contra `store.Store`:** descartada (`I2`); `store.Store` no conoce roles, las proyecciones viven en `query.Service`, `domain.ParseRole`, MCP y CLI.

---

## 5. Consecuencias

**Positivas:**
- Aislamiento total: cero regresiones sobre `skills-memory`, `portable`, `store`, `go.mod` o `install.sh`.
- Reproducibilidad determinista byte-a-byte entre PC y portátil (`sync_id`, orden estable, ecuaciones de cuadre).
- Reutilización directa de `scrub-check` en el runbook del Sprint `021` antes de subir snapshots `zmem export` a la nube.

**Restricciones y riesgos:**
- El scrub RE2 es *best-effort* por patrones (PII cubre `email`); no reemplaza la revisión y confirmación humana obligatoria antes de subir snapshots a la nube.
- La promoción a `active` requiere `--repo-root` local con `docs/sprints/**/adr-*.md`; repos sin `docs/sprints/` (como `sanahuja-dev-api`) o no clonados permanecen en `needs_review`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/engrammigrate/migrate.go` | Nuevo (`MS1` registrado) — parseo `0.2.0` + `relations`, clasificación, cuarentena, snapshot determinista |
| `memory/internal/engrammigrate/scrub.go` | Nuevo (`MS1` registrado) — scrub RE2 para snapshot, cuarentena y `ScanSnapshot` |
| `memory/internal/engrammigrate/adr_promote.go` | Nuevo (`MS1` registrado) — escáner `docs/sprints/**/adr-*.md` estado `implementado` (0 código) |
| `memory/internal/engrammigrate/migrate_test.go` | Nuevo (`MS1` registrado) — tests unitarios/sociables con fixture real (`relations` incluidas) |
| `memory/cmd/engram-migrate/main.go` | Nuevo (`MS2` registrado) — CLI standalone `convert` y `scrub-check` |
| `memory/cmd/engram-migrate/main_test.go` | Nuevo (`MS2` registrado) — tests CLI y E2E (`portable.Import` + `query.Service` + `domain.ParseRole`) |

---

## 7. Criterio de implementación completa

- [x] `MS1`: paquete `memory/internal/engrammigrate` y `migrate_test.go` verificados en verde (`go test ./...`, `go vet ./...`) — registrado en `## 3.1`.
- [x] `MS2`: CLI `memory/cmd/engram-migrate` y `main_test.go` (E2E `portable.Import` + proyecciones `query.Service` + rechazo `engineer`) verificados en verde sin tocar `skills-memory` ni `go.mod` — registrado en `## 3.2`.
- [x] Todas las suites del repositorio (`go test ./...`, `go vet ./...`, `test_install.sh`, `test_install_memory.sh`, `test_zpoller.sh`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `memory/internal/engrammigrate/{migrate.go,scrub.go,adr_promote.go,migrate_test.go}` | Código revisado; registrado en ADR (`MS1`) |
| MS2 | `memory/cmd/engram-migrate/{main.go,main_test.go}` | Código revisado; registrado en ADR (`MS2`) |

---

## 9. Features resueltos en este incremento

- **MS1** — núcleo `memory/internal/engrammigrate`: conversión determinista de `engram export` 0.2.0 (incluidas `relations`) a `Snapshot JSON v1` L2/L3 validado, cuarentena scrubbeada, relaciones `supersedes` con reporte de no soportadas/omitidas, motor scrub RE2 y promoción `needs_review → active` por ADRs `implementado` (0 escaneo de código), con 8 tests sociables.
- **MS2** — CLI `memory/cmd/engram-migrate`: `convert` (escritura atómica `0600`/dirs `0700`, `--dry-run` sin efectos, `--slug-map`/`--repo-root`, reporte/cuarentena) y `scrub-check` (`exit 0/3`, `--json` sin secretos), con 5 tests sociables y E2E contra `portable.Import`/`query.New(st)`/`domain.ParseRole`; `Sprint 020` completo.

---

## 10. Fuera del incremento actual

- Verificación en vivo de MCP/UI, cutover de clientes/instrucciones de agente y runbook multi-equipo PC ↔ portátil (`Sprint 021`).
- Embeddings locales opcionales (`PDR-019`, diferido hasta cumplir 3 semanas de uso real post-migración y 3 casos donde FTS5 falle).

---

## Historial

- **2026-12-16 — `Arquitecto`**: inicialización de `ADR-020` tras sellar `PDR-020` `v1` (`aprobado`, `I1`–`I2` y `M1`–`M6` integrados); estado `en implementación`.
- **2026-12-16 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (4 archivos nuevos, `memory/internal/engrammigrate/{migrate.go,scrub.go,adr_promote.go,migrate_test.go}`, +1983 líneas); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–10` e `Historial`. Evidencia reportada: focused 8/8 PASS, `go test -race ./...` 10/10, `go test ./...` 10/10, `go vet` OK, baseline `5d5b65f` verde, `test_install` 50/50, `test_install_memory` 83/83, `test_zpoller` 26/26, `test_remote_poller` 840/840, `test_triad_skills` 40/40, `test_validate_skills` 43/43, `validate_skills` 3 skills. `MS2` pendiente; sin sellar `implementado`.
- **2026-12-16 — `Revisor Técnico`**: registro de `MS2` tras `APROBADO para merge` en `git diff --cached` (2 archivos nuevos, `memory/cmd/engram-migrate/{main.go,main_test.go}`, +935 líneas); anexado `## 3.2`, `§6–10` actualizados y `Estado` sellado `implementado` (último mini-sprint; `§7` completo; cierre Sprint 020). Evidencia reportada: focused 5/5 PASS, `go test -race ./...` 11/11, `go test ./...` 11/11, `go vet` OK, baseline `86e1179` verde, `test_install` 50/50 (bwrap+script), `test_install_memory` 83/83, `test_zpoller` 26/26, `test_remote_poller` 840/840, `test_triad_skills` 40/40, `test_validate_skills` 43/43, `validate_skills` 3 skills; `worktree == index`, 0 untracked, protected files intactos.
