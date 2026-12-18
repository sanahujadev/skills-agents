#!/usr/bin/env bash
# Traceable, fail-fast runner for docs/runbooks/migracion-engram-zmem.md.
# Stores all artifacts, backups and logs under <repo>/backup/<host>-<ts> (gitignored).
set -Eeuo pipefail
umask 077

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"
DB_PATH="${DB_PATH:-${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/memory.db}"
SKILLS_MEMORY="${SKILLS_MEMORY:-${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory}"
TERM_QUERY="${TERM_QUERY:-poller}"
RUN_TS="$(date -u +%Y%m%dT%H%M%SZ)"
HOST_NAME="$(hostname -s 2>/dev/null || hostname || echo host)"
MIG_DIR="${MIG_DIR:-$REPO_DIR/backup/${HOST_NAME}-${RUN_TS}}"

MODE="migrate"
SYNC_LABEL="$HOST_NAME"
SNAP_FILE=""
SKIP_UI=0
NON_INTERACTIVE=0

CURRENT_STEP="init"
LOG_FILE=""
LAST_ERR_FILE=""

usage() {
  cat <<'EOF'
Usage:
  ./docs/runbooks/migracion-engram-zmem.sh [migrate] [options]
  ./docs/runbooks/migracion-engram-zmem.sh sync-export [--label <pc|laptop>] [options]
  ./docs/runbooks/migracion-engram-zmem.sh sync-import --snap <path/to/snap.json> [options]
  ./docs/runbooks/migracion-engram-zmem.sh cutover [options]

Modes:
  migrate       Run Steps 0-5 (prerequisites, WAL backup, Engram export, convert,
                report verification, quarantine review, scratch dry-run, real import,
                idempotency check, unlinked repo binding, role/FTS5/0-prompt checks).
  sync-export   Run Step 6 export side (export, scrub-check, sha256, human SUBIR gate).
  sync-import   Run Step 6 import side (sha256, scrub-check, WAL backup, dry-run,
                import, bind unlinked repos, idempotency check).
  cutover       Run Step 7 (disable-engram --dry-run, confirmation, --yes,
                setup-mcp --dry-run, config key check, local agent rules audit).

Options:
  --out-dir <dir>     Output directory (default: <repo>/backup/<host>-<utc-ts>)
  --db <path>         Target skills-memory DB path (default: XDG_DATA_HOME/.../memory.db)
  --term <query>      FTS5 verification term for Step 5 (default: poller)
  --label <name>      Snapshot label for sync-export (default: hostname)
  --snap <file>       Snapshot JSON path for sync-import (expects matching .sha256)
  --skip-ui           Skip the optional interactive Step 5.2 UI launch prompt
  --non-interactive   Skip non-destructive pauses (quarantine/UI); never bypasses
                      human confirmation gates in sync-export or cutover
  -h, --help          Show this help
EOF
}

parse_args() {
  if [ "$#" -gt 0 ]; then
    case "$1" in
      migrate|sync-export|sync-import|cutover)
        MODE="$1"
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
    esac
  fi

  while [ "$#" -gt 0 ]; do
    case "$1" in
      --out-dir)
        [ "$#" -ge 2 ] || { echo "ERROR: --out-dir requires a value" >&2; exit 2; }
        MIG_DIR="$2"
        shift 2
        ;;
      --db)
        [ "$#" -ge 2 ] || { echo "ERROR: --db requires a value" >&2; exit 2; }
        DB_PATH="$2"
        shift 2
        ;;
      --term)
        [ "$#" -ge 2 ] || { echo "ERROR: --term requires a value" >&2; exit 2; }
        TERM_QUERY="$2"
        shift 2
        ;;
      --label)
        [ "$#" -ge 2 ] || { echo "ERROR: --label requires a value" >&2; exit 2; }
        SYNC_LABEL="$2"
        shift 2
        ;;
      --snap)
        [ "$#" -ge 2 ] || { echo "ERROR: --snap requires a value" >&2; exit 2; }
        SNAP_FILE="$2"
        shift 2
        ;;
      --skip-ui)
        SKIP_UI=1
        shift
        ;;
      --non-interactive)
        NON_INTERACTIVE=1
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        echo "ERROR: unknown argument: $1" >&2
        usage >&2
        exit 2
        ;;
    esac
  done
}

