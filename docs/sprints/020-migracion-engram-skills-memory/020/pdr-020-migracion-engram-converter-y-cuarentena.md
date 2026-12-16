# PDR Técnico — Sprint 020: Converter *One-Off* Engram → `Snapshot JSON v1`, Cuarentena, Scrub y Promoción por ADRs

> **Tipo de documento:** PDR Técnico de Sprint
> **Estado:** `aprobado` — v1 sellada (`Aprobado limpio` por `@Revisor Técnico`)
> **Fecha de creación:** 2026-12-16
> **Última actualización:** 2026-12-16
> **PDR Funcional padre:** [`pdr-migracion-engram-skills-memory.md`](../pdr-migracion-engram-skills-memory.md) (`aprobado`, v2)
> **ADR objetivo:** [`adr-020-migracion-engram-converter-y-cuarentena.md`](adr-020-migracion-engram-converter-y-cuarentena.md) (`en implementación`)

---

## 1. Objetivo del Sprint 020

Implementar la herramienta *one-off* en Go (`memory/internal/engrammigrate` + `memory/cmd/engram-migrate`) que transforma un dump JSON de `engram export` (`version 0.2.0`) en:
1. Un **`Snapshot JSON v1`** determinista y válido (solo Capa 2 y Capa 3, `ref_only: false`, slugs `owner/repo` verificados, relaciones soportadas mapeadas como `SnapshotEdge`, `0` secretos/PII, validado contra `portable.ValidateSnapshot`), listo para `skills-memory --role human import`.
2. Un **reporte de cuarentena** (`quarantine.md`, ordenado determinísticamente y scrubbeado, permisos `0600`) con las observations de `gentle-ai-engram` y toda observation que dispare una regla determinista de ambigüedad.
3. Un **reporte auditable JSON** (`report.json`, permisos `0600`) con `exported_at`, hash SHA-256 del export, inventario que cumple al 100% la ecuación de cuadre de observations y de relaciones, contadores de scrub (sin exponer valores) y evidencia por observation de la promoción `needs_review → active` contra ADRs en estado exacto `implementado` (**0 escaneo de código**).
4. Un subcomando **`scrub-check`** para auditar cualquier `Snapshot JSON v1` (incluido uno generado por `zmem export`) antes de subirlo a la nube en el runbook del Sprint `021`.

**Invariante de aislamiento:** el binario productivo `skills-memory`, `memory/internal/store`, `memory/internal/portable`, `memory/internal/domain`, `memory/internal/query`, `memory/internal/ui`, `memory/internal/mcp`, `memory/internal/setupmcp`, `memory/go.mod`, `install.sh` e `install-memory.sh` **no se modifican**.

---

## 2. Trazabilidad Requisito Funcional → Diseño Técnico

| Requisito padre | Decisión técnica en Sprint 020 | Módulo / Evidencia |
|---|---|---|
| **RF-01** Inventario + dos carriles + ecuación de cuadre | Lectura JSON de `engram export`, hash SHA-256 + `exported_at`, separación en `automatico`, `cuarentena`, `excluidas_session_summary` y `otras_exclusiones_reportadas`, más `quarantine.md` scrubbeado y determinista. | `engrammigrate/migrate.go` |
| **RF-02** Converter *one-off* + mapa explícito de slugs + relaciones soportadas | Mapa explícito JSON (default verificado de 4 repos + `--slug-map`); proyectos no mapeados → cuarentena (`unmapped_project`); nodos solo L2/L3; parseo de `relations` con mapeo de `supersedes` y reporte de no soportadas/omitidas sin abortar; validación con `portable.ValidateSnapshot`. | `engrammigrate/migrate.go` |
| **RF-03** `needs_review` + promoción por ADR `implementado` (0 código) | Escáner restringido exclusivamente a `<repo_root>/docs/sprints/**/adr-*.md`; parseo estricto de estado exacto `implementado`; match determinista por `ADR-NNN`/`PDR-NNN`; fallback `needs_review` + evidencia por fila. | `engrammigrate/adr_promote.go` |
| **RF-04** Scrub de secretos/PII (snapshot + cuarentena + nube) | Redacción determinista *best-effort* por patrones (RE2) antes de emitir `Snapshot JSON v1` y `quarantine.md`, reporte solo de categorías/conteos, permisos `0600`, más subcomando `scrub-check` para snapshots de `zmem export`. | `engrammigrate/scrub.go`, `cmd/engram-migrate/main.go` |
| **RF-05** Dry-run scratch + idempotencia + verificación por rol (preparación) | Test E2E sociable que convierte un fixture realista (con `relations`), ejecuta `portable.Import` (`--dry-run` + doble import idempotente `0` duplicados) y verifica proyecciones de rol mediante `query.New(st)` (`architect` solo L3, `reviewer`/`human` L1–L3) y rechazo de `engineer` vía `domain.ParseRole`. *(La verificación MCP/UI en vivo corresponde al Sprint 021).* | `cmd/engram-migrate/main_test.go` |

