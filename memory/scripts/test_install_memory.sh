#!/usr/bin/env bash
# Sociable tests for the opt-in memory installer and MCP templates.
# Requires jq (JSON validation) and go (the installer builds the binary).
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../.." && pwd)"
MEMORY_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"
INSTALLER="$SCRIPT_DIR/install-memory.sh"

TMP="$(mktemp -d)"
cleanup() { rm -rf -- "$TMP"; }
trap cleanup EXIT

FAIL=0
TESTS=0
RC=0
OUT=""
ERR=""

run() {
  RC=0
  OUT=""
  ERR=""
  set +e
  "$@" >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

assert_rc() {
  local name="$1" expected="$2" actual="$3"
  TESTS=$((TESTS + 1))
  if [[ "$actual" -ne "$expected" ]]; then
    printf 'FAIL [%s]: rc=%s want=%s\n' "$name" "$actual" "$expected" >&2
    FAIL=$((FAIL + 1))
  fi
}

assert_contains() {
  local name="$1" haystack="$2" needle="$3"
  TESTS=$((TESTS + 1))
  if [[ "$haystack" != *"$needle"* ]]; then
    printf 'FAIL [%s]: missing %q\n' "$name" "$needle" >&2
    FAIL=$((FAIL + 1))
  fi
}

assert_path() {
  local name="$1" path="$2"
  TESTS=$((TESTS + 1))
  if [[ ! -x "$path" ]]; then
    printf 'FAIL [%s]: expected executable %s\n' "$name" "$path" >&2
    FAIL=$((FAIL + 1))
  fi
}

assert_absent() {
  local name="$1" path="$2"
  TESTS=$((TESTS + 1))
  if [[ -e "$path" ]]; then
    printf 'FAIL [%s]: expected absent %s\n' "$name" "$path" >&2
    FAIL=$((FAIL + 1))
  fi
}

if ! command -v jq >/dev/null 2>&1; then
  printf 'error: jq is required for template validation; install jq and retry\n' >&2
  exit 1
fi
TESTS=$((TESTS + 1))

# GIVEN the installer
# WHEN --help runs
# THEN it exits 0 and prints usage plus the out-of-$PATH note
# WHY the install location is a documented isolation guarantee (C1)
run "$INSTALLER" --help
assert_rc "help rc" 0 "$RC"
assert_contains "help usage" "$OUT" "Usage:"
assert_contains "help outside path" "$OUT" "OUTSIDE"

# GIVEN the installer
# WHEN an unknown flag or a --bin-dir without a value is passed
# THEN both exit 2
# WHY invalid CLI usage must fail closed
run "$INSTALLER" --bogus
assert_rc "unknown flag rc" 2 "$RC"
run "$INSTALLER" --bin-dir
assert_rc "missing bin-dir rc" 2 "$RC"

# GIVEN a temporary XDG_DATA_HOME
# WHEN --dry-run runs
# THEN it exits 0 and creates neither the directory nor the binary
# WHY dry-run must not mutate the filesystem
xdg_dry="$TMP/xdg-dry"
run env XDG_DATA_HOME="$xdg_dry" "$INSTALLER" --dry-run
assert_rc "dry-run rc" 0 "$RC"
assert_contains "dry-run note" "$OUT" "OUTSIDE"
assert_absent "dry-run no dir" "$xdg_dry/skills-agents-memory"

# GIVEN a temporary XDG_DATA_HOME and the repo root as cwd
# WHEN the installer runs for real
# THEN it creates a 0755 binary outside $PATH that serves the architect catalog
# WHY this is the opt-in install guarantee (C1/M2)
xdg_real="$TMP/xdg-real"
set +e
( cd "$REPO_ROOT" && env XDG_DATA_HOME="$xdg_real" "$INSTALLER" ) >"$TMP/out" 2>"$TMP/err"
RC=$?
set -e
OUT="$(<"$TMP/out")"
ERR="$(<"$TMP/err")"
assert_rc "install rc" 0 "$RC"
installed="$xdg_real/skills-agents-memory/bin/skills-memory"
assert_path "installed binary" "$installed"
TESTS=$((TESTS + 1))
mode="$(stat -c '%a' "$installed" 2>/dev/null || printf '?')"
if [[ "$mode" != "755" ]]; then
  printf 'FAIL [installed mode]: mode=%s want=755\n' "$mode" >&2
  FAIL=$((FAIL + 1))
fi

# GIVEN the installed binary
# WHEN mcp is asked for the forbidden engineer role
# THEN it exits 2
# WHY the transport must reject non-user roles (C5)
set +e
"$installed" mcp --role engineer --db "$TMP/engineer.db" </dev/null >/dev/null 2>&1
RC=$?
set -e
assert_rc "engineer mcp rc" 2 "$RC"

# GIVEN the installed binary and a temp DB
# WHEN an architect MCP session runs initialize then tools/list
# THEN exactly 8 tools are returned
# WHY the role-filtered catalog must be served by the installed artifact (M3)
session_out="$(printf '%s\n%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
  | "$installed" mcp --role architect --db "$TMP/session.db")"