# --- Logging & fail-fast error traceability ---

ts() {
  date -u +%Y-%m-%dT%H:%M:%SZ
}

log_raw() {
  local line="$1"
  printf '%s\n' "$line"
  if [ -n "$LOG_FILE" ]; then
    printf '%s\n' "$line" >> "$LOG_FILE"
  fi
}

log_step() {
  CURRENT_STEP="$1"
  log_raw ""
  log_raw "======================================================================"
  log_raw "[$(ts)] STEP: $CURRENT_STEP"
  log_raw "======================================================================"
}

log_info() {
  log_raw "[$(ts)] [INFO] [$CURRENT_STEP] $1"
}

log_ok() {
  log_raw "[$(ts)] [OK]   [$CURRENT_STEP] $1"
}

log_warn() {
  local msg="[$(ts)] [WARN] [$CURRENT_STEP] $1"
  printf '%s\n' "$msg" >&2
  if [ -n "$LOG_FILE" ]; then
    printf '%s\n' "$msg" >> "$LOG_FILE"
  fi
}

fail_now() {
  local reason="$1"
  local rc="${2:-1}"
  {
    printf '\n'
    printf '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!\n'
    printf '[%s] MIGRATION STOPPED — FAILURE DETECTED\n' "$(ts)"
    printf '  Step    : %s\n' "$CURRENT_STEP"
    printf '  Reason  : %s\n' "$reason"
    printf '  ExitCode: %s\n' "$rc"
    if [ -n "$LOG_FILE" ]; then
      printf '  TraceLog: %s\n' "$LOG_FILE"
    fi
    printf '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!\n'
  } >&2
  if [ -n "$LOG_FILE" ]; then
    printf '[%s] [FAIL] [%s] %s (exit=%s)\n' "$(ts)" "$CURRENT_STEP" "$reason" "$rc" >> "$LOG_FILE"
  fi
  exit "$rc"
}

on_err() {
  local rc=$?
  local line_no="$1"
  local cmd="$2"
  {
    printf '\n'
    printf '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!\n'
    printf '[%s] MIGRATION STOPPED — UNHANDLED ERROR\n' "$(ts)"
    printf '  Step    : %s\n' "$CURRENT_STEP"
    printf '  Line    : %s\n' "$line_no"
    printf '  Command : %s\n' "$cmd"
    printf '  ExitCode: %s\n' "$rc"
    if [ -n "$LAST_ERR_FILE" ] && [ -s "$LAST_ERR_FILE" ]; then
      printf '  LastStderr:\n'
      sed 's/^/    | /' "$LAST_ERR_FILE"
    fi
    if [ -n "$LOG_FILE" ]; then
      printf '  TraceLog: %s\n' "$LOG_FILE"
    fi
    printf '!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!\n'
  } >&2
  if [ -n "$LOG_FILE" ]; then
    printf '[%s] [FAIL] [%s] line=%s exit=%s cmd=%s\n' "$(ts)" "$CURRENT_STEP" "$line_no" "$rc" "$cmd" >> "$LOG_FILE"
  fi
  exit "$rc"
}

trap 'on_err "$LINENO" "$BASH_COMMAND"' ERR

# Run a command with full stdout/stderr traceability; fails fast with detailed output.
run_cmd() {
  local desc="$1"
  shift
  log_info "RUN: $desc"
  log_info "CMD: $*"
  : > "$LAST_ERR_FILE"
  local rc=0
  # Capture stderr to LAST_ERR_FILE while still printing both stdout and stderr to terminal + log.
  "$@" > >(tee -a "$LOG_FILE") 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2) || rc=$?
  # Allow process substitutions to flush before checking rc.
  wait || true
  if [ "$rc" -ne 0 ]; then
    fail_now "Command failed: $desc (cmd: $*)" "$rc"
  fi
  log_ok "$desc"
}