---

## 3. Arquitectura y Módulos Afectados

### 3.1 Archivos nuevos (único alcance de escritura)

| Archivo | Responsabilidad |
|---|---|
| `memory/internal/engrammigrate/migrate.go` | Tipos de entrada (`EngramExport`, `EngramObservation`, `EngramRelation`), mapa de slugs, clasificación determinista, mapeo de relaciones soportadas (`supersedes`), normalización de timestamps RFC3339, generación de IDs y procedencia deterministas cross-máquina, construcción y orden determinista de `portable.Snapshot`, ecuaciones de cuadre y render de `quarantine.md` / `report.json`. |
| `memory/internal/engrammigrate/scrub.go` | Motor puro de detección y redacción *best-effort* de secretos/PII compatible con RE2 (`ScrubText`, `ScanSnapshot`) con contadores por categoría y cero exposición de valores. |
| `memory/internal/engrammigrate/adr_promote.go` | Escáner documental estricto de `docs/sprints/**/adr-*.md` (0 código fuente), parser de estado exacto `implementado`, matcher determinista `observation ↔ ADR` y estructura de evidencia ordenada. |
| `memory/internal/engrammigrate/migrate_test.go` | Tests unitarios y sociables (`GIVEN/WHEN/THEN/WHY`) del núcleo de conversión (con fixture realista incluyendo `relations`), determinismo byte-a-byte, scrub (RE2 + exclusiones `@example.com`), promoción ADR, ecuaciones de cuadre y validación contra `portable.ValidateSnapshot`. |
| `memory/cmd/engram-migrate/main.go` | CLI standalone (invocada vía `cd memory && go run ./cmd/engram-migrate ...` o binario temporal fuera de `$PATH`, preservando `C1`) con subcomandos `convert` y `scrub-check`, `--dry-run`, escrituras atómicas (`0600`, dirs `0700`) y códigos de salida deterministas. |
| `memory/cmd/engram-migrate/main_test.go` | Tests CLI sociables y E2E contra `store.Open` + `portable.Import` (dry-run, import real, segunda corrida idempotente `0` duplicados) + verificación de proyecciones de rol en `query.Service` (`architect`, `reviewer`, `human`) y rechazo `engineer`, además de `scrub-check`. |

**Cero nuevas dependencias externas:** solo biblioteca estándar de Go + paquetes internos `memory/internal/domain`, `memory/internal/portable`, `memory/internal/store` y `memory/internal/query` (solo en tests E2E); `memory/go.mod` permanece intacto.

---

## 4. Contratos Técnicos Detallados

### 4.1 Contrato de entrada (`engram export` JSON `version 0.2.0`)

