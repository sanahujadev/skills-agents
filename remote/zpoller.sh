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
UNIT_SERVICE="skills-remote-poller.service"
UNIT_TIMER="skills-remote-poller.timer"
ALIAS_MARK_START="# >>> skills-agents zpoller >>>"
ALIAS_MARK_END="# <<< skills-agents zpoller <<<"

# Ordered normative remote-flow labels (name|color|description), single source.
REMOTE_LABEL_SPECS=(
  "run:arquitecto|1D76DB|Trigger manual: turno de Arquitecto"
  "run:revisor|5319E7|Trigger manual: turno de Revisor Tecnico"
  "run:ingeniero|0E8A16|Trigger manual: turno de Ingeniero"
  "state:running|FBCA04|Turno remoto en ejecucion"
  "state:waiting-human|C5DEF5|Esperando decision humana"
  "state:go|0E8A16|Orden MSx aprobada (GO)"
  "state:needs-changes|D93F0B|Requiere ajustes / NO-GO"
  "state:approved|006B75|PR aprobado para Squash and Merge"
  "state:blocked|B60205|Turno bloqueado; requiere intervencion humana"
)

usage() {
  cat <<'EOF'
Usage: remote/zpoller.sh [--help] <subcommand> [options]

Ergonomic facade over remote/lib.sh and systemd --user timers.

Subcommands:
  config      Create/edit/validate remote.conf.
  init        Install the systemd --user service+timer and enable it.
  status      Show timer status and the remote.conf summary (read-only).
  pause       Stop the timer.
  resume      Start the timer.
  run         Run the poller once / start the service.
  log         Tail journalctl for the service.
  labels      Seed the 9 normative remote-flow labels with gh label create --force.
  uninstall   Remove units (keeps remote.conf).
  alias       Install/remove the interactive `zpoller` shell alias.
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

init options:
  --every <30s..24h>       Timer interval (default 5m)
  --config <path>          remote.conf path
  --dry-run                Print the units and systemctl plan; write nothing

status/run options:
  --config <path>
run also accepts --dry-run (delegates to poller.sh --dry-run).
pause/resume take no options.
log options:
  -f, --follow             Follow the journal
  --error                  Only error-ish lines (incl. state:blocked)
  --since <window>         journalctl --since
  -n, --lines <N>          journalctl -n (positive integer)
uninstall options:
  --dry-run                Preview removal; keeps remote.conf

labels options:
  --repo <owner/repo>      Target repo (repeatable; overrides --config)
  --config <path>          remote.conf path (default: ~/.config/skills-agents/remote.conf)
  --dry-run                Print the 9 labels per repo without invoking gh

alias options:
  --install                Add/update the `zpoller` function in the shell rc.
  --uninstall              Remove the `zpoller` block from the shell rc.
  --shell-rc <path>        Explicit rc file (default detected from $SHELL).
  --dry-run                Preview without writing.

alias blocks (coexist with the `zmem` block):
  # >>> skills-agents zpoller >>>
  zpoller() { '<abs-target>' "$@" ; }
  # <<< skills-agents zpoller <<<

Modes for `config`:
  * Any value flag above -> scriptable mode (no prompts).
  * No value flag + a TTY (or ZPOLLER_FORCE_INTERACTIVE=1 for tests) -> guided mode.
  * No value flag + no TTY -> usage error (exit 2), unless --validate/--dry-run.

Advanced config keys (REVISOR_SKILL_DIR, ENGINEER_SKILL_DIR, ARCHITECT_SKILL_DIR,
AGENT_ENV_ALLOWLIST, AGENT_CONFIG_SEED, AGENT_SANDBOX_CMD, MAX_COMMENTS_CONTEXT,
MAX_DIFF_LINES, REVIEWER_MAX_ATTEMPTS) are preserved when already present.

Exit codes:
  0 success / valid config / healthy status; 1 validation, environment or systemd
  error; 2 invalid CLI usage.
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

systemd_user_dir() {
  printf '%s\n' "${ZPOLLER_SYSTEMD_DIR:-${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user}"
}

# systemd_escape_arg escapes \, " and % (-> %%) and rejects newlines.
systemd_escape_arg() {
  local value="${1:-}"
  if [[ "$value" == *$'\n'* || "$value" == *$'\r'* ]]; then
    return 1
  fi
  value="${value//\\/\\\\}"
  value="${value//\"/\\\"}"
  value="${value//%/%%}"
  printf '%s' "$value"
}

# systemd_escape_specifiers escapes only % -> %% for unquoted path directives
# like WorkingDirectory= (systemd.exec(5) takes the path literally without unquoting).
systemd_escape_specifiers() {
  local value="${1:-}"
  if [[ "$value" == *$'\n'* || "$value" == *$'\r'* ]]; then
    return 1
  fi
  value="${value//%/%%}"
  printf '%s' "$value"
}

# build_service_path captures PATH plus common user/system bin dirs, deduped.
build_service_path() {
  local entry joined="" first=1
  local -a roots=()
  local -A seen=()
  IFS=':' read -r -a roots <<< "${PATH:-}"
  for entry in "${roots[@]}" "$HOME/.local/bin" "$HOME/.local/share/pnpm" /usr/local/bin /usr/bin /bin; do
    [[ -n "$entry" ]] || continue
    if [[ "$entry" == *$'\n'* || "$entry" == *$'\r'* || "$entry" == *'"'* ]]; then
      return 1
    fi
    if [[ -z "${seen[$entry]:-}" ]]; then
      seen[$entry]=1
      if [[ "$first" -eq 1 ]]; then
        first=0
      else
        joined+=":"
      fi
      joined+="$entry"
    fi
  done
  printf '%s' "$joined"
}

EVERY_VALUE="5m"
validate_every_interval() {
  local interval="${1:-}" n unit sec
  if [[ ! "$interval" =~ ^([1-9][0-9]*)([smh])$ ]]; then
    die_usage "invalid --every value (expected e.g. 30s, 5m, 2h): $interval"
  fi
  n=$((10#${BASH_REMATCH[1]}))
  unit="${BASH_REMATCH[2]}"
  case "$unit" in
    s) sec=$n ;;
    m) sec=$((n * 60)) ;;
    h) sec=$((n * 3600)) ;;
    *) die_usage "invalid --every unit: $interval" ;;
  esac
  if (( sec < 30 || sec > 86400 )); then
    die_usage "--every out of range (30s..24h): $interval"
  fi
  EVERY_VALUE="$interval"
}