init_workspace() {
  mkdir -p "$MIG_DIR"
  chmod 700 "$MIG_DIR"
  LOG_FILE="$MIG_DIR/migration.log"
  LAST_ERR_FILE="$MIG_DIR/.last_stderr.tmp"
  : > "$LOG_FILE"
  : > "$LAST_ERR_FILE"
  chmod 600 "$LOG_FILE" "$LAST_ERR_FILE"
  export SKILLS_MEMORY_DB="$DB_PATH"
  log_info "Mode=$MODE | Host=$HOST_NAME | Repo=$REPO_DIR"
  log_info "DB_PATH=$DB_PATH"
  log_info "MIG_DIR=$MIG_DIR"
  log_info "Trace log: $LOG_FILE"
}

cleanup() {
  if [ -n "$LAST_ERR_FILE" ] && [ -f "$LAST_ERR_FILE" ]; then
    rm -f "$LAST_ERR_FILE"
  fi
}
trap cleanup EXIT

# --- Runbook helper functions ---

local_repo_path() {
  case "$1" in
    sanahujadev/skills-agents) echo "$HOME/dev/pro/skills-agents" ;;
    sanahujadev/v0-dynamo-db-admin-dashboard) echo "$HOME/dev/pro/v0-dynamo-db-admin-dashboard" ;;
    sanahujadev/agentes-n8n) echo "$HOME/dev/pro/agentes-n8n" ;;
    sanahujadev/sanahuja-dev-backend) echo "$HOME/dev/pro/sanahuja-dev-api" ;;
    sanahujadev/casa-lipa-web) echo "$HOME/dev/pro/casa-lipa-web" ;;
    sanahujadev/admin-tenant-vv) echo "$HOME/dev/pro/admin-tenant-vv" ;;
    sanahujadev/dominio-online)
      if [ -d "$HOME/dev/pro/dominio-online" ]; then
        echo "$HOME/dev/pro/dominio-online"
      else
        echo "$HOME/dev/pro/domino-online"
      fi
      ;;
    *) echo "" ;;
  esac
}

KNOWN_SLUGS=(
  "sanahujadev/skills-agents"
  "sanahujadev/v0-dynamo-db-admin-dashboard"
  "sanahujadev/agentes-n8n"
  "sanahujadev/sanahuja-dev-backend"
  "sanahujadev/casa-lipa-web"
  "sanahujadev/admin-tenant-vv"
  "sanahujadev/dominio-online"
)

build_repo_root_args() {
  REPO_ROOT_ARGS=()
  local slug path
  for slug in "${KNOWN_SLUGS[@]}"; do
    path="$(local_repo_path "$slug")"
    if [ -n "$path" ] && git -C "$path" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
      REPO_ROOT_ARGS+=(--repo-root "${slug}=${path}")
      log_info "Local Git repo detected: ${slug} -> ${path}"
    else
      log_warn "No local Git clone for ${slug} (${path:-unmapped}); omitting --repo-root"
    fi
  done
}

backup_memory_db() {
  local src="$1" dest="$2"
  umask 077
  if [ ! -f "$src" ]; then
    log_info "$src does not exist yet; skipping backup."
    return 0
  fi
  rm -f "$dest" "$dest-wal" "$dest-shm"
  if command -v sqlite3 >/dev/null 2>&1; then
    run_cmd "SQLite WAL-safe backup (.backup) -> $dest" sqlite3 "$src" ".backup '$dest'"
    chmod 600 "$dest"
  else
    log_warn "sqlite3 not found; falling back to file copy (+WAL/SHM). Ensure all clients are stopped."
    run_cmd "Copy main DB -> $dest" cp -p "$src" "$dest"
    if [ -f "$src-wal" ]; then run_cmd "Copy DB WAL" cp -p "$src-wal" "$dest-wal"; fi
    if [ -f "$src-shm" ]; then run_cmd "Copy DB SHM" cp -p "$src-shm" "$dest-shm"; fi
    chmod 600 "$dest" 2>/dev/null || true
    chmod 600 "$dest-wal" 2>/dev/null || true
    chmod 600 "$dest-shm" 2>/dev/null || true
  fi
  if [ ! -s "$dest" ]; then
    fail_now "Backup file $dest is empty or missing after backup" 1
  fi
  log_ok "WAL-safe backup verified: $dest"
}

