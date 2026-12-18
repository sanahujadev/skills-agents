# Runbook de migración Engram → `skills-memory` (`zmem`) y unificación PC ↔ portátil

> **Tipo de documento:** Runbook operativo algorítmico, repetible y copy-pasteable.
> **PDR de referencia:** [`docs/sprints/020-migracion-engram-skills-memory/021/pdr-021-verificacion-cutover-y-runbook-multi-equipo.md`](../sprints/020-migracion-engram-skills-memory/021/pdr-021-verificacion-cutover-y-runbook-multi-equipo.md) (`aprobado`, v2).
> **ADR vivo:** [`docs/sprints/020-migracion-engram-skills-memory/021/adr-021-cutover-engram-y-runbook-multi-equipo.md`](../sprints/020-migracion-engram-skills-memory/021/adr-021-cutover-engram-y-runbook-multi-equipo.md) (`en implementación`).
> **Alcance:** migración desde Engram a `skills-memory` en PC y portátil, verificación por rol/FTS5/UI/MCPs, unificación bidireccional PC ↔ portátil vía nube con `scrub-check` y confirmación humana, cutover asistido de MCP (`disable-engram`), retiro de reglas/instrucciones locales de agente y archivo seguro sin borrar `~/.engram/engram.db`.

---

## Convenciones y criterios de parada

- **Shell objetivo:** `bash` o `zsh` en Linux. Los bloques asumen que las variables y funciones del Paso 0 siguen definidas en la misma sesión de shell; si se abre otra terminal, volver a ejecutar el Paso 0.
- **Herramientas fuera de `$PATH` (C1):** nunca se asume `engram-migrate` ni `skills-memory` en `$PATH`. `engram-migrate` se ejecuta siempre con `cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate ...`; `skills-memory` se invoca por su ruta absoluta `"$SKILLS_MEMORY"`.
- **Alias interactivo:** si el alias/función `zmem` está instalado (`install-memory.sh --install-alias`), `zmem` equivale a `"$SKILLS_MEMORY"`. Este runbook usa la ruta absoluta para ser reproducible en shells no interactivas y respetar C1.
- **Valores a sustituir:** reemplazar `"poller"` (variable `TERM`) por un término real del índice y los `owner/repo` de ejemplo por los slugs que correspondan a la máquina. No ejecutar literalmente los placeholders entre `<...>`; se indican explícitamente cuando aparecen.
- **Mapeo real de esta máquina (`slug → carpeta local`):**

  | Slug GitHub | Carpeta local esperada | Requisito |
  | --- | --- | --- |
  | `sanahujadev/skills-agents` | `$HOME/dev/pro/skills-agents` | Repositorio Git |
  | `sanahujadev/v0-dynamo-db-admin-dashboard` | `$HOME/dev/pro/v0-dynamo-db-admin-dashboard` | Repositorio Git |
  | `sanahujadev/agentes-n8n` | `$HOME/dev/pro/agentes-n8n` | Repositorio Git |
  | `sanahujadev/sanahuja-dev-backend` | `$HOME/dev/pro/sanahuja-dev-api` | Repositorio Git |
  | `sanahujadev/casa-lipa-web` | `$HOME/dev/pro/casa-lipa-web` | Solo si existe como clon Git local; candidata sujeta a revisión de cuarentena |

  `repo add` exige que la ruta sea un repositorio Git (`git -C <ruta> rev-parse --is-inside-work-tree`), `--role human` y `--slug owner/repo`. Si una carpeta local no existe o no es un repositorio Git en la máquina actual, no se vincula allí; se vincula en la máquina donde sí exista el clon.
- **Criterios de parada obligatorios (Kill Criteria):** detener la migración y no importar/subir nada si ocurre cualquiera de estos casos:
  1. falla una comprobación previa (`engram`, `go`, `$SKILLS_MEMORY`, `$REPO_DIR/memory`, repositorio Git) o no se puede garantizar un backup coherente de `memory.db`;
  2. falla alguna de las dos ecuaciones de cuadre de `report.json` (`inventory.total_export` o `relations.total_relations`) o `input_sha256` no coincide con el export;
  3. `scrub-check` devuelve `exit 3` (hallazgos) o `exit 1`/`2`, o existen dudas de secretos/PII tras la revisión humana;
  4. falla la idempotencia de la segunda importación (`nodes.inserted`/`nodes.updated`/`edges.inserted`/`edges.updated` distintos de `0`);
  5. `disable-engram` falla (`exit 1` por JSON/symlink/config inválido o `exit 2` por uso/confirmación) o `setup-mcp --dry-run` reintroduce una entrada `engram`;
  6. cualquier archivo del backup WAL es inconsistente o el archivo está en uso por clientes/agentes no detenidos.

---

## Paso 0 — Prerrequisitos y variables de sesión

Ejecutar en **cada máquina** (PC y portátil) antes de cualquier paso operativo:

```bash
export REPO_DIR="$HOME/dev/pro/skills-agents"
export MIG_DIR="$HOME/.local/state/skills-agents-migration/$(hostname)-$(date -u +%Y%m%dT%H%M%SZ)"
export DB_PATH="${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/memory.db"
export SKILLS_MEMORY="${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory"
export SKILLS_MEMORY_DB="$DB_PATH"
export TERM_QUERY="poller"
umask 077
mkdir -p "$MIG_DIR" && chmod 700 "$MIG_DIR"
```

Notas:

