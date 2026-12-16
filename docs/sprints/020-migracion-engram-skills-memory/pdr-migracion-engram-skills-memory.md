# PDR Funcional — Migración de Memoria de Engram a `skills-memory` (`zmem`)

> **Tipo de documento:** PDR Funcional / Producto (vivo, iterativo, no técnico)
> **Estado:** `implementado` — iniciativa cerrada (`Sprint 020` y `Sprint 021` implementados; `ADR-020` + `ADR-021`)
> **Fecha de creación:** 2026-12-16
> **Última actualización:** 2026-12-16
> **Cliente / Product Owner:** `zitrojj` (`sanahujadev` en GitHub)
> **Facilitador:** `Arquitecto`

---

## Identidad del Producto

- **Qué es:** iniciativa para consolidar en `skills-memory` (`zmem`) el conocimiento arquitectónico y operativo útil que hoy vive en Engram —tanto en el PC principal como en el portátil—, preservando la procedencia de cada hecho, las proyecciones de rol existentes (`skills-memory-architect` y `skills-memory-reviewer` como entradas MCP, `zmem` como CLI interactiva sobre un único almacén SQLite) y dejando un **runbook algorítmico repetible** para unificar ambas máquinas de forma bidireccional vía `Snapshot JSON v1`.
- **Para quién es:** para el autor (`zitrojj`), que quiere retirar Engram y operar con un único grafo de conocimiento consultable por rol desde OpenCode/Antigravity, `zmem` y `zmem ui` en PC y portátil.
- **Métrica norte:**
  - Migrar las **observations estructuradas** de los 4 proyectos en alcance (excluyendo `session_summary`, sesiones y prompts) con **100% de cuadre de inventario** contra el export real, **0 secretos** en snapshots y reportes, **re-importación idempotente** y **separación determinista en carril de cuarentena** para notas mal etiquetadas (`gentle-ai-engram`) o ambiguas.
  - Reproducir el procedimiento en el portátil siguiendo el runbook algorítmico y unificar ambas bases bidireccionalmente (PC ↔ portátil) mediante `zmem export` / `zmem import`, vinculando `unlinked_repos` (`repo add` + `ingest`) y preservando `root_path` locales.

---

## 1. Resumen Ejecutivo

Engram fue la memoria MCP operativa durante las sesiones recientes. Hoy `skills-memory` (`ADR-011`–`016`) ya cuenta con un almacén único SQLite, dos entradas MCP proyectadas por rol, dashboard web de solo lectura (`zmem ui`), alias interactivo `zmem` y un formato portátil JSON versionado (`Snapshot JSON v1`) con importación transaccional, idempotente y con `--dry-run`.

La migración se ejecuta en **dos carriles** a partir de `engram export` (sin acceso directo a SQLite de Engram):
1. **Carril automático (estructurado):** un converter *one-off* traduce las observations bien etiquetadas de los 4 proyectos —usando un mapa explícito verificado contra los remotos reales de `sanahujadev/*` y excluyendo `session_summary`, sesiones y prompts— a un `Snapshot JSON v1` solo de Capa 2 y Capa 3 con scrub de secretos, listo para `skills-memory --role human import`.
2. **Carril de cuarentena (revisión asistida):** las 8 observations mal etiquetadas de `gentle-ai-engram` (contenido de Casa Lipa / Booking / DynamoDB / PDR-011, candidatas a `sanahujadev/casa-lipa-web` o `sanahujadev/sanahuja-dev-backend`) y cualquier observation que dispare una regla determinista de ambigüedad salen a un reporte de cuarentena **scrubbeado** para revisión humana asistida uno a uno sin bloquear ni contaminar el lote automático.

Por defecto, los hechos migrados entran con estado **`needs_review`** (honesto con su origen en Engram), promoviéndose a **`active`** únicamente aquellos respaldados de forma verificable por un `ADR` en estado exacto `implementado` dentro del corpus `docs/sprints/**/adr-*.md` de los repos locales disponibles (**cero escaneo de código**). El cierre incluye un **runbook algorítmico repetible** para ejecutar la misma migración en el portátil, revisar/scrubbear antes de subir a la nube y unificar ambas bases bidireccionalmente vía `zmem export`/`import` + `repo add`/`ingest`.

---