bind_unlinked_repos() {
  local report="$1" slug path
  local count=0
  while IFS= read -r slug; do
    [ -n "$slug" ] || continue
    count=$((count + 1))
    path="$(local_repo_path "$slug")"
    if [ -z "$path" ] || ! git -C "$path" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
      log_warn "No local Git clone for unlinked repo '$slug' on this machine; skipping here."
      continue
    fi
    run_cmd "repo add $slug ($path)" "$SKILLS_MEMORY" --db "$DB_PATH" --role human repo add "$path" --slug "$slug"
    run_cmd "ingest Layer 1 for $slug" "$SKILLS_MEMORY" --db "$DB_PATH" ingest --repo "$slug"
  done < <(jq -r '.unlinked_repos[]?' "$report")
  if [ "$count" -eq 0 ]; then
    log_ok "No unlinked_repos reported in $report"
  fi
}

check_running_clients() {
  local ui_procs
  ui_procs="$(pgrep -af 'skills-memory.* ui' 2>/dev/null || true)"
  if [ -n "$ui_procs" ]; then
    log_warn "Detected running skills-memory ui processes:"
    log_warn "$ui_procs"
    fail_now "Stop skills-memory ui and MCP clients before running WAL-safe backup/migration" 1
  fi
}

# --- Steps 0-5 (Local Migration) ---

step_0_prereqs() {
  log_step "Paso 0 — Prerrequisitos y comprobaciones previas"
  local missing=0
  for bin in engram go jq sha256sum; do
    if ! command -v "$bin" >/dev/null 2>&1; then
      log_warn "Missing required binary in PATH: $bin"
      missing=1
    else
      log_ok "Found binary: $bin ($(command -v "$bin"))"
    fi
  done
  if [ "$missing" -ne 0 ]; then
    fail_now "One or more required binaries (engram, go, jq, sha256sum) are missing" 1
  fi
  if [ ! -x "$SKILLS_MEMORY" ]; then
    fail_now "skills-memory binary not found or not executable at: $SKILLS_MEMORY" 1
  fi
  log_ok "Found skills-memory binary: $SKILLS_MEMORY"
  if [ ! -d "$REPO_DIR/memory" ]; then
    fail_now "Directory not found: $REPO_DIR/memory" 1
  fi
  if ! git -C "$REPO_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    fail_now "$REPO_DIR is not a valid Git worktree" 1
  fi
  log_ok "Verified repo directory: $REPO_DIR"
  check_running_clients
}

step_1_backup_and_export() {
  log_step "Paso 1 — Backup preventivo WAL-safe y export read-only de Engram"
  backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.bak"
  if [ -f "$DB_PATH" ] && [ ! -s "$MIG_DIR/memory.db.bak" ]; then
    fail_now "DB exists at $DB_PATH but backup $MIG_DIR/memory.db.bak is empty" 1
  fi

  run_cmd "Export Engram (--all) -> $MIG_DIR/engram-export.json" \
    engram export "$MIG_DIR/engram-export.json" --all
  chmod 600 "$MIG_DIR/engram-export.json"
  if [ ! -s "$MIG_DIR/engram-export.json" ]; then
    fail_now "engram-export.json is empty or missing" 1
  fi
  run_cmd "Compute SHA-256 of engram-export.json" sha256sum "$MIG_DIR/engram-export.json"
}

