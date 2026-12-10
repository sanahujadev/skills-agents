#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

# Triad contract validator (T1-T7) and isolated test suite (cwd-independent).

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SELF_SCRIPT="$SCRIPT_DIR/test_triad_skills.sh"
BASE_VALIDATOR="$SCRIPT_DIR/validate_skills.sh"

TMP_BASE=""
cleanup() {
  if [[ -n "${TMP_BASE:-}" ]]; then
    rm -rf "$TMP_BASE"
  fi
}
trap cleanup EXIT

usage() {
  cat <<'EOF'
Usage: test_triad_skills.sh [OPTIONS]

Run the triad contract test suite (default), or validate a target repository
root against triad contracts T1-T7.

Options:
  --root <dir>   Validate target repository root against T1-T7 (exit 0/1/2)
  -h, --help     Show this help message and exit 0

Exit codes:
  0  All validations or tests passed
  1  One or more contract violations or test failures
  2  Invalid CLI usage or nonexistent root directory
EOF
}

FAILURES=0
TARGET_ROOT=""

report_failure() {
  local rule="$1"
  local path="$2"
  local detail="$3"
  printf '[FAIL][%s] %s: %s\n' "$rule" "$path" "$detail" >&2
  FAILURES=$((FAILURES + 1))
}

validate_triad_root() {
  local raw_root="$1"
  TARGET_ROOT="$(realpath -m "$raw_root")"
  FAILURES=0

  local v_tmp
  v_tmp="$(mktemp -d)"
  local v_out="$v_tmp/out"
  local v_err="$v_tmp/err"
  local v_rc=0

  # T1(a): Base structural validator R1-R6
  "$BASE_VALIDATOR" --root "$TARGET_ROOT" >"$v_out" 2>"$v_err" || v_rc=$?
  if [[ "$v_rc" -ne 0 || -s "$v_err" ]]; then
    local first_err=""
    if [[ -s "$v_err" ]]; then
      first_err="$(awk 'NF { print; exit }' "$v_err")"
    fi
    if [[ -n "$first_err" ]]; then
      report_failure "T1" "skills" "Structural validator validate_skills.sh failed (rc=$v_rc): $first_err"
    else
      report_failure "T1" "skills" "Structural validator validate_skills.sh failed (rc=$v_rc)"
    fi
  fi
  rm -rf "$v_tmp"

  # T1(b): Exact 14 triad files must exist as regular, readable, non-empty files
  local -a triad_files=(
    "skills/arquitecto-sprint/SKILL.md"
    "skills/arquitecto-sprint/references/workflow-guide.md"
    "skills/arquitecto-sprint/assets/adr-template.md"
    "skills/arquitecto-sprint/assets/functional-pdr-template.md"
    "skills/arquitecto-sprint/assets/minisprint-order-template.md"
    "skills/arquitecto-sprint/assets/pdr-template.md"
    "skills/arquitecto-sprint/assets/technical-notes-template.md"
    "skills/arquitecto-revisor/SKILL.md"
    "skills/arquitecto-revisor/references/review-criteria.md"
    "skills/arquitecto-revisor/assets/adr-review-template.md"
    "skills/arquitecto-revisor/assets/diff-review-template.md"
    "skills/ingeniero-sprint/SKILL.md"
    "skills/ingeniero-sprint/references/execution-guide.md"
    "skills/ingeniero-sprint/assets/execution-report-template.md"
  )
  local rel_f
  for rel_f in "${triad_files[@]}"; do
    local abs_f="$TARGET_ROOT/$rel_f"
    if [[ ! -f "$abs_f" || -L "$abs_f" || ! -r "$abs_f" || ! -s "$abs_f" ]]; then
      report_failure "T1" "$rel_f" "Missing, empty, unreadable, or symlinked triad file"
    fi
  done

  # T2 & T3: Frontmatter metadata/description and body structure/budget on the 3 SKILL.md
  local -a triad_slugs=("arquitecto-sprint" "arquitecto-revisor" "ingeniero-sprint")
  local slug expected_ver skill_md
  for slug in "${triad_slugs[@]}"; do
    if [[ "$slug" == "ingeniero-sprint" ]]; then
      expected_ver="2.1"
    else
      expected_ver="4.3"
    fi
    skill_md="$TARGET_ROOT/skills/$slug/SKILL.md"
    if [[ -f "$skill_md" && -r "$skill_md" && -s "$skill_md" ]]; then
      local awk_out="" awk_rc=0
      awk_out="$(LC_ALL=C awk -v slug="$slug" -v exp_ver="$expected_ver" '
        BEGIN {
          close_fm = 0; in_fm = 0; in_meta = 0
          desc_ok = 0; auth_ok = 0; ver_ok = 0
          in_fence = 0; fc = ""; fl = 0
          h1 = 0; h2_list = ""; kw = 0; words = 0; bytes = 0
        }
        NR == 1 {
          if ($0 == "---") { in_fm = 1 }
          next
        }
        in_fm && !close_fm {
          if ($0 == "---") { close_fm = NR; in_fm = 0; next }
          if ($0 ~ /^description:[[:space:]]*"Trigger: [^"]+"$/) {
            val = $0
            sub(/^description:[[:space:]]*"/, "", val)
            sub(/"$/, "", val)
            if (length(val) <= 220) desc_ok = 1
          }
          if ($0 == "metadata:") { in_meta = 1; next }
          if ($0 ~ /^[^[:space:]]/) { in_meta = 0 }
          if (in_meta && $0 == "  author: \"zitrojj\"") auth_ok = 1
          if (in_meta && $0 == "  version: \"" exp_ver "\"") ver_ok = 1
          next
        }
        close_fm > 0 {
          bytes += length($0) + 1
          for (i = 1; i <= NF; i++) words++
          if (!in_fence && match($0, /^ {0,3}(`{3,}|~{3,})/)) {
            m = substr($0, RSTART, RLENGTH); sub(/^ +/, "", m)
            in_fence = 1; fc = substr(m, 1, 1); fl = length(m); next
          }
          if (in_fence) {
            pat = "^ {0,3}" fc "{" fl ",}[[:space:]]*$"
            if ($0 ~ pat) { in_fence = 0; fc = ""; fl = 0 }
            next
          }
          if ($0 ~ /^# /) h1++
          if ($0 ~ /^## /) h2_list = (h2_list == "" ? $0 : h2_list "|" $0)
          if ($0 ~ /^#+[[:space:]]+Keywords([[:space:]]|$)/) kw++
        }
        END {
          bad = 0
          if (!close_fm || !desc_ok || !auth_ok || !ver_ok) {
            printf "T2|skills/%s/SKILL.md|Invalid frontmatter (close=%d desc=%d auth=%d ver=%d)\n", slug, close_fm, desc_ok, auth_ok, ver_ok
            bad = 1
          }
          expected_h2 = "## Activation Contract|## Hard Rules|## Decision Gates|## Execution Steps|## Output Contract|## References"
          if (close_fm > 0 && (in_fence || kw != 0 || h1 != 0 || h2_list != expected_h2 || words < 120 || words > 600 || bytes > 4500)) {
            printf "T3|skills/%s/SKILL.md|Body/structure violation (fence=%d kw=%d h1=%d words=%d bytes=%d)\n", slug, in_fence, kw, h1, words, bytes
            bad = 1
          }
          exit bad
        }
      ' "$skill_md")" || awk_rc=$?
      if [[ "$awk_rc" -ne 0 ]]; then
        while IFS='|' read -r r_code r_path r_msg; do
          [[ -z "$r_code" ]] && continue
          report_failure "$r_code" "$r_path" "$r_msg"
        done <<< "$awk_out"
      fi
    fi
  done

  # T4: Legacy debt and voseo hygiene across the 3 triad packages
  local -a t4_patterns=(
    '@Inspector'
    'docs/(pdr|adr)'
    '(^|[[:space:][:punct:]]|¡|¿|—|–|…|“|”|«|»)([Uu]tilizá|[Uu]sá|[Rr]evisá|[Ee]jecutá|[Cc]reá|[Ll]eé|[Vv]alidá|[Vv]erificá|[Aa]segurate|[Ff]ijate|[Tt]ené|[Mm]antené|[Cc]orré|[Aa]brí|[Ee]scribí)($|[[:space:][:punct:]]|—|–|…|“|”|«|»)'
  )
  local pat pkg_dir f_path g_rc g_out
  for slug in "${triad_slugs[@]}"; do
    pkg_dir="$TARGET_ROOT/skills/$slug"
    [[ -d "$pkg_dir" ]] || continue
    while IFS= read -r f_path; do
      [[ -z "$f_path" ]] && continue
      for pat in "${t4_patterns[@]}"; do
        g_rc=0
        g_out="$(LC_ALL=C grep -IEn "$pat" "$f_path")" || g_rc=$?
        if [[ "$g_rc" -eq 0 ]]; then
          while IFS= read -r m_line; do
            [[ -z "$m_line" ]] && continue
            report_failure "T4" "${f_path#"$TARGET_ROOT"/}:${m_line%%:*}" "Forbidden legacy token or voseo match"
          done <<< "$g_out"
        elif [[ "$g_rc" -ge 2 ]]; then
          report_failure "T4" "${f_path#"$TARGET_ROOT"/}" "Failed to scan file (grep exit $g_rc)"
        fi
      done
    done < <(find "$pkg_dir" -type f | LC_ALL=C sort)
  done

  # T5: Link confinement inside references/*.md (reusing validated MS1 extraction)
  local title_re='^(<[^>]+>|[^[:space:]]+)[[:space:]]+["'\''(].*$'
  local angle_re='^<(.*)>$'
  local exempt_re='^(http://|https://|mailto:|#)'
  for slug in "${triad_slugs[@]}"; do
    pkg_dir="$TARGET_ROOT/skills/$slug"
    [[ -d "$pkg_dir/references" ]] || continue
    local pkg_real
    pkg_real="$(realpath -m "$pkg_dir")"
    local ref_file
    for ref_file in "$pkg_dir"/references/*.md; do
      [[ -f "$ref_file" ]] || continue
      local ref_rel="${ref_file#"$TARGET_ROOT"/}"
      while IFS= read -r raw_target; do
        local target="$raw_target"
        target="${target#"${target%%[![:space:]]*}"}"
        target="${target%"${target##*[![:space:]]}"}"
        if [[ "$target" =~ $title_re ]]; then target="${BASH_REMATCH[1]}"; fi
        if [[ "$target" =~ $angle_re ]]; then target="${BASH_REMATCH[1]}"; fi
        if [[ "$target" =~ $exempt_re ]]; then continue; fi
        local rel="${target%%#*}"
        if [[ -z "$target" || -z "$rel" || "$target" == /* || "$target" == ~* ]]; then
          report_failure "T5" "$ref_rel" "Invalid or non-relative link target '$raw_target'"
          continue
        fi
        local ref_dir dest_real
        ref_dir="$(dirname "$ref_file")"
        dest_real="$(realpath -m "$ref_dir/$rel")"
        if [[ ! -e "$ref_dir/$rel" ]] || { [[ "$dest_real" != "$pkg_real"/* ]] && [[ "$dest_real" != "$pkg_real" ]]; }; then
          report_failure "T5" "$ref_rel" "Link target '$target' escapes or does not exist inside skills/$slug/"
        fi
      done < <(LC_ALL=C awk '
        !in_f && match($0, /^ {0,3}(`{3,}|~{3,})/) { m=substr($0,RSTART,RLENGTH); sub(/^ +/,"",m); in_f=1; fc=substr(m,1,1); fl=length(m); next }
        in_f { pat="^ {0,3}" fc "{" fl ",}[[:space:]]*$"; if ($0 ~ pat) in_f=0; next }
        /^[[:space:]]*\[[^]]+\]:[[:space:]]*(.+)$/ { line=$0; sub(/^[[:space:]]*\[[^]]+\]:[[:space:]]*/, "", line); print line; next }
        { line=$0; gsub(/`[^`]*`/, "", line); while(match(line, /\[[^]]*\]\(([^)]*)\)/)){ s=substr(line, RSTART, RLENGTH); sub(/^\[[^]]*\]\(/, "", s); sub(/\)$/, "", s); print s; line=substr(line, RSTART+RLENGTH) } }
      ' "$ref_file")
    done
  done

  # T6-a & T6-b: Geometry and disk anchors for ```text blocks in SKILL.md and references/*.md
  for slug in "${triad_slugs[@]}"; do
    pkg_dir="$TARGET_ROOT/skills/$slug"
    [[ -d "$pkg_dir" ]] || continue
    local -a t6_files=()
    [[ -f "$pkg_dir/SKILL.md" ]] && t6_files+=("$pkg_dir/SKILL.md")
    local rf
    for rf in "$pkg_dir"/references/*.md; do
      [[ -f "$rf" ]] && t6_files+=("$rf")
    done
    if [[ "${#t6_files[@]}" -gt 0 ]]; then
      local t6_out="" t6_rc=0
      t6_out="$(LC_ALL=C awk -v root="$TARGET_ROOT/" -v slug="$slug" '
        FNR == 1 {
          if (NR > 1) end_file()
          file = FILENAME
          rel = file; if (index(rel, root) == 1) rel = substr(rel, length(root) + 1)
          in_text = 0; in_other = 0; fc = ""; fl = 0
        }
        in_other {
          pat = "^ {0,3}" fc "{" fl ",}[[:space:]]*$"
          if ($0 ~ pat) { in_other = 0; fc = ""; fl = 0 }
          next
        }
        !in_text && $0 ~ /^[[:space:]]*```text([[:space:]]|$)/ {
          if ($0 != "```text") {
            printf "T6|%s:%d|Opening ```text fence must start at column 1 without trailing text/whitespace\n", rel, FNR
            bad = 1
          }
          in_text = 1; lines = 0; has_anchor = 0
          if (rel ~ /\/references\//) ref_blocks++
          next
        }
        !in_text && match($0, /^ {0,3}(`{3,}|~{3,})/) {
          m = substr($0, RSTART, RLENGTH); sub(/^ +/, "", m)
          in_other = 1; fc = substr(m, 1, 1); fl = length(m); next
        }
        in_text && $0 ~ /^ {0,3}`{3,}[[:space:]]*$/ {
          if ($0 != "```") {
            printf "T6|%s:%d|Closing fence of ```text block must be exact ``` at column 1\n", rel, FNR
            bad = 1
          }
          if (lines < 2 || !has_anchor) {
            printf "T6|%s:%d|Invalid ```text block (lines=%d, disk_anchor=%d)\n", rel, FNR, lines, has_anchor
            bad = 1
          }
          in_text = 0; next
        }
        in_text {
          lines++
          if ($0 != "" && $0 !~ /^[!-~][ -~]{0,99}$/) {
            printf "T6|%s:%d|Line violates ASCII/column-1/100-byte geometry\n", rel, FNR
            bad = 1
          }
          if ($0 ~ /^(diff --git |--- a\/|\+\+\+ b\/|@@ -[0-9]|index [0-9a-f]{7,}\.\.)/) {
            printf "T6|%s:%d|Forbidden patch header inside ```text block\n", rel, FNR
            bad = 1
          }
          if ($0 ~ /(docs\/sprints\/|\.minisprints\/|git diff --cached)/) has_anchor = 1
        }
        function end_file() {
          if (in_text || in_other) {
            printf "T6|%s|Unclosed fenced code block\n", rel
            bad = 1
          }
        }
        END {
          end_file()
          if (ref_blocks < 1) {
            printf "T6|skills/%s/references|Missing at least one ```text handoff block in references/*.md\n", slug
            bad = 1
          }
          exit bad
        }
      ' "${t6_files[@]}")" || t6_rc=$?
      if [[ "$t6_rc" -ne 0 ]]; then
        while IFS='|' read -r r_code r_path r_msg; do
          [[ -z "$r_code" ]] && continue
          report_failure "$r_code" "$r_path" "$r_msg"
        done <<< "$t6_out"
      fi
    fi
  done

  # T6-c: Required literal contract tokens in each SKILL.md
  check_literals() {
    local rel_p="$1"
    shift
    local abs_p="$TARGET_ROOT/$rel_p"
    [[ -f "$abs_p" ]] || return 0
    local tok
    for tok in "$@"; do
      if ! LC_ALL=C grep -Fq "$tok" "$abs_p"; then
        report_failure "T6" "$rel_p" "Missing required contract token '$tok'"
      fi
    done
  }
  check_literals "skills/arquitecto-sprint/SKILL.md" \
    "assets/adr-template.md" "assets/functional-pdr-template.md" \
    "assets/minisprint-order-template.md" "assets/pdr-template.md" \
    "assets/technical-notes-template.md" "references/workflow-guide.md" \
    "references/memory-mcp.md" \
    "AGENTS.md" "technical-notes.md" "docs/sprints/" ".minisprints/" "Addendum" "-review.md"
  check_literals "skills/arquitecto-revisor/SKILL.md" \
    "assets/adr-review-template.md" "assets/diff-review-template.md" \
    "references/review-criteria.md" "references/memory-mcp.md" \
    "AGENTS.md" "technical-notes.md" \
    "git diff --cached" "APROBADO para merge" "REQUIERE AJUSTES" \
    "Co-Authored-By" "implementado" "-review.md"
  check_literals "skills/ingeniero-sprint/SKILL.md" \
    "assets/execution-report-template.md" "references/execution-guide.md" \
    "AGENTS.md" "technical-notes.md" ".minisprints/" "docs/sprints/" \
    "GIVEN" "WHEN" "THEN" "WHY" "git add" "git commit" "-review.md"

  # T7: README.md synchronization
  local readme="$TARGET_ROOT/README.md"
  if [[ ! -f "$readme" || -L "$readme" || ! -r "$readme" || ! -s "$readme" ]]; then
    report_failure "T7" "README.md" "Missing, empty, unreadable, or symlinked README.md"
  else
    local -a t7_tokens=(
      '`arquitecto-sprint`'
      '`arquitecto-revisor`'
      '`ingeniero-sprint`'
      '`references/`'
      './tests/validate_skills.sh'
      './tests/test_validate_skills.sh'
      './tests/test_triad_skills.sh'
    )
    local tok
    for tok in "${t7_tokens[@]}"; do
      if ! LC_ALL=C grep -Fq "$tok" "$readme"; then
        report_failure "T7" "README.md" "Missing required token '$tok'"
      fi
    done
  fi

  if [[ "$FAILURES" -eq 0 ]]; then
    printf 'OK: triad contract T1-T7 passed.\n'
    return 0
  fi
  return 1
}

# Parse CLI
if [[ $# -gt 0 ]]; then
  case "$1" in
    -h|--help)
      usage
      exit 0
      ;;
    --root)
      if [[ -z "${2:-}" ]]; then
        printf 'Error: --root requires a non-empty directory argument\n' >&2
        exit 2
      fi
      if [[ ! -d "${2:-}" ]]; then
        printf 'Error: root directory does not exist: %s\n' "${2:-}" >&2
        exit 2
      fi
      validate_triad_root "$2"
      exit $?
      ;;
    *)
      printf 'Error: unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
fi

# Default mode: isolated self-test suite
TMP_BASE="$(mktemp -d)"
TESTS_RUN=0
TESTS_FAILED=0
CASE_SEQ=0
d=""

make_baseline_fixture() {
  CASE_SEQ=$((CASE_SEQ + 1))
  d="$TMP_BASE/case_$CASE_SEQ"
  mkdir -p "$d"
  cp -r "$REPO_ROOT/skills" "$d/skills"
  cp "$REPO_ROOT/README.md" "$d/README.md"
}

assert_pass() {
  local name="$1"
  shift
  TESTS_RUN=$((TESTS_RUN + 1))
  local out_f="$TMP_BASE/out_$TESTS_RUN"
  local err_f="$TMP_BASE/err_$TESTS_RUN"
  local rc=0
  "$@" >"$out_f" 2>"$err_f" || rc=$?
  if [[ "$rc" -ne 0 ]]; then
    printf 'FAIL [%s]: expected exit 0, got %d\n' "$name" "$rc" >&2
    cat "$err_f" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  elif [[ -s "$err_f" ]]; then
    printf 'FAIL [%s]: expected empty stderr, got:\n' "$name" >&2
    cat "$err_f" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

assert_cli_exit() {
  local name="$1"
  local expected_rc="$2"
  shift 2
  TESTS_RUN=$((TESTS_RUN + 1))
  local out_f="$TMP_BASE/out_$TESTS_RUN"
  local err_f="$TMP_BASE/err_$TESTS_RUN"
  local rc=0
  "$@" >"$out_f" 2>"$err_f" || rc=$?
  if [[ "$rc" -ne "$expected_rc" ]]; then
    printf 'FAIL [%s]: expected exit %d, got %d\n' "$name" "$expected_rc" "$rc" >&2
    cat "$err_f" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

assert_fail_rule() {
  local name="$1"
  local expected_rule="$2"
  shift 2
  TESTS_RUN=$((TESTS_RUN + 1))
  local out_f="$TMP_BASE/out_$TESTS_RUN"
  local err_f="$TMP_BASE/err_$TESTS_RUN"
  local rc=0
  "$@" >"$out_f" 2>"$err_f" || rc=$?
  if [[ "$rc" -ne 1 ]]; then
    printf 'FAIL [%s]: expected exit 1, got %d\n' "$name" "$rc" >&2
    cat "$err_f" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
    return 0
  fi
  if ! grep -Fq "[FAIL][$expected_rule]" "$err_f"; then
    printf 'FAIL [%s]: expected [FAIL][%s] in stderr, got:\n' "$name" "$expected_rule" >&2
    cat "$err_f" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

# 1. Static syntax checks
assert_pass "syntax: validate_skills.sh" bash -n "$BASE_VALIDATOR"
assert_pass "syntax: test_validate_skills.sh" bash -n "$SCRIPT_DIR/test_validate_skills.sh"
assert_pass "syntax: test_triad_skills.sh" bash -n "$SELF_SCRIPT"

# 2. CLI contract
assert_pass "cli --help" "$SELF_SCRIPT" --help
assert_cli_exit "cli --root missing value" 2 "$SELF_SCRIPT" --root
assert_cli_exit "cli --root nonexistent" 2 "$SELF_SCRIPT" --root "/nonexistent_triad_dir_$$"
assert_cli_exit "cli --bad" 2 "$SELF_SCRIPT" --bad

# 3. Positive tests: real repo + relative --root . + cloned baseline with extra-helper and T4/T5 controls
assert_pass "real repo T1-T7" "$SELF_SCRIPT" --root "$REPO_ROOT"
assert_pass "cli relative --root ." bash -c 'cd "$1" && shift; "$@"' _ "$REPO_ROOT" "$SELF_SCRIPT" --root .

make_baseline_fixture
mkdir -p "$d/skills/extra-helper/assets"
cat > "$d/skills/extra-helper/assets/note.md" <<'EOF'
# Note

Placeholder link [doc](pdr-001.md) inside assets is allowed.
EOF
cat > "$d/skills/extra-helper/SKILL.md" <<'EOF'
---
name: extra-helper
description: "Trigger: helper. Auxiliar de prueba."
license: Apache-2.0
---
# extra-helper

Control T4: túabrí no debe disparar falso positivo.
Link valido: [note](assets/note.md).
EOF
assert_pass "baseline + extra-helper + T4/T5 controls" "$SELF_SCRIPT" --root "$d"

# 4. T1 negative cases
make_baseline_fixture
touch "$d/skills/stray.txt"
assert_fail_rule "T1 stray file in skills/" "T1" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
rm "$d/skills/ingeniero-sprint/references/execution-guide.md"
assert_fail_rule "T1 missing triad file" "T1" "$SELF_SCRIPT" --root "$d"

# 5. T2 negative cases
make_baseline_fixture
sed -i 's/description: "Trigger: /description: "No trigger: /' "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T2 missing Trigger prefix" "T2" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
long_desc="Trigger: $(printf 'a%.0s' {1..216})"
sed -i "s/^description: .*/description: \"$long_desc\"/" "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T2 description > 220 bytes" "T2" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i '/^  version: /d' "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T2 missing metadata version" "T2" "$SELF_SCRIPT" --root "$d"

# 6. T3 negative cases
make_baseline_fixture
printf '\n# Extra H1\n' >> "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T3 H1 outside fence" "T3" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i '/^## Decision Gates$/d' "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T3 missing H2 section" "T3" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
awk 'NR<=8 {print} END {print "## Activation Contract\n## Hard Rules\n## Decision Gates\n## Execution Steps\n## Output Contract\n## References\nShort body."}' "$d/skills/ingeniero-sprint/SKILL.md" > "$d/skills/ingeniero-sprint/SKILL.md.tmp"
mv "$d/skills/ingeniero-sprint/SKILL.md.tmp" "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T3 body < 120 words" "T3" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
{
  cat "$d/skills/ingeniero-sprint/SKILL.md"
  printf '\n'
  printf 'word %.0s' {1..500}
  printf '\n'
} > "$d/skills/ingeniero-sprint/SKILL.md.tmp"
mv "$d/skills/ingeniero-sprint/SKILL.md.tmp" "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T3 body > 600 words" "T3" "$SELF_SCRIPT" --root "$d"

# 7. T4 negative cases (in prose, outside ```text)
for bad_t4 in "@Inspector" "docs/pdr/" "Utilizá como base" "Utilizá—base"; do
  make_baseline_fixture
  printf '\nProse line with %s here.\n' "$bad_t4" >> "$d/skills/ingeniero-sprint/references/execution-guide.md"
  assert_fail_rule "T4 forbidden token ($bad_t4)" "T4" "$SELF_SCRIPT" --root "$d"
done

# 8. T5 negative cases
make_baseline_fixture
printf '\nBroken ref link: [x](../assets/no-existe.md)\n' >> "$d/skills/ingeniero-sprint/references/execution-guide.md"
assert_fail_rule "T5 broken link in reference" "T5" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
printf '\nEscape link: [x](../../arquitecto-sprint/SKILL.md)\n' >> "$d/skills/ingeniero-sprint/references/execution-guide.md"
assert_fail_rule "T5 escape to neighbor package" "T5" "$SELF_SCRIPT" --root "$d"

# 9. T6 negative cases
make_baseline_fixture
cat >> "$d/skills/ingeniero-sprint/references/execution-guide.md" <<'EOF'

```text
 indented line in .minisprints/pdr-002-ms2.md
second line
```
EOF
assert_fail_rule "T6 indented line in text block" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
cat >> "$d/skills/ingeniero-sprint/references/execution-guide.md" <<'EOF'

```text
Linea con raya — en .minisprints/pdr-002-ms2.md
second line
```
EOF
assert_fail_rule "T6 UTF-8 em-dash in text block" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
long_line="$(printf 'x%.0s' {1..101})"
cat >> "$d/skills/ingeniero-sprint/references/execution-guide.md" <<EOF

\`\`\`text
$long_line
.minisprints/pdr-002-ms2.md
\`\`\`
EOF
assert_fail_rule "T6 line > 100 bytes in text block" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
cat >> "$d/skills/ingeniero-sprint/references/execution-guide.md" <<'EOF'

```text
diff --git a/f b/f
.minisprints/pdr-002-ms2.md
```
EOF
assert_fail_rule "T6 diff header in text block" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
cat >> "$d/skills/ingeniero-sprint/references/execution-guide.md" <<'EOF'

```text
Line one without disk anchor
Line two without disk anchor
```
EOF
assert_fail_rule "T6 missing disk anchor in text block" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
cat > "$d/skills/ingeniero-sprint/references/execution-guide.md" <<'EOF'
# Guide without text block

Just prose.
EOF
assert_fail_rule "T6 missing text block in references/" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i 's/Co-Authored-By/Removed-Trailer/g' "$d/skills/arquitecto-revisor/SKILL.md"
assert_fail_rule "T6 missing T6-c literal" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i 's/Addendum/Nota/g' "$d/skills/arquitecto-sprint/SKILL.md"
assert_fail_rule "T6 missing v4.0 Addendum literal" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i 's/implementado/cerrado/g' "$d/skills/arquitecto-revisor/SKILL.md"
assert_fail_rule "T6 missing v4.0 implementado literal" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i 's/WHY/MOTIVO/g' "$d/skills/ingeniero-sprint/SKILL.md"
assert_fail_rule "T6 missing v2.0 WHY literal" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i 's/-review\.md/-rev.md/g' "$d/skills/arquitecto-revisor/SKILL.md"
assert_fail_rule "T6 missing v4.2 -review.md literal" "T6" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i 's|references/memory-mcp\.md|memory-mcp.md|g' "$d/skills/arquitecto-sprint/SKILL.md"
assert_fail_rule "T6 missing v4.3 memory-mcp literal" "T6" "$SELF_SCRIPT" --root "$d"

# 10. T7 negative cases
make_baseline_fixture
sed -i 's/`ingeniero-sprint`/`other-skill`/g' "$d/README.md"
assert_fail_rule "T7 README missing ingeniero-sprint" "T7" "$SELF_SCRIPT" --root "$d"

make_baseline_fixture
sed -i '/test_triad_skills\.sh/d' "$d/README.md"
assert_fail_rule "T7 README missing test_triad_skills.sh" "T7" "$SELF_SCRIPT" --root "$d"

# 11. Multi-failure accumulation (T4 + T6 + T7 in single run)
make_baseline_fixture
printf '\nProse with @Inspector\n' >> "$d/skills/ingeniero-sprint/references/execution-guide.md"
sed -i 's/Co-Authored-By/Removed-Trailer/g' "$d/skills/arquitecto-revisor/SKILL.md"
sed -i '/test_triad_skills\.sh/d' "$d/README.md"
TESTS_RUN=$((TESTS_RUN + 1))
multi_err="$TMP_BASE/multi_err"
multi_rc=0
"$SELF_SCRIPT" --root "$d" >/dev/null 2>"$multi_err" || multi_rc=$?
if [[ "$multi_rc" -ne 1 ]] || ! grep -Fq '[FAIL][T4]' "$multi_err" || ! grep -Fq '[FAIL][T6]' "$multi_err" || ! grep -Fq '[FAIL][T7]' "$multi_err"; then
  printf 'FAIL [multi-failure accumulation]: rc=%d\n' "$multi_rc" >&2
  cat "$multi_err" >&2
  TESTS_FAILED=$((TESTS_FAILED + 1))
fi

if [[ "$TESTS_FAILED" -eq 0 ]]; then
  printf 'OK: all %d triad test(s) passed.\n' "$TESTS_RUN"
  exit 0
fi

printf 'FAILED: %d of %d triad test(s) failed.\n' "$TESTS_FAILED" "$TESTS_RUN" >&2
exit 1