```go
type EngramExport struct {
    Version      string              `json:"version"`
    ExportedAt   string              `json:"exported_at"`
    Sessions     []json.RawMessage   `json:"sessions"`
    Observations []EngramObservation `json:"observations"`
    Prompts      []json.RawMessage   `json:"prompts"`
    Relations    []EngramRelation    `json:"relations"`
}

type EngramObservation struct {
    ID             int64   `json:"id"`
    SessionID      string  `json:"session_id"`
    Type           string  `json:"type"`
    Title          string  `json:"title"`
    Content        string  `json:"content"`
    Project        string  `json:"project"`
    Scope          string  `json:"scope"`
    TopicKey       string  `json:"topic_key"`
    SyncID         string  `json:"sync_id"`
    RevisionCount  int     `json:"revision_count"`
    DuplicateCount int     `json:"duplicate_count"`
    Pinned         bool    `json:"pinned"`
    ReviewAfter    string  `json:"review_after"`
    LastSeenAt     string  `json:"last_seen_at"`
    CreatedAt      string  `json:"created_at"`
    UpdatedAt      string  `json:"updated_at"`
    DeletedAt      *string `json:"deleted_at,omitempty"` // opcional defensivo; Engram 0.2.0 ya filtra borradas al exportar
}

type EngramRelation struct {
    SyncID         string  `json:"sync_id"`
    SourceID       string  `json:"source_id"`
    TargetID       string  `json:"target_id"`
    Relation       string  `json:"relation"`
    Reason         string  `json:"reason"`
    Confidence     float64 `json:"confidence"`
    JudgmentStatus string  `json:"judgment_status"`
    MarkedByActor  string  `json:"marked_by_actor"`
    MarkedByKind   string  `json:"marked_by_kind"`
    CreatedAt      string  `json:"created_at"`
    UpdatedAt      string  `json:"updated_at"`
}
```

- `Sessions` y `Prompts` se contabilizan en `report.json` (`omitted_sessions`, `omitted_prompts`) y nunca se migran (`0` sesiones, `0` prompts).
- `DeletedAt` se conserva como campo opcional defensivo (en el export real `0.2.0` de Engram las observations borradas ya no aparecen); los fixtures de tests reproducen la forma real del export (incluyendo `relations` y los campos reales de `EngramObservation`).
- Timestamps: se aceptan RFC3339 / RFC3339Nano y el formato SQLite UTC `"2006-01-02 15:04:05"` (y variantes con fracción `"2006-01-02 15:04:05.999999999"`), normalizando siempre a **`time.RFC3339` UTC** (exigido por `portable.ValidateSnapshot`). Si `updated_at` está vacío, se hereda `created_at`. Si alguno no es parseable → cuarentena (`invalid_timestamp`).

### 4.2 Mapa explícito de slugs y exclusiones previas

- **Mapa por defecto verificado** (sobrescribible vía `--slug-map <file.json>` con mapa JSON `{"engram_project": "owner/repo"}`):
  - `"sanahuja-dev-backend"` → `"sanahujadev/sanahuja-dev-backend"`
  - `"skills-agents"` → `"sanahujadev/skills-agents"`
  - `"v0-dynamo-db-admin-dashboard"` → `"sanahujadev/v0-dynamo-db-admin-dashboard"`
  - `"agentes-n8n"` → `"sanahujadev/agentes-n8n"`
- Todo valor del mapa se valida contra `^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$` al iniciar; un mapa inválido falla antes de procesar (`exit 2`).
- **Orden estricto de filtrado por observation:**
  1. Si `DeletedAt != nil && strings.TrimSpace(*DeletedAt) != ""` → `otras_exclusiones_reportadas` (`reason: "soft_deleted"`).
  2. Si `strings.ToLower(strings.TrimSpace(obs.Type)) == "session_summary"` → `excluidas_session_summary`.
  3. Si `obs.Project` no existe en el mapa de slugs (incluye `gentle-ai-engram` y vacío) → **cuarentena** (`reason: "unmapped_project"`).
  4. Si `strings.TrimSpace(obs.Title) == "" && strings.TrimSpace(obs.Content) == ""` → **cuarentena** (`reason: "missing_title_or_content"`).
  5. Si `obs.Type` no está en la tabla de mapeo determinista → **cuarentena** (`reason: "unknown_or_ambiguous_type"`).
  6. Si `created_at` o `updated_at` no son parseables → **cuarentena** (`reason: "invalid_timestamp"`).
  7. En caso contrario → **carril automático**.