- `export SKILLS_MEMORY_DB="$DB_PATH"` fija la base para cualquier invocación; además, todos los comandos principales de este runbook pasan explícitamente `--db "$DB_PATH"` (precedencia `--db` > `SKILLS_MEMORY_DB` > default) para evitar que un `SKILLS_MEMORY_DB` heredado del entorno haga que el backup y las operaciones apunten a bases distintas.
- `MIG_DIR` queda **fuera del árbol Git** con permisos `0700`; todos los archivos sensibles se crean con `umask 077` y se ajustan a `0600`.
- `TERM_QUERY` es un término de ejemplo para las consultas FTS5; sustituirlo por un término real del índice si se prefiere.

Comprobaciones previas (si cualquiera falla, **detenerse**):

```bash
command -v engram
command -v go
test -x "$SKILLS_MEMORY"
test -d "$REPO_DIR/memory"
git -C "$REPO_DIR" rev-parse --is-inside-work-tree
command -v jq >/dev/null || echo "ERROR: jq es obligatorio para las verificaciones JSON; instalarlo antes de continuar"
```

Funciones auxiliares reutilizables (backup WAL-safe de SQLite y mapeo local de slugs):

```bash
# Backup WAL-safe de SQLite. Uso: backup_memory_db <origen.db> <destino.bak>
# Requiere detener OpenCode, Antigravity, servidores MCP de skills-memory y cualquier `skills-memory ui`.
backup_memory_db() {
  local src="$1" dest="$2"
  umask 077
  if [ ! -f "$src" ]; then
    printf 'INFO: %s no existe todavía; no se crea backup.\n' "$src" >&2
    return 0
  fi
  rm -f "$dest" "$dest-wal" "$dest-shm"
  if command -v sqlite3 >/dev/null 2>&1; then
    # Backup consistente mediante la API de SQLite (incluye WAL confirmado).
    if ! sqlite3 "$src" ".backup '$dest'"; then
      printf 'ERROR: sqlite3 .backup falló para %s; detener la migración.\n' "$src" >&2
      return 1
    fi
    chmod 600 "$dest"
  else
    # Fallback coherente con clientes detenidos: copiar el conjunto principal + WAL/SHM.
    if ! cp -p "$src" "$dest"; then
      printf 'ERROR: no se pudo copiar %s; detener la migración.\n' "$src" >&2
      return 1
    fi
    if [ -f "$src-wal" ]; then cp -p "$src-wal" "$dest-wal" || return 1; fi
    if [ -f "$src-shm" ]; then cp -p "$src-shm" "$dest-shm" || return 1; fi
    chmod 600 "$dest" 2>/dev/null || true
    chmod 600 "$dest-wal" 2>/dev/null || true
    chmod 600 "$dest-shm" 2>/dev/null || true
  fi
  if [ ! -s "$dest" ]; then
    printf 'ERROR: el backup %s está vacío o ausente; detener la migración.\n' "$dest" >&2
    return 1
  fi
  printf 'OK: backup WAL-safe creado en %s\n' "$dest"
}

# Mapeo de slugs a carpetas locales reales de esta máquina.
local_repo_path() {
  case "$1" in
    sanahujadev/skills-agents) echo "$HOME/dev/pro/skills-agents" ;;
    sanahujadev/v0-dynamo-db-admin-dashboard) echo "$HOME/dev/pro/v0-dynamo-db-admin-dashboard" ;;
    sanahujadev/agentes-n8n) echo "$HOME/dev/pro/agentes-n8n" ;;
    sanahujadev/sanahuja-dev-backend) echo "$HOME/dev/pro/sanahuja-dev-api" ;;
    sanahujadev/casa-lipa-web) echo "$HOME/dev/pro/casa-lipa-web" ;;
    *) echo "" ;;
  esac
}

# Vincula cada unlinked_repos del reporte de import cuyo clon Git local exista en esta máquina.
bind_unlinked_repos() {
  local report="$1" slug path
  while IFS= read -r slug; do
    [ -n "$slug" ] || continue
    path="$(local_repo_path "$slug")"
    if [ -z "$path" ] || ! git -C "$path" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
      printf 'AVISO: sin clon Git local para %s en esta máquina; no se vincula aquí.\n' "$slug" >&2
      continue
    fi
    "$SKILLS_MEMORY" --db "$DB_PATH" --role human repo add "$path" --slug "$slug" || return 1
    "$SKILLS_MEMORY" --db "$DB_PATH" ingest --repo "$slug" || return 1
  done < <(jq -r '.unlinked_repos[]?' "$report")
}
```

> **Seguridad WAL:** `skills-memory` usa SQLite en modo WAL. Antes de invocar `backup_memory_db`, detener OpenCode, Antigravity, cualquier agente con MCP `skills-memory-*` abierto y cualquier instancia de `skills-memory ui` / `zmem ui` (por ejemplo, cerrar clientes y verificar con `pgrep -af 'skills-memory.* ui' || true`). Si no se puede garantizar que no hay procesos escribiendo o no se puede obtener un backup consistente, **detener la migración**. Para rollback se restaura el conjunto coherente completo (ver Paso 7).

---

## Paso 1 — Backup preventivo y export read-only de Engram

Ejecutar en cada máquina. Primero detener clientes/agentes que usen `skills-memory` y crear el backup WAL-safe de la base existente (si aún no existe, la función informa y continúa sin error):

```bash
backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.bak"
test ! -f "$DB_PATH" || test -s "$MIG_DIR/memory.db.bak"
```

Export read-only de Engram con permisos restrictivos desde el inicio (`umask 077` + `chmod 600`):

```bash
umask 077
engram export "$MIG_DIR/engram-export.json" --all
chmod 600 "$MIG_DIR/engram-export.json"
test -s "$MIG_DIR/engram-export.json"
```

Verificar que el export existe y registrar su huella; `engram export` no modifica `~/.engram/engram.db`:

```bash
ls -l "$MIG_DIR/engram-export.json"
sha256sum "$MIG_DIR/engram-export.json"
```

---