write_unit_file() {
  local path="$1" content="$2" dir tmp
  dir="$(dirname -- "$path")"
  tmp="$(mktemp "${dir}/.zpoller-unit.XXXXXX")"
  printf '%s\n' "$content" >"$tmp"
  chmod 0644 -- "$tmp"
  mv -f -- "$tmp" "$path"
}

systemctl_user_available() {
  command -v systemctl >/dev/null 2>&1 || return 1
  systemctl --user show-environment >/dev/null 2>&1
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

cmd_labels() {
  local -a repos=()
  local config_path="$DEFAULT_CONFIG"
  local dry_run=0
  local arg slug

  while [[ $# -gt 0 ]]; do
    arg="$1"
    case "$arg" in
      --repo)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--repo requires a value"
        repos+=("$2")
        shift 2
        ;;
      --repo=*)
        slug="${arg#--repo=}"
        [[ -n "$slug" ]] || die_usage "--repo requires a value"
        repos+=("$slug")
        shift
        ;;
      --config)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--config requires a value"
        config_path="$2"
        shift 2
        ;;
      --config=*)
        config_path="${arg#--config=}"
        [[ -n "$config_path" ]] || die_usage "--config requires a value"
        shift
        ;;
      --dry-run)
        dry_run=1
        shift
        ;;
      *)
        die_usage "unknown option or argument for labels: $arg"
        ;;
    esac
  done

  if [[ "${#repos[@]}" -gt 0 ]]; then
    local r
    for r in "${repos[@]}"; do
      if [[ ! "$r" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]]; then
        printf '[ERROR] invalid --repo slug: %s\n' "$r" >&2
        exit 2
      fi
    done
  else
    if [[ ! -f "$config_path" ]]; then
      printf '[ERROR] config not found: %s\n' "$config_path" >&2
      exit 1
    fi
    if ! remote_load_config "$config_path"; then
      printf '[ERROR] invalid remote.conf: %s\n' "$config_path" >&2
      exit 1
    fi
    local -a raw_repos=()
    local part
    IFS=',' read -r -a raw_repos <<<"${REMOTE_REPOS:-}"
    for part in "${raw_repos[@]}"; do
      part="${part#"${part%%[![:space:]]*}"}"
      part="${part%"${part##*[![:space:]]}"}"
      [[ -z "$part" ]] && continue
      repos+=("$part")
    done
    if [[ "${#repos[@]}" -eq 0 ]]; then
      printf '[ERROR] REMOTE_REPOS is empty in %s\n' "$config_path" >&2
      exit 1
    fi
  fi

  local spec name color desc
  if [[ "$dry_run" -eq 1 ]]; then
    local repo
    for repo in "${repos[@]}"; do
      for spec in "${REMOTE_LABEL_SPECS[@]}"; do
        IFS='|' read -r name color desc <<<"$spec"
        printf '[DRY-RUN] gh label create %s --repo %s --color %s --description %s --force\n' \
          "$name" "$repo" "$color" "$desc"
      done
    done
    exit 0
  fi

  if ! command -v gh >/dev/null 2>&1; then
    printf '[ERROR] gh is required to seed labels.\n' >&2
    exit 1
  fi
  if ! gh auth status >/dev/null 2>&1; then
    printf '[ERROR] gh is not authenticated (gh auth status failed).\n' >&2
    exit 1
  fi

  local err_file
  err_file="$(mktemp "${TMPDIR:-/tmp}/zpoller-labels-err.XXXXXX")" || {
    printf '[ERROR] could not create temporary file for gh stderr.\n' >&2
    exit 1
  }

  if ! (
    trap 'rm -f -- "$err_file"' EXIT
    local repo
    for repo in "${repos[@]}"; do
      for spec in "${REMOTE_LABEL_SPECS[@]}"; do
        IFS='|' read -r name color desc <<<"$spec"
        if ! gh label create "$name" --repo "$repo" --color "$color" --description "$desc" --force 2>"$err_file"; then
          local err_text=""
          err_text="$(remote_sanitize_error "$(cat -- "$err_file" 2>/dev/null || true)" 5 || true)"
          if [[ -z "$err_text" ]]; then
            err_text="gh label create fallo: $name"
          fi
          printf '[ERROR] gh label create failed for %s in %s: %s\n' "$name" "$repo" "$err_text" >&2
          exit 1
        fi
      done
    done
  ); then
    exit 1
  fi

  printf 'OK: applied %d labels to %d repo(s).\n' "${#REMOTE_LABEL_SPECS[@]}" "${#repos[@]}"
  exit 0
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

print_linger_hint() {
  command -v loginctl >/dev/null 2>&1 || return 0
  local user linger
  user="${USER:-$(id -un)}"
  linger="$(loginctl show-user "$user" -p Linger --value 2>/dev/null || true)"
  if [[ "$linger" != "yes" ]]; then
    printf 'Hint: to keep polling when logged out, run: loginctl enable-linger %s\n' "$user"
  fi
}

cmd_init() {
  local interval="5m" config_path="$DEFAULT_CONFIG" dry_run=0
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --every)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--every requires a value"
        interval="$2"
        shift 2
        ;;
      --every=*)
        interval="${1#--every=}"
        [[ -n "$interval" ]] || die_usage "--every requires a value"
        shift
        ;;
      --config)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--config requires a value"
        config_path="$2"
        shift 2
        ;;
      --config=*)
        config_path="${1#--config=}"
        [[ -n "$config_path" ]] || die_usage "--config requires a value"
        shift
        ;;
      --dry-run)
        dry_run=1
        shift
        ;;
      *)
        die_usage "unknown option or argument for init: $1"
        ;;
    esac
  done

  validate_every_interval "$interval"

  if [[ ! -f "$config_path" ]]; then
    printf '[ERROR] config not found: %s\n' "$config_path" >&2
    exit 1
  fi
  if ! ( remote_load_config "$config_path" ); then
    printf '[ERROR] invalid remote.conf: %s\n' "$config_path" >&2
    exit 1
  fi

  local gh_ok=1 sys_ok=1
  if ! command -v gh >/dev/null 2>&1; then
    gh_ok=0
  elif ! gh auth status >/dev/null 2>&1; then
    gh_ok=0
  fi
  if ! systemctl_user_available; then
    sys_ok=0
  fi
  if [[ "$dry_run" -eq 1 ]]; then
    if [[ "$gh_ok" -eq 0 ]]; then
      printf '[WARN] gh missing/not authenticated; a real init would fail this pre-check.\n' >&2
    fi
    if [[ "$sys_ok" -eq 0 ]]; then
      printf '[WARN] systemctl --user unavailable; a real init would fail this pre-check.\n' >&2
    fi
  else
    if [[ "$gh_ok" -eq 0 ]]; then
      printf '[ERROR] gh is required and must be authenticated (gh auth status).\n' >&2
      exit 1
    fi
    if [[ "$sys_ok" -eq 0 ]]; then
      printf '[ERROR] systemctl --user is unavailable (systemd user session required).\n' >&2
      exit 1
    fi
  fi

  local esc_repo esc_workdir esc_config esc_path service_path
  if ! esc_repo="$(systemd_escape_arg "$REPO_ROOT")"; then
    printf '[ERROR] repository path contains a newline.\n' >&2
    exit 1
  fi
  if ! esc_workdir="$(systemd_escape_specifiers "$REPO_ROOT")"; then
    printf '[ERROR] repository path contains a newline.\n' >&2
    exit 1
  fi
  if ! esc_config="$(systemd_escape_arg "$config_path")"; then
    printf '[ERROR] config path contains a newline.\n' >&2
    exit 1
  fi
  if ! service_path="$(build_service_path)"; then
    printf '[ERROR] PATH contains a newline or double quote.\n' >&2
    exit 1
  fi
  if ! esc_path="$(systemd_escape_arg "$service_path")"; then
    printf '[ERROR] PATH could not be escaped for systemd.\n' >&2
    exit 1
  fi

  local service_content timer_content
  service_content="$(
    printf '[Unit]\n'
    printf 'Description=Skills Agents Remote Triad Poller\n'
    printf 'After=network-online.target\n\n'
    printf '[Service]\n'
    printf 'Type=oneshot\n'
    printf 'WorkingDirectory=%s\n' "$esc_workdir"
    printf 'Environment="PATH=%s"\n' "$esc_path"
    printf 'ExecStart="%s/remote/poller.sh" --once --config "%s"\n' "$esc_repo" "$esc_config"
    printf 'StandardOutput=journal\n'
    printf 'StandardError=journal\n'
    printf 'SyslogIdentifier=skills-remote-poller\n'
  )"
  timer_content="$(
    printf '[Unit]\n'
    printf 'Description=Run Skills Agents Remote Triad Poller periodically\n\n'
    printf '[Timer]\n'
    printf 'OnBootSec=1m\n'
    printf 'OnUnitActiveSec=%s\n' "$EVERY_VALUE"
    printf 'Persistent=true\n'
    printf 'Unit=%s\n\n' "$UNIT_SERVICE"
    printf '[Install]\n'
    printf 'WantedBy=timers.target\n'
  )"

  local unit_dir
  unit_dir="$(systemd_user_dir)"

  if [[ "$dry_run" -eq 1 ]]; then
    printf '[DRY-RUN] Unit: %s/%s\n' "$unit_dir" "$UNIT_SERVICE"
    printf '%s\n' "$service_content"
    printf '[DRY-RUN] Unit: %s/%s\n' "$unit_dir" "$UNIT_TIMER"
    printf '%s\n' "$timer_content"
    printf '[DRY-RUN] systemctl --user daemon-reload\n'
    printf '[DRY-RUN] systemctl --user enable --now %s\n' "$UNIT_TIMER"
    print_linger_hint
    exit 0
  fi

  mkdir -p "$unit_dir"
  write_unit_file "$unit_dir/$UNIT_SERVICE" "$service_content"
  write_unit_file "$unit_dir/$UNIT_TIMER" "$timer_content"
  systemctl --user daemon-reload
  systemctl --user enable --now "$UNIT_TIMER"
  printf 'Initialized: %s/%s and %s/%s\n' "$unit_dir" "$UNIT_SERVICE" "$unit_dir" "$UNIT_TIMER"
  print_linger_hint
  exit 0
}