step_2_convert_and_verify() {
  log_step "Paso 2 — Conversión engram-migrate convert (dry-run, real) y verificación de report.json"
  build_repo_root_args

  run_cmd "engram-migrate convert --dry-run" \
    bash -c 'cd "$1/memory" && shift && exec go run ./cmd/engram-migrate convert "$@"' _ \
    "$REPO_DIR" --in "$MIG_DIR/engram-export.json" "${REPO_ROOT_ARGS[@]}" --dry-run

  run_cmd "engram-migrate convert (real)" \
    bash -c 'cd "$1/memory" && shift && exec go run ./cmd/engram-migrate convert "$@"' _ \
    "$REPO_DIR" --in "$MIG_DIR/engram-export.json" "${REPO_ROOT_ARGS[@]}" \
    --out "$MIG_DIR/snapshot.json" \
    --report "$MIG_DIR/report.json" \
    --quarantine "$MIG_DIR/quarantine.md"

  chmod 600 "$MIG_DIR/snapshot.json" "$MIG_DIR/report.json" "$MIG_DIR/quarantine.md"

  log_info "Verifying input_sha256 against engram-export.json..."
  local export_sha report_sha
  export_sha="$(sha256sum "$MIG_DIR/engram-export.json" | awk '{print $1}')"
  report_sha="$(jq -r '.input_sha256' "$MIG_DIR/report.json")"
  if [ "$export_sha" != "$report_sha" ]; then
    fail_now "input_sha256 mismatch: export=$export_sha vs report=$report_sha" 1
  fi
  log_ok "input_sha256 matches ($export_sha)"

  log_info "Verifying report.json reconciliation equations..."
  if ! jq -e '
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
  ' "$MIG_DIR/report.json" >/dev/null; then
    fail_now "report.json reconciliation equations failed; inspect $MIG_DIR/report.json" 1
  fi
  log_ok "report.json equations passed"

  run_cmd "Display report.json summary" \
    jq '{input_sha256, exported_at, omitted_sessions, omitted_prompts, inventory, relations, scrub}' "$MIG_DIR/report.json"

  log_info "Quarantine highlights (if any):"
  grep -nE 'gentle-ai-engram|unmapped_project|unknown_or_ambiguous_type|missing_title_or_content|invalid_timestamp' \
    "$MIG_DIR/quarantine.md" 2>/dev/null | head -n 30 | tee -a "$LOG_FILE" || true

  if [ "$NON_INTERACTIVE" -eq 0 ] && [ -t 0 ]; then
    printf '\nRevisa %s si lo deseas antes de importar.\n' "$MIG_DIR/quarantine.md"
    local ans=""
    read -r -p "¿Continuar con Paso 3 (importación en scratch y DB principal)? [y/N]: " ans
    case "$ans" in
      y|Y|yes|YES|s|S|si|SI) log_ok "Human approved continuing after quarantine review" ;;
      *) fail_now "Aborted by user during Paso 2.4 quarantine review" 130 ;;
    esac
  fi
}

step_3_scratch_and_import() {
  log_step "Paso 3 — Validación en scratch, importación real e idempotencia"
  local scratch_db="$MIG_DIR/scratch.db"
  rm -f "$scratch_db" "$scratch_db-wal" "$scratch_db-shm"

  log_info "Running scratch --dry-run..."
  "$SKILLS_MEMORY" --db "$scratch_db" --role human import --json --dry-run "$MIG_DIR/snapshot.json" \
    > "$MIG_DIR/import-scratch.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/import-scratch.json"

  if ! jq -e --slurpfile rep "$MIG_DIR/report.json" '
    .dry_run == true and
    .nodes.inserted == $rep[0].inventory.automatico and
    .edges.inserted == $rep[0].relations.mapped_relations
  ' "$MIG_DIR/import-scratch.json" >/dev/null; then
    rm -f "$scratch_db" "$scratch_db-wal" "$scratch_db-shm"
    fail_now "Scratch dry-run counts do not match report.json (see $MIG_DIR/import-scratch.json)" 1
  fi
  rm -f "$scratch_db" "$scratch_db-wal" "$scratch_db-shm"
  log_ok "Scratch dry-run matches report.json"

  backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.pre-import.bak"

  log_info "Running main DB preview (--dry-run)..."
  "$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --dry-run "$MIG_DIR/snapshot.json" \
    > "$MIG_DIR/import-dryrun-main.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/import-dryrun-main.json"
  run_cmd "Main DB dry-run summary" \
    jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-dryrun-main.json"

  log_info "Running real import #1 (--on-conflict newest)..."
  "$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snapshot.json" \
    > "$MIG_DIR/import-report-1.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/import-report-1.json"
  run_cmd "Import #1 summary" \
    jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/import-report-1.json"

  log_info "Running real import #2 (idempotency check)..."
  "$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$MIG_DIR/snapshot.json" \
    > "$MIG_DIR/import-report-2.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/import-report-2.json"

  if ! jq -e '
    .dry_run == false and
    .nodes.inserted == 0 and .nodes.updated == 0 and
    .edges.inserted == 0 and .edges.updated == 0
  ' "$MIG_DIR/import-report-2.json" >/dev/null; then
    fail_now "Idempotency check failed on 2nd import (see $MIG_DIR/import-report-2.json)" 1
  fi
  log_ok "Second import is idempotent (0 inserted, 0 updated)"
}

