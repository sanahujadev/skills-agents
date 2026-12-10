# PDR-014 — Portabilidad JSON de `skills-memory` (`export` / `import` sin colisiones)

> Propuesta de Decisión de Diseño. Documento previo al ADR-014.
> Creado por el agente `Arquitecto`.
> Estado: `aprobado` (`v2` — `C1`, `I1`–`I4`, `R1`–`R2` y `M1`–`M7` de `.minisprints/pdr-014-review.md` integrados; habilita `ADR-014` y `MS1`–`MS2`)
> Fecha de propuesta: 2026-12-10
> Última iteración: 2026-12-10
> Requerimientos relacionados: [`../pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.1`, `aprobado limpio`)

---

## Contexto

El PDR Funcional [`pdr-memoria-portable.md`](../pdr-memoria-portable.md) (`v2.1`, `aprobado limpio`) define tres sprints independientes (`014`–`016`) para dotar a `memory/` (`skills-memory`, `ADR-011`–`013`) de portabilidad entre máquinas, exploración visual solo lectura y ergonomía *opt-in*.

Este Sprint `014` aborda el primer bloque: **portabilidad segura e idempotente portátil ↔ PC** mediante los subcomandos `skills-memory export` y `skills-memory import`. Sobre el esquema SQLite real (`memory/internal/store/migrations/001_init.sql`), existen cuatro restricciones técnicas concretas que un volcado `.sql` crudo no resuelve de forma segura:
1. **`edges.id` (`INTEGER PRIMARY KEY AUTOINCREMENT`):** clave local por máquina; portarla causaría colisiones de PK. La identidad lógica real es `UNIQUE(from_id, to_id, relation)`.
2. **`repos.root_path` y `repos.last_ingested_sha`:** pertenecen estrictamente a la máquina local y nunca deben sobrescribirse al importar desde otro equipo.
3. **Integridad referencial (`edges.from_id / to_id REFERENCES nodes(id)`):** al exportar únicamente Capas 2 y 3 (default), una arista de Capa 2 (p. ej. `applies_to`) puede apuntar a un nodo de Capa 1 (p. ej. `file` o `adr`) aún no ingerido en la máquina destino.
4. **Tabla virtual FTS5 (`nodes_fts`):** se mantiene sincronizada por triggers `nodes_ai`/`nodes_au`; no debe exportarse ni manipularse fuera de `INSERT`/`UPDATE` sobre `nodes`.

---

## Decisión propuesta

1. **Formato canónico JSON v1 (`schema_version: 1`) implementado en `memory/internal/portable`:** `export` e `import` viven dentro del binario Go `skills-memory` usando `encoding/json` y *prepared statements* en `database/sql` (cero `.sql` crudo ejecutable, cero dependencias externas nuevas).
2. **Omisión de estado local de máquina y claves internas:** el snapshot JSON excluye `edges.id`, `nodes_fts`, `repos.root_path` y `repos.last_ingested_sha`. El orden de serialización es estrictamente determinista (`repos` por `slug`, `nodes` por `layer, id`, `edges` por `layer, from_id, to_id, relation`). `Export` opera en una transacción de solo lectura (`ReadOnly: true`, `M7`).
3. **Cierre referencial de Capa 1 (`ref_only: true`, `I2` + `R1`) y contratos cross-repo en `--repo` (`I1`):**
   - **Bicondicional estricto (`R1`, frontera `C6`/`M6`):** `ref_only == true` **si y solo si** `layer == 1` (enforced en `ValidateSnapshot`: tanto `ref_only: true` en L2/L3 como `ref_only: false` en L1 son rechazados). `export` restringe `--layers` a subconjuntos no vacíos de `{2, 3}` (pasar `1` → error de uso `exit 2`); los nodos L1 entran únicamente por cierre referencial automático con su **payload completo** real de la DB origen. En `import`, un nodo L1 (`ref_only: true`) se inserta solo si no existe en destino y **nunca** se actualiza (`UPDATE` prohibido sobre L1), preservando la exclusividad del ingestor (`domain.CanWriteNode`).
   - Cuando se filtra por `--repo <slug>`, si una arista conectada a nodos de ese repo apunta a o nace de un **nodo Capa 3 cross-repo (`repo_slug IS NULL`)**, dicho nodo L3 se incluye **completo (`ref_only: false`)** en el snapshot para preservar contratos cross-repo sin perder contexto ni romper FKs (`I1`). `filters.layers` refleja las capas solicitadas (`[2,3]`, `[2]`, `[3]`), no los nodos arrastrados por cierre referencial.