## Paso 2 — Conversión `engram-migrate convert` (dry-run, real) y revisión de cuarentena

El comando se ejecuta siempre desde `$REPO_DIR/memory` con `go run ./cmd/engram-migrate` (nunca asumiendo el binario en `$PATH`). Pasar `--repo-root` solo para repositorios clonados localmente en esta máquina; los repos no clonados o sin `docs/sprints/` (por ejemplo, `sanahuja-dev-api` / `sanahujadev/sanahuja-dev-backend`) caen automáticamente a `status_final: "needs_review"`.

### 2.1 Dry-run (sin escribir archivos)

```bash
umask 077
(cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate convert \
  --in "$MIG_DIR/engram-export.json" \
  --repo-root "sanahujadev/skills-agents=$HOME/dev/pro/skills-agents" \
  --repo-root "sanahujadev/v0-dynamo-db-admin-dashboard=$HOME/dev/pro/v0-dynamo-db-admin-dashboard" \
  --repo-root "sanahujadev/agentes-n8n=$HOME/dev/pro/agentes-n8n" \
  --repo-root "sanahujadev/sanahuja-dev-backend=$HOME/dev/pro/sanahuja-dev-api" \
  --dry-run)
```

El dry-run ejecuta el pipeline completo y muestra el resumen por contadores en `stdout` sin crear archivos ni directorios. Si el comando falla (`exit 1` o `exit 2`), **detenerse**.

### 2.2 Conversión real (Snapshot JSON v1 + reporte + cuarentena)

```bash
umask 077
(cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate convert \
  --in "$MIG_DIR/engram-export.json" \
  --repo-root "sanahujadev/skills-agents=$HOME/dev/pro/skills-agents" \
  --repo-root "sanahujadev/v0-dynamo-db-admin-dashboard=$HOME/dev/pro/v0-dynamo-db-admin-dashboard" \
  --repo-root "sanahujadev/agentes-n8n=$HOME/dev/pro/agentes-n8n" \
  --repo-root "sanahujadev/sanahuja-dev-backend=$HOME/dev/pro/sanahuja-dev-api" \
  --out "$MIG_DIR/snapshot.json" \
  --report "$MIG_DIR/report.json" \
  --quarantine "$MIG_DIR/quarantine.md")
chmod 600 "$MIG_DIR/snapshot.json" "$MIG_DIR/report.json" "$MIG_DIR/quarantine.md"
```

`convert` escribe de forma atómica con `0600` (y directorios `0700`); el `chmod` refuerza el requisito. Si el comando devuelve distinto de `0`, **detenerse**.

### 2.3 Verificación obligatoria de `report.json`

Verificar `input_sha256` contra el export, `exported_at`, `omitted_sessions`, `omitted_prompts`, ambas ecuaciones de cuadre (`inventory.total_export` y `relations.total_relations`), el resumen `scrub` (solo categorías/conteos, nunca valores literales) y `promotions`:

```bash
test "$(sha256sum "$MIG_DIR/engram-export.json" | awk '{print $1}')" = \
     "$(jq -r '.input_sha256' "$MIG_DIR/report.json")" && echo "OK: input_sha256 coincide"

jq -e '
  (.input_sha256 | type == "string" and length == 64) and
  (.exported_at | type == "string" and length > 0) and
  (.omitted_sessions | type == "number") and
  (.omitted_prompts | type == "number") and
  (.inventory.total_export ==
     (.inventory.automatico + .inventory.cuarentena +
      .inventory.excluidas_session_summary +
      .inventory.otras_exclusiones_reportadas)) and
  (.relations.total_relations ==
     (.relations.mapped_relations + .relations.unsupported_relations +
      .relations.skipped_relations)) and
  (.scrub.total_redactions ==
     ((.scrub.by_category // {}) | to_entries | map(.value) | add // 0)) and
  (.promotions | type == "array")
' "$MIG_DIR/report.json" >/dev/null && echo "OK: report.json cuadra"

jq '{input_sha256, exported_at, omitted_sessions, omitted_prompts, inventory, relations, scrub}' "$MIG_DIR/report.json"
jq '[.promotions[] | {sync_id, node_id, repo_slug, status_final, motivo, adr_path}] | sort_by(.node_id)' "$MIG_DIR/report.json"
```

Criterios de parada: cualquier ecuación que no cuadre, `input_sha256` distinto o falta de campos obligatorios ⇒ **detener** y no importar.

### 2.4 Revisión asistida de `quarantine.md`

```bash
less "$MIG_DIR/quarantine.md"
grep -nE 'gentle-ai-engram|unmapped_project|unknown_or_ambiguous_type|missing_title_or_content|invalid_timestamp' "$MIG_DIR/quarantine.md" || true
```

Revisión obligatoria antes de importar:

- Verificar los ítems de proyectos no mapeados (por ejemplo, `gentle-ai-engram` y candidatas como `sanahujadev/casa-lipa-web` o `sanahujadev/sanahuja-dev-backend`): decidir si se dejan fuera, si se agregan mediante curaduría posterior con `skills-memory --role human remember` (Capa 2/3) o si se re-ejecuta `convert` con un `--slug-map <json>` explícito hacia archivos nuevos.
- Revisar observaciones `feature` u otras ambiguas/desconocidas y sus títulos/contenidos redactados (nunca copiar secretos literales a chats, tickets ni commits).
- No editar manualmente `snapshot.json` ni `report.json`; cualquier cambio de mapeo debe hacerse re-ejecutando `convert` desde el export original para conservar hashes y ecuaciones.

---

## Paso 3 — Validación en scratch, importación real e idempotencia

Todos los comandos de la base principal fijan `--db "$DB_PATH"` y `SKILLS_MEMORY_DB="$DB_PATH"`; el scratch usa explícitamente su propia base temporal.

