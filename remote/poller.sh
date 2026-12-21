#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(realpath -- "$(dirname -- "${BASH_SOURCE[0]}")")"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"
REAL_HOME="${HOME:-}"

usage() {
  cat <<'EOF'
Usage: remote/poller.sh [--once] [--dry-run] [--strict] [--config <path>] [--help]

Runs one remote-triad tick (PDR-009) for the repositories enabled in
remote.conf. REMOTE_REPOS is a comma-separated list of owner/repo slugs; each
repository is processed in isolation (clones, baselines, dedup and failures).
It audits open Pull Requests and Issues labelled run:revisor,
runs the primary executor on Pull Requests and Issues labelled run:ingeniero,
and the sprint architect on Pull Requests and Issues labelled run:arquitecto.
With --dry-run it reports the work it would do without mutating GitHub, writing
data directories, cloning, or invoking the reviewer/engineer/architect command.

Options:
  --once            Run a single tick (default behavior).
  --dry-run         Report actions without any mutation or reviewer execution.
  --strict          Exit 3 if at least one PR or Issue ended in state:blocked.
  --config <path>   Config file (default: ${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf).
  -h, --help        Show this help message and exit 0.

Exit codes:
  0  Tick completed, no work pending, or another instance holds the lock.
  1  Fatal environment error (config, reviewer command, skill, tooling or auth).
  2  Invalid CLI usage.
  3  (--strict only) at least one PR or Issue ended blocked.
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

# log_blocked <surface> <repo> <number> <title> <detail>
log_blocked() {
  if [[ "$OPT_DRY_RUN" -ne 0 ]]; then
    return 0
  fi
  local surface="$1"
  local repo="$2"
  local number="$3"
  local title="$4"
  local detail="${5:-}"
  local clean_title clean_detail line
  clean_title="$(remote_sanitize_error "$title" 2 | tr '\n' ' ')"
  clean_detail="$(remote_sanitize_error "$detail" 3 | tr '\n' ' ')"
  line="[$(date -u +%Y-%m-%dT%H:%M:%SZ)] state:blocked ${surface} ${repo}#${number}: ${clean_title} | ${clean_detail}"
  if [[ -d "$DATA_DIR/logs" ]]; then
    printf '%s\n' "$line" >>"$LOG_FILE"
  fi
  printf '%s\n' "$line" >&2
}

TMP_WORK=""
cleanup() {
  if [[ -n "$TMP_WORK" ]]; then
    rm -rf "$TMP_WORK"
  fi
}
trap cleanup EXIT

blocked_count=0
REVIEWER_VERDICT_STATE=""
REVIEWER_FAILURE_KIND=""
REVIEWER_CLI_RC=0
ENGINEER_VALIDATION_REASON=""
ARCHITECT_VALIDATION_REASON=""
LAST_TRUSTED_COMMENT_ID=""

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

post_surface_comment() {
  local surface="$1"
  local repo="$2"
  local number="$3"
  local bodyfile="$4"
  gh "$surface" comment "$number" --repo "$repo" --body-file "$bodyfile"
}

apply_surface_state() {
  local surface="$1"
  local repo="$2"
  local number="$3"
  local add="$4"
  local remove_csv="$5"
  local -a args=("$surface" edit "$number" --repo "$repo")
  if [[ -n "$add" ]]; then
    args+=(--add-label "$add")
  fi
  if [[ -n "$remove_csv" ]]; then
    args+=(--remove-label "$remove_csv")
  fi
  local rc=0
  gh "${args[@]}" || rc=$?
  if [[ "$rc" -eq 0 ]]; then
    return 0
  fi
  if [[ "$add" == "state:blocked" && -n "$remove_csv" ]]; then
    if ! gh "$surface" edit "$number" --repo "$repo" --remove-label "$remove_csv" 2>/dev/null; then
      local -a rem_arr=()
      local lbl
      IFS=',' read -r -a rem_arr <<<"$remove_csv"
      for lbl in "${rem_arr[@]}"; do
        if [[ "$lbl" == run:* ]]; then
          gh "$surface" edit "$number" --repo "$repo" --remove-label "$lbl" 2>/dev/null || true
        fi
      done
    fi
  fi
  return "$rc"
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

blocked_issue_comment_body() {
  local title="$1"
  local detail="$2"
  local issue="$3"
  {
    printf '### [Revisor Técnico] — Auditoría de Orden\n\n'
    printf 'Issue #%s\n\n' "$issue"
    printf '%s\n\n' "$title"
    printf '%s\n\n' "$detail"
  } >"$comment_file"
}

publish_blocked() {
  local repo="$1"
  local pr="$2"
  local head="$3"
  local title="$4"
  local detail="$5"
  local remove_csv="$6"
  detail="$(remote_sanitize_output "$detail")"
  blocked_comment_body "$title" "$detail" "$pr" "$head"
  post_surface_comment pr "$repo" "$pr" "$comment_file" || log "no se pudo comentar en $repo#$pr"
  apply_surface_state pr "$repo" "$pr" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en $repo#$pr"
  log_blocked pr "$repo" "$pr" "$title" "$detail"
  blocked_count=$((blocked_count + 1))
}

publish_issue_blocked() {
  local repo="$1"
  local issue="$2"
  local title="$3"
  local detail="$4"
  local remove_csv="$5"
  detail="$(remote_sanitize_output "$detail")"
  blocked_issue_comment_body "$title" "$detail" "$issue"
  post_surface_comment issue "$repo" "$issue" "$comment_file" || log "no se pudo comentar en issue $repo#$issue"
  apply_surface_state issue "$repo" "$issue" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en issue $repo#$issue"
  log_blocked issue "$repo" "$issue" "$title" "$detail"
  blocked_count=$((blocked_count + 1))
}

# fetch_comments_split <surface> <repo> <number>
# Writes trusted_comments_file (bodies by TRUSTED_ACTORS) and context_comments_file
# (last MAX_COMMENTS_CONTEXT bodies of any author). Both preserve decoded bytes.
fetch_comments_split() {
  local surface="$1"
  local repo="$2"
  local number="$3"

  LAST_TRUSTED_COMMENT_ID=""

  local raw=""
  local rc=0
  raw="$(gh "$surface" view "$number" --repo "$repo" --json comments --jq '.comments[] | [(.id // ""), (.author.login // ""), ((.body // "") | @base64)] | join("\u001f")' 2>/dev/null)" || rc=$?
  if [[ "$rc" -ne 0 ]]; then
    return 1
  fi

  : >"$trusted_comments_file"
  : >"$context_comments_file"
  : >"$trusted_last_comments_file"

  if [[ -z "$raw" ]]; then
    return 0
  fi

  local line cid rest author b64 body last_trusted=""
  local -a context=()
  while IFS= read -r line; do
    [[ -z "$line" ]] && continue
    if [[ "$line" != *$'\x1f'* ]]; then
      return 1
    fi
    cid="${line%%$'\x1f'*}"
    rest="${line#*$'\x1f'}"
    if [[ "$rest" != *$'\x1f'* ]]; then
      return 1
    fi
    author="${rest%%$'\x1f'*}"
    b64="${rest#*$'\x1f'}"
    body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || return 1
    if remote_is_trusted_actor "$author" "$TRUSTED_ACTORS"; then
      printf '%s\n' "$body" >>"$trusted_comments_file"
      last_trusted="$body"
      if [[ "$body" != *"<!-- remote-triad:"* ]]; then
        LAST_TRUSTED_COMMENT_ID="$cid"
      fi
    fi
    context+=("$body")
  done <<<"$raw"

  local n="${#context[@]}"
  local start=$((n - MAX_COMMENTS_CONTEXT))
  if (( start < 0 )); then
    start=0
  fi
  local i
  for (( i = start; i < n; i++ )); do
    printf '%s\n' "${context[$i]}" >>"$context_comments_file"
  done

  printf '%s\n' "$last_trusted" >>"$trusted_last_comments_file"

  return 0
}

# prepare_agent_home <dest_dir>
# Builds an ephemeral HOME seeded from AGENT_CONFIG_SEED. Rejects protected seeds and
# any copied symlink that resolves outside the agent home (I1/O1).
prepare_agent_home() {
  local dest="$1"
  mkdir -p "$dest/.config" "$dest/.local/share" "$dest/.cache" "$dest/gh-empty" || return 1
  chmod 700 "$dest" "$dest/.config" "$dest/.local/share" "$dest/.cache" "$dest/gh-empty" 2>/dev/null || true

  if [[ -z "${AGENT_CONFIG_SEED:-}" ]]; then
    return 0
  fi

  local -a seeds=()
  IFS=',' read -r -a seeds <<<"$AGENT_CONFIG_SEED"
  local seed seed_abs real_seed p rel dest_path special
  for seed in "${seeds[@]}"; do
    seed="${seed#"${seed%%[![:space:]]*}"}"
    seed="${seed%"${seed##*[![:space:]]}"}"
    if [[ -z "$seed" ]]; then
      return 1
    fi

    seed_abs="$seed"
    if [[ "$seed_abs" == "~" ]]; then
      seed_abs="$REAL_HOME"
    elif [[ "$seed_abs" == "~/"* ]]; then
      seed_abs="$REAL_HOME/${seed_abs#\~/}"
    fi

    if [[ ! -e "$seed_abs" ]]; then
      return 1
    fi
    real_seed="$(realpath -- "$seed_abs" 2>/dev/null)" || return 1

    for p in "$REAL_HOME/.ssh" "$REAL_HOME/.config/gh" "$REAL_HOME/.git-credentials" "$REAL_HOME/.netrc"; do
      if [[ "$real_seed" == "$p" || "$real_seed" == "$p"/* || "$p" == "$real_seed"/* ]]; then
        return 1
      fi
    done
    if [[ "$real_seed" == "$REAL_HOME" || "$real_seed" == "$REAL_HOME/.config" ]]; then
      return 1
    fi

    # M3: only regular files, directories and (scanned) symlinks are allowed.
    special="$(find "$seed_abs" -mindepth 0 ! -type f ! -type d ! -type l -print -quit 2>/dev/null)"
    if [[ -n "$special" ]]; then
      return 1
    fi

    if [[ "$real_seed" == "$REAL_HOME"/* ]]; then
      rel="${real_seed#"$REAL_HOME"/}"
      dest_path="$dest/$rel"
    else
      dest_path="$dest/.config/$(basename -- "$real_seed")"
    fi

    if [[ -d "$real_seed" ]]; then
      mkdir -p "$dest_path" || return 1
      cp -a --no-dereference "$real_seed/." "$dest_path/" || return 1
    else
      mkdir -p "$(dirname -- "$dest_path")" || return 1
      cp -a --no-dereference "$real_seed" "$dest_path" || return 1
    fi
  done

  # I1: reject any copied symlink that resolves outside the agent home.
  local link target_real
  while IFS= read -r link; do
    [[ -z "$link" ]] && continue
    target_real="$(realpath -- "$link" 2>/dev/null)" || return 1
    if [[ "$target_real" != "$dest" && "$target_real" != "$dest"/* ]]; then
      return 1
    fi
  done < <(find "$dest" -type l 2>/dev/null)

  return 0
}

# run_agent_headless <workdir> <timeout_sec> <prompt_file> <stdout_file> <stderr_file> <cmd_string>
run_agent_headless() {
  local workdir="$1"
  local timeout_sec="$2"
  local prompt="$3"
  local out="$4"
  local err="$5"
  local cmd_string="$6"

  local -a cmd_argv=()
  read -r -a cmd_argv <<<"$cmd_string"
  if [[ "${#cmd_argv[@]}" -eq 0 ]]; then
    return 1
  fi

  local agent_home=""
  agent_home="$(mktemp -d "$TMP_WORK/agent-home.XXXXXX")" || return 1
  if ! prepare_agent_home "$agent_home"; then
    rm -rf "$agent_home"
    return 1
  fi

  local -a env_args=(env -i
    "PATH=$PATH"
    "HOME=$agent_home"
    "XDG_CONFIG_HOME=$agent_home/.config"
    "XDG_DATA_HOME=$agent_home/.local/share"
    "XDG_CACHE_HOME=$agent_home/.cache"
    "GH_CONFIG_DIR=$agent_home/gh-empty"
    "TERM=${TERM:-dumb}"
    "LANG=${LANG:-C.UTF-8}"
    "LC_ALL=${LC_ALL:-C.UTF-8}")

  local -a allow=()
  if [[ -n "${AGENT_ENV_ALLOWLIST:-}" ]]; then
    IFS=',' read -r -a allow <<<"$AGENT_ENV_ALLOWLIST"
  fi
  local v
  for v in "${allow[@]}"; do
    v="${v#"${v%%[![:space:]]*}"}"
    v="${v%"${v##*[![:space:]]}"}"
    [[ -z "$v" ]] && continue
    if [[ -n "${!v+x}" ]]; then
      env_args+=("$v=${!v}")
    fi
  done

  local -a sandbox_argv=()
  if [[ -n "${AGENT_SANDBOX_CMD:-}" ]]; then
    read -r -a sandbox_argv <<<"$AGENT_SANDBOX_CMD"
  fi
  local -a run_argv=()
  if [[ "${#sandbox_argv[@]}" -gt 0 ]]; then
    run_argv=(timeout -k 10s "$timeout_sec" "${sandbox_argv[@]}" "${cmd_argv[@]}")
  else
    run_argv=(timeout -k 10s "$timeout_sec" "${cmd_argv[@]}")
  fi

  local rc=0
  ( cd "$workdir" && "${env_args[@]}" "${run_argv[@]}" <"$prompt" >"$out" 2>"$err" ) || rc=$?
  rm -rf "$agent_home"
  return "$rc"
}

# run_reviewer_with_retry <surface> <workdir> <prompt_file> <stdout_file> <stderr_file>
# Retries only on rc=0 with an invalid verdict, up to REVIEWER_MAX_ATTEMPTS.
run_reviewer_with_retry() {
  local surface="$1"
  local workdir="$2"
  local prompt="$3"
  local out="$4"
  local err="$5"

  REVIEWER_VERDICT_STATE=""
  REVIEWER_FAILURE_KIND=""
  REVIEWER_CLI_RC=0

  local attempts="${REVIEWER_MAX_ATTEMPTS:-2}"
  local attempt rev_rc verdict_rc verdict_state
  for (( attempt = 1; attempt <= attempts; attempt++ )); do
    rev_rc=0
    run_agent_headless "$workdir" "$TURN_TIMEOUT_SEC" "$prompt" "$out" "$err" "$REVIEWER_CMD" || rev_rc=$?
    if [[ "$rev_rc" -ne 0 ]]; then
      REVIEWER_FAILURE_KIND="cli"
      REVIEWER_CLI_RC="$rev_rc"
      return 1
    fi

    verdict_rc=0
    verdict_state="$(remote_extract_verdict_file "$surface" "$out")" || verdict_rc=$?
    if [[ "$verdict_rc" -eq 0 ]]; then
      REVIEWER_VERDICT_STATE="$verdict_state"
      return 0
    fi

    if [[ "$attempt" -lt "$attempts" ]]; then
      log "transient invalid verdict, retrying attempt $((attempt + 1))/$attempts"
      if [[ "$surface" == "pr" ]]; then
        git -C "$workdir" reset --hard HEAD >/dev/null 2>&1 || true
        git -C "$workdir" clean -fdx >/dev/null 2>&1 || true
      fi
    fi
  done

  REVIEWER_FAILURE_KIND="invalid"
  return 1
}

# git_safe <repo_dir> <args...>
# Post-agent local git commands with hooks/fsmonitor/autocrlf neutralized. No
# protocol.file.allow ban here (C1/I2): clone/fetch and the trusted push keep working
# against local bare repos used by offline tests.
git_safe() {
  local repo_dir="$1"
  shift
  git -C "$repo_dir" -c core.hooksPath=/dev/null -c core.fsmonitor=false -c core.autocrlf=false "$@"
}

# git_snapshot_integrity <repo_dir> <snapshot_file>
git_snapshot_integrity() {
  local repo_dir="$1"
  local snapshot_file="$2"
  {
    if [[ -f "$repo_dir/.git/config" ]]; then
      printf 'config %s\n' "$(sha256sum -- "$repo_dir/.git/config" | awk '{ print $1 }')"
    else
      printf 'config ABSENT\n'
    fi
    if [[ -f "$repo_dir/.gitattributes" ]]; then
      printf 'gitattributes %s\n' "$(sha256sum -- "$repo_dir/.gitattributes" | awk '{ print $1 }')"
    else
      printf 'gitattributes ABSENT\n'
    fi
    if [[ -d "$repo_dir/.git/hooks" ]]; then
      local f rel
      while IFS= read -r f; do
        rel="${f#"$repo_dir/.git/hooks/"}"
        if [[ -L "$f" ]]; then
          printf 'hook %s LINK:%s\n' "$rel" "$(readlink -- "$f")"
        elif [[ -f "$f" ]]; then
          printf 'hook %s %s\n' "$rel" "$(sha256sum -- "$f" | awk '{ print $1 }')"
        fi
      done < <(find "$repo_dir/.git/hooks" -mindepth 1 -maxdepth 1 | LC_ALL=C sort)
    fi
  } >"$snapshot_file"
}

# git_verify_integrity <repo_dir> <snapshot_file>
git_verify_integrity() {
  local repo_dir="$1"
  local snapshot_file="$2"
  if [[ ! -f "$snapshot_file" ]]; then
    return 1
  fi
  local tmp=""
  tmp="$(mktemp "$TMP_WORK/integrity.XXXXXX")" || return 1
  if ! git_snapshot_integrity "$repo_dir" "$tmp"; then
    rm -f "$tmp"
    return 1
  fi
  if cmp -s -- "$snapshot_file" "$tmp"; then
    rm -f "$tmp"
    return 0
  fi
  rm -f "$tmp"
  return 1
}

# ensure_clean_clone <repo_slug> <clone_dir> <baseline_file>
# Verifies the persistent .git baseline BEFORE any fetch/checkout of the PR head. On
# tamper/missing baseline it discards and re-clones, so the subsequent fetch/checkout
# always starts from a trusted default-branch clone (residual ordering condition).
ensure_clean_clone() {
  local repo_slug="$1"
  local clone_dir="$2"
  local baseline_file="$3"

  if [[ -d "$clone_dir" ]]; then
    if [[ ! -f "$baseline_file" ]] || ! git_verify_integrity "$clone_dir" "$baseline_file"; then
      rm -rf "$clone_dir" "$baseline_file"
    fi
  fi

  if [[ ! -d "$clone_dir" ]]; then
    if ! gh repo clone "$repo_slug" "$clone_dir" >/dev/null 2>&1; then
      return 1
    fi
    if ! git_snapshot_integrity "$clone_dir" "$baseline_file"; then
      rm -rf "$clone_dir" "$baseline_file"
      return 1
    fi
  fi

  return 0
}

# capture_trusted_remote_url <repo_dir>
capture_trusted_remote_url() {
  local repo_dir="$1"
  local url=""
  url="$(git_safe "$repo_dir" config --get remote.origin.url 2>/dev/null)" || url=""
  if [[ -z "$url" ]]; then
    return 1
  fi
  printf '%s\n' "$url"
}

# git_push_trusted <repo_dir> <trusted_url> <refspec>
# Conditional protocol.file.allow ban by scheme (C1/M-b): ban for network remotes, allow
# local/file:// remotes used by offline tests. gh credential helper only for https.
git_push_trusted() {
  local repo_dir="$1"
  local trusted_url="$2"
  local refspec="$3"
  local lower="${trusted_url,,}"
  local -a extra=()
  case "$lower" in
    https://*)
      extra+=(-c "protocol.file.allow=never" -c "credential.helper=!gh auth git-credential")
      ;;
    http://*|ssh://*|git@*)
      extra+=(-c "protocol.file.allow=never")
      ;;
    *)
      :
      ;;
  esac
  git -C "$repo_dir" -c core.hooksPath=/dev/null -c core.fsmonitor=false -c core.autocrlf=false \
    "${extra[@]}" push --no-verify "$trusted_url" "$refspec"
}

# strip_adr_block <text>
strip_adr_block() {
  local text="$1"
  printf '%s\n' "$text" | awk '
    /^<<<ADR_CONTENT_START>>>$/ { skip = 1; next }
    /^<<<ADR_CONTENT_END>>>$/ { skip = 0; next }
    skip != 1 { print }
  '
}

# only_adr_modified <repo_dir> <adr_path>
# True only if the worktree/index has exactly one modified entry for adr_path and no
# other changes, untracked files or renames (M2).
only_adr_modified() {
  local repo_dir="$1"
  local adr_path="$2"
  local -a entries=()
  mapfile -d '' -t entries < <(git_safe "$repo_dir" status --porcelain -z 2>/dev/null)
  local i=0 count=0 ok=1
  while (( i < ${#entries[@]} )); do
    local rec="${entries[$i]}"
    local xy="${rec:0:2}"
    local path="${rec:3}"
    if [[ "$xy" == *R* || "$xy" == *C* ]]; then
      i=$((i + 1))
      ok=0
    fi
    if [[ "$path" == "$adr_path" && "$xy" == *M* ]]; then
      count=$((count + 1))
    else
      ok=0
    fi
    i=$((i + 1))
  done
  [[ "$ok" -eq 1 && "$count" -eq 1 ]]
}

# --- run:ingeniero helpers (PDR-009 / MS4) ---------------------------------

# label_csv_has <labels_csv> <label>
label_csv_has() {
  local csv="$1"
  local want="$2"
  local -a arr=()
  local label
  IFS=',' read -r -a arr <<<"$csv"
  for label in "${arr[@]}"; do
    label="${label#"${label%%[![:space:]]*}"}"
    label="${label%"${label##*[![:space:]]}"}"
    if [[ "$label" == "$want" ]]; then
      return 0
    fi
  done
  return 1
}

# engineer_cmd_validate
# I2: ENGINEER_CMD is a simple whitespace-separated token list (no quotes/embedded
# spaces) whose first token must be executable. Validated lazily so ADR-008
# reviewer-only configs keep working without ENGINEER_CMD.
engineer_cmd_validate() {
  if [[ -z "${ENGINEER_CMD:-}" ]]; then
    printf 'ENGINEER_CMD esta vacio\n'
    return 1
  fi
  if [[ "$ENGINEER_CMD" == *"'"* || "$ENGINEER_CMD" == *'"'* ]]; then
    printf 'ENGINEER_CMD debe ser tokens separados por espacios, sin comillas ni argumentos con espacios\n'
    return 1
  fi
  local -a argv=()
  read -r -a argv <<<"$ENGINEER_CMD"
  if [[ "${#argv[@]}" -eq 0 ]] || ! command -v "${argv[0]}" >/dev/null 2>&1; then
    printf 'ENGINEER_CMD no es ejecutable: %s\n' "${argv[0]:-<empty>}"
    return 1
  fi
  return 0
}

# engineer_skill_resolve
# C1: hub is the skills parent directory and repo_root is the repository root.
engineer_skill_resolve() {
  remote_resolve_engineer_skill "${ENGINEER_SKILL_DIR:-}" "$HOME/.agents/skills" "$REPO_ROOT"
}

# collect_engineer_touched_files <clone_dir> <base_sha>
# One deduplicated repo-relative path per line. Includes committed base..HEAD changes,
# index/worktree changes and untracked files; both sides of renames/copies (M5).
collect_engineer_touched_files() {
  local clone_dir="$1"
  local base_sha="$2"
  local -a toks=()
  local i st path

  mapfile -d '' -t toks < <(git_safe "$clone_dir" diff --name-status -M -z "$base_sha" HEAD 2>/dev/null) || true
  i=0
  while (( i < ${#toks[@]} )); do
    st="${toks[$i]}"
    i=$((i + 1))
    [[ -z "$st" ]] && continue
    case "$st" in
      R*|C*)
        if (( i < ${#toks[@]} )); then printf '%s\n' "${toks[$i]}"; i=$((i + 1)); fi
        if (( i < ${#toks[@]} )); then printf '%s\n' "${toks[$i]}"; i=$((i + 1)); fi
        ;;
      *)
        if (( i < ${#toks[@]} )); then printf '%s\n' "${toks[$i]}"; i=$((i + 1)); fi
        ;;
    esac
  done

  toks=()
  mapfile -d '' -t toks < <(git_safe "$clone_dir" status --porcelain -z --untracked-files=all 2>/dev/null) || true
  i=0
  while (( i < ${#toks[@]} )); do
    st="${toks[$i]}"
    i=$((i + 1))
    [[ -z "$st" ]] && continue
    local xy="${st:0:2}"
    path="${st:3}"
    printf '%s\n' "$path"
    if [[ "$xy" == *R* || "$xy" == *C* ]]; then
      if (( i < ${#toks[@]} )); then printf '%s\n' "${toks[$i]}"; i=$((i + 1)); fi
    fi
  done
}

# validate_engineer_output_and_commit <clone_dir> <base_sha> <allowed_paths> \
#   <stdout_file> <fallback_commit_msg>
# C1/C4/I3/M-f/M1/M5/M6 fail-closed validation and optional commit.
validate_engineer_output_and_commit() {
  local clone_dir="$1"
  local base_sha="$2"
  local allowed_paths="$3"
  local stdout_file="$4"
  local fallback_msg="$5"

  ENGINEER_VALIDATION_REASON=""

  local touched=""
  touched="$(collect_engineer_touched_files "$clone_dir" "$base_sha" | LC_ALL=C sort -u)"
  if [[ -z "$touched" ]]; then
    ENGINEER_VALIDATION_REASON="diff vacio: el ingeniero no modifico archivos"
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi

  local p
  while IFS= read -r p; do
    [[ -z "$p" ]] && continue
    if [[ -L "$clone_dir/$p" ]]; then
      ENGINEER_VALIDATION_REASON="symlink rechazado en ruta tocada: ${p}"
      printf '%s\n' "$ENGINEER_VALIDATION_REASON"
      return 1
    fi
  done <<<"$touched"

  local boundary_out="" boundary_rc=0
  boundary_out="$(remote_check_write_boundary "$allowed_paths" "$touched" 2>&1)" || boundary_rc=$?
  if [[ "$boundary_rc" -ne 0 ]]; then
    local first="${boundary_out%%$'\n'*}"
    if [[ "$first" =~ ^(DENIED|OUT_OF_SCOPE):(.*)$ ]]; then
      local kind="${BASH_REMATCH[1]}"
      local bad="${BASH_REMATCH[2]}"
      bad="${bad//\`/}"
      bad="${bad//$'\n'/ }"
      bad="${bad//]/_}"
      bad="${bad//)/_}"
      bad="${bad//@/_}"
      if (( ${#bad} > 120 )); then
        bad="${bad:0:120}"
      fi
      ENGINEER_VALIDATION_REASON="frontera de escritura violada: ${kind}:\`${bad}\`"
    else
      ENGINEER_VALIDATION_REASON="frontera de escritura violada"
    fi
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi

  local head_now=""
  head_now="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || head_now=""
  if [[ "$head_now" != "$base_sha" ]]; then
    local logtext=""
    logtext="$(git_safe "$clone_dir" log --format='%B' "$base_sha..HEAD" 2>/dev/null || true)"
    if printf '%s' "$logtext" | grep -qi 'Co-Authored-By:'; then
      ENGINEER_VALIDATION_REASON="Co-Authored-By prohibido en commits del ingeniero"
      printf '%s\n' "$ENGINEER_VALIDATION_REASON"
      return 1
    fi
  fi

  local scan_file="$TMP_WORK/eng_scan"
  if ! git_safe "$clone_dir" diff "$base_sha" >"$scan_file" 2>/dev/null; then
    ENGINEER_VALIDATION_REASON="no se pudo calcular el diff para secret-scan"
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi
  # #1: scan the full history base..HEAD so a secret committed then reverted in a later
  # commit (or in the worktree) is still detected. M4: --patch omits merge diffs by
  # default; the MSx agent history is linear, which is sufficient here.
  if ! git_safe "$clone_dir" log --format= --patch "$base_sha..HEAD" >>"$scan_file" 2>/dev/null; then
    ENGINEER_VALIDATION_REASON="no se pudo calcular el parche multi-commit para secret-scan"
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi
  local untracked_list=""
  untracked_list="$(git_safe "$clone_dir" ls-files --others --exclude-standard 2>/dev/null || true)"
  if [[ -n "$untracked_list" ]]; then
    while IFS= read -r p; do
      [[ -z "$p" ]] && continue
      if [[ -f "$clone_dir/$p" && -r "$clone_dir/$p" && ! -L "$clone_dir/$p" ]]; then
        sed 's/^/+/' "$clone_dir/$p" >>"$scan_file" 2>/dev/null || true
      fi
    done <<<"$untracked_list"
  fi
  if ! remote_scan_diff_secrets_file "$scan_file"; then
    ENGINEER_VALIDATION_REASON="secreto detectado en el diff del ingeniero"
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi

  if [[ -z "$(git_safe "$clone_dir" status --porcelain 2>/dev/null)" ]]; then
    return 0
  fi

  local commit_msg=""
  commit_msg="$(sed -n 's/^COMMIT_MSG:[[:space:]]*//p' "$stdout_file" 2>/dev/null | head -n 1)"
  local valid_msg=0
  if [[ -n "$commit_msg" && "${#commit_msg}" -le 120 ]] && \
     [[ "$commit_msg" =~ ^(feat|fix|docs|refactor|test|chore)(\([a-z0-9._/-]+\))?:\ .+ ]]; then
    valid_msg=1
  fi
  if [[ "$valid_msg" -ne 1 ]]; then
    commit_msg="$fallback_msg"
  fi
  if printf '%s' "$commit_msg" | grep -qi 'Co-Authored-By:'; then
    commit_msg="$fallback_msg"
  fi

  if ! git_safe "$clone_dir" add -A >/dev/null 2>&1; then
    ENGINEER_VALIDATION_REASON="git add fallo"
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi
  local -a commit_extra=()
  if [[ -z "$(git_safe "$clone_dir" config user.email 2>/dev/null)" || -z "$(git_safe "$clone_dir" config user.name 2>/dev/null)" ]]; then
    commit_extra=(-c user.name=skills-agents-poller -c user.email=poller@localhost)
  fi
  if ! git_safe "$clone_dir" "${commit_extra[@]}" commit --no-verify -m "$commit_msg" >/dev/null 2>&1; then
    ENGINEER_VALIDATION_REASON="git commit fallo"
    printf '%s\n' "$ENGINEER_VALIDATION_REASON"
    return 1
  fi
  return 0
}

# read_repo_governance_notes <clone_dir>
# I4: inject existing AGENTS.md and docs/technical-notes.md, truncated to 200 lines each.
read_repo_governance_notes() {
  local clone_dir="$1"
  local out=""
  local f
  for f in AGENTS.md docs/technical-notes.md; do
    if [[ -f "$clone_dir/$f" && -r "$clone_dir/$f" ]]; then
      out+="### $f"$'\n'
      out+="$(remote_truncate_lines_utf8 200 "$(cat -- "$clone_dir/$f")")"$'\n\n'
    fi
  done
  printf '%s' "$out"
}

# publish_engineer_issue_blocked <repo> <num> <title> <detail> <remove_csv> [marker]
publish_engineer_issue_blocked() {
  local repo="$1"
  local num="$2"
  local title="$3"
  local detail="$4"
  local remove_csv="$5"
  local marker="${6:-}"
  detail="$(remote_sanitize_output "$detail")"
  {
    printf '### [Ingeniero] — Implementación Remota\n\n'
    printf 'Issue #%s\n\n' "$num"
    printf '%s\n\n' "$title"
    printf '%s\n\n' "$detail"
    if [[ -n "$marker" ]]; then printf '%s\n' "$marker"; fi
  } >"$comment_file"
  post_surface_comment issue "$repo" "$num" "$comment_file" || log "no se pudo comentar en issue $repo#$num"
  apply_surface_state issue "$repo" "$num" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en issue $repo#$num"
  log_blocked issue "$repo" "$num" "$title" "$detail"
  blocked_count=$((blocked_count + 1))
}

# publish_engineer_pr_blocked <repo> <pr> <head> <title> <detail> <remove_csv> [marker]
publish_engineer_pr_blocked() {
  local repo="$1"
  local pr="$2"
  local head="$3"
  local title="$4"
  local detail="$5"
  local remove_csv="$6"
  local marker="${7:-}"
  detail="$(remote_sanitize_output "$detail")"
  {
    printf '### [Ingeniero] — Implementación Remota\n\n'
    printf 'PR #%s\n' "$pr"
    printf 'head_sha: %s\n\n' "$head"
    printf '%s\n\n' "$title"
    printf '%s\n\n' "$detail"
    if [[ -n "$marker" ]]; then printf '%s\n' "$marker"; fi
  } >"$comment_file"
  post_surface_comment pr "$repo" "$pr" "$comment_file" || log "no se pudo comentar en $repo#$pr"
  apply_surface_state pr "$repo" "$pr" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en $repo#$pr"
  log_blocked pr "$repo" "$pr" "$title" "$detail"
  blocked_count=$((blocked_count + 1))
}

# engineer_issue_block <repo> <num> <title> <detail> <remove_csv>
# Dry-run aware (R2): preconditions/preparation failures never mutate in --dry-run and
# carry no budget marker (the agent did not run).
engineer_issue_block() {
  local repo="$1"
  local num="$2"
  local title="$3"
  local detail="$4"
  local remove_csv="$5"
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] BLOCKED-ISSUE %s#%s (%s)\n' "$repo" "$num" "$title"
    blocked_count=$((blocked_count + 1))
    return 0
  fi
  publish_engineer_issue_blocked "$repo" "$num" "$title" "$detail" "$remove_csv" ""
}

# engineer_pr_block <repo> <pr> <head> <title> <detail> <remove_csv>
engineer_pr_block() {
  local repo="$1"
  local pr="$2"
  local head="$3"
  local title="$4"
  local detail="$5"
  local remove_csv="$6"
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] BLOCKED %s#%s (%s)\n' "$repo" "$pr" "$title"
    blocked_count=$((blocked_count + 1))
    return 0
  fi
  publish_engineer_pr_blocked "$repo" "$pr" "$head" "$title" "$detail" "$remove_csv" ""
}

# --- run:arquitecto helpers (PDR-010 / MS2) --------------------------------

# architect_cmd_validate
# Lazy validation so configs without ARCHITECT_CMD keep working (retrocompatibility).
architect_cmd_validate() {
  if [[ -z "${ARCHITECT_CMD:-}" ]]; then
    printf 'ARCHITECT_CMD esta vacio\n'
    return 1
  fi
  if [[ "$ARCHITECT_CMD" == *"'"* || "$ARCHITECT_CMD" == *'"'* ]]; then
    printf 'ARCHITECT_CMD debe ser tokens separados por espacios, sin comillas ni argumentos con espacios\n'
    return 1
  fi
  local -a argv=()
  read -r -a argv <<<"$ARCHITECT_CMD"
  if [[ "${#argv[@]}" -eq 0 ]] || ! command -v "${argv[0]}" >/dev/null 2>&1; then
    printf 'ARCHITECT_CMD no es ejecutable: %s\n' "${argv[0]:-<empty>}"
    return 1
  fi
  return 0
}

# architect_skill_resolve
architect_skill_resolve() {
  remote_resolve_architect_skill "${ARCHITECT_SKILL_DIR:-}" "$HOME/.agents/skills" "$REPO_ROOT"
}

# publish_architect_issue_blocked <repo> <num> <title> <detail> <remove_csv> [marker]
publish_architect_issue_blocked() {
  local repo="$1"
  local num="$2"
  local title="$3"
  local detail="$4"
  local remove_csv="$5"
  local marker="${6:-}"
  detail="$(remote_sanitize_output "$detail")"
  {
    printf '### [Arquitecto] — Gobernanza Remota\n\n'
    printf 'Issue #%s\n\n' "$num"
    printf '%s\n\n' "$title"
    printf '%s\n\n' "$detail"
    if [[ -n "$marker" ]]; then printf '%s\n' "$marker"; fi
  } >"$comment_file"
  post_surface_comment issue "$repo" "$num" "$comment_file" || log "no se pudo comentar en issue $repo#$num"
  apply_surface_state issue "$repo" "$num" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en issue $repo#$num"
  log_blocked issue "$repo" "$num" "$title" "$detail"
  blocked_count=$((blocked_count + 1))
}

# publish_architect_pr_blocked <repo> <pr> <head> <title> <detail> <remove_csv> [marker]
publish_architect_pr_blocked() {
  local repo="$1"
  local pr="$2"
  local head="$3"
  local title="$4"
  local detail="$5"
  local remove_csv="$6"
  local marker="${7:-}"
  detail="$(remote_sanitize_output "$detail")"
  {
    printf '### [Arquitecto] — Gobernanza Remota\n\n'
    printf 'PR #%s\n' "$pr"
    printf 'head_sha: %s\n\n' "$head"
    printf '%s\n\n' "$title"
    printf '%s\n\n' "$detail"
    if [[ -n "$marker" ]]; then printf '%s\n' "$marker"; fi
  } >"$comment_file"
  post_surface_comment pr "$repo" "$pr" "$comment_file" || log "no se pudo comentar en $repo#$pr"
  apply_surface_state pr "$repo" "$pr" "state:blocked" "$remove_csv" || log "no se pudo aplicar state:blocked en $repo#$pr"
  log_blocked pr "$repo" "$pr" "$title" "$detail"
  blocked_count=$((blocked_count + 1))
}

# architect_issue_block <repo> <num> <title> <detail> <remove_csv>
architect_issue_block() {
  local repo="$1"
  local num="$2"
  local title="$3"
  local detail="$4"
  local remove_csv="$5"
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] BLOCKED-ISSUE %s#%s (%s)\n' "$repo" "$num" "$title"
    blocked_count=$((blocked_count + 1))
    return 0
  fi
  publish_architect_issue_blocked "$repo" "$num" "$title" "$detail" "$remove_csv" ""
}

# architect_pr_block <repo> <pr> <head> <title> <detail> <remove_csv>
architect_pr_block() {
  local repo="$1"
  local pr="$2"
  local head="$3"
  local title="$4"
  local detail="$5"
  local remove_csv="$6"
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] BLOCKED %s#%s (%s)\n' "$repo" "$pr" "$title"
    blocked_count=$((blocked_count + 1))
    return 0
  fi
  publish_architect_pr_blocked "$repo" "$pr" "$head" "$title" "$detail" "$remove_csv" ""
}

# validate_architect_output_and_commit <clone_dir> <base_sha> <stdout_file> <fallback_commit_msg>
# C1 (sealed ADR against base blob), C2 (docs/sprints boundary), C4 (secret scan) and
# commit hygiene for @Arquitecto.
validate_architect_output_and_commit() {
  local clone_dir="$1"
  local base_sha="$2"
  local stdout_file="$3"
  local fallback_msg="$4"

  ARCHITECT_VALIDATION_REASON=""

  local touched=""
  touched="$(collect_engineer_touched_files "$clone_dir" "$base_sha" | LC_ALL=C sort -u)"
  if [[ -z "$touched" ]]; then
    ARCHITECT_VALIDATION_REASON="EMPTY_DIFF"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi

  local p
  while IFS= read -r p; do
    [[ -z "$p" ]] && continue
    if [[ -L "$clone_dir/$p" ]]; then
      ARCHITECT_VALIDATION_REASON="symlink rechazado en ruta tocada: ${p}"
      printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
      return 1
    fi
  done <<<"$touched"

  local boundary_out="" boundary_rc=0
  boundary_out="$(remote_check_architect_boundary "$touched" 2>&1)" || boundary_rc=$?
  if [[ "$boundary_rc" -ne 0 ]]; then
    local bad="${boundary_out%%$'\n'*}"
    bad="${bad//\`/}"
    bad="${bad//$'\n'/ }"
    bad="${bad//]/_}"
    bad="${bad//)/_}"
    bad="${bad//@/_}"
    if (( ${#bad} > 160 )); then
      bad="${bad:0:160}"
    fi
    ARCHITECT_VALIDATION_REASON="frontera arquitecto violada: ${bad}"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi

  local base_name="" tmp_base_adr="$TMP_WORK/arch_base_adr"
  while IFS= read -r p; do
    [[ -z "$p" ]] && continue
    base_name="${p##*/}"
    if [[ "$base_name" =~ ^adr-[0-9]{3}.*\.md$ ]]; then
      if git_safe "$clone_dir" cat-file -e "$base_sha:$p" 2>/dev/null; then
        if ! git_safe "$clone_dir" show "$base_sha:$p" >"$tmp_base_adr" 2>/dev/null; then
          ARCHITECT_VALIDATION_REASON="no se pudo materializar el ADR base: ${p}"
          printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
          return 1
        fi
        if remote_is_sealed_adr_file "$tmp_base_adr"; then
          ARCHITECT_VALIDATION_REASON="SEALED_ADR:${p}"
          printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
          return 1
        fi
      fi
    fi
  done <<<"$touched"

  local head_now=""
  head_now="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || head_now=""
  if [[ "$head_now" != "$base_sha" ]]; then
    local logtext=""
    logtext="$(git_safe "$clone_dir" log --format='%B' "$base_sha..HEAD" 2>/dev/null || true)"
    if printf '%s' "$logtext" | grep -qi 'Co-Authored-By:'; then
      ARCHITECT_VALIDATION_REASON="Co-Authored-By prohibido en commits del arquitecto"
      printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
      return 1
    fi
  fi

  local scan_file="$TMP_WORK/arch_scan"
  if ! git_safe "$clone_dir" diff "$base_sha" >"$scan_file" 2>/dev/null; then
    ARCHITECT_VALIDATION_REASON="no se pudo calcular el diff para secret-scan"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi
  if ! git_safe "$clone_dir" log --format= --patch "$base_sha..HEAD" >>"$scan_file" 2>/dev/null; then
    ARCHITECT_VALIDATION_REASON="no se pudo calcular el parche multi-commit para secret-scan"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi
  local untracked_list=""
  untracked_list="$(git_safe "$clone_dir" ls-files --others --exclude-standard 2>/dev/null || true)"
  if [[ -n "$untracked_list" ]]; then
    while IFS= read -r p; do
      [[ -z "$p" ]] && continue
      if [[ -f "$clone_dir/$p" && -r "$clone_dir/$p" && ! -L "$clone_dir/$p" ]]; then
        sed 's/^/+/' "$clone_dir/$p" >>"$scan_file" 2>/dev/null || true
      fi
    done <<<"$untracked_list"
  fi
  if ! remote_scan_diff_secrets_file "$scan_file"; then
    ARCHITECT_VALIDATION_REASON="secreto detectado en el diff del arquitecto"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi

  if [[ -z "$(git_safe "$clone_dir" status --porcelain 2>/dev/null)" ]]; then
    return 0
  fi

  local commit_msg=""
  commit_msg="$(sed -n 's/^COMMIT_MSG:[[:space:]]*//p' "$stdout_file" 2>/dev/null | head -n 1)"
  local valid_msg=0
  if [[ -n "$commit_msg" && "${#commit_msg}" -le 120 ]] && \
     [[ "$commit_msg" =~ ^(feat|fix|docs|refactor|test|chore)(\([a-z0-9._/-]+\))?:\ .+ ]]; then
    valid_msg=1
  fi
  if [[ "$valid_msg" -ne 1 ]]; then
    commit_msg="$fallback_msg"
  fi
  if printf '%s' "$commit_msg" | grep -qi 'Co-Authored-By:'; then
    commit_msg="$fallback_msg"
  fi

  if ! git_safe "$clone_dir" add -A >/dev/null 2>&1; then
    ARCHITECT_VALIDATION_REASON="git add fallo"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi
  local -a commit_extra=()
  if [[ -z "$(git_safe "$clone_dir" config user.email 2>/dev/null)" || -z "$(git_safe "$clone_dir" config user.name 2>/dev/null)" ]]; then
    commit_extra=(-c user.name=skills-agents-poller -c user.email=poller@localhost)
  fi
  if ! git_safe "$clone_dir" "${commit_extra[@]}" commit --no-verify -m "$commit_msg" >/dev/null 2>&1; then
    ARCHITECT_VALIDATION_REASON="git commit fallo"
    printf '%s\n' "$ARCHITECT_VALIDATION_REASON"
    return 1
  fi
  return 0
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

  if ! fetch_comments_split pr "$repo_slug" "$pr_number"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] BLOCKED %s#%s (comments query failed)\n' "$repo_slug" "$pr_number"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Error consultando comentarios" "gh pr view fallo" "run:revisor,state:running"
    return 0
  fi

  local trusted_text=""
  trusted_text="$(cat -- "$trusted_comments_file")"
  if remote_has_idempotency_marker "$trusted_text" "$pr_number" "$head_before"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] IDEMPOTENT-SKIP %s#%s\n' "$repo_slug" "$pr_number"
    else
      apply_surface_state pr "$repo_slug" "$pr_number" "" "run:revisor,state:running" || log "no se pudo limpiar labels idempotentes en $repo_slug#$pr_number"
    fi
    return 0
  fi

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] AUDIT %s#%s (head_sha=%s)\n' "$repo_slug" "$pr_number" "$head_before"
    return 0
  fi

  if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:running" ""; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo marcar state:running" "gh pr edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug)." "run:revisor,state:running"
    return 0
  fi

  local clone_dir="$DATA_DIR/repos/${repo_slug//\//__}"
  local baseline_file="$DATA_DIR/repos/${repo_slug//\//__}.integrity.sha256"
  if ! ensure_clean_clone "$repo_slug" "$clone_dir" "$baseline_file"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo clonar/verificar el repositorio" "ensure_clean_clone fallo" "run:revisor,state:running"
    return 0
  fi

  local trusted_url=""
  if ! trusted_url="$(capture_trusted_remote_url "$clone_dir")"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo capturar TRUSTED_REMOTE_URL" "remote.origin.url vacio" "run:revisor,state:running"
    return 0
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
  pr_meta="$(gh pr view "$pr_number" --repo "$repo_slug" --json title,body,baseRefName,headRefName,isCrossRepository --jq '[((.title // "") | @base64), ((.body // "") | @base64), ((.baseRefName // "") | @base64), ((.headRefName // "") | @base64), (if .isCrossRepository then "true" else "false" end)] | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo leer metadata del PR" "gh pr view fallo" "run:revisor,state:running"
    return 0
  fi
  local t64="" b64="" base64_field="" head64="" cross_flag=""
  IFS=$'\x1f' read -r t64 b64 base64_field head64 cross_flag <<<"$pr_meta" || true
  local pr_title="" pr_body="" base_ref="" pr_head_ref="" is_cross=""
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
  pr_head_ref="$(printf '%s' "$head64" | base64 -d 2>/dev/null)" || {
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo decodificar headRefName" "base64 fallo" "run:revisor,state:running"
    return 0
  }
  is_cross="$cross_flag"

  local adr_count=0 adr_raw="" adr_path="" adrline
  while IFS= read -r adrline; do
    if [[ "$adrline" =~ ^[[:space:]]*ADR:[[:space:]]*(.+)[[:space:]]*$ ]]; then
      adr_count=$((adr_count + 1))
      adr_raw="${BASH_REMATCH[1]}"
      adr_raw="${adr_raw#"${adr_raw%%[![:space:]]*}"}"
      adr_raw="${adr_raw%"${adr_raw##*[![:space:]]}"}"
    fi
  done <<<"$pr_body"

  if [[ "$adr_count" -gt 1 ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Declaracion ADR ambigua" "el body contiene mas de una linea ADR:" "run:revisor,state:running"
    return 0
  fi
  if [[ "$adr_count" -eq 1 ]]; then
    # M-c: PRs from forks (isCrossRepository=true) are out of scope for ADR certification;
    # the poller only pushes to the same-repo origin, never to a fork.
    if [[ "$is_cross" == "true" ]]; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "PR cross-repository no soportado para certificacion ADR" "isCrossRepository=true" "run:revisor,state:running"
      return 0
    fi
    if ! adr_path="$(remote_validate_adr_path "$clone_dir" "$adr_raw")"; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "Ruta ADR invalida" "remote_validate_adr_path fallo" "run:revisor,state:running"
      return 0
    fi
    if [[ -z "$pr_head_ref" ]]; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "headRefName vacio" "no se puede pushear la certificacion" "run:revisor,state:running"
      return 0
    fi
  fi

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

  local diff_stat="" diff_text=""
  if ! diff_stat="$(git -C "$clone_dir" diff --stat "${base_oid}...${fetch_sha}" 2>/dev/null)"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo calcular el diff" "git diff --stat fallo" "run:revisor,state:running"
    return 0
  fi
  if ! diff_text="$(git -C "$clone_dir" diff "${base_oid}...${fetch_sha}" 2>/dev/null)"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo calcular el diff" "git diff fallo" "run:revisor,state:running"
    return 0
  fi

  local comments_text=""
  comments_text="$(cat -- "$context_comments_file")"

  local adr_current=""
  if [[ -n "$adr_path" ]]; then
    adr_current="$(cat -- "$clone_dir/$adr_path")" || {
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo leer el ADR actual" "cat fallo" "run:revisor,state:running"
      return 0
    }
  fi

  if ! remote_build_pr_prompt "$REVISOR_SKILL_MD" "$repo_slug" "$pr_number" "$head_before" "$pr_title" "$pr_body" "$comments_text" "$diff_stat" "$diff_text" "$MAX_DIFF_LINES" "$adr_path" "$adr_current" >"$prompt_file"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo ensamblar el prompt" "remote_build_pr_prompt fallo" "run:revisor,state:running"
    return 0
  fi

  local snap_file="$TMP_WORK/integrity.snapshot"
  if ! git_snapshot_integrity "$clone_dir" "$snap_file"; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo tomar snapshot de integridad" "git_snapshot_integrity fallo" "run:revisor,state:running"
    return 0
  fi

  local review_rc=0
  run_reviewer_with_retry pr "$clone_dir" "$prompt_file" "$out_file" "$err_file" || review_rc=$?

  if ! git_verify_integrity "$clone_dir" "$snap_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Integridad .git alterada" "git_verify_integrity fallo" "run:revisor,state:running"
    return 0
  fi

  local status_out=""
  status_out="$(git_safe "$clone_dir" status --porcelain 2>/dev/null)" || status_out="?"
  if [[ -n "$status_out" ]]; then
    git_safe "$clone_dir" reset --hard "$head_before" >/dev/null 2>&1 || true
    git_safe "$clone_dir" clean -fd >/dev/null 2>&1 || true
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "El revisor modifico el clon (read-only violado)" "git status no vacio" "run:revisor,state:running"
    return 0
  fi

  local head_after=""
  head_after="$(gh pr view "$pr_number" --repo "$repo_slug" --json headRefOid --jq '.headRefOid' 2>/dev/null)" || head_after=""
  if [[ -z "$head_after" || "$head_after" != "$head_before" ]]; then
    publish_blocked "$repo_slug" "$pr_number" "$head_before" "Cambio concurrente de head_sha" "head_before=$head_before head_after=$head_after" "run:revisor,state:running"
    return 0
  fi

  if [[ "$review_rc" -ne 0 ]]; then
    if [[ "$REVIEWER_FAILURE_KIND" == "cli" ]]; then
      local sanitized=""
      sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "La revision headless fallo (rc=$REVIEWER_CLI_RC)" "$sanitized" "run:revisor,state:running"
    else
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "Veredicto invalido" "El dictamen no cerro con un VERDICT: valido" "run:revisor,state:running"
    fi
    return 0
  fi

  local verdict_state="$REVIEWER_VERDICT_STATE"

  if [[ "$verdict_state" == "state:approved" && -n "$adr_path" ]]; then
    local adr_new_file="$TMP_WORK/adr_new"
    if ! remote_extract_adr_content_file "$out_file" >"$adr_new_file"; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "Bloque ADR ausente, duplicado o vacio" "remote_extract_adr_content_file fallo" "run:revisor,state:running"
      return 0
    fi
    if cmp -s -- "$adr_new_file" "$clone_dir/$adr_path"; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "El bloque ADR no introduce cambios" "certificacion vacia" "run:revisor,state:running"
      return 0
    fi
    if ! cp -- "$adr_new_file" "$clone_dir/$adr_path"; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo escribir el ADR" "cp fallo" "run:revisor,state:running"
      return 0
    fi
    if ! only_adr_modified "$clone_dir" "$adr_path"; then
      git_safe "$clone_dir" checkout -- "$adr_path" >/dev/null 2>&1 || true
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "Cambios fuera del ADR en el clon" "status con entradas inesperadas" "run:revisor,state:running"
      return 0
    fi
    local adr_diff_file="$TMP_WORK/adr_diff"
    if ! git_safe "$clone_dir" diff -- "$adr_path" >"$adr_diff_file" 2>/dev/null; then
      git_safe "$clone_dir" checkout -- "$adr_path" >/dev/null 2>&1 || true
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo calcular el diff del ADR" "git diff fallo" "run:revisor,state:running"
      return 0
    fi
    if ! remote_scan_diff_secrets_file "$adr_diff_file"; then
      git_safe "$clone_dir" checkout -- "$adr_path" >/dev/null 2>&1 || true
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "Secreto detectado en el ADR" "remote_scan_diff_secrets_file fallo" "run:revisor,state:running"
      return 0
    fi
    if ! git_safe "$clone_dir" add -- "$adr_path"; then
      git_safe "$clone_dir" checkout -- "$adr_path" >/dev/null 2>&1 || true
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo preparar el commit del ADR" "git add fallo" "run:revisor,state:running"
      return 0
    fi
    local -a commit_extra=()
    if [[ -z "$(git_safe "$clone_dir" config user.email 2>/dev/null)" || -z "$(git_safe "$clone_dir" config user.name 2>/dev/null)" ]]; then
      commit_extra=(-c user.name=skills-agents-poller -c user.email=poller@localhost)
    fi
    if ! git_safe "$clone_dir" "${commit_extra[@]}" commit --no-verify -m "docs(adr): certify PR #$pr_number in $(basename -- "$adr_path")" >/dev/null 2>&1; then
      git_safe "$clone_dir" reset --hard "$head_before" >/dev/null 2>&1 || true
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo commitear el ADR" "git commit fallo" "run:revisor,state:running"
      return 0
    fi
    if ! git_push_trusted "$clone_dir" "$trusted_url" "HEAD:refs/heads/$pr_head_ref" >/dev/null 2>&1; then
      git_safe "$clone_dir" reset --hard "$head_before" >/dev/null 2>&1 || true
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "Push rechazado (non-fast-forward o remoto)" "git_push_trusted fallo" "run:revisor,state:running"
      return 0
    fi
    local certified_sha=""
    certified_sha="$(git_safe "$clone_dir" rev-parse HEAD)" || certified_sha=""
    if [[ -z "$certified_sha" ]]; then
      publish_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo obtener CERTIFIED_SHA" "git rev-parse fallo" "run:revisor,state:running"
      return 0
    fi
    local stripped=""
    stripped="$(strip_adr_block "$(remote_sanitize_output "$(cat -- "$out_file")")")"
    {
      printf '### [Revisor Técnico] — Auditoría Remota\n\n'
      printf 'PR #%s\n' "$pr_number"
      printf 'ADR certificado: %s\n' "$adr_path"
      printf 'head_sha_before: %s\n' "$head_before"
      printf 'certified_sha: %s\n\n' "$certified_sha"
      printf 'Squash & Merge: verificar head_sha == %s antes de mergear.\n\n' "$certified_sha"
      printf '%s\n\n' "$stripped"
      remote_idempotency_marker "$pr_number" "$head_before" || true
      remote_idempotency_marker "$pr_number" "$certified_sha" || true
    } >"$comment_file"

    if ! post_surface_comment pr "$repo_slug" "$pr_number" "$comment_file"; then
      log "no se pudo publicar el dictamen certificado en $repo_slug#$pr_number"
      apply_surface_state pr "$repo_slug" "$pr_number" "state:blocked" "run:revisor,state:running" || log "no se pudo aplicar state:blocked en $repo_slug#$pr_number"
      log_blocked pr "$repo_slug" "$pr_number" "No se pudo publicar el dictamen certificado" "gh pr comment fallo"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:approved" "run:revisor,state:running,state:needs-changes,state:blocked,state:waiting-human"; then
      log "dictamen publicado pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  if [[ "$verdict_state" == "state:approved" ]]; then
    {
      printf '### [Revisor Técnico] — Auditoría Remota\n\n'
      printf 'PR #%s\n' "$pr_number"
      printf 'head_sha: %s\n\n' "$head_before"
      remote_sanitize_output "$(cat -- "$out_file")"
      printf '\n\n'
      remote_idempotency_marker "$pr_number" "$head_before" || true
    } >"$comment_file"
    if ! post_surface_comment pr "$repo_slug" "$pr_number" "$comment_file"; then
      log "no se pudo publicar el dictamen en $repo_slug#$pr_number"
      apply_surface_state pr "$repo_slug" "$pr_number" "state:blocked" "run:revisor,state:running" || log "no se pudo aplicar state:blocked en $repo_slug#$pr_number"
      log_blocked pr "$repo_slug" "$pr_number" "No se pudo publicar el dictamen" "gh pr comment fallo"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:approved" "run:revisor,state:running,state:needs-changes,state:blocked,state:waiting-human"; then
      log "dictamen publicado pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  if [[ "$verdict_state" == "state:needs-changes" ]]; then
    git_safe "$clone_dir" reset --hard "$head_before" >/dev/null 2>&1 || true
    git_safe "$clone_dir" clean -fd >/dev/null 2>&1 || true
    {
      printf '### [Revisor Técnico] — Auditoría Remota\n\n'
      printf 'PR #%s\n' "$pr_number"
      printf 'head_sha: %s\n\n' "$head_before"
      remote_sanitize_output "$(cat -- "$out_file")"
      printf '\n\n'
      remote_idempotency_marker "$pr_number" "$head_before" || true
    } >"$comment_file"
    if ! post_surface_comment pr "$repo_slug" "$pr_number" "$comment_file"; then
      log "no se pudo publicar el dictamen en $repo_slug#$pr_number"
      apply_surface_state pr "$repo_slug" "$pr_number" "state:blocked" "run:revisor,state:running" || log "no se pudo aplicar state:blocked en $repo_slug#$pr_number"
      log_blocked pr "$repo_slug" "$pr_number" "No se pudo publicar el dictamen" "gh pr comment fallo"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:needs-changes" "run:revisor,state:running,state:approved,state:blocked"; then
      log "dictamen publicado pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  publish_blocked "$repo_slug" "$pr_number" "$head_before" "Veredicto invalido" "estado no reconocido" "run:revisor,state:running"
  return 0
}

process_issue_revisor() {
  local repo_slug="$1"
  local issue_number="$2"
  local labels_csv="$3"

  local verdict_out=""
  local label_rc=0
  verdict_out="$(remote_validate_labels "$labels_csv")" || label_rc=$?
  if [[ "$label_rc" -ne 0 ]]; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] BLOCKED-ISSUE %s#%s (%s)\n' "$repo_slug" "$issue_number" "$verdict_out"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    local remove_csv
    remove_csv="$(build_remove_list "$labels_csv")"
    publish_issue_blocked "$repo_slug" "$issue_number" "Conflicto de labels" "$verdict_out" "$remove_csv"
    return 0
  fi

  local issue_meta=""
  local meta_rc=0
  issue_meta="$(gh issue view "$issue_number" --repo "$repo_slug" --json title,body --jq '[((.title // "") | @base64), ((.body // "") | @base64)] | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] BLOCKED-ISSUE %s#%s (metadata query failed)\n' "$repo_slug" "$issue_number"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    publish_issue_blocked "$repo_slug" "$issue_number" "No se pudo leer metadata del Issue" "gh issue view fallo" "run:revisor,state:running"
    return 0
  fi

  local t64="" b64=""
  IFS=$'\x1f' read -r t64 b64 <<<"$issue_meta" || true
  local issue_title="" issue_body=""
  issue_title="$(printf '%s' "$t64" | base64 -d 2>/dev/null)" || {
    publish_issue_blocked "$repo_slug" "$issue_number" "No se pudo decodificar el titulo" "base64 fallo" "run:revisor,state:running"
    return 0
  }
  issue_body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || {
    publish_issue_blocked "$repo_slug" "$issue_number" "No se pudo decodificar el body" "base64 fallo" "run:revisor,state:running"
    return 0
  }

  if ! fetch_comments_split issue "$repo_slug" "$issue_number"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] BLOCKED-ISSUE %s#%s (comments query failed)\n' "$repo_slug" "$issue_number"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    publish_issue_blocked "$repo_slug" "$issue_number" "Error consultando comentarios" "gh issue view fallo" "run:revisor,state:running"
    return 0
  fi

  local issue_hash=""
  issue_hash="$(remote_issue_hash "$issue_title" "$issue_body")"

  local issue_marker=""
  if ! issue_marker="$(remote_issue_idempotency_marker "$issue_number" "$issue_hash")"; then
    publish_issue_blocked "$repo_slug" "$issue_number" "No se pudo construir el marcador de Issue" "issue_hash invalido" "run:revisor,state:running"
    return 0
  fi

  if grep -Fq -- "$issue_marker" "$trusted_comments_file"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] IDEMPOTENT-SKIP-ISSUE %s#%s (hash=%s)\n' "$repo_slug" "$issue_number" "$issue_hash"
    else
      apply_surface_state issue "$repo_slug" "$issue_number" "" "run:revisor,state:running" || log "no se pudo limpiar labels idempotentes en issue $repo_slug#$issue_number"
    fi
    return 0
  fi

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] AUDIT-ISSUE %s#%s (hash=%s)\n' "$repo_slug" "$issue_number" "$issue_hash"
    return 0
  fi

  if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:running" ""; then
    publish_issue_blocked "$repo_slug" "$issue_number" "No se pudo marcar state:running" "gh issue edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug)." "run:revisor,state:running"
    return 0
  fi

  local comments_text=""
  comments_text="$(cat -- "$context_comments_file")"

  if ! remote_build_order_prompt "$REVISOR_SKILL_MD" "$repo_slug" "$issue_number" "$issue_title" "$issue_body" "$comments_text" >"$prompt_file"; then
    publish_issue_blocked "$repo_slug" "$issue_number" "No se pudo ensamblar el prompt" "remote_build_order_prompt fallo" "run:revisor,state:running"
    return 0
  fi

  local review_rc=0
  run_reviewer_with_retry order "$TMP_WORK" "$prompt_file" "$out_file" "$err_file" || review_rc=$?

  if [[ "$review_rc" -ne 0 ]]; then
    if [[ "$REVIEWER_FAILURE_KIND" == "cli" ]]; then
      local sanitized=""
      sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
      publish_issue_blocked "$repo_slug" "$issue_number" "La revision headless fallo (rc=$REVIEWER_CLI_RC)" "$sanitized" "run:revisor,state:running"
    else
      publish_issue_blocked "$repo_slug" "$issue_number" "Veredicto invalido" "El dictamen no cerro con un VERDICT: valido" "run:revisor,state:running"
    fi
    return 0
  fi

  local verdict_state="$REVIEWER_VERDICT_STATE"
  if [[ "$verdict_state" != "state:go" && "$verdict_state" != "state:needs-changes" ]]; then
    publish_issue_blocked "$repo_slug" "$issue_number" "Veredicto invalido" "El dictamen no mapeo a un estado de orden valido" "run:revisor,state:running"
    return 0
  fi

  {
    printf '### [Revisor Técnico] — Auditoría de Orden\n\n'
    printf 'Issue #%s\n\n' "$issue_number"
    remote_sanitize_output "$(cat -- "$out_file")"
    printf '\n\n'
    remote_issue_idempotency_marker "$issue_number" "$issue_hash" || true
  } >"$comment_file"

  if ! post_surface_comment issue "$repo_slug" "$issue_number" "$comment_file"; then
    log "no se pudo publicar el dictamen en issue $repo_slug#$issue_number"
    apply_surface_state issue "$repo_slug" "$issue_number" "state:blocked" "run:revisor,state:running" || log "no se pudo aplicar state:blocked en issue $repo_slug#$issue_number"
    log_blocked issue "$repo_slug" "$issue_number" "No se pudo publicar el dictamen" "gh issue comment fallo"
    blocked_count=$((blocked_count + 1))
    return 0
  fi

  if [[ "$verdict_state" == "state:go" ]]; then
    if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:go" "run:revisor,state:running,state:needs-changes,state:blocked"; then
      log "dictamen publicado pero la transicion de labels fallo en issue $repo_slug#$issue_number"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
  else
    if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:needs-changes" "run:revisor,state:running,state:go,state:blocked"; then
      log "dictamen publicado pero la transicion de labels fallo en issue $repo_slug#$issue_number"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
  fi

  return 0
}

# --- run:ingeniero sequences (PDR-009 / MS4) -------------------------------

# process_issue_engineer <repo_slug> <issue_number> <labels_csv>
process_issue_engineer() {
  local repo_slug="$1"
  local issue_number="$2"
  local labels_csv="$3"

  local remove_base="run:ingeniero,state:go,state:needs-changes,state:running"

  local label_out="" label_rc=0
  label_out="$(remote_validate_labels "$labels_csv")" || label_rc=$?
  if [[ "$label_rc" -ne 0 ]]; then
    engineer_issue_block "$repo_slug" "$issue_number" "Conflicto de labels" "$label_out" "$remove_base"
    return 0
  fi
  if ! label_csv_has "$labels_csv" "state:go"; then
    engineer_issue_block "$repo_slug" "$issue_number" "Issue requiere state:go antes de run:ingeniero" "state:go ausente" "$remove_base"
    return 0
  fi
  if ! engineer_cmd_validate; then
    engineer_issue_block "$repo_slug" "$issue_number" "ENGINEER_CMD invalido" "revisar configuracion ENGINEER_CMD" "$remove_base"
    return 0
  fi
  local skill_md=""
  if ! skill_md="$(engineer_skill_resolve)"; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo resolver el skill ingeniero-sprint" "remote_resolve_engineer_skill fallo" "$remove_base"
    return 0
  fi

  local issue_meta="" meta_rc=0
  issue_meta="$(gh issue view "$issue_number" --repo "$repo_slug" --json title,body --jq '[((.title // "") | @base64), ((.body // "") | @base64)] | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo leer metadata del Issue" "gh issue view fallo" "$remove_base"
    return 0
  fi
  local t64="" b64=""
  IFS=$'\x1f' read -r t64 b64 <<<"$issue_meta" || true
  local issue_title="" issue_body=""
  issue_title="$(printf '%s' "$t64" | base64 -d 2>/dev/null)" || {
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo decodificar el titulo" "base64 fallo" "$remove_base"
    return 0
  }
  issue_body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || {
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo decodificar el body" "base64 fallo" "$remove_base"
    return 0
  }

  local allowed_paths=""
  local ap_err_issue="$TMP_WORK/allowed_paths_issue.err"
  if ! allowed_paths="$(remote_parse_allowed_paths "$issue_body" 2>"$ap_err_issue")"; then
    local ap_reason=""
    ap_reason="$(remote_sanitize_error "$(cat -- "$ap_err_issue" 2>/dev/null || true)" 5)"
    if [[ -z "$ap_reason" ]]; then
      ap_reason="remote_parse_allowed_paths fallo"
    fi
    engineer_issue_block "$repo_slug" "$issue_number" "ALLOWED_PATHS ausente o invalido" "$ap_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del Issue, no en un comentario." "$remove_base"
    return 0
  fi

  if ! fetch_comments_split issue "$repo_slug" "$issue_number"; then
    engineer_issue_block "$repo_slug" "$issue_number" "Error consultando comentarios" "gh issue view fallo" "$remove_base"
    return 0
  fi
  local trusted_text=""
  trusted_text="$(cat -- "$trusted_comments_file")"
  local prev_runs=""
  prev_runs="$(remote_count_engineer_runs "$trusted_text" issue "$issue_number")"
  if [[ "$prev_runs" -ge "$MAX_ENGINEER_RUNS" ]]; then
    engineer_issue_block "$repo_slug" "$issue_number" "Presupuesto MAX_ENGINEER_RUNS agotado" "prev_runs=$prev_runs" "$remove_base"
    return 0
  fi

  local open_pr_count=""
  open_pr_count="$(gh pr list --repo "$repo_slug" --head "ms/issue-$issue_number" --state open --json number --jq 'length' 2>/dev/null)" || open_pr_count=""
  if [[ "$open_pr_count" =~ ^[0-9]+$ ]] && (( open_pr_count > 0 )); then
    engineer_issue_block "$repo_slug" "$issue_number" "Ya existe un PR abierto para la rama" "activar run:ingeniero en el PR" "$remove_base"
    return 0
  fi

  local next_run=$((prev_runs + 1))

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] ENGINEER-ISSUE %s#%s (branch=ms/issue-%s, run=%s/%s)\n' \
      "$repo_slug" "$issue_number" "$issue_number" "$next_run" "$MAX_ENGINEER_RUNS"
    return 0
  fi

  local marker=""
  marker="$(remote_engineer_run_marker issue "$issue_number" "$next_run" 2>/dev/null)" || marker=""

  local adr_count=0 adr_raw="" adrline
  while IFS= read -r adrline; do
    if [[ "$adrline" =~ ^[[:space:]]*ADR:[[:space:]]*(.+)[[:space:]]*$ ]]; then
      adr_count=$((adr_count + 1))
      adr_raw="${BASH_REMATCH[1]}"
      adr_raw="${adr_raw#"${adr_raw%%[![:space:]]*}"}"
      adr_raw="${adr_raw%"${adr_raw##*[![:space:]]}"}"
    fi
  done <<<"$issue_body"
  if (( adr_count > 1 )); then
    engineer_issue_block "$repo_slug" "$issue_number" "Declaracion ADR ambigua" "el body contiene mas de una linea ADR:" "$remove_base"
    return 0
  fi

  local clone_dir="$DATA_DIR/repos/${repo_slug//\//__}"
  local baseline_file="$DATA_DIR/repos/${repo_slug//\//__}.integrity.sha256"

  if ! ensure_clean_clone "$repo_slug" "$clone_dir" "$baseline_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo clonar/verificar el repositorio" "ensure_clean_clone fallo" "$remove_base"
    return 0
  fi
  local trusted_url=""
  if ! trusted_url="$(capture_trusted_remote_url "$clone_dir")"; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo capturar TRUSTED_REMOTE_URL" "remote.origin.url vacio" "$remove_base"
    return 0
  fi

  local default_branch=""
  default_branch="$(gh repo view "$repo_slug" --json defaultBranchRef --jq '.defaultBranchRef.name' 2>/dev/null)" || default_branch=""
  if [[ -z "$default_branch" ]]; then
    # M3: `main` is only a test/fallback default; production resolves via gh repo view.
    default_branch="main"
  fi

  if ! git -C "$clone_dir" fetch --prune origin >/dev/null 2>&1; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo actualizar el clon" "git fetch --prune fallo" "$remove_base"
    return 0
  fi
  if git -C "$clone_dir" rev-parse --verify --quiet "refs/remotes/origin/ms/issue-$issue_number" >/dev/null 2>&1; then
    engineer_issue_block "$repo_slug" "$issue_number" "La rama remota origin/ms/issue-$issue_number ya existe sin PR" "fail-closed para no sobreescribirla" "$remove_base"
    return 0
  fi

  local branch="ms/issue-$issue_number"
  if ! git_safe "$clone_dir" checkout -B "$branch" "origin/$default_branch" >/dev/null 2>&1; then
    engineer_issue_block "$repo_slug" "$issue_number" "Checkout de la rama base fallo" "origin/$default_branch" "$remove_base"
    return 0
  fi
  if ! git_safe "$clone_dir" clean -fdx >/dev/null 2>&1; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo limpiar el clon" "git clean fallo" "$remove_base"
    return 0
  fi
  local base_sha=""
  base_sha="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || base_sha=""
  if [[ -z "$base_sha" ]]; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo resolver la base" "git rev-parse fallo" "$remove_base"
    return 0
  fi

  local adr_path=""
  if (( adr_count == 1 )); then
    if ! adr_path="$(remote_validate_adr_path "$clone_dir" "$adr_raw" 2>/dev/null)"; then
      engineer_issue_block "$repo_slug" "$issue_number" "Ruta ADR invalida" "remote_validate_adr_path fallo" "$remove_base"
      return 0
    fi
  fi

  local snap_file="$TMP_WORK/eng_integrity.snapshot"
  if ! git_snapshot_integrity "$clone_dir" "$snap_file"; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo tomar snapshot de integridad" "git_snapshot_integrity fallo" "$remove_base"
    return 0
  fi

  # m1: state:running is applied after clone preparation; a crash in this window
  # leaves run:ingeniero set so the next tick retries preparation.
  if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:running" ""; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo marcar state:running" "gh issue edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug)." "$remove_base"
    return 0
  fi

  local gov_notes=""
  gov_notes="$(read_repo_governance_notes "$clone_dir")"
  local feedback=""
  feedback="$(cat -- "$trusted_comments_file")"

  if ! remote_build_engineer_prompt issue "$skill_md" "$repo_slug" "$issue_number" "$issue_title" "$issue_body" "$feedback" "$allowed_paths" "$gov_notes" "" >"$prompt_file"; then
    engineer_issue_block "$repo_slug" "$issue_number" "No se pudo ensamblar el prompt" "remote_build_engineer_prompt fallo" "$remove_base"
    return 0
  fi

  local eng_rc=0
  run_agent_headless "$clone_dir" "$ENGINEER_TIMEOUT_SEC" "$prompt_file" "$out_file" "$err_file" "$ENGINEER_CMD" || eng_rc=$?

  if ! git_verify_integrity "$clone_dir" "$snap_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "Integridad .git alterada" "git_verify_integrity fallo" "$remove_base" "$marker"
    return 0
  fi

  if [[ "$eng_rc" -ne 0 ]]; then
    local sanitized=""
    sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "La ejecucion headless fallo (rc=$eng_rc)" "$sanitized" "$remove_base" "$marker"
    return 0
  fi

  local verdict_state="" verdict_rc=0
  verdict_state="$(remote_extract_verdict_file engineer "$out_file")" || verdict_rc=$?
  if [[ "$verdict_rc" -ne 0 || "$verdict_state" == "state:blocked" ]]; then
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "Veredicto invalido o BLOCKED" "el dictamen no cerro con VERDICT: DONE" "$remove_base" "$marker"
    return 0
  fi

  local fallback_msg="feat(ms): issue #$issue_number - $(printf '%s' "$issue_title" | tr '\n' ' ' | cut -c1-80)"
  if ! validate_engineer_output_and_commit "$clone_dir" "$base_sha" "$allowed_paths" "$out_file" "$fallback_msg"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "Salida del ingeniero rechazada" "$ENGINEER_VALIDATION_REASON" "$remove_base" "$marker"
    return 0
  fi

  if ! git_push_trusted "$clone_dir" "$trusted_url" "HEAD:refs/heads/$branch" >/dev/null 2>&1; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "Push rechazado (non-fast-forward o remoto)" "git_push_trusted fallo" "$remove_base" "$marker"
    return 0
  fi

  local pr_body_file="$TMP_WORK/eng_pr_body"
  {
    printf 'Closes #%s\n\n' "$issue_number"
    printf '### [Ingeniero] — Implementación Remota\n\n'
    printf 'Issue #%s\n\n' "$issue_number"
    remote_sanitize_output "$(cat -- "$out_file")"
    printf '\n\n'
    printf 'ALLOWED_PATHS:\n%s\nEND_ALLOWED_PATHS\n\n' "$allowed_paths"
    if [[ -n "$adr_path" ]]; then printf 'ADR: %s\n\n' "$adr_path"; fi
    remote_engineer_run_marker issue "$issue_number" "$next_run" || true
  } >"$pr_body_file"

  local pr_url="" pr_rc=0
  pr_url="$(gh pr create --repo "$repo_slug" --head "$branch" --base "$default_branch" --title "feat(ms): issue #$issue_number - $issue_title" --body-file "$pr_body_file" 2>/dev/null)" || pr_rc=$?
  if [[ "$pr_rc" -ne 0 || -z "$pr_url" ]]; then
    local rb_detail="gh pr create fallo; rama $branch eliminada por rollback"
    if ! git_push_trusted "$clone_dir" "$trusted_url" ":refs/heads/$branch" >/dev/null 2>&1; then
      rb_detail="gh pr create fallo; la rama $branch quedo huerfana y requiere limpieza manual"
    fi
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "No se pudo crear el PR" "$rb_detail" "$remove_base" "$marker"
    return 0
  fi

  local created_pr=""
  pr_url="${pr_url%%$'\n'*}"
  if [[ "$pr_url" =~ /pull/([0-9]+) ]]; then
    created_pr="${BASH_REMATCH[1]}"
  else
    created_pr="$(gh pr list --repo "$repo_slug" --head "$branch" --state open --json number --jq '(.[0].number // empty)' 2>/dev/null)" || created_pr=""
  fi
  if [[ -z "$created_pr" || ! "$created_pr" =~ ^[1-9][0-9]*$ ]]; then
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "PR creado pero no se pudo resolver su numero" "verificar $branch manualmente" "$remove_base" "$marker"
    return 0
  fi

  apply_surface_state pr "$repo_slug" "$created_pr" "state:waiting-human" "" || log "no se pudo aplicar state:waiting-human al PR $repo_slug#$created_pr"

  {
    printf '### [Ingeniero] — Implementación Remota\n\n'
    printf 'PR creado: #%s\n' "$created_pr"
    if [[ "$pr_url" == http* ]]; then printf 'Enlace: %s\n' "$pr_url"; fi
    printf '\n'
    remote_sanitize_output "$(cat -- "$out_file")"
    printf '\n\n'
    remote_engineer_run_marker issue "$issue_number" "$next_run" || true
  } >"$comment_file"
  if ! post_surface_comment issue "$repo_slug" "$issue_number" "$comment_file"; then
    publish_engineer_issue_blocked "$repo_slug" "$issue_number" "No se pudo comentar el PR creado" "gh issue comment fallo" "$remove_base" "$marker"
    return 0
  fi

  if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:waiting-human" "run:ingeniero,state:running,state:go,state:needs-changes,state:blocked"; then
    log "PR creado pero la transicion de labels del Issue fallo; $repo_slug#$issue_number queda en state:running"
    blocked_count=$((blocked_count + 1))
    return 0
  fi
  return 0
}

# process_pr_engineer <repo_slug> <pr_number> <head_before> <labels_csv>
process_pr_engineer() {
  local repo_slug="$1"
  local pr_number="$2"
  local head_before="$3"
  local labels_csv="$4"

  local remove_base="run:ingeniero,state:needs-changes,state:running"

  local label_out="" label_rc=0
  label_out="$(remote_validate_labels "$labels_csv")" || label_rc=$?
  if [[ "$label_rc" -ne 0 ]]; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "Conflicto de labels" "$label_out" "$remove_base"
    return 0
  fi
  if ! label_csv_has "$labels_csv" "state:needs-changes"; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "PR requiere state:needs-changes antes de run:ingeniero" "state:needs-changes ausente" "$remove_base"
    return 0
  fi
  if ! engineer_cmd_validate; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "ENGINEER_CMD invalido" "revisar configuracion ENGINEER_CMD" "$remove_base"
    return 0
  fi
  local skill_md=""
  if ! skill_md="$(engineer_skill_resolve)"; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo resolver el skill ingeniero-sprint" "remote_resolve_engineer_skill fallo" "$remove_base"
    return 0
  fi

  local pr_meta="" meta_rc=0
  pr_meta="$(gh pr view "$pr_number" --repo "$repo_slug" --json title,body,baseRefName,headRefName,isCrossRepository --jq '[((.title // "") | @base64), ((.body // "") | @base64), ((.baseRefName // "") | @base64), ((.headRefName // "") | @base64), (if .isCrossRepository then "true" else "false" end)] | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo leer metadata del PR" "gh pr view fallo" "$remove_base"
    return 0
  fi
  local t64="" b64="" base64_field="" head64="" cross_flag=""
  IFS=$'\x1f' read -r t64 b64 base64_field head64 cross_flag <<<"$pr_meta" || true
  local pr_title="" pr_body="" base_ref="" pr_head_ref="" is_cross=""
  pr_title="$(printf '%s' "$t64" | base64 -d 2>/dev/null)" || pr_title=""
  pr_body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || pr_body=""
  base_ref="$(printf '%s' "$base64_field" | base64 -d 2>/dev/null)" || base_ref=""
  pr_head_ref="$(printf '%s' "$head64" | base64 -d 2>/dev/null)" || pr_head_ref=""
  is_cross="${cross_flag:-false}"

  if [[ "$is_cross" == "true" ]]; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "PR cross-repository no soportado" "isCrossRepository=true" "$remove_base"
    return 0
  fi
  if [[ -z "$pr_head_ref" ]]; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "headRefName vacio" "no se puede pushear la correccion" "$remove_base"
    return 0
  fi

  if ! fetch_comments_split pr "$repo_slug" "$pr_number"; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "Error consultando comentarios" "gh pr view fallo" "$remove_base"
    return 0
  fi
  local pr_trusted=""
  pr_trusted="$(cat -- "$trusted_comments_file")"
  local feedback=""
  feedback="$(cat -- "$trusted_last_comments_file")"
  local pr_runs=""
  pr_runs="$(remote_count_engineer_runs "$pr_trusted" pr "$pr_number")"

  local issue_link=""
  if [[ "$pr_body" =~ [Cc]loses[[:space:]]+#([0-9]+) ]]; then
    issue_link="${BASH_REMATCH[1]}"
  fi

  local allowed_paths=""
  local ap_err_pr="$TMP_WORK/allowed_paths_pr.err"
  local ap_err_issue="$TMP_WORK/allowed_paths_issue.err"
  if ! allowed_paths="$(remote_parse_allowed_paths "$pr_body" 2>"$ap_err_pr")"; then
    local pr_reason=""
    pr_reason="$(remote_sanitize_error "$(cat -- "$ap_err_pr" 2>/dev/null || true)" 5)"
    if [[ -z "$pr_reason" ]]; then
      pr_reason="remote_parse_allowed_paths fallo"
    fi
    if [[ -n "$issue_link" ]]; then
      local linked_body="" issue_reason=""
      if ! linked_body="$(gh issue view "$issue_link" --repo "$repo_slug" --json body --jq '.body' 2>/dev/null)"; then
        issue_reason="no se pudo leer el body del Issue #$issue_link (gh issue view fallo)"
        engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "ALLOWED_PATHS ausente o invalido" "PR #$pr_number: $pr_reason | Issue #$issue_link: $issue_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del PR o del Issue enlazado (Closes #N), no en un comentario." "$remove_base"
        return 0
      fi
      if ! allowed_paths="$(remote_parse_allowed_paths "$linked_body" 2>"$ap_err_issue")"; then
        issue_reason="$(remote_sanitize_error "$(cat -- "$ap_err_issue" 2>/dev/null || true)" 5)"
        if [[ -z "$issue_reason" ]]; then
          issue_reason="remote_parse_allowed_paths fallo"
        fi
        engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "ALLOWED_PATHS ausente o invalido" "PR #$pr_number: $pr_reason | Issue #$issue_link: $issue_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del PR o del Issue enlazado (Closes #N), no en un comentario." "$remove_base"
        return 0
      fi
    else
      engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "ALLOWED_PATHS ausente o invalido" "PR #$pr_number: $pr_reason. El bloque ALLOWED_PATHS: ... END_ALLOWED_PATHS (en lineas separadas) debe estar en el body del PR o del Issue enlazado (Closes #N), no en un comentario." "$remove_base"
      return 0
    fi
  fi

  local issue_runs=0
  if [[ -n "$issue_link" ]]; then
    if fetch_comments_split issue "$repo_slug" "$issue_link"; then
      issue_runs="$(remote_count_engineer_runs "$(cat -- "$trusted_comments_file")" issue "$issue_link")"
    fi
  fi
  local total_runs=$((pr_runs + issue_runs))
  if (( total_runs >= MAX_ENGINEER_RUNS )); then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "Presupuesto MAX_ENGINEER_RUNS agotado" "total_runs=$total_runs (PR+Issue)" "$remove_base"
    return 0
  fi
  local next_run=$((total_runs + 1))

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] ENGINEER-PR %s#%s (head_sha=%s, run=%s/%s)\n' \
      "$repo_slug" "$pr_number" "$head_before" "$next_run" "$MAX_ENGINEER_RUNS"
    return 0
  fi

  local marker=""
  marker="$(remote_engineer_run_marker pr "$pr_number" "$next_run" 2>/dev/null)" || marker=""

  local clone_dir="$DATA_DIR/repos/${repo_slug//\//__}"
  local baseline_file="$DATA_DIR/repos/${repo_slug//\//__}.integrity.sha256"

  if ! ensure_clean_clone "$repo_slug" "$clone_dir" "$baseline_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo clonar/verificar el repositorio" "ensure_clean_clone fallo" "$remove_base"
    return 0
  fi
  local trusted_url=""
  if ! trusted_url="$(capture_trusted_remote_url "$clone_dir")"; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo capturar TRUSTED_REMOTE_URL" "remote.origin.url vacio" "$remove_base"
    return 0
  fi

  if ! git -C "$clone_dir" fetch --force origin "pull/${pr_number}/head" >/dev/null 2>&1; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo obtener pull/${pr_number}/head" "git fetch fallo" "$remove_base"
    return 0
  fi
  local fetch_sha=""
  fetch_sha="$(git -C "$clone_dir" rev-parse FETCH_HEAD 2>/dev/null)" || fetch_sha=""
  if [[ -z "$fetch_sha" || "$fetch_sha" != "$head_before" ]]; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "FETCH_HEAD no coincide con head_sha" "head_before=$head_before fetch_sha=$fetch_sha" "$remove_base"
    return 0
  fi
  if ! git_safe "$clone_dir" checkout --detach --force "$fetch_sha" >/dev/null 2>&1; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "Checkout efimero fallo" "git checkout fallo" "$remove_base"
    return 0
  fi
  if ! git_safe "$clone_dir" clean -fdx >/dev/null 2>&1; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo limpiar el clon" "git clean fallo" "$remove_base"
    return 0
  fi
  local base_sha="$head_before"

  # I3: fetch the PR base for diff_stat; a failure degrades the prompt with an empty
  # diff_stat instead of blocking.
  local diff_stat=""
  if git -C "$clone_dir" fetch --force origin "$base_ref" >/dev/null 2>&1; then
    diff_stat="$(git_safe "$clone_dir" diff --stat "origin/$base_ref...HEAD" 2>/dev/null)" || diff_stat=""
  fi

  local snap_file="$TMP_WORK/eng_integrity.snapshot"
  if ! git_snapshot_integrity "$clone_dir" "$snap_file"; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo tomar snapshot de integridad" "git_snapshot_integrity fallo" "$remove_base"
    return 0
  fi

  if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:running" ""; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo marcar state:running" "gh pr edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug)." "$remove_base"
    return 0
  fi

  local gov_notes=""
  gov_notes="$(read_repo_governance_notes "$clone_dir")"

  if ! remote_build_engineer_prompt pr "$skill_md" "$repo_slug" "$pr_number" "$pr_title" "$pr_body" "$feedback" "$allowed_paths" "$gov_notes" "$diff_stat" >"$prompt_file"; then
    engineer_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo ensamblar el prompt" "remote_build_engineer_prompt fallo" "$remove_base"
    return 0
  fi

  local eng_rc=0
  run_agent_headless "$clone_dir" "$ENGINEER_TIMEOUT_SEC" "$prompt_file" "$out_file" "$err_file" "$ENGINEER_CMD" || eng_rc=$?

  if ! git_verify_integrity "$clone_dir" "$snap_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Integridad .git alterada" "git_verify_integrity fallo" "$remove_base" "$marker"
    return 0
  fi

  if [[ "$eng_rc" -ne 0 ]]; then
    local sanitized=""
    sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "La ejecucion headless fallo (rc=$eng_rc)" "$sanitized" "$remove_base" "$marker"
    return 0
  fi

  local verdict_state="" verdict_rc=0
  verdict_state="$(remote_extract_verdict_file engineer "$out_file")" || verdict_rc=$?
  if [[ "$verdict_rc" -ne 0 || "$verdict_state" == "state:blocked" ]]; then
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Veredicto invalido o BLOCKED" "el dictamen no cerro con VERDICT: DONE" "$remove_base" "$marker"
    return 0
  fi

  local fallback_msg="fix(pr): apply feedback for #$pr_number"
  if ! validate_engineer_output_and_commit "$clone_dir" "$base_sha" "$allowed_paths" "$out_file" "$fallback_msg"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Salida del ingeniero rechazada" "$ENGINEER_VALIDATION_REASON" "$remove_base" "$marker"
    return 0
  fi

  local head_after=""
  head_after="$(gh pr view "$pr_number" --repo "$repo_slug" --json headRefOid --jq '.headRefOid' 2>/dev/null)" || head_after=""
  if [[ -z "$head_after" || "$head_after" != "$head_before" ]]; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Cambio concurrente de head_sha" "head_before=$head_before head_after=$head_after" "$remove_base" "$marker"
    return 0
  fi

  if ! git_push_trusted "$clone_dir" "$trusted_url" "HEAD:refs/heads/$pr_head_ref" >/dev/null 2>&1; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Push rechazado (non-fast-forward o remoto)" "git_push_trusted fallo" "$remove_base" "$marker"
    return 0
  fi

  local new_head_sha=""
  new_head_sha="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || new_head_sha=""
  if [[ -z "$new_head_sha" ]]; then
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo resolver el nuevo head_sha" "git rev-parse fallo" "$remove_base" "$marker"
    return 0
  fi

  {
    printf '### [Ingeniero] — Implementación Remota\n\n'
    printf 'PR #%s\n' "$pr_number"
    printf 'head_sha: %s\n' "$new_head_sha"
    printf 'previous_head_sha: %s\n\n' "$head_before"
    remote_sanitize_output "$(cat -- "$out_file")"
    printf '\n\n'
    remote_engineer_run_marker pr "$pr_number" "$next_run" || true
  } >"$comment_file"
  if ! post_surface_comment pr "$repo_slug" "$pr_number" "$comment_file"; then
    publish_engineer_pr_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo publicar el resultado" "gh pr comment fallo" "$remove_base" "$marker"
    return 0
  fi

  if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:waiting-human" "run:ingeniero,state:running,state:needs-changes,state:blocked"; then
    log "commit pusheado pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running"
    blocked_count=$((blocked_count + 1))
    return 0
  fi
  return 0
}

# --- run:arquitecto sequences (PDR-010 / MS2) ------------------------------

# process_issue_architect <repo_slug> <issue_number> <labels_csv>
process_issue_architect() {
  local repo_slug="$1"
  local issue_number="$2"
  local labels_csv="$3"

  local remove_base="run:arquitecto,state:running,state:needs-changes,state:blocked"

  local label_out="" label_rc=0
  label_out="$(remote_validate_labels "$labels_csv")" || label_rc=$?
  if [[ "$label_rc" -ne 0 ]]; then
    architect_issue_block "$repo_slug" "$issue_number" "Conflicto de labels" "$label_out" "$remove_base"
    return 0
  fi
  if ! architect_cmd_validate; then
    architect_issue_block "$repo_slug" "$issue_number" "ARCHITECT_CMD invalido" "revisar configuracion ARCHITECT_CMD" "$remove_base"
    return 0
  fi
  local skill_md=""
  if ! skill_md="$(architect_skill_resolve)"; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo resolver el skill arquitecto-sprint" "remote_resolve_architect_skill fallo" "$remove_base"
    return 0
  fi

  local issue_meta="" meta_rc=0
  issue_meta="$(gh issue view "$issue_number" --repo "$repo_slug" --json title,body --jq '[((.title // "") | @base64), ((.body // "") | @base64)] | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo leer metadata del Issue" "gh issue view fallo" "$remove_base"
    return 0
  fi
  local t64="" b64="" issue_title="" issue_body=""
  IFS=$'\x1f' read -r t64 b64 <<<"$issue_meta" || true
  issue_title="$(printf '%s' "$t64" | base64 -d 2>/dev/null)" || issue_title=""
  issue_body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || issue_body=""

  if ! fetch_comments_split issue "$repo_slug" "$issue_number"; then
    architect_issue_block "$repo_slug" "$issue_number" "Error consultando comentarios" "gh issue view fallo" "$remove_base"
    return 0
  fi
  local last_id="$LAST_TRUSTED_COMMENT_ID"
  local turn_hash=""
  turn_hash="$(remote_architect_turn_hash "$issue_title" "$issue_body" "$last_id")"

  local marker=""
  marker="$(remote_architect_turn_marker issue "$issue_number" "$turn_hash" 2>/dev/null)" || marker=""

  if [[ -n "$marker" ]] && grep -Fq -- "$marker" "$trusted_comments_file"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] IDEMPOTENT-SKIP-ARCH-ISSUE %s#%s (turn=%s)\n' "$repo_slug" "$issue_number" "$turn_hash"
    else
      apply_surface_state issue "$repo_slug" "$issue_number" "" "run:arquitecto,state:running" || log "no se pudo limpiar labels idempotentes en issue $repo_slug#$issue_number"
    fi
    return 0
  fi

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] ARCHITECT-ISSUE %s#%s (turn=%s)\n' "$repo_slug" "$issue_number" "$turn_hash"
    return 0
  fi

  local clone_dir="$DATA_DIR/repos/${repo_slug//\//__}"
  local baseline_file="$DATA_DIR/repos/${repo_slug//\//__}.integrity.sha256"
  local branch="arch/issue-$issue_number"

  if ! ensure_clean_clone "$repo_slug" "$clone_dir" "$baseline_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo clonar/verificar el repositorio" "ensure_clean_clone fallo" "$remove_base"
    return 0
  fi
  local trusted_url=""
  if ! trusted_url="$(capture_trusted_remote_url "$clone_dir")"; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo capturar TRUSTED_REMOTE_URL" "remote.origin.url vacio" "$remove_base"
    return 0
  fi
  local default_branch=""
  default_branch="$(gh repo view "$repo_slug" --json defaultBranchRef --jq '.defaultBranchRef.name' 2>/dev/null)" || default_branch=""
  if [[ -z "$default_branch" ]]; then
    default_branch="main"
  fi

  if ! git -C "$clone_dir" fetch --prune origin >/dev/null 2>&1; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo actualizar el clon" "git fetch --prune fallo" "$remove_base"
    return 0
  fi

  local existing_pr="" existing_pr_num="" existing_head=""
  existing_pr="$(gh pr list --repo "$repo_slug" --head "$branch" --state open --json number,headRefOid --jq '(.[0] // empty) | [(.number|tostring), (.headRefOid // "")] | join("\u001f")' 2>/dev/null)" || existing_pr=""
  if [[ -n "$existing_pr" ]]; then
    IFS=$'\x1f' read -r existing_pr_num existing_head <<<"$existing_pr" || true
    if [[ "$existing_pr_num" == "null" && -z "$existing_head" ]]; then
      existing_pr=""
      existing_pr_num=""
      existing_head=""
    fi
  fi
  if [[ -n "$existing_pr" ]]; then
    if [[ ! "$existing_pr_num" =~ ^[1-9][0-9]*$ || -z "$existing_head" ]]; then
      architect_issue_block "$repo_slug" "$issue_number" "PR existente malformado" "existing_pr_num/head invalidos" "$remove_base"
      return 0
    fi
    if ! git -C "$clone_dir" fetch --force origin "pull/$existing_pr_num/head" >/dev/null 2>&1; then
      architect_issue_block "$repo_slug" "$issue_number" "No se pudo obtener pull/$existing_pr_num/head" "git fetch fallo" "$remove_base"
      return 0
    fi
    local fetch_sha=""
    fetch_sha="$(git -C "$clone_dir" rev-parse FETCH_HEAD 2>/dev/null)" || fetch_sha=""
    if [[ -z "$fetch_sha" || "$fetch_sha" != "$existing_head" ]]; then
      architect_issue_block "$repo_slug" "$issue_number" "FETCH_HEAD no coincide con el PR existente" "head esperado=$existing_head" "$remove_base"
      return 0
    fi
    if ! git_safe "$clone_dir" checkout -B "$branch" "$existing_head" >/dev/null 2>&1; then
      architect_issue_block "$repo_slug" "$issue_number" "Checkout del PR existente fallo" "git checkout fallo" "$remove_base"
      return 0
    fi
  elif git -C "$clone_dir" rev-parse --verify --quiet "refs/remotes/origin/$branch" >/dev/null 2>&1; then
    architect_issue_block "$repo_slug" "$issue_number" "La rama remota origin/$branch existe sin PR" "fail-closed para no sobreescribirla" "$remove_base"
    return 0
  else
    if ! git_safe "$clone_dir" checkout -B "$branch" "origin/$default_branch" >/dev/null 2>&1; then
      architect_issue_block "$repo_slug" "$issue_number" "Checkout de la rama base fallo" "origin/$default_branch" "$remove_base"
      return 0
    fi
  fi
  if ! git_safe "$clone_dir" clean -fdx >/dev/null 2>&1; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo limpiar el clon" "git clean fallo" "$remove_base"
    return 0
  fi
  local base_sha=""
  base_sha="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || base_sha=""
  if [[ -z "$base_sha" ]]; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo resolver la base" "git rev-parse fallo" "$remove_base"
    return 0
  fi

  local gov_notes=""
  gov_notes="$(read_repo_governance_notes "$clone_dir")"
  local snap_file="$TMP_WORK/arch_integrity.snapshot"
  if ! git_snapshot_integrity "$clone_dir" "$snap_file"; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo tomar snapshot de integridad" "git_snapshot_integrity fallo" "$remove_base"
    return 0
  fi

  if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:running" ""; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo marcar state:running" "gh issue edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug)." "$remove_base"
    return 0
  fi

  local comments_text=""
  comments_text="$(cat -- "$context_comments_file")"
  if ! remote_build_architect_prompt issue "$skill_md" "$repo_slug" "$issue_number" "$issue_title" "$issue_body" "$comments_text" "$gov_notes" "" >"$prompt_file"; then
    architect_issue_block "$repo_slug" "$issue_number" "No se pudo ensamblar el prompt" "remote_build_architect_prompt fallo" "$remove_base"
    return 0
  fi

  local arch_rc=0
  run_agent_headless "$clone_dir" "$ARCHITECT_TIMEOUT_SEC" "$prompt_file" "$out_file" "$err_file" "$ARCHITECT_CMD" || arch_rc=$?

  if ! git_verify_integrity "$clone_dir" "$snap_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_architect_issue_blocked "$repo_slug" "$issue_number" "Integridad .git alterada" "git_verify_integrity fallo" "$remove_base" ""
    return 0
  fi

  if [[ "$arch_rc" -ne 0 ]]; then
    local sanitized=""
    sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
    publish_architect_issue_blocked "$repo_slug" "$issue_number" "La ejecucion headless fallo (rc=$arch_rc)" "$sanitized" "$remove_base" ""
    return 0
  fi

  local verdict_token="" verdict_rc=0
  verdict_token="$(remote_extract_verdict_token_file architect "$out_file")" || verdict_rc=$?
  if [[ "$verdict_rc" -ne 0 || "$verdict_token" == "BLOCKED" ]]; then
    publish_architect_issue_blocked "$repo_slug" "$issue_number" "Veredicto invalido o BLOCKED" "el dictamen no cerro con un VERDICT: architect valido" "$remove_base" ""
    return 0
  fi

  local sanitized_out=""
  sanitized_out="$(remote_sanitize_output "$(cat -- "$out_file")")"

  if [[ "$verdict_token" == "WAITING_HUMAN" ]]; then
    local dirty=""
    dirty="$(collect_engineer_touched_files "$clone_dir" "$base_sha")"
    if [[ -n "$dirty" ]]; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_issue_blocked "$repo_slug" "$issue_number" "WAITING_HUMAN con cambios en disco" "el agente edito archivos sin READY_FOR_REVIEW" "$remove_base" ""
      return 0
    fi
    {
      printf '### [Arquitecto] — Gobernanza Remota\n\n'
      printf 'Issue #%s\n\n' "$issue_number"
      printf '%s\n\n' "$sanitized_out"
      remote_architect_turn_marker issue "$issue_number" "$turn_hash" || true
    } >"$comment_file"
    if ! post_surface_comment issue "$repo_slug" "$issue_number" "$comment_file"; then
      publish_architect_issue_blocked "$repo_slug" "$issue_number" "No se pudo publicar la respuesta" "gh issue comment fallo" "$remove_base" ""
      return 0
    fi
    if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:waiting-human" "$remove_base"; then
      log "respuesta publicada pero la transicion de labels fallo; $repo_slug#$issue_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  if [[ "$verdict_token" == "READY_FOR_REVIEW" ]]; then
    if [[ "$branch" == "$default_branch" ]]; then
      architect_issue_block "$repo_slug" "$issue_number" "La rama del arquitecto no puede ser default" "$branch" "$remove_base"
      return 0
    fi
    local fallback_msg="docs(sprint): architect update for issue #$issue_number"
    if ! validate_architect_output_and_commit "$clone_dir" "$base_sha" "$out_file" "$fallback_msg"; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_issue_blocked "$repo_slug" "$issue_number" "Salida del arquitecto rechazada" "$ARCHITECT_VALIDATION_REASON" "$remove_base" ""
      return 0
    fi
    if ! git_push_trusted "$clone_dir" "$trusted_url" "HEAD:refs/heads/$branch" >/dev/null 2>&1; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_issue_blocked "$repo_slug" "$issue_number" "Push rechazado (non-fast-forward o remoto)" "git_push_trusted fallo" "$remove_base" ""
      return 0
    fi

    local new_head="" pr_num=""
    new_head="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || new_head=""
    if [[ -n "$existing_pr_num" ]]; then
      pr_num="$existing_pr_num"
      {
        printf '### [Arquitecto] — Gobernanza Remota\n\n'
        printf 'PR #%s\n' "$pr_num"
        printf 'head_sha: %s\n\n' "$new_head"
        printf '%s\n\n' "$sanitized_out"
      } >"$comment_file"
      post_surface_comment pr "$repo_slug" "$pr_num" "$comment_file" || log "no se pudo comentar en $repo_slug#$pr_num"
      apply_surface_state pr "$repo_slug" "$pr_num" "state:waiting-human" "" || log "no se pudo aplicar state:waiting-human en $repo_slug#$pr_num"
    else
      local pr_body_file="$TMP_WORK/arch_pr_body"
      {
        printf 'Refs #%s\n\n' "$issue_number"
        printf '### [Arquitecto] — Gobernanza Remota\n\n'
        printf 'Issue #%s\n\n' "$issue_number"
        printf '%s\n\n' "$sanitized_out"
        remote_architect_turn_marker issue "$issue_number" "$turn_hash" || true
      } >"$pr_body_file"
      local pr_url="" pr_rc=0
      pr_url="$(gh pr create --repo "$repo_slug" --head "$branch" --base "$default_branch" --title "docs(sprint): architect update for issue #$issue_number" --body-file "$pr_body_file" 2>/dev/null)" || pr_rc=$?
      if [[ "$pr_rc" -ne 0 || -z "$pr_url" ]]; then
        local rb_detail="gh pr create fallo; rama $branch eliminada por rollback"
        if ! git_push_trusted "$clone_dir" "$trusted_url" ":refs/heads/$branch" >/dev/null 2>&1; then
          rb_detail="gh pr create fallo; la rama $branch quedo huerfana y requiere limpieza manual"
        fi
        publish_architect_issue_blocked "$repo_slug" "$issue_number" "No se pudo crear el PR" "$rb_detail" "$remove_base" ""
        return 0
      fi
      pr_url="${pr_url%%$'\n'*}"
      if [[ "$pr_url" =~ /pull/([0-9]+) ]]; then
        pr_num="${BASH_REMATCH[1]}"
      else
        pr_num="$(gh pr list --repo "$repo_slug" --head "$branch" --state open --json number --jq '(.[0].number // empty)' 2>/dev/null)" || pr_num=""
      fi
      if [[ -z "$pr_num" || ! "$pr_num" =~ ^[1-9][0-9]*$ ]]; then
        publish_architect_issue_blocked "$repo_slug" "$issue_number" "PR creado pero no se pudo resolver su numero" "verificar $branch manualmente" "$remove_base" ""
        return 0
      fi
      apply_surface_state pr "$repo_slug" "$pr_num" "state:waiting-human" "" || log "no se pudo aplicar state:waiting-human al PR $repo_slug#$pr_num"
    fi

    {
      printf '### [Arquitecto] — Gobernanza Remota\n\n'
      printf 'PR creado: #%s\n\n' "$pr_num"
      printf '%s\n\n' "$sanitized_out"
      remote_architect_turn_marker issue "$issue_number" "$turn_hash" || true
    } >"$comment_file"
    if ! post_surface_comment issue "$repo_slug" "$issue_number" "$comment_file"; then
      publish_architect_issue_blocked "$repo_slug" "$issue_number" "No se pudo comentar el PR creado" "gh issue comment fallo" "$remove_base" ""
      return 0
    fi
    if ! apply_surface_state issue "$repo_slug" "$issue_number" "state:waiting-human" "$remove_base"; then
      log "PR creado pero la transicion de labels del Issue fallo; $repo_slug#$issue_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  publish_architect_issue_blocked "$repo_slug" "$issue_number" "Veredicto invalido" "estado no reconocido" "$remove_base" ""
  return 0
}

