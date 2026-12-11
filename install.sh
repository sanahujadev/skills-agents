#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

# Modular non-interactive installer for skills-agents (Sprint 004 MS1).

CMD="install"
OPT_ALL=0
OPT_DEV_LINK=0
OPT_FORCE=0
OPT_DRY_RUN=0
OPT_YES=0
OPT_TUI=0
WITH_MEMORY=0
CONFIGURE_MCP=0
WITH_ZMEM_ALIAS=0
WITH_REMOTE=0
WITH_ZPOLLER_ALIAS=0
PROMPT_EOF=0
TUI_ACTIVE=0
TUI_SAVED_STTY=""
TUI_PRELOADED=0
TUI_MANIFEST_VALID=0
TUI_MANIFEST_CORRUPT=0
TUI_KEY=""
declare -a OPT_TOOLS=()
declare -a OPT_CUSTOM_DIRS_RAW=()
declare -a CUSTOM_DIRS=()
declare -a EPHEMERAL_PATHS=()

HOME_CANON=""
AGENTS_DIR=""
HUB_DIR=""
MANIFEST_PATH=""
SCRIPT_REAL=""
REPO_ROOT=""
declare -a REPO_SKILLS=()

declare -A TOOL_LABEL=(
  ["antigravity-app"]="Antigravity App"
  ["antigravity-ide"]="Antigravity IDE"
  ["agy"]="Antigravity CLI"
  ["gemini-cli"]="Gemini CLI"
  ["opencode"]="OpenCode"
  ["pi"]="Pi"
  ["claude-code"]="Claude Code"
  ["codex"]="Codex CLI"
  ["cursor"]="Cursor"
  ["windsurf"]="Windsurf"
)

declare -A TOOL_STRATEGY=(
  ["antigravity-app"]="symlink"
  ["antigravity-ide"]="symlink"
  ["agy"]="symlink"
  ["gemini-cli"]="hub-native"
  ["opencode"]="hub-native"
  ["pi"]="hub-native"
  ["claude-code"]="symlink"
  ["codex"]="symlink"
  ["cursor"]="symlink"
  ["windsurf"]="symlink"
)

declare -A TOOL_REL_PATH=(
  ["antigravity-app"]=".gemini/config/skills"
  ["antigravity-ide"]=".gemini/antigravity-ide/skills"
  ["agy"]=".gemini/config/skills"
  ["gemini-cli"]=".gemini/skills"
  ["opencode"]=".config/opencode/skills"
  ["pi"]=".pi/agent/skills"
  ["claude-code"]=".claude/skills"
  ["codex"]=".codex/skills"
  ["cursor"]=".cursor/skills"
  ["windsurf"]=".codeium/windsurf/skills"
)

declare -a ALL_CATALOG_SLUGS=(
  "antigravity-app"
  "antigravity-ide"
  "agy"
  "gemini-cli"
  "opencode"
  "pi"
  "claude-code"
  "codex"
  "cursor"
  "windsurf"
)

declare -a SYMLINK_CATALOG_SLUGS=(
  "antigravity-app"
  "antigravity-ide"
  "agy"
  "claude-code"
  "codex"
  "cursor"
  "windsurf"
)

declare -a HUB_NATIVE_CATALOG_SLUGS=(
  "gemini-cli"
  "opencode"
  "pi"
)

PREV_HUB_MODE=""
declare -a PREV_HUB_SKILLS=()
declare -a PREV_TOOL_LINKS=()
declare -a PREV_CREATED_DIRS=()
declare -a PREV_CREATED_FILES=()

declare -a ACTIVE_HUB_SKILLS=()
declare -a ACTIVE_TOOL_LINKS=()
declare -a CREATED_DIRS=()
declare -a CREATED_FILES=()

cleanup_ephemeral() {
  if [[ "$TUI_ACTIVE" -eq 1 ]]; then
    printf '\033[?25h' || true
    if [[ -n "$TUI_SAVED_STTY" ]]; then
      stty "$TUI_SAVED_STTY" 2>/dev/null || true
    fi
    TUI_ACTIVE=0
  fi
  local p
  for p in "${EPHEMERAL_PATHS[@]+"${EPHEMERAL_PATHS[@]}"}"; do
    if [[ -n "$p" && ( -e "$p" || -L "$p" ) ]]; then
      rm -rf -- "$p" || true
    fi
  done
}

handle_tui_signal() {
  cleanup_ephemeral
  exit 130
}

trap cleanup_ephemeral EXIT
trap handle_tui_signal INT TERM HUP QUIT

usage() {
  cat <<'EOF'
Usage: install.sh [SUBCOMMAND] [OPTIONS]

Install and manage skills-agents packages under ~/.agents/skills.
Running without explicit targets on an interactive TTY opens the TUI; in
non-interactive environments (no-TTY, empty/dumb TERM, or --yes) pass
--all, --tools <csv>, --custom-dir <dir>, or --dry-run (previews --all).

Subcommands:
  install            Install and reconcile skills (default)
  status             Show installation status (read-only)
  doctor             Alias for status (read-only diagnostics)
  uninstall          Remove managed skills, links, and empty created dirs

Options:
  --all              Select all autodetected tools
  --tools <csv>      Comma-separated list of tool slugs
  --custom-dir <dir> Additional symlink target directory (repeatable)
  --dev-link         Symlink ~/.agents/skills/<slug> to repo instead of copying
  --force            Replace unmanaged collisions and rebuild corrupt manifest
  --dry-run          Preview changes without modifying the filesystem
  --yes, -y          Non-interactive confirmation
  --with-memory      Also build/install the optional skills-memory binary (needs Go >= 1.24.0)
  --configure-mcp    Merge skills-memory MCP entries into OpenCode/Antigravity (requires --with-memory)
  --with-zmem-alias  Add the interactive zmem alias to your shell rc (requires --with-memory)
  --with-remote      Also enable the optional remote workflow (zpoller; needs gh)
  --with-zpoller-alias Add the interactive zpoller function to your shell rc (requires --with-remote)
  -h, --help         Show this help message and exit 0

Supported tools:
  antigravity-app    Antigravity App (symlink)
  antigravity-ide    Antigravity IDE (symlink)
  agy                Antigravity CLI (symlink)
  gemini-cli         Gemini CLI (hub-native)
  opencode           OpenCode (hub-native)
  pi                 Pi (hub-native)
  claude-code        Claude Code (symlink)
  codex              Codex CLI (symlink)
  cursor             Cursor (symlink)
  windsurf           Windsurf (symlink)

Exit codes:
  0    Success / healthy status / clean uninstall
  1    Runtime, environment, corrupt-manifest, or degraded/not-installed status
  2    Invalid CLI usage or boundary violation
  130  Cancelled by user in interactive TUI or interrupted by signal
EOF
}

parse_help_first() {
  local arg
  for arg in "$@"; do
    if [[ "$arg" == "--" ]]; then
      break
    fi
    if [[ "$arg" == "-h" || "$arg" == "--help" ]]; then
      usage
      exit 0
    fi
  done
}

add_tools_csv() {
  local csv="$1"
  if [[ -z "$csv" || "$csv" =~ ^,|,,|,$ ]]; then
    printf '[ERROR] Invalid --tools value: %s\n' "$csv" >&2
    exit 2
  fi
  local -a parts=()
  IFS=',' read -r -a parts <<< "$csv"
  local slug
  for slug in "${parts[@]}"; do
    if [[ -z "${TOOL_STRATEGY[$slug]:-}" ]]; then
      printf '[ERROR] Unknown tool slug in --tools: %s\n' "$slug" >&2
      exit 2
    fi
    OPT_TOOLS+=("$slug")
  done
}

parse_cli_args() {
  if [[ $# -gt 0 && "$1" != -* ]]; then
    case "$1" in
      install|status|doctor|uninstall)
        CMD="$1"
        shift
        ;;
      *)
        printf '[ERROR] Unknown subcommand or positional argument: %s\n' "$1" >&2
        exit 2
        ;;
    esac
  fi

  if [[ "$CMD" == "status" || "$CMD" == "doctor" ]]; then
    if [[ $# -gt 0 ]]; then
      printf '[ERROR] Subcommand '\''%s'\'' takes no options or extra arguments: %s\n' "$CMD" "$1" >&2
      exit 2
    fi
    return 0
  fi

  if [[ "$CMD" == "uninstall" ]]; then
    while [[ $# -gt 0 ]]; do
      case "$1" in
        --dry-run)
          OPT_DRY_RUN=1
          shift
          ;;
        --force)
          OPT_FORCE=1
          shift
          ;;
        --yes|-y)
          OPT_YES=1
          shift
          ;;
        *)
          printf '[ERROR] Unknown option or unexpected argument for uninstall: %s\n' "$1" >&2
          exit 2
          ;;
      esac
    done
    return 0
  fi

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --all)
        OPT_ALL=1
        shift
        ;;
      --tools)
        if [[ -z "${2:-}" ]]; then
          printf '[ERROR] --tools requires a non-empty comma-separated value\n' >&2
          exit 2
        fi
        add_tools_csv "$2"
        shift 2
        ;;
      --tools=*)
        add_tools_csv "${1#--tools=}"
        shift
        ;;
      --custom-dir)
        if [[ -z "${2:-}" ]]; then
          printf '[ERROR] --custom-dir requires a non-empty directory argument\n' >&2
          exit 2
        fi
        OPT_CUSTOM_DIRS_RAW+=("$2")
        shift 2
        ;;
      --custom-dir=*)
        local cval="${1#--custom-dir=}"
        if [[ -z "$cval" ]]; then
          printf '[ERROR] --custom-dir requires a non-empty directory argument\n' >&2
          exit 2
        fi
        OPT_CUSTOM_DIRS_RAW+=("$cval")
        shift
        ;;
      --dev-link)
        OPT_DEV_LINK=1
        shift
        ;;
      --force)
        OPT_FORCE=1
        shift
        ;;
      --with-memory)
        WITH_MEMORY=1
        shift
        ;;
      --configure-mcp)
        CONFIGURE_MCP=1
        shift
        ;;
      --with-zmem-alias)
        WITH_ZMEM_ALIAS=1
        shift
        ;;
      --with-remote)
        WITH_REMOTE=1
        shift
        ;;
      --with-zpoller-alias)
        WITH_ZPOLLER_ALIAS=1
        shift
        ;;
      --dry-run)
        OPT_DRY_RUN=1
        shift
        ;;
      --yes|-y)
        OPT_YES=1
        shift
        ;;
      *)
        printf '[ERROR] Unknown option or unexpected argument: %s\n' "$1" >&2
        exit 2
        ;;
    esac
  done

  if [[ "$CONFIGURE_MCP" -eq 1 && "$WITH_MEMORY" -eq 0 ]]; then
    printf '[ERROR] --configure-mcp requires --with-memory\n' >&2
    exit 2
  fi
  if [[ "$WITH_ZMEM_ALIAS" -eq 1 && "$WITH_MEMORY" -eq 0 ]]; then
    printf '[ERROR] --with-zmem-alias requires --with-memory\n' >&2
    exit 2
  fi
  if [[ "$WITH_ZPOLLER_ALIAS" -eq 1 && "$WITH_REMOTE" -eq 0 ]]; then
    printf '[ERROR] --with-zpoller-alias requires --with-remote\n' >&2
    exit 2
  fi

  if [[ "$OPT_ALL" -eq 0 && "${#OPT_TOOLS[@]}" -eq 0 && "${#OPT_CUSTOM_DIRS_RAW[@]}" -eq 0 ]]; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      OPT_ALL=1
      printf '[INFO] --dry-run without explicit targets: previewing --all autodetected tools.\n'
    elif [[ "$OPT_YES" -eq 0 && -t 0 && -t 1 && -n "${TERM:-}" && "${TERM}" != "dumb" ]]; then
      OPT_TUI=1
    else
      printf '[ERROR] No target selected (non-interactive terminal, invalid/dumb TERM, or --yes without targets). Pass --all, --tools <csv>, --custom-dir <dir>, or --dry-run.\n' >&2
      exit 2
    fi
  fi
}

