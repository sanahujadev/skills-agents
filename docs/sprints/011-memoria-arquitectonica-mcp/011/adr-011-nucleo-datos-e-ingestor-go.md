# ADR-011 — Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5)

| Campo | Valor |
|---|---|
| **ID** | ADR-011 |
| **Título** | Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5) |
| **Estado** | `implementado` |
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

### 3.3. MS3 — Servicios de consulta por rol (`internal/query`) y CLI `cmd/skills-memory` (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS3 (`7` archivos, todos bajo `memory/`). Evidencia determinista del reporte de `@Ingeniero`, validada estáticamente (sin ejecutar builds ni suites).

**3.3.1 Construido:**

- `memory/internal/query`: `Service` (`Recall`, `Impact`, `ContextPack`, `Roadmap`) con validación de rol y proyecciones estrictas: `architect` → solo Capa 3 (sin `Target` ni `layer1`/`layer2` con datos para targets L1/L2 `M2`; `ContextPack` sin invariantes/gotchas); `reviewer`/`human` → Capas 1–3 + bloque **“Invariantes de Capa 2”** con `[needs_review]` (`I2`); resolución de target (`id`/`file:<repo>:<path>`/`repo:<slug>`) y orden determinista.
- `memory/cmd/skills-memory`: CLI completa (`repo add|list|remove`, `ingest`, `remember`, `link`, `status`, `recall`, `impact`, `context-pack`, `roadmap`); `--db`/`--role`/`--json` aceptados **antes o después** del subcomando (`A3`); `--role` obligatorio salvo `ingest` (`C5`, sin default `human`); `edgeLayerFor` deriva capa de endpoints para `supersedes` (`A2`); `remember` genera `kind-<hex>` (`crypto/rand`) y rechaza Capa 1 (`M3`); `repo add/remove` gateados por `human` (operación trusted L1, `M5`/`C6`); exit `2` (uso/rol) / `1` (operativo/not-found) (`M4`).
- `memory/internal/store`: `UpdateNodeStatusAs(ctx, role, id, to, verifiedCommit)` **reemplaza** la firma MS1 (resuelve el nodo y aplica `CanTransitionStatus`; Capa 1 inmutable por roles de usuario, `A1`); `ListNodesByFilter`, `ListEdgesByTarget`, `ListEdgesBySource`.
- `memory/internal/ingest`: `IsGitRepo`/`RepoRemoteURL` exportados para el CLI.
- Tests: `query_test.go` (proyecciones architect/reviewer, `needs_review`), `store_test.go` (`UpdateNodeStatusAs`), `main_test.go` (E2E del binario compilado `CGO_ENABLED=0`).

**3.3.2 Cobertura y evidencia (auditada estáticamente):**

- Reporte: `CGO_ENABLED=0 go test ./...` (cmd/domain/ingest/query/store) + `go vet` OK; build estático `9.8 MB` (`M7`); 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked; `0` cambios fuera de `memory/`.
- Verificación: `A1` (firma reemplazada sin colisión), `A2` (`supersedes`/endpoints), `A3` (flags en cualquier posición), `C5`, `I2`, `I5`, `C6`/`M6`, `M1`–`M5`; proyección `architect` sin fuga L1/L2 (`M2`).
- Observaciones no bloqueantes: `remember --applies-to` solo aplica a Capa 2 (para L3 usar `link`); `relatedDocs` sobre-incluye ADRs del repo; `layer1`/`layer2` vacíos en el JSON de `architect` (cosmético); `layer3Context` global para targets cross-repo (solo L3).

**Estado tras MS3:** servicios de consulta y CLI certificados; pendiente `MS4`. `ADR-011` permanece `en implementación`.

### 3.4. MS4 — `memory/README.md` + validación real sobre `skills-agents` y cierre (2026-12-09)

> Certificado por `@Revisor Técnico` tras `APROBADO para merge` sobre el `git diff --cached` de MS4 (`1` archivo: `memory/README.md`) + evidencia de la validación real. **Sellado final de `ADR-011`.**

**3.4.1 Construido:**

- `memory/README.md` (inglés profesional, único archivo versionado): frontera de ownership (opt-in, no-skill, fuera de `install.sh`/5 suites/`T7`/`#36`/poller), modelo de 3 capas + matriz de roles (`--role` obligatorio, `engineer` rechazado), build `CGO_ENABLED=0`, DB/flags (`--db`/`SKILLS_MEMORY_DB`, `--role`/`SKILLS_MEMORY_ROLE`, `--json`, flags antes/después del subcomando), ejemplos de todos los subcomandos (`remember --applies-to` solo L2, L3 vía `link`, `repo remove` no destructivo), exit codes y roadmap (`Sprint 012` MCP / `Sprint 013` skills).

