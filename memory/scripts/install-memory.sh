#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
MEMORY_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"

usage() {
  cat <<'EOF'
Usage: memory/scripts/install-memory.sh [options]

Builds the static skills-memory binary (CGO_ENABLED=0) and installs it OUTSIDE
$PATH by design (engineer isolation):

  ${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory

Options:
  --bin-dir <dir>        Override the install directory.
  --dry-run              Validate tooling and print the target without building.
  --install-alias        Add/update the interactive `zmem` block in your shell rc.
  --uninstall-alias      Remove the `zmem` block only (no Go/build required).
  --shell-rc <path>      Explicit shell rc file (default detected from $SHELL).
  -h, --help             Show this help message and exit 0.

Alias (bash/zsh):
  zmem() { '<abs-bin-path>' "$@"; }   # function, safe for paths with spaces
Alias (fish):
  function zmem; '<abs-bin-path>' $argv; end
EOF
}

BIN_DIR="${BIN_DIR:-}"
SHELL_RC="${SHELL_RC:-}"
DRY_RUN=0
INSTALL_ALIAS=0
UNINSTALL_ALIAS=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help)
      usage
      exit 0
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    --install-alias)
      INSTALL_ALIAS=1
      shift
      ;;
    --uninstall-alias)
      UNINSTALL_ALIAS=1
      shift
      ;;
    --bin-dir)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        printf 'error: --bin-dir requires a value\n' >&2
        exit 2
      fi
      BIN_DIR="$2"
      shift 2
      ;;
    --bin-dir=*)
      BIN_DIR="${1#--bin-dir=}"
      if [[ -z "$BIN_DIR" ]]; then
        printf 'error: --bin-dir requires a value\n' >&2
        exit 2
      fi
      shift
      ;;
    --shell-rc)
      if [[ $# -lt 2 || -z "${2:-}" ]]; then
        printf 'error: --shell-rc requires a value\n' >&2
        exit 2
      fi
      SHELL_RC="$2"
      shift 2
      ;;
    --shell-rc=*)
      SHELL_RC="${1#--shell-rc=}"
      if [[ -z "$SHELL_RC" ]]; then
        printf 'error: --shell-rc requires a value\n' >&2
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

if [[ "$INSTALL_ALIAS" -eq 1 && "$UNINSTALL_ALIAS" -eq 1 ]]; then
  printf 'error: --install-alias and --uninstall-alias are mutually exclusive\n' >&2
  exit 2
fi

if [[ -z "$BIN_DIR" ]]; then
  BIN_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin"
fi
# Alias paths must be absolute and shell-safe regardless of the caller's cwd.
case "$BIN_DIR" in
  /*) ;;
  *) BIN_DIR="$PWD/$BIN_DIR" ;;
esac

# --- Version helpers ---------------------------------------------------------

normalize_version() {
  local v="$1"
  if [[ "$v" =~ ^([0-9]+)\.([0-9]+)$ ]]; then
    printf '%s.%s.0\n' "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}"
    return 0
  fi
  printf '%s\n' "$v"
}

version_ge() {
  local a="$1" b="$2"
  local a1 a2 a3 b1 b2 b3
  IFS=. read -r a1 a2 a3 <<< "$a"
  IFS=. read -r b1 b2 b3 <<< "$b"
  a3="${a3:-0}"
  b3="${b3:-0}"
  if (( 10#$a1 > 10#$b1 )); then return 0; fi
  if (( 10#$a1 < 10#$b1 )); then return 1; fi
  if (( 10#$a2 > 10#$b2 )); then return 0; fi
  if (( 10#$a2 < 10#$b2 )); then return 1; fi
  if (( 10#$a3 >= 10#$b3 )); then return 0; fi
  return 1
}

min_go_version() {
  local v=""
  if [[ -f "$MEMORY_DIR/go.mod" ]]; then
    v="$(sed -nE 's/^go[[:space:]]+([0-9]+\.[0-9]+(\.[0-9]+)?).*/\1/p' "$MEMORY_DIR/go.mod" | head -n 1)"
  fi
  if [[ -z "$v" ]]; then
    v="1.24.0"
  fi
  normalize_version "$v"
}