step_4_bind_unlinked() {
  log_step "Paso 4 — Vinculación de unlinked_repos (repo add + ingest)"
  bind_unlinked_repos "$MIG_DIR/import-report-1.json"
  run_cmd "List linked repositories" "$SKILLS_MEMORY" --db "$DB_PATH" --role human repo list
  if command -v sqlite3 >/dev/null 2>&1; then
    run_cmd "Verify Layer-1 repo nodes in SQLite" \
      sqlite3 "$DB_PATH" "SELECT id, layer, kind FROM nodes WHERE id LIKE 'repo:%' ORDER BY id;"
  fi
}

step_5_verify_live() {
  log_step "Paso 5 — Verificación en vivo por rol, FTS5 y 0 prompts/session_summary"
  run_cmd "Recall as architect (Layer 3 only)" "$SKILLS_MEMORY" --db "$DB_PATH" --role architect recall "$TERM_QUERY"
  run_cmd "Recall as reviewer (Layers 1-3)" "$SKILLS_MEMORY" --db "$DB_PATH" --role reviewer recall "$TERM_QUERY"
  run_cmd "Recall as human (Layers 1-3)" "$SKILLS_MEMORY" --db "$DB_PATH" --role human recall "$TERM_QUERY"

  log_info "Verifying engineer role is rejected with exit 2..."
  local eng_rc=0
  "$SKILLS_MEMORY" --db "$DB_PATH" --role engineer recall "$TERM_QUERY" >/dev/null 2>&1 || eng_rc=$?
  if [ "$eng_rc" -ne 2 ]; then
    fail_now "Expected exit 2 for --role engineer, got exit $eng_rc" 1
  fi
  log_ok "Role engineer rejected with exit 2"

  if ! jq -e '[.nodes[] | select(.kind == "prompt" or .kind == "session_summary")] | length == 0' \
    "$MIG_DIR/snapshot.json" >/dev/null; then
    fail_now "snapshot.json contains prompt or session_summary nodes" 1
  fi
  log_ok "snapshot.json has 0 prompt/session_summary nodes"

  if command -v sqlite3 >/dev/null 2>&1; then
    local bad_count
    bad_count="$(sqlite3 "$DB_PATH" "SELECT count(*) FROM nodes WHERE kind IN ('prompt','session_summary');")"
    if [ "$bad_count" != "0" ]; then
      fail_now "Live DB contains $bad_count prompt/session_summary nodes" 1
    fi
    log_ok "Live DB has 0 prompt/session_summary nodes"
  fi

  if [ "$SKIP_UI" -eq 0 ] && [ "$NON_INTERACTIVE" -eq 0 ] && [ -t 0 ]; then
    local ui_ans=""
    read -r -p "¿Lanzar dashboard local 'skills-memory ui --port 8787' ahora? [y/N]: " ui_ans
    case "$ui_ans" in
      y|Y|yes|YES|s|S|si|SI)
        log_info "Starting local UI on http://127.0.0.1:8787 (Ctrl+C to stop)..."
        "$SKILLS_MEMORY" --db "$DB_PATH" --role human ui --port 8787 || true
        ;;
      *)
        log_info "Skipped optional UI launch."
        ;;
    esac
  fi
}