**3.4.2 Validación real (auditada):**

- `skills-agents` con DB temporal `/tmp/skills-memory-ms4.db` (`M4`): `repo add "$(pwd)"` (slug `sanahujadev/skills-agents`, ruta absoluta `M1`); `ingest --max-commits 1000` → `51` commits, `223` files, `22` docs, `Incomplete=false`, `HeadSHA=6c88bf1…`; re-ingesta `CommitsProcessed=0` (`M2`); nodo `file:${SLUG}:remote/poller.sh` existe antes de `remember` (`A2`).
- Escritura por rol: `reviewer` invariant con `--applies-to` (L2) y `architect` contract (L3) → `exit 0`; guardrails `engineer recall`, `reviewer` en L3, sin `--role`, `human status` sobre L1 → los cuatro `exit 2`.
- Proyecciones reales: `reviewer impact/context-pack remote/poller.sh` → `9` commits + `10` docs + “Invariantes de Capa 2” (`I2`); `architect impact/context-pack` → `target=null`, L1/L2 vacíos, L3-only con `0` fugas (`M2`); `recall GH_TOKEN` halla el invariante; `architect roadmap` `exit 0`.
- DB real `~/.local/share/skills-agents-memory/memory.db` ausente antes/después (`M3`); `/tmp/skills-memory*` eliminados; `README.md` raíz/`T7`/`#36` intactos (`M4`).
- No regresión: `CGO_ENABLED=0 go test ./...` + `go vet`; 5 suites Bash (`3`/`43/43`/`39/39`/`38/38`/`840/840`) desde raíz y `/tmp`.

**Estado tras MS4:** subpaquete `memory/`, ingestor, query/CLI y documentación certificados; validación real completa sobre `skills-agents`; **`ADR-011` sellado `implementado`**.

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
| `memory/` | Implementado (`MS1`–`MS4`) — `go.mod`, `internal/domain`, `internal/store`, `internal/ingest`, `internal/query`, `cmd/skills-memory`, `README.md` |

---

## 7. Criterio de implementación completa

- [x] `MS1`: scaffolding `memory/`, `modernc.org/sqlite` + FTS5 verificados (`CGO_ENABLED=0`), `internal/domain` (matriz de roles `C5`/`C6`/`M6`) e `internal/store` (`001_init.sql`, CRUD, `repo remove` no destructivo `C6`, FTS5) en verde.
- [x] `MS2`: `internal/ingest` (incremental `C1`, rebase `C2`, drift por ancestría `C3`, renames/deletes `--name-status -M` `C4`, parser `docs/sprints/`) verificado en verde.
- [x] `MS3`: `internal/query` (`recall`, `impact`, `context-pack`, `roadmap` con proyecciones por rol) y CLI `cmd/skills-memory` verificados en verde.
- [x] `MS4`: validación real sobre `skills-agents` con DB temporal (`M4`), `memory/README.md`, y `0` regresiones en las 5 suites Bash.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Scaffolding `memory/`, `internal/domain` (roles/capas) e `internal/store` (SQLite FTS5 + `repos`) + tests Go | Implementado; auditado `APROBADO para merge`; registrado en `## 3.1` |
| MS2 | `internal/ingest` (Git incremental + `docs/sprints/` + drift por ancestría `C1`–`C4`) + tests sociables | Implementado; auditado `APROBADO para merge`; registrado en `## 3.2` |
| MS3 | `internal/query` (proyecciones por rol) + CLI `cmd/skills-memory` + tests E2E | Implementado; auditado `APROBADO para merge`; registrado en `## 3.3` |
| MS4 | Validación real sobre `skills-agents` (DB temporal) + `memory/README.md` + cierre | Implementado; auditado `APROBADO para merge`; registrado en `## 3.4`; `ADR-011` sellado `implementado` |

---

## 9. Features resueltos en este incremento

*(Todos los mini-sprints (`MS1`–`MS4`) certificados por `@Revisor Técnico`.)*

**MS1 (registrado):**

