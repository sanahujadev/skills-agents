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
CASE_MOCK=""
CASE_UNITS=""
RC=0
OUT=""
ERR=""

new_case() {
  CASE_DIR="$(mktemp -d "$TMP/case.XXXXXX")"
  CASE_HOME="$CASE_DIR/home"
  CASE_MOCK="$CASE_DIR/mock"
  CASE_UNITS="$CASE_DIR/units"
  mkdir -p "$CASE_HOME" "$CASE_MOCK"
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

make_remote_mocks() {
  mkdir -p "$CASE_MOCK"
  cat > "$CASE_MOCK/gh" <<'EOF'
#!/bin/bash
echo "gh $*" >> "${HOME:-/tmp}/calls.log"
if [[ -e "${HOME:-/tmp}/gh-fail" ]]; then exit 1; fi
exit 0
EOF
  cat > "$CASE_MOCK/systemctl" <<'EOF'
#!/bin/bash
echo "systemctl $*" >> "${HOME:-/tmp}/calls.log"
if [[ -e "${HOME:-/tmp}/systemctl-fail" ]]; then exit 1; fi
case "$*" in
  *"show "*"-p ActiveState --value"*) echo active ;;
  *"show "*"-p UnitFileState --value"*) echo enabled ;;
  *"show "*"-p LastTriggerUSec --value"*) echo "Mon 2026-12-11 10:00:00 UTC" ;;
  *"show "*"-p NextElapseUSecRealtime --value"*) echo "Mon 2026-12-11 10:10:00 UTC" ;;
esac
exit 0
EOF
  cat > "$CASE_MOCK/journalctl" <<'EOF'
#!/bin/bash
echo "journalctl $*" >> "${HOME:-/tmp}/calls.log"
echo "normal line"
if [[ ! -e "${HOME:-/tmp}/journal-clean" ]]; then
  echo "state:blocked waiting on PR"
  echo "Failed to do something"
fi
exit 0
EOF
  cat > "$CASE_MOCK/loginctl" <<'EOF'
