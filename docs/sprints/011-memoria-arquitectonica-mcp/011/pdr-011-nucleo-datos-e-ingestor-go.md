# PDR-011 — Núcleo de Datos, 3 Capas e Ingestor Determinista (`memory/` en Go + SQLite FTS5)

> Propuesta de Decisión de Diseño. Documento previo al ADR-011.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v1` — integradas `C1`–`C6` y `M1`–`M7` de `.minisprints/pdr-011-review.md`)
> Fecha de propuesta: 2026-12-09
> Última iteración: 2026-12-09
> Requerimientos relacionados: [`../pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2`, `aprobado limpio`)

---

## Contexto

El PDR Funcional [`pdr-memoria-arquitectonica-mcp.md`](../pdr-memoria-arquitectonica-mcp.md) (`v2`) define un **índice relacional tipado con procedencia** en 3 capas (Capa 1 grafo duro determinista, Capa 2 invariantes blandos y gotchas de código/ops, Capa 3 contratos cross-repo/infra/glosario/roadmap) con **proyecciones estrictas por rol** (`architect` lee/escribe solo Capa 3; `reviewer` lee Capas 1–3 y escribe Capa 2; `engineer` rechazado; `human` autoridad total).

Este primer sprint (`011`) construye los cimientos del subpaquete aislado y *opt-in* **`memory/`** dentro de `skills-agents`: el módulo Go (`go1.24`), el esquema SQLite con FTS5 y migraciones embebidas, el motor de proyecciones por rol, el registro de repositorios, el **ingestor determinista de Capa 1** (con detección automática de drift → `needs_review`) y el binario CLI **`skills-memory`** (dejando el transporte MCP stdio para `Sprint 012` y la integración con las skills para `Sprint 013`).

---

## Decisión propuesta

1. **Subpaquete aislado `memory/` en Go puro sin CGO (`M2`, `M3`):**
   - Módulo Go independiente en `memory/go.mod` (`module github.com/sanahujadev/skills-agents/memory`, Go `1.24+`), compilando el binario estático **`skills-memory`** (`CGO_ENABLED=0`).
   - Driver SQLite **pure-Go `modernc.org/sqlite`** (cero CGO, FTS5 integrado; verificado por test dedicado en `MS1`).
   - `memory/` **no** es una skill: queda fuera de `install.sh`, `validate_skills.sh`, `test_triad_skills.sh` (`T7`), `test_install.sh` (`#36`) y `tests/test_remote_poller.sh` (`840` tests).
2. **Base SQLite centralizada con esquema tipado de 3 capas, procedencia y FTS5:**
   - Ruta por defecto: `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/memory.db` (sobreescribible por `--db <path>` o `SKILLS_MEMORY_DB` para tests y operación).
   - Modo `WAL` + `PRAGMA foreign_keys = ON` + `busy_timeout = 5000`, con migraciones SQL embebidas (`//go:embed`) idempotentes y versionadas en tabla `schema_migrations`.