# process_pr_architect <repo_slug> <pr_number> <head_before> <labels_csv>
# M1: any PR can host docs iteration; the human run:arquitecto label is the gate
# (no arch/ prefix restriction).
process_pr_architect() {
  local repo_slug="$1"
  local pr_number="$2"
  local head_before="$3"
  local labels_csv="$4"

  local remove_base="run:arquitecto,state:running,state:needs-changes,state:blocked"

  local label_out="" label_rc=0
  label_out="$(remote_validate_labels "$labels_csv")" || label_rc=$?
  if [[ "$label_rc" -ne 0 ]]; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "Conflicto de labels" "$label_out" "$remove_base"
    return 0
  fi
  if ! architect_cmd_validate; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "ARCHITECT_CMD invalido" "revisar configuracion ARCHITECT_CMD" "$remove_base"
    return 0
  fi
  local skill_md=""
  if ! skill_md="$(architect_skill_resolve)"; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo resolver el skill arquitecto-sprint" "remote_resolve_architect_skill fallo" "$remove_base"
    return 0
  fi

  local pr_meta="" meta_rc=0
  pr_meta="$(gh pr view "$pr_number" --repo "$repo_slug" --json title,body,baseRefName,headRefName,isCrossRepository --jq '[((.title // "") | @base64), ((.body // "") | @base64), ((.baseRefName // "") | @base64), ((.headRefName // "") | @base64), (if .isCrossRepository then "true" else "false" end)] | join("\u001f")' 2>/dev/null)" || meta_rc=$?
  if [[ "$meta_rc" -ne 0 ]]; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo leer metadata del PR" "gh pr view fallo" "$remove_base"
    return 0
  fi
  local t64="" b64="" base64_field="" head64="" cross_flag=""
  IFS=$'\x1f' read -r t64 b64 base64_field head64 cross_flag <<<"$pr_meta" || true
  local pr_title="" pr_body="" base_ref="" pr_head_ref="" is_cross=""
  pr_title="$(printf '%s' "$t64" | base64 -d 2>/dev/null)" || pr_title=""
  pr_body="$(printf '%s' "$b64" | base64 -d 2>/dev/null)" || pr_body=""
  base_ref="$(printf '%s' "$base64_field" | base64 -d 2>/dev/null)" || base_ref=""
  pr_head_ref="$(printf '%s' "$head64" | base64 -d 2>/dev/null)" || pr_head_ref=""
  is_cross="${cross_flag:-false}"

  if [[ "$is_cross" == "true" ]]; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "PR cross-repository no soportado" "isCrossRepository=true" "$remove_base"
    return 0
  fi

  local default_branch=""
  default_branch="$(gh repo view "$repo_slug" --json defaultBranchRef --jq '.defaultBranchRef.name' 2>/dev/null)" || default_branch=""
  if [[ -z "$default_branch" ]]; then
    default_branch="main"
  fi
  if [[ "$pr_head_ref" == "$default_branch" ]]; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "El PR apunta a la rama default" "headRefName=$pr_head_ref" "$remove_base"
    return 0
  fi

  if ! fetch_comments_split pr "$repo_slug" "$pr_number"; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "Error consultando comentarios" "gh pr view fallo" "$remove_base"
    return 0
  fi
  local last_id="$LAST_TRUSTED_COMMENT_ID"
  local turn_hash=""
  turn_hash="$(remote_architect_turn_hash "$pr_title" "$pr_body" "$last_id" "$head_before")"

  local marker=""
  marker="$(remote_architect_turn_marker pr "$pr_number" "$turn_hash" 2>/dev/null)" || marker=""

  if [[ -n "$marker" ]] && grep -Fq -- "$marker" "$trusted_comments_file"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] IDEMPOTENT-SKIP-ARCH-PR %s#%s (turn=%s)\n' "$repo_slug" "$pr_number" "$turn_hash"
    else
      apply_surface_state pr "$repo_slug" "$pr_number" "" "run:arquitecto,state:running" || log "no se pudo limpiar labels idempotentes en $repo_slug#$pr_number"
    fi
    return 0
  fi

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] ARCHITECT-PR %s#%s (head_sha=%s, turn=%s)\n' "$repo_slug" "$pr_number" "$head_before" "$turn_hash"
    return 0
  fi

  local clone_dir="$DATA_DIR/repos/${repo_slug//\//__}"
  local baseline_file="$DATA_DIR/repos/${repo_slug//\//__}.integrity.sha256"

  if ! ensure_clean_clone "$repo_slug" "$clone_dir" "$baseline_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo clonar/verificar el repositorio" "ensure_clean_clone fallo" "$remove_base"
    return 0
  fi
  local trusted_url=""
  if ! trusted_url="$(capture_trusted_remote_url "$clone_dir")"; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo capturar TRUSTED_REMOTE_URL" "remote.origin.url vacio" "$remove_base"
    return 0
  fi
  if ! git -C "$clone_dir" fetch --force origin "pull/${pr_number}/head" >/dev/null 2>&1; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo obtener pull/${pr_number}/head" "git fetch fallo" "$remove_base"
    return 0
  fi
  local fetch_sha=""
  fetch_sha="$(git -C "$clone_dir" rev-parse FETCH_HEAD 2>/dev/null)" || fetch_sha=""
  if [[ -z "$fetch_sha" || "$fetch_sha" != "$head_before" ]]; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "FETCH_HEAD no coincide con head_sha" "head_before=$head_before fetch_sha=$fetch_sha" "$remove_base"
    return 0
  fi
  if ! git_safe "$clone_dir" checkout --detach --force "$fetch_sha" >/dev/null 2>&1; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "Checkout efimero fallo" "git checkout fallo" "$remove_base"
    return 0
  fi
  if ! git_safe "$clone_dir" clean -fdx >/dev/null 2>&1; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo limpiar el clon" "git clean fallo" "$remove_base"
    return 0
  fi
  local base_sha="$head_before"

  local diff_stat=""
  if git -C "$clone_dir" fetch --force origin "$base_ref" >/dev/null 2>&1; then
    diff_stat="$(git_safe "$clone_dir" diff --stat "origin/$base_ref...HEAD" 2>/dev/null)" || diff_stat=""
  fi

  local snap_file="$TMP_WORK/arch_integrity.snapshot"
  if ! git_snapshot_integrity "$clone_dir" "$snap_file"; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo tomar snapshot de integridad" "git_snapshot_integrity fallo" "$remove_base"
    return 0
  fi

  if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:running" ""; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo marcar state:running" "gh pr edit fallo. Verifica que los 9 labels normativos existan en el repo (ejecuta: $SCRIPT_DIR/zpoller.sh labels --repo $repo_slug o zpoller labels --repo $repo_slug)." "$remove_base"
    return 0
  fi

  local gov_notes=""
  gov_notes="$(read_repo_governance_notes "$clone_dir")"
  local comments_text=""
  comments_text="$(cat -- "$context_comments_file")"
  if ! remote_build_architect_prompt pr "$skill_md" "$repo_slug" "$pr_number" "$pr_title" "$pr_body" "$comments_text" "$gov_notes" "$diff_stat" >"$prompt_file"; then
    architect_pr_block "$repo_slug" "$pr_number" "$head_before" "No se pudo ensamblar el prompt" "remote_build_architect_prompt fallo" "$remove_base"
    return 0
  fi

  local arch_rc=0
  run_agent_headless "$clone_dir" "$ARCHITECT_TIMEOUT_SEC" "$prompt_file" "$out_file" "$err_file" "$ARCHITECT_CMD" || arch_rc=$?

  if ! git_verify_integrity "$clone_dir" "$snap_file"; then
    rm -rf "$clone_dir" "$baseline_file"
    publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Integridad .git alterada" "git_verify_integrity fallo" "$remove_base" ""
    return 0
  fi

  if [[ "$arch_rc" -ne 0 ]]; then
    local sanitized=""
    sanitized="$(remote_sanitize_error "$(cat -- "$err_file")" 20)"
    publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "La ejecucion headless fallo (rc=$arch_rc)" "$sanitized" "$remove_base" ""
    return 0
  fi

  local verdict_token="" verdict_rc=0
  verdict_token="$(remote_extract_verdict_token_file architect "$out_file")" || verdict_rc=$?
  if [[ "$verdict_rc" -ne 0 || "$verdict_token" == "BLOCKED" ]]; then
    publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Veredicto invalido o BLOCKED" "el dictamen no cerro con un VERDICT: architect valido" "$remove_base" ""
    return 0
  fi

  local sanitized_out=""
  sanitized_out="$(remote_sanitize_output "$(cat -- "$out_file")")"

  if [[ "$verdict_token" == "WAITING_HUMAN" ]]; then
    local dirty=""
    dirty="$(collect_engineer_touched_files "$clone_dir" "$base_sha")"
    if [[ -n "$dirty" ]]; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "WAITING_HUMAN con cambios en disco" "el agente edito archivos sin READY_FOR_REVIEW" "$remove_base" ""
      return 0
    fi
    {
      printf '### [Arquitecto] — Gobernanza Remota\n\n'
      printf 'PR #%s\n' "$pr_number"
      printf 'head_sha: %s\n\n' "$head_before"
      printf '%s\n\n' "$sanitized_out"
      remote_architect_turn_marker pr "$pr_number" "$turn_hash" || true
    } >"$comment_file"
    if ! post_surface_comment pr "$repo_slug" "$pr_number" "$comment_file"; then
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo publicar la respuesta" "gh pr comment fallo" "$remove_base" ""
      return 0
    fi
    if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:waiting-human" "$remove_base"; then
      log "respuesta publicada pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  if [[ "$verdict_token" == "READY_FOR_REVIEW" ]]; then
    local fallback_msg="docs(sprint): architect update for PR #$pr_number"
    if ! validate_architect_output_and_commit "$clone_dir" "$base_sha" "$out_file" "$fallback_msg"; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Salida del arquitecto rechazada" "$ARCHITECT_VALIDATION_REASON" "$remove_base" ""
      return 0
    fi
    local head_after=""
    head_after="$(gh pr view "$pr_number" --repo "$repo_slug" --json headRefOid --jq '.headRefOid' 2>/dev/null)" || head_after=""
    if [[ -z "$head_after" || "$head_after" != "$head_before" ]]; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Cambio concurrente de head_sha" "head_before=$head_before head_after=$head_after" "$remove_base" ""
      return 0
    fi
    if ! git_push_trusted "$clone_dir" "$trusted_url" "HEAD:refs/heads/$pr_head_ref" >/dev/null 2>&1; then
      rm -rf "$clone_dir" "$baseline_file"
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Push rechazado (non-fast-forward o remoto)" "git_push_trusted fallo" "$remove_base" ""
      return 0
    fi
    local new_head=""
    new_head="$(git_safe "$clone_dir" rev-parse HEAD 2>/dev/null)" || new_head=""
    if [[ -z "$new_head" ]]; then
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo resolver el nuevo head_sha" "git rev-parse fallo" "$remove_base" ""
      return 0
    fi
    local new_turn_hash=""
    new_turn_hash="$(remote_architect_turn_hash "$pr_title" "$pr_body" "$last_id" "$new_head")"
    {
      printf '### [Arquitecto] — Gobernanza Remota\n\n'
      printf 'PR #%s\n' "$pr_number"
      printf 'head_sha: %s\n' "$new_head"
      printf 'previous_head_sha: %s\n\n' "$head_before"
      printf '%s\n\n' "$sanitized_out"
      remote_architect_turn_marker pr "$pr_number" "$turn_hash" || true
      remote_architect_turn_marker pr "$pr_number" "$new_turn_hash" || true
    } >"$comment_file"
    if ! post_surface_comment pr "$repo_slug" "$pr_number" "$comment_file"; then
      publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "No se pudo publicar el resultado" "gh pr comment fallo" "$remove_base" ""
      return 0
    fi
    if ! apply_surface_state pr "$repo_slug" "$pr_number" "state:waiting-human" "$remove_base"; then
      log "commit pusheado pero la transicion de labels fallo; $repo_slug#$pr_number queda en state:running"
      blocked_count=$((blocked_count + 1))
      return 0
    fi
    return 0
  fi

  publish_architect_pr_blocked "$repo_slug" "$pr_number" "$head_before" "Veredicto invalido" "estado no reconocido" "$remove_base" ""
  return 0
}

