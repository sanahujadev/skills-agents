#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

# Isolated sociable test suite for install.sh (Sprint 004 MS1, cwd-independent).

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
INSTALLER="$REPO_ROOT/install.sh"

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  printf 'Usage: test_install.sh\nRun isolated sociable tests for install.sh.\n'
  exit 0
fi

TMP_BASE="$(mktemp -d)"
cleanup() {
  if [[ -n "${TMP_BASE:-}" && -d "$TMP_BASE" ]]; then
    rm -rf -- "$TMP_BASE"
  fi
}
trap cleanup EXIT

TESTS_RUN=0
TESTS_FAILED=0
CASE_HOME=""
MOCK_BIN=""

setup_case_env() {
  local base
  base="$(mktemp -d "$TMP_BASE/case.XXXXXX")"
  CASE_HOME="$base/home"
  MOCK_BIN="$base/mock_bin"
  mkdir -p "$CASE_HOME" "$MOCK_BIN"
}

clone_repo_fixture() {
  local dest
  dest="$(mktemp -d "$TMP_BASE/repo_fixture.XXXXXX")"
  cp "$INSTALLER" "$dest/install.sh"
  chmod 0755 "$dest/install.sh"
  cp -r "$REPO_ROOT/skills" "$dest/skills"
  printf '%s' "$dest"
}

run_installer_in_env() {
  local script_path="$1"
  local home_val="$2"
  local path_val="$3"
  shift 3
  env -i HOME="$home_val" PATH="$path_val" LC_ALL=C "$script_path" "$@"
}

run_installer_in_env_full() {
  local script_path="$1"
  local home_val="$2"
  local path_val="$3"
  local shell_val="$4"
  local bin_dir="$5"
  shift 5
  env -i HOME="$home_val" PATH="$path_val" SHELL="$shell_val" BIN_DIR="$bin_dir" LC_ALL=C "$script_path" "$@"
}

run_installer_in_env_shell() {
  local script_path="$1"
  local home_val="$2"
  local path_val="$3"
  local shell_val="$4"
  shift 4
  env -i HOME="$home_val" PATH="$path_val" SHELL="$shell_val" LC_ALL=C "$script_path" "$@"
}

run_installer_in_env_remote() {
  local script_path="$1"
  local home_val="$2"
  local path_val="$3"
  local shell_val="$4"
  local xdg_val="$5"
  shift 5
  env -i HOME="$home_val" PATH="$path_val" SHELL="$shell_val" XDG_CONFIG_HOME="$xdg_val" LC_ALL=C "$script_path" "$@"
}

install_remote_mocks() {
  local dir="$1"
  mkdir -p "$dir"
  cat > "$dir/gh" <<'EOF'
#!/bin/bash
printf 'gh %s\n' "$*" >> "${HOME:-/tmp}/remote-calls.log"
exit 0
EOF
  cat > "$dir/systemctl" <<'EOF'
#!/bin/bash
printf 'systemctl %s\n' "$*" >> "${HOME:-/tmp}/remote-calls.log"
exit 0
EOF
  chmod 0755 "$dir/gh" "$dir/systemctl"
}

make_isolated_path() {
  local dir="$1" util src
  mkdir -p "$dir"
  for util in bash sh env dirname basename realpath readlink uname find sort awk grep sed \
    mktemp mv rm mkdir rmdir ln cp chmod cat cut head tail tr stat diff touch wc stty ls script; do
    src="$(command -v "$util" 2>/dev/null || true)"
    if [[ -n "$src" ]]; then
      ln -sf "$src" "$dir/$util"
    fi
  done
}

install_go_mock() {
  local dir="$1"
  mkdir -p "$dir"
  cat > "$dir/go" <<'GOEOF'
#!/bin/bash
if [[ "${1:-}" == "version" ]]; then
  printf 'go version go1.24.2 linux/amd64\n'
  exit 0
fi
if [[ "${1:-}" == "build" ]]; then
  out=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "-o" ]]; then
      out="$arg"
      break
    fi
    prev="$arg"
  done
  if [[ -z "$out" ]]; then
    printf 'go mock: missing -o\n' >&2
    exit 1
  fi
  mkdir -p "$(dirname -- "$out")"
  cat > "$out" <<'STUBEOF'
#!/bin/bash
printf '%s\n' "$*" >> "${HOME:-/tmp}/setup-mcp.log"
exit 0
STUBEOF
  chmod 0755 "$out"
  exit 0
fi
exit 0
GOEOF
  chmod 0755 "$dir/go"
}

run_in_pty() {
  local script_path="$1"
  local home_val="$2"
  local path_val="$3"
  local term_val="$4"
  local input_bytes="$5"
  shift 5
  local cmd_q="" arg
  printf -v cmd_q '%q' "$script_path"
  for arg in "$@"; do
    printf -v cmd_q '%s %q' "$cmd_q" "$arg"
  done
  printf '%b' "$input_bytes" | env -i HOME="$home_val" PATH="$path_val" TERM="$term_val" LC_ALL=C script -qefc "$cmd_q" /dev/null
}

assert_eq() {
  local expected="$1"
  local actual="$2"
  local msg="$3"
  if [[ "$expected" != "$actual" ]]; then
    printf 'Assertion failed (%s): expected "%s", got "%s"\n' "$msg" "$expected" "$actual" >&2
    return 1
  fi
}