validate_custom_dir_path() {
  local raw="$1"
  if [[ -z "$raw" || "$raw" =~ [[:cntrl:]] ]]; then
    printf '[ERROR] Invalid --custom-dir path.\n' >&2
    return 2
  fi
  local expanded
  if [[ "$raw" == "~" ]]; then
    expanded="$HOME_CANON"
  elif [[ "$raw" == "~/"* ]]; then
    expanded="$HOME_CANON/${raw#\~/}"
  else
    expanded="$raw"
  fi
  local canon
  if ! canon="$(realpath -m -- "$expanded" 2>/dev/null)"; then
    printf '[ERROR] Failed to resolve --custom-dir path: %s\n' "$raw" >&2
    return 2
  fi
  if [[ "$canon" == "/" || "$canon" == "$HOME_CANON" ]]; then
    printf '[ERROR] --custom-dir cannot point to / or HOME: %s\n' "$canon" >&2
    return 2
  fi
  if [[ "$REPO_ROOT" == "$canon" || "$REPO_ROOT" == "$canon/"* || "$canon" == "$REPO_ROOT/"* ]]; then
    printf '[ERROR] --custom-dir cannot overlap repository root: %s\n' "$canon" >&2
    return 2
  fi
  if [[ "$AGENTS_DIR" == "$canon" || "$AGENTS_DIR" == "$canon/"* || "$canon" == "$AGENTS_DIR/"* ]]; then
    printf '[ERROR] --custom-dir cannot overlap %s: %s\n' "$AGENTS_DIR" "$canon" >&2
    return 2
  fi
  printf '%s' "$canon"
  return 0
}

