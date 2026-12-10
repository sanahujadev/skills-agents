#!/usr/bin/env bash
# Sociable tests for the opt-in memory installer and MCP templates.
# Requires jq (JSON validation) and go (the installer builds the binary).
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../.." && pwd)"
MEMORY_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"
INSTALLER="$SCRIPT_DIR/install-memory.sh"

TMP="$(mktemp -d)"
cleanup() { chmod -R u+w -- "$TMP" 2>/dev/null || true; rm -rf -- "$TMP"; }
trap cleanup EXIT

# Keep Go's caches outside the fake $HOME used by alias tests.
GOMODCACHE_VAL="$(go env GOMODCACHE 2>/dev/null || true)"
GOPATH_VAL="$(go env GOPATH 2>/dev/null || true)"
GOCACHE_VAL="$(go env GOCACHE 2>/dev/null || true)"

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

assert_not_contains() {
  local name="$1" haystack="$2" needle="$3"
  TESTS=$((TESTS + 1))
  if [[ "$haystack" == *"$needle"* ]]; then
    printf 'FAIL [%s]: unexpected %q\n' "$name" "$needle" >&2
    FAIL=$((FAIL + 1))
  fi
}

assert_eq() {
  local name="$1" expected="$2" actual="$3"
  TESTS=$((TESTS + 1))
  if [[ "$expected" != "$actual" ]]; then
    printf 'FAIL [%s]: got %q want %q\n' "$name" "$actual" "$expected" >&2
    FAIL=$((FAIL + 1))
  fi
}

count_markers() {
  local file="$1" count=0
  if [[ -f "$file" ]]; then
    count="$(grep -c -F '# >>> skills-agents zmem >>>' "$file" 2>/dev/null || true)"
    [[ -n "$count" ]] || count=0
  fi
  printf '%s\n' "$count"
}

