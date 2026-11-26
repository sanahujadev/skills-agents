#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C

# Structural validator for skill packages under skills/ (rules R1-R6).
# Requires Bash 5+ and standard GNU coreutils (realpath, find, grep, sort).
# Known limitation (R4): scans regular files via `find -type f` without following symlinks.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

usage() {
  cat <<'EOF'
Usage: validate_skills.sh [OPTIONS]

Validate all skill packages under skills/ against structural invariants R1-R6.

Options:
  --root <dir>   Repository root directory to validate (default: parent of tests/)
  -h, --help     Show this help message and exit 0

Exit codes:
  0  All validations passed
  1  One or more structural rule violations found
  2  Invalid CLI usage or nonexistent root directory
EOF
}

while [[ $# -gt 0 ]]; do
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
      ROOT_DIR="$(cd "$2" && pwd)"
      shift 2
      ;;
    *)
      printf 'Error: unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

FAILURES=0

report_failure() {
  local rule="$1"
  local path="$2"
  local detail="$3"
  printf '[FAIL][%s] %s: %s\n' "$rule" "$path" "$detail" >&2
  FAILURES=$((FAILURES + 1))
}

trim_ws() {
  local s="$1"
  s="${s#"${s%%[![:space:]]*}"}"
  s="${s%"${s##*[![:space:]]}"}"
  printf '%s' "$s"
}

validate_r5_dest() {
  local raw_dest="$1"
  local skill_md_rel="$2"
  local line_no="$3"
  local entry="$4"
  local entry_real="$5"
  local slug="$6"

  local dest
  dest="$(trim_ws "$raw_dest")"

  # Strip optional trailing Markdown link title: [text](url "title")
  local title_re='^(<[^>]+>|[^[:space:]]+)[[:space:]]+["'\''(].*$'
  if [[ "$dest" =~ $title_re ]]; then
    dest="${BASH_REMATCH[1]}"
  fi

  # Strip enclosing angle brackets <...>
  local angle_re='^<(.*)>$'
  if [[ "$dest" =~ $angle_re ]]; then
    dest="${BASH_REMATCH[1]}"
  fi

  # Exempt external URLs, mailto, and same-document anchors
  local exempt_re='^(http://|https://|mailto:|#)'
  if [[ "$dest" =~ $exempt_re ]]; then
    return 0
  fi

  if [[ -z "$dest" ]]; then
    report_failure "R5" "$skill_md_rel:$line_no" "Empty link target"
    return 0
  fi

  # (a) Reject absolute or home-relative paths
  if [[ "$dest" == /* || "$dest" == ~* ]]; then
    report_failure "R5" "$skill_md_rel:$line_no" "Link target '$dest' must be relative to skill package"
    return 0
  fi

  # (b) Reject parent directory traversal (..)
  local traversal_re='(^|/)\.\.(/|$)'
  if [[ "$dest" =~ $traversal_re ]]; then
    report_failure "R5" "$skill_md_rel:$line_no" "Link target '$dest' cannot traverse outside skill package (..)"
    return 0
  fi

  # (c) Verify physical existence and canonical confinement within skills/<slug>/
  local rel_target="${dest%%#*}"
  if [[ -z "$rel_target" ]]; then
    report_failure "R5" "$skill_md_rel:$line_no" "Link target '$dest' has empty path component"
    return 0
  fi

  local target_real
  target_real="$(realpath -m "$entry/$rel_target")"
  if [[ ! -e "$entry/$rel_target" ]] || { [[ "$target_real" != "$entry_real"/* ]] && [[ "$target_real" != "$entry_real" ]]; }; then
    report_failure "R5" "$skill_md_rel:$line_no" "Link target '$dest' does not exist inside skills/$slug/"
  fi
}

validate_frontmatter() {
  local skill_md="$1"
  local skill_md_rel="$2"
  local slug="$3"

  FM_END_LINE=0
  local -a lines=()
  local line
  while IFS= read -r line || [[ -n "$line" ]]; do
    lines+=("$line")
  done < "$skill_md"

  if [[ "${#lines[@]}" -eq 0 || "${lines[0]}" != "---" ]]; then
    report_failure "R3" "$skill_md_rel" "Line 1 must be exact frontmatter delimiter '---'"
    return 0
  fi

  local close_idx=-1
  local i
  for ((i = 1; i < ${#lines[@]}; i++)); do
    if [[ "${lines[$i]}" == "---" ]]; then
      close_idx="$i"
      break
    fi
  done

  if [[ "$close_idx" -lt 0 ]]; then
    report_failure "R3" "$skill_md_rel" "Missing closing frontmatter delimiter '---'"
    return 0
  fi

  FM_END_LINE=$((close_idx + 1))

  local -A seen_keys=()
  local -A key_values=()
  local key raw_val clean_val next_line

  for ((i = 1; i < close_idx; i++)); do
    line="${lines[$i]}"
    if [[ "$line" =~ ^([a-zA-Z0-9_-]+):[[:space:]]*(.*)$ ]]; then
      key="${BASH_REMATCH[1]}"
      raw_val="$(trim_ws "${BASH_REMATCH[2]}")"

      if [[ -n "${seen_keys[$key]:-}" ]]; then
        report_failure "R3" "$skill_md_rel" "Duplicate frontmatter key '$key'"
        continue
      fi
      seen_keys["$key"]=1

      if [[ "$raw_val" == ">" || "$raw_val" == ">-" || "$raw_val" == "|" || "$raw_val" == "|-" ]]; then
        if (( i + 1 < close_idx )); then
          next_line="${lines[$((i + 1))]}"
          if [[ "$next_line" =~ ^[[:space:]]+[^[:space:]] ]]; then
            key_values["$key"]="$(trim_ws "$next_line")"
          else
            key_values["$key"]=""
          fi
        else
          key_values["$key"]=""
        fi
      else
        if [[ "$raw_val" =~ ^\"(.*)\"$ ]]; then
          clean_val="${BASH_REMATCH[1]}"
        elif [[ "$raw_val" =~ ^\'(.*)\'$ ]]; then
          clean_val="${BASH_REMATCH[1]}"
        else
          clean_val="$raw_val"
        fi
        key_values["$key"]="$(trim_ws "$clean_val")"
      fi
    fi
  done

  local req_key
  for req_key in name description license; do
    if [[ -z "${seen_keys[$req_key]:-}" || -z "${key_values[$req_key]:-}" ]]; then
      report_failure "R3" "$skill_md_rel" "Missing or empty required frontmatter key '$req_key'"
    fi
  done

  if [[ -n "${key_values[name]:-}" && "${key_values[name]}" != "$slug" ]]; then
    report_failure "R3" "$skill_md_rel" "Frontmatter name '${key_values[name]}' does not match directory '$slug'"
  fi
}

validate_markdown_links() {
  local skill_md="$1"
  local skill_md_rel="$2"
  local entry="$3"
  local entry_real="$4"
  local slug="$5"
  local fm_end_line="$6"

  local line_no=0
  local in_fence=0
  local fence_char=""
  local fence_len=0
  local line rest match_str

  local fence_open_re='^ {0,3}(`{3,}|~{3,})'
  local ref_link_re='^[[:space:]]*\[[^]]+\]:[[:space:]]*(.+)$'
  local code_span_link_re='`\[[^`]*\]\([^`]*\)`'
  local inline_link_re='\[[^]]*\]\(([^)]*)\)'

  while IFS= read -r line || [[ -n "$line" ]]; do
    line_no=$((line_no + 1))
    if (( fm_end_line > 0 && line_no <= fm_end_line )); then
      continue
    fi

    if (( in_fence == 0 )); then
      if [[ "$line" =~ $fence_open_re ]]; then
        local marker="${BASH_REMATCH[1]}"
        in_fence=1
        fence_char="${marker:0:1}"
        fence_len="${#marker}"
        continue
      fi
    else
      local fence_close_re="^ {0,3}(${fence_char}{${fence_len},})[[:space:]]*$"
      if [[ "$line" =~ $fence_close_re ]]; then
        in_fence=0
        fence_char=""
        fence_len=0
      fi
      continue
    fi

    # Reference-style link definitions: [id]: target
    if [[ "$line" =~ $ref_link_re ]]; then
      validate_r5_dest "${BASH_REMATCH[1]}" "$skill_md_rel" "$line_no" "$entry" "$entry_real" "$slug"
      continue
    fi

    # Inline links anywhere on the line (paragraphs, blockquotes, tables, lists),
    # ignoring links wrapped as a whole inside inline code spans (`[x](y)`).
    rest="$line"
    while [[ "$rest" =~ $code_span_link_re ]]; do
      rest="${rest//"${BASH_REMATCH[0]}"/}"
    done
    while [[ "$rest" =~ $inline_link_re ]]; do
      match_str="${BASH_REMATCH[0]}"
      local link_target="${BASH_REMATCH[1]}"
      rest="${rest#*"$match_str"}"
      validate_r5_dest "$link_target" "$skill_md_rel" "$line_no" "$entry" "$entry_real" "$slug"
    done
  done < "$skill_md"
}

# R6: Check for orphan SKILL.md files outside skills/
while IFS= read -r orphan; do
  [[ -z "$orphan" ]] && continue
  report_failure "R6" "${orphan#"$ROOT_DIR"/}" "Orphan SKILL.md found outside skills/"
done < <(
  find "$ROOT_DIR" \
    \( -path "$ROOT_DIR/.git" -o -path "$ROOT_DIR/.atl" -o -path "$ROOT_DIR/.minisprints" -o -path "$ROOT_DIR/.vscode" -o -path "$ROOT_DIR/.idea" -o -path "$ROOT_DIR/skills" \) -prune \
    -o -name 'SKILL.md' -print | LC_ALL=C sort
)

# R1: Validate skills/ container
VALIDATED_COUNT=0
if [[ ! -d "$ROOT_DIR/skills" || -L "$ROOT_DIR/skills" ]]; then
  report_failure "R1" "skills" "skills/ directory is missing or is a symlink"
else
  mapfile -t entries < <(find "$ROOT_DIR/skills" -mindepth 1 -maxdepth 1 -print | LC_ALL=C sort)

  if [[ "${#entries[@]}" -eq 0 ]]; then
    report_failure "R1" "skills" "skills/ must contain at least one skill directory"
  else
    declare -a skill_dirs=()
    for entry in "${entries[@]}"; do
      if [[ -L "$entry" || ! -d "$entry" ]]; then
        report_failure "R1" "skills/$(basename "$entry")" "Entry directly under skills/ must be a real directory"
      else
        skill_dirs+=("$entry")
      fi
    done

    for entry in "${skill_dirs[@]}"; do
      VALIDATED_COUNT=$((VALIDATED_COUNT + 1))
      slug="$(basename "$entry")"
      skill_rel="skills/$slug"
      skill_md="$entry/SKILL.md"
      skill_md_rel="skills/$slug/SKILL.md"
      entry_real="$(realpath -m "$entry")"

      # R2: Strict kebab-case slug, root SKILL.md, no nested SKILL.md
      if [[ ! "$slug" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]]; then
        report_failure "R2" "$skill_rel" "Skill directory name must match strict kebab-case"
      fi

      has_valid_skill_md=0
      if [[ -f "$skill_md" && ! -L "$skill_md" && -r "$skill_md" && -s "$skill_md" ]]; then
        has_valid_skill_md=1
      else
        report_failure "R2" "$skill_md_rel" "Missing, empty, unreadable, or symlinked SKILL.md"
      fi

      while IFS= read -r nested; do
        [[ -z "$nested" ]] && continue
        report_failure "R2" "${nested#"$ROOT_DIR"/}" "Nested SKILL.md is forbidden inside a skill package"
      done < <(find "$entry" -mindepth 2 -name 'SKILL.md' -print | LC_ALL=C sort)

      # R3: Frontmatter validation
      FM_END_LINE=0
      if [[ "$has_valid_skill_md" -eq 1 ]]; then
        validate_frontmatter "$skill_md" "$skill_md_rel" "$slug"
      fi

      # R4: Forbid file:// URIs and machine-local user paths across skills/**
      R4_REGEX='(file://|(^|[^[:alnum:]_])(/home/[[:alnum:]._-]+|/Users/[[:alnum:]._-]+|/root(/|$)))'
      while IFS= read -r f; do
        [[ -z "$f" ]] && continue
        rc=0
        out="$(grep -IEn "$R4_REGEX" "$f")" || rc=$?
        if [[ "$rc" -eq 0 ]]; then
          while IFS= read -r match_line; do
            [[ -z "$match_line" ]] && continue
            line_no="${match_line%%:*}"
            report_failure "R4" "${f#"$ROOT_DIR"/}:$line_no" "Forbidden file:// URI or machine-local user path"
          done <<< "$out"
        elif [[ "$rc" -ge 2 ]]; then
          report_failure "R4" "${f#"$ROOT_DIR"/}" "Failed to scan file (grep exit $rc)"
        fi
      done < <(find "$entry" -type f | LC_ALL=C sort)

      # R5: Link confinement and existence in SKILL.md
      if [[ "$has_valid_skill_md" -eq 1 ]]; then
        validate_markdown_links "$skill_md" "$skill_md_rel" "$entry" "$entry_real" "$slug" "$FM_END_LINE"
      fi
    done
  fi
fi

if [[ "$FAILURES" -eq 0 ]]; then
  printf 'OK: validated %d skill package(s) under skills/.\n' "$VALIDATED_COUNT"
  exit 0
fi

exit 1