## 2. Contexto y Problemática Actual

| Problema detectado | Impacto práctico |
|---|---|
| **Conocimiento disperso en dos sistemas y dos máquinas** | Las observations útiles de Engram en PC y portátil quedan fuera del grafo de `skills-memory`; mantener ambos sistemas duplica curación y ruido. |
| **Formatos incompatibles y slugs sin `owner/`** | El export JSON de Engram (`version 0.2.0`) no coincide con `Snapshot JSON v1`, y sus nombres de proyecto (`sanahuja-dev-backend`, `skills-agents`, etc.) carecen del formato obligatorio `owner/repo` (`ADR-014`). Además, la carpeta local puede diferir del remoto (`sanahuja-dev-api` → remoto `sanahujadev/sanahuja-dev-backend`). |
| **Ruido de diarios de sesión y notas mal etiquetadas** | Importar `session_summary` (~12), prompts (337) o notas mal etiquetadas (`gentle-ai-engram`, 8) violaría `011` §4 ("no convertir `skills-memory` en otro Engram"). |
| **Roles, capas y vigencia en destino** | La migración debe aterrizar solo en Capa 2 y Capa 3 (Capa 1 es exclusiva del ingestor), respetando la matriz de roles y marcando hechos sin respaldo ADR `implementado` como `needs_review`. |
| **Contenido sensible en memoria libre y snapshots en la nube** | Las observations de Engram (incluidas las de cuarentena) y el contenido L2/L3 exportado por `zmem export` (que no realiza scrub por sí mismo) pueden incluir credenciales o PII; trasladarlos sin filtro ni confirmación explícita expondría secretos. |

---

## 3. Requerimientos Funcionales y Contrato de Producto

### 3.1 Principios Rectores (Invariantes de Producto)

1. **Un único almacén final:** `skills-memory` es la fuente de verdad destino; se prohíbe dual-write y cualquier puente MCP entre Engram y `skills-memory`.
2. **Sin acceso directo DB→DB:** la migración parte siempre de `engram export` (JSON) hacia `Snapshot JSON v1`, reutilizando `skills-memory --role human import` (sin mutar SQLite por fuera del contrato).
3. **Capa 1 intacta:** el converter de migración emite **exclusivamente Capa 2 y Capa 3**; la Capa 1 sigue siendo dominio exclusivo del ingestor determinista. En el transporte entre máquinas (`zmem export`/`import`), los nodos `ref_only` de Capa 1 incluidos por cierre referencial de `Snapshot JSON v1` (`ADR-014`) se reconcilian localmente mediante `skills-memory ingest --repo <slug>`.
4. **Proyecciones de rol preservadas:** se mantiene `ADR-012` (`architect` solo L3, `reviewer` L1–L3, `human` L1–L3, `engineer` rechazado con `exit 2`).
5. **Cero diarios de sesión ni secretos:** se excluyen definitivamente prompts, sesiones y observations `session_summary`; todo contenido migrado **y el reporte de cuarentena** pasan por un filtro de secretos/PII antes de emitirse o archivarse.
6. **Reversibilidad e idempotencia:** validación previa con `--dry-run` sobre base scratch, backup previo de destino, Engram intacto hasta el cutover, y re-importación idempotente (`0` duplicados).

### 3.2 Alcance de Datos y Mapa Explícito de Slugs

> **Nota sobre cifras dinámicas:** las cantidades de la tabla corresponden a una fotografía de corte read-only en el PC (`2026-12-16`) y pueden variar con cada `mem_save` mientras Engram siga activo. El inventario definitivo de ejecución se recalcula siempre a partir del export real registrando `exported_at` y hash SHA-256 del archivo.

**Mapa explícito verificado contra remotos reales (`git remote get-url origin`) y desglose de corte:**

