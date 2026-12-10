# ADR-014 — Portabilidad JSON de `skills-memory` (`export` / `import` sin colisiones)

| Campo | Valor |
|---|---|
| **ID** | ADR-014 |
| **Título** | Portabilidad JSON de `skills-memory` (`export` / `import` sin colisiones) |
| **Estado** | `en implementación — inicializado; pendiente de MS1` |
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

<!-- Para mini-sprints certificados por @Revisor Técnico, añadir aquí:
## 3.1 Registro incremental: Mini-Sprint 1
### 3.1.1 Detalles técnicos y contratos implementados en MS1
### 3.1.2 Cobertura revisada en código
-->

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
| `memory/internal/portable/portable.go` | Pendiente (`MS1`) — esquema JSON v1, validación, `Export` e `Import` |
| `memory/internal/portable/portable_test.go` | Pendiente (`MS1`) — suite sociable `GIVEN/WHEN/THEN/WHY` |
| `memory/cmd/skills-memory/main.go` | Pendiente (`MS2`) — subcomandos `export` e `import` |
| `memory/cmd/skills-memory/main_test.go` | Pendiente (`MS2`) — tests CLI y rechazo de roles `exit 2` |
| `memory/README.md` | Pendiente (`MS2`) — documentación de `export` e `import` |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: `memory/internal/portable` y suite sociable `portable_test.go` verificados en verde (`go test ./...`).
- [ ] `MS2`: subcomandos CLI `export`/`import`, `main_test.go` y `memory/README.md` verificados en verde (`go test ./...`).
- [ ] Todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `memory/scripts/test_install_memory.sh`) permanecen en verde sin regresiones.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Paquete `memory/internal/portable` (`Snapshot` v1, `ValidateSnapshot`, `Export`, `Import`) + tests sociables | Pendiente de implementación y registro |
| MS2 | Subcomandos CLI `export` e `import` (`--role` obligatorio `exit 2`, `--json`) + tests CLI + `memory/README.md` | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*Pendiente de registro en `MS1`–`MS2` por `@Revisor Técnico`.*

---

## 10. Fuera del incremento actual

- Dashboard web local `ui` en `127.0.0.1` (`Sprint 015`).
- Integración `--with-memory` en `install.sh`, DX de Go (`RN-1`), conexión MCP asistida (`RF-08`) y alias `zmem` (`Sprint 016`).
- Embeddings / búsqueda vectorial (`Sprint 017` opcional).

---

## Historial

- **2026-12-10 — `Arquitecto`**: inicialización de `ADR-014` tras sellar `PDR-014` `v2` (`aprobado`); estado `en implementación`.