cmd_status() {
  local config_path="$DEFAULT_CONFIG"
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --config)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--config requires a value"
        config_path="$2"
        shift 2
        ;;
      --config=*)
        config_path="${1#--config=}"
        [[ -n "$config_path" ]] || die_usage "--config requires a value"
        shift
        ;;
      *)
        die_usage "unknown option or argument for status: $1"
        ;;
    esac
  done

  local unit_dir
  unit_dir="$(systemd_user_dir)"
  if [[ ! -f "$unit_dir/$UNIT_TIMER" ]]; then
    printf "Timer: not initialized (run 'zpoller init')\n"
  elif systemctl_user_available; then
    local active="" unitfile="" last="" next=""
    active="$(systemctl --user show "$UNIT_TIMER" -p ActiveState --value 2>/dev/null)" || active=""
    unitfile="$(systemctl --user show "$UNIT_TIMER" -p UnitFileState --value 2>/dev/null)" || unitfile=""
    last="$(systemctl --user show "$UNIT_TIMER" -p LastTriggerUSec --value 2>/dev/null)" || last=""
    next="$(systemctl --user show "$UNIT_TIMER" -p NextElapseUSecRealtime --value 2>/dev/null)" || next=""
    if [[ -z "$active$unitfile$last$next" ]]; then
      printf 'Timer: unit files present; systemd --user status unavailable.\n'
    else
      printf 'Timer: active=%s unit=%s last=%s next=%s\n' "${active:-?}" "${unitfile:-?}" "${last:-?}" "${next:-?}"
    fi
  else
    printf 'Timer: unit files present; systemd --user unavailable (status unavailable).\n'
  fi

  if [[ ! -f "$config_path" ]]; then
    printf 'Config: %s (not found)\n' "$config_path"
  elif remote_load_config "$config_path" 2>/dev/null; then
    printf 'Config: %s (REMOTE_REPOS=%s)\n' "$config_path" "$REMOTE_REPOS"
  else
    printf 'Config: %s (invalid)\n' "$config_path"
  fi
  exit 0
}