### 3.1 Validación aislada en scratch (`--dry-run`)

```bash
umask 077
"$SKILLS_MEMORY" --db "$MIG_DIR/scratch.db" --role human import --json --dry-run "$MIG_DIR/snapshot.json" \
  > "$MIG_DIR/import-scratch.json"
chmod 600 "$MIG_DIR/import-scratch.json"

jq -e --slurpfile rep "$MIG_DIR/report.json" '
  .dry_run == true and
  .nodes.inserted == $rep[0].inventory.automatico and
  .edges.inserted == $rep[0].relations.mapped_relations
' "$MIG_DIR/import-scratch.json" >/dev/null && echo "OK: scratch dry-run cuadra con report.json"

rm -f "$MIG_DIR/scratch.db" "$MIG_DIR/scratch.db-wal" "$MIG_DIR/scratch.db-shm"
```

Si el dry-run en scratch no cuadra con `report.json`, **detenerse**. (Aunque `--dry-run` hace rollback, la apertura de la base scratch puede crear el archivo; se elimina el conjunto completo `scratch.db*`.)

### 3.2 Backup pre-import, preview y carga real en `"$DB_PATH"`

Detener clientes/agentes/`skills-memory ui` antes del backup WAL-safe pre-import:

```bash
backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.pre-import.bak"
```

Preview sobre la base principal (no modifica tablas):

```bash
umask 077
"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --dry-run "$MIG_DIR/snapshot.json" \
  > "$MIG_DIR/import-dryrun-main.json"
chmod 600 "$MIG_DIR/import-dryrun-main.json"
jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-dryrun-main.json"
```

Importación real con `--on-conflict newest`:

```bash
umask 077
"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snapshot.json" \
  > "$MIG_DIR/import-report-1.json"
chmod 600 "$MIG_DIR/import-report-1.json"
jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-report-1.json"
```

### 3.3 Segunda corrida obligatoria (idempotencia)

```bash
umask 077
"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snapshot.json" \
  > "$MIG_DIR/import-report-2.json"
chmod 600 "$MIG_DIR/import-report-2.json"

jq -e '
  .dry_run == false and
  .nodes.inserted == 0 and .nodes.updated == 0 and
  .edges.inserted == 0 and .edges.updated == 0
' "$MIG_DIR/import-report-2.json" >/dev/null && echo "OK: segunda importación idempotente (0 duplicados)"
```

Si la segunda corrida no da `inserted=0, updated=0` en nodos y aristas, **detenerse** y no continuar con la unificación.

---

## Paso 4 — Vinculación obligatoria de `unlinked_repos` (`repo add` + `ingest`)

`Snapshot JSON v1` omite `root_path` y `last_ingested_sha` (ADR-014). Por eso, cada repositorio listado en `unlinked_repos` (y presente como clon Git local en esta máquina) debe vincularse antes de continuar. `repo add` exige `--role human`, `--slug owner/repo` y que la ruta sea un repositorio Git; `ingest` no requiere rol y refresca la Capa 1.

Listar los repositorios sin vincular del primer import y ejecutar la vinculación con el mapeo real de esta máquina:

```bash
jq -r '.unlinked_repos[]?' "$MIG_DIR/import-report-1.json"

bind_unlinked_repos "$MIG_DIR/import-report-1.json"
```

Equivalente explícito para un repositorio local concreto (ejemplo con `sanahujadev/agentes-n8n`; usar solo si ese slug está en `unlinked_repos` y `$HOME/dev/pro/agentes-n8n` es un repositorio Git):

```bash
"$SKILLS_MEMORY" --db "$DB_PATH" --role human repo add "$HOME/dev/pro/agentes-n8n" --slug sanahujadev/agentes-n8n
"$SKILLS_MEMORY" --db "$DB_PATH" ingest --repo sanahujadev/agentes-n8n
```

Verificar que todos los repositorios locales tienen `root_path` válido, que los `root_path` previos no fueron sobrescritos y que la Capa 1 quedó reconciliada por `ingest` (los `ref_only` de Capa 1 importados se completan/actualizan con el historial Git real):

```bash
"$SKILLS_MEMORY" --db "$DB_PATH" --role human repo list
command -v sqlite3 >/dev/null && sqlite3 "$DB_PATH" "SELECT id, layer, kind FROM nodes WHERE id LIKE 'repo:%' ORDER BY id;"
```

Criterios de parada: un `repo add` falla (porque la ruta no es repositorio Git o el slug no coincide) o un `root_path` local previamente configurado cambia de forma inesperada ⇒ corregir antes de continuar; no continuar con Paso 6/7 con `unlinked_repos` locales sin resolver.

---

## Paso 5 — Verificación en vivo por rol, FTS5, `ui` y MCPs (RF-05)

### 5.1 Proyecciones por rol y FTS5

```bash
"$SKILLS_MEMORY" --db "$DB_PATH" --role architect recall "$TERM_QUERY"
"$SKILLS_MEMORY" --db "$DB_PATH" --role reviewer recall "$TERM_QUERY"
"$SKILLS_MEMORY" --db "$DB_PATH" --role human recall "$TERM_QUERY"
"$SKILLS_MEMORY" --db "$DB_PATH" --role engineer recall "$TERM_QUERY"; rc=$?; echo "engineer exit=$rc (esperado: 2)"; test "$rc" -eq 2
```

Criterios de verificación:

- `architect` devuelve únicamente nodos de **Capa 3** (cero Capa 1/2 y cero nodos L1 `repo:<slug>`).
- `reviewer` y `human` devuelven Capas **1–3** (incluidos invariantes de Capa 2 con marcadores `needs_review` cuando corresponda).
- `engineer` falla antes de abrir la base con **`exit 2`**.
- Las consultas usan FTS5 de SQLite; repetir con otros términos reales del índice si el término inicial devuelve vacío.