validate_environment_and_paths() {
  if [[ "$(uname -s)" != "Linux" ]]; then
    printf '[ERROR] Unsupported OS: Linux is required.\n' >&2
    exit 1
  fi
  if (( BASH_VERSINFO[0] < 5 )); then
    printf '[ERROR] Bash 5.0+ is required.\n' >&2
    exit 1
  fi

  if [[ -z "${HOME:-}" || "$HOME" != /* || "$HOME" =~ [[:cntrl:]] ]]; then
    printf '[ERROR] Invalid HOME environment variable.\n' >&2
    exit 2
  fi
  HOME_CANON="$(realpath -m -- "$HOME")" || exit 2
  if [[ -z "$HOME_CANON" || "$HOME_CANON" == "/" ]]; then
    printf '[ERROR] HOME cannot resolve to root directory /\n' >&2
    exit 2
  fi

  AGENTS_DIR="$HOME_CANON/.agents"
  HUB_DIR="$AGENTS_DIR/skills"
  MANIFEST_PATH="$HUB_DIR/.skills-agents.json"

  SCRIPT_REAL="$(realpath -- "${BASH_SOURCE[0]}")"
  REPO_ROOT="$(dirname -- "$SCRIPT_REAL")"

  if [[ ! -d "$REPO_ROOT/skills" ]]; then
    printf '[ERROR] Repository skills/ directory not found at %s/skills\n' "$REPO_ROOT" >&2
    exit 1
  fi

  REPO_SKILLS=()
  local entry slug
  while IFS= read -r entry; do
    [[ -z "$entry" ]] && continue
    slug="$(basename -- "$entry")"
    if [[ "$slug" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]] && [[ -f "$entry/SKILL.md" && ! -L "$entry/SKILL.md" ]]; then
      REPO_SKILLS+=("$slug")
    fi
  done < <(find "$REPO_ROOT/skills" -mindepth 1 -maxdepth 1 -type d ! -name '.*' | LC_ALL=C sort)

  if [[ "${#REPO_SKILLS[@]}" -eq 0 ]]; then
    printf '[ERROR] No valid skill packages found under %s/skills\n' "$REPO_ROOT" >&2
    exit 1
  fi

  CUSTOM_DIRS=()
  local -A seen_custom=()
  local raw canon
  for raw in "${OPT_CUSTOM_DIRS_RAW[@]+"${OPT_CUSTOM_DIRS_RAW[@]}"}"; do
    canon="$(validate_custom_dir_path "$raw")" || exit 2
    if [[ -z "${seen_custom[$canon]:-}" ]]; then
      seen_custom["$canon"]=1
      CUSTOM_DIRS+=("$canon")
    fi
  done
}

resolve_symlink_target() {
  local link_path="$1"
  local raw
  raw="$(readlink -- "$link_path")"
  if [[ "$raw" == /* ]]; then
    realpath -m -- "$raw"
  else
    realpath -m -- "$(dirname -- "$link_path")/$raw"
  fi
}

is_hub_skill_symlink() {
  local link_path="$1"
  local slug="$2"
  [[ -L "$link_path" ]] || return 1
  local resolved_link resolved_hub
  resolved_link="$(resolve_symlink_target "$link_path")"
  resolved_hub="$(realpath -m -- "$HUB_DIR/$slug")"
  [[ "$resolved_link" == "$HUB_DIR/$slug" || "$resolved_link" == "$resolved_hub" ]]
}

ensure_dir_tracked() {
  local target_dir="$1"
  local prefix=""
  local rest=""
  if [[ "$target_dir" == "$HOME_CANON" || "$target_dir" == "$HOME_CANON/"* ]]; then
    prefix="$HOME_CANON"
    rest="${target_dir#"$HOME_CANON"}"
  else
    prefix=""
    rest="$target_dir"
  fi
  rest="${rest#/}"
  [[ -z "$rest" ]] && return 0

  local -a parts=()
  IFS='/' read -r -a parts <<< "$rest"
  local cur="$prefix"
  local part
  for part in "${parts[@]}"; do
    [[ -z "$part" ]] && continue
    cur="$cur/$part"
    if [[ ! -e "$cur" && ! -L "$cur" ]]; then
      if [[ "$OPT_DRY_RUN" -eq 0 ]]; then
        mkdir -- "$cur"
        CREATED_DIRS+=("$cur")
      fi
    elif [[ ! -d "$cur" ]]; then
      printf '[ERROR] Path component exists and is not a directory: %s\n' "$cur" >&2
      exit 1
    fi
  done
}

is_tool_detected() {
  local slug="$1"
  case "$slug" in
    antigravity-app) [[ -d "$HOME_CANON/.gemini/antigravity" ]] ;;
    antigravity-ide) [[ -d "$HOME_CANON/.gemini/antigravity-ide" ]] ;;
    agy) [[ -d "$HOME_CANON/.gemini/antigravity-cli" ]] || command -v agy >/dev/null 2>&1 ;;
    gemini-cli) [[ -d "$HOME_CANON/.gemini/skills" ]] || command -v gemini >/dev/null 2>&1 ;;
    opencode) [[ -d "$HOME_CANON/.config/opencode" ]] || command -v opencode >/dev/null 2>&1 ;;
    pi) [[ -d "$HOME_CANON/.pi/agent" ]] || command -v pi >/dev/null 2>&1 ;;
    claude-code) [[ -d "$HOME_CANON/.claude" ]] || command -v claude >/dev/null 2>&1 ;;
    codex) [[ -d "$HOME_CANON/.codex" ]] || command -v codex >/dev/null 2>&1 ;;
    cursor) [[ -d "$HOME_CANON/.cursor" ]] || command -v cursor >/dev/null 2>&1 ;;
    windsurf) [[ -d "$HOME_CANON/.codeium/windsurf" ]] || command -v windsurf >/dev/null 2>&1 ;;
    *) return 1 ;;
  esac
}

json_escape() {
  local s="$1"
  s="${s//\\/\\\\}"
  s="${s//\"/\\\"}"
  printf '%s' "$s"
}

sort_unique_array() {
  local -n arr_ref="$1"
  if [[ "${#arr_ref[@]}" -eq 0 ]]; then
    return 0
  fi
  mapfile -t arr_ref < <(printf '%s\n' "${arr_ref[@]}" | LC_ALL=C sort -u)
}

write_manifest() {
  local hub_mode="$1"
  sort_unique_array ACTIVE_HUB_SKILLS
  sort_unique_array ACTIVE_TOOL_LINKS
  sort_unique_array CREATED_DIRS
  sort_unique_array CREATED_FILES

  local tmp_json
  tmp_json="$(mktemp "$HUB_DIR/.skills-agents.json.tmp.XXXXXX")"
  EPHEMERAL_PATHS+=("$tmp_json")

  {
    printf '{\n'
    printf '  "schema": 1,\n'
    printf '  "hub_mode": "%s",\n' "$(json_escape "$hub_mode")"

    write_json_array() {
      local key="$1"
      local trailing_comma="$2"
      local -n items_ref="$3"
      if [[ "${#items_ref[@]}" -eq 0 ]]; then
        printf '  "%s": []%s\n' "$key" "$trailing_comma"
      else
        printf '  "%s": [\n' "$key"
        local i
        for ((i = 0; i < ${#items_ref[@]}; i++)); do
          local comma=","
          if (( i == ${#items_ref[@]} - 1 )); then
            comma=""
          fi
          printf '    "%s"%s\n' "$(json_escape "${items_ref[$i]}")" "$comma"
        done
        printf '  ]%s\n' "$trailing_comma"
      fi
    }

    write_json_array "hub_skills" "," ACTIVE_HUB_SKILLS
    write_json_array "tool_links" "," ACTIVE_TOOL_LINKS
    write_json_array "created_dirs" "," CREATED_DIRS
    write_json_array "created_files" "" CREATED_FILES
    printf '}\n'
  } > "$tmp_json"

  mv -f -- "$tmp_json" "$MANIFEST_PATH"
}

read_manifest() {
  local mpath="$1"
  PREV_HUB_MODE=""
  PREV_HUB_SKILLS=()
  PREV_TOOL_LINKS=()
  PREV_CREATED_DIRS=()
  PREV_CREATED_FILES=()

  if [[ -L "$mpath" || ! -f "$mpath" || ! -r "$mpath" ]]; then
    return 1
  fi

  local parsed=""
  local awk_rc=0
  parsed="$(LC_ALL=C awk '
    function fail(msg) { exit 1 }
    function skip_ws() {
      while (pos <= len) {
        ch = substr(src, pos, 1)
        if (ch == " " || ch == "\t" || ch == "\n" || ch == "\r") pos++
        else break
      }
    }
    function expect_char(c) {
      skip_ws()
      if (pos > len || substr(src, pos, 1) != c) fail("expected " c)
      pos++
    }
    function parse_string(   out, c, nx) {
      skip_ws()
      if (pos > len || substr(src, pos, 1) != "\"") fail("expected quote")
      pos++
      out = ""
      while (pos <= len) {
        c = substr(src, pos, 1)
        if (c == "\"") { pos++; return out }
        if (c == "\\") {
          pos++
          if (pos > len) fail("dangling escape")
          nx = substr(src, pos, 1)
          if (nx == "\\" || nx == "\"") { out = out nx; pos++ }
          else fail("invalid escape")
        } else {
          if (c ~ /[[:cntrl:]]/) fail("control char in string")
          out = out c
          pos++
        }
      }
      fail("unterminated string")
    }
    function parse_int_one(   d) {
      skip_ws()
      if (pos > len || substr(src, pos, 1) != "1") fail("schema must be 1")
      pos++
      if (pos <= len && substr(src, pos, 1) ~ /[0-9]/) fail("schema must be 1")
      return 1
    }
    function parse_array(key,   val) {
      expect_char("[")
      skip_ws()
      if (pos <= len && substr(src, pos, 1) == "]") { pos++; return }
      while (1) {
        val = parse_string()
        printf "%s\t%s\n", key, val
        skip_ws()
        if (pos <= len && substr(src, pos, 1) == ",") { pos++; continue }
        if (pos <= len && substr(src, pos, 1) == "]") { pos++; return }
        fail("expected , or ]")
      }
    }
    BEGIN { src = "" }
    {
      if ($0 ~ /[\x01-\x08\x0b\x0c\x0e-\x1f\x7f]/) fail("control char")
      src = (NR == 1 ? $0 : src "\n" $0)
    }
    END {
      if (src == "") fail("empty")
      pos = 1; len = length(src)
      expect_char("{")
      if (parse_string() != "schema") fail("k1")
      expect_char(":")
      parse_int_one()
      expect_char(",")
      if (parse_string() != "hub_mode") fail("k2")
      expect_char(":")
      hm = parse_string()
      if (hm != "copy" && hm != "dev-link") fail("bad hub_mode")
      printf "hub_mode\t%s\n", hm
      expect_char(",")
      if (parse_string() != "hub_skills") fail("k3")
      expect_char(":")
      parse_array("hub_skills")
      expect_char(",")
      if (parse_string() != "tool_links") fail("k4")
      expect_char(":")
      parse_array("tool_links")
      expect_char(",")
      if (parse_string() != "created_dirs") fail("k5")
      expect_char(":")
      parse_array("created_dirs")
      expect_char(",")
      if (parse_string() != "created_files") fail("k6")
      expect_char(":")
      parse_array("created_files")
      expect_char("}")
      skip_ws()
      if (pos <= len) fail("trailing content")
    }
  ' "$mpath")" || awk_rc=$?

  if [[ "$awk_rc" -ne 0 ]]; then
    return 1
  fi

  local k v
  while IFS=$'\t' read -r k v; do
    [[ -z "$k" ]] && continue
    case "$k" in
      hub_mode)
        PREV_HUB_MODE="$v"
        ;;
      hub_skills)
        if [[ ! "$v" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]] || [[ "$v" =~ [[:cntrl:]] ]]; then
          return 1
        fi
        PREV_HUB_SKILLS+=("$v")
        ;;
      tool_links)
        if [[ "$v" != /* || "$v" =~ [[:cntrl:]] ]]; then
          return 1
        fi
        PREV_TOOL_LINKS+=("$v")
        ;;
      created_dirs)
        if [[ "$v" != /* || "$v" =~ [[:cntrl:]] ]]; then
          return 1
        fi
        PREV_CREATED_DIRS+=("$v")
        ;;
      created_files)
        if [[ "$v" != /* || "$v" =~ [[:cntrl:]] ]]; then
          return 1
        fi
        PREV_CREATED_FILES+=("$v")
        ;;
      *)
        return 1
        ;;
    esac
  done <<< "$parsed"

  [[ -n "$PREV_HUB_MODE" ]]
}

infer_previous_state() {
  PREV_HUB_MODE=""
  PREV_HUB_SKILLS=()
  PREV_TOOL_LINKS=()
  PREV_CREATED_DIRS=()
  PREV_CREATED_FILES=()

  local slug cand resolved
  for slug in "${REPO_SKILLS[@]}"; do
    cand="$HUB_DIR/$slug"
    if [[ -L "$cand" && -e "$cand" ]]; then
      resolved="$(realpath -- "$cand")"
      if [[ "$resolved" == "$REPO_ROOT/skills/$slug" ]]; then
        PREV_HUB_SKILLS+=("$slug")
      fi
    elif [[ -d "$cand" && ! -L "$cand" ]]; then
      if diff -rq -- "$REPO_ROOT/skills/$slug" "$cand" >/dev/null 2>&1; then
        PREV_HUB_SKILLS+=("$slug")
      fi
    fi
  done

  local -a infer_dirs=()
  local -A seen_infer_dirs=()
  local tslug idir_candidate
  for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
    if [[ "${TOOL_STRATEGY[$tslug]}" == "symlink" ]]; then
      idir_candidate="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
      if [[ -z "${seen_infer_dirs[$idir_candidate]:-}" ]]; then
        seen_infer_dirs["$idir_candidate"]=1
        infer_dirs+=("$idir_candidate")
      fi
    fi
  done
  local cdir
  for cdir in "${CUSTOM_DIRS[@]+"${CUSTOM_DIRS[@]}"}"; do
    [[ -z "$cdir" ]] && continue
    if [[ -z "${seen_infer_dirs[$cdir]:-}" ]]; then
      seen_infer_dirs["$cdir"]=1
      infer_dirs+=("$cdir")
    fi
  done

  local idir link_p
  for idir in "${infer_dirs[@]+"${infer_dirs[@]}"}"; do
    [[ -d "$idir" ]] || continue
    for slug in "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; do
      [[ -z "$slug" ]] && continue
      link_p="$idir/$slug"
      if [[ -L "$link_p" ]]; then
        if [[ "$(resolve_symlink_target "$link_p")" == "$(realpath -m -- "$HUB_DIR/$slug")" ]]; then
          PREV_TOOL_LINKS+=("$link_p")
        fi
      fi
    done
  done
}

in_array() {
  local needle="$1"
  shift
  local item
  for item in "$@"; do
    if [[ "$item" == "$needle" ]]; then
      return 0
    fi
  done
  return 1
}

ask_yes() {
  local prompt="$1" ans=""
  if [[ "${PROMPT_EOF:-0}" -eq 1 ]]; then
    return 1
  fi
  printf '%s' "$prompt"
  if ! IFS= read -r ans; then
    PROMPT_EOF=1
    ans=""
  fi
  case "$ans" in
    y|Y|yes|YES) return 0 ;;
    *) return 1 ;;
  esac
}

run_optional_memory_install() {
  [[ "$WITH_MEMORY" -eq 1 ]] || return 0
  local mem_script="${REPO_ROOT}/memory/scripts/install-memory.sh"
  if [[ ! -f "$mem_script" || ! -x "$mem_script" ]]; then
    printf '[WARN] Optional skills-memory skipped: installer not found at %s\n' "$mem_script" >&2
    return 0
  fi
  local mem_bin_dir="${BIN_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin}"
  local -a mem_args=(--bin-dir "$mem_bin_dir")
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    mem_args+=(--dry-run)
  fi
  if [[ "$WITH_ZMEM_ALIAS" -eq 1 ]]; then
    mem_args+=(--install-alias)
  fi
  local rc=0
  "$mem_script" "${mem_args[@]}" || rc=$?
  if [[ "$rc" -ne 0 ]]; then
    printf '[WARN] Optional skills-memory installation failed/skipped (skills installation remains healthy).\n' >&2
    return 0
  fi
  if [[ "$CONFIGURE_MCP" -eq 1 ]]; then
    local bin_path="$mem_bin_dir/skills-memory"
    local mcp_rc=0
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      if [[ -x "$bin_path" ]]; then
        "$bin_path" --role human setup-mcp --bin-path "$bin_path" --dry-run || mcp_rc=$?
        if [[ "$mcp_rc" -ne 0 ]]; then
          printf '[WARN] MCP configuration reported an issue (dry-run, non-fatal).\n' >&2
        fi
      else
        printf '[DRY-RUN] setup-mcp will run after a real install: %s --role human setup-mcp --bin-path %s\n' "$bin_path" "$bin_path"
        printf '[DRY-RUN] Templates: %s/examples/opencode-mcp.json %s/examples/antigravity-mcp.json\n' "$REPO_ROOT/memory" "$REPO_ROOT/memory"
      fi
    else
      if [[ -x "$bin_path" ]]; then
        "$bin_path" --role human setup-mcp --bin-path "$bin_path" || mcp_rc=$?
        if [[ "$mcp_rc" -ne 0 ]]; then
          printf '[WARN] MCP configuration reported an issue; skills and skills-memory remain installed.\n' >&2
        fi
      else
        printf '[WARN] skills-memory binary not found at %s; skipping MCP configuration.\n' "$bin_path" >&2
      fi
    fi
  fi
  return 0
}

run_optional_memory_prompt() {
  if ! ask_yes "Install optional skills-memory binary (requires Go >= 1.24.0)? [y/N]: "; then
    return 0
  fi
  WITH_MEMORY=1
  if ask_yes "Configure MCP entries in OpenCode/Antigravity (backup + idempotent merge)? [y/N]: "; then
    CONFIGURE_MCP=1
  fi
  if ask_yes "Add interactive shell alias 'zmem' to your shell rc? [y/N]: "; then
    WITH_ZMEM_ALIAS=1
  fi
  run_optional_memory_install
}

cleanup_zmem_alias() {
  local mem_script="${REPO_ROOT}/memory/scripts/install-memory.sh"
  if [[ ! -f "$mem_script" || ! -x "$mem_script" ]]; then
    return 0
  fi
  local -a args=(--uninstall-alias)
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    args+=(--dry-run)
  fi
  if ! "$mem_script" "${args[@]}"; then
    printf '[WARN] Could not clean up zmem alias (non-fatal).\n' >&2
  fi
  return 0
}

run_optional_remote_install() {
  [[ "$WITH_REMOTE" -eq 1 ]] || return 0
  local zpoller_script="${REPO_ROOT}/remote/zpoller.sh"
  if [[ ! -x "$zpoller_script" ]]; then
    printf '[WARN] Optional remote workflow skipped: missing executable %s\n' "$zpoller_script" >&2
    return 0
  fi

  # O2: install the alias first, independent of gh/systemd/remote.conf.
  if [[ "$WITH_ZPOLLER_ALIAS" -eq 1 ]]; then
    local -a alias_args=(alias --install)
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      alias_args+=(--dry-run)
    fi
    local alias_rc=0
    "$zpoller_script" "${alias_args[@]}" || alias_rc=$?
    if [[ "$alias_rc" -ne 0 ]]; then
      printf '[WARN] Could not install the zpoller shell function (non-fatal).\n' >&2
    fi
  fi

  if ! command -v gh >/dev/null 2>&1; then
    printf "[WARN] Optional remote workflow: 'gh' CLI not found in PATH; the zpoller alias (if requested) is installed, but runs need 'gh auth login'.\n" >&2
    return 0
  fi
  if ! gh auth status >/dev/null 2>&1; then
    printf "[WARN] Optional remote workflow: 'gh' is not authenticated; the zpoller alias (if requested) is installed, but runs need 'gh auth login'.\n" >&2
    return 0
  fi

  if ! command -v systemctl >/dev/null 2>&1 || ! systemctl --user show-environment >/dev/null 2>&1; then
    printf "[WARN] systemd --user is not available; zpoller config and 'zpoller run --dry-run' work, but periodic timers require systemd --user.\n" >&2
  fi

  local remote_conf="${XDG_CONFIG_HOME:-$HOME/.config}/skills-agents/remote.conf"
  if [[ -f "$remote_conf" ]]; then
    local validate_rc=0
    "$zpoller_script" config --validate --config "$remote_conf" || validate_rc=$?
    if [[ "$validate_rc" -ne 0 ]]; then
      printf "[WARN] Existing remote.conf failed validation; run '%s config' to review.\n" "$zpoller_script" >&2
    fi
  elif [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] remote.conf not found; run: "%s" config\n' "$zpoller_script"
  elif [[ "$OPT_YES" -eq 0 && -t 0 && -t 1 ]]; then
    if ask_yes "remote.conf not found. Run guided 'zpoller config' now? [y/N]: "; then
      local cfg_rc=0
      "$zpoller_script" config || cfg_rc=$?
      if [[ "$cfg_rc" -ne 0 ]]; then
        printf '[WARN] zpoller config failed or was cancelled (non-fatal).\n' >&2
      fi
    fi
  else
    printf "[INFO] remote.conf not found. Run 'zpoller config' (or '%s config') to configure repositories.\n" "$zpoller_script"
  fi
  return 0
}

run_optional_remote_prompt() {
  if ! ask_yes "Configure optional remote workflow (zpoller; needs gh for runs)? [y/N]: "; then
    return 0
  fi
  WITH_REMOTE=1
  if ask_yes "Add interactive shell function 'zpoller' to your shell rc? [y/N]: "; then
    WITH_ZPOLLER_ALIAS=1
  fi
  run_optional_remote_install
}

cleanup_zpoller_alias() {
  local zpoller_script="${REPO_ROOT}/remote/zpoller.sh"
  if [[ ! -x "$zpoller_script" ]]; then
    return 0
  fi
  local -a args=(alias --uninstall)
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    args+=(--dry-run)
  fi
  if ! "$zpoller_script" "${args[@]}"; then
    printf '[WARN] Could not clean up zpoller alias (non-fatal).\n' >&2
  fi
  return 0
}

cmd_install() {
  local desired_mode="copy"
  [[ "$OPT_DEV_LINK" -eq 1 ]] && desired_mode="dev-link"

  # 1. Sweep orphan ephemeral files in Hub
  if [[ "$OPT_DRY_RUN" -eq 0 && -d "$HUB_DIR" ]]; then
    local stale
    while IFS= read -r stale; do
      [[ -z "$stale" ]] && continue
      rm -rf -- "$stale"
    done < <(find "$HUB_DIR" -mindepth 1 -maxdepth 1 \( -name '.staging-*' -o -name '.skills-agents.json.tmp.*' \) | LC_ALL=C sort)
  fi

  # 2. Load previous manifest or infer state (reusing TUI preload when valid, A5/A6)
  if [[ "$TUI_PRELOADED" -eq 1 && "$TUI_MANIFEST_CORRUPT" -eq 0 ]]; then
    : # PREV_* already populated by load_tui_previous_state
  elif [[ -e "$MANIFEST_PATH" || -L "$MANIFEST_PATH" ]]; then
    if ! read_manifest "$MANIFEST_PATH"; then
      if [[ "$OPT_FORCE" -eq 0 ]]; then
        printf '[ERROR] Corrupt or invalid manifest at %s (re-run with --force to rebuild).\n' "$MANIFEST_PATH" >&2
        exit 1
      fi
      printf '[WARN] Rebuilding invalid manifest at %s (--force).\n' "$MANIFEST_PATH" >&2
      if [[ "$OPT_DRY_RUN" -eq 0 ]]; then
        rm -f -- "$MANIFEST_PATH"
      fi
      infer_previous_state
    fi
  else
    infer_previous_state
  fi

  # Determine desired tool selection
  local -A selected_tools_map=()
  local tslug
  if [[ "$OPT_ALL" -eq 1 ]]; then
    for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
      if is_tool_detected "$tslug"; then
        selected_tools_map["$tslug"]=1
      fi
    done
  fi
  for tslug in "${OPT_TOOLS[@]+"${OPT_TOOLS[@]}"}"; do
    [[ -n "$tslug" ]] && selected_tools_map["$tslug"]=1
  done

  local -a DESIRED_HUB_NATIVE=()
  local -a DESIRED_SYMLINK_DIRS=()
  local -A seen_symlink_dirs=()
  for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
    if [[ -n "${selected_tools_map[$tslug]:-}" ]]; then
      if [[ "${TOOL_STRATEGY[$tslug]}" == "hub-native" ]]; then
        DESIRED_HUB_NATIVE+=("$tslug")
      else
        local tdir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
        if [[ -z "${seen_symlink_dirs[$tdir]:-}" ]]; then
          seen_symlink_dirs["$tdir"]=1
          DESIRED_SYMLINK_DIRS+=("$tdir")
        fi
      fi
    fi
  done
  local cdir
  for cdir in "${CUSTOM_DIRS[@]+"${CUSTOM_DIRS[@]}"}"; do
    [[ -z "$cdir" ]] && continue
    if [[ -z "${seen_symlink_dirs[$cdir]:-}" ]]; then
      seen_symlink_dirs["$cdir"]=1
      DESIRED_SYMLINK_DIRS+=("$cdir")
    fi
  done

  # 3. Declarative pruning of old tool links and old hub skills
  local old_link old_dir old_base
  for old_link in "${PREV_TOOL_LINKS[@]+"${PREV_TOOL_LINKS[@]}"}"; do
    [[ -z "$old_link" ]] && continue
    old_dir="$(dirname -- "$old_link")"
    old_base="$(basename -- "$old_link")"
    if ! in_array "$old_dir" "${DESIRED_SYMLINK_DIRS[@]+"${DESIRED_SYMLINK_DIRS[@]}"}" || ! in_array "$old_base" "${REPO_SKILLS[@]}"; then
      if [[ -L "$old_link" ]]; then
        if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
          printf '[DRY-RUN] PRUNE %s\n' "$old_link"
        else
          rm -f -- "$old_link"
          printf '[PRUNE] %s\n' "$old_link"
        fi
      elif [[ -e "$old_link" ]]; then
        printf '[WARN] Expected managed symlink at %s, found non-symlink; leaving untouched.\n' "$old_link" >&2
      fi
    fi
  done

  local old_slug
  for old_slug in "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; do
    [[ -z "$old_slug" ]] && continue
    if ! in_array "$old_slug" "${REPO_SKILLS[@]}"; then
      local old_hub_entry="$HUB_DIR/$old_slug"
      if [[ -e "$old_hub_entry" || -L "$old_hub_entry" ]]; then
        if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
          printf '[DRY-RUN] PRUNE %s\n' "$old_hub_entry"
        else
          rm -rf -- "$old_hub_entry"
          printf '[PRUNE] %s\n' "$old_hub_entry"
        fi
      fi
    fi
  done

  # 4. Materialize Hub (~/.agents/skills/<slug>)
  ensure_dir_tracked "$HUB_DIR"

  local slug hub_entry repo_entry
  for slug in "${REPO_SKILLS[@]}"; do
    hub_entry="$HUB_DIR/$slug"
    repo_entry="$REPO_ROOT/skills/$slug"
    if [[ ( -e "$hub_entry" || -L "$hub_entry" ) && "$OPT_FORCE" -eq 0 ]] && ! in_array "$slug" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; then
      printf '[WARN] Collision at %s (unmanaged entry; skipping — pass --force to replace)\n' "$hub_entry" >&2
      if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
        printf '[DRY-RUN] SKIP (collision) %s\n' "$hub_entry"
      fi
      continue
    fi

    local diverged_owned=0
    if in_array "$slug" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}" && [[ -d "$hub_entry" && ! -L "$hub_entry" ]]; then
      if ! diff -rq -- "$repo_entry" "$hub_entry" >/dev/null 2>&1; then
        diverged_owned=1
      fi
    fi

    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      if [[ "$desired_mode" == "dev-link" ]]; then
        if [[ "$diverged_owned" -eq 1 ]]; then
          printf '[DRY-RUN] UPDATE %s (switching diverged Hub copy to --dev-link; Hub copies are disposable)\n' "$hub_entry"
        else
          printf '[DRY-RUN] LINK %s -> %s\n' "$hub_entry" "$repo_entry"
        fi
      else
        if [[ "$diverged_owned" -eq 1 ]]; then
          printf '[DRY-RUN] UPDATE %s (refreshed from repo; Hub copies are disposable)\n' "$hub_entry"
        else
          printf '[DRY-RUN] COPY %s\n' "$hub_entry"
        fi
      fi
      ACTIVE_HUB_SKILLS+=("$slug")
      continue
    fi

    if [[ "$desired_mode" == "copy" ]]; then
      local stage_dir
      stage_dir="$(mktemp -d "$HUB_DIR/.staging-${slug}.XXXXXX")"
      EPHEMERAL_PATHS+=("$stage_dir")
      cp -a -- "$repo_entry/." "$stage_dir/"
      if [[ ! -f "$stage_dir/SKILL.md" ]]; then
        printf '[ERROR] Staged skill missing SKILL.md: %s\n' "$stage_dir" >&2
        exit 1
      fi
      if [[ -e "$hub_entry" || -L "$hub_entry" ]]; then
        rm -rf -- "$hub_entry"
      fi
      mv -T -- "$stage_dir" "$hub_entry"
      if [[ "$diverged_owned" -eq 1 ]]; then
        printf '[UPDATE] %s (refreshed from repo; Hub copies are disposable)\n' "$hub_entry"
      else
        printf '[COPY] %s\n' "$hub_entry"
      fi
    else
      if [[ "$diverged_owned" -eq 1 ]]; then
        printf '[UPDATE] %s (switching diverged Hub copy to --dev-link; Hub copies are disposable)\n' "$hub_entry"
      fi
      if [[ -e "$hub_entry" || -L "$hub_entry" ]]; then
        rm -rf -- "$hub_entry"
      fi
      ln -s -- "$repo_entry" "$hub_entry"
      printf '[LINK] %s -> %s\n' "$hub_entry" "$repo_entry"
    fi
    ACTIVE_HUB_SKILLS+=("$slug")
  done

  # 5a. Hub-native tools
  for tslug in "${DESIRED_HUB_NATIVE[@]+"${DESIRED_HUB_NATIVE[@]}"}"; do
    [[ -z "$tslug" ]] && continue
    printf '[INFO] %s: hub-native (served via ~/.agents/skills)\n' "$tslug"
    local tool_dir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
    if [[ -d "$tool_dir" ]]; then
      local s_slug cand cand_real
      for s_slug in "${REPO_SKILLS[@]}"; do
        cand="$tool_dir/$s_slug"
        if [[ -L "$cand" ]]; then
          local is_redundant=0
          if [[ ! -e "$cand" ]]; then
            is_redundant=1
          else
            cand_real="$(realpath -- "$cand")"
            if [[ "$cand_real" == "$HUB_DIR/$s_slug" || "$cand_real" == "$REPO_ROOT/skills/$s_slug" ]]; then
              is_redundant=1
            fi
          fi
          if [[ "$is_redundant" -eq 1 ]]; then
            if [[ "$OPT_FORCE" -eq 1 ]]; then
              if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
                printf '[DRY-RUN] PRUNE-REDUNDANT %s\n' "$cand"
              else
                rm -f -- "$cand"
                printf '[PRUNE-REDUNDANT] %s\n' "$cand"
              fi
            else
              printf '[WARN] Redundant symlink %s in hub-native tool %s (pass --force to prune)\n' "$cand" "$tslug" >&2
            fi
          else
            printf '[WARN] Unmanaged duplicate at %s in hub-native tool %s; inspect/remove manually: rm -rf -- '\''%s'\''\n' "$cand" "$tslug" "$cand" >&2
          fi
        elif [[ -e "$cand" ]]; then
          printf '[WARN] Unmanaged duplicate at %s in hub-native tool %s; inspect/remove manually: rm -rf -- '\''%s'\''\n' "$cand" "$tslug" "$cand" >&2
        fi
      done
    fi
  done

  # 5b. Symlink targets
  local target_dir link_path hub_target
  for target_dir in "${DESIRED_SYMLINK_DIRS[@]+"${DESIRED_SYMLINK_DIRS[@]}"}"; do
    [[ -z "$target_dir" ]] && continue
    if [[ "${#ACTIVE_HUB_SKILLS[@]}" -gt 0 ]]; then
      ensure_dir_tracked "$target_dir"
    fi
    for slug in "${ACTIVE_HUB_SKILLS[@]+"${ACTIVE_HUB_SKILLS[@]}"}"; do
      [[ -z "$slug" ]] && continue
      link_path="$target_dir/$slug"
      hub_target="$HUB_DIR/$slug"

      if [[ -L "$link_path" && "$(resolve_symlink_target "$link_path")" == "$(realpath -m -- "$hub_target")" ]]; then
        if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
          printf '[DRY-RUN] LINK %s -> %s\n' "$link_path" "$hub_target"
        else
          ln -sfn -- "$hub_target" "$link_path"
          printf '[LINK] %s -> %s\n' "$link_path" "$hub_target"
        fi
        ACTIVE_TOOL_LINKS+=("$link_path")
        continue
      fi

      if [[ ( -e "$link_path" || -L "$link_path" ) && "$OPT_FORCE" -eq 0 ]] && { ! in_array "$link_path" "${PREV_TOOL_LINKS[@]+"${PREV_TOOL_LINKS[@]}"}" || [[ ! -L "$link_path" ]]; }; then
        printf '[WARN] Collision at %s (unmanaged entry; skipping — pass --force to replace)\n' "$link_path" >&2
        if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
          printf '[DRY-RUN] SKIP (collision) %s\n' "$link_path"
        fi
        continue
      fi

      if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
        printf '[DRY-RUN] LINK %s -> %s\n' "$link_path" "$hub_target"
      else
        if [[ -L "$link_path" ]]; then
          rm -f -- "$link_path"
        elif [[ -e "$link_path" ]]; then
          rm -rf -- "$link_path"
        fi
        ln -s -- "$hub_target" "$link_path"
        printf '[LINK] %s -> %s\n' "$link_path" "$hub_target"
      fi
      ACTIVE_TOOL_LINKS+=("$link_path")
    done
  done

  # 6. Dry-run exit, gentle-ai hook, and manifest write
  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    run_optional_memory_install
    run_optional_remote_install
    exit 0
  fi

  local atl_existed=0
  if [[ -e "$AGENTS_DIR/.atl" || -L "$AGENTS_DIR/.atl" ]]; then
    atl_existed=1
  fi

  if command -v gentle-ai >/dev/null 2>&1; then
    local gai_rc=0
    (cd "$AGENTS_DIR" && gentle-ai skill-registry refresh --force >/dev/null 2>&1) || gai_rc=$?
    if [[ "$gai_rc" -ne 0 ]]; then
      printf '[WARN] gentle-ai skill-registry refresh failed (non-fatal)\n' >&2
    fi
    if [[ "$atl_existed" -eq 0 ]]; then
      if [[ -d "$AGENTS_DIR/.atl" && ! -L "$AGENTS_DIR/.atl" ]]; then
        CREATED_DIRS+=("$AGENTS_DIR/.atl")
      fi
      if [[ -f "$AGENTS_DIR/.atl/skill-registry.md" && ! -L "$AGENTS_DIR/.atl/skill-registry.md" ]]; then
        CREATED_FILES+=("$AGENTS_DIR/.atl/skill-registry.md")
      fi
    fi
  else
    printf '[INFO] gentle-ai not found in PATH; skipping skill-registry refresh.\n'
  fi

  local -a merged_dirs=()
  local -a merged_files=()
  local d f
  for d in "${PREV_CREATED_DIRS[@]+"${PREV_CREATED_DIRS[@]}"}" "${CREATED_DIRS[@]+"${CREATED_DIRS[@]}"}"; do
    [[ -n "$d" && -d "$d" && ! -L "$d" ]] && merged_dirs+=("$d")
  done
  for f in "${PREV_CREATED_FILES[@]+"${PREV_CREATED_FILES[@]}"}" "${CREATED_FILES[@]+"${CREATED_FILES[@]}"}"; do
    [[ -n "$f" && -f "$f" && ! -L "$f" ]] && merged_files+=("$f")
  done
  if [[ "${#merged_dirs[@]}" -gt 0 ]]; then
    CREATED_DIRS=("${merged_dirs[@]}")
  else
    CREATED_DIRS=()
  fi
  if [[ "${#merged_files[@]}" -gt 0 ]]; then
    CREATED_FILES=("${merged_files[@]}")
  else
    CREATED_FILES=()
  fi

  write_manifest "$desired_mode"

  run_optional_memory_install
  run_optional_remote_install
}

cmd_status() {
  local issues=0
  local manifest_loaded=0
  local hub_exists=0
  [[ -d "$HUB_DIR" ]] && hub_exists=1

  # Condition 1: Hub and manifest presence/integrity (strictly read-only)
  if [[ "$hub_exists" -eq 0 ]]; then
    local -a inferred_orphan_links=()
    local -A seen_orphan_links=()
    local tslug idir slug link_p
    for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
      [[ "${TOOL_STRATEGY[$tslug]}" == "symlink" ]] || continue
      idir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
      [[ -d "$idir" ]] || continue
      for slug in "${REPO_SKILLS[@]}"; do
        link_p="$idir/$slug"
        if is_hub_skill_symlink "$link_p" "$slug" && [[ -z "${seen_orphan_links[$link_p]:-}" ]]; then
          seen_orphan_links["$link_p"]=1
          inferred_orphan_links+=("$link_p")
        fi
      done
    done

    if [[ "${#inferred_orphan_links[@]}" -eq 0 ]]; then
      printf '[ISSUE] Status: not installed (Hub directory %s does not exist)\n' "$HUB_DIR"
      return 1
    fi

    printf '[ISSUE] manifest missing (inferred entries found; run ./install.sh to rebuild manifest)\n'
    issues=$((issues + 1))
    for link_p in "${inferred_orphan_links[@]}"; do
      printf '[ISSUE] Inferred dangling tool symlink: %s\n' "$link_p"
      issues=$((issues + 1))
    done
  elif [[ ! -e "$MANIFEST_PATH" && ! -L "$MANIFEST_PATH" ]]; then
    local -a inferred_traces=()
    local -A seen_inferred_traces=()
    local slug cand tslug idir link_p
    for slug in "${REPO_SKILLS[@]}"; do
      cand="$HUB_DIR/$slug"
      if [[ -e "$cand" || -L "$cand" ]] && [[ -z "${seen_inferred_traces[$cand]:-}" ]]; then
        seen_inferred_traces["$cand"]=1
        inferred_traces+=("$cand")
      fi
    done
    for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
      [[ "${TOOL_STRATEGY[$tslug]}" == "symlink" ]] || continue
      idir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
      [[ -d "$idir" ]] || continue
      for slug in "${REPO_SKILLS[@]}"; do
        link_p="$idir/$slug"
        if is_hub_skill_symlink "$link_p" "$slug" && [[ -z "${seen_inferred_traces[$link_p]:-}" ]]; then
          seen_inferred_traces["$link_p"]=1
          inferred_traces+=("$link_p")
        fi
      done
    done

    if [[ "${#inferred_traces[@]}" -eq 0 ]]; then
      printf '[ISSUE] Status: not installed (no manifest or managed skills in %s)\n' "$HUB_DIR"
      if [[ -e "$HUB_DIR/.git" || -L "$HUB_DIR/.git" ]]; then
        printf '[INFO] Hub Git repository preserved: %s/.git\n' "$HUB_DIR"
      fi
      local entry ename
      while IFS= read -r entry; do
        [[ -z "$entry" ]] && continue
        ename="$(basename -- "$entry")"
        if ! in_array "$ename" "${REPO_SKILLS[@]}"; then
          printf '[INFO] Third-party Hub entry preserved: %s/%s\n' "$HUB_DIR" "$ename"
        fi
      done < <(find "$HUB_DIR" -mindepth 1 -maxdepth 1 ! -name '.*' | LC_ALL=C sort)
      return 1
    fi

    printf '[ISSUE] manifest missing (inferred entries found; run ./install.sh to rebuild manifest)\n'
    issues=$((issues + 1))
    for cand in "${inferred_traces[@]}"; do
      printf '[ISSUE] Inferred managed entry without manifest: %s\n' "$cand"
      issues=$((issues + 1))
    done
  else
    if ! read_manifest "$MANIFEST_PATH"; then
      printf '[ISSUE] Corrupt or invalid manifest at %s (re-run install with --force to rebuild)\n' "$MANIFEST_PATH"
      return 1
    fi
    manifest_loaded=1
  fi

  # Condition 2: Orphan ephemeral artifacts in Hub
  if [[ "$hub_exists" -eq 1 ]]; then
    local stale
    while IFS= read -r stale; do
      [[ -z "$stale" ]] && continue
      printf '[ISSUE] Orphan ephemeral artifact in Hub: %s\n' "$stale"
      issues=$((issues + 1))
    done < <(find "$HUB_DIR" -mindepth 1 -maxdepth 1 \( -name '.staging-*' -o -name '.skills-agents.json.tmp.*' \) | LC_ALL=C sort)
  fi

  # Conditions 3 & 4: Only evaluated when manifest is valid (I1)
  local -a ACTIVE_MANAGED_DIRS=()
  if [[ "$manifest_loaded" -eq 1 ]]; then
    # Condition 3: Health of REPO_SKILLS in Hub
    local slug hub_entry repo_entry
    for slug in "${REPO_SKILLS[@]}"; do
      hub_entry="$HUB_DIR/$slug"
      repo_entry="$REPO_ROOT/skills/$slug"
      if ! in_array "$slug" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; then
        if [[ -e "$hub_entry" || -L "$hub_entry" ]]; then
          printf '[ISSUE] Unmanaged collision in Hub: %s\n' "$hub_entry"
        else
          printf '[ISSUE] Missing skill in Hub: %s\n' "$hub_entry"
        fi
        issues=$((issues + 1))
      else
        if [[ "$PREV_HUB_MODE" == "dev-link" ]]; then
          if [[ -L "$hub_entry" && -e "$hub_entry" && "$(realpath -- "$hub_entry")" == "$repo_entry" ]]; then
            printf '[OK] Hub skill (dev-link): %s\n' "$slug"
          else
            printf '[ISSUE] Broken or mismatched dev-link in Hub: %s\n' "$hub_entry"
            issues=$((issues + 1))
          fi
        else
          if [[ -d "$hub_entry" && ! -L "$hub_entry" && -f "$hub_entry/SKILL.md" ]] && diff -rq -- "$repo_entry" "$hub_entry" >/dev/null 2>&1; then
            printf '[OK] Hub skill (copy): %s\n' "$slug"
          else
            printf '[ISSUE] Missing, mismatched, or stale copy in Hub: %s\n' "$hub_entry"
            issues=$((issues + 1))
          fi
        fi
      fi
    done

    # Condition 4: Orphans in manifest (hub_skills & tool_links)
    local mslug
    for mslug in "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; do
      [[ -z "$mslug" ]] && continue
      if ! in_array "$mslug" "${REPO_SKILLS[@]}"; then
        printf '[ISSUE] Orphan skill in manifest (removed from repo): %s\n' "$mslug"
        issues=$((issues + 1))
      fi
    done

    local mlink mbase
    local -A seen_active_dirs=()
    for mlink in "${PREV_TOOL_LINKS[@]+"${PREV_TOOL_LINKS[@]}"}"; do
      [[ -z "$mlink" ]] && continue
      local mdir
      mdir="$(dirname -- "$mlink")"
      if [[ -z "${seen_active_dirs[$mdir]:-}" ]]; then
        seen_active_dirs["$mdir"]=1
        ACTIVE_MANAGED_DIRS+=("$mdir")
      fi
      mbase="$(basename -- "$mlink")"
      if in_array "$mbase" "${REPO_SKILLS[@]}" && in_array "$mbase" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}" && [[ -L "$mlink" && -e "$mlink" ]] && is_hub_skill_symlink "$mlink" "$mbase"; then
        printf '[OK] Managed link: %s\n' "$mlink"
      else
        printf '[ISSUE] Unhealthy managed link: %s\n' "$mlink"
        issues=$((issues + 1))
      fi
    done

    # Condition 5a: Partial collisions/missing links in active symlink dirs
    if [[ "${#ACTIVE_MANAGED_DIRS[@]}" -gt 0 ]]; then
      mapfile -t ACTIVE_MANAGED_DIRS < <(printf '%s\n' "${ACTIVE_MANAGED_DIRS[@]}" | LC_ALL=C sort)
    fi
    local adir
    for adir in "${ACTIVE_MANAGED_DIRS[@]+"${ACTIVE_MANAGED_DIRS[@]}"}"; do
      [[ -z "$adir" ]] && continue
      for slug in "${REPO_SKILLS[@]}"; do
        if ! in_array "$adir/$slug" "${PREV_TOOL_LINKS[@]+"${PREV_TOOL_LINKS[@]}"}"; then
          if [[ -e "$adir/$slug" || -L "$adir/$slug" ]]; then
            printf '[ISSUE] Unmanaged collision in target dir: %s\n' "$adir/$slug"
            issues=$((issues + 1))
          elif in_array "$slug" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; then
            printf '[ISSUE] Missing link in active target dir: %s\n' "$adir/$slug"
            issues=$((issues + 1))
          fi
        fi
      done
    done
  fi

  # Condition 5b: Duplicates in hub-native tools
  local tslug tool_dir s_slug cand cand_real
  for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
    [[ "${TOOL_STRATEGY[$tslug]}" == "hub-native" ]] || continue
    tool_dir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
    if is_tool_detected "$tslug" || [[ -d "$tool_dir" ]]; then
      local hn_issues=0
      if [[ -d "$tool_dir" ]]; then
        for s_slug in "${REPO_SKILLS[@]}"; do
          cand="$tool_dir/$s_slug"
          if [[ -L "$cand" ]]; then
            local is_red=0
            if [[ ! -e "$cand" ]]; then
              is_red=1
            else
              cand_real="$(realpath -- "$cand")"
              if [[ "$cand_real" == "$HUB_DIR/$s_slug" || "$cand_real" == "$REPO_ROOT/skills/$s_slug" ]]; then
                is_red=1
              fi
            fi
            if [[ "$is_red" -eq 1 ]]; then
              printf '[ISSUE] Redundant symlink in hub-native tool %s: %s (run ./install.sh --all --force)\n' "$tslug" "$cand"
            else
              printf '[ISSUE] Unmanaged duplicate in hub-native tool %s: %s (inspect/remove: rm -rf -- '\''%s'\'')\n' "$tslug" "$cand" "$cand"
            fi
            issues=$((issues + 1))
            hn_issues=$((hn_issues + 1))
          elif [[ -e "$cand" ]]; then
            printf '[ISSUE] Unmanaged duplicate in hub-native tool %s: %s (inspect/remove: rm -rf -- '\''%s'\'')\n' "$tslug" "$cand" "$cand"
            issues=$((issues + 1))
            hn_issues=$((hn_issues + 1))
          fi
        done
      fi
      if [[ "$hn_issues" -eq 0 ]]; then
        printf '[OK] Hub-native tool healthy: %s\n' "$tslug"
      fi
    fi
  done

  # Condition 6: Detected symlink tools not currently linked ([INFO], exit 0)
  for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
    [[ "${TOOL_STRATEGY[$tslug]}" == "symlink" ]] || continue
    local tdir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
    if is_tool_detected "$tslug" && ! in_array "$tdir" "${ACTIVE_MANAGED_DIRS[@]+"${ACTIVE_MANAGED_DIRS[@]}"}"; then
      printf '[INFO] detected (not linked): %s (%s)\n' "$tslug" "$tdir"
    fi
  done

  # Condition 7: Preservation of .git and third-party entries in Hub ([INFO], exit 0)
  if [[ "$hub_exists" -eq 1 ]]; then
    if [[ -e "$HUB_DIR/.git" || -L "$HUB_DIR/.git" ]]; then
      printf '[INFO] Hub Git repository preserved: %s/.git\n' "$HUB_DIR"
    fi
    local entry ename
    while IFS= read -r entry; do
      [[ -z "$entry" ]] && continue
      ename="$(basename -- "$entry")"
      if ! in_array "$ename" "${REPO_SKILLS[@]}" && ! in_array "$ename" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; then
        printf '[INFO] Third-party Hub entry preserved: %s/%s\n' "$HUB_DIR" "$ename"
      fi
    done < <(find "$HUB_DIR" -mindepth 1 -maxdepth 1 ! -name '.*' | LC_ALL=C sort)
  fi

  if [[ "$issues" -eq 0 ]]; then
    printf 'OK: status healthy.\n'
    return 0
  fi
  printf 'STATUS DEGRADED: %d issue(s) detected.\n' "$issues"
  return 1
}

cmd_uninstall() {
  local manifest_loaded=0
  local -a UNINSTALL_LINKS=()
  local -a UNINSTALL_HUB_SKILLS=()
  local -a UNINSTALL_CREATED_DIRS=()
  local -a UNINSTALL_CREATED_FILES=()

  if [[ -e "$MANIFEST_PATH" || -L "$MANIFEST_PATH" ]]; then
    if read_manifest "$MANIFEST_PATH"; then
      manifest_loaded=1
      [[ "${#PREV_TOOL_LINKS[@]}" -gt 0 ]] && UNINSTALL_LINKS=("${PREV_TOOL_LINKS[@]}")
      [[ "${#PREV_HUB_SKILLS[@]}" -gt 0 ]] && UNINSTALL_HUB_SKILLS=("${PREV_HUB_SKILLS[@]}")
      [[ "${#PREV_CREATED_DIRS[@]}" -gt 0 ]] && UNINSTALL_CREATED_DIRS=("${PREV_CREATED_DIRS[@]}")
      [[ "${#PREV_CREATED_FILES[@]}" -gt 0 ]] && UNINSTALL_CREATED_FILES=("${PREV_CREATED_FILES[@]}")
    else
      if [[ "$OPT_FORCE" -eq 0 ]]; then
        printf '[ERROR] Corrupt or invalid manifest at %s (re-run '\''uninstall --force'\'' to force cleanup).\n' "$MANIFEST_PATH" >&2
        exit 1
      fi
      printf '[WARN] Corrupt manifest at %s; proceeding with inferred cleanup (--force).\n' "$MANIFEST_PATH" >&2
      manifest_loaded=0
    fi
  fi

  # Best-effort inference when manifest is absent or corrupt+forced (G2: does not cover --custom-dir or created_*/.atl)
  if [[ "$manifest_loaded" -eq 0 ]]; then
    local tslug idir slug link_p
    local -A seen_uninstall_links=()
    for tslug in "${ALL_CATALOG_SLUGS[@]}"; do
      [[ "${TOOL_STRATEGY[$tslug]}" == "symlink" ]] || continue
      idir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
      [[ -d "$idir" ]] || continue
      for slug in "${REPO_SKILLS[@]}"; do
        link_p="$idir/$slug"
        if is_hub_skill_symlink "$link_p" "$slug" && [[ -z "${seen_uninstall_links[$link_p]:-}" ]]; then
          seen_uninstall_links["$link_p"]=1
          UNINSTALL_LINKS+=("$link_p")
        fi
      done
    done

    if [[ -d "$HUB_DIR" ]]; then
      local cand
      for slug in "${REPO_SKILLS[@]}"; do
        cand="$HUB_DIR/$slug"
        if [[ -L "$cand" ]]; then
          if { [[ -e "$cand" && "$(realpath -- "$cand")" == "$REPO_ROOT/skills/$slug" ]]; } || \
             { [[ ! -e "$cand" && "$(resolve_symlink_target "$cand")" == "$REPO_ROOT/skills/$slug" ]]; } || \
             [[ "$OPT_FORCE" -eq 1 ]]; then
            UNINSTALL_HUB_SKILLS+=("$slug")
          else
            printf '[WARN] Unmanaged Hub symlink %s without manifest; skipping (pass --force to remove)\n' "$cand" >&2
          fi
        elif [[ -d "$cand" && ! -L "$cand" ]]; then
          if diff -rq -- "$REPO_ROOT/skills/$slug" "$cand" >/dev/null 2>&1 || [[ "$OPT_FORCE" -eq 1 ]]; then
            UNINSTALL_HUB_SKILLS+=("$slug")
          else
            printf '[WARN] Diverged Hub directory %s without manifest; skipping (pass --force to remove)\n' "$cand" >&2
          fi
        elif [[ -e "$cand" ]]; then
          if [[ "$OPT_FORCE" -eq 1 ]]; then
            UNINSTALL_HUB_SKILLS+=("$slug")
          else
            printf '[WARN] Unmanaged entry %s without manifest; skipping (pass --force to remove)\n' "$cand" >&2
          fi
        fi
      done
    fi
  fi

  local -a orphan_temps=()
  if [[ -d "$HUB_DIR" ]]; then
    local stale
    while IFS= read -r stale; do
      [[ -z "$stale" ]] && continue
      orphan_temps+=("$stale")
    done < <(find "$HUB_DIR" -mindepth 1 -maxdepth 1 \( -name '.staging-*' -o -name '.skills-agents.json.tmp.*' \) | LC_ALL=C sort)
  fi

  if [[ "${#UNINSTALL_LINKS[@]}" -eq 0 && "${#UNINSTALL_HUB_SKILLS[@]}" -eq 0 && ! -e "$MANIFEST_PATH" && ! -L "$MANIFEST_PATH" && "${#orphan_temps[@]}" -eq 0 ]]; then
    printf '[INFO] Nothing to uninstall (already clean).\n'
    cleanup_zmem_alias
    cleanup_zpoller_alias
    return 0
  fi

  local stale
  for stale in "${orphan_temps[@]+"${orphan_temps[@]}"}"; do
    [[ -z "$stale" ]] && continue
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] REMOVE %s\n' "$stale"
    else
      rm -rf -- "$stale"
      printf '[REMOVE] %s\n' "$stale"
    fi
  done

  local link
  for link in "${UNINSTALL_LINKS[@]+"${UNINSTALL_LINKS[@]}"}"; do
    [[ -z "$link" ]] && continue
    if [[ -L "$link" ]]; then
      if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
        printf '[DRY-RUN] REMOVE %s\n' "$link"
      else
        rm -f -- "$link"
        printf '[REMOVE] %s\n' "$link"
      fi
    elif [[ -e "$link" ]]; then
      printf '[WARN] Skipping %s (replaced by non-symlink; preserving user data)\n' "$link" >&2
    fi
  done

  local slug hub_entry
  for slug in "${UNINSTALL_HUB_SKILLS[@]+"${UNINSTALL_HUB_SKILLS[@]}"}"; do
    [[ -z "$slug" ]] && continue
    [[ "$slug" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]] || continue
    hub_entry="$HUB_DIR/$slug"
    if [[ -e "$hub_entry" || -L "$hub_entry" ]]; then
      if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
        printf '[DRY-RUN] REMOVE %s\n' "$hub_entry"
      else
        rm -rf -- "$hub_entry"
        printf '[REMOVE] %s\n' "$hub_entry"
      fi
    fi
  done

  if [[ -e "$MANIFEST_PATH" || -L "$MANIFEST_PATH" ]]; then
    if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] REMOVE %s\n' "$MANIFEST_PATH"
    else
      rm -f -- "$MANIFEST_PATH"
      printf '[REMOVE] %s\n' "$MANIFEST_PATH"
    fi
  fi

  local cfile
  for cfile in "${UNINSTALL_CREATED_FILES[@]+"${UNINSTALL_CREATED_FILES[@]}"}"; do
    [[ -z "$cfile" ]] && continue
    if [[ -f "$cfile" || -L "$cfile" ]]; then
      if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
        printf '[DRY-RUN] REMOVE %s\n' "$cfile"
      else
        rm -f -- "$cfile"
        printf '[REMOVE] %s\n' "$cfile"
      fi
    fi
  done

  if [[ "$OPT_DRY_RUN" -eq 1 ]]; then
    cleanup_zmem_alias
    cleanup_zpoller_alias
    return 0
  fi

  local atl_was_created=0
  if in_array "$AGENTS_DIR/.atl" "${UNINSTALL_CREATED_DIRS[@]+"${UNINSTALL_CREATED_DIRS[@]}"}"; then
    atl_was_created=1
  fi

  if [[ "${#UNINSTALL_CREATED_DIRS[@]}" -gt 0 ]]; then
    local cdir
    while IFS= read -r cdir; do
      [[ -z "$cdir" ]] && continue
      [[ -d "$cdir" && ! -L "$cdir" ]] && rmdir -- "$cdir" 2>/dev/null || true
    done < <(printf '%s\n' "${UNINSTALL_CREATED_DIRS[@]}" | LC_ALL=C awk '{ print length($0) "\t" $0 }' | LC_ALL=C sort -rn | cut -f2-)
  fi

  if [[ "$manifest_loaded" -eq 0 ]]; then
    local -a inferred_dirs=()
    for link in "${UNINSTALL_LINKS[@]+"${UNINSTALL_LINKS[@]}"}"; do
      [[ -z "$link" ]] && continue
      local pdir
      pdir="$(dirname -- "$link")"
      while [[ -n "$pdir" && "$pdir" != "/" && "$pdir" != "$HOME_CANON" ]]; do
        inferred_dirs+=("$pdir")
        pdir="$(dirname -- "$pdir")"
      done
    done
    if [[ "${#inferred_dirs[@]}" -gt 0 ]]; then
      local rdir
      while IFS= read -r rdir; do
        [[ -z "$rdir" ]] && continue
        [[ -d "$rdir" && ! -L "$rdir" ]] && rmdir -- "$rdir" 2>/dev/null || true
      done < <(printf '%s\n' "${inferred_dirs[@]}" | LC_ALL=C sort -u | LC_ALL=C awk '{ print length($0) "\t" $0 }' | LC_ALL=C sort -rn | cut -f2-)
    fi
    [[ -d "$HUB_DIR" && ! -L "$HUB_DIR" ]] && rmdir -- "$HUB_DIR" 2>/dev/null || true
    [[ -d "$AGENTS_DIR" && ! -L "$AGENTS_DIR" ]] && rmdir -- "$AGENTS_DIR" 2>/dev/null || true
  fi

  if [[ "$atl_was_created" -eq 0 && -d "$AGENTS_DIR/.atl" && -d "$AGENTS_DIR" ]] && command -v gentle-ai >/dev/null 2>&1; then
    local gai_rc=0
    (cd "$AGENTS_DIR" && gentle-ai skill-registry refresh --force >/dev/null 2>&1) || gai_rc=$?
    if [[ "$gai_rc" -ne 0 ]]; then
      printf '[WARN] gentle-ai skill-registry refresh failed (non-fatal)\n' >&2
    fi
  fi

  cleanup_zmem_alias
  cleanup_zpoller_alias
}