4. **Transaccionalidad estricta, `overwrite` condicional (`R2`), conflicto en aristas (`I3`) y `--dry-run`:** `import` valida el snapshot completo en memoria (`DisallowUnknownFields()`, `schema_version == 1`) antes de mutar, ejecuta el merge en una única transacción `BEGIN IMMEDIATE` (`ROLLBACK` en `--dry-run` o error), aplica `--on-conflict newest|skip|overwrite` (default `newest`; `overwrite` es **condicional** tanto en nodos como en aristas — actualiza solo si difiere algún campo mutable, prohibiendo cambiar `layer` de un nodo existente) y retorna contadores exactos (`inserted`, `updated`, `skipped`) más `unlinked_repos`.
5. **Enforcement estricto de roles alineado a `ADR-012 C5` (`C1`) e integración CLI (`I4`):** `--role` es **obligatorio sin default** tanto en `export` (`human` | `reviewer`) como en `import` (`human` únicamente). Omitir `--role` o pasar un rol prohibido (`domain.ErrForbiddenRole`) retorna **`exit 2`**. Ambos subcomandos respetan `parseArgs` (flags globales `--db`, `--role`, `--json` en cualquier posición) y soportan salida legible por defecto o máquina con `--json`.

---

## Especificaciones Técnicas

### 1. Esquema de Snapshot JSON (`schema_version: 1`) y Salida por Defecto

- **Sin migraciones SQL nuevas:** se opera íntegramente sobre `001_init.sql` (`repos`, `nodes`, `edges`, triggers `nodes_ai`/`nodes_au`).
- **Regla de ruta `--out` y escritura atómica (`M1`, `M2`):**
  - Default (sin `--out`): `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/exports/memory-export-<YYYYMMDDTHHMMSSZ>-<4hex>.json` (sufijo aleatorio de 4 dígitos hex para evitar colisiones dentro del mismo segundo).
  - Si `--out` apunta a un directorio existente **o** termina en `/`: se trata como directorio (creado con `0700` si no existe) y se genera el archivo con nombre default dentro de él.
  - En cualquier otro caso (aunque el archivo no exista todavía): se trata como ruta de archivo destino (creando directorios padres con `0700` si faltan).
  - Escritura atómica: `os.CreateTemp(destDir, ".memory-export-*.tmp")` **en el mismo directorio destino** (mismo filesystem), permisos `0600`, `Sync()`, `Close()` y `os.Rename` al destino final (limpiando el temporal en caso de error).
- **Versionado estricto (`M5`):** `import` decodifica con `dec.DisallowUnknownFields()` y exige `schema_version == 1`. Cualquier campo futuro nuevo requerirá incrementar `schema_version`.
- **Estructura JSON normativa:**

```json
{
  "schema_version": 1,
  "exported_at": "2026-12-10T10:30:00Z",
  "filters": {
    "layers": [2, 3],
    "repo": ""
  },
  "repos": [
    {
      "slug": "sanahujadev/skills-agents",
      "created_at": "2026-12-09T10:00:00Z",
      "updated_at": "2026-12-09T10:00:00Z"
    }
  ],
  "nodes": [
    {
      "id": "inv-abc123",
      "layer": 2,
      "kind": "invariant",
      "repo_slug": "sanahujadev/skills-agents",
      "title": "...",
      "body": "...",
      "source": "ADR-011",
      "status": "active",
      "verified_commit": "e2dd8f9",
      "created_at": "2026-12-09T10:00:00Z",
      "updated_at": "2026-12-09T10:00:00Z",
      "ref_only": false
    }
  ],
  "edges": [
    {
      "from_id": "inv-abc123",
      "to_id": "file:sanahujadev/skills-agents:remote/poller.sh",
      "relation": "applies_to",
      "layer": 2,
      "source": "ADR-011",
      "note": "",
      "created_at": "2026-12-09T10:00:00Z"
    }
  ]
}
```

*(Nota: `repo_slug` en `nodes` es `*string` / nullable en Go para preservar `NULL` en nodos cross-repo de Capa 3.)*

### 2. Dominio e Invariantes