### 5.2 Dashboard local de solo lectura (`ui`)

```bash
"$SKILLS_MEMORY" --db "$DB_PATH" --role human ui --port 8787
```

Abrir `http://127.0.0.1:8787`, revisar la pestaña **Needs Review**, la búsqueda FTS5 instantánea y las vistas Nodes/Edges/Repositories; detener con `Ctrl+C`. `ui` es solo lectura, se enlaza a `127.0.0.1`, requiere base existente y `--role human`; no acepta `--json`.

### 5.3 Verificación de MCPs en OpenCode y Antigravity

Con OpenCode y Antigravity abiertos y los MCPs `skills-memory-architect` y `skills-memory-reviewer` conectados:

1. Consultar `skills-memory-architect` (recall/búsqueda) y confirmar que solo devuelve **Capa 3**.
2. Consultar `skills-memory-reviewer` y confirmar que devuelve **Capas 1–3**, incluyendo `needs_review` cuando exista.
3. Confirmar visualmente que no aparecen entradas de tipo `prompt` ni `session_summary`.

Criterio concreto de **0 prompts / 0 `session_summary`** (no existe subcomando `prompts` en `skills-memory`; la evidencia se enlaza al export y a `report.json`):

```bash
# Recuento en el export Engram original: prompts y observaciones session_summary.
jq '[.prompts // [] | length, (.observations // [] | map(select((.type // "") | ascii_downcase == "session_summary")) | length)]' \
  "$MIG_DIR/engram-export.json"

# Reporte de conversión: prompts/sesiones omitidas y session_summary excluidas (nunca se convierten en nodos).
jq '{omitted_prompts, omitted_sessions, excluidas_session_summary: .inventory.excluidas_session_summary}' \
  "$MIG_DIR/report.json"

# Snapshot convertido: 0 nodos de tipo prompt/session_summary.
jq -e '[.nodes[] | select(.kind == "prompt" or .kind == "session_summary")] | length == 0' \
  "$MIG_DIR/snapshot.json" >/dev/null && echo "OK: snapshot sin prompts/session_summary"

# Base viva: 0 nodos de tipo prompt/session_summary.
if command -v sqlite3 >/dev/null 2>&1; then
  sqlite3 "$DB_PATH" "SELECT count(*) FROM nodes WHERE kind IN ('prompt','session_summary');"
else
  echo "AVISO: sqlite3 no disponible; los chequeos de snapshot/report.json ya confirman 0 prompts/session_summary"
fi
```

Interpretación: si el export original contiene prompts u observaciones `session_summary`, `convert` los **omite** y los contabiliza en `omitted_prompts`, `omitted_sessions` y/o `inventory.excluidas_session_summary`; el snapshot y la base viva deben quedar con `0` nodos de esos tipos. Si el snapshot o la base muestran un nodo `prompt`/`session_summary` (o el conteo de la consulta SQLite no es `0`), **detenerse**.

---

## Paso 6 — Unificación bidireccional PC ↔ portátil vía nube (RF-07)

Ejecutar los Pasos 0–5 en **ambas** máquinas antes de este paso. `import --on-conflict newest` es un merge aditivo por `updated_at`: actualiza/inserta lo más reciente y **no borra** nodos ausentes del snapshot, por lo que la convergencia requiere los dos sentidos (`PC → portátil` y `portátil → PC`).

Reglas de seguridad del canal:

- `skills-memory export` **no realiza scrub por sí mismo**: exporta todos los nodos Capa 2/3 de la base (por defecto `--layers 2,3`).
- Antes de trasladar cualquier snapshot es obligatorio ejecutar `engram-migrate scrub-check --in ...` y exigir **`exit 0`**; si devuelve `exit 3` (hallazgos) o error, **no subir** el archivo: limpiar/corregir el origen, re-exportar y repetir.
- El scrub RE2 es *best-effort*: exige **revisión y confirmación humana explícita** del archivo antes de subirlo al canal manual de nube elegido por el operador (carpeta sincronizada, almacenamiento personal, etc.). No automatizar la subida ni asumir que el archivo está libre de secretos solo por `exit 0`.
- Trasladar solo el snapshot y su archivo `.sha256`; verificar la huella en destino, volver a correr `scrub-check` en destino y crear backup WAL-safe antes de importar.

### 6.1 Sentido PC → portátil

**En PC (detener clientes/agentes antes del export si se desea una foto estable):**

```bash
umask 077
"$SKILLS_MEMORY" --db "$DB_PATH" --role human export --out "$MIG_DIR/snap-pc.json"
chmod 600 "$MIG_DIR/snap-pc.json"

if (cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate scrub-check --in "$MIG_DIR/snap-pc.json"); then
  echo "OK: scrub-check limpio (exit 0)"
else
  echo "STOP: scrub-check con hallazgos/error; NO continuar ni subir el snapshot" >&2
fi

(cd "$MIG_DIR" && sha256sum snap-pc.json > snap-pc.sha256 && chmod 600 snap-pc.sha256 && cat snap-pc.sha256)
```

**Revisión y confirmación humana obligatoria en PC:** inspeccionar `$MIG_DIR/snap-pc.json` y confirmar explícitamente que no contiene secretos/PII ni datos que no deban salir de la máquina:

```bash
read -r -p "Revisión humana completada. Escriba SUBIR para confirmar la transferencia de snap-pc.json: " CONFIRM
if [ "$CONFIRM" = "SUBIR" ]; then
  echo "Confirmado: subir $MIG_DIR/snap-pc.json y snap-pc.sha256 por el canal manual de nube elegido."
else
  echo "Cancelado: no subir el snapshot."
fi
```