# Preflight environment before touching the loop.
for tool in gh git flock timeout base64 sha256sum realpath; do
  command -v "$tool" >/dev/null 2>&1 || { log "$tool no esta instalado"; exit 1; }
done

if ! remote_load_config "$CONFIG_PATH"; then
  log "configuracion ausente o invalida: $CONFIG_PATH"
  exit 1
fi

if [[ -z "${REVIEWER_CMD:-}" ]]; then
  log 'REVIEWER_CMD esta vacio'
  exit 1
fi

# I4: REVIEWER_CMD is a simple whitespace-separated token list (no quotes/embedded spaces).
if [[ "$REVIEWER_CMD" == *"'"* || "$REVIEWER_CMD" == *'"'* ]]; then
  log 'REVIEWER_CMD debe ser tokens separados por espacios, sin comillas ni argumentos con espacios'
  exit 1
fi

# I4: tokenize AGENT_SANDBOX_CMD safely (never eval) and validate its executable.
SANDBOX_ARGV=()
if [[ -n "${AGENT_SANDBOX_CMD:-}" ]]; then
  read -r -a SANDBOX_ARGV <<<"$AGENT_SANDBOX_CMD"
  if [[ "${#SANDBOX_ARGV[@]}" -eq 0 ]] || ! command -v "${SANDBOX_ARGV[0]}" >/dev/null 2>&1; then
    log 'AGENT_SANDBOX_CMD no es ejecutable'
    exit 1
  fi