# --- Step 6 (Bidirectional Sync) ---

mode_sync_export() {
  step_0_prereqs
  log_step "Paso 6 (Export) — Exportar snapshot, scrub-check y SHA-256 (label=$SYNC_LABEL)"
  local snap="$MIG_DIR/snap-${SYNC_LABEL}.json"
  local sha="$MIG_DIR/snap-${SYNC_LABEL}.sha256"

  run_cmd "Export Layer 2/3 snapshot -> $snap" \
    "$SKILLS_MEMORY" --db "$DB_PATH" --role human export --out "$snap"
  chmod 600 "$snap"

  run_cmd "Run engram-migrate scrub-check on $snap" \
    bash -c 'cd "$1/memory" && exec go run ./cmd/engram-migrate scrub-check --in "$2"' _ "$REPO_DIR" "$snap"

  (cd "$MIG_DIR" && sha256sum "snap-${SYNC_LABEL}.json" > "snap-${SYNC_LABEL}.sha256")
  chmod 600 "$sha"
  run_cmd "Show SHA-256" cat "$sha"

  if [ -t 0 ]; then
    local confirm=""
    printf '\nInspecciona %s antes de transferirlo por tu canal manual.\n' "$snap"
    read -r -p "Escriba SUBIR para confirmar la transferencia: " confirm
    if [ "$confirm" = "SUBIR" ]; then
      log_ok "Confirmed: transfer $snap and $sha manually."
    else
      fail_now "Transfer not confirmed by human (expected SUBIR)" 130
    fi
  else
    log_warn "Non-interactive terminal: inspect $snap manually before uploading."
  fi
}

mode_sync_import() {
  if [ -z "$SNAP_FILE" ] || [ ! -f "$SNAP_FILE" ]; then
    fail_now "sync-import requires --snap <existing-file.json>" 2
  fi
  step_0_prereqs
  log_step "Paso 6 (Import) — Verificar SHA-256, scrub-check, backup, import e idempotencia"
  local snap_dir snap_base sha_file
  snap_dir="$(cd "$(dirname "$SNAP_FILE")" && pwd)"
  snap_base="$(basename "$SNAP_FILE")"
  sha_file="${SNAP_FILE%.json}.sha256"

  chmod 600 "$SNAP_FILE"
  if [ -f "$sha_file" ]; then
    chmod 600 "$sha_file"
    run_cmd "Verify SHA-256 checksum ($sha_file)" \
      bash -c 'cd "$1" && exec sha256sum -c "$2"' _ "$snap_dir" "$(basename "$sha_file")"
  else
    fail_now "Matching checksum file not found: $sha_file" 1
  fi

  run_cmd "Run engram-migrate scrub-check on destination" \
    bash -c 'cd "$1/memory" && exec go run ./cmd/engram-migrate scrub-check --in "$2"' _ "$REPO_DIR" "$SNAP_FILE"

  backup_memory_db "$DB_PATH" "$MIG_DIR/memory.db.pre-sync-import.bak"

  "$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --dry-run "$SNAP_FILE" \
    > "$MIG_DIR/sync-import-dryrun.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/sync-import-dryrun.json"
  run_cmd "Sync import dry-run summary" \
    jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/sync-import-dryrun.json"

  "$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$SNAP_FILE" \
    > "$MIG_DIR/sync-import-1.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/sync-import-1.json"
  run_cmd "Sync import #1 summary" \
    jq '{dry_run, repos, nodes, edges, unlinked_repos}' "$MIG_DIR/sync-import-1.json"

  bind_unlinked_repos "$MIG_DIR/sync-import-1.json"
  run_cmd "List repositories after sync" "$SKILLS_MEMORY" --db "$DB_PATH" --role human repo list

  "$SKILLS_MEMORY" --db "$DB_PATH" --role human import --json --on-conflict newest "$SNAP_FILE" \
    > "$MIG_DIR/sync-import-2.json" 2> >(tee -a "$LOG_FILE" "$LAST_ERR_FILE" >&2)
  chmod 600 "$MIG_DIR/sync-import-2.json"

  if ! jq -e '
    .nodes.inserted == 0 and .nodes.updated == 0 and
    .edges.inserted == 0 and .edges.updated == 0
  ' "$MIG_DIR/sync-import-2.json" >/dev/null; then
    fail_now "Sync import idempotency failed on 2nd run (see $MIG_DIR/sync-import-2.json)" 1
  fi
  log_ok "Sync import idempotent (0 duplicates) for $snap_base"
}

