# ADR-011 — Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5)

| Campo | Valor |
|---|---|
| **ID** | ADR-011 |
| **Título** | Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5) |
| **Estado** | `en implementación` |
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
| `memory/` | Pendiente (`MS1`–`MS4`) — módulo Go aislado (`go.mod`, `cmd/skills-memory`, `internal/domain`, `internal/store`, `internal/ingest`, `internal/query`, `memory/README.md`) |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: scaffolding `memory/`, `modernc.org/sqlite` + FTS5 verificados (`CGO_ENABLED=0`), `internal/domain` (matriz de roles `C5`/`C6`/`M6`) e `internal/store` (`001_init.sql`, CRUD, `repo remove` no destructivo `C6`, FTS5) en verde.
- [ ] `MS2`: `internal/ingest` (incremental `C1`, rebase `C2`, drift por ancestría `C3`, renames/deletes `--name-status -M` `C4`, parser `docs/sprints/`) verificado en verde.
- [ ] `MS3`: `internal/query` (`recall`, `impact`, `context-pack`, `roadmap` con proyecciones por rol) y CLI `cmd/skills-memory` verificados en verde.
- [ ] `MS4`: validación real sobre `skills-agents` con DB temporal (`M4`), `memory/README.md`, y `0` regresiones en las 5 suites Bash.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | Scaffolding `memory/`, `internal/domain` (roles/capas) e `internal/store` (SQLite FTS5 + `repos`) + tests Go | Pendiente de implementación y registro |
| MS2 | `internal/ingest` (Git incremental + `docs/sprints/` + drift por ancestría `C1`–`C4`) + tests sociables | Pendiente de implementación y registro |
| MS3 | `internal/query` (proyecciones por rol) + CLI `cmd/skills-memory` + tests E2E | Pendiente de implementación y registro |
| MS4 | Validación real sobre `skills-agents` (DB temporal) + `memory/README.md` + cierre | Pendiente de implementación y registro |

---

## 9. Features resueltos en este incremento

*(Pendiente de certificación incremental por `@Revisor Técnico` en `MS1`–`MS4`.)*

---

## 10. Fuera del incremento actual

- Servidor MCP stdio y configuración en clientes (`Sprint 012`).
- Integración con `arquitecto-sprint` y `arquitecto-revisor` (`Sprint 013`).
- Embeddings locales opcionales (`Sprint 014`).

---

## Historial

- **2026-12-09 — `Arquitecto`**: inicialización de `ADR-011` tras aprobar `PDR-011` `v1` (con `C1`–`C6` y `M1`–`M7` integrados) y sellar `pdr-memoria-arquitectonica-mcp.md` `v2` (`aprobado limpio`); estado `en implementación`.
