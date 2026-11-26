#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

# Isolated test suite for tests/validate_skills.sh (cwd-independent).

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
VALIDATOR="$SCRIPT_DIR/validate_skills.sh"

TMP_BASE="$(mktemp -d)"
trap 'rm -rf "${TMP_BASE:-}"' EXIT

TESTS_RUN=0
TESTS_FAILED=0
CASE_SEQ=0
d=""

next_case_dir() {
  CASE_SEQ=$((CASE_SEQ + 1))
  d="$TMP_BASE/case_$CASE_SEQ"
  mkdir -p "$d"
}

create_valid_fixture() {
  local root="$1"
  local slug="${2:-valid-skill}"
  mkdir -p "$root/skills/$slug/assets"
  cat > "$root/skills/$slug/assets/tpl.md" <<'EOF'
# Template

Placeholder reference [pdr](pdr-[NUM].md) inside assets is allowed.
EOF
  cat > "$root/skills/$slug/SKILL.md" <<EOF
---
name: $slug
description: "A valid test skill."
license: Apache-2.0
---

# $slug

Install manually to \`~/.agents/skills/$slug\`.

---

Exempt links: [https](https://example.com), [http](http://example.com), [mail](mailto:test@example.com), [anchor](#section).

> Blockquote valid link: [Template](assets/tpl.md)

Inline link with anchor: [tpl](assets/tpl.md#top)
Inline code label link: [\`assets/tpl.md\`](assets/tpl.md)
Inline code span example (ignored): \`[fake](assets/not-a-real-file.md)\`

[ref]: assets/tpl.md

\`\`\`markdown
[broken-in-fence](assets/does-not-exist.md)
\`\`\`
EOF
}

assert_pass() {
  local name="$1"
  shift
  TESTS_RUN=$((TESTS_RUN + 1))
  local stdout_file="$TMP_BASE/stdout_$TESTS_RUN"
  local stderr_file="$TMP_BASE/stderr_$TESTS_RUN"
  local rc=0
  "$@" >"$stdout_file" 2>"$stderr_file" || rc=$?
  if [[ "$rc" -ne 0 ]]; then
    printf 'FAIL [%s]: expected exit 0, got %d\n' "$name" "$rc" >&2
    cat "$stderr_file" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  elif [[ -s "$stderr_file" ]]; then
    printf 'FAIL [%s]: expected empty stderr, got:\n' "$name" >&2
    cat "$stderr_file" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

assert_cli_exit() {
  local name="$1"
  local expected_rc="$2"
  shift 2
  TESTS_RUN=$((TESTS_RUN + 1))
  local stdout_file="$TMP_BASE/stdout_$TESTS_RUN"
  local stderr_file="$TMP_BASE/stderr_$TESTS_RUN"
  local rc=0
  "$@" >"$stdout_file" 2>"$stderr_file" || rc=$?
  if [[ "$rc" -ne "$expected_rc" ]]; then
    printf 'FAIL [%s]: expected exit %d, got %d\n' "$name" "$expected_rc" "$rc" >&2
    cat "$stderr_file" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

assert_fail_rule() {
  local name="$1"
  local expected_rc="$2"
  local expected_rule="$3"
  shift 3
  TESTS_RUN=$((TESTS_RUN + 1))
  local stdout_file="$TMP_BASE/stdout_$TESTS_RUN"
  local stderr_file="$TMP_BASE/stderr_$TESTS_RUN"
  local rc=0
  "$@" >"$stdout_file" 2>"$stderr_file" || rc=$?
  if [[ "$rc" -ne "$expected_rc" ]]; then
    printf 'FAIL [%s]: expected exit %d, got %d\n' "$name" "$expected_rc" "$rc" >&2
    cat "$stderr_file" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
    return 0
  fi
  if ! grep -Fq "[FAIL][$expected_rule]" "$stderr_file"; then
    printf 'FAIL [%s]: expected [FAIL][%s] in stderr, got:\n' "$name" "$expected_rule" >&2
    cat "$stderr_file" >&2
    TESTS_FAILED=$((TESTS_FAILED + 1))
  fi
}

# 1. Static syntax check
assert_pass "syntax: validate_skills.sh" bash -n "$VALIDATOR"
assert_pass "syntax: test_validate_skills.sh" bash -n "$SCRIPT_DIR/test_validate_skills.sh"

# 2. Real repository & --help
assert_pass "repo root validation" "$VALIDATOR" --root "$REPO_ROOT"
assert_pass "cli --help" "$VALIDATOR" --help

# 3. CLI usage errors (exit 2)
assert_cli_exit "cli unknown flag" 2 "$VALIDATOR" --unknown
assert_cli_exit "cli --root without value" 2 "$VALIDATOR" --root
assert_cli_exit "cli --root nonexistent path" 2 "$VALIDATOR" --root "/nonexistent/path/xyz_$$"

# 4. Complete valid fixture (with exemptions + multiline frontmatter)
next_case_dir
create_valid_fixture "$d"
assert_pass "valid fixture with exemptions" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d" "multi-skill"
cat > "$d/skills/multi-skill/SKILL.md" <<'EOF'
---
name: multi-skill
description: >
  Multiline description value.
license: Apache-2.0
---
# multi-skill
EOF
assert_pass "valid multiline frontmatter" "$VALIDATOR" --root "$d"

# 5. R1 negative cases
next_case_dir
assert_fail_rule "R1 missing skills/" 1 "R1" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills"
assert_fail_rule "R1 empty skills/" 1 "R1" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
touch "$d/skills/stray.txt"
assert_fail_rule "R1 stray file in skills/" 1 "R1" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
ln -s "$d/skills/valid-skill" "$d/skills/link"
assert_fail_rule "R1 symlink in skills/" 1 "R1" "$VALIDATOR" --root "$d"

# 6. R2 negative cases
next_case_dir
create_valid_fixture "$d" "Bad_Slug"
assert_fail_rule "R2 bad slug" 1 "R2" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/no-skill-md"
assert_fail_rule "R2 missing SKILL.md" 1 "R2" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/empty-skill"
: > "$d/skills/empty-skill/SKILL.md"
assert_fail_rule "R2 empty SKILL.md" 1 "R2" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
touch "$d/skills/valid-skill/assets/SKILL.md"
assert_fail_rule "R2 nested SKILL.md" 1 "R2" "$VALIDATOR" --root "$d"

# 7. R3 negative cases
next_case_dir
mkdir -p "$d/skills/no-fm"
printf '# no frontmatter\n' > "$d/skills/no-fm/SKILL.md"
assert_fail_rule "R3 missing opening ---" 1 "R3" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/unclosed-fm"
printf -- '---\nname: unclosed-fm\ndescription: x\nlicense: Apache-2.0\n' > "$d/skills/unclosed-fm/SKILL.md"
assert_fail_rule "R3 missing closing ---" 1 "R3" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/missing-desc"
printf -- '---\nname: missing-desc\nlicense: Apache-2.0\n---\n' > "$d/skills/missing-desc/SKILL.md"
assert_fail_rule "R3 missing description" 1 "R3" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/empty-lic"
printf -- '---\nname: empty-lic\ndescription: x\nlicense: ""\n---\n' > "$d/skills/empty-lic/SKILL.md"
assert_fail_rule "R3 empty license" 1 "R3" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/empty-multi"
printf -- '---\nname: empty-multi\ndescription: >\nlicense: Apache-2.0\n---\n' > "$d/skills/empty-multi/SKILL.md"
assert_fail_rule "R3 empty multiline indicator" 1 "R3" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/mismatch-name"
printf -- '---\nname: other-slug\ndescription: x\nlicense: Apache-2.0\n---\n' > "$d/skills/mismatch-name/SKILL.md"
assert_fail_rule "R3 name mismatch" 1 "R3" "$VALIDATOR" --root "$d"

next_case_dir
mkdir -p "$d/skills/dup-key"
printf -- '---\nname: dup-key\nname: dup-key\ndescription: x\nlicense: Apache-2.0\n---\n' > "$d/skills/dup-key/SKILL.md"
assert_fail_rule "R3 duplicate frontmatter key" 1 "R3" "$VALIDATOR" --root "$d"

# 8. R4 negative cases (in SKILL.md and assets/tpl.md)
for bad_path in "file:///tmp/a" "/home/alice/doc" "/Users/bob/doc" "/root/secret"; do
  next_case_dir
  create_valid_fixture "$d"
  printf '\nSee %s\n' "$bad_path" >> "$d/skills/valid-skill/SKILL.md"
  assert_fail_rule "R4 in SKILL.md ($bad_path)" 1 "R4" "$VALIDATOR" --root "$d"

  next_case_dir
  create_valid_fixture "$d"
  printf '\nSee %s\n' "$bad_path" >> "$d/skills/valid-skill/assets/tpl.md"
  assert_fail_rule "R4 in asset ($bad_path)" 1 "R4" "$VALIDATOR" --root "$d"
done

# 9. R5 negative cases (inline, blockquote, reference, absolute, tilde, traversal)
next_case_dir
create_valid_fixture "$d"
printf '\n[broken](assets/missing.md)\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 broken inline link" 1 "R5" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
printf '\n> [broken](assets/missing.md)\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 broken blockquote link" 1 "R5" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
printf '\n[r]: assets/missing.md\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 broken reference link" 1 "R5" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
printf '\n[abs](/etc/hosts)\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 absolute link" 1 "R5" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
printf '\n[t](~/foo)\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 tilde link" 1 "R5" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
printf '\n[empty]()\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 empty inline link target" 1 "R5" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
printf '\n[esc](../other/SKILL.md)\n' >> "$d/skills/valid-skill/SKILL.md"
assert_fail_rule "R5 parent traversal" 1 "R5" "$VALIDATOR" --root "$d"

# 10. R6 cases (orphan outside vs ignored .atl/.minisprints)
next_case_dir
create_valid_fixture "$d"
touch "$d/SKILL.md"
assert_fail_rule "R6 orphan in root" 1 "R6" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
mkdir -p "$d/docs"
touch "$d/docs/SKILL.md"
assert_fail_rule "R6 orphan in docs/" 1 "R6" "$VALIDATOR" --root "$d"

next_case_dir
create_valid_fixture "$d"
mkdir -p "$d/.atl" "$d/.minisprints"
touch "$d/.atl/SKILL.md" "$d/.minisprints/SKILL.md"
assert_pass "R6 ignores .atl and .minisprints" "$VALIDATOR" --root "$d"

# 11. Multi-failure accumulation (R4 + R5 + R6 in a single run)
next_case_dir
create_valid_fixture "$d"
touch "$d/SKILL.md"
printf '\n[broken](assets/missing.md)\nSee /home/alice/x\n' >> "$d/skills/valid-skill/SKILL.md"
TESTS_RUN=$((TESTS_RUN + 1))
multi_err="$TMP_BASE/multi_err"
multi_rc=0
"$VALIDATOR" --root "$d" >/dev/null 2>"$multi_err" || multi_rc=$?
if [[ "$multi_rc" -ne 1 ]] || ! grep -Fq '[FAIL][R4]' "$multi_err" || ! grep -Fq '[FAIL][R5]' "$multi_err" || ! grep -Fq '[FAIL][R6]' "$multi_err"; then
  printf 'FAIL [multi-failure accumulation]: rc=%d\n' "$multi_rc" >&2
  cat "$multi_err" >&2
  TESTS_FAILED=$((TESTS_FAILED + 1))
fi

if [[ "$TESTS_FAILED" -eq 0 ]]; then
  printf 'OK: all %d test(s) passed.\n' "$TESTS_RUN"
  exit 0
fi

printf 'FAILED: %d of %d test(s) failed.\n' "$TESTS_FAILED" "$TESTS_RUN" >&2
exit 1