#!/bin/bash
echo "loginctl $*" >> "${HOME:-/tmp}/calls.log"
echo "no"
exit 0
EOF
  chmod 0755 "$CASE_MOCK"/*
}

make_bash_only_path() {
  local dir="$1"
  mkdir -p "$dir"
  ln -sf "$(command -v bash)" "$dir/bash"
  ln -sf "$(command -v dirname)" "$dir/dirname"
}

run_script_mock() {
  local script="$1"
  shift
  RC=0
  OUT=""
  ERR=""
  set +e
  env -i HOME="$CASE_HOME" PATH="$CASE_MOCK:/usr/bin:/bin" \
    ZPOLLER_SYSTEMD_DIR="${ZP_UNITS_OVERRIDE:-$CASE_UNITS}" LC_ALL=C \
    "$script" "$@" </dev/null >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

run_zp_mock() {
  run_script_mock "$ZPOLLER" "$@"
}

run_zp_with_path() {
  local path_val="$1"
  shift
  RC=0
  OUT=""
  ERR=""
  set +e
  env -i HOME="$CASE_HOME" PATH="$path_val" ZPOLLER_SYSTEMD_DIR="$CASE_UNITS" LC_ALL=C \
    "$ZPOLLER" "$@" </dev/null >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

make_poller_fixture() {
  local dir="$CASE_DIR/fixture"
  mkdir -p "$dir/remote"
  cp -- "$ZPOLLER" "$dir/remote/zpoller.sh"
  cp -- "$REPO_ROOT/remote/lib.sh" "$dir/remote/lib.sh"
  cat > "$dir/remote/poller.sh" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "${HOME:-/tmp}/poller.log"
exit 0
EOF
  chmod 0755 "$dir/remote/poller.sh" "$dir/remote/zpoller.sh"
  printf '%s' "$dir/remote/zpoller.sh"
}

make_alias_path() {
  local dir="$1" util
  mkdir -p "$dir"
  for util in bash dirname basename awk grep mktemp mv rm mkdir chmod stat readlink cat; do
    ln -sf "$(command -v "$util")" "$dir/$util"
  done
}

copy_zpoller_fixture() {
  local dest="$1"
  mkdir -p "$dest/remote"
  cp -- "$ZPOLLER" "$dest/remote/zpoller.sh"
  cp -- "$REPO_ROOT/remote/lib.sh" "$dest/remote/lib.sh"
  chmod 0755 "$dest/remote/zpoller.sh"
  printf '%s' "$dest/remote/zpoller.sh"
}

run_script_with_path() {
  local script="$1" path_val="$2" shell_val="$3"
  shift 3
  RC=0
  OUT=""
  ERR=""
  set +e
  env -i HOME="$CASE_HOME" PATH="$path_val" SHELL="$shell_val" LC_ALL=C \
    "$script" "$@" </dev/null >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

count_text() {
  local file="$1" needle="$2"
  if [[ -f "$file" ]]; then
    grep -c -F -- "$needle" "$file" 2>/dev/null || true
  else
    printf '0'
  fi
}

log_contents() {
  local f="$CASE_HOME/calls.log"
  if [[ -f "$f" ]]; then
    cat "$f"
  fi
}

file_contents() {
  local f="$1"
  if [[ -f "$f" ]]; then
    cat "$f"
  fi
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

test_help_and_unknown_subcommands() {
  # GIVEN zpoller.sh
  # WHEN --help / unknown subcommands are invoked
  # THEN help exits 0 and lists the operational subcommands; unknown exits 2
  # WHY the CLI must be discoverable and fail closed
  run_zp --help
  assert_eq "0" "$RC" "help rc"
  assert_contains "$OUT" "config" "help lists config"
  assert_contains "$OUT" "init" "help lists init"
  assert_contains "$OUT" "uninstall" "help lists uninstall"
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

test_init_success_write_units_and_linger() {
  # GIVEN mocks for gh/systemctl/loginctl and a valid config
  # WHEN init --every 10m runs
  # THEN units are written with systemd-safe content, enable/reload run, linger is hinted
  # WHY initialization must produce valid, journald-backed systemd units
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf" service timer calls
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  run_zp_mock init --every 10m --config "$cfg"
  assert_eq "0" "$RC" "init rc"
  service="$CASE_UNITS/skills-remote-poller.service"
  timer="$CASE_UNITS/skills-remote-poller.timer"
  [[ -f "$service" && -f "$timer" ]] || return 1
  assert_file_mode "$service" "644" "service mode"
  assert_file_mode "$timer" "644" "timer mode"
  assert_contains "$(cat "$timer")" "OnUnitActiveSec=10m" "timer interval"
  assert_contains "$(cat "$service")" "WorkingDirectory=$REPO_ROOT" "service WorkingDirectory unquoted"
  assert_not_contains "$(cat "$service")" 'WorkingDirectory="' "WorkingDirectory must not be double-quoted"
  assert_contains "$(cat "$service")" 'Environment="PATH=' "service PATH"
  assert_contains "$(cat "$service")" 'ExecStart="' "service ExecStart"
  assert_contains "$(cat "$service")" '--once --config "' "service config arg"
  assert_contains "$(cat "$service")" "SyslogIdentifier=skills-remote-poller" "syslog id"
  calls="$(log_contents)"
  assert_contains "$calls" "systemctl --user daemon-reload" "daemon-reload called"
  assert_contains "$calls" "systemctl --user enable --now skills-remote-poller.timer" "enable called"
  assert_contains "$OUT" "loginctl enable-linger" "linger hint"
}

test_init_config_path_with_spaces() {
  # GIVEN a remote.conf living under a directory with spaces
  # WHEN init writes the service
  # THEN ExecStart quotes the config path correctly (I1)
  # WHY systemd must survive paths with spaces
  make_remote_mocks
  local dir="$CASE_DIR/dir with spaces" cfg="$CASE_DIR/dir with spaces/remote.conf"
  mkdir -p "$dir"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  run_zp_mock init --config "$cfg"
  assert_eq "0" "$RC" "init spaces rc"
  assert_contains "$(cat "$CASE_UNITS/skills-remote-poller.service")" "--config \"$cfg\"" "quoted config path"
}

test_init_every_and_prechecks() {
  # GIVEN invalid intervals/configs and failing pre-checks
  # WHEN init runs
  # THEN invalid --every exits 2; missing config/gh/systemctl exit 1; nothing is written
  # WHY init must fail fast before touching unit files
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf" timer="$CASE_UNITS/skills-remote-poller.timer"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  local bad
  for bad in 10s 48h abc; do
    run_zp_mock init --every "$bad" --config "$cfg"
    assert_eq "2" "$RC" "every invalid $bad"
    [[ ! -e "$timer" ]] || return 1
  done

  run_zp_mock init --config "$CASE_DIR/missing.conf"
  assert_eq "1" "$RC" "missing config"
  [[ ! -e "$timer" ]] || return 1

  touch "$CASE_HOME/gh-fail"
  run_zp_mock init --config "$cfg"
  assert_eq "1" "$RC" "gh auth failure"
  [[ ! -e "$timer" ]] || return 1
  rm -f "$CASE_HOME/gh-fail"

  touch "$CASE_HOME/systemctl-fail"
  run_zp_mock init --config "$cfg"
  assert_eq "1" "$RC" "systemctl unavailable"
  [[ ! -e "$timer" ]] || return 1
  rm -f "$CASE_HOME/systemctl-fail"

  run_zp_mock init --every 30s --config "$cfg"
  assert_eq "0" "$RC" "every lower bound"
  assert_contains "$(cat "$timer")" "OnUnitActiveSec=30s" "30s interval"
  run_zp_mock init --every 24h --config "$cfg"
  assert_eq "0" "$RC" "every upper bound"
  assert_contains "$(cat "$timer")" "OnUnitActiveSec=24h" "24h interval"
}

test_init_dry_run_and_warnings() {
  # GIVEN init --dry-run with mocks, and an isolated PATH without gh/systemctl
  # WHEN it runs
  # THEN it previews units without writing/enabling, while missing prereqs only warn (M1)
  # WHY dry-run must work on a bare machine to inspect the plan
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  run_zp_mock init --dry-run --every 10m --config "$cfg"
  assert_eq "0" "$RC" "dry-run rc"
  assert_contains "$OUT" "[DRY-RUN] Unit:" "dry-run unit header"
  assert_contains "$OUT" "ExecStart=" "dry-run service content"
  [[ ! -e "$CASE_UNITS/skills-remote-poller.service" ]] || return 1
  assert_not_contains "$(log_contents)" "enable --now" "dry-run does not enable"

  local iso="$CASE_DIR/bash-only"
  make_bash_only_path "$iso"
  run_zp_with_path "$iso" init --dry-run --config "$cfg"
  assert_eq "0" "$RC" "isolated dry-run rc"
  assert_contains "$ERR" "gh missing/not authenticated" "gh warning"
  assert_contains "$ERR" "systemctl --user unavailable" "systemctl warning"
  assert_contains "$OUT" "ExecStart=" "isolated dry-run preview"
}

test_status_without_and_with_init() {
  # GIVEN no units, then initialized units and a valid config
  # WHEN status runs
  # THEN it always exits 0, shows not-initialized or active/last/next + repo summary
  # WHY status must be safe and informative without systemd access
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf" bogus="$CASE_DIR/bogus.conf"
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  printf 'BOGUS=1\n' > "$bogus"

  run_zp_mock status --config "$cfg"
  assert_eq "0" "$RC" "status not init rc"
  assert_contains "$OUT" "not initialized" "status not init message"

  run_zp_mock init --config "$cfg"
  run_zp_mock status --config "$cfg"
  assert_eq "0" "$RC" "status init rc"
  assert_contains "$OUT" "active=active" "status active"
  assert_contains "$OUT" "last=Mon" "status last"
  assert_contains "$OUT" "next=Mon" "status next"
  assert_contains "$OUT" "REMOTE_REPOS=acme/demo" "status repo summary"

  run_zp_mock status --config "$CASE_DIR/missing.conf"
  assert_eq "0" "$RC" "status missing rc"
  assert_contains "$OUT" "(not found)" "status missing config"

  run_zp_mock status --config "$bogus"
  assert_eq "0" "$RC" "status invalid rc"
  assert_contains "$OUT" "(invalid)" "status invalid config"

  touch "$CASE_HOME/systemctl-fail"
  run_zp_mock status --config "$cfg"
  assert_eq "0" "$RC" "status fallback rc"
  assert_contains "$OUT" "unavailable" "status fallback message"
}

test_pause_resume_require_init_and_call_timer() {
  # GIVEN no units, then initialized units
  # WHEN pause/resume run
  # THEN they exit 1 without init and stop/start the timer after init
  # WHY timer lifecycle must be explicit
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf" calls
  run_zp_mock pause
  assert_eq "1" "$RC" "pause without init"
  run_zp_mock resume
  assert_eq "1" "$RC" "resume without init"

  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  run_zp_mock init --config "$cfg"
  run_zp_mock pause
  assert_eq "0" "$RC" "pause rc"
  run_zp_mock resume
  assert_eq "0" "$RC" "resume rc"
  calls="$(log_contents)"
  assert_contains "$calls" "systemctl --user stop skills-remote-poller.timer" "pause stop"
  assert_contains "$calls" "systemctl --user start skills-remote-poller.timer" "resume start"
  run_zp_mock pause --bogus
  assert_eq "2" "$RC" "pause unknown flag"
}

test_run_systemd_and_fallback() {
  # GIVEN initialized units, then a fixture with a stub poller
  # WHEN run is invoked with/without systemd and with --dry-run
  # THEN it starts the service or delegates to poller.sh with the exact args
  # WHY run must use journald when available and degrade to a direct run otherwise
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf" calls
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  run_zp_mock init --config "$cfg"
  run_zp_mock run --config "$cfg"
  assert_eq "0" "$RC" "run systemd rc"
  assert_contains "$(log_contents)" "systemctl --user start skills-remote-poller.service" "run starts service"

  local fixture
  fixture="$(make_poller_fixture)"
  run_script_mock "$fixture" run --dry-run --config "$cfg"
  assert_eq "0" "$RC" "run dry fixture rc"
  assert_contains "$(file_contents "$CASE_HOME/poller.log")" "--dry-run --config $cfg" "poller dry args"

  ZP_UNITS_OVERRIDE="$CASE_DIR/no-units" run_script_mock "$fixture" run --config "$cfg"
  assert_eq "0" "$RC" "run fallback rc"
  assert_contains "$(file_contents "$CASE_HOME/poller.log")" "--once --config $cfg" "poller once args"
}

test_log_error_filters_but_keeps_state_blocked() {
  # GIVEN journalctl output with a normal line, state:blocked and Failed
  # WHEN log --error / log / log --error with no matches run
  # THEN only error-ish lines are shown, no-match is exit 0, invalid flags exit 2
  # WHY state:blocked must never be lost by a -p err prefilter
  make_remote_mocks
  run_zp_mock log --error
  assert_eq "0" "$RC" "log --error rc"
  assert_contains "$OUT" "state:blocked" "keeps state:blocked"
  assert_contains "$OUT" "Failed" "keeps Failed"
  assert_not_contains "$OUT" "normal line" "filters normal"

  touch "$CASE_HOME/journal-clean"
  run_zp_mock log --error
  assert_eq "0" "$RC" "log no matches rc"
  assert_contains "$OUT" "No matching error entries found." "no matches message"

  run_zp_mock log
  assert_eq "0" "$RC" "log plain rc"
  assert_contains "$OUT" "normal line" "plain log includes normal"

  run_zp_mock log -n 0
  assert_eq "2" "$RC" "log invalid lines"
  run_zp_mock log --since
  assert_eq "2" "$RC" "log missing since"

  local iso="$CASE_DIR/bash-only"
  make_bash_only_path "$iso"
  run_zp_with_path "$iso" log --error
  assert_eq "1" "$RC" "log missing journalctl"
  assert_contains "$ERR" "journalctl is not available" "journalctl error"
}

test_uninstall_idempotent_and_dry_run() {
  # GIVEN initialized units and a config
  # WHEN uninstall runs twice, then a dry-run preview runs
  # THEN units are removed, remote.conf is preserved and operations are idempotent
  # WHY uninstall must be safe to repeat and never delete user config
  make_remote_mocks
  local cfg="$CASE_DIR/remote.conf" service timer hash
  run_zp config --config "$cfg" --repos acme/demo --reviewer-cmd "opencode run"
  run_zp_mock init --config "$cfg"
  service="$CASE_UNITS/skills-remote-poller.service"
  timer="$CASE_UNITS/skills-remote-poller.timer"
  hash="$(sha256sum "$cfg")"

  run_zp_mock uninstall
  assert_eq "0" "$RC" "uninstall rc"
  [[ ! -e "$service" && ! -e "$timer" ]] || return 1
  assert_eq "$hash" "$(sha256sum "$cfg")" "config preserved"
  assert_contains "$(log_contents)" "systemctl --user disable --now skills-remote-poller.timer" "disable called"
  assert_contains "$(log_contents)" "systemctl --user daemon-reload" "daemon-reload called"
  run_zp_mock uninstall
  assert_eq "0" "$RC" "uninstall idempotent"

  run_zp_mock init --config "$cfg"
  run_zp_mock uninstall --dry-run
  assert_eq "0" "$RC" "uninstall dry-run rc"
  [[ -f "$service" && -f "$timer" ]] || return 1
  assert_contains "$OUT" "[DRY-RUN]" "dry-run preview"
  assert_eq "$hash" "$(sha256sum "$cfg")" "config preserved on dry-run"
}

test_alias_install_bash_zsh_fish_idempotent() {
  # GIVEN a zpoller fixture under a path with spaces and an rc with prior content + zmem block
  # WHEN alias --install runs twice for bash, zsh and fish
  # THEN one spaces-safe zpoller block exists per rc and coexists with zmem
  # WHY the alias must be idempotent, spaces-safe and independent from zmem
  local iso="$CASE_DIR/bin" fixture_dir="$CASE_DIR/repo with spaces" fixture bashrc zshrc fishrc content
  make_alias_path "$iso"
  fixture="$(copy_zpoller_fixture "$fixture_dir")"
  bashrc="$CASE_HOME/.bashrc"
  cat > "$bashrc" <<'EOF'
# user line
# >>> skills-agents zmem >>>
zmem() { 'x' "$@"; }
# <<< skills-agents zmem <<<
# after line
EOF
  chmod 0640 "$bashrc"

  run_script_with_path "$fixture" "$iso" "/bin/bash" alias --install
  assert_eq "0" "$RC" "bash alias install"
  content="$(cat "$bashrc")"
  assert_contains "$content" "zpoller() { '$fixture' \"\$@\" ; }" "bash function"
  assert_contains "$content" "# user line" "bash preserves before"
  assert_contains "$content" "# >>> skills-agents zmem >>>" "bash keeps zmem"
  assert_eq "1" "$(count_text "$bashrc" "# >>> skills-agents zpoller >>>")" "bash one block"
  assert_file_mode "$bashrc" "640" "bash rc mode preserved"
  run_script_with_path "$fixture" "$iso" "/bin/bash" alias --install
  assert_eq "0" "$RC" "bash alias reinstall"
  assert_eq "1" "$(count_text "$bashrc" "# >>> skills-agents zpoller >>>")" "bash still one block"

  set +e
  env -i HOME="$CASE_HOME" PATH="/usr/bin:/bin" bash -c 'source "$1"; zpoller --help' bash "$bashrc" >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  assert_eq "0" "$RC" "sourced zpoller exits 0"
  assert_contains "$OUT" "Usage: remote/zpoller.sh" "sourced help"

  zshrc="$CASE_DIR/.zshrc"
  printf '# zsh prior\n' > "$zshrc"
  run_script_with_path "$fixture" "$iso" "/bin/zsh" alias --install --shell-rc "$zshrc"
  assert_eq "0" "$RC" "zsh alias install"
  content="$(cat "$zshrc")"
  assert_contains "$content" "zpoller() { '$fixture' \"\$@\" ; }" "zsh function"
  assert_contains "$content" "# zsh prior" "zsh preserves"
  assert_eq "1" "$(count_text "$zshrc" "# >>> skills-agents zpoller >>>")" "zsh one block"

  fishrc="$CASE_DIR/config.fish"
  printf '# fish prior\n' > "$fishrc"
  run_script_with_path "$fixture" "$iso" "/usr/bin/fish" alias --install --shell-rc "$fishrc"
  assert_eq "0" "$RC" "fish alias install"
  content="$(cat "$fishrc")"
  assert_contains "$content" "function zpoller; '$fixture' \$argv; end" "fish function"
  assert_contains "$content" "# fish prior" "fish preserves"
  assert_eq "1" "$(count_text "$fishrc" "# >>> skills-agents zpoller >>>")" "fish one block"
}

test_alias_dry_run_no_write() {
  # GIVEN a missing rc and an installed block
  # WHEN --dry-run runs for install and uninstall
  # THEN it previews without touching disk
  # WHY dry-run must never mutate the user's rc
  local iso="$CASE_DIR/bin" rc="$CASE_DIR/rc"
  make_alias_path "$iso"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --install --dry-run --shell-rc "$rc"
  assert_eq "0" "$RC" "dry install rc"
  assert_contains "$OUT" "# >>> skills-agents zpoller >>>" "dry install preview"
  assert_absent "$rc" "dry install no rc"

  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --install --shell-rc "$rc"
  assert_eq "0" "$RC" "install rc"
  assert_eq "1" "$(count_text "$rc" "# >>> skills-agents zpoller >>>")" "installed block"

  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --uninstall --dry-run --shell-rc "$rc"
  assert_eq "0" "$RC" "dry uninstall rc"
  assert_contains "$OUT" "Would remove" "dry uninstall preview"
  assert_eq "1" "$(count_text "$rc" "# >>> skills-agents zpoller >>>")" "dry uninstall keeps block"
}

test_alias_uninstall_idempotent_without_deps() {
  # GIVEN an rc with zpoller + zmem blocks and sentinel config/units
  # WHEN alias --uninstall runs twice with an isolated PATH
  # THEN the zpoller block is removed, zmem/user content survive and nothing else changes
  # WHY cleanup must work without gh/systemd and never touch remote.conf/units
  local iso="$CASE_DIR/bin" rc="$CASE_DIR/rc" cfg="$CASE_DIR/remote.conf" unit="$CASE_DIR/unit" h1 h2
  make_alias_path "$iso"
  cat > "$rc" <<'EOF'
user-before
# >>> skills-agents zmem >>>
zmem() { 'x' "$@"; }
# <<< skills-agents zmem <<<
# >>> skills-agents zpoller >>>
zpoller() { '/old' "$@"; }
# <<< skills-agents zpoller <<<
user-after
EOF
  printf 'REMOTE_REPOS=acme/demo\n' > "$cfg"
  printf 'unit\n' > "$unit"
  h1="$(sha256sum "$cfg" "$unit")"

  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --uninstall --shell-rc "$rc"
  assert_eq "0" "$RC" "uninstall rc1"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --uninstall --shell-rc "$rc"
  assert_eq "0" "$RC" "uninstall rc2"
  local content
  content="$(cat "$rc")"
  assert_contains "$content" "user-before" "keeps before"
  assert_contains "$content" "user-after" "keeps after"
  assert_contains "$content" "# >>> skills-agents zmem >>>" "keeps zmem"
  assert_eq "0" "$(count_text "$rc" "# >>> skills-agents zpoller >>>")" "zpoller block removed"
  h2="$(sha256sum "$cfg" "$unit")"
  assert_eq "$h1" "$h2" "config/units untouched"
}

test_alias_unknown_shell_and_cli_errors() {
  # GIVEN an unsupported $SHELL and invalid CLI shapes
  # WHEN alias runs
  # THEN unknown shell prints a snippet/no-op (exit 0) and bad flags exit 2
  # WHY alias must degrade safely and fail closed on usage
  local iso="$CASE_DIR/bin"
  make_alias_path "$iso"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/csh" alias --install
  assert_eq "0" "$RC" "unknown shell install rc"
  assert_contains "$OUT" "# >>> skills-agents zpoller >>>" "unknown shell snippet"
  assert_absent "$CASE_HOME/.bashrc" "unknown shell creates no rc"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/csh" alias --uninstall
  assert_eq "0" "$RC" "unknown shell uninstall rc"

  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias
  assert_eq "2" "$RC" "no flags"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --install --uninstall
  assert_eq "2" "$RC" "both flags"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --shell-rc
  assert_eq "2" "$RC" "missing shell-rc value"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --unknown
  assert_eq "2" "$RC" "unknown flag"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --install extra
  assert_eq "2" "$RC" "positional rejected"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --help
  assert_eq "0" "$RC" "alias --help wins"
  assert_contains "$OUT" "alias" "help lists alias"
}

test_alias_fish_apostrophe_and_posix_escaping() {
  # GIVEN a target path containing an apostrophe
  # WHEN alias is installed for posix and fish
  # THEN each shell uses its own quote escaping and posix remains sourceable
  # WHY O1: single-quote escaping differs between POSIX shells and fish
  local iso="$CASE_DIR/bin" dest="$CASE_DIR/repo'quote" fixture bashrc fishrc content
  make_alias_path "$iso"
  fixture="$(copy_zpoller_fixture "$dest")"
  bashrc="$CASE_DIR/bashrc"
  run_script_with_path "$fixture" "$iso" "/bin/bash" alias --install --shell-rc "$bashrc"
  assert_eq "0" "$RC" "posix apostrophe install"
  content="$(cat "$bashrc")"
  assert_contains "$content" "repo'\\''quote" "posix escape"
  set +e
  env -i HOME="$CASE_HOME" PATH="/usr/bin:/bin" bash -c 'source "$1"; zpoller --help' bash "$bashrc" >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  assert_eq "0" "$RC" "apostrophe posix source"
  assert_contains "$OUT" "Usage: remote/zpoller.sh" "apostrophe source help"

  fishrc="$CASE_DIR/config.fish"
  run_script_with_path "$fixture" "$iso" "/usr/bin/fish" alias --install --shell-rc "$fishrc"
  assert_eq "0" "$RC" "fish apostrophe install"
  content="$(cat "$fishrc")"
  assert_contains "$content" "repo\\'quote" "fish escape"
  assert_not_contains "$content" "repo'\\''quote" "fish not posix-escaped"
}

test_alias_preserves_rc_symlink_and_mode() {
  # GIVEN an rc that is a symlink to a 0640 file
  # WHEN alias --install runs against the symlink
  # THEN the symlink survives and the target keeps its mode
  # WHY O2/O5: dotfile symlinks and permissions must not be lost
  local iso="$CASE_DIR/bin" target="$CASE_DIR/realrc" link="$CASE_DIR/linkrc"
  make_alias_path "$iso"
  printf 'real-line\n' > "$target"
  chmod 0640 "$target"
  ln -sfn "$target" "$link"
  run_script_with_path "$ZPOLLER" "$iso" "/bin/bash" alias --install --shell-rc "$link"
  assert_eq "0" "$RC" "symlink install rc"
  [[ -L "$link" ]] || return 1
  assert_contains "$(cat "$target")" "# >>> skills-agents zpoller >>>" "symlink target updated"
  assert_file_mode "$target" "640" "target mode preserved"
}

make_labels_mocks() {
  mkdir -p "$CASE_MOCK"
  cat > "$CASE_MOCK/gh" <<'EOF'
#!/bin/bash
echo "gh $*" >> "${HOME:-/tmp}/calls.log"
case "$1 $2" in
  "auth status")
    if [[ -e "${HOME:-/tmp}/gh-fail" ]]; then exit 1; fi
    exit 0
    ;;
  "label create")
    if [[ -e "${HOME:-/tmp}/gh-label-fail-empty" ]]; then exit 1; fi
    if [[ -e "${HOME:-/tmp}/gh-label-fail" ]]; then
      printf 'err line 1\n' >&2
      printf 'err line 2 ghp_labelsecret123\n' >&2
      printf 'err line 3\n' >&2
      printf 'err line 4\n' >&2
      printf 'err line 5\n' >&2
      printf 'err line 6\n' >&2
      exit 1
    fi
    exit 0
    ;;
esac
exit 0
EOF
  chmod 0755 "$CASE_MOCK/gh"
}

run_zp_labels_mock() {
  local tmpdir="$1"
  shift
  mkdir -p "$tmpdir"
  RC=0
  OUT=""
  ERR=""
  set +e
  env -i HOME="$CASE_HOME" PATH="$CASE_MOCK:/usr/bin:/bin" TMPDIR="$tmpdir" \
    ZPOLLER_SYSTEMD_DIR="$CASE_UNITS" LC_ALL=C \
    "$ZPOLLER" "$@" </dev/null >"$TMP/out" 2>"$TMP/err"
  RC=$?
  set -e
  OUT="$(<"$TMP/out")"
  ERR="$(<"$TMP/err")"
}

label_expected_calls() {
  local repo="$1"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "run:arquitecto" "$repo" "1D76DB" "Trigger manual: turno de Arquitecto"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "run:revisor" "$repo" "5319E7" "Trigger manual: turno de Revisor Tecnico"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "run:ingeniero" "$repo" "0E8A16" "Trigger manual: turno de Ingeniero"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "state:running" "$repo" "FBCA04" "Turno remoto en ejecucion"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "state:waiting-human" "$repo" "C5DEF5" "Esperando decision humana"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "state:go" "$repo" "0E8A16" "Orden MSx aprobada (GO)"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "state:needs-changes" "$repo" "D93F0B" "Requiere ajustes / NO-GO"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "state:approved" "$repo" "006B75" "PR aprobado para Squash and Merge"
  printf 'gh label create %s --repo %s --color %s --description %s --force\n' \
    "state:blocked" "$repo" "B60205" "Turno bloqueado; requiere intervencion humana"
}

expected_dryrun_lines() {
  local repo="$1"
  label_expected_calls "$repo" | sed 's/^gh /[DRY-RUN] gh /'
}

test_labels_from_config_order_idempotent() {
  # GIVEN a valid remote.conf with two repos and a mock gh recording calls
  # WHEN zpoller labels runs twice using both --config forms
  # THEN each run authenticates and creates exactly the 9 labels in order 1..9 per repo with --force, idempotently
  # WHY ISSUE-002 requires an idempotent ordered bootstrap from REMOTE_REPOS
  make_labels_mocks
  local cfg="$CASE_DIR/remote.conf" expected="$TMP/labels_expected" expected2="$TMP/labels_expected2"
  printf 'REMOTE_REPOS=acme/alpha,acme/beta\nREVIEWER_CMD=opencode run\n' > "$cfg"
  {
    printf 'gh auth status\n'
    label_expected_calls "acme/alpha"
    label_expected_calls "acme/beta"
  } > "$expected"
  run_zp_mock labels --config "$cfg"
  assert_eq "0" "$RC" "labels config rc"
  assert_contains "$OUT" "OK: applied 9 labels to 2 repo(s)." "labels summary"
  assert_eq "$(cat "$expected")" "$(log_contents)" "labels exact order first run"
  cat "$expected" "$expected" > "$expected2"
  run_zp_mock labels "--config=$cfg"
  assert_eq "0" "$RC" "labels second run rc"
  assert_eq "$(cat "$expected2")" "$(log_contents)" "labels idempotent repeated calls"
  assert_eq "36" "$(count_text "$CASE_HOME/calls.log" "gh label create")" "labels create count two runs"
}

test_labels_repo_flags_override_config() {
  # GIVEN a nonexistent --config path and both --repo flag forms
  # WHEN labels runs with --repo owner/a --repo=owner/b
  # THEN it ignores --config, authenticates and creates the 9 ordered labels for each repo (18 calls)
  # WHY M5/order §3.1 give explicit --repo forms precedence over remote.conf
  make_labels_mocks
  local missing="$CASE_DIR/missing.conf" expected="$TMP/labels_repo_expected"
  {
    printf 'gh auth status\n'
    label_expected_calls "owner/a"
    label_expected_calls "owner/b"
  } > "$expected"
  run_zp_mock labels --config "$missing" --repo owner/a --repo=owner/b
  assert_eq "0" "$RC" "labels repo flags rc"
  assert_eq "$(cat "$expected")" "$(log_contents)" "labels repo flags exact 18 calls"
  assert_eq "18" "$(count_text "$CASE_HOME/calls.log" "gh label create")" "labels repo flags create count"
}

test_labels_dry_run_without_gh() {
  # GIVEN a valid remote.conf and an isolated PATH containing bash/dirname but no gh
  # WHEN labels --dry-run runs
  # THEN it exits 0, prints the 9 labels in order with [DRY-RUN] and performs zero gh invocations
  # WHY M4/ISSUE-002 dry-run must preview without requiring or invoking gh
  make_labels_mocks
  local cfg="$CASE_DIR/remote.conf" iso="$CASE_DIR/bash-only" expected="$TMP/labels_dry_expected"
  printf 'REMOTE_REPOS=owner/dry\nREVIEWER_CMD=opencode run\n' > "$cfg"
  make_bash_only_path "$iso"
  expected_dryrun_lines "owner/dry" > "$expected"
  run_zp_with_path "$iso" labels --dry-run --config "$cfg"
  assert_eq "0" "$RC" "labels dry-run rc without gh"
  assert_eq "$(cat "$expected")" "$OUT" "labels dry-run exact order"
  assert_eq "0" "$(count_text "$CASE_HOME/calls.log" "gh ")" "labels dry-run zero gh calls"
  assert_absent "$CASE_HOME/calls.log" "labels dry-run no mock log"
}

test_labels_failure_sanitized_fallback_and_temp_cleanup() {
  # GIVEN mocks where gh auth succeeds and gh label create fails with multiline stderr containing a token
  # WHEN real labels runs with an isolated TMPDIR, then with empty stderr, then successfully
  # THEN exit 1 on failures with sanitized/fallback stderr and no temp leftovers on failure or success
  # WHY M1/M2/ISSUE-002 require safe error reporting and temp cleanup without clobbering traps
  make_labels_mocks
  local tmpdir="$CASE_DIR/labels-tmp"
  mkdir -p "$tmpdir"
  touch "$CASE_HOME/gh-label-fail"
  run_zp_labels_mock "$tmpdir" labels --repo owner/fail
  assert_eq "1" "$RC" "labels failure rc"
  assert_contains "$ERR" "[ERROR] gh label create failed for run:arquitecto in owner/fail:" "labels failure context"
  assert_contains "$ERR" "[REDACTED]" "labels failure sanitized redaction"
  assert_not_contains "$ERR" "ghp_labelsecret123" "labels failure no secret"
  assert_not_contains "$ERR" "err line 1" "labels failure max 5 lines drops first"
  assert_contains "$ERR" "err line 6" "labels failure keeps tail line"
  assert_eq "" "$(ls -A "$tmpdir")" "labels failure no temp leftovers"

  rm -f "$CASE_HOME/gh-label-fail"
  touch "$CASE_HOME/gh-label-fail-empty"
  run_zp_labels_mock "$tmpdir" labels --repo owner/fail
  assert_eq "1" "$RC" "labels empty failure rc"
  assert_contains "$ERR" "gh label create fallo: run:arquitecto" "labels empty stderr fallback"
  assert_eq "" "$(ls -A "$tmpdir")" "labels empty failure no temp leftovers"

  rm -f "$CASE_HOME/gh-label-fail-empty"
  run_zp_labels_mock "$tmpdir" labels --repo owner/ok
  assert_eq "0" "$RC" "labels success with isolated TMPDIR rc"
  assert_eq "" "$(ls -A "$tmpdir")" "labels success no temp leftovers"
}

test_labels_failures_auth_and_config() {
  # GIVEN a mock gh whose auth status fails and missing/corrupt remote.conf paths without --repo
  # WHEN labels runs without explicit --repo
  # THEN each failure exits 1 with a clear stderr message and creates no labels
  # WHY order §4.5 requires auth/config prechecks to fail closed
  make_labels_mocks
  local cfg="$CASE_DIR/remote.conf" missing="$CASE_DIR/missing.conf" invalid_cfg="$CASE_DIR/invalid.conf"
  printf 'REMOTE_REPOS=owner/demo\nREVIEWER_CMD=opencode run\n' > "$cfg"
  printf 'REMOTE_REPOS=owner/demo\nBOGUS=1\n' > "$invalid_cfg"
  touch "$CASE_HOME/gh-fail"
  run_zp_mock labels --config "$cfg"
  assert_eq "1" "$RC" "labels auth failure rc"
  assert_contains "$ERR" "gh is not authenticated" "labels auth failure message"
  assert_eq "0" "$(count_text "$CASE_HOME/calls.log" "gh label create")" "labels auth failure no creates"
  rm -f "$CASE_HOME/gh-fail"

  run_zp_mock labels --config "$missing"
  assert_eq "1" "$RC" "labels missing config rc"
  assert_contains "$ERR" "config not found" "labels missing config message"
  assert_eq "0" "$(count_text "$CASE_HOME/calls.log" "gh label create")" "labels missing config no creates"

  run_zp_mock labels --config "$invalid_cfg"
  assert_eq "1" "$RC" "labels invalid config rc"
  assert_contains "$ERR" "invalid remote.conf" "labels invalid config message"
  assert_eq "0" "$(count_text "$CASE_HOME/calls.log" "gh label create")" "labels invalid config no creates"
}

test_labels_usage_errors() {
  # GIVEN malformed labels invocations (invalid slug, missing/empty values, unknown flag, positional)
  # WHEN labels runs
  # THEN every case exits 2 with stderr usage error and no gh call
  # WHY M5/order §4.6 require strict exit 2 including empty --repo= and --config=
  make_labels_mocks
  run_zp labels --repo invalid-slug
  assert_eq "2" "$RC" "labels invalid slug"
  run_zp labels --repo
  assert_eq "2" "$RC" "labels repo missing value"
  run_zp labels --repo=
  assert_eq "2" "$RC" "labels repo empty value"
  run_zp labels --config
  assert_eq "2" "$RC" "labels config missing value"
  run_zp labels --config=
  assert_eq "2" "$RC" "labels config empty value"
  run_zp labels --bogus
  assert_eq "2" "$RC" "labels unknown flag"
  run_zp labels extra-positional
  assert_eq "2" "$RC" "labels positional arg"
  assert_contains "$ERR" "[ERROR]" "labels usage error stderr"
  assert_absent "$CASE_HOME/calls.log" "labels usage errors no gh calls"
}

test_labels_help() {
  # GIVEN zpoller labels --help
  # WHEN invoked through parse_help_first
  # THEN it exits 0 and prints the root usage listing labels and --repo
  # WHY M4/order §4.7 require help to remain routed through parse_help_first
  run_zp labels --help
  assert_eq "0" "$RC" "labels help rc"
  assert_contains "$OUT" "Usage: remote/zpoller.sh" "labels help root usage"
  assert_contains "$OUT" "labels" "labels help lists labels"
  assert_contains "$OUT" "--repo" "labels help lists repo"
  assert_contains "$OUT" "labels options:" "labels help block"
  run_zp --help
  assert_eq "0" "$RC" "root help rc"
  assert_contains "$OUT" "labels" "root help lists labels"
}

run_test test_help_and_unknown_subcommands
run_test test_alias_install_bash_zsh_fish_idempotent
run_test test_alias_dry_run_no_write
run_test test_alias_uninstall_idempotent_without_deps
run_test test_alias_unknown_shell_and_cli_errors
run_test test_alias_fish_apostrophe_and_posix_escaping
run_test test_alias_preserves_rc_symlink_and_mode
run_test test_init_success_write_units_and_linger
run_test test_init_config_path_with_spaces
run_test test_init_every_and_prechecks
run_test test_init_dry_run_and_warnings
run_test test_status_without_and_with_init
run_test test_pause_resume_require_init_and_call_timer
run_test test_run_systemd_and_fallback
run_test test_log_error_filters_but_keeps_state_blocked
run_test test_uninstall_idempotent_and_dry_run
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
run_test test_labels_from_config_order_idempotent
run_test test_labels_repo_flags_override_config
run_test test_labels_dry_run_without_gh
run_test test_labels_failure_sanitized_fallback_and_temp_cleanup
run_test test_labels_failures_auth_and_config
run_test test_labels_usage_errors
run_test test_labels_help

if [[ "$FAIL" -eq 0 ]]; then
  printf 'OK: all %d zpoller config test(s) passed.\n' "$TESTS"
  exit 0
fi
printf 'FAILED: %d of %d zpoller config test(s) failed.\n' "$FAIL" "$TESTS" >&2
exit 1