### 4.3 Tabla determinista de clasificación (`Engram type → NodeKind / Layer`) y procedencia

| `obs.Type` (normalizado lowercase) | `domain.NodeKind` | `domain.Layer` (vía `domain.LayerForKind`) |
|---|---|---:|
| `architecture` | `solution` | `3` |
| `decision` | `contract` | `3` |
| `config` | `infra` | `3` |
| `pattern` | `invariant` | `2` |
| `bugfix` | `incident` | `2` |
| `discovery` | `gotcha` | `2` |
| `learning` | `gotcha` | `2` |
| `preference` | `runbook` | `2` |
| `feature`, `manual`, vacío o cualquier otro valor | *(cuarentena: `unknown_or_ambiguous_type`)* | — |

> **Nota sobre tipos no listados (`M6`):** tipos como `feature` (3 observations detectadas en el corte en `sanahuja-dev-backend`) se derivan intencionalmente a cuarentena (`unknown_or_ambiguous_type`) para revisión humana; por ello el cupo real del carril automático puede ser menor que la estimación inicial del corte (`~81`), manteniéndose 100% cuadrado por la ecuación de inventario.

- Todos los nodos emitidos tienen `RefOnly: false`, `Layer ∈ {2, 3}`, `VerifiedCommit: ""`, y `RepoSlug: &mappedSlug`.
- **Procedencia estable cross-máquina (`M3`):**
  - Si `obs.SyncID != ""`: `Source = "engram:" + strings.TrimSpace(obs.SyncID)` (estable entre PC y portátil).
  - Fallback si `obs.SyncID == ""`: `Source = fmt.Sprintf("engram:%d", obs.ID)`.
  - En `report.json` (`promotions`) y `quarantine.md` se registran ambos identificadores (`sync_id` y `local_id`) para trazabilidad cruzada.
- Si `Title` está vacío pero `Content` tiene texto, se deriva un título acotado (primera línea no vacía truncada de forma UTF-8-safe a 120 bytes) para cumplir `Title` no vacío.
- **Identidad determinista cross-máquina (idempotencia PC ↔ portátil):**
  1. Si `obs.TopicKey != ""`: `id = "engram:topic:" + slug + ":" + strings.TrimSpace(obs.TopicKey)`.
  2. Si `obs.TopicKey == ""` y `obs.SyncID != ""`: `id = "engram:sync:" + strings.TrimSpace(obs.SyncID)`.
  3. Fallback: `id = "engram:hash:" + slug + ":" + sha256Hex16(normType + "\x00" + strings.TrimSpace(title))`.
  - Si dos observations no borradas del mismo export colisionan en el mismo `id`, se conserva la de mayor `updated_at` (desempate: mayor `obs.ID`) y la desplazada se contabiliza explícitamente en `otras_exclusiones_reportadas` (`reason: "deduplicated_same_key"`).

### 4.4 Mapeo de relaciones de Engram (`RF-02`, `I1`)

El converter indexa las observations aceptadas en el carril automático mediante `sync_id → SnapshotNode` (con fallback `strconv.FormatInt(obs.ID, 10) → SnapshotNode` si una relación referenciara ID numérico) y procesa `export.Relations`:

- **Relaciones soportadas:**
  - `supersedes` → `domain.RelSupersedes`.
- **Relaciones no soportadas por `001_init.sql`:**
  - `related`, `pending`, `not_conflict`, `compatible` y cualquier otro valor → contabilizadas en `unsupported_relations` (total + desglose por tipo), **nunca abortan** la conversión.
