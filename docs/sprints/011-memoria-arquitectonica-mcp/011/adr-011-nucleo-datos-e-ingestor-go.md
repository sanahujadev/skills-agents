# ADR-011 — Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5)

| Campo | Valor |
|---|---|
| **ID** | ADR-011 |
| **Título** | Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5) |
| **Estado** | `en implementación — MS1–MS2 registrados; pendiente MS3–MS4` |
| **Fecha** | 2026-12-09 |
| **PDR de origen** | [`pdr-011-nucleo-datos-e-ingestor-go.md`](pdr-011-nucleo-datos-e-ingestor-go.md), aprobado tras auditoría `v0` e integración `v1` (`C1`–`C6`, `M1`–`M7`) |
| **Decisiones relacionadas** | [`../pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2`, `aprobado limpio`) |

---

## 1. Contexto

El PDR Funcional [`pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2`, `aprobado limpio`) establece un índice relacional tipado con procedencia en **3 capas** y **proyecciones estrictas por rol** dentro de un subpaquete aislado y *opt-in* `memory/` en `skills-agents`, sin contaminar `install.sh` (Bash puro/zero-deps) ni las 5 suites Bash del repositorio.

El PDR Técnico [`pdr-011-nucleo-datos-e-ingestor-go.md`](pdr-011-nucleo-datos-e-ingestor-go.md) (`v1`, `aprobado`) formaliza el primer sprint (`011`): módulo Go `1.24` sin CGO (`modernc.org/sqlite` con FTS5), esquema de 3 capas con migraciones embebidas, enforcement de rol en dominio, ingestor incremental de Capa 1 con detección de drift por ancestría y CLI **`skills-memory`** en **4 mini-sprints (`MS1`–`MS4`)**.

---

## 2. Decisión

Se construye el subpaquete aislado `memory/` (`module github.com/sanahujadev/skills-agents/memory`, `CGO_ENABLED=0`) bajo 4 invariantes duros:

1. **Esquema SQLite tipado de 3 capas + FTS5 (`M1`, `M2`, `C6`):** tablas `repos`, `nodes` (`CHECK` por capa/tipo, `repo_slug ON DELETE RESTRICT`), `edges` (`CHECK` `relation ↔ layer`), `nodes_fts` sincronizada por triggers, modo `WAL` + `foreign_keys = ON`. `repo remove` es no destructivo por defecto (elimina solo Capa 1 y preserva Capas 2–3 con `repo_slug = NULL` + `needs_review`, salvo `--purge-soft`).
2. **Enforcement de rol en dominio sin default privilegiado (`I1`, `C5`, `C6`, `M6`):** `--role`/`SKILLS_MEMORY_ROLE` obligatorio en todo comando de lectura/escritura (`architect` solo L3, `reviewer` lee L1–L3 y escribe/re-verifica L2, `human` cura L2–L3 sin mutar L1, `engineer` y desconocidos → `ErrForbiddenRole`).
3. **Ingestor determinista incremental + drift por ancestría (`C1`–`C4`, `M5`):** `last_ingested_sha` avanza al último commit procesado (`C1`), rebase/force-push dispara re-ingesta completa (`C2`), drift evaluado por `git merge-base --is-ancestor` (`C3`), y renames/deletes vía `--first-parent -m --name-status -M` (`C4`/`M5`).
4. **Aislamiento total del monorepo (`M3`):** `memory/` no es una skill, queda fuera de `install.sh`, `validate_skills.sh` y los `bash -n`, manteniendo las 5 suites Bash 100% en verde.

---

> `@Arquitecto` inicializa este ADR (`§1, §2, §4, §5` y tablas base) al aprobarse el PDR técnico. `@Revisor Técnico` anexa `## 3.1`..`## 3.4` al emitir `APROBADO para merge`, actualiza `Estado`, `§6–10` e `Historial`, y sella `implementado` al aprobar `MS4`.

<!-- Los registros incrementales ## 3.1 .. ## 3.4 serán anexados por @Revisor Técnico tras cada APROBADO para merge. -->

### 3.1. MS1 — Scaffolding `memory/`, `internal/domain` e `internal/store` SQLite FTS5 (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS1 (`7` archivos, todos bajo `memory/`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.1.1 Construido:**

