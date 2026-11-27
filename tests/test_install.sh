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
CASE_SEQ=0
CASE_HOME=""
MOCK_BIN=""

setup_case_env() {
  CASE_SEQ=$((CASE_SEQ + 1))
  local base="$TMP_BASE/case_$CASE_SEQ"
  CASE_HOME="$base/home"
  MOCK_BIN="$base/mock_bin"
  mkdir -p "$CASE_HOME" "$MOCK_BIN"
}

clone_repo_fixture() {
  local dest="$TMP_BASE/repo_fixture_$CASE_SEQ"
  mkdir -p "$dest"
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
  ( "$fn" ) || rc=$?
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

test_invalid_cli_flags_tools_and_ms1_stubs() {
  # GIVEN invalid flags, malformed --tools CSVs, and MS2 subcommands
  # WHEN invoking install.sh with each invalid input
  # THEN every invocation exits 2 with diagnostic output on stderr
  # WHY strict CLI parsing prevents silent misconfiguration and guards MS2 stubs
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

  local sub
  for sub in status doctor uninstall; do
    rc=0
    run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" "$sub" >/dev/null 2>"$err" || rc=$?
    assert_eq "2" "$rc" "stub $sub"
    grep -Fq "Sprint 004 MS2" "$err" || return 1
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
  local fx="$TMP_BASE/no_skills_$CASE_SEQ"
  mkdir -p "$fx"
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
  # THEN 3 real copies are created in Hub, 9 symlinks in symlink tools, 0 in hub-native tools, and valid manifest
  # WHY catalog strategy must separate symlink tools from hub-native tools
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
    [[ -L "$CASE_HOME/.gemini/antigravity-cli/skills/$slug" ]] || return 1
    [[ -L "$CASE_HOME/.gemini/antigravity/skills/$slug" ]] || return 1
    [[ -L "$CASE_HOME/.codeium/windsurf/skills/$slug" ]] || return 1
    [[ ! -e "$CASE_HOME/.config/opencode/skills" ]] || return 1
    [[ ! -e "$CASE_HOME/.pi/agent/skills" ]] || return 1
    [[ ! -e "$CASE_HOME/.gemini/skills/$slug" ]] || return 1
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
  [[ ! -L "$CASE_HOME/.gemini/antigravity-cli/skills/ingeniero-sprint" ]] || return 1
  [[ ! -L "$CASE_HOME/.claude/skills/arquitecto-sprint" ]] || return 1
  [[ -d "$CASE_HOME/.agents/skills/builder-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/antigravity-cli/skills/builder-sprint" ]] || return 1
  grep -Fq '"builder-sprint"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
  ! grep -Fq '"ingeniero-sprint"' "$CASE_HOME/.agents/skills/.skills-agents.json" || return 1
}

test_collision_skip_warn_and_hub_link_invariant() {
  # GIVEN unmanaged collisions in Hub (arquitecto-sprint) and agy (ingeniero-sprint)
  # WHEN running install --tools agy without --force
  # THEN collisions are skipped with [WARN], zero .bak created, agy/arquitecto-sprint is omitted, and arquitecto-revisor is linked
  # WHY tool_links must never point to unmanaged Hub entries and unmanaged files must never be overwritten without --force
  mkdir -p "$CASE_HOME/.agents/skills/arquitecto-sprint" "$CASE_HOME/.gemini/antigravity-cli/skills/ingeniero-sprint"
  printf 'custom-hub' > "$CASE_HOME/.agents/skills/arquitecto-sprint/custom.txt"
  printf 'custom-tool' > "$CASE_HOME/.gemini/antigravity-cli/skills/ingeniero-sprint/custom.txt"

  local err="$TMP_BASE/t10_err" rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "collision without --force exits 0"
  grep -Fq "[WARN] Collision at $CASE_HOME/.agents/skills/arquitecto-sprint" "$err" || return 1
  grep -Fq "[WARN] Collision at $CASE_HOME/.gemini/antigravity-cli/skills/ingeniero-sprint" "$err" || return 1
  [[ -f "$CASE_HOME/.agents/skills/arquitecto-sprint/custom.txt" ]] || return 1
  [[ -f "$CASE_HOME/.gemini/antigravity-cli/skills/ingeniero-sprint/custom.txt" ]] || return 1
  [[ ! -e "$CASE_HOME/.gemini/antigravity-cli/skills/arquitecto-sprint" ]] || return 1
  [[ -L "$CASE_HOME/.gemini/antigravity-cli/skills/arquitecto-revisor" ]] || return 1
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
  local special_dir="$TMP_BASE/special_${CASE_SEQ}/dir \"with\" \\slash and space"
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
  grep -Fq "$CASE_HOME/.gemini/antigravity-cli/skills/arquitecto-sprint" "$m" || return 1

  # Also verify --dev-link inference when manifest is deleted (C1 regression guard)
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null
  rm -f -- "$m"
  rc=0
  run_installer_in_env "$INSTALLER" "$CASE_HOME" "$MOCK_BIN:/usr/bin:/bin" --tools agy --dev-link >/dev/null 2>"$err" || rc=$?
  assert_eq "0" "$rc" "dev-link inference install exits 0"
  ! grep -Fq "Collision" "$err" || return 1
  [[ -f "$m" ]] || return 1
  grep -Fq '"hub_mode": "dev-link"' "$m" || return 1
  grep -Fq "$CASE_HOME/.gemini/antigravity-cli/skills/arquitecto-sprint" "$m" || return 1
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

run_test test_help_prioritized_before_home_validation
run_test test_no_targets_vs_dry_run_default_all
run_test test_invalid_cli_flags_tools_and_ms1_stubs
run_test test_custom_dir_boundary_guards
run_test test_repo_fixture_without_valid_skills_exits_1
run_test test_default_copy_and_catalog_matrix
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

if [[ "$TESTS_FAILED" -eq 0 ]]; then
  printf 'OK: all %d installer test(s) passed.\n' "$TESTS_RUN"
  exit 0
fi

printf 'FAILED: %d of %d installer test(s) failed.\n' "$TESTS_FAILED" "$TESTS_RUN" >&2
exit 1