- **Reglas de emisión para relaciones soportadas (`supersedes`):**
  1. Ambos extremos (`source_id`, `target_id`) deben resolver a nodos presentes en el carril automático del snapshot (si alguno está en cuarentena, excluido, deduplicado o ausente → `skipped_relations`, `reason: "endpoint_not_in_snapshot"`).
  2. `from_id != to_id` (si son iguales → `skipped_relations`, `reason: "self_loop"`).
  3. Ambos extremos deben compartir la misma capa `Layer ∈ {2, 3}` y pasar `domain.ValidateEdgeLayer(domain.RelSupersedes, domain.Layer(layer))` (si difieren de capa → `skipped_relations`, `reason: "layer_mismatch"`).
  4. `created_at` debe ser parseable y normalizable a `time.RFC3339` UTC (si no → `skipped_relations`, `reason: "invalid_timestamp"`).
  5. Unicidad por `(from_id, to_id, relation)` (duplicadas → `skipped_relations`, `reason: "duplicate_edge"`).
  6. Campos emitidos en `portable.SnapshotEdge`:
     - `FromID`, `ToID`, `Relation: "supersedes"`, `Layer: fromNode.Layer`.
     - `Source`: `"engram:rel:" + rel.SyncID` (fallback `"engram:rel:" + fromID + "->" + toID` si `rel.SyncID == ""`).
     - `Note`: `ScrubText(rel.Reason)` (scrubbeado).
     - `CreatedAt`: RFC3339 UTC.

### 4.5 Cabecera `Snapshot JSON v1`, orden determinista y ecuaciones de cuadre (`M1`, `I1`, `I2`)

- **Cabecera explícita de `portable.Snapshot`:**
  - `SchemaVersion: portable.SchemaVersion` (`1`)
  - `ExportedAt`: `export.ExportedAt` normalizado a `time.RFC3339` UTC (si está vacío, `time.Now().UTC().Format(time.RFC3339)`).
  - `Filters: portable.ExportFilters{Layers: []int{2, 3}, Repo: ""}`.
- **Repos del snapshot:** todos los `slug` referenciados por al menos un nodo del carril automático (`CreatedAt` = mínimo `created_at` de sus nodos, `UpdatedAt` = máximo `updated_at` de sus nodos).
- **Orden determinista total (reproducible byte-a-byte entre PC y portátil):**
  - `Snapshot.Repos`: ordenado por `Slug` ascendente.
  - `Snapshot.Nodes`: ordenado por `ID` ascendente.
  - `Snapshot.Edges`: slice no-nulo `[]portable.SnapshotEdge` ordenado por `(FromID, ToID, Relation)` ascendente.
  - `quarantine.md`: entradas ordenadas por `(Project, SyncID, LocalID)` ascendente.
  - `report.json`: `promotions` ordenado por `NodeID` ascendente; `adr_corpus` con `implemented_adrs` ordenado lexicográficamente; `skipped_relations` ordenado por `(SyncID, SourceID, TargetID, Relation)` ascendente.
- **Validación obligatoria previa a escritura:** se invoca `portable.ValidateSnapshot(&snap)`; cualquier error aborta con `exit 1` sin escribir archivo destino.
- **Ecuaciones de cuadre verificadas como invariante interno antes de retornar:**
  ```text
  total_export == automatico + cuarentena + excluidas_session_summary + otras_exclusiones_reportadas
  total_relations == mapped_relations + unsupported_relations + skipped_relations
  ```
  Si cualquiera falla, `Convert` retorna error interno (`exit 1`).

### 4.6 Motor de Scrub (`RF-04`, `I5`, `M4`)

`ScrubText(s string) (cleaned string, findings []ScrubFinding)` aplica redacción determinista *best-effort* por patrones (100% compatible con RE2 de Go, sin lookarounds) reemplazando cada coincidencia por `[REDACTED:<category>]`:

| Categoría | Patrón detectado (RE2) |
|---|---|
| `github_token` | `gh[pousr]_[A-Za-z0-9]{20,}`, `github_pat_[A-Za-z0-9_]{20,}` |
| `aws_access_key` | `AKIA[0-9A-Z]{16}` |
| `google_api_key` | `AIza[0-9A-Za-z_-]{35}` |
| `bearer_token` | `(?i)Bearer\s+[A-Za-z0-9._~+/-]{20,}=*` |
| `private_key` | `-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----` |
| `credential_url` | `https?://[^\s:/@]+:[^\s/@]+@` |
| `inline_secret` | `(?i)(password|passwd|secret|api[_-]?key|access[_-]?token)\s*[:=]\s*["']?[^\s"'` + "`" + `]{8,}["']?` |
| `email` | `[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}` *(exclusión de `@example.com` / `@example.org` aplicada en lógica Go sobre el match, no vía lookaround RE2)* |