read_tui_key() {
  local k="" s1="" s2=""
  if ! IFS= read -rsn1 k; then
    TUI_KEY="EOF"
    return 0
  fi
  if [[ "$k" == $'\x04' || "$k" == $'\x03' ]]; then
    TUI_KEY="EOF"
    return 0
  fi
  if [[ -z "$k" || "$k" == $'\r' || "$k" == $'\n' ]]; then
    TUI_KEY="ENTER"
    return 0
  fi
  if [[ "$k" == " " ]]; then
    TUI_KEY="SPACE"
    return 0
  fi
  if [[ "$k" == $'\033' ]]; then
    if IFS= read -rsn1 -t 0.05 s1; then
      if [[ "$s1" == "[" || "$s1" == "O" ]]; then
        if IFS= read -rsn1 -t 0.05 s2; then
          case "$s2" in
            A) TUI_KEY="UP"; return 0 ;;
            B) TUI_KEY="DOWN"; return 0 ;;
          esac
        fi
      fi
    fi
    TUI_KEY="ESC"
    return 0
  fi
  TUI_KEY="$k"
}

load_tui_previous_state() {
  TUI_MANIFEST_VALID=0
  TUI_MANIFEST_CORRUPT=0
  if [[ -e "$MANIFEST_PATH" || -L "$MANIFEST_PATH" ]]; then
    if read_manifest "$MANIFEST_PATH"; then
      TUI_MANIFEST_VALID=1
    else
      TUI_MANIFEST_CORRUPT=1
      infer_previous_state
    fi
  else
    infer_previous_state
  fi
  TUI_PRELOADED=1
}