Solo después de esa confirmación, subir `snap-pc.json` y `snap-pc.sha256` por el canal manual de nube elegido.

**En portátil:** colocar los archivos recibidos en el `$MIG_DIR` del portátil y ejecutar:

```bash
umask 077
chmod 600 "$MIG_DIR/snap-pc.json" "$MIG_DIR/snap-pc.sha256"
(cd "$MIG_DIR" && sha256sum -c snap-pc.sha256)

if (cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate scrub-check --in "$MIG_DIR/snap-pc.json"); then
  echo "OK: scrub-check limpio en destino (exit 0)"
else
  echo "STOP: scrub-check con hallazgos/error en destino; NO importar" >&2
fi

backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.pre-import-pc.bak"

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --dry-run "$MIG_DIR/snap-pc.json" \
  > "$MIG_DIR/import-dryrun-pc.json"
chmod 600 "$MIG_DIR/import-dryrun-pc.json"
jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-dryrun-pc.json"

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snap-pc.json" \
  > "$MIG_DIR/import-report-pc-1.json"
chmod 600 "$MIG_DIR/import-report-pc-1.json"
jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-report-pc-1.json"

bind_unlinked_repos "$MIG_DIR/import-report-pc-1.json"
"$SKILLS_MEMORY" --db "$DB_PATH" --role human repo list

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snap-pc.json" \
  > "$MIG_DIR/import-report-pc-2.json"
chmod 600 "$MIG_DIR/import-report-pc-2.json"
jq -e '
  .nodes.inserted == 0 and .nodes.updated == 0 and
  .edges.inserted == 0 and .edges.updated == 0
' "$MIG_DIR/import-report-pc-2.json" >/dev/null && echo "OK: PC->portátil idempotente (0 duplicados)"
```

Verificar en portátil que `unlinked_repos` quedó vinculado con los `root_path` locales del portátil (no sobrescritos) y que la segunda importación dio `0` duplicados. Si hay `unlinked_repos` sin clon local en el portátil, quedan pendientes de vincular en otra máquina donde exista el clon.

### 6.2 Sentido portátil → PC

**En portátil:**

```bash
umask 077
"$SKILLS_MEMORY" --db "$DB_PATH" --role human export --out "$MIG_DIR/snap-laptop.json"
chmod 600 "$MIG_DIR/snap-laptop.json"

if (cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate scrub-check --in "$MIG_DIR/snap-laptop.json"); then
  echo "OK: scrub-check limpio (exit 0)"
else
  echo "STOP: scrub-check con hallazgos/error; NO continuar ni subir el snapshot" >&2
fi

(cd "$MIG_DIR" && sha256sum snap-laptop.json > snap-laptop.sha256 && chmod 600 snap-laptop.sha256 && cat snap-laptop.sha256)
```

**Revisión y confirmación humana obligatoria en portátil:** inspeccionar `$MIG_DIR/snap-laptop.json` y confirmar explícitamente antes de subirlo:

```bash
read -r -p "Revisión humana completada. Escriba SUBIR para confirmar la transferencia de snap-laptop.json: " CONFIRM
if [ "$CONFIRM" = "SUBIR" ]; then
  echo "Confirmado: subir $MIG_DIR/snap-laptop.json y snap-laptop.sha256 por el canal manual de nube elegido."
else
  echo "Cancelado: no subir el snapshot."
fi
```

Luego subir `snap-laptop.json` y `snap-laptop.sha256` por el canal manual de nube elegido.

**En PC:** colocar los archivos recibidos en el `$MIG_DIR` del PC y ejecutar:

```bash
umask 077
chmod 600 "$MIG_DIR/snap-laptop.json" "$MIG_DIR/snap-laptop.sha256"
(cd "$MIG_DIR" && sha256sum -c snap-laptop.sha256)

if (cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate scrub-check --in "$MIG_DIR/snap-laptop.json"); then
  echo "OK: scrub-check limpio en destino (exit 0)"
else
  echo "STOP: scrub-check con hallazgos/error en destino; NO importar" >&2
fi

backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.pre-import-laptop.bak"

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --dry-run "$MIG_DIR/snap-laptop.json" \
  > "$MIG_DIR/import-dryrun-laptop.json"
chmod 600 "$MIG_DIR/import-dryrun-laptop.json"
jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-dryrun-laptop.json"

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snap-laptop.json" \
  > "$MIG_DIR/import-report-laptop-1.json"
chmod 600 "$MIG_DIR/import-report-laptop-1.json"
jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-report-laptop-1.json"

bind_unlinked_repos "$MIG_DIR/import-report-laptop-1.json"
"$SKILLS_MEMORY" --db "$DB_PATH" --role human repo list

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snap-laptop.json" \
  > "$MIG_DIR/import-report-laptop-2.json"
chmod 600 "$MIG_DIR/import-report-laptop-2.json"
jq -e '
  .nodes.inserted == 0 and .nodes.updated == 0 and
  .edges.inserted == 0 and .edges.updated == 0
' "$MIG_DIR/import-report-laptop-2.json" >/dev/null && echo "OK: portátil->PC idempotente (0 duplicados)"
```

**Convergencia:** tras ambos sentidos, verificar en PC y portátil `repo list` (cada máquina conserva sus `root_path` locales), que los nodos L2–L3 están presentes en ambos equipos y que las segundas importaciones dieron `0` insertados/actualizados en nodos y aristas. Si después de la unificación se crean hechos nuevos en algún equipo, repetir el sentido correspondiente (export → `scrub-check` → confirmación humana → transferencia → backup → dry-run → import → idempotencia). El resultado esperado es el mismo conjunto de nodos L3 para `architect` y de nodos L2–L3 para `reviewer`/`human` en ambos equipos (los nodos L1 `repo:<slug>` creados localmente por `repo add` son propios de cada máquina).