- **Alcance y limitación declarada:** la categoría PII cubre `email`; el scrub es *best-effort* por patrones y **no sustituye** la revisión/confirmación humana obligatoria antes de subir un snapshot a la nube (`RF-07`).
- **Cobertura obligatoria:**
  1. `SnapshotNode.Title`, `SnapshotNode.Body` y `SnapshotEdge.Note` de todo el carril automático.
  2. `Title` y `Content` de toda entrada escrita en `quarantine.md`.
  3. Subcomando `engram-migrate scrub-check --in <snapshot.json>`: recorre todos los `Title`, `Body`, `Source` y `Note` de un `Snapshot JSON v1` existente (p. ej. producido por `zmem export`) y devuelve `exit 0` si hay `0` hallazgos o `exit 3` con el conteo por categoría y `node_id`/`edge` (sin imprimir ningún secreto) si detecta posibles fugas.
- **Invariante de privacidad:** ningún log, `report.json` ni `quarantine.md` imprime jamás el texto literal de un secreto detectado.

### 4.7 Promoción determinista `needs_review → active` por ADRs `implementado` (`RF-03`, `I3`)

- **Escaneo estrictamente acotado:** dado un mapa opcional `--repo-root <slug>=<local_dir>` (repetible):
  - Solo se recorre `<local_dir>/docs/sprints/` buscando archivos regulares cuyo nombre base empiece por `adr-` y termine en `.md` (case-insensitive), cubriendo tanto `docs/sprints/<NNN>/adr-*.md` como `docs/sprints/implementados/.../adr-*.md` y `docs/sprints/<iniciativa>/<NNN>/adr-*.md`.
  - **Cero lectura fuera de `docs/sprints/**/adr-*.md`** (nunca lee código fuente ni otros directorios).
- **Parseo estricto de estado `implementado`:**
  - Lee las primeras 60 líneas del ADR buscando la cabecera/tabla de estado (`Estado`):
    - Formato tabla Markdown: `|\s*\*\*Estado\*\*\s*\|\s*([^|]+)\|`
    - Formato cita/lista: `(?i)^\s*(?:>\s*)?(?:\*\*)?Estado(?:\*\*)?\s*:\s*(.+)$`
  - Normaliza quitando backticks, asteriscos y espacios; solo se acepta coincidencia **exacta** case-insensitive con `"implementado"` (se descartan `"vigente"`, `"aprobado"`, `"en implementación"`, `"borrador"`, `"en revisión"`, etc.).
- **Regla determinista de respaldo (`observation ↔ ADR implementado`):**
  - Para cada ADR en estado exacto `implementado`, se extrae su número de sprint/ADR `NNN` (ej. `adr-014-...md` o `adr-s001-...md` → identificadores normalizados `ADR-014`, `PDR-014`, `ADR-S001`, `PDR-S001`, sin ceros a la izquierda para tolerar `ADR-7` / `ADR-007`).
  - Una observation del carril automático de `repo_slug` se promueve a **`active`** si y solo si su `title`, `topic_key` o `content` cita explícitamente un identificador `(ADR|PDR)-S?0*<num>` que corresponde a un ADR en estado exacto **`implementado`** de ese mismo `repo_slug`.
  - Si no hay coincidencia, o si no se pasó `--repo-root` para `repo_slug`, o si el repo no tiene `docs/sprints/` (caso `sanahuja-dev-api`) o no tiene ADRs `implementado`, permanece **`needs_review`**.
- **Evidencia en `report.json`:**
  - `adr_corpus`: mapa `repo_slug → {repo_root, implemented_adrs: [rel_path...]}` (rutas ordenadas).
  - `promotions`: una fila ordenada por `node_id` por cada observation del carril automático: `{sync_id, local_id, node_id, repo_slug, status_final, adr_path, motivo}` donde `motivo` es `matched_adr_implementado` | `repo_no_local` | `repo_sin_adrs` | `sin_respaldo_adr_implementado`.

