#!/usr/bin/env bash
# zpoller.sh — ergonomic facade over remote/lib.sh + systemd --user (PDR-017).
# MS1 implements the CLI skeleton, --help and the `config` assistant.
# MS2 will add init/status/pause/resume/run/log/uninstall.
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd -P)"
# shellcheck source=remote/lib.sh
source "${REPO_ROOT}/remote/lib.sh"

DEFAULT_CONFIG="${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf"

usage() {
  cat <<'EOF'
Usage: remote/zpoller.sh [--help] <subcommand> [options]

Ergonomic facade over remote/lib.sh and systemd --user timers.

Subcommands:
  config      Create/edit/validate remote.conf (implemented)
  init        Install the systemd --user service+timer (MS2)
  status      Show timer/config status (MS2)
  pause       Stop the timer (MS2)
  resume      Start the timer (MS2)
  run         Run the poller once / start the service (MS2)
  log         Tail journalctl for the service (MS2)
  uninstall   Remove units, keep remote.conf (MS2)
  -h, --help  Show this help and exit 0.

config options:
  --config <path>          remote.conf path (default: ~/.config/skills-agents/remote.conf)
  --validate               Validate an existing config only; never creates it (exit 0/1).
  --dry-run                Build + validate + print the candidate; never writes.
  --repos <csv>            REMOTE_REPOS (owner/repo[,owner/repo...])
  --trusted-actors <csv>   TRUSTED_ACTORS
  --reviewer-cmd <cmd>     REVIEWER_CMD (default: opencode run)
  --engineer-cmd <cmd>     ENGINEER_CMD (default: opencode run)
  --architect-cmd <cmd>    ARCHITECT_CMD (default: opencode run)
  --turn-timeout <sec>     TURN_TIMEOUT_SEC (30..3600; default 300)
  --engineer-timeout <sec> ENGINEER_TIMEOUT_SEC (60..3600; default 600)
  --architect-timeout <sec> ARCHITECT_TIMEOUT_SEC (60..3600; default 480)
  --max-engineer-runs <n>  MAX_ENGINEER_RUNS (1..2; default 2)

Modes for `config`:
  * Any value flag above -> scriptable mode (no prompts).
  * No value flag + a TTY (or ZPOLLER_FORCE_INTERACTIVE=1 for tests) -> guided mode.
  * No value flag + no TTY -> usage error (exit 2), unless --validate/--dry-run.

Advanced keys (REVISOR_SKILL_DIR, ENGINEER_SKILL_DIR, ARCHITECT_SKILL_DIR,
AGENT_ENV_ALLOWLIST, AGENT_CONFIG_SEED, AGENT_SANDBOX_CMD, MAX_COMMENTS_CONTEXT,
MAX_DIFF_LINES, REVIEWER_MAX_ATTEMPTS) are preserved when already present.

Exit codes:
  0 success / valid config; 1 validation or I/O error; 2 invalid CLI usage.
EOF
}

parse_help_first() {
  local arg
  for arg in "$@"; do
    if [[ "$arg" == "--" ]]; then
      break
    fi
    case "$arg" in
      -h|--help)
        usage
        exit 0
        ;;
    esac
  done
}

die_usage() {
  printf '[ERROR] %s\n' "$1" >&2
  exit 2
}

key_in_file() {
  local file="$1" key="$2"
  [[ -f "$file" ]] || return 1
  grep -Eq "^[[:space:]]*${key}[[:space:]]*=" "$file"
}

detect_git_slug() {
  command -v git >/dev/null 2>&1 || return 1
  local url slug
  url="$(git config --get remote.origin.url 2>/dev/null || true)"
  [[ -n "$url" ]] || return 1
  case "$url" in
    git@github.com:*) slug="${url#git@github.com:}" ;;
    https://github.com/*) slug="${url#https://github.com/}" ;;
    ssh://git@github.com/*) slug="${url#ssh://git@github.com/}" ;;
    *) return 1 ;;
  esac
  slug="${slug%.git}"
  slug="${slug%/}"
  if [[ ! "$slug" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]]; then
    return 1
  fi
  printf '%s\n' "$slug"
}

# --- config state ------------------------------------------------------------

CONFIG_PATH=""
VALIDATE=0
DRY_RUN=0
VALUE_FLAGS=0
declare -A OVERRIDES=()