cmd_pause() {
  [[ $# -eq 0 ]] || die_usage "pause takes no options: $1"
  local unit_dir
  unit_dir="$(systemd_user_dir)"
  if [[ ! -f "$unit_dir/$UNIT_TIMER" ]]; then
    printf "[ERROR] Timer not initialized; run 'zpoller init'.\n" >&2
    exit 1
  fi
  if ! command -v systemctl >/dev/null 2>&1; then
    printf '[ERROR] systemctl is not available.\n' >&2
    exit 1
  fi
  systemctl --user stop "$UNIT_TIMER"
  printf 'Paused: %s\n' "$UNIT_TIMER"
  exit 0
}

cmd_resume() {
  [[ $# -eq 0 ]] || die_usage "resume takes no options: $1"
  local unit_dir
  unit_dir="$(systemd_user_dir)"
  if [[ ! -f "$unit_dir/$UNIT_TIMER" ]]; then
    printf "[ERROR] Timer not initialized; run 'zpoller init'.\n" >&2
    exit 1
  fi
  if ! command -v systemctl >/dev/null 2>&1; then
    printf '[ERROR] systemctl is not available.\n' >&2
    exit 1
  fi
  systemctl --user start "$UNIT_TIMER"
  printf 'Resumed: %s\n' "$UNIT_TIMER"
  exit 0
}

cmd_run() {
  local config_path="$DEFAULT_CONFIG" dry_run=0
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --config)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--config requires a value"
        config_path="$2"
        shift 2
        ;;
      --config=*)
        config_path="${1#--config=}"
        [[ -n "$config_path" ]] || die_usage "--config requires a value"
        shift
        ;;
      --dry-run)
        dry_run=1
        shift
        ;;
      *)
        die_usage "unknown option or argument for run: $1"
        ;;
    esac
  done

  if [[ "$dry_run" -eq 1 ]]; then
    "$REPO_ROOT/remote/poller.sh" --dry-run --config "$config_path"
    exit $?
  fi

  local unit_dir
  unit_dir="$(systemd_user_dir)"
  if [[ -f "$unit_dir/$UNIT_SERVICE" ]] && systemctl_user_available; then
    systemctl --user start "$UNIT_SERVICE"
    printf 'Started: %s (journald)\n' "$UNIT_SERVICE"
    exit 0
  fi
  printf '[WARN] systemd --user not initialized; running poller directly.\n' >&2
  "$REPO_ROOT/remote/poller.sh" --once --config "$config_path"
  exit $?
}