| Proyecto Engram | Total export (corte) | `session_summary` excluidas | Carril automático estimado | Cuarentena (corte) | Slug destino verificado (`sanahujadev/*`) | Notas de checkout local |
|---|---:|---:|---:|---:|---|---|
| `sanahuja-dev-backend` | 58 | 11 | ~47 | 0* | `sanahujadev/sanahuja-dev-backend` | Carpeta local `sanahuja-dev-api` (solo checkout) |
| `skills-agents` | 27 | 1 | ~26 | 0* | `sanahujadev/skills-agents` | Carpeta local `skills-agents` |
| `v0-dynamo-db-admin-dashboard` | 7 | 0 | 7 | 0* | `sanahujadev/v0-dynamo-db-admin-dashboard` | Carpeta local `v0-dynamo-db-admin-dashboard` |
| `agentes-n8n` | 1 | 0 | 1 | 0* | `sanahujadev/agentes-n8n` | Carpeta local `agentes-n8n` |
| `gentle-ai-engram` | 8 | 0 | 0 | 8 | *(cuarentena)* | Candidatos reales: `sanahujadev/casa-lipa-web` o `sanahujadev/sanahuja-dev-backend` |
| **Total corte** | **101** | **12** | **~81** | **8** | — | *Puede aumentar si alguna observation dispara ambigüedad |

**Regla de proyecto no mapeado:** el mapa `project → owner/repo` es un dato explícito de configuración del converter; cualquier proyecto ausente del mapa nunca se infiere por nombre de carpeta local — se desvía a cuarentena o falla explícitamente según configuración.

**Disparadores deterministas de «observation ambigua» (carril de cuarentena):**
1. Proyecto Engram no mapeado en el mapa explícito (incluido `gentle-ai-engram`).
2. `type` de Engram desconocido o sin mapeo unívoco a un `kind` destino de Capa 2/Capa 3.
3. Contenido/metadatos que mezclan capas o temas incompatibles sin un `kind` destino determinable con certeza (el detalle de reglas de clasificación se fija en el PDR técnico del Sprint `020`).

**Ecuación de cuadre obligatoria del reporte de ejecución:**
```text
total_export = automatico + cuarentena + excluidas_session_summary + otras_exclusiones_reportadas
```
*(Donde prompts y sesiones del JSON de Engram se contabilizan por separado como entidades omitidas a nivel de raíz: `0` prompts y `0` sesiones migrados).*

**Excluido definitivamente:**
- **Observations tipo `session_summary` (~12 en el corte):** excluidas de raíz por decisión explícita del autor (`011` §4).
- **Prompts (337 en el corte):** omitidos por decisión explícita del autor.
- **Sesiones (43 en el corte):** metadatos de conversación sin valor arquitectónico.

### 3.3 Requerimientos Funcionales

- **[RF-01] Inventario reproducible y separación determinista en dos carriles:**
  - Recalcular el inventario en tiempo de ejecución desde el export real de `engram export`, registrando `exported_at` y hash SHA-256, y cumpliendo al 100% la ecuación de cuadre `total_export = automatico + cuarentena + excluidas_session_summary + otras_exclusiones_reportadas`.
  - Emitir un reporte de cuarentena legible (y scrubbeado, ver `RF-04`) con las observations de `gentle-ai-engram` y toda observation que dispare un criterio determinista de ambigüedad, para revisión asistida con el autor sin descartar nada en silencio.
- **[RF-02] Converter *one-off* Engram → `Snapshot JSON v1` con mapa explícito de slugs:**
  - Traduce el carril automático del export JSON de Engram al `Snapshot JSON v1` válido para `skills-memory --role human import`, usando el **mapa explícito verificado** (`sanahuja-dev-backend → sanahujadev/sanahuja-dev-backend`, `skills-agents → sanahujadev/skills-agents`, `v0-dynamo-db-admin-dashboard → sanahujadev/v0-dynamo-db-admin-dashboard`, `agentes-n8n → sanahujadev/agentes-n8n`), sin heurística por nombre de carpeta.
  - Emite únicamente nodos de Capa 2 (`invariant`, `gotcha`, `runbook`, `incident`) o Capa 3 (`contract`, `infra`, `solution`, `glossary`, `dead_end`, `roadmap_item`), preservando procedencia (`source: engram:<id>`), `topic_key` como clave determinista cuando exista y timestamps RFC3339.
  - Mapea relaciones de Engram soportadas por `001_init.sql` (`supersedes`, etc.); las no soportadas se reportan sin abortar la conversión.