suggest_installer() {
  if command -v dnf >/dev/null 2>&1; then
    printf 'sudo dnf install golang\n'
  elif command -v apt-get >/dev/null 2>&1; then
    printf 'sudo apt-get install golang-go\n'
  elif command -v pacman >/dev/null 2>&1; then
    printf 'sudo pacman -S go\n'
  elif command -v zypper >/dev/null 2>&1; then
    printf 'sudo zypper install go\n'
  elif command -v apk >/dev/null 2>&1; then
    printf 'sudo apk add go\n'
  elif command -v yum >/dev/null 2>&1; then
    printf 'sudo yum install golang\n'
  elif command -v brew >/dev/null 2>&1; then
    printf 'brew install go\n'
  else
    printf 'https://go.dev/dl/\n'
  fi
}

# --- Go / permission pre-checks (RN-1; skipped only for --uninstall-alias) ---

need_go() {
  local minimum
  minimum="$(min_go_version)"
  if ! command -v go >/dev/null 2>&1; then
    printf 'error: go is not installed or not in PATH\n' >&2
    printf 'suggestion: %s\n' "$(suggest_installer)" >&2
    printf 'warning: skills-memory requires go >= %s; if your distro package is older, use https://go.dev/dl/\n' "$minimum" >&2
    exit 1
  fi

  local raw version major minor patch suffix suffix_lc
  raw="$(go version 2>/dev/null || true)"
  version="$(printf '%s\n' "$raw" | awk '{print $3}')"
  version="${version#go}"
  if [[ "$version" =~ ^([0-9]+)\.([0-9]+)(\.([0-9]+))?(.*)$ ]]; then
    major="${BASH_REMATCH[1]}"
    minor="${BASH_REMATCH[2]}"
    patch="${BASH_REMATCH[4]:-0}"
    suffix="${BASH_REMATCH[5]}"
  else
    printf 'error: could not parse go version from %q; skills-memory requires go >= %s\n' "$raw" "$minimum" >&2
    printf 'download: https://go.dev/dl/\n' >&2
    exit 1
  fi
  suffix_lc="$(printf '%s' "$suffix" | tr '[:upper:]' '[:lower:]')"
  case "$suffix_lc" in
    *rc*|*beta*|*alpha*)
      printf 'error: pre-release go version %q is not supported; use a stable go >= %s\n' "$version" "$minimum" >&2
      printf 'download: https://go.dev/dl/\n' >&2
      exit 1
      ;;
  esac
  version="$major.$minor.$patch"
  if ! version_ge "$version" "$minimum"; then
    printf 'error: go %s is older than the required %s\n' "$version" "$minimum" >&2
    printf 'download: https://go.dev/dl/\n' >&2
    exit 1
  fi
}

check_permissions() {
  local ancestor="$BIN_DIR" parent
  while [[ ! -e "$ancestor" ]]; do
    parent="$(dirname "$ancestor")"
    if [[ "$parent" == "$ancestor" ]]; then
      break
    fi
    ancestor="$parent"
  done
  if [[ ! -w "$ancestor" ]]; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
      printf '[DRY-RUN] warning: install ancestor %s is not writable; a real run would fail\n' "$ancestor" >&2
      return 0
    fi
    printf 'error: install directory is not writable: %s\n' "$ancestor" >&2
    exit 1
  fi
}

# --- zmem alias (O4, M2, I1) -------------------------------------------------

shell_base() {
  basename -- "${SHELL:-}"
}

detect_rc() {
  if [[ -n "$SHELL_RC" ]]; then
    printf '%s\n' "$SHELL_RC"
    return 0
  fi
  case "$(shell_base)" in
    zsh)
      printf '%s/.zshrc\n' "${ZDOTDIR:-${HOME:-}}"
      ;;
    bash)
      printf '%s/.bashrc\n' "${HOME:-}"
      ;;
    fish)
      printf '%s/fish/config.fish\n' "${XDG_CONFIG_HOME:-${HOME:-}/.config}"
      ;;
    *)
      return 1
      ;;
  esac
}

shell_kind() {
  local rc="$1" base
  base="$(shell_base)"
  if [[ -n "$rc" ]]; then
    if [[ "$(basename -- "$rc")" == "config.fish" || "$base" == "fish" ]]; then
      printf 'fish\n'
    else
      printf 'posix\n'
    fi
    return 0
  fi
  case "$base" in
    fish) printf 'fish\n' ;;
    *) printf 'posix\n' ;;
  esac
}