# --- Step 7 (Cutover) ---

mode_cutover() {
  step_0_prereqs
  log_step "Paso 7 — Cutover asistido de Engram, setup-mcp y auditoría de reglas"

  run_cmd "engram-migrate disable-engram --dry-run" \
    bash -c 'cd "$1/memory" && exec go run ./cmd/engram-migrate disable-engram --dry-run' _ "$REPO_DIR"

  if [ ! -t 0 ]; then
    fail_now "cutover requires interactive confirmation before running disable-engram --yes" 2
  fi
  local confirm=""
  read -r -p "Escriba APLICAR para ejecutar disable-engram --yes: " confirm
  if [ "$confirm" != "APLICAR" ]; then
    fail_now "Cutover cancelled by user (expected APLICAR)" 130
  fi

  run_cmd "engram-migrate disable-engram --yes" \
    bash -c 'cd "$1/memory" && exec go run ./cmd/engram-migrate disable-engram --yes' _ "$REPO_DIR"

  run_cmd "Verify setup-mcp --dry-run does not reintroduce engram" \
    "$SKILLS_MEMORY" --db "$DB_PATH" --role human setup-mcp --dry-run

  local oc_cfg="${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json"
  local ag_cfg="$HOME/.gemini/config/mcp_config.json"
  if [ -f "$oc_cfg" ]; then
    run_cmd "OpenCode MCP keys ($oc_cfg)" jq -r '.mcp // {} | keys[]' "$oc_cfg"
  fi
  if [ -f "$ag_cfg" ]; then
    run_cmd "Antigravity MCP keys ($ag_cfg)" jq -r '.mcpServers // {} | keys[]' "$ag_cfg"
  fi

  log_info "Auditing local agent rules for remaining Engram/mem_* references..."
  grep -RInE '\bengram\b|gentle-ai-engram|engram-protocol|\bmem_(save|save_prompt|search|context|current_project|session_summary|session_start|session_end|get_observation|update|judge|compare|review|pin|unpin|suggest_topic_key|doctor|capture_passive|consolidate)\b' \
    "$HOME/.gemini" "${XDG_CONFIG_HOME:-$HOME/.config}/opencode" 2>/dev/null | tee -a "$LOG_FILE" || true

  chmod -R go-rwx "$MIG_DIR"
  log_ok "Cutover complete. ~/.engram/engram.db was NOT deleted. Restart OpenCode/Antigravity."
}

main() {
  parse_args "$@"
  init_workspace
  case "$MODE" in
    migrate)
      step_0_prereqs
      step_1_backup_and_export
      step_2_convert_and_verify
      step_3_scratch_and_import
      step_4_bind_unlinked
      step_5_verify_live
      chmod -R go-rwx "$MIG_DIR"
      log_step "MIGRACIÓN LOCAL COMPLETADA (Pasos 0–5)"
      log_ok "All outputs, backups and trace log saved in: $MIG_DIR"
      ;;
    sync-export)
      mode_sync_export
      ;;
    sync-import)
      mode_sync_import
      ;;
    cutover)
      mode_cutover
      ;;
  esac
}

main "$@"