cmd_log() {
  local follow=0 error_only=0 since="" lines=""
  while [[ $# -gt 0 ]]; do
    case "$1" in
      -f|--follow)
        follow=1
        shift
        ;;
      --error)
        error_only=1
        shift
        ;;
      --since)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--since requires a value"
        since="$2"
        shift 2
        ;;
      --since=*)
        since="${1#--since=}"
        [[ -n "$since" ]] || die_usage "--since requires a value"
        shift
        ;;
      -n|--lines)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "$1 requires a value"
        lines="$2"
        shift 2
        ;;
      --lines=*)
        lines="${1#--lines=}"
        [[ -n "$lines" ]] || die_usage "--lines requires a value"
        shift
        ;;
      *)
        die_usage "unknown option or argument for log: $1"
        ;;
    esac
  done

  if [[ -n "$lines" && ! "$lines" =~ ^[1-9][0-9]*$ ]]; then
    die_usage "invalid --lines (positive integer required): $lines"
  fi
  if ! command -v journalctl >/dev/null 2>&1; then
    printf '[ERROR] journalctl is not available.\n' >&2
    exit 1
  fi

  local -a args=(--user -u "$UNIT_SERVICE")
  if [[ "$follow" -eq 0 ]]; then
    args+=(--no-pager)
  else
    args+=(-f)
  fi
  [[ -n "$since" ]] && args+=(--since "$since")
  [[ -n "$lines" ]] && args+=(-n "$lines")

  local pattern='state:blocked|Main process exited|Failed|\[ERROR\]|bloqueado|error:'
  if [[ "$error_only" -eq 0 ]]; then
    journalctl "${args[@]}"
    exit 0
  fi

  if [[ "$follow" -eq 1 ]]; then
    journalctl "${args[@]}" 2>&1 | grep --line-buffered -Ei "$pattern" || true
    exit 0
  fi

  local output rc=0
  output="$(journalctl "${args[@]}" 2>&1)" || rc=$?
  if [[ "$rc" -ne 0 ]]; then
    printf '%s\n' "$output" >&2
    exit 1
  fi
  if printf '%s\n' "$output" | grep -Ei "$pattern" >/dev/null 2>&1; then
    printf '%s\n' "$output" | grep -Ei "$pattern"
    exit 0
  fi
  printf 'No matching error entries found.\n'
  exit 0
}

