# ADR-014 — Portabilidad JSON de `skills-memory` (`export` / `import` sin colisiones)

| Campo | Valor |
|---|---|
| **ID** | ADR-014 |
| **Título** | Portabilidad JSON de `skills-memory` (`export` / `import` sin colisiones) |
| **Estado** | `implementado` |
| **Fecha** | 2026-12-10 |
| **PDR de origen** | [`pdr-014-portabilidad-json-export-import.md`](pdr-014-portabilidad-json-export-import.md), aprobado tras revisión `v2` |
| **Decisiones relacionadas** | [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.1`, `aprobado limpio`); [`../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion-humana.md`](../../011-memoria-arquitectonica-mcp/012/adr-012-servidor-mcp-stdio-y-curacion-humana.md) (`C5`, `C6`), sin cambios |

---

## 1. Contexto

El PDR Funcional [`pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.1`, `aprobado limpio`) inicia la evolución operativa de `memory/` (`skills-memory`) en tres sprints cortos (`014`–`016`). El Sprint `014` resuelve la portabilidad segura e idempotente portátil ↔ PC mediante snapshots JSON versionados, respetando todas las fronteras de `ADR-011` y `ADR-012` (`C5` rol obligatorio + `exit 2`, `C6` Capa 1 exclusiva del ingestor, preservación de `repos.root_path`/`last_ingested_sha` locales, omisión de `edges.id` y consistencia FTS5).

---

## 2. Decisión

Se incorpora el paquete `memory/internal/portable` y los subcomandos `export` e `import` en `memory/cmd/skills-memory/main.go` operando sobre el esquema SQLite existente (`001_init.sql`, sin migraciones nuevas):

- **MS1:** paquete `memory/internal/portable` (`Snapshot` JSON v1, `ValidateSnapshot` con bicondicional `layer == 1 <=> ref_only`, `Export` en transacción `ReadOnly` con cierre referencial L1 `ref_only: true` y L3 cross-repo en `--repo` + escritura atómica en el mismo directorio destino, `Import` transaccional `BEGIN IMMEDIATE` con `newest|skip|overwrite` condicional en nodos y aristas, `--dry-run`, preservación de `root_path` y contadores exactos) + suite sociable `portable_test.go`.
- **MS2:** subcomandos CLI `export` e `import` en `memory/cmd/skills-memory/main.go` (`--role` obligatorio sin default + `exit 2`, `--layers` restringido a `{2,3}`, `--json` y `parseArgs` global, guía `repo add` para `unlinked_repos`) + tests CLI + actualización de `memory/README.md`.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.X` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar el último mini-sprint.

## 3.1 Registro incremental: Mini-Sprint 1

### 3.1.1 Detalles técnicos y contratos implementados en MS1
- Nuevo accesor `memory/internal/store/accessor.go` con `func (s *Store) DB() *sql.DB` (C1, opción A): permite que `portable` (y `MS2`) operen sobre el `*sql.DB` sin exponer migraciones ni acoplar métodos ad-hoc del store.
- Nuevo paquete `memory/internal/portable`: `Snapshot` JSON v1; `ValidateExportLayers` (solo subconjuntos no vacíos de `{2,3}`); `ValidateSnapshot` con bicondicional `ref_only == (layer == 1)`, unicidad de repos/nodos/aristas, `domain.LayerForKind`/`ValidateEdgeLayer` y timestamps RFC3339.
- `Export` en transacción `ReadOnly` con cierre referencial (L1 `ref_only: true` con payload completo; L2/L3 y contratos cross-repo `ref_only: false`), orden determinista, repos de nodos `ref_only` incluidos y `filters.layers` que refleja lo pedido (no el closure).
- `WriteSnapshotFile` atómico (`os.CreateTemp` en el mismo directorio + `crypto/rand` 4hex, `0600`, `Sync`, `Rename`); `ReadSnapshotFile` estricto (`DisallowUnknownFields` + rechazo de tokens finales).
- `Import` transaccional `BEGIN IMMEDIATE` sobre `db.Conn` dedicada (todas las queries por la conexión, M7), `newest|skip|overwrite` condicional en nodos y aristas, prohibición de mutar `layer`, única escritura L1 = `INSERT` de `ref_only` inexistente, preservación de `root_path`/`last_ingested_sha`, contadores exactos y `unlinked_repos`.

### 3.1.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS1): `go test ./...` 7/7, `go vet ./...` sin hallazgos, `CGO_ENABLED=1 go test -race ./internal/portable/...` OK, paquete `portable` 15 tests + 24 subtests PASS.
- Suites del repositorio: `test_install.sh` 38/38 (obtenido exponiendo `script` de `util-linux-script` vía overlay de bwrap; host intacto, sin cambios en `install.sh`/`tests/`), `test_validate_skills.sh` 43/43, `test_triad_skills.sh` 40/40, `test_remote_poller.sh` 840/840, `test_install_memory.sh` 31/31. Sin regresiones.
- Tests sociables `GIVEN/WHEN/THEN/WHY` sobre SQLite real (`store.Open`+`st.DB()` en `t.TempDir()`): closure/`ref_only`, filtro `--repo` cross-repo, políticas de conflicto, no-update de L1, rechazo de cambio de `layer`, `--dry-run` con rollback, idempotencia+FTS5, escritura atómica, lectura estricta y lock real de `BEGIN IMMEDIATE` con segunda conexión.
- Deuda no bloqueante aceptada: chunk de `IN (...)` en `Export` para grafos grandes; `ErrInvalidEdge` en timestamps de aristas; corrección `v1→v2` de la fila MS1 del PDR en el commit de certificación.

---

## 3.2 Registro incremental: Mini-Sprint 2

### 3.2.1 Detalles técnicos y contratos implementados en MS2
- Subcomandos `export` e `import` cableados en `memory/cmd/skills-memory/main.go` sobre `memory/internal/portable` y el `*store.Store` recibido de `dispatch` (`st.DB()`; sin `store.Open`/`Close` propios, I1).
- `--role` obligatorio sin default; conjunto por subcomando (`export`: `human|reviewer`, `import`: `human`) validado en `run` **antes** de `store.Open` (`exit 2`, sin crear ni tocar la DB, I2), con chequeo defensivo en cada `cmd*`.
- Flags globales vía `parseArgs` (`--layers`, `--out`, `--on-conflict`, `--in` como value-flags y `--dry-run` bool); `ErrInvalidLayers`/`ErrInvalidConflictPolicy` mapeadas a `exit 2` en `exitCode`.
- `export`: default `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/exports`; `--json` (solo JSON) o resumen legible; exige DB existente (`exit 1`, sin crearla, M3); posicionales rechazados.
- `import`: `<snapshot.json>` o `--in` (exclusivos, exactamente uno); `--on-conflict newest|skip|overwrite`; `--dry-run`; `--json` o resumen con guía `repo add`/`ingest` para `unlinked_repos` (M4); snapshot inválido/archivo ausente → `exit 1`.
- `--help` y `memory/README.md` documentan roles, flags, formato JSON v1, XDG y `unlinked_repos`.

### 3.2.2 Cobertura revisada en código
- Evidencia determinista (2026-12-10, MS2): `go test -v ./cmd/skills-memory/...` 7 tests PASS (2 previos + 5 nuevos), `go test ./...` 7/7, `go vet` sin hallazgos, `CGO_ENABLED=1 go test -race ./cmd/skills-memory/... ./internal/portable/...` OK.
- Suites del repositorio 6/6 verdes: `validate_skills.sh` 3 skills, `test_validate_skills.sh` 43/43, `test_triad_skills.sh` 40/40, `test_install.sh` 38/38 (vía overlay de `script`), `test_remote_poller.sh` 840/840, `test_install_memory.sh` 31/31. Sin regresiones.
- Tests CLI sociables `GIVEN/WHEN/THEN/WHY` (sin mocks de SQLite/`portable`): guards de rol/capas sin tocar DB, export sobre DB inexistente, export XDG+`--json`+`--layers`+texto, import end-to-end (`--dry-run`, real, idempotente, guía `unlinked_repos`), guards de uso y `--help`.
- `MS2` es el último mini-sprint de `Sprint 014`: `§7` completo al cerrar; `ADR-014` sellado `implementado`.

---

## 4. Motivo y alternativas descartadas

- **Dump `.sql` crudo de SQLite:** descartado por mezclar DDL, tablas internas FTS5, `edges.id` autoincremental y `root_path` locales.
- **Default `--role human` en `export`/`import`:** descartado (`C1`) por contradecir `ADR-012 C5` y relajar el gate de escritura en `import`.
- **Permitir `--layers 1` o `ref_only: false` en Capa 1:** descartado (`R1`) para preservar la frontera `C6`/`M6` (Capa 1 escrita exclusivamente por el ingestor).
- **`overwrite` incondicional en nodos:** descartado (`R2`) en favor de `overwrite` condicional para mantener contadores idempotentes (`inserted=0, updated=0`) en re-importaciones.

---

## 5. Consecuencias

**Positivas:**
- Portabilidad limpia portátil ↔ PC en 1 comando, 100% idempotente (en estado y contadores en las 3 políticas), con `--dry-run`, `--json` y cero riesgo sobre `root_path` o FTS5.
- Cero dependencias externas nuevas y cero impacto sobre `install.sh`, `skills/` y `remote/`.

**Restricciones y riesgos:**
- Los repositorios nuevos importados quedan con `root_path=""` hasta vincularse localmente con `skills-memory --role human repo add <ruta> --slug <slug>` + `ingest`.
- `DisallowUnknownFields()` + `schema_version: 1` implica que cualquier campo futuro nuevo exige incrementar `schema_version`.

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/store/accessor.go` | Nuevo (`MS1` registrado) — `func (s *Store) DB() *sql.DB` (C1) |
| `memory/internal/portable/portable.go` | Nuevo (`MS1` registrado) — esquema JSON v1, validación, `Export` e `Import` |
| `memory/internal/portable/portable_test.go` | Nuevo (`MS1` registrado) — suite sociable `GIVEN/WHEN/THEN/WHY` |
| `memory/cmd/skills-memory/main.go` | Modificado (`MS2` registrado) — subcomandos `export`/`import`, guards de rol previos a `store.Open`, `--json` |
| `memory/cmd/skills-memory/main_test.go` | Modificado (`MS2` registrado) — 5 tests CLI sociables + rechazo `exit 2` |
| `memory/README.md` | Modificado (`MS2` registrado) — sección Portability (`export`/`import`) |

---

## 7. Criterio de implementación completa

- [x] `MS1`: `memory/internal/portable` y suite sociable `portable_test.go` verificados en verde (`go test ./...`) — registrado en `## 3.1`.
- [x] `MS2`: subcomandos CLI `export`/`import`, `main_test.go` y `memory/README.md` verificados en verde (`go test ./...`) — registrado en `## 3.2`.
- [x] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `memory/scripts/test_install_memory.sh`) permanecen en verde sin regresiones (`MS1`+`MS2`; `test_install.sh` 38/38 vía overlay de `script`).

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Paquete `memory/internal/portable` (`Snapshot` v1, `ValidateSnapshot`, `Export`, `Import`) + tests sociables | Código revisado; registrado en ADR (`MS1`) |
| MS2 | Subcomandos CLI `export` e `import` (`--role` obligatorio `exit 2`, `--json`) + tests CLI + `memory/README.md` | Código revisado; registrado en ADR (`MS2`) |