---

## Paso 7 — Cutover asistido de Engram, reglas de agente y archivo (RF-06)

### 7.1 Previsualización y aplicación de `disable-engram`

Previsualizar sin mutar (por defecto `--client all`; puede restringirse con `--client opencode|antigravity`):

```bash
(cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate disable-engram --dry-run)
```

Revisar la salida: cada cliente debe reportar `not_found`, `unchanged` o `would_update` con las claves exactas a retirar (`engram`, `gentle-ai-engram`, `gentle-ai-engram_engram`, `gentle-ai-engram_*`). Si algún resultado falla (`exit 1` por JSON inválido/`.jsonc`/contenedor no-objeto/symlink roto o `exit 2` por uso), **detenerse** y corregir el archivo antes de continuar. Sin `--dry-run` y sin `--yes` el comando se niega con `exit 2` sin tocar archivos.

Aplicar la confirmación explícita (crea backup `0600` `.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` junto al target resuelto, conserva symlinks y preserva `context7`, `skills-memory-*`, señuelos `my-engram-notes`/`engram-archive` y claves raíz; el preflight es global todo-o-nada):

```bash
(cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate disable-engram --yes)
```

Si el comando devuelve distinto de `0`, **detenerse** y no continuar hasta revisar el backup. Conservar todas las rutas `backup_path` impresas; son la fuente para rollback.

### 7.2 Verificar que `setup-mcp` no reintroduce `engram`

```bash
"$SKILLS_MEMORY" --db "$DB_PATH" --role human setup-mcp --dry-run
```

Comprobar además las claves actuales de los contenedores (sin imprimir valores sensibles; si el archivo existe):

```bash
[ -f "${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json" ] && \
  jq -r '.mcp // {} | keys[]' "${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json" || true
[ -f "$HOME/.gemini/config/mcp_config.json" ] && \
  jq -r '.mcpServers // {} | keys[]' "$HOME/.gemini/config/mcp_config.json" || true
```

Criterios: no deben quedar claves `engram`/`gentle-ai-engram*`; deben permanecer `skills-memory-architect`, `skills-memory-reviewer` y el resto de servidores previos (`context7`, señuelos). Reiniciar OpenCode/Antigravity tras los cambios de configuración.

### 7.3 Checklist de reglas e instrucciones locales de agente

Auditar y retirar/desactivar reglas o instrucciones globales locales que sigan invocando herramientas `mem_*` de Engram (ejemplo típico: `~/.gemini/config/rules/gentle-ai-02-engram-protocol.md`, o reglas equivalentes en OpenCode/Antigravity), para operar únicamente contra `skills-memory`:

```bash
grep -RInE '\bengram\b|gentle-ai-engram|engram-protocol|\bmem_(save|save_prompt|search|context|current_project|session_summary|session_start|session_end|get_observation|update|judge|compare|review|pin|unpin|suggest_topic_key|doctor|capture_passive|consolidate)\b' \
  "$HOME/.gemini" "${XDG_CONFIG_HOME:-$HOME/.config}/opencode" 2>/dev/null || true
```

Checklist:

- [ ] Revisar cada archivo listado y distinguir instrucciones de Engram de las de `skills-memory`/`skills-memory-*` (estas últimas deben conservarse).
- [ ] Hacer backup de las reglas que se retiren antes de moverlas o desactivarlas:
  ```bash
  mkdir -p "$MIG_DIR/agent-rules-backup" && chmod 700 "$MIG_DIR/agent-rules-backup"
  # Ejemplo: mover una regla de Engram al backup (usar la ruta real detectada por grep):
  # mv "$HOME/.gemini/config/rules/gentle-ai-02-engram-protocol.md" "$MIG_DIR/agent-rules-backup/"
  ```
- [ ] Retirar/desactivar las reglas que exijan `mem_*` de Engram; conservar las que documenten el protocolo de `skills-memory`.
- [ ] Reiniciar OpenCode/Antigravity y confirmar que no quedan referencias activas a herramientas `mem_*` de Engram en reglas/instrucciones globales.

### 7.4 Archivo seguro y no destrucción

- Conservar en `$MIG_DIR` (`0700`, fuera del árbol Git): `engram-export.json`, `snapshot.json`, `report.json`, `quarantine.md`, reportes de import (`import-*.json`), backups de base (`memory.db*.bak*`), archivos `.sha256` y, si se movieron, el backup de reglas de agente.
- Restringir permisos del árbol de archivo:
  ```bash
  chmod -R go-rwx "$MIG_DIR"
  ```
- Conservar también los backups de configuración de clientes `.bak.<ts>.<4hex>` creados por `disable-engram`/`setup-mcp` junto a sus targets hasta validar el cutover; no borrarlos durante la migración.
- **Nunca borrar `~/.engram/engram.db`.** El objetivo es archivo seguro y reversible, no destrucción de la base Engram original.

### 7.5 Rollback

**Configs MCP (OpenCode/Antigravity):** detener OpenCode y Antigravity; localizar el backup `.bak.<ts>.<4hex>` reportado por `disable-engram --yes` (o el más reciente si corresponde) y restaurar su contenido sobre la ruta efectiva (`config_path` o el target resuelto si era symlink), preservando el enlace y el modo del target:

```bash
# Listar backups junto a cada config (revisar las rutas reales antes de restaurar):
ls -l "${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json.bak."* "$HOME/.gemini/config/mcp_config.json.bak."* 2>/dev/null || true

# Patrón de restauración para cada cliente con backup:
# BACKUP="<ruta .bak.YYYYMMDDTHHMMSSZ.XXXX reportada por disable-engram>"
# CONFIG="${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json"   # o "$HOME/.gemini/config/mcp_config.json"
# TARGET="$(readlink -f "$CONFIG")"
# MODE="$(stat -c '%a' "$TARGET")"
# cp "$BACKUP" "$TARGET" && chmod "$MODE" "$TARGET"
```