- `memory/`: módulo Go `1.24` aislado (`CGO_ENABLED=0`, `modernc.org/sqlite v1.34.5` FTS5); `internal/domain` (roles + `RoleIngestor` interno, matriz `C5`/`C6`/`M6`, `ValidateEdgeLayer`/`Endpoints` `M1`/`M3`, `NormalizeRepoSlug`); `internal/store` (WAL/FK, migraciones `//go:embed` idempotentes, esquema 3 capas con `CHECK`s + `RESTRICT`, `RemoveRepo` no destructivo `A2`/`C6`, `*As` por rol `A1`, `SearchFTS` sanitizado `M2`); tests Go verdes (`CGO_ENABLED=0`).

**MS2 (registrado):**

- `memory/internal/ingest`: ingestor determinista de Capa 1 (`C1` truncado→último procesado, `C2` rebase→re-ingesta preservando L2/L3, `C3` drift por ancestría `merge-base`, `C4`/`M5` renames/deletes con anclas `file`, trailers `Implements:`) y parser `docs/sprints/` numerados desde HEAD (`A1`/`A2`, `Superado por`→`supersedes`+`needs_review` `I3`); `A3` repo-vacío vs no-repo, `A4` two-phase; helpers de `store`; `11` tests sociables sobre Git real + advisory MS1 cerrado.

**MS3 (registrado):**

- `memory/internal/query`: `Recall`/`Impact`/`ContextPack`/`Roadmap` con proyecciones estrictas (`architect` solo L3 sin fuga `M2`; `reviewer`/`human` L1–L3 + bloque “Invariantes de Capa 2” `I2`) y resolución `id`/`file`/`repo`. `memory/cmd/skills-memory`: CLI completa con `--db`/`--role`/`--json` en cualquier posición (`A3`), `--role` obligatorio salvo `ingest` (`C5`), `edgeLayerFor` para `supersedes` (`A2`), `remember` (`M3`), exit codes (`M4`). `store`: `UpdateNodeStatusAs` id-based (`A1`) + `ListNodesByFilter`/`ListEdgesByTarget`/`ListEdgesBySource`. `ingest`: `IsGitRepo`/`RepoRemoteURL` exportados. Tests de proyección + E2E del binario estático.

**MS4 (registrado):**

- `memory/README.md`: documentación de ownership (opt-in/no-skill, fuera de `install.sh`/suites/`T7`/`#36`), 3 capas + matriz de roles, build `CGO_ENABLED=0`, DB/flags, CLI, exit codes y roadmap (`Sprint 012`/`013`). Validación real sobre `skills-agents` (DB temporal): ingesta `51` commits (`Incomplete=false`, idempotente), `reviewer` L1+L2 (“Invariantes de Capa 2”)+L3 vs `architect` L3-only sin fuga, guardrails `exit 2`, DB real intacta, Go+5 suites verdes. **`ADR-011` sellado `implementado`.**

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
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.3` de **MS3** tras `APROBADO para merge` del `git diff --cached` (`7` archivos, todos bajo `memory/`; `CGO_ENABLED=0 go build/test/vet` OK, binario `9.8 MB`; 5 suites Bash `840`/`43`/`39`/`38`/`3`; `worktree == index`; `0` untracked). Verificados `A1` (`UpdateNodeStatusAs` id-based sin colisión; Capa 1 inmutable), `A2` (capa por endpoints en `supersedes`), `A3` (`--db/--role/--json` antes/después), `C5` (rol obligatorio), `I2`/`I5`/`C6`/`M6`, `M1`–`M5`; proyección `architect` sin fuga L1/L2 (`M2`). Observaciones no bloqueantes: `remember --applies-to` solo L2; `relatedDocs` sobre-incluye; `layer1`/`layer2` vacíos en JSON architect; `layer3Context` global cross-repo. `ADR-011` permanece `en implementación` (pendiente MS4).
- **2026-12-09 — `Revisor Técnico`**: certificación `## 3.4` de **MS4** tras `APROBADO para merge` del `git diff --cached` (`1` archivo versionado: `memory/README.md`; validación real sobre `skills-agents` con DB temporal: ingesta `51` commits/`223` files/`22` docs `Incomplete=false` e idempotente; `reviewer` L1+L2+“Invariantes de Capa 2”+L3 vs `architect` L3-only sin fuga; guardrails `exit 2`; DB real intacta; Go+5 suites `3`/`43/43`/`39/39`/`38/38`/`840/840` verdes). **`ADR-011` sellado `implementado`.**
