#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(realpath -- "$(dirname -- "${BASH_SOURCE[0]}")")"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"

usage() {
  cat <<'EOF'
Usage: remote/poller.sh [--once] [--dry-run] [--strict] [--config <path>] [--help]

Runs one remote-triad tick (PDR-008 / MS2) for the repositories enabled in
remote.conf. With --dry-run it reports the work it would do without mutating
GitHub, writing data directories, cloning, or invoking the reviewer command.

Options:
  --once            Run a single tick (default behavior in Sprint 008).
  --dry-run         Report actions without any mutation or reviewer execution.
  --strict          Exit 3 if at least one PR ended in state:blocked.
  --config <path>   Config file (default: ${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf).
  -h, --help        Show this help message and exit 0.

Exit codes:
  0  Tick completed, no work pending, or another instance holds the lock.
  1  Fatal environment error (config, reviewer command, skill, tooling or auth).
  2  Invalid CLI usage.
  3  (--strict only) at least one PR ended blocked.
EOF
}

OPT_DRY_RUN=0
OPT_STRICT=0
CONFIG_PATH=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help)
      usage
      exit 0
      ;;
    --once)
      shift
      ;;
    --dry-run)
      OPT_DRY_RUN=1
      shift
      ;;
    --strict)
      OPT_STRICT=1
      shift
      ;;
    --config)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        printf 'error: --config requires a path\n' >&2
        exit 2
      fi
      CONFIG_PATH="$2"
      shift 2
      ;;
    --config=*)
      CONFIG_PATH="${1#--config=}"
      if [[ -z "$CONFIG_PATH" ]]; then
        printf 'error: --config requires a path\n' >&2
        exit 2
      fi
      shift
      ;;
    *)
      printf 'error: unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

# shellcheck source=./lib.sh
source "$SCRIPT_DIR/lib.sh"

if [[ -z "$CONFIG_PATH" ]]; then
  CONFIG_PATH="${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf"
fi

DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-remote"
LOG_FILE="$DATA_DIR/logs/poller.log"

log() {
  local msg="$1"
  msg="$(remote_sanitize_error "$msg" 20)"
  if [[ "$OPT_DRY_RUN" -eq 0 && -d "$DATA_DIR/logs" ]]; then
    printf '[%s] %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$msg" >>"$LOG_FILE"
  else
    printf '%s\n' "$msg" >&2
  fi
}

TMP_WORK=""
cleanup() {
  if [[ -n "$TMP_WORK" ]]; then
    rm -rf "$TMP_WORK"
  fi
}
trap cleanup EXIT

blocked_count=0

build_remove_list() {
  local labels_csv="$1"
  local -a arr=()
  local -a out=()
  local label
  IFS=',' read -r -a arr <<<"$labels_csv"
  for label in "${arr[@]}"; do
    label="${label#"${label%%[![:space:]]*}"}"
    label="${label%"${label##*[![:space:]]}"}"
    case "$label" in
      run:*) out+=("$label") ;;
    esac
  done
  out+=("state:running")
  (IFS=','; printf '%s' "${out[*]}")
}

blocked_comment_body() {
  local title="$1"
  local detail="$2"
  local pr="$3"
  local head="$4"
  {
    printf '### [Revisor Técnico] — Auditoría Remota\n\n'
    printf 'PR #%s\n' "$pr"
    printf 'head_sha: %s\n\n' "$head"
    printf '%s\n\n' "$title"
    printf '%s\n\n' "$detail"
    remote_idempotency_marker "$pr" "$head" || true
  } >"$comment_file"
}

post_comment() {
  local repo="$1"
  local pr="$2"
  local bodyfile="$3"
  gh pr comment "$pr" --repo "$repo" --body-file "$bodyfile"
}

apply_state() {
  local repo="$1"
  local pr="$2"
  local add="$3"
  local remove_csv="$4"
  local -a args=(pr edit "$pr" --repo "$repo")
  if [[ -n "$add" ]]; then
    args+=(--add-label "$add")
  fi
  if [[ -n "$remove_csv" ]]; then
    args+=(--remove-label "$remove_csv")
  fi
  gh "${args[@]}"
}

publish_blocked() {
  local repo="$1"
  local pr="$2"
  local head="$3"
  local title="$4"
  local detail="$5"
  local remove_csv="$6"
  blocked_comment_body "$title" "$detail" "$pr" "$head"
  post_comment "$repo" "$pr" "$comment_file" || log "no se pudo comentar en $repo#$pr"
  apply_state "$repo" "$pr" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en $repo#$pr"
  blocked_count=$((blocked_count + 1))
}