Reiniciar los clientes y verificar que las entradas `engram` vuelven a estar presentes si se revierte el cutover.

**Base `memory.db` (restauración coherente WAL):** detener OpenCode, Antigravity, agentes con MCP `skills-memory-*` abiertos y cualquier `skills-memory ui`/`zmem ui`; luego restaurar el backup elegido (`memory.db.bak`, `memory.db.pre-import.bak`, `memory.db.pre-import-pc.bak` o `memory.db.pre-import-laptop.bak`) junto con su `-wal`/`-shm` si existen, eliminando el WAL/SHM actuales para no mezclar estados:

```bash
# Detener clientes/agentes/ui antes de restaurar. Elegir el backup y el prefijo correctos:
# BACKUP_DB="$MIG_DIR/memory.db.bak"

rm -f "$DB_PATH-wal" "$DB_PATH-shm"
cp -p "$BACKUP_DB" "$DB_PATH"
chmod 600 "$DB_PATH"
if [ -f "$BACKUP_DB-wal" ]; then cp -p "$BACKUP_DB-wal" "$DB_PATH-wal"; fi
if [ -f "$BACKUP_DB-shm" ]; then cp -p "$BACKUP_DB-shm" "$DB_PATH-shm"; fi

"$SKILLS_MEMORY" --db "$DB_PATH" --role human repo list
```

Si el backup se creó con `sqlite3 .backup`, solo existe el archivo principal `$BACKUP_DB` (sin `-wal`/`-shm`): el bloque anterior elimina el WAL/SHM actual y restaura el archivo consistente. Si se usó el fallback de copia, restaurar el conjunto completo `$BACKUP_DB` + `$BACKUP_DB-wal` + `$BACKUP_DB-shm` juntos conserva el estado WAL coherente. Recién después reiniciar clientes y agentes.

---

## Anexo — Rescate puntual de observaciones heredadas con `project="zitrojj"` (sin modificar Go)

En corridas históricas donde Engram se invocó desde `$HOME`, observaciones reales de `sanahuja-dev-backend` y `oxidize-log` quedaron grabadas con `project="zitrojj"` y caen en `quarantine.md` como `unmapped_project`.

Para incorporarlas sin tocar el código Go ni contaminar `DefaultSlugMap()`:

1. **Parchear una copia del export con `jq`** (reasigna por texto/título las de `oxidize-log` y envía el resto de `project == "zitrojj"` a `sanahuja-dev-backend`; es portable entre PCs aunque cambien los `local_id`):

```bash
cp "$MIG_DIR/engram-export.json" "$MIG_DIR/engram-export.patched.json"
chmod 600 "$MIG_DIR/engram-export.patched.json"

jq '
  .observations |= map(
    if .project == "zitrojj" then
      if ((.title + " " + .content) | test("oxidize-log|LoggerBuilder|logger\\.rs|clippy|rustfmt"; "i")) then
        .project = "oxidize-log"
      else
        .project = "sanahuja-dev-backend"
      end
    else
      .
    end
  )
' "$MIG_DIR/engram-export.json" > "$MIG_DIR/engram-export.patched.json"
```

2. **Generar un `slug-map.json` temporal incluyendo `oxidize-log`** (junto con el resto de slugs vigentes) y convertir + importar (idempotente, no duplica nodos ya importados):

```bash
cat <<'EOF' > "$MIG_DIR/slug-map-zitrojj.json"
{
  "sanahuja-dev-backend": "sanahujadev/sanahuja-dev-backend",
  "skills-agents": "sanahujadev/skills-agents",
  "v0-dynamo-db-admin-dashboard": "sanahujadev/v0-dynamo-db-admin-dashboard",
  "agentes-n8n": "sanahujadev/agentes-n8n",
  "casa-lipa-web": "sanahujadev/casa-lipa-web",
  "admin-tenant-vv": "sanahujadev/admin-tenant-vv",
  "domino-online": "sanahujadev/dominio-online",
  "dominio-online": "sanahujadev/dominio-online",
  "oxidize-log": "sanahujadev/oxidize-log"
}
EOF
chmod 600 "$MIG_DIR/slug-map-zitrojj.json"

(cd "$REPO_DIR/memory" && go run ./cmd/engram-migrate convert \
  --in "$MIG_DIR/engram-export.patched.json" \
  --slug-map "$MIG_DIR/slug-map-zitrojj.json" \
  --repo-root sanahujadev/skills-agents="$HOME/dev/pro/skills-agents" \
  --repo-root sanahujadev/v0-dynamo-db-admin-dashboard="$HOME/dev/pro/v0-dynamo-db-admin-dashboard" \
  --repo-root sanahujadev/casa-lipa-web="$HOME/dev/pro/casa-lipa-web" \
  --repo-root sanahujadev/admin-tenant-vv="$HOME/dev/pro/admin-tenant-vv" \
  --out "$MIG_DIR/snapshot-patched.json" \
  --report "$MIG_DIR/report-patched.json" \
  --quarantine "$MIG_DIR/quarantine-patched.md")

"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --dry-run "$MIG_DIR/snapshot-patched.json" | jq '{dry_run, nodes, edges, unlinked_repos}'
"$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snapshot-patched.json" | jq '{dry_run, nodes, edges, unlinked_repos}'
```

3. **Verificar `quarantine-patched.md`:** tras este paso solo deberían quedar en cuarentena los items con `unknown_or_ambiguous_type` (los 5 de `sanahuja-dev-backend` para curación/revisión manual).