- **[RF-03] Estado inicial (`needs_review` por defecto) y promoción verificable a `active` por ADRs `implementado` (0 escaneo de código):**
  - Toda observation migrada entra por defecto con estado **`needs_review`** (visible en `zmem ui` → pestaña `Needs Review` para curación humana).
  - **Contrato mínimo reproducible de promoción a `active`:**
    - *Candidatos:* observations del carril automático con `repo_slug` mapeado.
    - *Corpus documental:* exclusivamente archivos `adr-*.md` bajo `docs/sprints/**` de los repositorios locales disponibles en la máquina de ejecución (contemplando layouts heterogéneos como `docs/sprints/<NNN>/adr-*.md` o `docs/sprints/implementados/.../adr-*.md`; si un repo no tiene `docs/sprints/` —como `sanahuja-dev-api`— o no está clonado en esa máquina, el corpus para ese repo es vacío). **Nunca se escanea código fuente.**
    - *Estado válido del ADR:* coincidencia exacta con **`implementado`** (se excluyen `vigente`, `aprobado`, `borrador`, `en implementación`, etc.).
    - *Regla de respaldo verificable:* solo se promueve a `active` cuando existe respaldo documentado entre la observation (`repo_slug` + tema/título/`topic_key`/referencia a PDR o módulo) y un `ADR` en estado exacto `implementado`, validado mediante la regla determinista especificada en el PDR técnico del Sprint `020` o verificación explícita de `@Revisor Técnico`.
    - *Evidencia y fallback obligatorio:* ausencia de repo local, de `docs/sprints/`, de ADR `implementado` o de respaldo verificable deja la observation en **`needs_review`**. El reporte registra por cada observation: `observation_id`, `status_final` (`active` | `needs_review`), `adr_path` (si `active`) o `motivo=needs_review` (`repo_sin_adrs`, `repo_no_local`, `sin_respaldo_adr_implementado`), además del corpus de repos escaneados.
- **[RF-04] Filtro de secretos/PII en snapshot y cuarentena:**
  - Detectar y redactar/excluir credenciales, tokens, claves y PII **tanto antes de emitir el `Snapshot JSON v1` del converter como antes de emitir/archivar el reporte de cuarentena**.
  - Reportar cantidad y motivo de elementos redactados/excluidos sin exponer ningún valor secreto en logs ni reportes.
- **[RF-05] Importación validada, backup y verificación por rol:**
  - Ejecutar `skills-memory --role human import --dry-run` contra una base scratch verificando cuadre exacto de contadores con el inventario.
  - Realizar backup de la DB real antes de importar; confirmar idempotencia en segunda corrida (`0` duplicados).
  - Verificar con `zmem`, `zmem ui` y ambos MCPs (`skills-memory-architect`, `skills-memory-reviewer`) que `architect` solo ve L3, `reviewer` ve L1–L3, `human` ve todo y `engineer` es rechazado (`exit 2`), con FTS5 operativo y `0` prompts/`session_summary`.
- **[RF-06] Cutover de clientes, instrucciones de agente y archivo:**
  - Tras validar la migración, retirar/deshabilitar `engram` en las configuraciones MCP de OpenCode/Antigravity con backup y confirmación explícita (verificando que `setup-mcp` gestiona solo sus dos entradas y no reintroduce `engram`).
  - Auditar y actualizar las instrucciones, reglas y skills de agente que invocan herramientas de Engram para que operen únicamente contra `skills-memory` (`zmem`).
  - Archivar el export original de Engram y el reporte de migración fuera del árbol versionado; nunca borrar automáticamente `~/.engram/engram.db`.