fi

REVISOR_SKILL_MD="$(remote_resolve_revisor_skill "${REVISOR_SKILL_DIR:-}" "" "$REPO_ROOT")" || {
  log 'no se pudo resolver el skill arquitecto-revisor'
  exit 1
}

if [[ -z "${TRUSTED_ACTORS:-}" ]]; then
  trusted_login="$(gh api user --jq '.login' 2>/dev/null)" || {
    log 'gh api user fallo al resolver TRUSTED_ACTORS'
    exit 1
  }
  trusted_login="${trusted_login#"${trusted_login%%[![:space:]]*}"}"
  trusted_login="${trusted_login%"${trusted_login##*[![:space:]]}"}"
  if [[ -z "$trusted_login" ]]; then
    log 'TRUSTED_ACTORS vacio y gh api user no devolvio login'
    exit 1
  fi
  TRUSTED_ACTORS="$trusted_login"
fi

if ! gh auth status >/dev/null 2>&1; then
  log 'gh no esta autenticado'
  exit 1
fi

TMP_WORK="$(mktemp -d)"
prompt_file="$TMP_WORK/prompt"
out_file="$TMP_WORK/out"
err_file="$TMP_WORK/err"
comment_file="$TMP_WORK/comment"
trusted_comments_file="$TMP_WORK/trusted_comments"
trusted_last_comments_file="$TMP_WORK/trusted_last_comments"
context_comments_file="$TMP_WORK/context_comments"

if [[ "$OPT_DRY_RUN" -eq 0 ]]; then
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
fi

IFS=',' read -r -a repos <<<"$REMOTE_REPOS"

# _repo_surface_error <repo> <surface>
# Records a per-repository list/surface failure without aborting the tick.
_repo_surface_error() {
  local repo="$1"
  local surface="$2"
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] REPO-ERROR %s (%s)\n' "$repo" "$surface"
  else
    log "error listando $surface en $repo"
  fi
  blocked_count=$((blocked_count + 1))
}