REPOS=""
TRUSTED=""
REVIEWER="opencode run"
ENGINEER="opencode run"
ARCHITECT="opencode run"
TURN_T="300"
ENGINEER_T="600"
ARCHITECT_T="480"
MAX_RUNS="2"

ADV_REVISOR=""
ADV_ENGINEER=""
ADV_ARCHITECT=""
ADV_ENV=""
ADV_SEED=""
ADV_SANDBOX=""
ADV_COMMENTS=""
ADV_DIFF=""
ADV_ATTEMPTS=""

TMP_FILE=""
cleanup_tmp() {
  if [[ -n "${TMP_FILE:-}" ]]; then
    rm -f -- "$TMP_FILE" || true
  fi
}
trap cleanup_tmp EXIT

default_config_path() {
  printf '%s\n' "$DEFAULT_CONFIG"
}

parse_config_args() {
  local arg
  while [[ $# -gt 0 ]]; do
    arg="$1"
    case "$arg" in
      --config)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--config requires a value"
        CONFIG_PATH="$2"
        shift 2
        ;;
      --config=*)
        CONFIG_PATH="${arg#--config=}"
        [[ -n "$CONFIG_PATH" ]] || die_usage "--config requires a value"
        shift
        ;;
      --validate)
        VALIDATE=1
        shift
        ;;
      --dry-run)
        DRY_RUN=1
        shift
        ;;
      --repos)
        [[ $# -ge 2 ]] || die_usage "--repos requires a value"
        OVERRIDES[REMOTE_REPOS]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --repos=*)
        OVERRIDES[REMOTE_REPOS]="${arg#--repos=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --trusted-actors)
        [[ $# -ge 2 ]] || die_usage "--trusted-actors requires a value"
        OVERRIDES[TRUSTED_ACTORS]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --trusted-actors=*)
        OVERRIDES[TRUSTED_ACTORS]="${arg#--trusted-actors=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --reviewer-cmd)
        [[ $# -ge 2 ]] || die_usage "--reviewer-cmd requires a value"
        OVERRIDES[REVIEWER_CMD]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --reviewer-cmd=*)
        OVERRIDES[REVIEWER_CMD]="${arg#--reviewer-cmd=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --engineer-cmd)
        [[ $# -ge 2 ]] || die_usage "--engineer-cmd requires a value"
        OVERRIDES[ENGINEER_CMD]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --engineer-cmd=*)
        OVERRIDES[ENGINEER_CMD]="${arg#--engineer-cmd=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --architect-cmd)
        [[ $# -ge 2 ]] || die_usage "--architect-cmd requires a value"
        OVERRIDES[ARCHITECT_CMD]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --architect-cmd=*)
        OVERRIDES[ARCHITECT_CMD]="${arg#--architect-cmd=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --turn-timeout)
        [[ $# -ge 2 ]] || die_usage "--turn-timeout requires a value"
        OVERRIDES[TURN_TIMEOUT_SEC]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --turn-timeout=*)
        OVERRIDES[TURN_TIMEOUT_SEC]="${arg#--turn-timeout=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --engineer-timeout)
        [[ $# -ge 2 ]] || die_usage "--engineer-timeout requires a value"
        OVERRIDES[ENGINEER_TIMEOUT_SEC]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --engineer-timeout=*)
        OVERRIDES[ENGINEER_TIMEOUT_SEC]="${arg#--engineer-timeout=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --architect-timeout)
        [[ $# -ge 2 ]] || die_usage "--architect-timeout requires a value"
        OVERRIDES[ARCHITECT_TIMEOUT_SEC]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --architect-timeout=*)
        OVERRIDES[ARCHITECT_TIMEOUT_SEC]="${arg#--architect-timeout=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      --max-engineer-runs)
        [[ $# -ge 2 ]] || die_usage "--max-engineer-runs requires a value"
        OVERRIDES[MAX_ENGINEER_RUNS]="$2"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift 2
        ;;
      --max-engineer-runs=*)
        OVERRIDES[MAX_ENGINEER_RUNS]="${arg#--max-engineer-runs=}"
        VALUE_FLAGS=$((VALUE_FLAGS + 1))
        shift
        ;;
      *)
        die_usage "unknown option or argument: $arg"
        ;;
    esac
  done

  if [[ "$VALIDATE" -eq 1 && "$VALUE_FLAGS" -gt 0 ]]; then
    die_usage "--validate cannot be combined with value flags"
  fi
}

apply_overrides() {
  local key
  for key in REMOTE_REPOS TRUSTED_ACTORS REVIEWER_CMD ENGINEER_CMD ARCHITECT_CMD \
    TURN_TIMEOUT_SEC ENGINEER_TIMEOUT_SEC ARCHITECT_TIMEOUT_SEC MAX_ENGINEER_RUNS; do
    if [[ -n "${OVERRIDES[$key]+x}" ]]; then
      case "$key" in
        REMOTE_REPOS) REPOS="${OVERRIDES[$key]}" ;;
        TRUSTED_ACTORS) TRUSTED="${OVERRIDES[$key]}" ;;
        REVIEWER_CMD) REVIEWER="${OVERRIDES[$key]}" ;;
        ENGINEER_CMD) ENGINEER="${OVERRIDES[$key]}" ;;
        ARCHITECT_CMD) ARCHITECT="${OVERRIDES[$key]}" ;;
        TURN_TIMEOUT_SEC) TURN_T="${OVERRIDES[$key]}" ;;
        ENGINEER_TIMEOUT_SEC) ENGINEER_T="${OVERRIDES[$key]}" ;;
        ARCHITECT_TIMEOUT_SEC) ARCHITECT_T="${OVERRIDES[$key]}" ;;
        MAX_ENGINEER_RUNS) MAX_RUNS="${OVERRIDES[$key]}" ;;
      esac
    fi
  done
}