- **Validación estricta de roles (`C1`, `ADR-012 C5`):**
  - `export`: `--role` obligatorio; solo `human` | `reviewer`. Ausente, `architect`, `engineer` o desconocido → `domain.ErrForbiddenRole` / error de uso → **`exit 2`**.
  - `import`: `--role` obligatorio; solo `human`. Ausente, `architect`, `reviewer`, `engineer` o desconocido → `domain.ErrForbiddenRole` / error de uso → **`exit 2`**.
- **Validación pre-transaccional del snapshot en `import` (`ValidateSnapshot`, `I2` + `R1`):**
  - `schema_version` debe ser exactamente `1`.
  - Ningún `repo.slug` vacío ni duplicado; cada `repo.slug` debe cumplir formato `^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`; timestamps RFC3339 válidos.
  - Ningún `node.id` vacío ni duplicado; `layer` ∈ `{1, 2, 3}`, `kind` válido para su `layer` (mismo dominio que `001_init.sql`), `status` ∈ `{active, needs_review, superseded}`, `strings.TrimSpace(source) != ""`, `created_at`/`updated_at` RFC3339 válidos.
  - **Invariante bicondicional `ref_only` (`I2` + `R1`):** **`node.RefOnly == (node.Layer == 1)`** es obligatorio. Se rechaza tanto `ref_only: true` en Capa 2/3 como `ref_only: false` en Capa 1 (`domain.CanWriteNode` impide que `human` escriba L1 libremente).
  - Si `node.repo_slug != nil && *node.repo_slug != ""`, el slug debe existir en `snapshot.Repos` o ya existir en la DB destino (verificado antes de insertar nodos).
  - Ninguna arista con `from_id`, `to_id`, `relation` o `source` vacíos; `relation` válida para su `layer`; `created_at` RFC3339 válido; tanto `from_id` como `to_id` deben existir en `snapshot.Nodes` o en la DB destino (verificado dentro de la transacción antes de insertar aristas; `O(E)` queries aceptable en v1, `M6`).
- **Reglas deterministas de merge en `import`:**
  1. **`repos`:**
     - Si `slug` ya existe en destino → **no-op** (`Repos.Skipped++`; `root_path` y `last_ingested_sha` intactos).
     - Si `slug` no existe → `INSERT INTO repos (slug, root_path, last_ingested_sha, created_at, updated_at) VALUES (?, '', '', ?, ?)` (`Repos.Inserted++`) y añadir `slug` a `UnlinkedRepos`.
  2. **`nodes` (`R1` + `R2`):**
     - Si `id` no existe en destino → `INSERT` completo (`Nodes.Inserted++`; `nodes_ai` actualiza `nodes_fts`).
     - Si `id` ya existe y `node.Layer == 1` (`ref_only == true`) → **siempre `skip`** (`Nodes.Skipped++`; `UPDATE` prohibido sobre Capa 1).
     - Si `id` ya existe y `existing.Layer != incoming.Layer` → **error de integridad** (rollback completo; impide mutar `layer` y dejar aristas inconsistentes).
     - Si `id` ya existe (`layer` ∈ `{2, 3}`, `ref_only == false`):
       - `skip` → `Nodes.Skipped++`.
       - `overwrite` (**condicional**, `R2`) → compara campos mutables (`kind`, `repo_slug`, `title`, `body`, `source`, `status`, `verified_commit`, `updated_at`): ejecuta `UPDATE` solo si al menos uno difiere (`Nodes.Updated++`; `nodes_au` actualiza `nodes_fts`); si todos son idénticos → `Nodes.Skipped++`.
       - `newest` (default) → comparar `time.Parse(time.RFC3339, incoming.UpdatedAt)` contra el existente: `UPDATE` solo si `incoming.After(existing)`; si `<=` → `Nodes.Skipped++`.
  3. **`edges` (`I3`):**
     - En `--on-conflict skip` o `--on-conflict newest`: `INSERT INTO edges (from_id, to_id, relation, layer, source, note, created_at) VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT(from_id, to_id, relation) DO NOTHING`. (`RowsAffected() == 1` → `Edges.Inserted++`; `0` → `Edges.Skipped++`. Dado que `edges` no tiene `updated_at` en `001_init.sql`, `newest` aplica skip puro para preservar idempotencia estricta.)
     - En `--on-conflict overwrite`: si la arista no existe → `INSERT` (`Edges.Inserted++`); si ya existe y difiere `layer`, `source` o `note` → `UPDATE` (`Edges.Updated++`); si ya existe con los mismos valores → `Edges.Skipped++` (idempotente incluso en `overwrite`).