- **[RF-07] Runbook algorítmico repetible (portátil ↔ PC) y unificación vía `Snapshot JSON v1`:**
  - Entregar un runbook paso a paso, determinista y ejecutable en el portátil para repetir la migración local de Engram (`engram export` → converter con el mismo mapa de slugs, disparadores de ambigüedad y scrub → `skills-memory --role human import --dry-run` → backup + `import`).
  - Incluir la secuencia completa y **bidireccional** de unificación entre máquinas (**PC → portátil** y **portátil → PC**, dado que `import` es un merge aditivo por `updated_at` y `--on-conflict newest` no borra nodos ausentes en origen):
    1. **Export en origen:** `skills-memory --role human export` (o `--role reviewer`, capas por defecto `2,3`). Aclarar que `zmem export` **no realiza scrub por sí mismo** (exporta todo L2/L3 existente en la DB); por ello, todo snapshot destinado a la nube debe generarse desde datos revisados/scrubbeados, pasar un chequeo de scrub previo y contar con **confirmación humana explícita** antes de subirlo al canal de nube/traslado elegido manualmente por el usuario (no automatizado).
    2. **Import en destino:** `skills-memory --role human import <snapshot.json> --on-conflict newest` (previo `--dry-run` y backup), sabiendo que `Snapshot JSON v1` preserva `root_path` de repos ya registrados y puede transportar nodos `ref_only` de Capa 1 únicamente por cierre referencial (`ADR-014`).
    3. **Vinculación local obligatoria de repos nuevos:** dado que `Snapshot JSON v1` omite `repos.root_path` y `repos.last_ingested_sha`, por cada slug reportado en `unlinked_repos` ejecutar en la máquina destino `skills-memory --role human repo add <local-path> --slug <owner/repo>` y `skills-memory ingest --repo <slug>` (reconciliando `root_path` y cualquier `ref_only` de Capa 1).
    4. **Verificación de cierre:** comprobar `repo list` (todos los repos locales con `root_path` válido y sin sobrescritura de los preexistentes), cuadre de contadores y segunda corrida idempotente (`0` duplicados).

---

## 4. Fuera de Alcance (Decisiones Deliberadas)

- **Migrar prompts, sesiones o `session_summary`:** excluidos definitivamente por decisión del autor (`011` §4).
- **Escaneo de código fuente para validar hechos migrados:** prohibido; la promoción `needs_review → active` se basa únicamente en ADRs `implementado` en `docs/sprints/**` o curación humana posterior.
- **Dual-write o puente MCP Engram ↔ `skills-memory`:** descartado.
- **Importación directa SQLite → SQLite o modificación del núcleo `portable`:** descartada (salvo bug comprobado); se reutiliza `Snapshot JSON v1` + `import`.
- **Automatización de subida/descarga a proveedores cloud:** el canal de nube/traslado entre PC y portátil es elección manual del usuario y queda fuera de automatización.
- **Embeddings / búsqueda semántica:** diferida en [`PDR-019`](../014-memoria-portable/019/pdr-019-busqueda-semantica-embeddings-locales.md) (`aprobado`, opcional/diferido hasta cumplir 3 semanas de uso real post-migración).
- **Borrado automático de `~/.engram/engram.db`:** el retiro es desactivar MCP y archivar, nunca destruir datos originales.

---

## 5. Mapa de Sprints Planificados

> Numeración global: el Sprint `019` está reservado y aprobado como diseño diferido de embeddings en `014-memoria-portable`; esta iniciativa ocupa `020`–`021`.

| Sprint | Ruta normativa | Objetivo funcional | Estado |
|---|---|---|---|
| **`020`** | `docs/sprints/020-migracion-engram-skills-memory/020/` | **Inventario, converter *one-off*, cuarentena y primera migración (PC):** mapa explícito verificado `project → sanahujadev/<repo>`, exclusión de `session_summary`/prompts/sesiones, disparadores deterministas de cuarentena (`gentle-ai-engram` + ambiguas), scrub de secretos en snapshot y cuarentena, promoción `active` por cruce determinista con ADRs `implementado` (0 código) con evidencia por observation, `--dry-run` en scratch e importación idempotente con reporte. | `implementado` (`ADR-020`, `86e1179`/`6207f7c`) |
| **`021`** | `docs/sprints/020-migracion-engram-skills-memory/021/` | **Verificación por roles/MCP, cutover completo y runbook multi-equipo (PC ↔ portátil):** validación end-to-end en `zmem`/`zmem ui`/MCP, retiro asistido de Engram en OpenCode/Antigravity y en instrucciones/skills de agente, archivo del export y entrega del runbook algorítmico repetible para portátil + unificación bidireccional vía `zmem export`/`import` + `repo add`/`ingest` + chequeo de scrub previo a la nube. | `implementado` (`ADR-021`, `6f6ed58`/`bfa2da2`) |

---

## 6. Criterios de Éxito