- `memory/go.mod`/`go.sum`: módulo Go `1.24.0` + `toolchain go1.24.10`, `modernc.org/sqlite v1.34.5` (pin), `CGO_ENABLED=0`.
- `memory/internal/domain`: `Role` (+`RoleIngestor` interno, no parseable), `ParseRole` (rechaza vacío/`engineer`/desconocido), `Layer`, `NodeKind`+`LayerForKind`, `EdgeRelation`+`ValidateEdgeLayer`/`ValidateEdgeEndpoints` (`supersedes` same-layer), matriz `CanRead/CanWrite/CanTransition/CanDelete` (`human` no L1, ingestor solo L1, `M6`), `ValidateNode` (kind↔layer, `body` L1 ≤240 `M2`) y `NormalizeRepoSlug`.
- `memory/internal/store/migrations/001_init.sql`: `repos`, `nodes` (`CHECK` `kind↔layer`, `repo_slug ... ON DELETE RESTRICT` `C6`, `source` no vacío, `status` CHECK), `edges` (`CHECK` `relation↔layer` `M1`), índices y `nodes_fts` external-content + triggers `ai/ad/au`.
- `memory/internal/store/store.go`: `Open` (WAL + `foreign_keys` + `busy_timeout`, conn única), migraciones `//go:embed` idempotentes (`schema_migrations`), CRUD, `RemoveRepo` no destructivo (`A2`/`C6`: retiene `file` L1 detachados para preservar `applies_to`; solo `active→needs_review`), `UpsertNode`/`UpsertEdge` estructurales + variantes `*As` con matriz de rol (`A1`), `SearchFTS` con `sanitizeFTSQuery` (`M2`).
- Tests `domain_test.go`/`store_test.go`: migración idempotente + FTS5 + proyección por capas, `CHECK`s SQLite, `RemoveRepo` soft/purge (con `applies_to` preservado y `superseded` intacto), `verified_commit` (`M4`), matriz de roles (`A1`), `supersedes` cross-layer (`M3`) y sanitización FTS.

**3.1.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `CGO_ENABLED=0 go test ./...` OK (domain + store), `go vet ./...` OK; 5 suites Bash verdes (`840`/`43`/`39`/`38`/`3`); `worktree == index`; `0` untracked; `0` cambios fuera de `memory/`.
- Verificación: `A1` (store estructural vs rol en `*As`; ingestor escribe L1, human/reviewer/architect no donde corresponde), `A2` (`applies_to` y nodos `file` preservados; `superseded` no se pisa), `M1` (`CHECK` relation↔layer), `M2` (`body` L1 + sanitización FTS), `M3` (endpoints), `M4` (`verified_commit`), `C5`/`C6`/`M6`.
- Observaciones no bloqueantes: falta test de sync FTS5 en **update/upsert** (advisory); `repo add/remove` como operación trusted de L1 (documentar); split de migraciones por línea en blanco (endurecer); `last_ingested_sha` en re-add; `needs_review→superseded` no permitido.

**Estado tras MS1:** scaffolding Go, dominio de roles y store SQLite FTS5 certificados; pendientes `MS2`–`MS4`. `ADR-011` permanece `en implementación`.

### 3.2. MS2 — Ingestor determinista de Capa 1 y detector de drift (`internal/ingest`) (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS2 (`6` archivos, todos bajo `memory/`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.2.1 Construido:**