run_test() {
  local fn="$1"
  TESTS_RUN=$((TESTS_RUN + 1))
  setup_case_env
  local rc=0
  set +e
  ( set -e; "$fn" )
  rc=$?
  set -e
  if [[ "$rc" -ne 0 ]]; then
    printf 'FAIL [%s] (rc=%d)\n' "$fn" "$rc" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

test_help_prioritized_before_home_validation() {
  # GIVEN invalid HOME values (empty and relative)
  # WHEN invoking install.sh with --help and -h
  # THEN help succeeds with exit 0 and empty stderr before HOME validation
  # WHY -h/--help must always work regardless of environment state
  local out err rc=0
  out="$TMP_BASE/h_out"
  err="$TMP_BASE/h_err"
  run_installer_in_env "$INSTALLER" "" "/usr/bin:/bin" --help >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "--help with empty HOME"
  [[ ! -s "$err" ]] || return 1
  grep -Fq "Usage: install.sh" "$out" || return 1

  rc=0
  run_installer_in_env "$INSTALLER" "relative/home" "/usr/bin:/bin" -h >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "-h with relative HOME"
  [[ ! -s "$err" ]] || return 1
}

test_no_targets_vs_dry_run_default_all() {
  # GIVEN an isolated HOME with an autodetected tool marker
  # WHEN invoking install.sh with no arguments vs --dry-run
  # THEN no-args exits 2 without writes and --dry-run exits 0 previewing --all with zero writes
  # WHY non-interactive CLI must fail safely without targets unless previewing via --dry-run
  mkdir -p "$CASE_HOME/.gemini/antigravity-cli"
  local out="$TMP_BASE/t2_out" err="$TMP_BASE/t2_err" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" >"$out" 2>"$err" || rc=$?
  assert_eq "2" "$rc" "no args exits 2"
  [[ ! -e "$CASE_HOME/.agents" ]] || return 1

  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --dry-run >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "--dry-run without targets exits 0"
  grep -Fq "previewing --all" "$out" || return 1
  [[ ! -e "$CASE_HOME/.agents" ]] || return 1
}

test_invalid_cli_flags_tools_and_subcommand_guards() {
  # GIVEN invalid flags, malformed --tools CSVs, and disallowed options on status/doctor/uninstall
  # WHEN invoking install.sh with each invalid input
  # THEN every invocation exits 2 with diagnostic output on stderr
  # WHY strict CLI parsing prevents silent misconfiguration across all subcommands
  local arg rc err="$TMP_BASE/t3_err"
  for arg in "--bogus" "--tools" "--custom-dir"; do
    rc=0
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "$arg" >/dev/null 2>"$err" || rc=$?
    assert_eq "2" "$rc" "flag $arg"
    [[ -s "$err" ]] || return 1
  done

  local csv
  for csv in "unknown" "agy," ",agy" "agy,,pi"; do
    rc=0
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools "$csv" >/dev/null 2>"$err" || rc=$?
    assert_eq "2" "$rc" "--tools $csv"
    [[ -s "$err" ]] || return 1
  done

  local -a bad_sub_calls=(
    "status --force"
    "status --all"
    "doctor --dry-run"
    "uninstall --all"
    "uninstall --dev-link"
    "uninstall extra"
  )
  local call
  for call in "${bad_sub_calls[@]}"; do
    rc=0
    # shellcheck disable=SC2086
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" $call >/dev/null 2>"$err" || rc=$?
    assert_eq "2" "$rc" "subcommand guard ($call)"
    [[ -s "$err" ]] || return 1
  done
}

test_custom_dir_boundary_guards() {
  # GIVEN forbidden --custom-dir targets (/, HOME, repo root/sub/parent, .agents/*, control chars)
  # WHEN invoking install.sh --custom-dir with each forbidden path
  # THEN every invocation exits 2 without creating files in HOME or repo
  # WHY boundary guards protect system root, HOME, repo source, and Hub internals
  local repo_parent
  repo_parent="$(dirname -- "$REPO_ROOT")"
  local bad_dir rc
  for bad_dir in \
    "/" \
    "$CASE_HOME" \
    "$REPO_ROOT" \
    "$REPO_ROOT/sub" \
    "$repo_parent" \
    "$CASE_HOME/.agents" \
    "$CASE_HOME/.agents/skills" \
    "$CASE_HOME/.agents/x" \
    $'bad\ndir' \
    $'bad\tdir'; do
    rc=0
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --custom-dir "$bad_dir" >/dev/null 2>&1 || rc=$?
    assert_eq "2" "$rc" "custom-dir guard ($bad_dir)"
  done
  [[ ! -e "$CASE_HOME/.agents" ]] || return 1
}

test_repo_fixture_without_valid_skills_exits_1() {
  # GIVEN a repo fixture in /tmp with no skills/ or only invalid skill directories
  # WHEN running install.sh --all
  # THEN it exits 1 with an error on stderr and leaves HOME untouched
  # WHY installer must abort safely before touching HOME if source skills are missing
  local fx
  fx="$(mktemp -d "$TMP_BASE/no_skills.XXXXXX")"
  cp "$INSTALLER" "$fx/install.sh"
  chmod 0755 "$fx/install.sh"

  local rc=0 err="$TMP_BASE/t5_err"
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all >/dev/null 2>"$err" || rc=$?
  assert_eq "1" "$rc" "missing skills/ exits 1"
  [[ -s "$err" && ! -e "$CASE_HOME/.agents" ]] || return 1

  mkdir -p "$fx/skills/Bad_Slug" "$fx/skills/empty-dir"
  rc=0
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all >/dev/null 2>"$err" || rc=$?
  assert_eq "1" "$rc" "only invalid skills exits 1"
  [[ -s "$err" && ! -e "$CASE_HOME/.agents" ]] || return 1
}

test_default_copy_and_catalog_matrix() {
  # GIVEN markers for symlink (agy, antigravity-app, windsurf) and hub-native (opencode, pi, gemini-cli) tools
  # WHEN running install.sh --all
  # THEN 3 real copies are created in Hub, 6 symlinks (shared antigravity destination + windsurf), 0 in hub-native tools, and valid manifest
  # WHY catalog strategy must separate symlink tools from hub-native tools and merge the shared antigravity destination
  mkdir -p \
    "$CASE_HOME/.gemini/antigravity-cli" \
    "$CASE_HOME/.gemini/antigravity" \
    "$CASE_HOME/.codeium/windsurf" \
    "$CASE_HOME/.config/opencode" \
    "$CASE_HOME/.pi/agent" \
    "$CASE_HOME/.gemini/skills"

  local out="$TMP_BASE/t6_out" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all >"$out" 2>&1 || rc=$?
  assert_eq "0" "$rc" "--all copy exits 0"

  local slug
  for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
    [[ -d "$CASE_HOME/.agents/skills/$slug" && ! -L "$CASE_HOME/.agents/skills/$slug" ]] || return 1
    [[ -L "$CASE_HOME/.gemini/config/skills/$slug" ]] || return 1
    [[ ! -e "$CASE_HOME/.gemini/antigravity/skills/$slug" && ! -L "$CASE_HOME/.gemini/antigravity/skills/$slug" ]] || return 1
    [[ ! -e "$CASE_HOME/.gemini/antigravity-cli/skills/$slug" && ! -L "$CASE_HOME/.gemini/antigravity-cli/skills/$slug" ]] || return 1
    [[ -L "$CASE_HOME/.codeium/windsurf/skills/$slug" ]] || return 1
    [[ ! -e "$CASE_HOME/.config/opencode/skills" ]] || return 1
    [[ ! -e "$CASE_HOME/.pi/agent/skills" ]] || return 1
    [[ ! -e "$CASE_HOME/.gemini/skills/$slug" ]] || return 1
    [[ "$(grep -Fc "$CASE_HOME/.gemini/config/skills/$slug" "$CASE_HOME/.agents/skills/.skills-agents.json")" -eq 1 ]] || return 1
  done

  grep -Fq "[INFO] opencode: hub-native" "$out" || return 1
  grep -Fq "[INFO] pi: hub-native" "$out" || return 1
  grep -Fq "[INFO] gemini-cli: hub-native" "$out" || return 1
  [[ -f "$CASE_HOME/.agents/skills/.skills-agents.json" ]] || return 1
  grep -Fq '"hub_mode": "copy"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
}

test_dev_link_and_mode_transitions_no_nested_links() {
  # GIVEN an installation transitioning copy -> --dev-link -> copy
  # WHEN executing each mode transition on the same HOME
  # THEN --dev-link creates Hub symlinks to repo and returning to copy restores real directories without nested links
  # WHY switching modes must replace entries cleanly instead of nesting symlinks inside directories
  mkdir -p "$CASE_HOME/.gemini/antigravity-cli"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null

  local slug
  for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
    [[ -L "$CASE_HOME/.agents/skills/$slug" ]] || return 1
    assert_eq "$REPO_ROOT/skills/$slug" "$(realpath -- "$CASE_HOME/.agents/skills/$slug")" "dev-link target"
  done

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
    [[ -d "$CASE_HOME/.agents/skills/$slug" && ! -L "$CASE_HOME/.agents/skills/$slug" ]] || return 1
    [[ ! -e "$CASE_HOME/.agents/skills/$slug/$slug" ]] || return 1
  done
}

test_owned_copy_updates_on_repo_change() {
  # GIVEN a copied skill installed from a repo fixture
  # WHEN editing SKILL.md in the repo fixture and re-running install without --force
  # THEN install updates the owned Hub copy and prints [UPDATE]
  # WHY Hub copies are disposable and must refresh automatically when repo source changes
  local fx
  fx="$(clone_repo_fixture)"
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null

  printf '\n<!-- updated -->\n' >> "$fx/skills/ingeniero-sprint/SKILL.md"
  local out="$TMP_BASE/t8_out"
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >"$out"

  grep -Fq "[UPDATE] $CASE_HOME/.agents/skills/ingeniero-sprint" "$out" || return 1
  diff -rq -- "$fx/skills/ingeniero-sprint" "$CASE_HOME/.agents/skills/ingeniero-sprint" >/dev/null || return 1
}

test_declarative_pruning_on_skill_rename_and_tool_change() {
  # GIVEN an installation with --tools agy,claude-code from a repo fixture
  # WHEN renaming a skill in the repo and re-running with --tools agy only
  # THEN old skill is pruned from Hub and agy, claude-code links are pruned, and new skill is installed
  # WHY declarative reconciliation must keep Hub, tool links, and manifest synchronized
  local fx
  fx="$(clone_repo_fixture)"
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy,claude-code >/dev/null

  mv "$fx/skills/ingeniero-sprint" "$fx/skills/builder-sprint"
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null

  [[ ! -e "$CASE_HOME/.agents/skills/ingeniero-sprint" ]] || return 1
  [[ ! -L "$CASE_HOME/.gemini/config/skills/ingeniero-sprint" ]] || return 1
  [[ ! -L "$CASE_HOME/.claude/skills/arquitecto-sprint" ]] || return 1
  [[ -d "$CASE_HOME/.agents/skills/builder-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/config/skills/builder-sprint" ]] || return 1
  grep -Fq '"builder-sprint"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
  ! grep -Fq '"ingeniero-sprint"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
}

test_collision_skip_warn_and_hub_link_invariant() {
  # GIVEN unmanaged collisions in Hub (arquitecto-sprint) and agy (ingeniero-sprint)
  # WHEN running install --tools agy without --force
  # THEN collisions are skipped with [WARN], zero .bak created, agy/arquitecto-sprint is omitted, and arquitecto-revisor is linked
  # WHY tool_links must never point to unmanaged Hub entries and unmanaged files must never be overwritten without --force
  mkdir -p "$CASE_HOME/.agents/skills/arquitecto-sprint" "$CASE_HOME/.gemini/config/skills/ingeniero-sprint"
  printf 'custom-hub' > "$CASE_HOME/.agents/skills/arquitecto-sprint/custom.txt"
  printf 'custom-tool' > "$CASE_HOME/.gemini/config/skills/ingeniero-sprint/custom.txt"

  local err="$TMP_BASE/t10_err" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "collision without --force exits 0"
  grep -Fq "[WARN] Collision at $CASE_HOME/.agents/skills/arquitecto-sprint" "$err" || return 1
  grep -Fq "[WARN] Collision at $CASE_HOME/.gemini/config/skills/ingeniero-sprint" "$err" || return 1
  [[ -f "$CASE_HOME/.agents/skills/arquitecto-sprint/custom.txt" ]] || return 1
  [[ -f "$CASE_HOME/.gemini/config/skills/ingeniero-sprint/custom.txt" ]] || return 1
  [[ ! -e "$CASE_HOME/.gemini/config/skills/arquitecto-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/config/skills/arquitecto-revisor" ]] || return 1
  [[ -z "$(find "$CASE_HOME" -name '*.bak')" ]] || return 1
}

test_force_replaces_collisions_preserving_git_and_third_party() {
  # GIVEN Hub with .git/HEAD, .gitignore, .atl/keep.md, third-party graphify/SKILL.md, and collision at arquitecto-sprint
  # WHEN running install --tools agy --force
  # THEN arquitecto-sprint is replaced, zero .bak created, and .git, .gitignore, .atl, and graphify remain byte-identical
  # WHY --force must only replace colliding managed slugs and never touch .git or third-party skills
  mkdir -p \
    "$CASE_HOME/.agents/skills/.git" \
    "$CASE_HOME/.agents/skills/.atl" \
    "$CASE_HOME/.agents/skills/graphify" \
    "$CASE_HOME/.agents/skills/arquitecto-sprint"
  printf 'ref: refs/heads/main\n' > "$CASE_HOME/.agents/skills/.git/HEAD"
  printf '.atl/\n' > "$CASE_HOME/.agents/skills/.gitignore"
  printf 'keep\n' > "$CASE_HOME/.agents/skills/.atl/keep.md"
  printf 'third-party\n' > "$CASE_HOME/.agents/skills/graphify/SKILL.md"
  printf 'old\n' > "$CASE_HOME/.agents/skills/arquitecto-sprint/old.txt"

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --force >/dev/null 2>&1

  [[ ! -e "$CASE_HOME/.agents/skills/arquitecto-sprint/old.txt" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/arquitecto-sprint/SKILL.md" ]] || return 1
  assert_eq "ref: refs/heads/main" "$(cat "$CASE_HOME/.agents/skills/.git/HEAD")" ".git/HEAD preserved"
  assert_eq ".atl/" "$(cat "$CASE_HOME/.agents/skills/.gitignore")" ".gitignore preserved"
  assert_eq "keep" "$(cat "$CASE_HOME/.agents/skills/.atl/keep.md")" ".atl/keep.md preserved"
  assert_eq "third-party" "$(cat "$CASE_HOME/.agents/skills/graphify/SKILL.md")" "graphify preserved"
  [[ -z "$(find "$CASE_HOME" -name '*.bak')" ]] || return 1
}

test_hub_native_redundant_symlink_pruning_predicate() {
  # GIVEN gemini-cli with redundant Hub symlink, broken symlink, foreign symlink, and opencode with real directory
  # WHEN running without --force then with --force
  # THEN without --force none are deleted; with --force only redundant Hub and broken symlinks are pruned
  # WHY hub-native cleanup must never delete foreign symlinks or real unmanaged directories
  mkdir -p "$CASE_HOME/.gemini/skills" "$CASE_HOME/.config/opencode/skills/ingeniero-sprint" "$CASE_HOME/foreign_skill"
  printf 'foreign\n' > "$CASE_HOME/foreign_skill/SKILL.md"
  printf 'real-opencode\n' > "$CASE_HOME/.config/opencode/skills/ingeniero-sprint/SKILL.md"

  ln -s "$CASE_HOME/.agents/skills/arquitecto-sprint" "$CASE_HOME/.gemini/skills/arquitecto-sprint"
  ln -s "$CASE_HOME/does/not/exist" "$CASE_HOME/.gemini/skills/arquitecto-revisor"
  ln -s "$CASE_HOME/foreign_skill" "$CASE_HOME/.gemini/skills/ingeniero-sprint"

  local err="$TMP_BASE/t12_err"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools gemini-cli,opencode >/dev/null 2>"$err"
  [[ -L "$CASE_HOME/.gemini/skills/arquitecto-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/skills/arquitecto-revisor" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/skills/ingeniero-sprint" ]] || return 1
  [[ -d "$CASE_HOME/.config/opencode/skills/ingeniero-sprint" ]] || return 1

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools gemini-cli,opencode --force >/dev/null 2>"$err"
  [[ ! -L "$CASE_HOME/.gemini/skills/arquitecto-sprint" ]] || return 1
  [[ ! -L "$CASE_HOME/.gemini/skills/arquitecto-revisor" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/skills/ingeniero-sprint" ]] || return 1
  [[ -f "$CASE_HOME/.config/opencode/skills/ingeniero-sprint/SKILL.md" ]] || return 1
  grep -Fq "Unmanaged duplicate" "$err" || return 1
}

test_json_escaping_and_corrupt_manifest_guard() {
  # GIVEN a --custom-dir with spaces, double quotes, and backslashes, followed by manifest corruption
  # WHEN running twice with special chars, then corrupting manifest without vs with --force
  # THEN special-char paths round-trip cleanly; corrupt manifest exits 1 without --force and rebuilds with --force
  # WHY strict JSON escaping and corruption guards prevent silent data loss
  local special_base special_dir
  special_base="$(mktemp -d "$TMP_BASE/special.XXXXXX")"
  special_dir="$special_base/dir \"with\" \\slash and space"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --custom-dir "$special_dir" >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --custom-dir "$special_dir" >/dev/null
  [[ -L "$special_dir/arquitecto-sprint" ]] || return 1

  printf '{ "schema": 999 }\n' > "$CASE_HOME/.agents/skills/.skills-agents.json"
  local rc=0 err="$TMP_BASE/t13_err"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --custom-dir "$special_dir" >/dev/null 2>"$err" || rc=$?
  assert_eq "1" "$rc" "corrupt manifest exits 1"
  grep -Fq "Corrupt or invalid manifest" "$err" || return 1

  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --custom-dir "$special_dir" --force >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "corrupt manifest with --force exits 0"
  grep -Fq '"schema": 1' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
}

test_inference_on_install_when_manifest_deleted() {
  # GIVEN an installed copy + --tools agy setup whose .skills-agents.json was deleted
  # WHEN re-running install --tools agy without --force
  # THEN install infers ownership cleanly without collision warnings and rebuilds manifest with 3 skills and 3 links
  # WHY deleting the manifest must not trap users in false-positive collisions
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  rm -f -- "$CASE_HOME/.agents/skills/.skills-agents.json"

  local err="$TMP_BASE/t14_err" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "inference install exits 0"
  ! grep -Fq "Collision" "$err" || return 1
  local m="$CASE_HOME/.agents/skills/.skills-agents.json"
  [[ -f "$m" ]] || return 1
  grep -Fq '"arquitecto-sprint"' "$m" || return 1
  grep -Fq '"arquitecto-revisor"' "$m" || return 1
  grep -Fq '"ingeniero-sprint"' "$m" || return 1
  grep -Fq "$CASE_HOME/.gemini/config/skills/arquitecto-sprint" "$m" || return 1

  # Also verify --dev-link inference when manifest is deleted (C1 regression guard)
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null
  rm -f -- "$m"
  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "dev-link inference install exits 0"
  ! grep -Fq "Collision" "$err" || return 1
  [[ -f "$m" ]] || return 1
  grep -Fq '"hub_mode": "dev-link"' "$m" || return 1
  grep -Fq "$CASE_HOME/.gemini/config/skills/arquitecto-sprint" "$m" || return 1
}

test_orphan_ephemeral_sweep_and_dry_run_immunity() {
  # GIVEN orphan .staging-foo.123 and .skills-agents.json.tmp.123 plus .git/HEAD in Hub
  # WHEN running --dry-run then real install
  # THEN --dry-run leaves orphans untouched; real install sweeps orphans while preserving .git/HEAD
  # WHY --dry-run must be strictly read-only while real install cleans crashed temp artifacts
  mkdir -p "$CASE_HOME/.agents/skills/.staging-foo.123" "$CASE_HOME/.agents/skills/.git"
  printf 'tmp' > "$CASE_HOME/.agents/skills/.skills-agents.json.tmp.123"
  printf 'head' > "$CASE_HOME/.agents/skills/.git/HEAD"

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dry-run >/dev/null
  [[ -d "$CASE_HOME/.agents/skills/.staging-foo.123" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/.skills-agents.json.tmp.123" ]] || return 1

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  [[ ! -e "$CASE_HOME/.agents/skills/.staging-foo.123" ]] || return 1
  [[ ! -e "$CASE_HOME/.agents/skills/.skills-agents.json.tmp.123" ]] || return 1
  assert_eq "head" "$(cat "$CASE_HOME/.agents/skills/.git/HEAD")" ".git/HEAD preserved"
}

test_gentle_ai_hook_three_branches() {
  # GIVEN gentle-ai (a) absent, (b) rc=0 with new vs pre-existing .atl, and (c) rc=1
  # WHEN running install --tools agy in each scenario
  # THEN (a) skips with [INFO], (b) tracks .atl/skill-registry.md only when newly created, (c) warns non-fatally and exits 0
  # WHY gentle-ai integration must be optional, non-fatal, and accurately track created files
  local out="$TMP_BASE/t16_out" err="$TMP_BASE/t16_err"

  # (a) absent
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >"$out" 2>"$err"
  grep -Fq "gentle-ai not found in PATH" "$out" || return 1

  # (b1) rc=0 with new .atl
  setup_case_env
  cat > "$MOCK_BIN/gentle-ai" <<'EOF'
#!/usr/bin/env bash
mkdir -p .atl
printf '# registry\n' > .atl/skill-registry.md
exit 0
EOF
  chmod 0755 "$MOCK_BIN/gentle-ai"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  grep -Fq "$CASE_HOME/.agents/.atl/skill-registry.md" "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1

  # (b2) rc=0 with pre-existing .atl
  setup_case_env
  mkdir -p "$CASE_HOME/.agents/.atl"
  cat > "$MOCK_BIN/gentle-ai" <<'EOF'
#!/usr/bin/env bash
printf '# registry\n' > .atl/skill-registry.md
exit 0
EOF
  chmod 0755 "$MOCK_BIN/gentle-ai"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  ! grep -Fq "$CASE_HOME/.agents/.atl" "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1

  # (c) rc=1 non-fatal
  setup_case_env
  cat > "$MOCK_BIN/gentle-ai" <<'EOF'
#!/usr/bin/env bash
exit 1
EOF
  chmod 0755 "$MOCK_BIN/gentle-ai"
  local rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "gentle-ai failure is non-fatal"
  grep -Fq "gentle-ai skill-registry refresh failed (non-fatal)" "$err" || return 1
}

test_status_and_doctor_healthy_copy_and_dev_link() {
  # GIVEN --tools agy installed with windsurf marker present, .git/HEAD, and third-party graphify in Hub
  # WHEN running status and doctor in copy mode then after switching to --dev-link
  # THEN both commands produce identical exit 0 output reporting detected windsurf, .git, and graphify
  # WHY status and its doctor alias must be identical and inform preserved/unlinked state without failing
  mkdir -p "$CASE_HOME/.codeium/windsurf" "$CASE_HOME/.agents/skills/.git" "$CASE_HOME/.agents/skills/graphify"
  printf 'ref: refs/heads/main\n' > "$CASE_HOME/.agents/skills/.git/HEAD"
  printf 'third\n' > "$CASE_HOME/.agents/skills/graphify/SKILL.md"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null

  local s_out d_out rc=0
  s_out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "0" "$rc" "status copy exits 0"
  d_out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" doctor)"
  assert_eq "$s_out" "$d_out" "doctor matches status (copy)"
  grep -Fq "[INFO] detected (not linked): windsurf" <<< "$s_out" || return 1
  grep -Fq "[INFO] Hub Git repository preserved:" <<< "$s_out" || return 1
  grep -Fq "[INFO] Third-party Hub entry preserved: $CASE_HOME/.agents/skills/graphify" <<< "$s_out" || return 1

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null
  s_out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)"
  d_out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" doctor)"
  assert_eq "$s_out" "$d_out" "doctor matches status (dev-link)"
  grep -Fq "[OK] Hub skill (dev-link): arquitecto-sprint" <<< "$s_out" || return 1
}

test_status_strictly_read_only_on_uninstalled_corrupt_and_orphans() {
  # GIVEN empty HOME, corrupt manifest, and Hub with .staging-x/.skills-agents.json.tmp.x orphans
  # WHEN running status and doctor on each state
  # THEN every run exits 1 and the filesystem snapshot before and after is 100% identical
  # WHY status/doctor must never mutate the filesystem or sweep orphans
  local snap_before snap_after rc=0
  snap_before="$(find "$CASE_HOME" | LC_ALL=C sort)"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status >/dev/null || rc=$?
  assert_eq "1" "$rc" "status on empty HOME exits 1"
  snap_after="$(find "$CASE_HOME" | LC_ALL=C sort)"
  assert_eq "$snap_before" "$snap_after" "empty HOME untouched"

  mkdir -p "$CASE_HOME/.agents/skills/.staging-x"
  printf '{ "schema": 9 }\n' > "$CASE_HOME/.agents/skills/.skills-agents.json"
  printf 'tmp\n' > "$CASE_HOME/.agents/skills/.skills-agents.json.tmp.x"
  snap_before="$(find "$CASE_HOME" | LC_ALL=C sort)"
  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" doctor >/dev/null || rc=$?
  assert_eq "1" "$rc" "doctor on corrupt manifest exits 1"
  snap_after="$(find "$CASE_HOME" | LC_ALL=C sort)"
  assert_eq "$snap_before" "$snap_after" "corrupt Hub untouched"
}

test_status_detects_stale_copy_broken_links_orphans_and_collisions() {
  # GIVEN a cloned repo fixture installed in copy and --dev-link across 5 degradation scenarios
  # WHEN mutating (a) stale copy, (b) broken dev-link, (c) removed repo skill, (d) broken tool link, (e) collision
  # THEN status exits 1 in all 5 scenarios with the corresponding [ISSUE] diagnostic
  # WHY status must catch every structural drift without mutating state
  local fx rc out
  fx="$(clone_repo_fixture)"
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null

  # (a) stale copy
  printf '\n<!-- stale -->\n' >> "$CASE_HOME/.agents/skills/arquitecto-sprint/SKILL.md"
  rc=0; out="$(run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "stale copy exits 1"
  grep -Fq "stale copy in Hub: $CASE_HOME/.agents/skills/arquitecto-sprint" <<< "$out" || return 1

  # (b) broken dev-link
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null
  rm -f -- "$CASE_HOME/.agents/skills/arquitecto-revisor"
  ln -s "/nonexistent/target" "$CASE_HOME/.agents/skills/arquitecto-revisor"
  rc=0; out="$(run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "broken dev-link exits 1"
  grep -Fq "Broken or mismatched dev-link" <<< "$out" || return 1

  # (c) orphan skill in manifest removed from repo fixture
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  rm -rf -- "$fx/skills/ingeniero-sprint"
  rc=0; out="$(run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "orphan skill exits 1"
  grep -Fq "Orphan skill in manifest (removed from repo): ingeniero-sprint" <<< "$out" || return 1

  # (d) broken tool_link
  fx="$(clone_repo_fixture)"
  setup_case_env
  run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  rm -f -- "$CASE_HOME/.gemini/config/skills/arquitecto-sprint"
  rc=0; out="$(run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "broken tool_link exits 1"
  grep -Fq "Unhealthy managed link: $CASE_HOME/.gemini/config/skills/arquitecto-sprint" <<< "$out" || return 1

  # (e) partial collision in active target dir
  mkdir -p "$CASE_HOME/.gemini/config/skills/arquitecto-sprint"
  rc=0; out="$(run_installer_in_env "$fx/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "target dir collision exits 1"
}

test_status_detects_hub_native_duplicates_and_force_remediation() {
  # GIVEN redundant symlink in gemini-cli and real directory duplicate in opencode
  # WHEN running status, remediating symlink via install --all --force, then checking real dir in opencode
  # THEN redundant symlink fails status until --all --force cleans it; real opencode dir fails status with rm -rf hint
  # WHY hub-native tools must flag duplicates and never auto-delete real unmanaged directories
  mkdir -p "$CASE_HOME/.gemini/skills" "$CASE_HOME/.config/opencode"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all >/dev/null
  ln -s "$CASE_HOME/.agents/skills/arquitecto-revisor" "$CASE_HOME/.gemini/skills/arquitecto-revisor"

  local rc=0 out
  out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "redundant hub-native symlink exits 1"
  grep -Fq "Redundant symlink in hub-native tool gemini-cli" <<< "$out" || return 1

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all --force >/dev/null 2>&1
  rc=0; out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "0" "$rc" "status healthy after --force prune"

  mkdir -p "$CASE_HOME/.config/opencode/skills/arquitecto-revisor"
  rc=0; out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "real opencode duplicate exits 1"
  grep -Fq "rm -rf --" <<< "$out" || return 1
}

test_uninstall_zero_traces_on_clean_home() {
  # GIVEN a clean HOME installed (a) without gentle-ai using --custom-dir under HOME and (b) with gentle-ai creating .atl
  # WHEN running uninstall (and a second idempotent uninstall)
  # THEN find "$CASE_HOME" -mindepth 1 is completely empty (0 traces) and second uninstall exits 0
  # WHY uninstall must leave zero leftover files or empty directories created by install
  local custom="$CASE_HOME/custom-tools/skills"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy,claude-code --custom-dir "$custom" >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null
  assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "zero traces without gentle-ai"

  local out rc=0
  out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall)" || rc=$?
  assert_eq "0" "$rc" "idempotent second uninstall exits 0"
  grep -Fq "Nothing to uninstall" <<< "$out" || return 1

  # (b) with gentle-ai creating .atl/skill-registry.md
  setup_case_env
  cat > "$MOCK_BIN/gentle-ai" <<'EOF'
#!/usr/bin/env bash
mkdir -p .atl
printf '# registry\n' > .atl/skill-registry.md
exit 0
EOF
  chmod 0755 "$MOCK_BIN/gentle-ai"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null
  assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "zero traces with gentle-ai .atl"
}

test_uninstall_preserves_git_third_party_and_refreshes_preexisting_atl() {
  # GIVEN Hub with .git/HEAD, .gitignore, graphify/SKILL.md, and preexisting .agents/.atl/skill-registry.md
  # WHEN running uninstall with gentle-ai stub logging calls
  # THEN managed skills/links/manifest are removed while .git, .gitignore, graphify, and .atl remain and gentle-ai refreshes
  # WHY uninstall must never destroy user git repos, third-party skills, or preexisting .atl state
  mkdir -p "$CASE_HOME/.agents/skills/.git" "$CASE_HOME/.agents/skills/graphify" "$CASE_HOME/.agents/.atl"
  printf 'ref: refs/heads/main\n' > "$CASE_HOME/.agents/skills/.git/HEAD"
  printf '.atl/\n' > "$CASE_HOME/.agents/skills/.gitignore"
  printf 'third\n' > "$CASE_HOME/.agents/skills/graphify/SKILL.md"
  printf 'pre\n' > "$CASE_HOME/.agents/.atl/skill-registry.md"

  local gai_log="$TMP_BASE/t22_gai.log"
  cat > "$MOCK_BIN/gentle-ai" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\$*" >> "$gai_log"
exit 0
EOF
  chmod 0755 "$MOCK_BIN/gentle-ai"

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  : > "$gai_log"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null

  [[ ! -e "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  [[ ! -e "$CASE_HOME/.agents/skills/.skills-agents.json" ]] || return 1
  [[ ! -e "$CASE_HOME/.gemini/config" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/.git/HEAD" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/.gitignore" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/graphify/SKILL.md" ]] || return 1
  [[ -f "$CASE_HOME/.agents/.atl/skill-registry.md" ]] || return 1
  grep -Fq "skill-registry refresh --force" "$gai_log" || return 1
}

test_uninstall_dry_run_and_non_symlink_protection() {
  # GIVEN an installed setup where agy/arquitecto-sprint is replaced by a real directory with note.txt
  # WHEN running uninstall --dry-run then real uninstall
  # THEN --dry-run removes nothing (status still 0 before replacement); real uninstall warns and preserves note.txt
  # WHY --dry-run must be read-only and uninstall must never delete user-created non-symlink directories
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall --dry-run >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status >/dev/null

  rm -f -- "$CASE_HOME/.gemini/config/skills/arquitecto-sprint"
  mkdir -p "$CASE_HOME/.gemini/config/skills/arquitecto-sprint"
  printf 'keep me\n' > "$CASE_HOME/.gemini/config/skills/arquitecto-sprint/note.txt"

  local err="$TMP_BASE/t23_err"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null 2>"$err"
  grep -Fq "replaced by non-symlink" "$err" || return 1
  assert_eq "keep me" "$(cat "$CASE_HOME/.gemini/config/skills/arquitecto-sprint/note.txt")" "note.txt preserved"
  [[ ! -e "$CASE_HOME/.agents/skills/arquitecto-revisor" ]] || return 1
}

test_inference_status_and_uninstall_when_manifest_deleted() {
  # GIVEN copy and --dev-link installations whose .skills-agents.json was deleted
  # WHEN running status then uninstall in both modes
  # THEN status reports manifest missing (exit 1) and uninstall cleans inferred links and Hub skills (exit 0)
  # WHY deleting the manifest must allow clean diagnostics and full uninstall via inference
  local mode_flag out rc
  for mode_flag in "" "--dev-link"; do
    setup_case_env
    if [[ -n "$mode_flag" ]]; then
      run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy "$mode_flag" >/dev/null
    else
      run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
    fi
    rm -f -- "$CASE_HOME/.agents/skills/.skills-agents.json"

    rc=0; out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
    assert_eq "1" "$rc" "inferred status exits 1 ($mode_flag)"
    grep -Fq "manifest missing (inferred entries found" <<< "$out" || return 1

    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null
    assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "inferred uninstall leaves zero traces ($mode_flag)"
  done
}

test_inference_uninstall_protects_diverged_copy_until_force() {
  # GIVEN copy install with .git and graphify, deleted manifest, and modified Hub copy of arquitecto-sprint
  # WHEN running uninstall without --force then uninstall --force
  # THEN without --force diverged copy is protected ([WARN]); with --force it is removed leaving .git and graphify intact
  # WHY without manifest a diverged copy may hold user edits and requires --force to remove
  mkdir -p "$CASE_HOME/.agents/skills/.git" "$CASE_HOME/.agents/skills/graphify"
  printf 'head\n' > "$CASE_HOME/.agents/skills/.git/HEAD"
  printf 'third\n' > "$CASE_HOME/.agents/skills/graphify/SKILL.md"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  rm -f -- "$CASE_HOME/.agents/skills/.skills-agents.json"
  printf '\n<!-- local edit -->\n' >> "$CASE_HOME/.agents/skills/arquitecto-sprint/SKILL.md"

  local err="$TMP_BASE/t25_err"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null 2>"$err"
  grep -Fq "Diverged Hub directory" "$err" || return 1
  [[ -d "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  [[ ! -e "$CASE_HOME/.agents/skills/arquitecto-revisor" ]] || return 1
  [[ ! -e "$CASE_HOME/.gemini/config" ]] || return 1

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall --force >/dev/null 2>"$err"
  [[ ! -e "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/.git/HEAD" ]] || return 1
  [[ -f "$CASE_HOME/.agents/skills/graphify/SKILL.md" ]] || return 1
}

test_corrupt_manifest_blocks_uninstall_until_force() {
  # GIVEN an installed setup with a corrupted .skills-agents.json
  # WHEN running uninstall without --force vs uninstall --force
  # THEN without --force it exits 1 without deleting; with --force it exits 0 cleaning inferred entries and corrupt manifest
  # WHY corrupt manifest must block destructive uninstall unless explicitly forced
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  printf '{ "schema": 999 }\n' > "$CASE_HOME/.agents/skills/.skills-agents.json"

  local rc=0 err="$TMP_BASE/t26_err"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null 2>"$err" || rc=$?
  assert_eq "1" "$rc" "corrupt manifest blocks uninstall"
  [[ -d "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1

  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall --force >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "uninstall --force cleans corrupt manifest"
  assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "zero traces after uninstall --force"
}

test_status_inferred_count_and_condition_5a_precision() {
  # GIVEN (a) deleted manifest with 3 skills and 3 links, and (b) 1 Hub collision with agy active
  # WHEN running status in both scenarios
  # THEN (a) STATUS DEGRADED counts each inferred trace and (b) condition 5a omits Missing link for missing Hub skill
  # WHY ADR-004 M2 and M3 require accurate issue counts without duplicate Missing link noise
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null
  rm -f -- "$CASE_HOME/.agents/skills/.skills-agents.json"
  local out rc=0
  out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "inferred status exits 1"
  grep -Fq "STATUS DEGRADED: 7 issue(s) detected." <<< "$out" || return 1

  setup_case_env
  mkdir -p "$CASE_HOME/.agents/skills/arquitecto-sprint"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null 2>&1
  rc=0; out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)" || rc=$?
  assert_eq "1" "$rc" "hub collision status exits 1"
  grep -Fq "Unmanaged collision in Hub: $CASE_HOME/.agents/skills/arquitecto-sprint" <<< "$out" || return 1
  ! grep -Fq "Missing link in active target dir: $CASE_HOME/.gemini/config/skills/arquitecto-sprint" <<< "$out" || return 1
}

test_tui_guards_non_tty_empty_term_and_dumb_term() {
  # GIVEN no-args install in non-TTY, PTY with empty TERM, and PTY with TERM=dumb
  # WHEN invoking install.sh in each environment and checking --help
  # THEN all three fail with exit 2 and 0 writes; --help documents interactive TUI and exit 130
  # WHY TUI must only launch on a capable interactive terminal
  local rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" >/dev/null 2>&1 || rc=$?
  assert_eq "2" "$rc" "non-TTY no-args exits 2"

  rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "" "" >/dev/null 2>&1 || rc=$?
  assert_eq "2" "$rc" "empty TERM in PTY exits 2"

  rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "dumb" "" >/dev/null 2>&1 || rc=$?
  assert_eq "2" "$rc" "TERM=dumb in PTY exits 2"
  assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "no writes on TUI guard failure"

  local help_out
  help_out="$(run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --help)"
  grep -Fq "interactive TTY opens the TUI" <<< "$help_out" || return 1
  grep -Fq "130" <<< "$help_out" || return 1
}

test_tui_autodetect_enter_fast_path_and_hub_native_info() {
  # GIVEN CASE_HOME with agy, antigravity-app, opencode, and pi markers
  # WHEN launching install.sh in a real PTY and pressing Enter immediately
  # THEN it exits 0, shows [auto: hub-native], installs Hub + agy/antigravity-app, logs hub-native [INFO], and status is 0
  # WHY the default fast-path Enter must install autodetected tools cleanly
  mkdir -p "$CASE_HOME/.gemini/antigravity-cli" "$CASE_HOME/.gemini/antigravity" "$CASE_HOME/.config/opencode" "$CASE_HOME/.pi/agent"
  local out rc=0
  out="$(run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" "\n")" || rc=$?
  assert_eq "0" "$rc" "PTY Enter fast path exits 0"
  grep -Fq "[auto: hub-native]" <<< "$out" || return 1
  grep -Fq "[INFO] opencode: hub-native" <<< "$out" || return 1
  grep -Fq "[INFO] pi: hub-native" <<< "$out" || return 1
  [[ -L "$CASE_HOME/.gemini/config/skills/arquitecto-sprint" ]] || return 1
  [[ ! -e "$CASE_HOME/.gemini/antigravity/skills/arquitecto-sprint" ]] || return 1
  [[ ! -e "$CASE_HOME/.gemini/antigravity-cli/skills/arquitecto-sprint" ]] || return 1
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status >/dev/null || return 1
}

test_tui_navigation_mode_switch_reinstall_memory_and_zero_symlinks() {
  # GIVEN an empty HOME in PTY (run 1: arrows, j/k, Space on agy, digit 4 on claude-code, m for dev-link, Enter)
  # WHEN running PTY 1 then PTY 2 toggling all off with 'a' and confirming Enter
  # THEN run 1 installs dev-link for agy+claude-code; run 2 preloads dev-link, prunes links, and keeps Hub healthy
  # WHY Space, digits 1-7, arrows/j/k, mode toggle, and manifest preloading must all work under set -e
  local out rc=0
  # Row 0=antigravity-app, 1=antigravity-ide, 2=agy, 3=claude-code (digit 4).
  # Move down twice (\033[B\033[B) to agy, down+up (jk) stays on agy, Space toggles agy, digit 4 toggles claude-code, m=dev-link, Enter.
  out="$(run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" '\033[B\033[Bjk 4m\n')" || rc=$?
  assert_eq "0" "$rc" "PTY run 1 exits 0"
  [[ -L "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/config/skills/arquitecto-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.claude/skills/arquitecto-sprint" ]] || return 1
  grep -Fq '"hub_mode": "dev-link"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1

  # Run 2: agy and claude-code are preselected (some on, some off). 'a' turns all 7 ON, second 'a' turns all 7 OFF, Enter confirms.
  rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" 'aa\n' >/dev/null || rc=$?
  assert_eq "0" "$rc" "PTY run 2 exits 0"
  [[ ! -e "$CASE_HOME/.gemini/config/skills/arquitecto-sprint" ]] || return 1
  [[ ! -e "$CASE_HOME/.claude/skills/arquitecto-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  grep -Fq '"hub_mode": "dev-link"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status >/dev/null || return 1
}

test_tui_custom_dir_prompt_validation_and_persistence() {
  # GIVEN an interactive PTY session entering an invalid custom dir then a valid ~/my-skills custom dir
  # WHEN running PTY 1 (c -> invalid -> c -> ~/my-skills -> Enter) then PTY 2 (Enter only)
  # THEN invalid path is rejected inline without aborting, ~/my-skills is linked, and PTY 2 persists it
  # WHY inline custom-dir validation must keep the TUI alive and persist custom dirs in manifest
  local out rc=0
  out="$(
    {
      printf '%b' "c${REPO_ROOT}/bad\n"
      sleep 0.2
      printf '%b' "c~/my-skills\n"
      sleep 0.2
      printf '\n'
      sleep 0.2
    } | env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" TERM="xterm-256color" LC_ALL=C script -qefc "$INSTALLER" /dev/null
  )" || rc=$?
  assert_eq "0" "$rc" "PTY custom-dir exits 0"
  grep -Fq "cannot overlap repository root" <<< "$out" || return 1
  [[ -L "$CASE_HOME/my-skills/arquitecto-sprint" ]] || return 1
  grep -Fq "$CASE_HOME/my-skills/arquitecto-sprint" "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1

  rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" '\n' >/dev/null || rc=$?
  assert_eq "0" "$rc" "PTY run 2 persists custom dir"
  grep -Fq "$CASE_HOME/my-skills/arquitecto-sprint" "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
}

test_tui_dry_run_toggle_skips_writes_and_collision_screen() {
  # GIVEN an unmanaged collision in Hub
  # WHEN launching PTY and pressing 'd' then Enter
  # THEN it prints [DRY-RUN] without showing Screen 2 collisions, exits 0, and writes nothing
  # WHY dry-run mode must never prompt for destructive collision resolution or modify disk
  mkdir -p "$CASE_HOME/.agents/skills/arquitecto-sprint"
  printf 'custom\n' > "$CASE_HOME/.agents/skills/arquitecto-sprint/custom.txt"
  local out rc=0
  out="$(run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" 'd\n')" || rc=$?
  assert_eq "0" "$rc" "PTY dry-run exits 0"
  grep -Fq "[DRY-RUN]" <<< "$out" || return 1
  ! grep -Fq "[r] Replace & adopt" <<< "$out" || return 1
  assert_eq "custom" "$(cat "$CASE_HOME/.agents/skills/arquitecto-sprint/custom.txt")" "collision untouched"
}

test_tui_collision_screen_quit_skip_and_replace() {
  # GIVEN Hub with .git/HEAD, graphify, collision at arquitecto-sprint, and redundant symlink in gemini-cli
  # WHEN testing Screen 2 with \nq (cancel), \ns (skip), and \nr (replace & adopt) in PTY
  # THEN \nq exits 130 with 0 writes; \ns skips collision (exit 0, 0 .bak); \nr replaces, prunes redundant, preserves .git/graphify, status=0
  # WHY Screen 2 must give safe control over collisions without losing user data
  mkdir -p "$CASE_HOME/.agents/skills/.git" "$CASE_HOME/.agents/skills/graphify" "$CASE_HOME/.agents/skills/arquitecto-sprint" "$CASE_HOME/.gemini/skills"
  printf 'head\n' > "$CASE_HOME/.agents/skills/.git/HEAD"
  printf 'third\n' > "$CASE_HOME/.agents/skills/graphify/SKILL.md"
  printf 'keep\n' > "$CASE_HOME/.agents/skills/arquitecto-sprint/keep.txt"
  ln -s "$CASE_HOME/.agents/skills/arquitecto-revisor" "$CASE_HOME/.gemini/skills/arquitecto-revisor"

  local rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" '\nq' >/dev/null 2>&1 || rc=$?
  assert_eq "130" "$rc" "Screen 2 quit exits 130"
  [[ -f "$CASE_HOME/.agents/skills/arquitecto-sprint/keep.txt" ]] || return 1

  rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" '\ns' >/dev/null 2>&1 || rc=$?
  assert_eq "0" "$rc" "Screen 2 skip exits 0"
  [[ -f "$CASE_HOME/.agents/skills/arquitecto-sprint/keep.txt" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/skills/arquitecto-revisor" ]] || return 1
  [[ -z "$(find "$CASE_HOME" -name '*.bak')" ]] || return 1

  rc=0
  run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" '\nr' >/dev/null 2>&1 || rc=$?
  assert_eq "0" "$rc" "Screen 2 replace exits 0"
  [[ ! -e "$CASE_HOME/.agents/skills/arquitecto-sprint/keep.txt" ]] || return 1
  [[ ! -L "$CASE_HOME/.gemini/skills/arquitecto-revisor" ]] || return 1
  assert_eq "head" "$(cat "$CASE_HOME/.agents/skills/.git/HEAD")" ".git preserved"
  assert_eq "third" "$(cat "$CASE_HOME/.agents/skills/graphify/SKILL.md")" "graphify preserved"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status >/dev/null || return 1
}

test_tui_cancel_keys_esc_eof_and_sigint_exit_130() {
  # GIVEN an interactive TUI in PTY
  # WHEN cancelling via 'q', isolated ESC (\033), Ctrl-D/EOF (\x04), and SIGINT
  # THEN all 4 exit 130, restore cursor (\033[?25h), and leave HOME completely untouched
  # WHY cancelling or interrupting TUI must restore terminal state and never write to disk
  local key out rc
  for key in 'q' '\033' '\x04'; do
    rc=0
    out="$(run_in_pty "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "xterm-256color" "$key" 2>&1)" || rc=$?
    assert_eq "130" "$rc" "cancel key ($key) exits 130"
    grep -Fq $'\033[?25h' <<< "$out" || return 1
    assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "zero writes on cancel ($key)"
  done

  # SIGINT on waiting TUI inside PTY
  local fifo="$TMP_BASE/pty_fifo.$$"
  local pty_out="$TMP_BASE/pty_sigint.out"
  mkfifo "$fifo"
  env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" TERM="xterm-256color" LC_ALL=C \
    script -qefc "$INSTALLER" /dev/null <"$fifo" >"$pty_out" 2>&1 &
  local spid=$!
  exec 3>"$fifo"
  sleep 0.3
  pkill -INT -P "$spid" 2>/dev/null || kill -INT "$spid" 2>/dev/null || true
  exec 3>&-
  rc=0
  wait "$spid" || rc=$?
  rm -f "$fifo"
  assert_eq "130" "$rc" "SIGINT in PTY exits 130"
  grep -Fq $'\033[?25h' "$pty_out" || return 1
  assert_eq "" "$(find "$CASE_HOME" -mindepth 1)" "zero writes on SIGINT"
}

test_e2e_git_clone_interactive_install_under_two_minutes() {
  # GIVEN an isolated git snapshot of the current working tree and realistic Linux tool markers
  # WHEN cloning the snapshot, running cd "$WORK_CLONE" && ./install.sh in PTY (Enter), and running status
  # THEN clone + interactive install + status complete in < 120s (flow check, not micro-benchmark) with healthy Hub/agy
  # WHY Quick Start must work end-to-end under 2 minutes on a fresh clone without global git config
  local snap_origin work_clone
  snap_origin="$(mktemp -d "$TMP_BASE/snap_origin.XXXXXX")"
  work_clone="$(mktemp -d "$TMP_BASE/work_clone.XXXXXX")"

  cp "$REPO_ROOT/install.sh" "$snap_origin/install.sh"
  chmod 0755 "$snap_origin/install.sh"
  cp "$REPO_ROOT/README.md" "$snap_origin/README.md"
  cp "$REPO_ROOT/LICENSE" "$snap_origin/LICENSE"
  cp "$REPO_ROOT/.gitignore" "$snap_origin/.gitignore"
  cp -r "$REPO_ROOT/skills" "$snap_origin/skills"
  cp -r "$REPO_ROOT/tests" "$snap_origin/tests"

  env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" LC_ALL=C git init -q "$snap_origin"
  env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" LC_ALL=C git -C "$snap_origin" add .
  env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" LC_ALL=C \
    git -C "$snap_origin" -c user.name="test" -c user.email="test@example.invalid" -c commit.gpgsign=false \
    commit -qm "working tree snapshot"

  mkdir -p "$CASE_HOME/.gemini/antigravity-cli" "$CASE_HOME/.config/opencode" "$CASE_HOME/.pi/agent"

  local start_ts elapsed out rc=0
  start_ts="$(date +%s)"

  env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" LC_ALL=C git clone -q "$snap_origin" "$work_clone"
  grep -Fq "./tests/test_install.sh" "$work_clone/README.md" || return 1

  local work_q
  printf -v work_q '%q' "$work_clone"
  out="$(printf '\n' | env -i HOME="$CASE_HOME" PATH="$MOCK_BIN:/usr/bin:/bin" TERM="xterm-256color" LC_ALL=C \
    script -qefc "cd $work_q && ./install.sh" /dev/null)" || rc=$?
  assert_eq "0" "$rc" "cloned PTY install exits 0"

  local status_out
  status_out="$(run_installer_in_env "$work_clone/install.sh" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status)"
  grep -Fq "OK: status healthy." <<< "$status_out" || return 1

  elapsed=$(( $(date +%s) - start_ts ))
  (( elapsed < 120 )) || return 1

  local slug
  for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
    [[ -d "$CASE_HOME/.agents/skills/$slug" ]] || return 1
    [[ -L "$CASE_HOME/.gemini/config/skills/$slug" ]] || return 1
  done
}

test_readme_synchronized_with_installer_cli_and_no_interim_notes() {
  # GIVEN README.md and the output of install.sh --help
  # WHEN auditing subcommands, flags, 10 catalog slugs, exit 130, 4 test scripts, and absence of interim notes
  # THEN every CLI contract item is documented in README.md and zero interim installation notes remain
  # WHY README.md must stay strictly synchronized with install.sh --help and repository test suites
  local readme="$REPO_ROOT/README.md"
  local help_out
  help_out="$(run_installer_in_env "$INSTALLER" "" "/usr/bin:/bin" --help)"

  local tok
  for tok in \
    install status doctor uninstall \
    --all --tools --custom-dir --dev-link --force --dry-run --yes --help \
    130 '~/.agents/skills' '.skills-agents.json' \
    './tests/validate_skills.sh' './tests/test_validate_skills.sh' \
    './tests/test_triad_skills.sh' './tests/test_install.sh'; do
    grep -Fq -- "$tok" "$readme" || { printf 'Missing in README.md: %s\n' "$tok" >&2; return 1; }
  done

  local slug
  while IFS= read -r slug; do
    [[ -z "$slug" ]] && continue
    grep -Fq -- "$slug" "$readme" || { printf 'Missing tool slug in README.md: %s\n' "$slug" >&2; return 1; }
  done < <(awk '/^Supported tools:/{f=1;next} /^Exit codes:/{f=0} f && NF {print $1}' <<< "$help_out")

  ! grep -Eq 'Manual Installation \(Interim\)|Until the interactive|cp -r skills/\*' "$readme" || return 1
}

test_shared_destination_selection_and_idempotency() {
  # GIVEN App and CLI markers and the three supported selection forms
  # WHEN installing with --tools antigravity-app, --tools agy, and --tools antigravity-app,agy twice each
  # THEN every form links the same slugs once in ~/.gemini/config/skills without runtime dirs or duplicates
  # WHY App and CLI share one global destination and selection order must not duplicate it
  local sel slug rc
  for sel in "antigravity-app" "agy" "antigravity-app,agy"; do
    setup_case_env
    mkdir -p "$CASE_HOME/.gemini/antigravity" "$CASE_HOME/.gemini/antigravity-cli"
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools "$sel" >/dev/null
    for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
      [[ -L "$CASE_HOME/.gemini/config/skills/$slug" ]] || return 1
      [[ ! -e "$CASE_HOME/.gemini/antigravity/skills" ]] || return 1
      [[ ! -e "$CASE_HOME/.gemini/antigravity-cli/skills" ]] || return 1
      [[ "$(grep -Fc "$CASE_HOME/.gemini/config/skills/$slug" "$CASE_HOME/.agents/skills/.skills-agents.json")" -eq 1 ]] || return 1
    done

    rc=0
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools "$sel" >/dev/null || rc=$?
    assert_eq "0" "$rc" "idempotent reinstall ($sel)"
    for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
      [[ "$(grep -Fc "$CASE_HOME/.gemini/config/skills/$slug" "$CASE_HOME/.agents/skills/.skills-agents.json")" -eq 1 ]] || return 1
    done
  done
}

test_preserves_third_party_and_config_in_global_destination() {
  # GIVEN a preexisting third-party skill and config.json in ~/.gemini/config plus App/CLI markers
  # WHEN installing with --all, reinstalling with --all --force, then uninstalling
  # THEN the third-party skill and config.json survive while managed links are created and removed
  # WHY the shared global destination may hold user data and must never be deleted or overwritten
  mkdir -p \
    "$CASE_HOME/.gemini/antigravity" \
    "$CASE_HOME/.gemini/antigravity-cli" \
    "$CASE_HOME/.gemini/config/skills/third-party-skill"
  printf 'third-party\n' > "$CASE_HOME/.gemini/config/skills/third-party-skill/SKILL.md"
  printf '{"theme":"dark"}\n' > "$CASE_HOME/.gemini/config/config.json"

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all >/dev/null
  local slug
  for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
    [[ -L "$CASE_HOME/.gemini/config/skills/$slug" ]] || return 1
  done
  assert_eq "third-party" "$(cat "$CASE_HOME/.gemini/config/skills/third-party-skill/SKILL.md")" "third-party preserved on install"
  assert_eq '{"theme":"dark"}' "$(cat "$CASE_HOME/.gemini/config/config.json")" "config.json preserved on install"

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all --force >/dev/null 2>&1
  assert_eq "third-party" "$(cat "$CASE_HOME/.gemini/config/skills/third-party-skill/SKILL.md")" "third-party preserved under --force"
  assert_eq '{"theme":"dark"}' "$(cat "$CASE_HOME/.gemini/config/config.json")" "config.json preserved under --force"

  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null
  for slug in arquitecto-sprint arquitecto-revisor ingeniero-sprint; do
    [[ ! -e "$CASE_HOME/.gemini/config/skills/$slug" ]] || return 1
  done
  assert_eq "third-party" "$(cat "$CASE_HOME/.gemini/config/skills/third-party-skill/SKILL.md")" "third-party preserved on uninstall"
  assert_eq '{"theme":"dark"}' "$(cat "$CASE_HOME/.gemini/config/config.json")" "config.json preserved on uninstall"
  [[ -d "$CASE_HOME/.gemini/config/skills" ]] || return 1

  # An installer-created destination with no user files is fully removed on uninstall
  setup_case_env
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools antigravity-app >/dev/null
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" uninstall >/dev/null
  [[ ! -e "$CASE_HOME/.gemini/config" ]] || return 1
}

test_optional_memory_flags_require_with_memory_and_no_prompt() {
  # GIVEN --configure-mcp or --with-zmem-alias without --with-memory
  # WHEN install runs
  # THEN each exits 2 with a clear message and writes nothing
  # WHY the opt-in sub-flags must not silently enable memory
  local out="$TMP_BASE/flags_out" err="$TMP_BASE/flags_err" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all --configure-mcp >"$out" 2>"$err" || rc=$?
  assert_eq "2" "$rc" "--configure-mcp requires --with-memory"
  grep -Fq -- "--configure-mcp requires --with-memory" "$err" || return 1
  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all --with-zmem-alias >"$out" 2>"$err" || rc=$?
  assert_eq "2" "$rc" "--with-zmem-alias requires --with-memory"
  grep -Fq -- "--with-zmem-alias requires --with-memory" "$err" || return 1
  [[ ! -e "$CASE_HOME/.agents" ]] || return 1

  # GIVEN a normal non-TUI install
  # WHEN it runs
  # THEN it never shows the optional-memory prompt
  # WHY the post-TUI prompt must stay out of non-interactive installs
  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "plain install exits 0"
  ! grep -Fq "Install optional skills-memory" "$out" || return 1
  ! grep -Fq "Install optional skills-memory" "$err" || return 1
}

test_optional_memory_degrades_without_go() {
  # GIVEN --with-memory with an isolated PATH that has no go
  # WHEN install runs
  # THEN skills install correctly, Go is reported missing and the exit is 0
  # WHY optional memory must never break a healthy skills install (RF-06)
  local iso="$TMP_BASE/iso-nogo" out="$TMP_BASE/nogo_out" err="$TMP_BASE/nogo_err" rc=0
  make_isolated_path "$iso"
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$iso" --all --with-memory >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "with-memory without go degrades to 0"
  grep -Fq "go is not installed or not in PATH" "$err" || return 1
  grep -Fq "Optional skills-memory installation failed/skipped" "$err" || return 1
  [[ -d "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
}

test_optional_memory_success_with_go_mock() {
  # GIVEN a go mock, SHELL=bash and a temporary BIN_DIR
  # WHEN --with-memory --configure-mcp --with-zmem-alias runs
  # THEN the stub binary is installed, setup-mcp is invoked with --bin-path and zmem is written
  # WHY the opt-in chain must share BIN_DIR and wire MCP + alias end-to-end
  install_go_mock "$MOCK_BIN"
  local bin_dir="$TMP_BASE/opt-bin" out="$TMP_BASE/success_out" err="$TMP_BASE/success_err" rc=0
  run_installer_in_env_full "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$bin_dir" \
    --all --with-memory --configure-mcp --with-zmem-alias >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "opt-in memory install exits 0"
  [[ -x "$bin_dir/skills-memory" ]] || return 1
  [[ -d "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  [[ -f "$CASE_HOME/setup-mcp.log" ]] || return 1
  grep -Fq -- "--role human setup-mcp --bin-path $bin_dir/skills-memory" "$CASE_HOME/setup-mcp.log" || return 1
  grep -Fq "# >>> skills-agents zmem >>>" "$CASE_HOME/.bashrc" || return 1
  grep -Fq "zmem()" "$CASE_HOME/.bashrc" || return 1
}

test_optional_memory_dry_run_without_binary() {
  # GIVEN --dry-run --with-memory --configure-mcp --with-zmem-alias and no prior binary
  # WHEN install runs
  # THEN it previews setup-mcp/templates and the zmem block without building or writing
  # WHY dry-run must not compile, configure MCPs or touch the rc
  install_go_mock "$MOCK_BIN"
  local bin_dir="$TMP_BASE/dry-bin" out="$TMP_BASE/dry_out" err="$TMP_BASE/dry_err" rc=0
  run_installer_in_env_full "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$bin_dir" \
    --all --dry-run --with-memory --configure-mcp --with-zmem-alias >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "opt-in dry-run exits 0"
  grep -Fq "[DRY-RUN] setup-mcp will run after a real install" "$out" || return 1
  grep -Fq "opencode-mcp.json" "$out" || return 1
  [[ ! -e "$bin_dir/skills-memory" ]] || return 1
  [[ ! -e "$CASE_HOME/.bashrc" ]] || return 1
}

test_uninstall_cleans_zmem_alias_before_early_return() {
  # GIVEN a zmem block in .bashrc and no managed skills (early-return path)
  # WHEN uninstall runs
  # THEN the block is removed, user content survives and it exits 0
  # WHY zmem cleanup must run even when "Nothing to uninstall" is reported (I2)
  cat > "$CASE_HOME/.bashrc" <<'EOF'
user-line
# >>> skills-agents zmem >>>
zmem() { '/old/path' "$@"; }
# <<< skills-agents zmem <<<
after-line
EOF
  local out="$TMP_BASE/un_out" err="$TMP_BASE/un_err" rc=0
  run_installer_in_env_shell "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" uninstall >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "uninstall with leftover zmem exits 0"
  grep -Fq "Nothing to uninstall (already clean)." "$out" || return 1
  [[ "$(cat "$CASE_HOME/.bashrc")" == $'user-line\nafter-line' ]] || return 1
}

test_tui_prompt_optional_memory_degrades_without_go() {
  # GIVEN a real PTY install that answers yes to optional memory (no go available)
  # WHEN the post-TUI prompt asks after a real TUI install
  # THEN it degrades cleanly to exit 0 with a warning
  # WHY the prompt must work after canonical-mode restore and never crash under set -u (I1/M1)
  mkdir -p "$CASE_HOME/.gemini/antigravity"
  local iso="$TMP_BASE/iso-tui-nogo" out="" rc=0
  make_isolated_path "$iso"
  out="$(run_in_pty "$INSTALLER" "$CASE_HOME" "$iso" "xterm-256color" '\ny\nn\nn\n')" || rc=$?
  assert_eq "0" "$rc" "PTY prompt degrades to 0"
  grep -Fq "Install optional skills-memory binary" <<< "$out" || return 1
  grep -Fq "Optional skills-memory installation failed/skipped" <<< "$out" || return 1
}

test_with_remote_flag_requires_with_remote() {
  # GIVEN --with-zpoller-alias without --with-remote
  # WHEN install/status run
  # THEN it exits 2 (flag dependency) and writes nothing
  # WHY the zpoller alias must not be silently enabled without the remote flow
  local out="$TMP_BASE/wr_out" err="$TMP_BASE/wr_err" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --all --with-zpoller-alias >"$out" 2>"$err" || rc=$?
  assert_eq "2" "$rc" "with-zpoller-alias requires with-remote"
  grep -Fq -- "--with-zpoller-alias requires --with-remote" "$err" || return 1
  [[ ! -e "$CASE_HOME/.agents" ]] || return 1
  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" status --with-remote >"$out" 2>"$err" || rc=$?
  assert_eq "2" "$rc" "status rejects remote flags"
}

test_with_remote_alias_degrades_without_gh() {
  # GIVEN --with-remote --with-zpoller-alias and an isolated PATH without gh/systemd
  # WHEN install runs
  # THEN skills install, the zpoller alias IS installed and gh absence is only a warning (exit 0)
  # WHY O2: the alias must not depend on gh; the workflow degrades
  local iso="$TMP_BASE/iso-remote-nogh" out="$TMP_BASE/rn_out" err="$TMP_BASE/rn_err" rc=0
  make_isolated_path "$iso"
  run_installer_in_env_shell "$INSTALLER" "$CASE_HOME" "$iso" "/bin/bash" --all --with-remote --with-zpoller-alias >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "remote without gh degrades to 0"
  [[ -d "$CASE_HOME/.agents/skills/arquitecto-sprint" ]] || return 1
  grep -Fq "# >>> skills-agents zpoller >>>" "$CASE_HOME/.bashrc" || return 1
  grep -Fq "zpoller() {" "$CASE_HOME/.bashrc" || return 1
  grep -Fq "remote/zpoller.sh" "$CASE_HOME/.bashrc" || return 1
  grep -Fq "'gh' CLI not found" "$err" || return 1
}

test_with_remote_without_alias_and_dry_run() {
  # GIVEN --with-remote without the alias flag, then --dry-run with the alias
  # WHEN install runs
  # THEN no alias is written, and dry-run previews remote.conf without touching the rc
  # WHY M4: --with-remote is useful without the shell function; dry-run stays read-only
  local iso="$TMP_BASE/iso-remote-noalias" out="$TMP_BASE/rna_out" err="$TMP_BASE/rna_err" rc=0
  make_isolated_path "$iso"
  run_installer_in_env_shell "$INSTALLER" "$CASE_HOME" "$iso" "/bin/bash" --all --with-remote >"$out" 2>"$err" || rc=$?
  assert_eq "0" "$rc" "with-remote no alias rc"
  [[ ! -e "$CASE_HOME/.bashrc" ]] || return 1
  grep -Fq "'gh' CLI not found" "$err" || return 1

  install_remote_mocks "$MOCK_BIN"
  local xdg="$CASE_HOME/.config"
  rc=0
  run_installer_in_env_remote "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$xdg" \
    --all --dry-run --with-remote --with-zpoller-alias >"$out" 2>"$err" < /dev/null || rc=$?
  assert_eq "0" "$rc" "remote dry-run rc"
  [[ ! -e "$CASE_HOME/.bashrc" ]] || return 1
  [[ ! -f "$xdg/skills-agents/remote.conf" ]] || return 1
  grep -Fq "[DRY-RUN] remote.conf not found" "$out" || return 1
}

test_with_remote_full_with_mocks() {
  # GIVEN gh+systemctl mocks and no remote.conf, then a valid remote.conf
  # WHEN install --with-remote --with-zpoller-alias runs non-interactively
  # THEN it installs the alias, instructs zpoller config and validates the existing config
  # WHY O3: bootstrap is a single guided step, never invented config
  install_remote_mocks "$MOCK_BIN"
  local xdg="$CASE_HOME/.config" out="$TMP_BASE/rf_out" err="$TMP_BASE/rf_err" rc=0
  run_installer_in_env_remote "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$xdg" \
    --all --with-remote --with-zpoller-alias >"$out" 2>"$err" < /dev/null || rc=$?
  assert_eq "0" "$rc" "remote full rc"
  grep -Fq "# >>> skills-agents zpoller >>>" "$CASE_HOME/.bashrc" || return 1
  grep -Fq "[INFO] remote.conf not found" "$out" || return 1
  [[ ! -f "$xdg/skills-agents/remote.conf" ]] || return 1
  grep -Fq "gh auth status" "$CASE_HOME/remote-calls.log" || return 1

  mkdir -p "$xdg/skills-agents"
  printf 'REMOTE_REPOS=acme/demo\n' > "$xdg/skills-agents/remote.conf"
  rc=0
  run_installer_in_env_remote "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$xdg" \
    --all --with-remote --with-zpoller-alias >"$out" 2>"$err" < /dev/null || rc=$?
  assert_eq "0" "$rc" "remote full with existing config rc"
  ! grep -Fq "failed validation" "$err" || return 1
}

test_uninstall_cleans_zpoller_preserving_remote_state() {
  # GIVEN a zpoller block plus remote.conf and a timer unit
  # WHEN uninstall runs (and then a dry-run)
  # THEN the alias block is removed while remote.conf/units stay intact
  # WHY I3: cleanup must be additive-safe and never delete remote state
  local xdg cfg timer
  xdg="$CASE_HOME/.config"
  cfg="$xdg/skills-agents/remote.conf"
  timer="$xdg/systemd/user/skills-remote-poller.timer"
  mkdir -p "$(dirname -- "$cfg")" "$(dirname -- "$timer")"
  printf 'REMOTE_REPOS=acme/demo\n' > "$cfg"
  printf 'unit\n' > "$timer"
  cat > "$CASE_HOME/.bashrc" <<'EOF'
user-line
# >>> skills-agents zpoller >>>
zpoller() { '/old' "$@" ; }
# <<< skills-agents zpoller <<<
after-line
EOF
  local h1 h2 out="$TMP_BASE/ru_out" err="$TMP_BASE/ru_err" rc=0
  h1="$(sha256sum "$cfg" "$timer")"
  run_installer_in_env_remote "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$xdg" uninstall >"$out" 2>"$err" </dev/null || rc=$?
  assert_eq "0" "$rc" "uninstall zpoller rc"
  local content
  content="$(cat "$CASE_HOME/.bashrc")"
  [[ "$content" == *"user-line"* ]] || return 1
  [[ "$content" == *"after-line"* ]] || return 1
  [[ "$content" != *"skills-agents zpoller"* ]] || return 1
  h2="$(sha256sum "$cfg" "$timer")"
  assert_eq "$h1" "$h2" "remote.conf/units preserved"

  cat >> "$CASE_HOME/.bashrc" <<'EOF'
# >>> skills-agents zpoller >>>
zpoller() { '/old' "$@" ; }
# <<< skills-agents zpoller <<<
EOF
  rc=0
  run_installer_in_env_remote "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "/bin/bash" "$xdg" uninstall --dry-run >"$out" 2>"$err" </dev/null || rc=$?
  assert_eq "0" "$rc" "uninstall dry-run rc"
  grep -Fq "# >>> skills-agents zpoller >>>" "$CASE_HOME/.bashrc" || return 1
}

test_tui_remote_prompt_after_memory() {
  # GIVEN a PTY install answering yes to memory then yes to the remote prompt
  # WHEN prompts run after the TUI (no go, no gh available)
  # THEN memory degrades, the remote prompt appears, and gh absence warns (exit 0)
  # WHY O1/O3: prompt order is memory → remote and both are EOF/set-e safe
  mkdir -p "$CASE_HOME/.gemini/antigravity"
  local iso="$TMP_BASE/iso-remote-tui" out rc=0
  make_isolated_path "$iso"
  out="$(run_in_pty "$INSTALLER" "$CASE_HOME" "$iso" "xterm-256color" '\ny\nn\nn\ny\nn\n')" || rc=$?
  assert_eq "0" "$rc" "TUI remote prompt degrades to 0"
  grep -Fq "Install optional skills-memory binary" <<< "$out" || return 1
  grep -Fq "Configure optional remote workflow" <<< "$out" || return 1
  grep -Fq "'gh' CLI not found" <<< "$out" || return 1
}

run_test test_optional_memory_flags_require_with_memory_and_no_prompt
run_test test_with_remote_flag_requires_with_remote
run_test test_with_remote_alias_degrades_without_gh
run_test test_with_remote_without_alias_and_dry_run
run_test test_with_remote_full_with_mocks
run_test test_uninstall_cleans_zpoller_preserving_remote_state
run_test test_tui_remote_prompt_after_memory
run_test test_optional_memory_degrades_without_go
run_test test_optional_memory_success_with_go_mock
run_test test_optional_memory_dry_run_without_binary
run_test test_uninstall_cleans_zmem_alias_before_early_return
run_test test_tui_prompt_optional_memory_degrades_without_go
run_test test_help_prioritized_before_home_validation
run_test test_no_targets_vs_dry_run_default_all
run_test test_invalid_cli_flags_tools_and_subcommand_guards
run_test test_custom_dir_boundary_guards
run_test test_repo_fixture_without_valid_skills_exits_1
run_test test_default_copy_and_catalog_matrix
run_test test_shared_destination_selection_and_idempotency
run_test test_preserves_third_party_and_config_in_global_destination
run_test test_dev_link_and_mode_transitions_no_nested_links
run_test test_owned_copy_updates_on_repo_change
run_test test_declarative_pruning_on_skill_rename_and_tool_change
run_test test_collision_skip_warn_and_hub_link_invariant
run_test test_force_replaces_collisions_preserving_git_and_third_party
run_test test_hub_native_redundant_symlink_pruning_predicate
run_test test_json_escaping_and_corrupt_manifest_guard
run_test test_inference_on_install_when_manifest_deleted
run_test test_orphan_ephemeral_sweep_and_dry_run_immunity
run_test test_gentle_ai_hook_three_branches
run_test test_status_and_doctor_healthy_copy_and_dev_link
run_test test_status_strictly_read_only_on_uninstalled_corrupt_and_orphans
run_test test_status_detects_stale_copy_broken_links_orphans_and_collisions
run_test test_status_detects_hub_native_duplicates_and_force_remediation
run_test test_uninstall_zero_traces_on_clean_home
run_test test_uninstall_preserves_git_third_party_and_refreshes_preexisting_atl
run_test test_uninstall_dry_run_and_non_symlink_protection
run_test test_inference_status_and_uninstall_when_manifest_deleted
run_test test_inference_uninstall_protects_diverged_copy_until_force
run_test test_corrupt_manifest_blocks_uninstall_until_force
run_test test_status_inferred_count_and_condition_5a_precision
run_test test_tui_guards_non_tty_empty_term_and_dumb_term
run_test test_tui_autodetect_enter_fast_path_and_hub_native_info
run_test test_tui_navigation_mode_switch_reinstall_memory_and_zero_symlinks
run_test test_tui_custom_dir_prompt_validation_and_persistence
run_test test_tui_dry_run_toggle_skips_writes_and_collision_screen
run_test test_tui_collision_screen_quit_skip_and_replace
run_test test_tui_cancel_keys_esc_eof_and_sigint_exit_130
run_test test_e2e_git_clone_interactive_install_under_two_minutes
run_test test_readme_synchronized_with_installer_cli_and_no_interim_notes

if [[ "$TESTS_FAILED" -eq 0 ]]; then
  printf 'OK: all %d installer test(s) passed.\n' "$TESTS_RUN"
  exit 0
fi

printf 'FAILED: %d of %d installer test(s) failed.\n' "$TESTS_FAILED" "$TESTS_RUN" >&2
exit 1