---

## 9. Features resueltos en este incremento

`Sprint 014` entrega la portabilidad completa portátil ↔ PC de `skills-memory`: el paquete `memory/internal/portable` (`Snapshot` JSON v1, `ValidateSnapshot` con bicondicional `ref_only`, `Export` determinista en `ReadOnly` con cierre referencial y escritura atómica, `Import` transaccional `BEGIN IMMEDIATE` con `newest|skip|overwrite` condicional y `--dry-run`) más los subcomandos CLI `export`/`import` con `--role` obligatorio (`exit 2`), `--json`, `--on-conflict`, `--layers` acotado a `{2,3}`, default XDG y guía de `unlinked_repos`; todo sin tocar `install.sh`, `skills/`, `remote/` ni migraciones, y con FTS5 consistente.

---

## 10. Fuera del incremento actual

- Dashboard web local `ui` en `127.0.0.1` (`Sprint 015`).
- Integración `--with-memory` en `install.sh`, DX de Go (`RN-1`), conexión MCP asistida (`RF-08`) y alias `zmem` (`Sprint 016`).
- Embeddings / búsqueda vectorial (`Sprint 017` opcional).

---

## Historial

- **2026-12-10 — `Arquitecto`**: inicialización de `ADR-014` tras sellar `PDR-014` `v2` (`aprobado`); estado `en implementación`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS1` tras `APROBADO para merge` en `git diff --cached` (`accessor.go`, `portable.go`, `portable_test.go`); anexado `## 3.1`, actualizados `Estado` (`en implementación — borrador incremental; MS1 registrado`), `§6–9` e `Historial`. Evidencia: `go test ./...` 7/7, `go vet` OK, `-race` OK, 15 tests/24 subtests; suites repo verdes (`test_install.sh` 38/38 vía overlay de `script`). `MS2` (CLI) queda pendiente; sin sellar `implementado`.
- **2026-12-10 — `Revisor Técnico`**: registro de `MS2` tras `APROBADO para merge` en `git diff --cached` (`main.go`, `main_test.go`, `README.md`); anexado `## 3.2`, `§6–9` e `Historial` actualizados y `Estado` sellado `implementado` (último mini-sprint de `Sprint 014`, `§7` completo). Evidencia: 7 tests CLI PASS (2 previos + 5 nuevos), `go test ./...` 7/7, `go vet` OK, `-race` OK; suites repo 6/6 verdes (`test_install.sh` 38/38 vía overlay de `script`). I1/I2/M1–M4/M6 integrados; deuda menor: `IN (...)` chunk en `Export` y typo `v1→v2` de la fila MS1 del PDR (a cargo del `@Arquitecto`).