cmd_uninstall() {
  local dry_run=0
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --dry-run)
        dry_run=1
        shift
        ;;
      *)
        die_usage "unknown option or argument for uninstall: $1"
        ;;
    esac
  done

  local unit_dir service_path timer_path
  unit_dir="$(systemd_user_dir)"
  service_path="$unit_dir/$UNIT_SERVICE"
  timer_path="$unit_dir/$UNIT_TIMER"

  if [[ "$dry_run" -eq 1 ]]; then
    printf '[DRY-RUN] systemctl --user disable --now %s\n' "$UNIT_TIMER"
    [[ -e "$timer_path" ]] && printf '[DRY-RUN] Would remove %s\n' "$timer_path"
    [[ -e "$service_path" ]] && printf '[DRY-RUN] Would remove %s\n' "$service_path"
    printf '[DRY-RUN] systemctl --user daemon-reload\n'
    printf '[DRY-RUN] remote.conf preserved (not touched).\n'
    exit 0
  fi

  if systemctl_user_available; then
    systemctl --user disable --now "$UNIT_TIMER" 2>/dev/null || true
  fi
  rm -f -- "$timer_path" "$service_path" 2>/dev/null || true
  if command -v systemctl >/dev/null 2>&1; then
    systemctl --user daemon-reload 2>/dev/null || true
  fi
  printf 'Uninstalled zpoller units; remote.conf preserved.\n'
  exit 0
}