- **Idempotencia y `--dry-run` (`M3`):**
  - Importar el mismo snapshot dos veces consecutivas produce en la segunda corrida `inserted=0, updated=0, skipped=N` en todas las tablas (tanto en `newest`/`skip` como en `overwrite`) y `nodes_fts` consistente.
  - En `--dry-run`, el `ROLLBACK` deja los datos visibles (`repos`, `nodes`, `edges`, `nodes_fts`) 100% intactos (nota técnica `M3`: el contador interno `sqlite_sequence` de `AUTOINCREMENT` puede avanzar fuera de transacción y no representa datos de usuario).

### 3. Contrato CLI (`skills-memory`, `C1` + `I4`)

Ambos subcomandos se integran al parser global `parseArgs` existente de `memory/cmd/skills-memory/main.go`, aceptando flags globales (`--db <path>`, `--role <role>`, `--json`) en cualquier posición antes o después del subcomando.

| Subcomando | Flags | Salida |
|---|---|---|
| `export` | `--role <human\|reviewer>` **(obligatorio)**, `--db <path>`, `--json`, `--layers <csv>` (default `2,3`; solo subconjuntos de `{2,3}`, pasar `1` → `exit 2`, `R1`), `--repo <slug>` (opcional), `--out <path>` (opcional) | Legible por defecto (ruta escrita + conteos `repos`, `nodes`, `ref_only_nodes`, `edges`); con `--json`: objeto JSON con `path`, `schema_version`, `filters` y conteos. |
| `import` | `--role <human>` **(obligatorio)**, `--db <path>`, `--json`, `--on-conflict <newest\|skip\|overwrite>` (default `newest`), `--dry-run`, `<snapshot.json>` (posicional o `--in <path>`) | Legible por defecto (`dry_run`, contadores `inserted/updated/skipped` por tabla y sugerencia `skills-memory --role human repo add <ruta> --slug <slug>` + `ingest` para cada item de `unlinked_repos`, `M4`); con `--json`: objeto JSON estructurado con el reporte completo. |

Códigos de salida unificados con `main.go`:
- `0`: éxito.
- `1`: error de validación de snapshot, archivo no encontrado / E/S o error de SQLite.
- `2`: uso CLI inválido (flags desconocidos, falta ruta de snapshot) **o** `--role` ausente / prohibido (`domain.ErrForbiddenRole`, `C1`).

### 4. Secuencias Normativas

#### Exportación (`skills-memory --role human export --layers 2,3`)
1. Validar `--role` obligatorio (`human|reviewer`; si falta o es inválido → `exit 2`) y parsear `--layers` (subconjunto no vacío de `{2,3}` sin duplicados; cualquier otro valor como `1` → `exit 2`, `R1`).
2. Abrir transacción de solo lectura (`ReadOnly: true`, `M7`) sobre SQLite.
3. Seleccionar `nodes` filtrados por `layers` (y `repo_slug = <repo>` si se pasó `--repo`).
4. Seleccionar `edges` cuyo `from_id` **o** `to_id` pertenezca al conjunto de nodos seleccionados.
5. Resolver cierre referencial de todos los `from_id`/`to_id` presentes en `edges` que aún no estén en el conjunto de `nodes`:
   - Si el nodo referenciado es `layer == 1` → cargarlo con payload completo y marcarlo `ref_only: true` (`I2`).
   - Si se pasó `--repo <slug>` y el nodo referenciado es `layer == 3` con `repo_slug IS NULL` (contrato cross-repo) → cargarlo completo con `ref_only: false` (`I1`).
   - Si existiera otro nodo referenciado de `layer == 2/3` necesario para cerrar una arista seleccionada → cargarlo completo con `ref_only: false` para no emitir jamás aristas huérfanas.
6. Recolectar todos los `repo_slug` no nulos presentes en `nodes` y cargar sus metadatos mínimos (`slug`, `created_at`, `updated_at`) sin `root_path` ni `last_ingested_sha`.
7. Ordenar deterministamente `repos`, `nodes` y `edges`, serializar JSON con indentación de 2 espacios y escribir atómicamente en el directorio destino (`M1`, `M2`).

