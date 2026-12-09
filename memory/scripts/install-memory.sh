#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
MEMORY_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"

usage() {
  cat <<'EOF'
Usage: memory/scripts/install-memory.sh [--bin-dir <dir>] [--dry-run] [--help]

Builds the static skills-memory binary (CGO_ENABLED=0) and installs it OUTSIDE
$PATH by design (engineer isolation):

  ${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory

Options:
  --bin-dir <dir>   Override the install directory.
  --dry-run         Validate tooling and print the target without building.
  -h, --help        Show this help message and exit 0.
EOF
}

BIN_DIR="${BIN_DIR:-}"
DRY_RUN=0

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
    *)
      printf 'error: unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

if [[ -z "$BIN_DIR" ]]; then
  BIN_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin"
fi

if ! command -v go >/dev/null 2>&1; then
  printf 'error: go is not installed or not in PATH\n' >&2
  exit 1
fi

printf 'Install directory: %s\n' "$BIN_DIR"
printf 'Binary: %s/skills-memory\n' "$BIN_DIR"
printf 'Note: installed OUTSIDE $PATH by design (engineer isolation, C1).\n'

if [[ "$DRY_RUN" -eq 1 ]]; then
  printf '[DRY-RUN] cd %s && CGO_ENABLED=0 go build -o %s/skills-memory ./cmd/skills-memory\n' "$MEMORY_DIR" "$BIN_DIR"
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

printf 'Installed: %s/skills-memory\n' "$BIN_DIR"
printf 'Templates:\n  %s/examples/opencode-mcp.json\n  %s/examples/antigravity-mcp.json\n' "$MEMORY_DIR" "$MEMORY_DIR"