alias_default_rc() {
  case "$(basename -- "${SHELL:-}")" in
    zsh) printf '%s/.zshrc\n' "${ZDOTDIR:-$HOME}" ;;
    bash) printf '%s/.bashrc\n' "$HOME" ;;
    fish) printf '%s/fish/config.fish\n' "${XDG_CONFIG_HOME:-$HOME/.config}" ;;
    *) return 1 ;;
  esac
}

alias_kind_for() {
  local rc="$1" base
  base="$(basename -- "${SHELL:-}")"
  if [[ "$(basename -- "$rc")" == "config.fish" || "$base" == "fish" ]]; then
    printf 'fish\n'
  else
    printf 'posix\n'
  fi
}

# Per-shell single-quote escaping: POSIX ('->'\'') and fish ('->\').
alias_escape_value() {
  local kind="$1" value="$2"
  if [[ "$kind" == "fish" ]]; then
    printf '%s' "${value//\'/\\\'}"
  else
    printf '%s' "${value//\'/\'\\\'\'}"
  fi
}

alias_render_block() {
  local kind="$1" target="$2" escaped
  escaped="$(alias_escape_value "$kind" "$target")"
  printf '%s\n' "$ALIAS_MARK_START"
  if [[ "$kind" == "fish" ]]; then
    printf "function zpoller; '%s' \$argv; end\n" "$escaped"
  else
    printf "zpoller() { '%s' \"\$@\" ; }\n" "$escaped"
  fi
  printf '%s\n' "$ALIAS_MARK_END"
}

alias_strip_block() {
  local rc="$1"
  awk -v s="$ALIAS_MARK_START" -v e="$ALIAS_MARK_END" '
    $0 == s { skip = 1; next }
    $0 == e { skip = 0; next }
    skip != 1 { print }
  ' "$rc"
}

# O2: follow an existing rc symlink so the link is preserved on mv.
alias_resolve_rc() {
  local rc="$1" resolved
  if [[ -L "$rc" ]] && resolved="$(readlink -f -- "$rc" 2>/dev/null)"; then
    printf '%s\n' "$resolved"
    return 0
  fi
  printf '%s\n' "$rc"
}