tools_count="$(printf '%s' "$session_out" | jq -s '.[1].result.tools | length')"
TESTS=$((TESTS + 1))
if [[ "$tools_count" != "8" ]]; then
  printf 'FAIL [architect tools]: count=%s want=8\n' "$tools_count" >&2
  FAIL=$((FAIL + 1))
fi

# GIVEN an absolute --bin-dir and cwd=/tmp
# WHEN the installer runs twice
# THEN it works outside the repo root and replaces the binary cleanly
# WHY installation must be cwd-independent and idempotent
bin2="$TMP/bin2"
set +e
( cd /tmp && "$INSTALLER" --bin-dir "$bin2" ) >"$TMP/out" 2>"$TMP/err"
RC=$?
set -e
OUT="$(<"$TMP/out")"
ERR="$(<"$TMP/err")"
assert_rc "tmp install rc" 0 "$RC"
assert_path "tmp installed binary" "$bin2/skills-memory"
set +e
( cd /tmp && "$INSTALLER" --bin-dir "$bin2" ) >"$TMP/out" 2>"$TMP/err"
RC=$?
set -e
assert_rc "tmp reinstall rc" 0 "$RC"
assert_path "tmp reinstalled binary" "$bin2/skills-memory"

# GIVEN both MCP templates
# WHEN validated with jq and grep
# THEN they are valid, declare architect/reviewer, and contain no engineer/human/private paths
# WHY the templates must be safe to copy into agent configs
opencode="$MEMORY_DIR/examples/opencode-mcp.json"
antigravity="$MEMORY_DIR/examples/antigravity-mcp.json"

for tpl in "$opencode" "$antigravity"; do
  if ! jq -e . "$tpl" >/dev/null 2>&1; then
    printf 'FAIL [template json]: invalid JSON %s\n' "$tpl" >&2
    FAIL=$((FAIL + 1))
  fi
  TESTS=$((TESTS + 1))
  for forbidden in engineer human '/home/'; do
    TESTS=$((TESTS + 1))
    if grep -Fq -- "$forbidden" "$tpl"; then
      printf 'FAIL [template forbidden]: %s contains %q\n' "$tpl" "$forbidden" >&2
      FAIL=$((FAIL + 1))
    fi
  done
done

# GIVEN the opencode V1 template
# WHEN inspected
# THEN both roles are present in the mcp object with --role commands
TESTS=$((TESTS + 1))
if ! jq -e '.mcp["skills-memory-architect"].command | index("architect")' "$opencode" >/dev/null; then
  printf 'FAIL [opencode architect]: missing architect command\n' >&2
  FAIL=$((FAIL + 1))
fi
TESTS=$((TESTS + 1))
if ! jq -e '.mcp["skills-memory-reviewer"].command | index("reviewer")' "$opencode" >/dev/null; then
  printf 'FAIL [opencode reviewer]: missing reviewer command\n' >&2
  FAIL=$((FAIL + 1))
fi
TESTS=$((TESTS + 1))
if ! jq -e '.mcp["skills-memory-architect"].type == "local"' "$opencode" >/dev/null; then
  printf 'FAIL [opencode type]: expected local type\n' >&2
  FAIL=$((FAIL + 1))
fi

# GIVEN the Antigravity template
# WHEN inspected
# THEN both roles are present under mcpServers with --role args
TESTS=$((TESTS + 1))
if ! jq -e '.mcpServers["skills-memory-architect"].args | index("architect")' "$antigravity" >/dev/null; then
  printf 'FAIL [antigravity architect]: missing architect args\n' >&2
  FAIL=$((FAIL + 1))
fi
TESTS=$((TESTS + 1))
if ! jq -e '.mcpServers["skills-memory-reviewer"].args | index("reviewer")' "$antigravity" >/dev/null; then
  printf 'FAIL [antigravity reviewer]: missing reviewer args\n' >&2
  FAIL=$((FAIL + 1))
fi

if [[ "$FAIL" -eq 0 ]]; then
  printf 'OK: all %d installer/template test(s) passed.\n' "$TESTS"
  exit 0
fi
printf 'FAILED: %d of %d installer/template test(s) failed.\n' "$FAIL" "$TESTS" >&2
exit 1