#### Importación (`skills-memory --role human import --on-conflict newest snapshot.json`)
1. Validar `--role` obligatorio (`human` únicamente; si falta o es otro → `exit 2`) y `--on-conflict` (`newest|skip|overwrite`).
2. Leer y decodificar `<snapshot.json>` con `DisallowUnknownFields()` y ejecutar `ValidateSnapshot` (incluyendo `ref_only => layer == 1`, `I2`).
3. Abrir transacción `BEGIN IMMEDIATE`; procesar en orden estricto `repos` → `nodes` → `edges` aplicando las reglas de merge (`I3`) y acumulando contadores.
4. Si `--dry-run` → ejecutar `ROLLBACK` y reportar contadores simulados; si no → `COMMIT` y reportar contadores reales + `unlinked_repos` con la guía `skills-memory --role human repo add <ruta> --slug <slug>` y `ingest` (`M4`).

### Gates de Migración y Dependencias

- **Cero impacto sobre `install.sh`, `skills/` y `remote/`:** `PDR-014` toca exclusivamente el subpaquete aislado `memory/`.
- **No regresión:** `go test ./...` en `memory/` y todas las suites del repositorio (`validate_skills.sh`, `test_validate_skills.sh`, `test_triad_skills.sh`, `test_install.sh`, `test_remote_poller.sh`, `memory/scripts/test_install_memory.sh`) deben pasar al 100%.

### Criterios de Aceptación

- [ ] `skills-memory --role human export` genera un JSON v1 determinista (en transacción `ReadOnly`) sin `edges.id`, sin `nodes_fts`, sin `root_path` ni `last_ingested_sha`, incluyendo nodos Capa 1 referenciados con `ref_only: true` (payload completo) y nodos Capa 3 cross-repo (`repo_slug NULL`) enlazados cuando se usa `--repo` (`I1`, `I2`), con escritura atómica en el mismo directorio (`M1`, `M2`).
- [ ] `ValidateSnapshot` rechaza `schema_version != 1`, campos desconocidos, nodos con `ref_only: true` en Capa 2/3 (`I2`) y endpoints/repos inválidos antes de mutar la DB.
- [ ] `skills-memory --role human import` preserva intactos `root_path` y `last_ingested_sha` de repos existentes, registra repos nuevos con `root_path=""` reportando el comando `repo add` en `unlinked_repos` (`M4`), resuelve conflictos según `newest|skip|overwrite` en nodos y aristas (`I3`), nunca pisa nodos Capa 1 reales con `ref_only: true`, y re-importar dos veces es 100% idempotente con FTS5 consistente.
- [ ] `--dry-run` reporta los mismos contadores que una importación real dejando las tablas visibles (`repos`, `nodes`, `edges`, `nodes_fts`) 100% intactas (`M3`).
- [ ] `--role` es obligatorio sin default en `export` e `import`; omitirlo o pasar un rol prohibido retorna **`exit 2`** (`C1`); ambos comandos respetan `--json` y flags globales en cualquier posición (`I4`).
- [ ] Todas las suites de `memory/` (`go test ./...`) y del repositorio permanecen en verde sin regresiones.

---

## Plan de Mini-Sprints (Secuencia de Implementación)

| Mini-sprint | Alcance / Objetivo breve | Dependencias / Entregables clave |
|---|---|---|
| **MS1** | Paquete `memory/internal/portable` (`Snapshot` v1, `ValidateSnapshot` incluyendo `ref_only => layer == 1`, `Export` en transacción `ReadOnly` con cierre referencial `ref_only` + L3 cross-repo en `--repo` + escritura atómica en mismo directorio, `Import` transaccional `BEGIN IMMEDIATE` con `newest\|skip\|overwrite` en nodos y aristas, `--dry-run`, preservación de `root_path` y contadores exactos) + suite sociable `memory/internal/portable/portable_test.go`. | Aprobación de `PDR-014` `v2` y apertura de `ADR-014`. |
| **MS2** | Subcomandos CLI `export` e `import` en `memory/cmd/skills-memory/main.go` (`--role` obligatorio con `exit 2`, `--json`, `parseArgs` global, ruta default `XDG_DATA_HOME/skills-agents-memory/exports/`, guía `repo add` en `unlinked_repos`) + tests CLI en `memory/cmd/skills-memory/main_test.go` + actualización de `memory/README.md`. | `MS1` completado y certificado en `ADR-014`. |

---

## Motivo y alternativas