cmd_alias() {
  local do_install=0 do_uninstall=0 shell_rc="" dry_run=0
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --install)
        do_install=1
        shift
        ;;
      --uninstall)
        do_uninstall=1
        shift
        ;;
      --shell-rc)
        [[ $# -ge 2 && -n "${2:-}" ]] || die_usage "--shell-rc requires a value"
        shell_rc="$2"
        shift 2
        ;;
      --shell-rc=*)
        shell_rc="${1#--shell-rc=}"
        [[ -n "$shell_rc" ]] || die_usage "--shell-rc requires a value"
        shift
        ;;
      --dry-run)
        dry_run=1
        shift
        ;;
      *)
        die_usage "unknown option or argument for alias: $1"
        ;;
    esac
  done

  if [[ "$do_install" -eq "$do_uninstall" ]]; then
    die_usage "alias requires exactly one of --install or --uninstall"
  fi

  local rc kind target
  target="${REPO_ROOT}/remote/zpoller.sh"
  if [[ -n "$shell_rc" ]]; then
    rc="$shell_rc"
    kind="$(alias_kind_for "$rc")"
  elif rc="$(alias_default_rc)"; then
    kind="$(alias_kind_for "$rc")"
  else
    if [[ "$do_install" -eq 1 ]]; then
      printf 'warning: unsupported shell %q; add this block to your shell rc manually:\n' "${SHELL:-}" >&2
      alias_render_block "posix" "$target"
    else
      printf 'warning: unsupported shell %q; no zpoller alias to remove\n' "${SHELL:-}" >&2
    fi
    exit 0
  fi
  rc="$(alias_resolve_rc "$rc")"

  if [[ "$dry_run" -eq 1 ]]; then
    if [[ "$do_install" -eq 1 ]]; then
      printf '[DRY-RUN] Would write the zpoller block to %s:\n' "$rc"
      alias_render_block "$kind" "$target"
    elif [[ -f "$rc" ]] && grep -Fq "$ALIAS_MARK_START" "$rc"; then
      printf '[DRY-RUN] Would remove the zpoller block from %s\n' "$rc"
    else
      printf 'No zpoller block in %s (nothing to do)\n' "$rc"
    fi
    exit 0
  fi

  local mode tmp
  mode="0644"
  if [[ -f "$rc" ]]; then
    mode="$(stat -c '%a' "$rc" 2>/dev/null || printf '0644')"
  fi

  if [[ "$do_uninstall" -eq 1 ]]; then
    if [[ ! -f "$rc" ]] || ! grep -Fq "$ALIAS_MARK_START" "$rc"; then
      printf 'No zpoller block in %s (nothing to do)\n' "$rc"
      exit 0
    fi
    tmp="$(mktemp "${rc}.zpoller.XXXXXX")"
    alias_strip_block "$rc" >"$tmp"
    chmod "$mode" -- "$tmp"
    mv -f -- "$tmp" "$rc"
    printf 'Removed zpoller block from %s\n' "$rc"
    exit 0
  fi

  mkdir -p "$(dirname -- "$rc")"
  tmp="$(mktemp "${rc}.zpoller.XXXXXX")"
  {
    if [[ -f "$rc" ]]; then
      alias_strip_block "$rc"
    fi
    alias_render_block "$kind" "$target"
  } >"$tmp"
  chmod "$mode" -- "$tmp"
  mv -f -- "$tmp" "$rc"
  printf 'Installed zpoller alias in %s\n' "$rc"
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
    init)
      shift
      cmd_init "$@"
      ;;
    status)
      shift
      cmd_status "$@"
      ;;
    pause)
      shift
      cmd_pause "$@"
      ;;
    resume)
      shift
      cmd_resume "$@"
      ;;
    run)
      shift
      cmd_run "$@"
      ;;
    log)
      shift
      cmd_log "$@"
      ;;
    labels)
      shift
      cmd_labels "$@"
      ;;
    uninstall)
      shift
      cmd_uninstall "$@"
      ;;
    alias)
      shift
      cmd_alias "$@"
      ;;
    *)
      printf '[ERROR] unknown subcommand: %s\n' "$1" >&2
      exit 2
      ;;
  esac
}

parse_help_first "$@"
main "$@"