make_mock_bin() {
  local dir="$1" util src
  mkdir -p "$dir"
  for util in bash dirname basename sed awk grep mktemp mv rm mkdir chmod cat head tr; do
    src="$(command -v "$util" 2>/dev/null || true)"
    if [[ -n "$src" ]]; then
      ln -sf "$src" "$dir/$util"
    fi
  done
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

# ==========================================================================
# PDR-016 MS1: Go DX (RN-1) + zmem alias (O4/M2/I1)
# ==========================================================================

run "$INSTALLER" --help
assert_contains "help install-alias" "$OUT" "--install-alias"
assert_contains "help uninstall-alias" "$OUT" "--uninstall-alias"
assert_contains "help shell-rc" "$OUT" "--shell-rc"

# GIVEN an isolated PATH with a simulated dnf and no go
# WHEN the installer pre-checks Go
# THEN it preserves the contract error, suggests dnf and warns go >= 1.24.0 without running dnf
# WHY RN-1 must guide installation without executing sudo or installing anything
mock_dnf="$TMP/mock-dnf"
make_mock_bin "$mock_dnf"
cat > "$mock_dnf/dnf" <<EOF
#!/usr/bin/env bash
touch "$TMP/dnf-ran"
exit 0
EOF
chmod +x "$mock_dnf/dnf"
run env PATH="$mock_dnf" "$INSTALLER" --dry-run --bin-dir "$TMP/nogo-bin-dnf"
assert_rc "no-go dnf rc" 1 "$RC"
assert_contains "no-go dnf error" "$ERR" "error: go is not installed or not in PATH"
assert_contains "no-go dnf suggestion" "$ERR" "sudo dnf install golang"
assert_contains "no-go dnf min version" "$ERR" "1.24.0"
assert_absent "no-go dnf did not run" "$TMP/dnf-ran"

# GIVEN an isolated PATH with neither go nor package managers
# WHEN the installer pre-checks Go
# THEN it points to the official download page and requires go >= 1.24.0
# WHY there must always be an actionable fallback
mock_common="$TMP/mock-common"
make_mock_bin "$mock_common"
run env PATH="$mock_common" "$INSTALLER" --dry-run --bin-dir "$TMP/nogo-bin"
assert_rc "no-go fallback rc" 1 "$RC"
assert_contains "no-go fallback error" "$ERR" "error: go is not installed or not in PATH"
assert_contains "no-go fallback link" "$ERR" "https://go.dev/dl/"
assert_contains "no-go fallback min version" "$ERR" "1.24.0"

# GIVEN a stub go younger than the required version
# WHEN the installer validates the toolchain
# THEN it reports the detected version and points to the official download page
# WHY go >= 1.24.0 is mandatory (memory/go.mod)
mock_old="$TMP/mock-old-go"
make_mock_bin "$mock_old"
cat > "$mock_old/go" <<'EOF'
#!/usr/bin/env bash
printf 'go version go1.22.5 linux/amd64\n'
EOF
chmod +x "$mock_old/go"
run env PATH="$mock_old" "$INSTALLER" --dry-run --bin-dir "$TMP/old-bin"
assert_rc "old go rc" 1 "$RC"
assert_contains "old go detected" "$ERR" "1.22.5"
assert_contains "old go minimum" "$ERR" "1.24.0"
assert_contains "old go link" "$ERR" "https://go.dev/dl/"

# GIVEN a pre-release go version
# WHEN the installer parses it
# THEN it fails closed with a clear download hint
# WHY pre-releases are not supported (M3)
mock_pre="$TMP/mock-pre-go"
make_mock_bin "$mock_pre"
cat > "$mock_pre/go" <<'EOF'
#!/usr/bin/env bash
printf 'go version go1.24rc1 linux/amd64\n'
EOF
chmod +x "$mock_pre/go"
run env PATH="$mock_pre" "$INSTALLER" --dry-run --bin-dir "$TMP/pre-bin"
assert_rc "pre-release go rc" 1 "$RC"
assert_contains "pre-release go link" "$ERR" "https://go.dev/dl/"

# GIVEN a non-writable install directory
# WHEN the installer runs for real
# THEN it fails clearly before creating or building anything
# WHY permission errors must be explicit and fail fast (M5)
ro_dir="$TMP/ro-bin"
mkdir -p "$ro_dir"
chmod 0555 "$ro_dir"
run "$INSTALLER" --bin-dir "$ro_dir"
assert_rc "readonly bin rc" 1 "$RC"
assert_contains "readonly bin error" "$ERR" "not writable"
assert_absent "readonly bin no binary" "$ro_dir/skills-memory"
chmod 0755 "$ro_dir"

# GIVEN bash as $SHELL and a bin-dir containing spaces
# WHEN --install-alias runs twice
# THEN exactly one spaces-safe function block is written and prior rc content is preserved
# WHY a plain alias would word-split the path; a function must quote it (I1)
alias_home="$TMP/alias-home"
mkdir -p "$alias_home"
bash_rc="$alias_home/.bashrc"
printf 'keep-line\n' > "$bash_rc"
spaced_bin="$TMP/my dir"
run env HOME="$alias_home" SHELL=/bin/bash GOMODCACHE="$GOMODCACHE_VAL" GOPATH="$GOPATH_VAL" GOCACHE="$GOCACHE_VAL" "$INSTALLER" --bin-dir "$spaced_bin" --install-alias
assert_rc "bash alias install rc" 0 "$RC"
assert_path "bash alias binary" "$spaced_bin/skills-memory"
bash_content="$(cat "$bash_rc")"
assert_contains "bash alias keeps content" "$bash_content" "keep-line"
assert_contains "bash alias function" "$bash_content" "zmem() { '$spaced_bin/skills-memory' \"\$@\"; }"
assert_eq "bash alias one block" 1 "$(count_markers "$bash_rc")"
run env HOME="$alias_home" SHELL=/bin/bash GOMODCACHE="$GOMODCACHE_VAL" GOPATH="$GOPATH_VAL" GOCACHE="$GOCACHE_VAL" "$INSTALLER" --bin-dir "$spaced_bin" --install-alias
assert_rc "bash alias reinstall rc" 0 "$RC"
assert_eq "bash alias still one block" 1 "$(count_markers "$bash_rc")"

# GIVEN the generated bash rc
# WHEN a fresh bash sources it and runs zmem with a spaced argument
# THEN the quoted absolute path executes correctly
# WHY this is the exact failure mode of the old alias form
run env -i HOME="$alias_home" PATH="/usr/bin:/bin" bash -c 'source "$1"; zmem --help' bash "$bash_rc"
assert_rc "bash sourced zmem rc" 0 "$RC"
assert_contains "bash sourced zmem usage" "$OUT" "Usage:"

# GIVEN zsh with an explicit --shell-rc
# WHEN --install-alias runs
# THEN a POSIX function block is written for zsh too
# WHY bash and zsh share the spaces-safe function form
zsh_rc="$TMP/zshrc"
printf 'zsh-keep\n' > "$zsh_rc"
run env SHELL=/bin/zsh "$INSTALLER" --bin-dir "$spaced_bin" --install-alias --shell-rc "$zsh_rc"
assert_rc "zsh alias rc" 0 "$RC"
zsh_content="$(cat "$zsh_rc")"
assert_contains "zsh keeps content" "$zsh_content" "zsh-keep"
assert_contains "zsh function" "$zsh_content" "zmem() { '$spaced_bin/skills-memory' \"\$@\"; }"
assert_eq "zsh one block" 1 "$(count_markers "$zsh_rc")"

# GIVEN fish with an explicit --shell-rc
# WHEN --install-alias runs
# THEN it writes a fish function using $argv
# WHY fish syntax differs from POSIX
fish_rc="$TMP/config.fish"
printf 'fish-keep\n' > "$fish_rc"
run env SHELL=/usr/bin/fish "$INSTALLER" --bin-dir "$spaced_bin" --install-alias --shell-rc "$fish_rc"
assert_rc "fish alias rc" 0 "$RC"
fish_content="$(cat "$fish_rc")"
assert_contains "fish keeps content" "$fish_content" "fish-keep"
assert_contains "fish function" "$fish_content" "function zmem; '$spaced_bin/skills-memory' \$argv; end"
assert_eq "fish one block" 1 "$(count_markers "$fish_rc")"

# GIVEN --dry-run --install-alias and a missing rc
# WHEN the installer previews the alias
# THEN it prints the block without creating the rc or the install dir
# WHY dry-run must not mutate the filesystem (M2)
dry_rc="$TMP/dry-rc"
run env SHELL=/bin/bash "$INSTALLER" --dry-run --install-alias --shell-rc "$dry_rc" --bin-dir "$TMP/dry-alias-bin"
assert_rc "alias dry-run rc" 0 "$RC"
assert_contains "alias dry-run block" "$OUT" "# >>> skills-agents zmem >>>"
assert_contains "alias dry-run function" "$OUT" "zmem() {"
assert_absent "alias dry-run no rc" "$dry_rc"
assert_absent "alias dry-run no bin" "$TMP/dry-alias-bin"

# GIVEN an rc containing the zmem block and an isolated PATH without go
# WHEN --uninstall-alias runs twice
# THEN both exit 0 and only the block is removed, preserving the rest
# WHY cleanup must work without Go and be idempotent (M1/M4)
uninstall_rc="$TMP/uninstall-rc"
cat > "$uninstall_rc" <<'EOF'
before-line
# >>> skills-agents zmem >>>
zmem() { '/old/path' "$@"; }
# <<< skills-agents zmem <<<
after-line
EOF
mock_utils="$TMP/mock-utils"
make_mock_bin "$mock_utils"
run env PATH="$mock_utils" SHELL=/bin/bash "$INSTALLER" --uninstall-alias --shell-rc "$uninstall_rc"
assert_rc "uninstall no-go rc1" 0 "$RC"
run env PATH="$mock_utils" SHELL=/bin/bash "$INSTALLER" --uninstall-alias --shell-rc "$uninstall_rc"
assert_rc "uninstall no-go rc2" 0 "$RC"
uninstall_content="$(cat "$uninstall_rc")"
assert_contains "uninstall keeps before" "$uninstall_content" "before-line"
assert_contains "uninstall keeps after" "$uninstall_content" "after-line"
assert_not_contains "uninstall removes function" "$uninstall_content" "zmem()"
assert_eq "uninstall no block" 0 "$(count_markers "$uninstall_rc")"

# GIVEN contradictory alias flags
# WHEN the installer parses them
# THEN it exits 2
# WHY mutating and removing in one run is ambiguous
run "$INSTALLER" --install-alias --uninstall-alias
assert_rc "conflicting alias flags rc" 2 "$RC"
assert_contains "conflicting alias flags error" "$ERR" "mutually exclusive"

# GIVEN --shell-rc without a value
# WHEN the installer parses it
# THEN it exits 2
# WHY invalid CLI usage must fail closed
run "$INSTALLER" --shell-rc
assert_rc "missing shell-rc rc" 2 "$RC"

if [[ "$FAIL" -eq 0 ]]; then
  printf 'OK: all %d installer/template test(s) passed.\n' "$TESTS"
  exit 0
fi
printf 'FAILED: %d of %d installer/template test(s) failed.\n' "$FAIL" "$TESTS" >&2
exit 1