preload_existing() {
  CONFIG_PATH="${CONFIG_PATH:-$(default_config_path)}"
  if [[ ! -f "$CONFIG_PATH" ]]; then
    return 0
  fi
  if remote_load_config "$CONFIG_PATH"; then
    REPOS="${REMOTE_REPOS:-$REPOS}"
    TRUSTED="${TRUSTED_ACTORS:-$TRUSTED}"
    [[ -n "${REVIEWER_CMD:-}" ]] && REVIEWER="$REVIEWER_CMD"
    [[ -n "${ENGINEER_CMD:-}" ]] && ENGINEER="$ENGINEER_CMD"
    [[ -n "${ARCHITECT_CMD:-}" ]] && ARCHITECT="$ARCHITECT_CMD"
    [[ -n "${TURN_TIMEOUT_SEC:-}" ]] && TURN_T="$TURN_TIMEOUT_SEC"
    [[ -n "${ENGINEER_TIMEOUT_SEC:-}" ]] && ENGINEER_T="$ENGINEER_TIMEOUT_SEC"
    [[ -n "${ARCHITECT_TIMEOUT_SEC:-}" ]] && ARCHITECT_T="$ARCHITECT_TIMEOUT_SEC"
    [[ -n "${MAX_ENGINEER_RUNS:-}" ]] && MAX_RUNS="$MAX_ENGINEER_RUNS"
    ADV_REVISOR="${REVISOR_SKILL_DIR:-}"
    ADV_ENGINEER="${ENGINEER_SKILL_DIR:-}"
    ADV_ARCHITECT="${ARCHITECT_SKILL_DIR:-}"
    ADV_ENV="${AGENT_ENV_ALLOWLIST:-}"
    ADV_SEED="${AGENT_CONFIG_SEED:-}"
    ADV_SANDBOX="${AGENT_SANDBOX_CMD:-}"
    ADV_COMMENTS="${MAX_COMMENTS_CONTEXT:-}"
    ADV_DIFF="${MAX_DIFF_LINES:-}"
    ADV_ATTEMPTS="${REVIEWER_MAX_ATTEMPTS:-}"
    return 0
  fi
  printf '[WARN] Existing config is invalid; rebuilding from defaults/flags: %s\n' "$CONFIG_PATH" >&2
  ADV_REVISOR=""
  ADV_ENGINEER=""
  ADV_ARCHITECT=""
  ADV_ENV=""
  ADV_SEED=""
  ADV_SANDBOX=""
  ADV_COMMENTS=""
  ADV_DIFF=""
  ADV_ATTEMPTS=""
  return 0
}

PROMPT_ANSWER=""
prompt_value() {
  local label="$1" current="$2" answer=""
  if [[ -n "$current" ]]; then
    printf '%s [%s]: ' "$label" "$current"
  else
    printf '%s: ' "$label"
  fi
  if ! IFS= read -r answer; then
    answer=""
  fi
  if [[ -z "$answer" ]]; then
    PROMPT_ANSWER="$current"
  else
    PROMPT_ANSWER="$answer"
  fi
}