| Alternativa | Decisión | Motivo del descarte |
|---|---|---|
| **Dump `.sql` crudo de SQLite** | Rechazada | Mezcla DDL, tablas internas FTS5, `edges.id` autoincremental y `root_path` locales; frágil para merges, escaping y contadores exactos. |
| **Default `--role human` en `export`/`import`** | Rechazada (`C1`) | Contradice `ADR-012 C5` y debilita el gate de escritura en `import`; se mantiene `--role` obligatorio + `exit 2`. |
| **Exportar siempre Capa 1 completa** | Rechazada | Infla el snapshot con miles de commits/archivos reconstruibles localmente vía `ingest`; el cierre referencial `ref_only: true` preserva todas las FKs con mínimo tamaño. |
| **Permitir `import` al rol `reviewer`** | Rechazada (`I1`) | `import` escribe Capas 2 y 3 y registra repos; según `ADR-012`, `reviewer` no tiene escritura en Capa 3. Queda restringido a `human`. |

---

## Consecuencias

**Positivas:**
- Portabilidad limpia portátil ↔ PC en 1 comando, 100% idempotente, con contadores exactos, `--dry-run`, `--json` y cero riesgo de corromper `root_path` o FTS5.
- 100% coherente con `ADR-012 C5` (roles obligatorios y `exit 2` unificado).
- Esquema versionado (`schema_version: 1`) listo para evolucionar ante futuras migraciones sin romper snapshots anteriores.

**Negativas o restricciones:**
- Un repo nuevo importado queda inicialmente con `root_path=""` hasta que el usuario lo vincule con `skills-memory --role human repo add <ruta> --slug <slug>` y corra `ingest`.
- No incluye `--format sql` (deliberadamente omitido para no mantener dos serializadores).

---

## Módulos afectados

| Módulo | Tipo de cambio |
|---|---|
| `memory/internal/portable/portable.go` | Nuevo (esquema `Snapshot` v1, validación, `Export` `ReadOnly` e `Import` transaccional) |
| `memory/internal/portable/portable_test.go` | Nuevo (tests sociables `GIVEN/WHEN/THEN/WHY` sobre SQLite real en `t.TempDir()`) |
| `memory/cmd/skills-memory/main.go` | Modificado (subcomandos `export` e `import`, `--role` obligatorio `exit 2` y `--json`) |
| `memory/cmd/skills-memory/main_test.go` | Modificado (tests CLI de `export`, `import`, `--dry-run`, `--json` y rechazo `exit 2`) |
| `memory/README.md` | Modificado (documentación de `export` e `import` y formato JSON v1) |
| `docs/sprints/014-memoria-portable/014/adr-014-portabilidad-json-export-import.md` | Nuevo (al aprobarse este PDR) |

---

## Historial de revisión

- **2026-12-10 — `Arquitecto` (v0)**: propuesta técnica inicial a partir de `pdr-memoria-portable.md` (`v2`, `aprobado limpio`) y el esquema real `memory/internal/store/migrations/001_init.sql`.
- **2026-12-10 — `Revisor Técnico` (v0)**: `Requiere revisión mayor (Rechazado)` (`.minisprints/pdr-014-review.md`) por único bloqueante `C1` (default `--role human` + `exit 1` contra `ADR-012 C5` / `exit 2`), más `I1`–`I4` y `M1`–`M7`.
- **2026-12-10 — `Arquitecto` (v1)**: integración completa de `C1` (`--role` obligatorio sin default + `exit 2` unificado y sincronización de `pdr-memoria-portable.md` `v2.1` §3.2), `I1` (inclusión de nodos L3 cross-repo en `--repo`), `I2` (`ref_only => layer == 1` y payload completo), `I3` (política de conflicto en aristas: skip en `newest`/`skip`, actualización condicional en `overwrite`), `I4` (`--json` + `parseArgs` global) y `M1`–`M7`. Lista para re-auditoría de `@Revisor Técnico`.
- **2026-12-10 — `Revisor Técnico` (v1)**: `Aprobado con condiciones` (`.minisprints/pdr-014-review.md`, Re-auditoría v1; `C1` resuelto, `I1`–`I4` y `M1`–`M7` verificados). Residuales `R1` (bicondicional `layer == 1 <=> ref_only` y `--layers` restringido a `{2,3}`) y `R2` (`overwrite` condicional en nodos).
- **2026-12-10 — `Arquitecto` (v2)**: integración de `R1`, `R2` y menores (validación de formato `repo.slug`, prohibición de mutar `layer` en `overwrite`, aclaración de `filters.layers`). Sellado `aprobado`; se abre `ADR-014` y se emite orden `MS1`.