- `memory/internal/ingest`: `git.go` (`runGit`; `isGitRepo`/`headSHA` = repo-vs-vacío `A3`; `revList --reverse --first-parent`; `commitMeta` NUL `%s%x00%b`; `nameStatusFor --first-parent -m --name-status -M -z`; `lsTreeHEAD`/`showHEAD` = docs desde HEAD `A2`); `ingest.go` (`IngestRepo`/`IngestAll`; `C1` slice del rev-list con cursor al último procesado e `Incomplete`; `C2` rebase → `DeleteLayer1CommitsForRepo` + re-ingesta preservando L2/L3; `C3` `isCommitAfter` por ancestría; `C4`/`M5` renames/deletes con anclas `file`; trailers `Implements:` → `implements`; `markDrift`); `docs.go` (parser de ADR/PDR **numerados** desde HEAD `A1`/`A2`, `Superado por` → `supersedes` + `needs_review` `I3`).
- `memory/internal/store`: `AddRepo` preserva `last_ingested_sha` si vacío; helpers `UpdateRepoLastIngestedSHA`, `ListLayer2NodesApplyingTo`, `DeleteLayer1CommitsForRepo`.
- Tests: `TestFTS5SyncOnUpdate` + `TestAddRepoPreservesLastIngestedSHA` (advisory MS1); `ingest_test.go` (11) sobre Git real en `t.TempDir()` (`C1` sin gaps 2→2→1, `C2` rebase conserva L2, `C3`/`TestIsCommitAfter`, `C4` rename/delete, `I3` ADR superado, `A1`–`A4`, `M2`/`M3`).

**3.2.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `CGO_ENABLED=0 go test ./...` (domain/store/ingest) + `go vet` OK; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked; `0` cambios fuera de `memory/`.
- Verificación: `A1` (solo PDR numerados; exclusión documentada + test), `A2` (docs desde HEAD), `A3` (repo vacío ≠ no-repo), `A4` (two-phase + parseo NUL; rename `-z` Old→New validado con `git mv` real), `C1`–`C4`, `I3`, `M4`/`M5`; advisory MS1 cerrado.
- Observaciones no bloqueantes: el rename añade `applies_to` al path nuevo pero conserva el viejo (migración no pura); placeholder superador con `source="git:"`; `FilesTouched` cuenta entries; atomicidad eventual-consistente y coste `merge-base` por hecho×commit aceptados.

**Estado tras MS2:** ingestor determinista y drift por ancestría certificados; pendientes `MS3`–`MS4`. `ADR-011` permanece `en implementación`.

---

## 4. Motivo y alternativas descartadas

- **`mattn/go-sqlite3` (CGO):** descartado (`M2`) para obtener binario estático puro `CGO_ENABLED=0` con `modernc.org/sqlite` + FTS5.
- **Ingesta implícita dentro de `impact`/`context-pack`:** descartada para mantener lecturas puras, rápidas y predecibles.
- **Default `--role human` en CLI:** descartado (`C5`) para evitar escalada accidental de privilegios antes del transporte MCP (`Sprint 012`).
- **`ON DELETE CASCADE` sobre hechos blandos en `repo remove`:** descartado (`C6`) para impedir pérdida irreversible de conocimiento de Capas 2–3.

---

## 5. Consecuencias

**Positivas:**
- Núcleo Go estático, testeable y desacoplado, listo para envolverse en MCP stdio en `Sprint 012`.
- Cero impacto en `install.sh` y en los `840` tests del poller y `T7`/`#36`.

**Restricciones y riesgos:**
- Segundo toolchain opcional (Go `1.24+`) exclusivamente para `memory/`.
- Binario estático de ~15–20 MB por `modernc.org/sqlite` (`M7`, trade-off aceptado para evitar CGO).

---