run_guided() {
  local suggested=""
  suggested="$(detect_git_slug 2>/dev/null || true)"
  if [[ -z "$REPOS" && -n "$suggested" ]]; then
    REPOS="$suggested"
  fi
  prompt_value "REMOTE_REPOS (owner/repo[,owner/repo])" "$REPOS"
  REPOS="$PROMPT_ANSWER"
  prompt_value "TRUSTED_ACTORS (comma-separated GitHub logins)" "$TRUSTED"
  TRUSTED="$PROMPT_ANSWER"
  prompt_value "REVIEWER_CMD" "$REVIEWER"
  REVIEWER="$PROMPT_ANSWER"
  prompt_value "ENGINEER_CMD" "$ENGINEER"
  ENGINEER="$PROMPT_ANSWER"
  prompt_value "ARCHITECT_CMD" "$ARCHITECT"
  ARCHITECT="$PROMPT_ANSWER"
  prompt_value "TURN_TIMEOUT_SEC (30..3600)" "$TURN_T"
  TURN_T="$PROMPT_ANSWER"
  prompt_value "ENGINEER_TIMEOUT_SEC (60..3600)" "$ENGINEER_T"
  ENGINEER_T="$PROMPT_ANSWER"
  prompt_value "ARCHITECT_TIMEOUT_SEC (60..3600)" "$ARCHITECT_T"
  ARCHITECT_T="$PROMPT_ANSWER"
  prompt_value "MAX_ENGINEER_RUNS (1..2)" "$MAX_RUNS"
  MAX_RUNS="$PROMPT_ANSWER"
}

emit_advanced() {
  if [[ -n "$ADV_REVISOR" ]] && key_in_file "$CONFIG_PATH" REVISOR_SKILL_DIR; then
    printf 'REVISOR_SKILL_DIR=%s\n' "$ADV_REVISOR"
  fi
  if [[ -n "$ADV_ENGINEER" ]] && key_in_file "$CONFIG_PATH" ENGINEER_SKILL_DIR; then
    printf 'ENGINEER_SKILL_DIR=%s\n' "$ADV_ENGINEER"
  fi
  if [[ -n "$ADV_ARCHITECT" ]] && key_in_file "$CONFIG_PATH" ARCHITECT_SKILL_DIR; then
    printf 'ARCHITECT_SKILL_DIR=%s\n' "$ADV_ARCHITECT"
  fi
  if [[ -n "$ADV_ENV" ]] && key_in_file "$CONFIG_PATH" AGENT_ENV_ALLOWLIST; then
    printf 'AGENT_ENV_ALLOWLIST=%s\n' "$ADV_ENV"
  fi
  if [[ -n "$ADV_SEED" ]] && key_in_file "$CONFIG_PATH" AGENT_CONFIG_SEED; then
    printf 'AGENT_CONFIG_SEED=%s\n' "$ADV_SEED"
  fi
  if [[ -n "$ADV_SANDBOX" ]] && key_in_file "$CONFIG_PATH" AGENT_SANDBOX_CMD; then
    printf 'AGENT_SANDBOX_CMD=%s\n' "$ADV_SANDBOX"
  fi
  if [[ -n "$ADV_COMMENTS" ]] && key_in_file "$CONFIG_PATH" MAX_COMMENTS_CONTEXT; then
    printf 'MAX_COMMENTS_CONTEXT=%s\n' "$ADV_COMMENTS"
  fi
  if [[ -n "$ADV_DIFF" ]] && key_in_file "$CONFIG_PATH" MAX_DIFF_LINES; then
    printf 'MAX_DIFF_LINES=%s\n' "$ADV_DIFF"
  fi
  if [[ -n "$ADV_ATTEMPTS" ]] && key_in_file "$CONFIG_PATH" REVIEWER_MAX_ATTEMPTS; then
    printf 'REVIEWER_MAX_ATTEMPTS=%s\n' "$ADV_ATTEMPTS"
  fi
}

build_candidate() {
  printf 'REMOTE_REPOS=%s\n' "$REPOS"
  if [[ -n "$TRUSTED" ]]; then
    printf 'TRUSTED_ACTORS=%s\n' "$TRUSTED"
  fi
  printf 'REVIEWER_CMD=%s\n' "$REVIEWER"
  printf 'ENGINEER_CMD=%s\n' "$ENGINEER"
  printf 'ARCHITECT_CMD=%s\n' "$ARCHITECT"
  printf 'TURN_TIMEOUT_SEC=%s\n' "$TURN_T"
  printf 'ENGINEER_TIMEOUT_SEC=%s\n' "$ENGINEER_T"
  printf 'ARCHITECT_TIMEOUT_SEC=%s\n' "$ARCHITECT_T"
  printf 'MAX_ENGINEER_RUNS=%s\n' "$MAX_RUNS"
  emit_advanced
}