3. **Identidad estable de repositorios (`§8` #1, `I4`):**
   - Registro explícito *opt-in* en tabla `repos` mediante `skills-memory repo add <path> [--slug <slug>]`, `repo list` y `repo remove <slug>`.
   - El `slug` canónico se deriva de `git -C <path> remote get-url origin` normalizado a `owner/repo` (soportando `https://`, `ssh://` y `git@host:owner/repo.git`, sin `.git`), con fallback determinista `local/<basename>` si no hay remoto; el usuario puede sobreescribirlo con `--slug`.
4. **Enforcement server-side del rol sin default privilegiado (`I1`, `C5`, `C6`, `M6`):**
   - `--role <architect|reviewer|human>` o `SKILLS_MEMORY_ROLE` es **obligatorio** en todos los comandos de lectura y escritura (`remember`, `link`, `status`, `recall`, `impact`, `context-pack`, `roadmap`, `repo`); nunca tiene default `human` (`C5`). Solo `ingest` corre sin `--role` como ingestor determinista de Capa 1. En `Sprint 012` (MCP stdio) el rol será inmutable en el arranque del proceso servidor, jamás un parámetro libre del LLM.
   - Cualquier rol vacío, desconocido o **`engineer`** se rechaza con `ErrForbiddenRole` (`exit 2`).
   - Matriz de permisos aplicada en `internal/domain`:
     - `architect`: **lee solo `layer = 3`**; **escribe solo `layer = 3`** (y aristas `layer = 3`, incluidas `cross_repo_contract` y `defers`).
     - `reviewer`: **lee `layer IN (1, 2, 3)`**; **escribe solo `layer = 2`** (nodos de Capa 2, aristas `applies_to`/`contradicts`, y transiciones de estado `active → needs_review | superseded` y `needs_review → active` con actualización de `verified_commit` al re-verificar en cierre de `MSx`, `M6`). Nunca escribe Capa 3 (`I5`).
     - `human`: **lee `layer IN (1, 2, 3)`** y **cura exclusivamente Capas 2 y 3** (crear, editar, re-verificar o borrar nodos/aristas de Capas 2 y 3; **nunca** muta Capa 1 directamente, que es propiedad exclusiva del ingestor para preservar la fidelidad con Git/`docs/sprints/`, `C6`).
   - **`repo remove` no destructivo (`C6`):** `repo remove <slug>` elimina únicamente los nodos/aristas de **Capa 1** del repositorio y la fila en `repos`, preservando los hechos de Capas 2 y 3 con `repo_slug = NULL` y `status = 'needs_review'` (solo se borran hechos blandos si se pasa explícitamente `--purge-soft`).
5. **Ingestor determinista de Capa 1 + señal de drift por ancestría (`I3`, `C1`–`C4`, `M5`, `§8` #2):**
   - Disparo explícito vía `skills-memory ingest [--repo <slug> | --all]` (idempotente e incremental; nunca ejecuta `git` implícitamente durante consultas de lectura).
   - **Rebase / force-push (`C2`):** antes de calcular el rango, verifica `git merge-base --is-ancestor "$last_ingested_sha" HEAD`. Si no es ancestro, registra advertencia y ejecuta re-ingesta completa del repositorio (limpiando aristas/nodos `commit` obsoletos y preservando Capas 2–3).
   - **Truncado seguro (`C1`):** si `--max-commits` (default `500`) trunca el rango, `repos.last_ingested_sha` avanza al **último commit efectivamente procesado** (nunca a `HEAD`) y reporta estado `incomplete` para continuar en la siguiente invocación sin gaps silenciosos.
   - **Renames, deletes y merges (`C4`, `M5`):** recorre `git log --reverse --first-parent -m --name-status -M`:
     - En **delete (`D <path>`)**: marca `needs_review` los hechos `active` de Capa 2 enlazados a `file:<slug>:<path>`.
     - En **rename (`R* <old> <new>`)**: crea `file:<slug>:<new>`, registra `touches`, migra/añade arista `applies_to` hacia `file:<slug>:<new>` y marca los hechos afectados como `needs_review` para que los invariantes nunca queden huérfanos.
   - **Detección de drift por ancestría (`C3`, `I3`):**
     1. Un commit `C` que toca `file:<slug>:<path>` marca `needs_review` un hecho `active` de Capa 2 con `verified_commit = V` si y solo si: `V == ""` (sin verificar), o `V` no es alcanzable desde `HEAD`, o `V` es ancestro estricto de `C` (`git merge-base --is-ancestor V C` y `V != C`).
     2. Si un nodo `adr` cambia a estado `superado`, todos los hechos `active` de Capa 2 enlazados a ese ADR pasan automáticamente a `needs_review`.
6. **Superficie CLI completa lista para envolver en MCP (`Sprint 012`):**
   - Comandos con salida legible y `--json` determinista: `repo (add|list|remove)`, `ingest`, `remember`, `link`, `status` (marcar `active`/`needs_review`/`superseded`), `recall` (FTS5), `impact`, `context-pack` y `roadmap`.

---

## Especificaciones Técnicas

### 1. Arquitectura de Paquetes (`memory/`)

```text
memory/
  go.mod
  go.sum
  README.md
  cmd/skills-memory/
    main.go               # CLI entrypoint + flags (--db, --role, --json)
  internal/
    domain/               # Tipos (Role, Layer, NodeKind, EdgeRelation, Status) y reglas de política
    store/                # SQLite (modernc.org/sqlite), migraciones //go:embed, repos, nodes, edges, FTS5
    ingest/               # Ingestor determinista Git + docs/sprints/ + detector de drift (I3)
    query/                # Servicios de consulta con proyección por rol (recall, impact, context-pack, roadmap)
```

### 2. Esquema SQLite (`internal/store/migrations/001_init.sql`)

- **`repos`**:
  - `slug TEXT PRIMARY KEY`
  - `root_path TEXT NOT NULL`
  - `last_ingested_sha TEXT NOT NULL DEFAULT ''`
  - `created_at TEXT NOT NULL`
  - `updated_at TEXT NOT NULL`
- **`nodes`**:
  - `id TEXT PRIMARY KEY` (determinista en Capa 1: `repo:<slug>`, `file:<slug>:<rel_path>`, `commit:<slug>:<sha12>`, `adr:<slug>:<NNN>`, `pdr:<slug>:<NNN>`; UUID/ULID o slug en Capas 2–3)
  - `layer INTEGER NOT NULL CHECK (layer IN (1, 2, 3))`
  - `kind TEXT NOT NULL` — mapeo estricto por capa validado en dominio y `CHECK`:
    - Capa 1: `repo`, `file`, `commit`, `adr`, `pdr`
    - Capa 2: `invariant`, `gotcha`, `runbook`, `incident`
    - Capa 3: `contract`, `infra`, `solution`, `glossary`, `dead_end`, `roadmap_item`
  - `repo_slug TEXT REFERENCES repos(slug) ON DELETE RESTRICT` (nullable para hechos transversales de Capa 3 y preservación no destructiva en `repo remove` `C6`)
  - `title TEXT NOT NULL`
  - `body TEXT NOT NULL` *(en Capa 1 guarda únicamente metadatos mínimos como el asunto del commit o ruta/estado del ADR, máx. 240 chars, o `''` — nunca cuerpos completos de PDR/ADR ni diffs, `M2`)*
  - `source TEXT NOT NULL` (procedencia obligatoria: p. ej. `git:<sha>`, `adr:009`, `pr:3`, `session:2026-12-09`)
  - `status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'needs_review', 'superseded'))`
  - `verified_commit TEXT NOT NULL DEFAULT ''` (commit de referencia para detección de drift por ancestría en Capa 2)
  - `created_at TEXT NOT NULL`
  - `updated_at TEXT NOT NULL`
- **`edges`**:
  - `id INTEGER PRIMARY KEY AUTOINCREMENT`
  - `from_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE`
  - `to_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE`
  - `relation TEXT NOT NULL` + `layer INTEGER NOT NULL` con `CHECK` de consistencia `relation ↔ layer` (`M1`):
    - Capa 1: `touches`, `implements`, `supersedes`
    - Capa 2: `applies_to`, `contradicts`, `supersedes`
    - Capa 3: `depends_on`, `defers`, `cross_repo_contract`, `supersedes`
  - `source TEXT NOT NULL`
  - `note TEXT NOT NULL DEFAULT ''`
  - `created_at TEXT NOT NULL`
  - `UNIQUE(from_id, to_id, relation)`
- **`nodes_fts`**:
  - `CREATE VIRTUAL TABLE nodes_fts USING fts5(title, body, content='nodes', content_rowid='rowid');`
  - Triggers `nodes_ai`, `nodes_ad`, `nodes_au` manteniendo el índice sincronizado en cada escritura.

### 3. Contratos de Consulta y Proyecciones (`internal/query`)

- **`recall <query> [--repo <slug>] [--kind <kind>] [--status <status>] [--limit N]`:**
  - Ejecuta búsqueda `MATCH` sobre `nodes_fts` filtrada estrictamente por los niveles permitidos al `Role` (`architect` → solo `layer = 3`; `reviewer`/`human` → `1..3`), excluyendo `superseded` por defecto salvo `--include-superseded`, y señalizando explícitamente `needs_review`.
- **`impact <target> [--repo <slug>]`:**
  - Resuelve `<target>` (ruta relativa de archivo `file:<repo>:<path>`, ID de nodo `adr:...`, o `repo:<slug>`).
  - Para `reviewer`/`human`: devuelve en 1 estructura JSON/texto:
    1. Nodo objetivo + ADRs/PDRs y últimos `N` commits que lo tocaron (Capa 1, default `10`),
    2. Invariantes blandos, gotchas, runbooks, incidentes y contradicciones enlazadas (Capa 2, marcando `needs_review`),
    3. Contratos cross-repo y dependencias macro del repo/módulo (Capa 3).
  - Para `architect`: si `<target>` es un nodo de Capa 1 granular (`file`/`commit`), devuelve únicamente el resumen de Capa 3 del repositorio/contrato asociado (**cero** exposición de archivos/commits de Capa 1).
- **`context-pack <target> [--repo <slug>]`:**
  - Empaqueta una vista compacta lista para inyectar en prompts:
    - Para `architect`: exclusivamente Capa 3 del repositorio/tema (`contracts`, `cross_repo_contract`, `infra`, `solution`, `glossary`, `dead_end`, `roadmap_item`).
    - Para `reviewer`: bloque estructurado con `Invariantes de Capa 2` (listo para pegar en órdenes `MSx` incluso en `GO` limpio, `I2`), gotchas relevantes, ADRs relacionados y contratos cross-repo.
- **`roadmap [--repo <slug>] [--status active|needs_review|superseded]`:**
  - Lista `roadmap_item` y `dead_end` de Capa 3 con procedencia y disparador.

### 4. Secuencias Normativas

#### Secuencia A — Registro e Ingesta Incremental de Capa 1
1. `skills-memory repo add /ruta/al/repo` valida que sea un repositorio Git válido (`git rev-parse --is-inside-work-tree`), deriva el `slug` canónico y registra la fila en `repos` + nodo `repo:<slug>`.
2. `skills-memory ingest --repo <slug>` obtiene `HEAD` actual del repo; si `HEAD == last_ingested_sha`, retorna `no-op` (`0` commits nuevos) sin re-escanear.
3. En una transacción SQLite:
   - Recorre `git log --reverse --name-only` desde `last_ingested_sha..HEAD` (o historia completa si es primera ingesta, acotada por `--max-commits` opcional, default `500`), creando nodos `commit`, `file` y aristas `touches`/`implements`.
   - Parsea `docs/sprints/**/adr-*.md` y `pdr-*.md` en `HEAD`, actualizando metadatos (`status`, `supersedes`) sin duplicar cuerpos.
   - Ejecuta el detector de drift (`I3`): marca `needs_review` en hechos `active` de Capa 2 enlazados a archivos tocados por commits nuevos (cuando `verified_commit != ''` y `verified_commit != new_sha`) o a ADRs marcados `superado`.
   - Actualiza `repos.last_ingested_sha = HEAD` y confirma la transacción.

### Gates de Validación y Criterios de Aceptación

- [ ] `cd memory && CGO_ENABLED=0 go build ./cmd/skills-memory` produce un binario estático funcional sin CGO (registrar tamaño del binario en evidencia `M7`).
- [ ] `cd memory && CGO_ENABLED=0 go test ./...` pasa al 100% (gate obligatorio; `-race` opcional cuando hay CGO/gcc disponible, `M3`), incluyendo prueba explícita de FTS5 sobre `modernc.org/sqlite`.
- [ ] Enforcement de rol verificado por tests (`C5`, `C6`, `M6`): `--role` obligatorio sin default `human`; `architect` jamás ve/escribe Capa 1–2; `reviewer` lee Capas 1–3, escribe Capa 2 y re-verifica `needs_review → active`, nunca escribe Capa 3; `human` nunca muta Capa 1 y `repo remove` preserva Capas 2–3 salvo `--purge-soft`; `engineer` rechazado (`ErrForbiddenRole`).
- [ ] Ingesta incremental verificada sobre repos Git temporales (`C1`–`C4`): `--max-commits` avanza `last_ingested_sha` al último procesado (`C1`), rebase/force-push dispara re-ingesta completa (`C2`), drift por ancestría `merge-base --is-ancestor` (`C3`), renames/deletes vía `--name-status -M` migran/marcan `applies_to` (`C4`), y `Implements: PDR/ADR` + `ADR superado` funcionan idempotentemente.
- [ ] Validación real sobre `skills-agents` (`MS4`) usando DB temporal (`--db /tmp/...` eliminada al cerrar, `M4`): ingesta real de commits + `docs/sprints/`, consulta `impact` sobre `remote/poller.sh`, proyección L3-only para `architect` y L1–L3 para `reviewer`.
- [ ] Cero regresiones en las 5 suites Bash del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`) desde raíz y `/tmp`.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Scaffolding `memory/` (`go.mod`, `modernc.org/sqlite`, migración `001_init.sql` con FTS5), paquete `internal/domain` (tipos + matriz de roles/capas `I1`) y `internal/store` (SQLite WAL, CRUD `repos`/`nodes`/`edges`, FTS5) + tests Go. | Go `1.24`, `CGO_ENABLED=0` build + `go test ./...` verdes. |
| **MS2** | Paquete `internal/ingest`: ingestor determinista incremental de Git (`commits`, `files`, `touches`, `Implements: PDR/ADR`), parser de metadatos `docs/sprints/**/adr-*.md` y `pdr-*.md`, y detector automático de drift → `needs_review` (`I3`) + tests sociables con repos Git temporales. | `MS1` certificado y commiteado. |
| **MS3** | Paquete `internal/query` (`recall`, `impact`, `context-pack`, `roadmap` con proyecciones estrictas por rol) y CLI `cmd/skills-memory` (`repo`, `ingest`, `remember`, `link`, `status`, `recall`, `impact`, `context-pack`, `roadmap`, `--json`, `--role`) + tests E2E del binario. | `MS2` certificado y commiteado. |
| **MS4** | Validación real sobre `skills-agents` (ingesta real + `impact remote/poller.sh` + proyecciones `architect` vs `reviewer`), `memory/README.md` (frontera de ownership y uso opt-in), no regresión de las 5 suites Bash y cierre de `ADR-011`. | `MS3` certificado y commiteado. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| `mattn/go-sqlite3` (CGO) | Rechazada (`M2`) | Requiere compilador C/CGO y rompe la simplicidad de binario estático puro; `modernc.org/sqlite` entrega binario estático `CGO_ENABLED=0` con FTS5 incluido. |
| Ingesta automática implícita dentro de cada `impact`/`context-pack` | Rechazada | Acopla lecturas rápidas a I/O de Git/disco y puede sorprender con mutaciones de estado en una consulta; `skills-memory ingest` explícito (y reutilizable en hooks/MCP `ingest`) mantiene el modelo predecible. |
| Exponer el MCP ya en `Sprint 011` | Pospuesta | Separar núcleo/esquema/ingestor/CLI (`011`) del transporte MCP stdio (`012`) permite validar el modelo de datos y proyecciones con tests deterministas antes de acoplar clientes MCP. |
| Guardar el contenido completo de los PDR/ADR dentro de SQLite | Rechazada (`RF-01`) | Crearía una segunda fuente de verdad que diverge de `docs/sprints/`; la DB guarda solo metadatos, aristas y la capa blanda con procedencia. |

---

## Consecuencias

**Positivas:**
- Primer módulo Go compilado como binario estático aislado (`memory/`) sin contaminar `install.sh` ni las 5 suites Bash del repositorio.
- Base relacional tipada + FTS5 + drift automático lista para exponerse por MCP stdio en `Sprint 012` sin reescribir lógica de dominio.

**Negativas o restricciones:**
- Introduce un segundo toolchain opcional (Go `1.24+`) exclusivamente para quien decida compilar/usar `memory/`.
- El driver pure-Go `modernc.org/sqlite` produce un binario estático de ~15–20 MB (`M7`, trade-off aceptado para evitar CGO en *personal-first*).
- En `Sprint 011` la interacción es por CLI (`skills-memory`); los agentes la consumirán vía MCP a partir de `Sprint 012`–`013`.

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/` | Nuevo (`MS1`–`MS4`) — subpaquete Go aislado (`go.mod`, `cmd/skills-memory`, `internal/domain`, `internal/store`, `internal/ingest`, `internal/query`, `memory/README.md`) |

---

## Historial de revisión

- **2026-12-09 — `Arquitecto`**: `v0` inicial alineado a `pdr-memoria-arquitectonica-mcp.md` (`v2`) con Go `1.24` + `modernc.org/sqlite` (FTS5, `CGO_ENABLED=0`), esquema de 3 capas, enforcement de rol en dominio, ingestor incremental + drift `I3` y plan `MS1`–`MS4`.
- **2026-12-09 — `Revisor Técnico`**: `v0` — `Aprobado con condiciones` (`.minisprints/pdr-011-review.md`): `C1`–`C6` (truncado `--max-commits`, rebase/force-push, drift por ancestría, renames/deletes `--name-status -M`, `--role` sin default `human`, autoridad `human` sobre Capa 1 + `repo remove` no destructivo) y `M1`–`M7`.
- **2026-12-09 — `Arquitecto`**: `v1` (`aprobado`) — integración completa de `C1`–`C6` y `M1`–`M7` in-place; apertura de `ADR-011` y emisión de `MS1`.