- [x] El inventario de ejecución (con `exported_at` y hash SHA-256 del export real) cumple `total_export = automatico + cuarentena + excluidas_session_summary + otras_exclusiones_reportadas` al 100%, con `0` prompts, `0` sesiones y `0` `session_summary` migrados (`ADR-020`, `86e1179`/`6207f7c`).
- [x] El mapa explícito verificado (`sanahujadev/sanahuja-dev-backend`, `sanahujadev/skills-agents`, `sanahujadev/v0-dynamo-db-admin-dashboard`, `sanahujadev/agentes-n8n`) se aplica sin inferencias por carpeta; las 8 observations de `gentle-ai-engram` (candidatas `sanahujadev/casa-lipa-web` o `sanahujadev/sanahuja-dev-backend`) y toda observation ambigua salen al reporte de cuarentena **scrubbeado** (`ADR-020`, `86e1179`/`6207f7c`).
- [x] El converter emite un `Snapshot JSON v1` válido (solo L2/L3, slugs `owner/repo` válidos, `0` secretos/PII) y un reporte de promoción con `observation_id` (`sync_id`/`local_id`), `status_final`, `adr_path` o `motivo=needs_review` basado exclusivamente en ADRs `implementado` bajo `docs/sprints/**` (0 escaneo de código; fallback obligatorio `needs_review`) (`ADR-020`, `86e1179`/`6207f7c`).
- [x] `--dry-run` en scratch cuadra con el inventario, la importación cuenta con backup WAL-safe previo y la segunda corrida es 100% idempotente (`0` duplicados), verificado en tests E2E y documentado en runbook (`ADR-020` `6207f7c`, `ADR-021` `6f6ed58`/`bfa2da2`).
- [x] Proyecciones de rol (`architect` solo L3, `reviewer` L1–L3, `human` completo, `engineer` rechazado `exit 2`) verificadas en E2E sobre `query.New(*store.Store)` + `domain.ParseRole`, con checklist de verificación en vivo de `zmem`, `zmem ui` y ambos MCPs en el runbook (`ADR-020` `6207f7c`, `ADR-021` `6f6ed58`/`bfa2da2`).
- [x] Existe runbook algorítmico verificado ([`docs/runbooks/migracion-engram-zmem.md`](../../runbooks/migracion-engram-zmem.md)) y test E2E bidireccional (`TestE2EBidirectionalUnification`) para repetir la migración en el portátil y ejecutar la unificación bidireccional (PC ↔ portátil) vía `zmem export` (`scrub-check` + confirmación humana previa a la nube) → `zmem import --on-conflict newest` → `repo add` + `ingest` para `unlinked_repos`, comprobando `root_path` vinculados/preservados e idempotencia (`0` duplicados) (`ADR-021`, `6f6ed58`/`bfa2da2`).
- [x] Herramienta de cutover asistido `engram-migrate disable-engram` (backup `O_EXCL` `0600`, preflight global, symlinks preservados, fail-closed) + checklist de retiro de reglas/instrucciones locales y archivo intacto de `~/.engram/engram.db` entregados y listos para ejecución operativa del autor (`ADR-021`, `6f6ed58`/`bfa2da2`).

---

## 7. Riesgos y Criterio de Abandono (Kill Criterion)

- **Riesgos principales:**
  - **Desalineación entre carpeta local y slug remoto (`sanahuja-dev-api` vs `sanahujadev/sanahuja-dev-backend`):** mitigada fijando el mapa explícito verificado contra `git remote get-url origin` y rechazando/aislando proyectos no mapeados.
  - **Clasificación errónea L2/L3 o promoción `active` inconsistente entre PC y portátil:** mitigada con disparadores deterministas de ambigüedad, contrato explícito de corpus ADR `implementado` + evidencia en reporte, y fallback obligatorio `needs_review` para revisión visual en `zmem ui`.
  - **Fuga de secretos/PII en cuarentena o al subir un snapshot `zmem export` a la nube:** mitigada aplicando scrub obligatorio al snapshot del converter **y** al reporte de cuarentena; y, dado que `zmem export` no realiza scrub por sí mismo, exigiendo datos revisados/scrubbeados, chequeo de scrub previo y confirmación humana explícita antes de subir cualquier snapshot al canal manual elegido.
  - **Repos sin `root_path` o drift parcial al unificar PC ↔ portátil:** mitigados exigiendo en el runbook la secuencia bidireccional con `zmem import --on-conflict newest` más el paso obligatorio `repo add <local-path> --slug <owner/repo>` + `ingest` para todos los `unlinked_repos`.