validate_candidate() {
  local file="$1"
  ( remote_load_config "$file" )
}

write_tmp_candidate() {
  # $1 = candidate text, $2 = 1 when a same-directory temp is required.
  local content="$1" same_dir="$2" dir
  if [[ "$same_dir" -eq 1 ]]; then
    dir="$(dirname -- "$CONFIG_PATH")"
    mkdir -p "$dir"
    TMP_FILE="$(mktemp "${dir}/.zpoller.XXXXXX")"
  else
    TMP_FILE="$(mktemp)"
  fi
  printf '%s\n' "$content" >"$TMP_FILE"
}

commit_candidate() {
  local backup
  chmod 0600 -- "$TMP_FILE"
  if [[ -f "$CONFIG_PATH" ]]; then
    backup="${CONFIG_PATH}.bak.$(date -u +%Y%m%dT%H%M%SZ).$(od -An -N2 -tx1 /dev/urandom | tr -d ' \n')"
    cp -- "$CONFIG_PATH" "$backup"
    chmod 0600 -- "$backup"
    printf 'Backup: %s\n' "$backup"
  fi
  mkdir -p "$(dirname -- "$CONFIG_PATH")"
  mv -f -- "$TMP_FILE" "$CONFIG_PATH"
  TMP_FILE=""
  chmod 0600 -- "$CONFIG_PATH"
  printf 'Wrote: %s\n' "$CONFIG_PATH"
}

cmd_config() {
  parse_config_args "$@"
  CONFIG_PATH="${CONFIG_PATH:-$(default_config_path)}"

  if [[ "$VALIDATE" -eq 1 ]]; then
    if [[ ! -f "$CONFIG_PATH" ]]; then
      printf '[ERROR] config not found: %s\n' "$CONFIG_PATH" >&2
      exit 1
    fi
    if ( remote_load_config "$CONFIG_PATH" ); then
      printf 'OK: %s\n' "$CONFIG_PATH"
      exit 0
    fi
    exit 1
  fi

  preload_existing

  if [[ "$DRY_RUN" -eq 1 ]]; then
    # --dry-run is resolved before the mode rule so it works headless (I1).
    apply_overrides
    if [[ -z "$REPOS" ]]; then
      local suggested
      suggested="$(detect_git_slug 2>/dev/null || true)"
      [[ -n "$suggested" ]] && REPOS="$suggested"
    fi
    local candidate
    candidate="$(build_candidate)"
    write_tmp_candidate "$candidate" 0
    if ! validate_candidate "$TMP_FILE"; then
      rm -f -- "$TMP_FILE"
      TMP_FILE=""
      exit 1
    fi
    printf '%s\n' "$candidate"
    rm -f -- "$TMP_FILE"
    TMP_FILE=""
    exit 0
  fi

  # Mode rule (M3): value flags -> scriptable; TTY/forced hook -> guided; else exit 2.
  if [[ "$VALUE_FLAGS" -gt 0 ]]; then
    apply_overrides
  elif [[ -t 0 || "${ZPOLLER_FORCE_INTERACTIVE:-0}" == "1" ]]; then
    # ZPOLLER_FORCE_INTERACTIVE=1 is a documented test-only hook to drive the
    # canonical guided flow over a pipe without a PTY.
    run_guided
  else
    die_usage "no interactive TTY and no value flags; pass --repos ... or use a TTY"
  fi

  local candidate
  candidate="$(build_candidate)"
  write_tmp_candidate "$candidate" 1
  if ! validate_candidate "$TMP_FILE"; then
    exit 1
  fi
  commit_candidate
  exit 0
}

main() {
  if [[ $# -eq 0 ]]; then
    usage >&2
    exit 2
  fi
  case "$1" in
    config)
      shift
      cmd_config "$@"
      ;;
    init|status|pause|resume|run|log|uninstall)
      printf '[ERROR] subcommand %q is not implemented yet (PDR-017 MS2)\n' "$1" >&2
      exit 2
      ;;
    *)
      printf '[ERROR] unknown subcommand: %s\n' "$1" >&2
      exit 2
      ;;
  esac
}

parse_help_first "$@"
main "$@"