## 6. Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/` | Implementado (`MS1`–`MS2`; pendiente `MS3`–`MS4`) — `go.mod`, `internal/domain`, `internal/store`, `internal/ingest`; pendientes `internal/query`, `cmd/skills-memory`, `memory/README.md` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: scaffolding `memory/`, `modernc.org/sqlite` + FTS5 verificados (`CGO_ENABLED=0`), `internal/domain` (matriz de roles `C5`/`C6`/`M6`) e `internal/store` (`001_init.sql`, CRUD, `repo remove` no destructivo `C6`, FTS5) en verde.
- [x] `MS2`: `internal/ingest` (incremental `C1`, rebase `C2`, drift por ancestría `C3`, renames/deletes `--name-status -M` `C4`, parser `docs/sprints/`) verificado en verde.
- [ ] `MS3`: `internal/query` (`recall`, `impact`, `context-pack`, `roadmap` con proyecciones por rol) y CLI `cmd/skills-memory` verificados en verde.
- [ ] `MS4`: validación real sobre `skills-agents` con DB temporal (`M4`), `memory/README.md`, y `0` regresiones en las 5 suites Bash.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Scaffolding `memory/`, `internal/domain` (roles/capas) e `internal/store` (SQLite FTS5 + `repos`) + tests Go | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | `internal/ingest` (Git incremental + `docs/sprints/` + drift por ancestría `C1`–`C4`) + tests sociables | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2` |
| MS3 | `internal/query` (proyecciones por rol) + CLI `cmd/skills-memory` + tests E2E | Pendiente de implementación y registro |
| MS4 | Validación real sobre `skills-agents` (DB temporal) + `memory/README.md` + cierre | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de certificación incremental por `@Revisor Técnico` en `MS3`–`MS4`.)*

**MS1 (registrado):**

- `memory/`: módulo Go `1.24` aislado (`CGO_ENABLED=0`, `modernc.org/sqlite v1.34.5` FTS5); `internal/domain` (roles + `RoleIngestor` interno, matriz `C5`/`C6`/`M6`, `ValidateEdgeLayer`/`Endpoints` `M1`/`M3`, `NormalizeRepoSlug`); `internal/store` (WAL/FK, migraciones `//go:embed` idempotentes, esquema 3 capas con `CHECK`s + `RESTRICT`, `RemoveRepo` no destructivo `A2`/`C6`, `*As` por rol `A1`, `SearchFTS` sanitizado `M2`); tests Go verdes (`CGO_ENABLED=0`).

**MS2 (registrado):**

- `memory/internal/ingest`: ingestor determinista de Capa 1 (`C1` truncado→último procesado, `C2` rebase→re-ingesta preservando L2/L3, `C3` drift por ancestría `merge-base`, `C4`/`M5` renames/deletes con anclas `file`, trailers `Implements:`) y parser `docs/sprints/` numerados desde HEAD (`A1`/`A2`, `Superado por`→`supersedes`+`needs_review` `I3`); `A3` repo-vacío vs no-repo, `A4` two-phase; helpers de `store`; `11` tests sociables sobre Git real + advisory MS1 cerrado.

---

## 10. Fuera del incremento actual

- Servidor MCP stdio y configuración en clientes (`Sprint 012`).
- Integración con `arquitecto-sprint` y `arquitecto-revisor` (`Sprint 013`).
- Embeddings locales opcionales (`Sprint 014`).

---

## Historial

- **2026-12-09 — `Arquitecto`**: inicialización de `ADR-011` tras aprobar `PDR-011` `v1` (con `C1`–`C6` y `M1`–`M7` integrados) y sellar `pdr-memoria-arquitectonica-mcp.md` `v2` (`aprobado limpio`); estado `en implementación`.
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.1` de **MS1** tras `APROBADO para merge` del `git diff --cached` (`7` archivos, todos bajo `memory/`; `CGO_ENABLED=0 go test ./...` + `go vet` OK; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked). Verificados `A1` (store estructural vs matriz de rol en `*As`; ingestor escribe L1), `A2` (`RemoveRepo` preserva `applies_to`, no pisa `superseded`), `M1`–`M4` y `C5`/`C6`/`M6`. Advisory no bloqueante: test de sync FTS5 en update/upsert; menores (`repo add/remove` trusted L1, split de migraciones, `last_ingested_sha` en re-add). `ADR-011` permanece `en implementación` (pendientes MS2–MS4).
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.2` de **MS2** tras `APROBADO para merge` del `git diff --cached` (`6` archivos, todos bajo `memory/`; `CGO_ENABLED=0 go test ./...` + `go vet` OK; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked). Verificados `A1` (solo PDR numerados, exclusión documentada), `A2` (docs desde HEAD), `A3` (repo-vacío vs no-repo), `A4` (two-phase + `-z` rename validado con `git mv` real), `C1`–`C4`, `I3`, `M4`/`M5`; advisory MS1 cerrado (`TestFTS5SyncOnUpdate`, `AddRepo` preserva cursor). Observaciones no bloqueantes: rename conserva `applies_to` viejo; placeholder superador con `source="git:"`; `FilesTouched` cuenta entries; atomicidad eventual-consistente y coste `merge-base` aceptados. `ADR-011` permanece `en implementación` (pendientes MS3–MS4).