- **Kill Criterion (medible):** la iniciativa se detiene o recorta si:
  - Se importa, se registra sin redactar en cuarentena o se sube a la nube al menos **1 secreto** sin redactar, o se pierde al menos **1 observation** sin cumplir la ecuación de cuadre del inventario.
  - La importación corrompe la base destino, rompe la matriz de roles o falla la idempotencia en la segunda corrida.

---

## 8. Preguntas Abiertas para el Cliente

*Todas las preguntas de producto de `v0` quedaron cerradas en el *grill-me* (2026-12-16) y las precisiones de contrato (`I1`–`I5`, `M1`–`M4`) quedaron resueltas en `v2`.*

---

## 9. Historial de Iteraciones

- **2026-12-16 — v0 (`Arquitecto` + `zitrojj`):** relevamiento inicial a partir del inventario read-only de Engram (`version 0.2.0`): 5 proyectos, 101 observations, 43 sesiones y 337 prompts. Acuerda enfoque converter *one-off* a `Snapshot JSON v1` reutilizando `import`, omitiendo prompts y sesiones.
- **2026-12-16 — v1 (`Arquitecto` + `zitrojj`):** refinamiento tras *grill-me* corto: se excluyen definitivamente `session_summary` (~12); se formalizan dos carriles (automático para 4 proyectos + cuarentena asistida para `gentle-ai-engram` y ambiguas); se fija estado inicial `needs_review` por defecto con promoción a `active` por cruce con ADRs `implementado` (0 escaneo de código); y se incorpora `RF-07` (runbook repetible para portátil + unificación en la nube).
- **2026-12-16 — Revisión v1 (`Revisor Técnico`):** `Aprobado con condiciones` (`.minisprints/pdr-migracion-engram-skills-memory-review.md`, `0` bloqueantes, `I1`–`I5` y `M1`–`M4`).
- **2026-12-16 — v2 (`Arquitecto`):** integradas `I1`–`I5` y `M1`–`M4`: mapa explícito cerrado contra remotos reales (`sanahujadev/sanahuja-dev-backend`; candidatos cuarentena `sanahujadev/casa-lipa-web` o `sanahujadev/sanahuja-dev-backend`); tabla de corte separada (`~81` automático vs `12` `session_summary`) con ecuación de cuadre y cifras dinámicas (`exported_at`/hash); contrato reproducible de promoción `active` por ADRs `implementado` con evidencia y fallback `needs_review`; `RF-07` completado con `repo add`/`ingest` para `unlinked_repos`, secuencia bidireccional PC ↔ portátil y aclaración de `ref_only` L1; scrub extendido a reporte de cuarentena y verificación + confirmación humana previa a subir `zmem export` a la nube; disparadores deterministas de ambigüedad y cutover de instrucciones/skills de agente. Lista para re-auditoría de cierre.
- **2026-12-16 — Cierre v2 (`Revisor Técnico` + `Arquitecto`):** re-auditoría `Aprobado limpio` (`.minisprints/pdr-migracion-engram-skills-memory-review.md`, `I1`–`I5` y `M1`–`M4` verificados en disco). PDR funcional sellado en estado `aprobado`; habilitada la emisión del PDR técnico del Sprint `020`.
- **2026-12-16 — Cierre Sprint 020 (`Arquitecto`):** `ADR-020` sellado `implementado` (`86e1179`, `6207f7c`: `memory/internal/engrammigrate` + `memory/cmd/engram-migrate`). Actualizado mapa de sprints (`020` → `implementado`, `021` → `planificado`) y emitido PDR técnico del Sprint `021` (`v0`).
- **2026-12-16 — Cierre Sprint 021 e iniciativa (`Arquitecto`):** `ADR-021` sellado `implementado` (`6f6ed58`: `cutover.go` + `disable-engram` + `TestE2EBidirectionalUnification`; `bfa2da2`: `docs/runbooks/migracion-engram-zmem.md` + enlace en `memory/README.md`). Mapa de sprints actualizado (`021` → `implementado`), criterios `§6` cerrados y PDR funcional sellado en estado `implementado`. Listo para que el autor ejecute la corrida operativa real en PC y portátil siguiendo el runbook.