### 4.8 Interfaz CLI y ejecución *one-off* (`memory/cmd/engram-migrate`, `M4`, `M5`)

**Invocación fuera de `$PATH` (preservando `C1`):**
```text
cd memory && go run ./cmd/engram-migrate convert \
  --in <engram-export.json> \
  [--out <snapshot.json>] \
  [--report <report.json>] \
  [--quarantine <quarantine.md>] \
  [--slug-map <slug-map.json>] \
  [--repo-root <slug>=<path>]... \
  [--dry-run]

cd memory && go run ./cmd/engram-migrate scrub-check --in <snapshot.json> [--json]
```
*(También puede compilarse a un binario temporal fuera de `$PATH`; nunca se instala en `$PATH` ni modifica `install.sh`/`install-memory.sh`.)*

- **`--dry-run` en `convert`:** `--out`, `--report` y `--quarantine` son **opcionales**; ejecuta todo el pipeline (parseo, clasificación, mapeo de relaciones, scrub, promoción ADR, ecuaciones de cuadre y `portable.ValidateSnapshot`), imprime resumen en stdout y **no escribe** ningún archivo en disco. Sin `--dry-run`, los tres flags de salida son obligatorios (`exit 2` si falta alguno).
- **Escrituras atómicas y permisos restrictivos:** crea directorios padre con `0700` si no existen, escribe vía `os.CreateTemp` en `filepath.Dir(target)` + `Chmod(0600)` + `os.Rename` para `--out`, `--report` y `--quarantine`.
- **Códigos de salida:**
  - `0`: éxito (en `scrub-check`: `0` hallazgos).
  - `1`: error de I/O, JSON inválido, fallo de validación o ecuación de cuadre.
  - `2`: uso inválido / flags faltantes o `--slug-map` inválido.
  - `3`: `scrub-check` detectó al menos 1 posible secreto/PII.

---

## 5. Plan de Mini-Sprints (Sprint 020)

| MS | Alcance | Archivos | Verificación obligatoria |
|---|---|---|---|
| **MS1** | Núcleo `engrammigrate`: parseo Engram `0.2.0` (incluyendo `relations`), mapa explícito de slugs, exclusiones (`session_summary`, `deleted_at`), disparadores de cuarentena (`feature` incluido), IDs y procedencia deterministas cross-máquina (`sync_id`), mapeo de `supersedes` + reporte de relaciones no soportadas/omitidas, orden determinista + cabecera `Snapshot v1`, scrub RE2 (snapshot + cuarentena + `ScanSnapshot`), escáner ADR `implementado` (0 código) y `report.json`/`quarantine.md`. | `memory/internal/engrammigrate/{migrate.go,scrub.go,adr_promote.go,migrate_test.go}` | `go test -v ./internal/engrammigrate/...`, `go test ./...`, `go vet ./...` |
| **MS2** | CLI standalone `memory/cmd/engram-migrate` (`convert`, `scrub-check`, `--dry-run` con salidas opcionales, escrituras atómicas `0600`) + test E2E sociable convirtiendo fixture realista (con `relations`), ejecutando `portable.Import` (dry-run + doble import idempotente `0` duplicados) y verificando proyecciones de rol en `query.New(st)` (`architect` solo L3, `reviewer`/`human` L1–L3) + rechazo de `engineer` vía `domain.ParseRole`. | `memory/cmd/engram-migrate/{main.go,main_test.go}` | `go test -v ./cmd/engram-migrate/...`, `go test ./...`, `go vet ./...`, suites del repo (`test_install.sh`, `test_install_memory.sh`, `test_zpoller.sh`) |

---

## 6. Criterios de Aceptación del Sprint 020