process_pr() {
  local repo_slug="$1"
  local pr_number="$2"
  local head_before="$3"
  local labels_csv="$4"

  local verdict_out=""
  local label_rc=0
  verdict_out="$(remote_validate_labels "$labels_csv")" || label_rc=$?
  if [[ "$label_rc" -ne 0 ]]; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] BLOCKED %s#%s (%s)\n' "$repo_slug" "$pr_number" "$verdict_out"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    local remove_csv
    remove_csv="$(build_remove_list "$labels_csv")"
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Conflicto de labels" "$verdict_out" "$remove_csv"
    return 0
  fi

  local comments_all=""
  local comments_rc=0
  # Comment bodies are joined with the non-whitespace US separator (0x1f) so that
  # multiline/empty bodies survive the transport and can be sliced by comment, not line.
  comments_all="$(gh pr view "$pr_number" --repo "$repo_slug" --json comments --jq '.comments | map(.body) | join("\u001f")' 2>/dev/null)" || comments_rc=$?
  if [[ "$comments_rc" -ne 0 ]]; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] BLOCKED %s#%s (comments query failed)\n' "$repo_slug" "$pr_number"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Error consultando comentarios" "gh pr view fallo" "run:revisor,state:running"
    return 0
  fi

  if remote_has_idempotency_marker "$comments_all" "$pr_number" "$head_before"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] IDEMPOTENT-SKIP %s#%s\n' "$repo_slug" "$pr_number"
    else
      apply_state "$repo_slug" "$pr_number" "" "run:revisor,state:running" || log "no se pudo limpiar labels idempotentes en $repo_slug#$pr_number"
    fi
    return 0
  fi

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] AUDIT %s#%s (head_sha=%s)\n' "$repo_slug" "$pr_number" "$head_before"
    return 0
  fi

  if ! apply_state "$repo_slug" "$pr_number" "state:running" ""; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo marcar state:running" "gh pr edit fallo" "run:revisor,state:running"
    return 0
  fi

  local clone_dir="$DATA_DIR/repos/${repo_slug//\//__}"
  if [[ ! -d "$clone_dir" ]]; then
    if ! gh repo clone "$repo_slug" "$clone_dir" >/dev/null 2>&1; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo clonar el repositorio" "gh repo clone fallo" "run:revisor,state:running"
      return 0
    fi
  fi

  if ! git -C "$clone_dir" fetch --force origin "pull/${pr_number}/head" >/dev/null 2>&1; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo obtener pull/${pr_number}/head" "git fetch fallo" "run:revisor,state:running"
    return 0
  fi

  local fetch_sha=""
  fetch_sha="$(git -C "$clone_dir" rev-parse FETCH_HEAD 2>/dev/null)" || fetch_sha=""
  if [[ -z "$fetch_sha" || "$fetch_sha" != "$head_before" ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "FETCH_HEAD no coincide con head_sha" "head_before=$head_before fetch_sha=$fetch_sha" "run:revisor,state:running"
    return 0
  fi

  if ! git -C "$clone_dir" checkout --detach --force "$fetch_sha" >/dev/null 2>&1; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Checkout efimero fallo" "git checkout fallo" "run:revisor,state:running"
    return 0
  fi
  git -C "$clone_dir" clean -fdx >/dev/null 2>&1 || true

  local pr_meta=""
  local meta_rc=0
  pr_meta="$(gh pr view "$pr_number" --repo "$repo_slug" --json title,body,baseRefName --jq '[.title, .body, .baseRefName] | map(@base64) | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo leer metadata del PR" "gh pr view fallo" "run:revisor,state:running"
    return 0
  fi
  # US (0x1f) is non-whitespace, so empty title/body fields are preserved instead of
  # collapsing under tab-based IFS. @base64 keeps tabs/newlines in the body intact.
  local t64="" b64="" base64_field=""
  IFS=$'\x1f' read -r t64 b64 base64_field <<<"$pr_meta" || true
  local pr_title="" pr_body="" base_ref=""
  pr_title="$(printf '%s' "$t64" | base64 -d 2>/dev/null)" || {
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo decodificar el titulo" "base64 fallo" "run:revisor,state:running"
    return 0
  }
  pr_body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || {
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo decodificar el body" "base64 fallo" "run:revisor,state:running"
    return 0
  }
  base_ref="$(printf '%s' "$base64_field" | base64 -d 2>/dev/null)" || {
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo decodificar la base" "base64 fallo" "run:revisor,state:running"
    return 0
  }

  if ! git -C "$clone_dir" fetch --force origin "$base_ref" >/dev/null 2>&1; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo obtener la base $base_ref" "git fetch base fallo" "run:revisor,state:running"
    return 0
  fi
  local base_oid=""
  base_oid="$(git -C "$clone_dir" rev-parse FETCH_HEAD 2>/dev/null)" || base_oid=""
  if [[ -z "$base_oid" ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo resolver la base" "git rev-parse base fallo" "run:revisor,state:running"
    return 0
  fi

  # Fail closed on diff errors: a blind review with no evidence is never acceptable.
  # An empty diff with rc=0 (PR without changes) remains valid.
  local diff_stat="" diff_text=""
  if ! diff_stat="$(git -C "$clone_dir" diff --stat "${base_oid}...${fetch_sha}" 2>/dev/null)"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo calcular el diff" "git diff --stat fallo" "run:revisor,state:running"
    return 0
  fi
  if ! diff_text="$(git -C "$clone_dir" diff "${base_oid}...${fetch_sha}" 2>/dev/null)"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo calcular el diff" "git diff fallo" "run:revisor,state:running"
    return 0
  fi

  # Last MAX_COMMENTS_CONTEXT comment bodies (not lines). Bodies were US-joined by gh;
  # awk splits on the US record separator so embedded newlines are preserved intact.
  local comments_text=""
  if [[ -n "$comments_all" ]]; then
    comments_text="$(
      printf '%s' "$comments_all" | awk -v RS=$'\x1f' -v n="$MAX_COMMENTS_CONTEXT" '
        { rec[NR] = $0 }
        END {
          start = NR - n + 1
          if (start < 1) start = 1
          for (i = start; i <= NR; i++) {
            if (i > start) printf "\n"
            printf "%s", rec[i]
          }
        }'
    )"
  fi

  if ! remote_build_pr_prompt "$REVISOR_SKILL_MD" "$repo_slug" "$pr_number" "$head_before" "$pr_title" "$pr_body" "$comments_text" "$diff_stat" "$diff_text" "$MAX_DIFF_LINES" >"$prompt_file"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo ensamblar el prompt" "remote_build_pr_prompt fallo" "run:revisor,state:running"
    return 0
  fi

  local -a reviewer_argv=()
  read -r -a reviewer_argv <<<"$REVIEWER_CMD"
  mkdir -p "$empty_gh_cfg"
  local rev_rc=0
  (
    cd "$clone_dir" &&
      env -u GH_TOKEN -u GITHUB_TOKEN -u GH_HOST GH_CONFIG_DIR="$empty_gh_cfg" \
        timeout "$TURN_TIMEOUT_SEC" "${reviewer_argv[@]}" <"$prompt_file" >"$out_file" 2>"$err_file"
  ) || rev_rc=$?
  git -C "$clone_dir" clean -fdx >/dev/null 2>&1 || true

  local head_after=""
  head_after="$(gh pr view "$pr_number" --repo "$repo_slug" --json headRefOid --jq '.headRefOid' 2>/dev/null)" || head_after=""
  if [[ -z "$head_after" || "$head_after" != "$head_before" ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Cambio concurrente de head_sha" "head_before=$head_before head_after=$head_after" "run:revisor,state:running"
    return 0
  fi

  if [[ "$rev_rc" -ne 0 ]]; then
    local sanitized=""
    sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "La revision headless fallo (rc=$rev_rc)" "$sanitized" "run:revisor,state:running"
    return 0
  fi

  local verdict_state=""
  local verdict_rc=0
  verdict_state="$(remote_extract_verdict_file pr "$out_file")" || verdict_rc=$?
  if [[ "$verdict_rc" -ne 0 ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Veredicto invalido" "El dictamen no cerro con un VERDICT: valido" "run:revisor,state:running"
    return 0
  fi

  {
    printf '### [Revisor Técnico] — Auditoría Remota\n\n'
    printf 'PR #%s\n' "$pr_number"
    printf 'head_sha: %s\n\n' "$head_before"
    cat -- "$out_file"
    printf '\n\n'
    remote_idempotency_marker "$pr_number" "$head_before" || true
  } >"$comment_file"

  if ! post_comment "$repo_slug" "$pr_number" "$comment_file"; then
    log "no se pudo publicar el dictamen en $repo_slug#$pr_number"
    apply_state "$repo_slug" "$pr_number" "state:blocked" "run:revisor,state:running" || log "no se pudo aplicar state:blocked en $repo_slug#$pr_number"
    blocked_count=$((blocked_count + 1))
    return 0
  fi

  if ! apply_state "$repo_slug" "$pr_number" "$verdict_state" "run:revisor,state:running"; then
    log "dictamen publicado pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running (recuperable como stale-running)"
    blocked_count=$((blocked_count + 1))
    return 0
  fi

  return 0
}

# Preflight environment before touching the loop.
command -v gh >/dev/null 2>&1 || { log 'gh no esta instalado'; exit 1; }
command -v git >/dev/null 2>&1 || { log 'git no esta instalado'; exit 1; }

if ! remote_load_config "$CONFIG_PATH"; then
  log "configuracion ausente o invalida: $CONFIG_PATH"
  exit 1
fi

if [[ -z "${REVIEWER_CMD:-}" ]]; then
  log 'REVIEWER_CMD esta vacio'
  exit 1
fi

# MS2 limitation (I4): REVIEWER_CMD is a simple whitespace-separated token list.
# Quotes or arguments containing spaces are rejected instead of silently mis-split.
if [[ "$REVIEWER_CMD" == *"'"* || "$REVIEWER_CMD" == *'"'* ]]; then
  log 'REVIEWER_CMD debe ser tokens separados por espacios, sin comillas ni argumentos con espacios'
  exit 1
fi

REVISOR_SKILL_MD="$(remote_resolve_revisor_skill "${REVISOR_SKILL_DIR:-}" "" "$REPO_ROOT")" || {
  log 'no se pudo resolver el skill arquitecto-revisor'
  exit 1
}

if ! gh auth status >/dev/null 2>&1; then
  log 'gh no esta autenticado'
  exit 1
fi

if [[ "$OPT_DRY_RUN" -eq 0 ]]; then
  command -v flock >/dev/null 2>&1 || { log 'flock no esta instalado'; exit 1; }
  command -v timeout >/dev/null 2>&1 || { log 'timeout no esta instalado'; exit 1; }
  command -v base64 >/dev/null 2>&1 || { log 'base64 no esta instalado'; exit 1; }
  if ! mkdir -p "$DATA_DIR/repos" "$DATA_DIR/locks" "$DATA_DIR/logs"; then
    log "no se pudieron crear los directorios de datos: $DATA_DIR"
    exit 1
  fi
  exec 9>"$DATA_DIR/locks/poller.lock" || {
    log 'no se pudo abrir el archivo de lock'
    exit 1
  }
  if ! flock -n 9; then
    log 'otra instancia del poller mantiene el lock; tick omitido'
    exit 0
  fi

  TMP_WORK="$(mktemp -d)"
  prompt_file="$TMP_WORK/prompt"
  out_file="$TMP_WORK/out"
  err_file="$TMP_WORK/err"
  comment_file="$TMP_WORK/comment"
  empty_gh_cfg="$TMP_WORK/empty-gh-config"
fi

IFS=',' read -r -a repos <<<"$REMOTE_REPOS"

for repo_slug in "${repos[@]}"; do
  repo_slug="${repo_slug#"${repo_slug%%[![:space:]]*}"}"
  repo_slug="${repo_slug%"${repo_slug##*[![:space:]]}"}"
  [[ -z "$repo_slug" ]] && continue

  list_rc=0
  list_out="$(gh pr list --repo "$repo_slug" --label "run:revisor" --state open --limit 50 --json number,headRefOid,labels --jq '.[] | [(.number|tostring), .headRefOid, ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || list_rc=$?
  if [[ "$list_rc" -ne 0 ]]; then
    log "gh pr list fallo para $repo_slug"
    exit 1
  fi

  [[ -z "$list_out" ]] && continue

  while IFS= read -r line; do
    [[ -z "$line" ]] && continue
    pr_number=""
    head_before=""
    labels_csv=""
    IFS=$'\x1f' read -r pr_number head_before labels_csv <<<"$line" || true
    [[ -z "$pr_number" ]] && continue
    process_pr "$repo_slug" "$pr_number" "$head_before" "$labels_csv"
  done <<<"$list_out"
done

if [[ "$OPT_STRICT" -eq 1 && "$blocked_count" -gt 0 ]]; then
  exit 3
fi
exit 0
