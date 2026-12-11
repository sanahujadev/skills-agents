#!/usr/bin/env bash
# Sociable tests for remote/zpoller.sh config assistant (PDR-017 MS1).
set -euo pipefail
export LC_ALL=C

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd -P)"
ZPOLLER="$REPO_ROOT/remote/zpoller.sh"
# shellcheck source=remote/lib.sh
source "$REPO_ROOT/remote/lib.sh"

TMP="$(mktemp -d)"
cleanup() { rm -rf -- "$TMP"; }
trap cleanup EXIT

TESTS=0
FAIL=0
CASE_DIR=""
CASE_HOME=""
RC=0
OUT=""
ERR=""

new_case() {
  CASE_DIR="$(mktemp -d "$TMP/case.XXXXXX")"
  CASE_HOME="$CASE_DIR/home"
  mkdir -p "$CASE_HOME"
}

run_zp() {
  RC=0
  OUT=""
  ERR=""
  set +e
  env -i HOME="$CASE_HOME" PATH="/usr/bin:/bin" LC_ALL=C "$ZPOLLER" "$@" </dev/null >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

run_guided_input() {
  local input="$1"
  shift
  RC=0
  OUT=""
  ERR=""
  set +e
  printf '%b' "$input" | env -i HOME="$CASE_HOME" PATH="/usr/bin:/bin" LC_ALL=C \
    ZPOLLER_FORCE_INTERACTIVE=1 "$ZPOLLER" "$@" >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

assert_eq() {
  local expected="$1" actual="$2" msg="$3"
  if [[ "$expected" != "$actual" ]]; then
    printf 'FAIL [%s]: expected %q, got %q\n' "$msg" "$expected" "$actual" >&2
    return 1
  fi
  return 0
}

assert_contains() {
  local haystack="$1" needle="$2" msg="$3"
  if [[ "$haystack" != *"$needle"* ]]; then
    printf 'FAIL [%s]: missing %q\n' "$msg" "$needle" >&2
    return 1
  fi
  return 0
}

assert_not_contains() {
  local haystack="$1" needle="$2" msg="$3"
  if [[ "$haystack" == *"$needle"* ]]; then
    printf 'FAIL [%s]: unexpected %q\n' "$msg" "$needle" >&2
    return 1
  fi
  return 0
}

assert_absent() {
  local path="$1" msg="$2"
  if [[ -e "$path" ]]; then
    printf 'FAIL [%s]: expected absent %s\n' "$msg" "$path" >&2
    return 1
  fi
  return 0
}

assert_file_mode() {
  local path="$1" want="$2" msg="$3"
  local mode
  mode="$(stat -c '%a' "$path" 2>/dev/null || printf '?')"
  if [[ "$mode" != "$want" ]]; then
    printf 'FAIL [%s]: mode=%s want=%s\n' "$msg" "$mode" "$want" >&2
    return 1
  fi
  return 0
}

config_valid() {
  ( remote_load_config "$1" ) >/dev/null 2>&1
}

count_backups() {
  local cfg="$1"
  find "$(dirname -- "$cfg")" -maxdepth 1 -name "$(basename -- "$cfg").bak.*" 2>/dev/null | wc -l
}

no_tmp_leftovers() {
  local cfg="$1"
  [[ "$(find "$(dirname -- "$cfg")" -maxdepth 1 -name '.zpoller.*' 2>/dev/null | wc -l)" -eq 0 ]]
}

run_test() {
  local fn="$1"
  TESTS=$((TESTS + 1))
  new_case
  local rc=0
  set +e
  ( set -e; "$fn" )
  rc=$?
  set -e
  if [[ "$rc" -ne 0 ]]; then
    printf 'FAIL [%s] (rc=%d)\n' "$fn" "$rc" >&2
    FAIL=$((FAIL + 1))
  fi
}

test_help_and_reserved_subcommands() {
  # GIVEN zpoller.sh
  # WHEN --help / reserved / unknown subcommands are invoked
  # THEN help exits 0, reserved/unknown exit 2
  # WHY the MS1 skeleton must be discoverable and fail closed
  run_zp --help
  assert_eq "0" "$RC" "help rc"
  assert_contains "$OUT" "config" "help lists config"
  assert_contains "$OUT" "MS2" "help mentions MS2"
  run_zp init
  assert_eq "2" "$RC" "reserved init exits 2"
  run_zp bogus
  assert_eq "2" "$RC" "unknown subcommand exits 2"
  run_zp
  assert_eq "2" "$RC" "no args exits 2"
}

test_scriptable_creation_permissions_and_validation() {
  # GIVEN a temp config path and scriptable flags
  # WHEN config runs
  # THEN it writes a 0600 config that passes remote_load_config with defaults
  # WHY scriptable mode must produce a valid, private config without prompts
  local cfg="$CASE_DIR/remote.conf"
  run_zp config --config "$cfg" --repos acme/demo --trusted-actors acme-team --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "scriptable rc"
  [[ -f "$cfg" ]] || return 1
  assert_file_mode "$cfg" "600" "config mode"
  config_valid "$cfg" || return 1
  assert_contains "$(cat "$cfg")" "REMOTE_REPOS=acme/demo" "repo written"
  assert_contains "$(cat "$cfg")" "TRUSTED_ACTORS=acme-team" "trusted written"
  assert_contains "$(cat "$cfg")" "TURN_TIMEOUT_SEC=300" "default timeout"
  assert_contains "$(cat "$cfg")" "MAX_ENGINEER_RUNS=2" "default max runs"
}

test_preserves_advanced_keys_and_backup() {
  # GIVEN an existing valid config with advanced keys
  # WHEN a scriptable edit changes REMOTE_REPOS
  # THEN a 0600 .bak.<ts>.<4hex> backup is created and advanced keys survive
  # WHY advanced configuration must never be lost on edit (M2/M5)
  local cfg="$CASE_DIR/remote.conf"
  cat > "$cfg" <<'EOF'
REMOTE_REPOS=old/repo
REVIEWER_CMD=opencode run
ENGINEER_CMD=opencode run
ARCHITECT_CMD=opencode run
TURN_TIMEOUT_SEC=300
ENGINEER_TIMEOUT_SEC=600
ARCHITECT_TIMEOUT_SEC=480
MAX_ENGINEER_RUNS=2
AGENT_SANDBOX_CMD=bwrap --ro-bind / /
AGENT_ENV_ALLOWLIST=EXTRA_FLAG
MAX_DIFF_LINES=600
EOF
  chmod 0600 "$cfg"
  run_zp config --config "$cfg" --repos new/repo
  assert_eq "0" "$RC" "edit rc"
  config_valid "$cfg" || return 1
  assert_contains "$(cat "$cfg")" "REMOTE_REPOS=new/repo" "repo updated"
  assert_contains "$(cat "$cfg")" "AGENT_SANDBOX_CMD=bwrap --ro-bind / /" "sandbox preserved"
  assert_contains "$(cat "$cfg")" "AGENT_ENV_ALLOWLIST=EXTRA_FLAG" "env allowlist preserved"
  assert_contains "$(cat "$cfg")" "MAX_DIFF_LINES=600" "max diff preserved"
  assert_eq "1" "$(count_backups "$cfg")" "one backup"
  local backup
  backup="$(find "$(dirname -- "$cfg")" -maxdepth 1 -name "$(basename -- "$cfg").bak.*" | head -n 1)"
  [[ "$backup" =~ \.bak\.[0-9]{8}T[0-9]{6}Z\.[0-9a-f]{4}$ ]] || return 1
  assert_file_mode "$backup" "600" "backup mode"
  assert_contains "$(cat "$backup")" "REMOTE_REPOS=old/repo" "backup has old content"
}

test_guided_mode_via_force_hook() {
  # GIVEN the documented ZPOLLER_FORCE_INTERACTIVE hook and piped answers
  # WHEN no value flags are passed
  # THEN guided mode prompts and writes a valid config
  # WHY canonical guided mode must be testable without a PTY (M1)
  local cfg="$CASE_DIR/guided.conf"
  run_guided_input 'acme/guided\nteam\n\n\n\n\n\n\n\n' config --config "$cfg"
  assert_eq "0" "$RC" "guided rc"
  config_valid "$cfg" || return 1
  assert_contains "$OUT" "REMOTE_REPOS (" "guided prompt shown"
  assert_contains "$(cat "$cfg")" "REMOTE_REPOS=acme/guided" "guided repo"
  assert_contains "$(cat "$cfg")" "TRUSTED_ACTORS=team" "guided trusted"
  assert_contains "$(cat "$cfg")" "REVIEWER_CMD=opencode run" "guided default cmd"
}

test_mixed_mode_is_scriptable() {
  # GIVEN force-interactive plus at least one value flag
  # WHEN config runs
  # THEN it does not prompt and applies the flags
  # WHY M3: any value flag means scriptable mode
  local cfg="$CASE_DIR/mixed.conf"
  run_guided_input 'IGNORED\nIGNORED\n' config --config "$cfg" --repos a/b --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "mixed rc"
  config_valid "$cfg" || return 1
  assert_not_contains "$OUT" "REMOTE_REPOS (" "no prompt in scriptable mode"
  assert_contains "$(cat "$cfg")" "REMOTE_REPOS=a/b" "mixed repo"
}

test_validate_modes_headless() {
  # GIVEN a valid, a missing and a corrupt config
  # WHEN --validate runs with stdin not a TTY
  # THEN valid=0, missing=1 (not created), corrupt=1; validate+value flag=2
  # WHY --validate must work headless before the mode rule (I1/M6)
  local cfg="$CASE_DIR/valid.conf"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "seed valid"

  run_zp config --config "$cfg" --validate
  assert_eq "0" "$RC" "validate valid"
  assert_contains "$OUT" "OK:" "validate ok output"

  local missing="$CASE_DIR/missing.conf"
  run_zp config --config "$missing" --validate
  assert_eq "1" "$RC" "validate missing"
  assert_absent "$missing" "validate missing does not create"

  local corrupt="$CASE_DIR/corrupt.conf"
  printf 'BOGUS_KEY=1\n' > "$corrupt"
  run_zp config --config "$corrupt" --validate
  assert_eq "1" "$RC" "validate corrupt"

  run_zp config --config "$cfg" --validate --repos a/b
  assert_eq "2" "$RC" "validate + value flag exit 2"
}

test_dry_run_headless_and_preview() {
  # GIVEN an existing valid config and a missing target
  # WHEN --dry-run runs with no value flags (headless) or with flags
  # THEN it prints a validated candidate and never writes/backups
  # WHY --dry-run must resolve before the mode rule (I1) and stay read-only
  local cfg="$CASE_DIR/existing.conf"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "seed"
  local before hash
  before="$(cat "$cfg")"
  hash="$(sha256sum "$cfg")"

  run_zp config --config "$cfg" --dry-run
  assert_eq "0" "$RC" "dry-run headless no flags"
  assert_contains "$OUT" "REMOTE_REPOS=acme/demo" "dry-run shows existing"
  assert_eq "$hash" "$(sha256sum "$cfg")" "dry-run never modifies"
  assert_eq "0" "$(count_backups "$cfg")" "dry-run no backup"

  local newcfg="$CASE_DIR/new.conf"
  run_zp config --config "$newcfg" --dry-run --repos a/b --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "dry-run with flags"
  assert_contains "$OUT" "REMOTE_REPOS=a/b" "dry-run shows flags"
  assert_absent "$newcfg" "dry-run does not create"
  [[ "$before" == "$(cat "$cfg")" ]] || return 1
}

test_invalid_value_preserves_previous() {
  # GIVEN an existing valid config
  # WHEN an invalid timeout/repo is applied
  # THEN it exits 1, leaves the file intact, creates no backup and no temp
  # WHY validation must fail closed before touching the destination
  local cfg="$CASE_DIR/valid.conf"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "seed"
  local hash
  hash="$(sha256sum "$cfg")"
  run_zp config --config "$cfg" --turn-timeout 99999
  assert_eq "1" "$RC" "invalid timeout rc"
  assert_contains "$ERR" "out of range" "invalid timeout message"
  assert_eq "$hash" "$(sha256sum "$cfg")" "file intact"
  assert_eq "0" "$(count_backups "$cfg")" "no backup on invalid"
  no_tmp_leftovers "$cfg" || return 1

  run_zp config --config "$cfg" --repos "invalid repo"
  assert_eq "1" "$RC" "invalid repo rc"
  assert_eq "$hash" "$(sha256sum "$cfg")" "file intact after invalid repo"
  assert_eq "0" "$(count_backups "$cfg")" "no backup after invalid repo"
}

test_cli_usage_errors() {
  # GIVEN invalid CLI shapes
  # WHEN config runs
  # THEN each exits 2 and writes no config
  # WHY usage errors must be distinguishable from validation errors
  local cfg="$CASE_DIR/none.conf"
  run_zp config --config "$cfg" --bogus
  assert_eq "2" "$RC" "unknown flag"
  run_zp config --config "$cfg" --repos
  assert_eq "2" "$RC" "missing value"
  run_zp config --config "$cfg"
  assert_eq "2" "$RC" "no tty no flags"
  assert_absent "$cfg" "usage errors create nothing"
}

test_git_slug_suggestion_in_guided_mode() {
  # GIVEN a git repo whose origin is a GitHub URL
  # WHEN guided mode is accepted with an empty repo answer
  # THEN the owner/repo slug is suggested and written
  # WHY M4: bootstrap should derive REMOTE_REPOS when possible
  command -v git >/dev/null 2>&1 || return 0
  local gitdir="$CASE_DIR/repo"
  mkdir -p "$gitdir"
  ( cd "$gitdir" && git init -q && git remote add origin https://github.com/acme/gitdemo.git )
  local cfg="$CASE_DIR/guided.conf"
  set +e
  ( cd "$gitdir" && printf '\n\n\n\n\n\n\n\n\n' | env -i HOME="$CASE_HOME" PATH="/usr/bin:/bin" LC_ALL=C \
      ZPOLLER_FORCE_INTERACTIVE=1 "$ZPOLLER" config --config "$cfg" ) >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  assert_eq "0" "$RC" "git suggestion rc"
  config_valid "$cfg" || return 1
  assert_contains "$(cat "$cfg")" "REMOTE_REPOS=acme/gitdemo" "git slug suggested"
}

test_corrupt_previous_is_reconstructed() {
  # GIVEN an existing corrupt config
  # WHEN scriptable mode runs with valid flags
  # THEN it warns, backs up the old file and writes a valid replacement
  # WHY M3: guided/edit can rebuild, while --validate stays fail-closed
  local cfg="$CASE_DIR/remote.conf"
  printf 'REMOTE_REPOS=\nBOGUS=1\n' > "$cfg"
  run_zp config --config "$cfg" --repos acme/x --reviewer-cmd "opencode run"
  assert_eq "0" "$RC" "corrupt reconstruct rc"
  assert_contains "$ERR" "Existing config is invalid" "corrupt warning"
  config_valid "$cfg" || return 1
  assert_contains "$(cat "$cfg")" "REMOTE_REPOS=acme/x" "rebuilt repo"
  assert_eq "1" "$(count_backups "$cfg")" "corrupt backup"
}

run_test test_help_and_reserved_subcommands
run_test test_scriptable_creation_permissions_and_validation
run_test test_preserves_advanced_keys_and_backup
run_test test_guided_mode_via_force_hook
run_test test_mixed_mode_is_scriptable
run_test test_validate_modes_headless
run_test test_dry_run_headless_and_preview
run_test test_invalid_value_preserves_previous
run_test test_cli_usage_errors
run_test test_git_slug_suggestion_in_guided_mode
run_test test_corrupt_previous_is_reconstructed

if [[ "$FAIL" -eq 0 ]]; then
  printf 'OK: all %d zpoller config test(s) passed.\n' "$TESTS"
  exit 0
fi
printf 'FAILED: %d of %d zpoller config test(s) failed.\n' "$FAIL" "$TESTS" >&2
exit 1