detect_tui_collisions() {
  TUI_CONFLICTS=()
  if [[ "$TUI_MANIFEST_CORRUPT" -eq 1 ]]; then
    TUI_CONFLICTS+=("$MANIFEST_PATH (corrupt manifest)")
  fi

  local slug
  for slug in "${REPO_SKILLS[@]}"; do
    if [[ -e "$HUB_DIR/$slug" || -L "$HUB_DIR/$slug" ]] && ! in_array "$slug" "${PREV_HUB_SKILLS[@]+"${PREV_HUB_SKILLS[@]}"}"; then
      TUI_CONFLICTS+=("$HUB_DIR/$slug (unmanaged Hub entry)")
    fi
  done

  local -a chosen_symlink_dirs=()
  local -A seen_chosen=()
  local tslug tdir
  for tslug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
    if in_array "$tslug" "${OPT_TOOLS[@]+"${OPT_TOOLS[@]}"}"; then
      tdir="$HOME_CANON/${TOOL_REL_PATH[$tslug]}"
      if [[ -z "${seen_chosen[$tdir]:-}" ]]; then
        seen_chosen["$tdir"]=1
        chosen_symlink_dirs+=("$tdir")
      fi
    fi
  done
  local cdir
  for cdir in "${CUSTOM_DIRS[@]+"${CUSTOM_DIRS[@]}"}"; do
    [[ -z "$cdir" ]] && continue
    if [[ -z "${seen_chosen[$cdir]:-}" ]]; then
      seen_chosen["$cdir"]=1
      chosen_symlink_dirs+=("$cdir")
    fi
  done

  local lp
  for tdir in "${chosen_symlink_dirs[@]+"${chosen_symlink_dirs[@]}"}"; do
    [[ -z "$tdir" ]] && continue
    for slug in "${REPO_SKILLS[@]}"; do
      lp="$tdir/$slug"
      if [[ -e "$lp" || -L "$lp" ]] && ! is_hub_skill_symlink "$lp" "$slug"; then
        if ! in_array "$lp" "${PREV_TOOL_LINKS[@]+"${PREV_TOOL_LINKS[@]}"}" || [[ ! -L "$lp" ]]; then
          TUI_CONFLICTS+=("$lp (unmanaged target entry)")
        fi
      fi
    done
  done

  local hslug hdir cand cand_real
  for hslug in "${HUB_NATIVE_CATALOG_SLUGS[@]}"; do
    if is_tool_detected "$hslug"; then
      hdir="$HOME_CANON/${TOOL_REL_PATH[$hslug]}"
      [[ -d "$hdir" ]] || continue
      for slug in "${REPO_SKILLS[@]}"; do
        cand="$hdir/$slug"
        if [[ -L "$cand" ]]; then
          if [[ ! -e "$cand" ]]; then
            TUI_CONFLICTS+=("$cand (redundant hub-native symlink)")
          else
            cand_real="$(realpath -- "$cand")"
            if [[ "$cand_real" == "$HUB_DIR/$slug" || "$cand_real" == "$REPO_ROOT/skills/$slug" ]]; then
              TUI_CONFLICTS+=("$cand (redundant hub-native symlink)")
            fi
          fi
        fi
      done
    fi
  done
}