# process_repo <repo_slug>
# Isolated per-repository tick. seen_items is local (M1) and keys are repo-scoped.
# repo_processed counts items dispatched to a surface; dedup-skipped items do not
# count. In --dry-run the [REPO ...] summary is suppressed (M1).
process_repo() {
  local repo_slug="$1"
  local -A seen_items=()
  local repo_processed=0
  local repo_blocked_before="$blocked_count"

  # (1) PRs run:revisor
  local list_rc=0
  local list_out=""
  list_out="$(gh pr list --repo "$repo_slug" --label "run:revisor" --state open --limit 50 --json number,headRefOid,labels --jq '.[] | [(.number|tostring), .headRefOid, ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || list_rc=$?
  if [[ "$list_rc" -ne 0 ]]; then
    _repo_surface_error "$repo_slug" "pr:revisor"
    return 0
  fi

  if [[ -n "$list_out" ]]; then
    while IFS= read -r line; do
      [[ -z "$line" ]] && continue
      local pr_number="" head_before="" labels_csv=""
      IFS=$'\x1f' read -r pr_number head_before labels_csv <<<"$line" || true
      [[ -z "$pr_number" ]] && continue
      local item_key="${repo_slug}:pr:${pr_number}"
      if [[ -n "${seen_items[$item_key]:-}" ]]; then continue; fi
      seen_items[$item_key]=1
      repo_processed=$((repo_processed + 1))
      process_pr "$repo_slug" "$pr_number" "$head_before" "$labels_csv" || _repo_surface_error "$repo_slug" "pr:revisor"
    done <<<"$list_out"
  fi

  # (2) Issues run:revisor
  local issue_rc=0
  local issue_out=""
  issue_out="$(gh issue list --repo "$repo_slug" --state open --label "run:revisor" --limit 50 --json number,labels --jq '.[] | [(.number|tostring), ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || issue_rc=$?
  if [[ "$issue_rc" -ne 0 ]]; then
    _repo_surface_error "$repo_slug" "issue:revisor"
    return 0
  fi

  if [[ -n "$issue_out" ]]; then
    while IFS= read -r issue_line; do
      [[ -z "$issue_line" ]] && continue
      local issue_number="" issue_labels=""
      IFS=$'\x1f' read -r issue_number issue_labels <<<"$issue_line" || true
      [[ -z "$issue_number" ]] && continue
      local item_key="${repo_slug}:issue:${issue_number}"
      if [[ -n "${seen_items[$item_key]:-}" ]]; then continue; fi
      seen_items[$item_key]=1
      # I2: never audit a Pull Request through the Issues path.
      if gh pr view "$issue_number" --repo "$repo_slug" --json number >/dev/null 2>&1; then
        log "ignorando #$issue_number del flujo de Issues: es un PR"
        continue
      fi
      repo_processed=$((repo_processed + 1))
      process_issue_revisor "$repo_slug" "$issue_number" "$issue_labels" || _repo_surface_error "$repo_slug" "issue:revisor"
    done <<<"$issue_out"
  fi

  # (3) PRs run:ingeniero
  local eng_pr_rc=0
  local eng_pr_out=""
  eng_pr_out="$(gh pr list --repo "$repo_slug" --label "run:ingeniero" --state open --limit 50 --json number,headRefOid,labels --jq '.[] | [(.number|tostring), .headRefOid, ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || eng_pr_rc=$?
  if [[ "$eng_pr_rc" -ne 0 ]]; then
    _repo_surface_error "$repo_slug" "pr:ingeniero"
    return 0
  fi

  if [[ -n "$eng_pr_out" ]]; then
    while IFS= read -r eng_pr_line; do
      [[ -z "$eng_pr_line" ]] && continue
      local eng_pr_number="" eng_head="" eng_labels=""
      IFS=$'\x1f' read -r eng_pr_number eng_head eng_labels <<<"$eng_pr_line" || true
      [[ -z "$eng_pr_number" ]] && continue
      local item_key="${repo_slug}:pr:${eng_pr_number}"
      if [[ -n "${seen_items[$item_key]:-}" ]]; then continue; fi
      seen_items[$item_key]=1
      repo_processed=$((repo_processed + 1))
      process_pr_engineer "$repo_slug" "$eng_pr_number" "$eng_head" "$eng_labels" || _repo_surface_error "$repo_slug" "pr:ingeniero"
    done <<<"$eng_pr_out"
  fi

  # (4) Issues run:ingeniero
  local eng_issue_rc=0
  local eng_issue_out=""
  eng_issue_out="$(gh issue list --repo "$repo_slug" --state open --label "run:ingeniero" --limit 50 --json number,labels --jq '.[] | [(.number|tostring), ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || eng_issue_rc=$?
  if [[ "$eng_issue_rc" -ne 0 ]]; then
    _repo_surface_error "$repo_slug" "issue:ingeniero"
    return 0
  fi

  if [[ -n "$eng_issue_out" ]]; then
    while IFS= read -r eng_issue_line; do
      [[ -z "$eng_issue_line" ]] && continue
      local eng_issue_number="" eng_issue_labels=""
      IFS=$'\x1f' read -r eng_issue_number eng_issue_labels <<<"$eng_issue_line" || true
      [[ -z "$eng_issue_number" ]] && continue
      local item_key="${repo_slug}:issue:${eng_issue_number}"
      if [[ -n "${seen_items[$item_key]:-}" ]]; then continue; fi
      seen_items[$item_key]=1
      if gh pr view "$eng_issue_number" --repo "$repo_slug" --json number >/dev/null 2>&1; then
        log "ignorando #$eng_issue_number del flujo de Issues: es un PR"
        continue
      fi
      repo_processed=$((repo_processed + 1))
      process_issue_engineer "$repo_slug" "$eng_issue_number" "$eng_issue_labels" || _repo_surface_error "$repo_slug" "issue:ingeniero"
    done <<<"$eng_issue_out"
  fi

  # (5) PRs run:arquitecto
  local arch_pr_rc=0
  local arch_pr_out=""
  arch_pr_out="$(gh pr list --repo "$repo_slug" --label "run:arquitecto" --state open --limit 50 --json number,headRefOid,labels --jq '.[] | [(.number|tostring), .headRefOid, ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || arch_pr_rc=$?
  if [[ "$arch_pr_rc" -ne 0 ]]; then
    _repo_surface_error "$repo_slug" "pr:arquitecto"
    return 0
  fi

  if [[ -n "$arch_pr_out" ]]; then
    while IFS= read -r arch_pr_line; do
      [[ -z "$arch_pr_line" ]] && continue
      local arch_pr_number="" arch_head="" arch_labels=""
      IFS=$'\x1f' read -r arch_pr_number arch_head arch_labels <<<"$arch_pr_line" || true
      [[ -z "$arch_pr_number" ]] && continue
      local item_key="${repo_slug}:pr:${arch_pr_number}"
      if [[ -n "${seen_items[$item_key]:-}" ]]; then continue; fi
      seen_items[$item_key]=1
      repo_processed=$((repo_processed + 1))
      process_pr_architect "$repo_slug" "$arch_pr_number" "$arch_head" "$arch_labels" || _repo_surface_error "$repo_slug" "pr:arquitecto"
    done <<<"$arch_pr_out"
  fi

  # (6) Issues run:arquitecto
  local arch_issue_rc=0
  local arch_issue_out=""
  arch_issue_out="$(gh issue list --repo "$repo_slug" --state open --label "run:arquitecto" --limit 50 --json number,labels --jq '.[] | [(.number|tostring), ([.labels[].name] | join(","))] | join("\u001f")' 2>/dev/null)" || arch_issue_rc=$?
  if [[ "$arch_issue_rc" -ne 0 ]]; then
    _repo_surface_error "$repo_slug" "issue:arquitecto"
    return 0
  fi

  if [[ -n "$arch_issue_out" ]]; then
    while IFS= read -r arch_issue_line; do
      [[ -z "$arch_issue_line" ]] && continue
      local arch_issue_number="" arch_issue_labels=""
      IFS=$'\x1f' read -r arch_issue_number arch_issue_labels <<<"$arch_issue_line" || true
      [[ -z "$arch_issue_number" ]] && continue
      local item_key="${repo_slug}:issue:${arch_issue_number}"
      if [[ -n "${seen_items[$item_key]:-}" ]]; then continue; fi
      seen_items[$item_key]=1
      if gh pr view "$arch_issue_number" --repo "$repo_slug" --json number >/dev/null 2>&1; then
        log "ignorando #$arch_issue_number del flujo de Issues: es un PR"
        continue
      fi
      repo_processed=$((repo_processed + 1))
      process_issue_architect "$repo_slug" "$arch_issue_number" "$arch_issue_labels" || _repo_surface_error "$repo_slug" "issue:arquitecto"
    done <<<"$arch_issue_out"
  fi

  if [[ "$OPT_DRY_RUN" -eq 0 ]]; then
    local repo_blocked=$((blocked_count - repo_blocked_before))
    log "[REPO $repo_slug] processed=$repo_processed blocked=$repo_blocked"
  fi
  return 0
}

for repo_slug in "${repos[@]}"; do
  repo_slug="${repo_slug#"${repo_slug%%[![:space:]]*}"}"
  repo_slug="${repo_slug%"${repo_slug##*[![:space:]]}"}"
  [[ -z "$repo_slug" ]] && continue
  # A1: defensive invocation keeps set -e from aborting the whole tick.
  if ! process_repo "$repo_slug"; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] REPO-ERROR %s (tick)\n' "$repo_slug"
    else
      log "repo $repo_slug fallo durante el tick"
    fi
    blocked_count=$((blocked_count + 1))
  fi
done

if [[ "$OPT_STRICT" -eq 1 && "$blocked_count" -gt 0 ]]; then
  exit 3
fi
exit 0




