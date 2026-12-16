# ADR-020 — Converter *One-Off* Engram → `Snapshot JSON v1`, Cuarentena, Scrub y Promoción por ADRs

| Campo | Valor |
|---|---|
| **ID** | ADR-020 |
| **Título** | Converter *One-Off* Engram → `Snapshot JSON v1`, Cuarentena, Scrub y Promoción por ADRs |
| **Estado** | `en implementación` |
| **Fecha** | 2026-12-16 |
| **PDR de origen** | [`pdr-020-migracion-engram-converter-y-cuarentena.md`](pdr-020-migracion-engram-converter-y-cuarentena.md), aprobado tras revisión `v1` |
| **Decisiones relacionadas** | [`../pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`v2`, `aprobado`); [`../../014-memoria-portable/014/adr-014-portabilidad-json-export-import.md`](../../014-memoria-portable/014/adr-014-portabilidad-json-export-import.md) (`Snapshot JSON v1`, sin cambios); [`../../011-memoria-arquitectonica-mcp/012/adr-012-contrato-capas-roles-mcp.md`](../../011-memoria-arquitectonica-mcp/012/adr-012-contrato-capas-roles-mcp.md) (matriz de roles y capas, sin cambios) |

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

*(Pendiente de registro incremental por `@Revisor Técnico` tras aprobación de MS1 y MS2.)*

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
| `memory/internal/engrammigrate/migrate.go` | Nuevo (`MS1` pendiente) — parseo `0.2.0` + `relations`, clasificación, cuarentena, snapshot determinista |
| `memory/internal/engrammigrate/scrub.go` | Nuevo (`MS1` pendiente) — scrub RE2 para snapshot, cuarentena y `ScanSnapshot` |
| `memory/internal/engrammigrate/adr_promote.go` | Nuevo (`MS1` pendiente) — escáner `docs/sprints/**/adr-*.md` estado `implementado` (0 código) |
| `memory/internal/engrammigrate/migrate_test.go` | Nuevo (`MS1` pendiente) — tests unitarios/sociables con fixture real (`relations` incluidas) |
| `memory/cmd/engram-migrate/main.go` | Nuevo (`MS2` pendiente) — CLI standalone `convert` y `scrub-check` |
| `memory/cmd/engram-migrate/main_test.go` | Nuevo (`MS2` pendiente) — tests CLI y E2E (`portable.Import` + `query.Service` + `domain.ParseRole`) |

---

## 7. Criterio de implementación completa

- [ ] `MS1`: paquete `memory/internal/engrammigrate` y `migrate_test.go` verificados en verde (`go test ./...`, `go vet ./...`) — pendiente de registro en `## 3.1`.
- [ ] `MS2`: CLI `memory/cmd/engram-migrate` y `main_test.go` (E2E `portable.Import` + proyecciones `query.Service` + rechazo `engineer`) verificados en verde sin tocar `skills-memory` ni `go.mod` — pendiente de registro en `## 3.2`.
- [ ] Todas las suites del repositorio (`go test ./...`, `go vet ./...`, `test_install.sh`, `test_install_memory.sh`, `test_zpoller.sh`) al 100% en verde.

---

## 8. Mini-sprints

| Mini-sprint | Alcance | Estado del registro |
|---|---|---|
| MS1 | `memory/internal/engrammigrate/{migrate.go,scrub.go,adr_promote.go,migrate_test.go}` | Pendiente |
| MS2 | `memory/cmd/engram-migrate/{main.go,main_test.go}` | Pendiente |

---

## 9. Features resueltos en este incremento

*(Pendiente de actualización tras cierre de MS1 y MS2.)*

---

## 10. Fuera del incremento actual

- Verificación en vivo de MCP/UI, cutover de clientes/instrucciones de agente y runbook multi-equipo PC ↔ portátil (`Sprint 021`).
- Embeddings locales opcionales (`PDR-019`, diferido hasta cumplir 3 semanas de uso real post-migración y 3 casos donde FTS5 falle).

---

## Historial

- **2026-12-16 — `Arquitecto`**: inicialización de `ADR-020` tras sellar `PDR-020` `v1` (`aprobado`, `I1`–`I2` y `M1`–`M6` integrados); estado `en implementación`.