run_interactive_tui() {
  load_tui_previous_state

  local tui_dev_link="$OPT_DEV_LINK"
  if [[ "$OPT_DEV_LINK" -eq 0 && "$TUI_MANIFEST_VALID" -eq 1 && "$PREV_HUB_MODE" == "dev-link" ]]; then
    tui_dev_link=1
  fi
  local tui_dry_run=0
  local cursor_idx=0
  local tui_msg=""

  local -A tui_checked=()
  local slug
  for slug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
    tui_checked["$slug"]=0
  done

  if [[ "$TUI_MANIFEST_VALID" -eq 1 ]]; then
    local -A seen_preloaded_custom=()
    local cdir_init
    for cdir_init in "${CUSTOM_DIRS[@]+"${CUSTOM_DIRS[@]}"}"; do
      seen_preloaded_custom["$cdir_init"]=1
    done
    local plink pdir
    for plink in "${PREV_TOOL_LINKS[@]+"${PREV_TOOL_LINKS[@]}"}"; do
      [[ -z "$plink" ]] && continue
      pdir="$(dirname -- "$plink")"
      local matched=0
      for slug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
        if [[ "$pdir" == "$HOME_CANON/${TOOL_REL_PATH[$slug]}" ]]; then
          tui_checked["$slug"]=1
          matched=1
          break
        fi
      done
      if [[ "$matched" -eq 0 && -z "${seen_preloaded_custom[$pdir]:-}" ]]; then
        local valid_pdir=""
        if valid_pdir="$(validate_custom_dir_path "$pdir" 2>/dev/null)"; then
          seen_preloaded_custom["$valid_pdir"]=1
          CUSTOM_DIRS+=("$valid_pdir")
        fi
      fi
    done
  else
    for slug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
      if is_tool_detected "$slug"; then
        tui_checked["$slug"]=1
      fi
    done
  fi

  TUI_SAVED_STTY="$(stty -g 2>/dev/null || true)"
  TUI_ACTIVE=1
  stty -echo 2>/dev/null || true
  printf '\033[?25l'

  local rendered_lines=0
  while true; do
    if (( rendered_lines > 0 )); then
      printf '\033[%dA\r\033[J' "$rendered_lines"
    fi

    local mode_str="copy"
    [[ "$tui_dev_link" -eq 1 ]] && mode_str="dev-link"
    local dry_str="off"
    [[ "$tui_dry_run" -eq 1 ]] && dry_str="on"

    local -a out_lines=()
    out_lines+=("skills-agents Interactive Installer")
    out_lines+=("Package (${#REPO_SKILLS[@]} skills): ${REPO_SKILLS[*]}")
    out_lines+=("Hub: ~/.agents/skills  |  mode: $mode_str  |  dry-run: $dry_str")
    out_lines+=("")
    local hslug hstate
    for hslug in "${HUB_NATIVE_CATALOG_SLUGS[@]}"; do
      hstate="not detected"
      is_tool_detected "$hslug" && hstate="detected"
      out_lines+=("  ${TOOL_LABEL[$hslug]} ($hslug) [auto: hub-native] ($hstate)")
    done
    out_lines+=("")
    local i mark ptr det
    for ((i = 0; i < ${#SYMLINK_CATALOG_SLUGS[@]}; i++)); do
      slug="${SYMLINK_CATALOG_SLUGS[$i]}"
      mark="[ ]"
      [[ "${tui_checked[$slug]}" -eq 1 ]] && mark="[x]"
      ptr=" "
      (( i == cursor_idx )) && ptr=">"
      det="not detected"
      is_tool_detected "$slug" && det="detected"
      out_lines+=("$ptr $((i + 1)). $mark ${TOOL_LABEL[$slug]} ($slug) ($det)")
    done
    if [[ "${#CUSTOM_DIRS[@]}" -gt 0 ]]; then
      out_lines+=("")
      out_lines+=("Custom dirs: ${CUSTOM_DIRS[*]}")
    fi
    out_lines+=("")
    if [[ -n "$tui_msg" ]]; then
      out_lines+=("Status: $tui_msg")
    fi
    out_lines+=("[Up/Down/j/k] Move  [Space/1-7] Toggle  [a] All/None  [m] Mode  [d] Dry-run  [c] Custom dir  [Enter] Confirm  [q] Quit")

    local line
    for line in "${out_lines[@]}"; do
      printf '%s\n' "$line"
    done
    rendered_lines="${#out_lines[@]}"

    read_tui_key
    tui_msg=""
    case "$TUI_KEY" in
      UP|k)
        cursor_idx=$(( (cursor_idx + 6) % 7 ))
        ;;
      DOWN|j)
        cursor_idx=$(( (cursor_idx + 1) % 7 ))
        ;;
      SPACE)
        slug="${SYMLINK_CATALOG_SLUGS[$cursor_idx]}"
        if [[ "${tui_checked[$slug]}" -eq 1 ]]; then
          tui_checked["$slug"]=0
        else
          tui_checked["$slug"]=1
        fi
        ;;
      [1-7])
        local idx=$((TUI_KEY - 1))
        cursor_idx="$idx"
        slug="${SYMLINK_CATALOG_SLUGS[$idx]}"
        if [[ "${tui_checked[$slug]}" -eq 1 ]]; then
          tui_checked["$slug"]=0
        else
          tui_checked["$slug"]=1
        fi
        ;;
      a|A)
        local any_off=0
        for slug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
          if [[ "${tui_checked[$slug]}" -eq 0 ]]; then
            any_off=1
            break
          fi
        done
        local new_val=0
        [[ "$any_off" -eq 1 ]] && new_val=1
        for slug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
          tui_checked["$slug"]="$new_val"
        done
        ;;
      m|M)
        tui_dev_link=$(( 1 - tui_dev_link ))
        ;;
      d|D)
        tui_dry_run=$(( 1 - tui_dry_run ))
        ;;
      c|C)
        printf '\033[?25h'
        if [[ -n "$TUI_SAVED_STTY" ]]; then
          stty "$TUI_SAVED_STTY" 2>/dev/null || true
        else
          stty echo 2>/dev/null || true
        fi
        printf 'Custom dir path (blank to cancel): '
        local raw_c=""
        if ! IFS= read -r raw_c; then
          raw_c=""
        fi
        stty -echo 2>/dev/null || true
        printf '\033[?25l'
        rendered_lines=$((rendered_lines + 1))
        if [[ -n "$raw_c" ]]; then
          local canon_c=""
          if canon_c="$(validate_custom_dir_path "$raw_c" 2>&1)"; then
            if ! in_array "$canon_c" "${CUSTOM_DIRS[@]+"${CUSTOM_DIRS[@]}"}"; then
              CUSTOM_DIRS+=("$canon_c")
            fi
            tui_msg="Added custom dir: $canon_c"
          else
            tui_msg="$canon_c"
          fi
        fi
        ;;
      q|Q|ESC|EOF)
        cleanup_ephemeral
        printf '\n[INFO] Installation cancelled.\n'
        exit 130
        ;;
      ENTER)
        break
        ;;
    esac
  done

  OPT_DEV_LINK="$tui_dev_link"
  OPT_DRY_RUN="$tui_dry_run"
  OPT_TOOLS=()
  for slug in "${SYMLINK_CATALOG_SLUGS[@]}"; do
    if [[ "${tui_checked[$slug]}" -eq 1 ]]; then
      OPT_TOOLS+=("$slug")
    fi
  done
  for hslug in "${HUB_NATIVE_CATALOG_SLUGS[@]}"; do
    if is_tool_detected "$hslug"; then
      OPT_TOOLS+=("$hslug")
    fi
  done

  if [[ "$OPT_DRY_RUN" -eq 0 && "$OPT_FORCE" -eq 0 ]]; then
    declare -a TUI_CONFLICTS=()
    detect_tui_collisions
    if [[ "${#TUI_CONFLICTS[@]}" -gt 0 ]]; then
      printf '\nCollisions detected:\n'
      local cf
      for cf in "${TUI_CONFLICTS[@]}"; do
        printf '  - %s\n' "$cf"
      done
      # Note (A6): if manifest is corrupt and user picks [s], cmd_install aborts with exit 1.
      printf '[s] Skip collisions (default)  [r] Replace & adopt (no .bak)  [q] Cancel: '
      while true; do
        read_tui_key
        case "$TUI_KEY" in
          ENTER|s|S)
            printf '\n'
            break
            ;;
          r|R)
            OPT_FORCE=1
            printf '\n'
            break
            ;;
          q|Q|ESC|EOF)
            cleanup_ephemeral
            printf '\n[INFO] Installation cancelled.\n'
            exit 130
            ;;
        esac
      done
    fi
  fi

  cleanup_ephemeral
}

main() {
  parse_help_first "$@"
  parse_cli_args "$@"
  validate_environment_and_paths

  case "$CMD" in
    install)
      if [[ "$OPT_TUI" -eq 1 ]]; then
        run_interactive_tui
      fi
      cmd_install
      if [[ "$OPT_TUI" -eq 1 && "$OPT_DRY_RUN" -eq 0 && "$OPT_YES" -eq 0 && "$WITH_MEMORY" -eq 0 ]]; then
        run_optional_memory_prompt
      fi
      if [[ "$OPT_TUI" -eq 1 && "$OPT_DRY_RUN" -eq 0 && "$OPT_YES" -eq 0 && "$WITH_REMOTE" -eq 0 ]]; then
        run_optional_remote_prompt
      fi
      ;;
    status|doctor)
      cmd_status
      ;;
    uninstall)
      cmd_uninstall
      ;;
  esac
}

main "$@"