- [ ] `engram-migrate convert` genera un `Snapshot JSON v1` determinista (cabecera `SchemaVersion`/`ExportedAt`/`Filters` y orden estable) que pasa `portable.ValidateSnapshot`, con nodos solo de Capa 2 y Capa 3 (`ref_only: false`), slugs `owner/repo` verificados y aristas `supersedes` válidas.
- [ ] Ambas ecuaciones de cuadre (`total_export` y `total_relations`) se cumplen al 100% en tests y en ejecución real; `0` prompts, `0` sesiones y `0` `session_summary` en el snapshot; las relaciones no soportadas (`related`, `pending`, `not_conflict`, `compatible`) y las omitidas por extremos ausentes/cuarentena se reportan sin abortar.
- [ ] `gentle-ai-engram`, proyectos no mapeados y observations con tipo no listado (`feature`, `manual`, etc.) o timestamps inválidos salen a `quarantine.md` **scrubbeado** (`0600`) sin entrar al snapshot.
- [ ] Scrub RE2 redacta secretos/PII en snapshot **y** en `quarantine.md` (con exclusión `@example.com`/`@example.org` en lógica Go y sin filtrar ningún valor literal en logs ni `report.json`); `scrub-check` devuelve `exit 3` con hallazgos y `exit 0` limpio.
- [ ] La promoción `needs_review → active` solo lee `docs/sprints/**/adr-*.md`, exige estado exacto `implementado` (rechazando `vigente`/`aprobado`/`en implementación`), registra evidencia por observation (`sync_id`, `local_id`, `node_id`, `status_final`, `adr_path`/`motivo`) y cae a `needs_review` ante ausencia de repo local, `docs/sprints/` o match.
- [ ] Test E2E demuestra que el snapshot generado se importa en `skills-memory` (`portable.Import` dry-run + import real + segunda corrida idempotente `inserted=0, updated=0`) y que `query.Service` aplica las proyecciones de rol (`architect` solo L3, `reviewer`/`human` L1–L3) y `domain.ParseRole("engineer")` rechaza `engineer`, sin tocar `skills-memory` ni `go.mod`.
- [ ] Todas las suites Go (`go test ./...`, `go vet ./...`) y del repositorio permanecen verdes.

---

## 7. Historial de Iteraciones

- **2026-12-16 — v0 (`Arquitecto`):** borrador técnico inicial derivado del PDR funcional `020` v2 (`aprobado`). Define paquete aislado `memory/internal/engrammigrate`, CLI standalone `memory/cmd/engram-migrate` (`convert` y `scrub-check`), mapa explícito verificado, IDs deterministas cross-máquina, motor de scrub para snapshot/cuarentena/nube y promoción determinista por ADRs `implementado` (0 código).
- **2026-12-16 — Revisión v0 (`Revisor Técnico`):** `Aprobado con condiciones` (`.minisprints/pdr-020-review.md`, `0` bloqueantes, `I1`–`I2` y `M1`–`M6`).
- **2026-12-16 — v1 (`Arquitecto`):** integradas `I1`–`I2` y `M1`–`M6`: parseo de `relations` del export `0.2.0` con mapeo de `supersedes`, validación de extremos/capa y reporte de no soportadas/omitidas con ecuación de cuadre (`I1`); verificación de proyecciones de rol desplazada a `query.Service` + `domain.ParseRole` en el E2E de MS2 (`I2`); cabecera explícita y orden determinista total en snapshot/cuarentena/reporte (`M1`); contrato de entrada alineado a la forma real `0.2.0` aclarando `deleted_at` defensivo (`M2`); procedencia cross-máquina basada en `sync_id` (`M3`); scrub RE2 con exclusión `@example.*` en Go + permisos `0600`/`0700` (`M4`); invocación *one-off* fuera de `$PATH` y salidas opcionales en `--dry-run` (`M5`); y explicitación de `feature` → cuarentena esperada (`M6`). Lista para re-auditoría de cierre.
- **2026-12-16 — Cierre v1 (`Revisor Técnico` + `Arquitecto`):** re-auditoría `Aprobado limpio` (`.minisprints/pdr-020-review.md`, `I1`–`I2` y `M1`–`M6` verificados en disco). PDR técnico sellado `aprobado`; abierto `ADR-020` y emitida orden `MS1`.