# Escape a path for single-quoted shell literals (' -> '\'').
quote_single() {
  printf '%s' "${1//\'/\'\\\'\'}"
}

render_block() {
  local kind="$1" bin_path="$2" escaped
  escaped="$(quote_single "$bin_path")"
  printf '# >>> skills-agents zmem >>>\n'
  if [[ "$kind" == "fish" ]]; then
    printf "function zmem; '%s' \$argv; end\n" "$escaped"
  else
    printf "zmem() { '%s' \"\$@\"; }\n" "$escaped"
  fi
  printf '# <<< skills-agents zmem <<<\n'
}

strip_block() {
  local rc="$1"
  awk '
    $0 == "# >>> skills-agents zmem >>>" { skip = 1; next }
    $0 == "# <<< skills-agents zmem <<<" { skip = 0; next }
    skip != 1 { print }
  ' "$rc"
}

install_alias() {
  local rc kind bin_path dir tmp
  bin_path="$BIN_DIR/skills-memory"

  if ! rc="$(detect_rc)"; then
    printf 'warning: unsupported shell %q; add this block to your shell rc manually:\n' "${SHELL:-}" >&2
    render_block "posix" "$bin_path"
    return 0
  fi
  kind="$(shell_kind "$rc")"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] would write the zmem block to %s:\n' "$rc"
    render_block "$kind" "$bin_path"
    return 0
  fi

  dir="$(dirname -- "$rc")"
  mkdir -p "$dir"
  tmp="$(mktemp "${rc}.zmem.XXXXXX")"
  {
    if [[ -f "$rc" ]]; then
      strip_block "$rc"
    fi
    render_block "$kind" "$bin_path"
  } > "$tmp"
  mv -f -- "$tmp" "$rc"
  printf 'Installed zmem alias in %s\n' "$rc"
}

uninstall_alias() {
  local rc tmp
  if ! rc="$(detect_rc)"; then
    printf 'warning: unsupported shell %q; no zmem block to remove\n' "${SHELL:-}" >&2
    return 0
  fi
  if [[ ! -f "$rc" ]]; then
    printf 'No zmem block to remove (%s does not exist)\n' "$rc"
    return 0
  fi
  if ! grep -Fq '# >>> skills-agents zmem >>>' "$rc" 2>/dev/null; then
    printf 'No zmem block in %s\n' "$rc"
    return 0
  fi
  if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '[DRY-RUN] would remove the zmem block from %s\n' "$rc"
    return 0
  fi
  tmp="$(mktemp "${rc}.zmem.XXXXXX")"
  strip_block "$rc" > "$tmp"
  mv -f -- "$tmp" "$rc"
  printf 'Removed zmem block from %s\n' "$rc"
}

# --- Main flow ---------------------------------------------------------------

if [[ "$UNINSTALL_ALIAS" -eq 1 ]]; then
  uninstall_alias
  exit 0
fi

need_go
check_permissions

printf 'Install directory: %s\n' "$BIN_DIR"
printf 'Binary: %s/skills-memory\n' "$BIN_DIR"
printf 'Note: installed OUTSIDE $PATH by design (engineer isolation, C1).\n'

if [[ "$DRY_RUN" -eq 1 ]]; then
  printf '[DRY-RUN] cd %s && CGO_ENABLED=0 go build -o %s/skills-memory ./cmd/skills-memory\n' "$MEMORY_DIR" "$BIN_DIR"
  if [[ "$INSTALL_ALIAS" -eq 1 ]]; then
    install_alias
  fi
  exit 0
fi

mkdir -p "$BIN_DIR"
tmp_bin="$(mktemp "${BIN_DIR}/.skills-memory.XXXXXX")"
cleanup() {
  rm -f -- "$tmp_bin"
}
trap cleanup EXIT

( cd "$MEMORY_DIR" && CGO_ENABLED=0 go build -o "$tmp_bin" ./cmd/skills-memory )
chmod 0755 "$tmp_bin"
mv -f -- "$tmp_bin" "${BIN_DIR}/skills-memory"
trap - EXIT

if [[ "$INSTALL_ALIAS" -eq 1 ]]; then
  install_alias
fi

printf 'Installed: %s/skills-memory\n' "$BIN_DIR"
printf 'Templates:\n  %s/examples/opencode-mcp.json\n  %s/examples/antigravity-mcp.json\n' "$MEMORY_DIR" "$MEMORY_DIR"
