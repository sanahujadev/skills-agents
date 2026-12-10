# skills-agents

Portable dotfiles repository containing an LLM-first AI coding agent skill triad and a dependency-free multi-tool installer (`./install.sh`) designed for Linux and Fedora Workstation.

## Quick Start (< 2 min)

```bash
git clone <repo-url> skills-agents
cd skills-agents
./install.sh
./install.sh status
```

On an interactive terminal (`TTY`), `./install.sh` launches the inline TUI, autodetects installed tools, and materializes the full skill package with a single `Enter`. In non-interactive environments or scripts, pass `--all`, `--tools <csv>`, or `--custom-dir <dir>`.

## Product Posture & Support

- **Personal-first**: Built and maintained primarily for the author's daily workflows.
- **Linux-only by design**: Verified on Linux (Fedora Workstation priority) using Bash `5+` and standard POSIX/GNU utilities—zero `sudo`, zero external dependencies (`jq`, `python3`, `gum`, `fzf`), and zero network calls or `git pull` inside `./install.sh` (`git` syncs versions; `./install.sh` materializes locally). Windows is out of scope (manual copy only).
- **No-support SLA**: Issues are addressed solely at the author's discretion; improvements are welcome via Pull Request.

## Available Skills

| Skill | Path | Purpose |
| --- | --- | --- |
| `arquitecto-sprint` | `skills/arquitecto-sprint/` | `v4.3` — Leads conditional governance (`AGENTS.md`, `docs/technical-notes.md`), functional/technical PDRs under `docs/sprints/`, `.minisprints/` orders, `.minisprints/*-review.md` triage, ADR initialization, and autonomous post-commit progression. Opt-in MCP memory (Layer 3) with graceful degradation. |
| `arquitecto-revisor` | `skills/arquitecto-revisor/` | `v4.3` — Critical advisor auditing PDRs, `.minisprints/` orders, and `git diff --cached` statically (without running tests/builds), persisting verdicts to `.minisprints/*-review.md` and certifying ADRs on disk upon `APROBADO para merge`. Opt-in MCP memory (Layers 1–3 read, Layer 2 write on merge) with graceful degradation. |
| `ingeniero-sprint` | `skills/ingeniero-sprint/` | `v2.1` — Executes `.minisprints/` orders and `.minisprints/*-review.md` feedback under conditional governance, integrates non-decisional adjustments, writes sociable `GIVEN/WHEN/THEN/WHY` tests, and stages clean increments with deterministic evidence. No MCP access. |

## Optional Architectural Memory (memory/)

The `memory/` Go subpackage provides an opt-in, statically linked `skills-memory` MCP server for architectural memory. It is isolated from `./install.sh` and from the skill catalog: nothing is installed or linked unless you run `memory/scripts/install-memory.sh`. `arquitecto-sprint` and `arquitecto-revisor` use it with graceful degradation when the binary is absent. See `memory/README.md` for installation and usage.

## Installer Usage & Tool Matrix

### Hub & Ownership Manifest

`./install.sh` materializes the full skill package as an indivisible unit under `~/.agents/skills/<slug>` in `copy` mode (default; disposable copies refreshed via `git pull && ./install.sh --all`) or `--dev-link` mode (live symlinks to `<repo>/skills/<slug>`). Managed state is tracked in `~/.agents/skills/.skills-agents.json` without embedded versions, git hashes, or `.bak` backups.

### Interactive TUI Controls

- Navigation & selection: `Up`/`Down`/`j`/`k` to move, `Space` or `1`–`7` to toggle a `symlink` tool, `a` to toggle all/none, `m` to switch `copy`/`dev-link`, `d` to toggle `--dry-run`, `c` to add a custom directory, `Enter` to confirm, `q`/`Esc` to cancel (`exit 130`).
- Reinstallations preload previous choices from `.skills-agents.json`; `hub-native` tools are shown as `[auto: hub-native]`.
- If unmanaged collisions exist, Screen 2 prompts `[s]` Skip (default), `[r]` Replace & adopt (zero `.bak`), or `[q]` Cancel.

### CLI Subcommands, Options & Exit Codes

- **Subcommands**: `install` (default), `status` (read-only diagnostics), `doctor` (alias for `status`), `uninstall` (zero-trace removal of managed entries).
- **Options**: `--all`, `--tools <csv>`, `--custom-dir <dir>` (repeatable), `--dev-link`, `--force`, `--dry-run`, `--yes` (`-y`), `--help` (`-h`).
- **Exit codes**: `0` success / healthy status / clean uninstall; `1` runtime, environment, corrupt-manifest, or degraded/not-installed status; `2` invalid CLI usage or boundary violation; `130` cancelled in TUI or interrupted by signal.

### Supported Tools Matrix (`10` slugs)

| Slug | Tool | Path (`~/...`) | Strategy |
| --- | --- | --- | --- |
| `antigravity-app` | Antigravity App | `.gemini/config/skills` | `symlink` |
| `antigravity-ide` | Antigravity IDE | `.gemini/antigravity-ide/skills` | `symlink` |
| `agy` | Antigravity CLI | `.gemini/config/skills` | `symlink` |
| `gemini-cli` | Gemini CLI | `.gemini/skills` | `hub-native` |
| `opencode` | OpenCode | `.config/opencode/skills` | `hub-native` |
| `pi` | Pi | `.pi/agent/skills` | `hub-native` |
| `claude-code` | Claude Code | `.claude/skills` | `symlink` |
| `codex` | Codex CLI | `.codex/skills` | `symlink` |
| `cursor` | Cursor | `.cursor/skills` | `symlink` |
| `windsurf` | Windsurf | `.codeium/windsurf/skills` | `symlink` |

Additional symlink targets outside the catalog can be added with `--custom-dir <dir>`. `hub-native` tools read `~/.agents/skills` directly without per-tool symlinks.

### Collisions, `.git` Preservation & `uninstall`

- Unmanaged entries are skipped with a warning by default (GNU Stow style); pass `--force` (or choose `[r]` in TUI) to replace and adopt them without creating `.bak` files.
- `~/.agents/skills/.git`, hidden metadata, and third-party skills are never modified or pruned.
- When `gentle-ai` is present in `PATH`, `install` and `uninstall` run `gentle-ai skill-registry refresh --force` non-fatally.
- `./install.sh uninstall` removes all managed symlinks, Hub copies, manifest, and empty installer-created directories.

## Repository Layout

- `install.sh` — Dependency-free Bash `5+` installer, TUI, status diagnostics, and uninstaller.
- `skills/` — Self-contained skill packages (`SKILL.md`, `assets/`, and `references/`).
- `remote/` — GitHub-first remote runner for the triad: `lib.sh` (pure contract library) and `poller.sh` (one-shot engine).
- `docs/sprints/` — Sprint PDRs and incremental ADRs documenting repository evolution.
- `tests/` — Automated validation scripts and isolated sociable test suites.
- `LICENSE` — Apache License 2.0 text.

## Remote Runner (Opt-In)

`remote/poller.sh` is a one-shot, GitHub-first runner for the triad. It is opt-in and requires a local `remote.conf`; nothing runs in the background. Two roles are supported:

- `run:revisor` — audits Issues and Pull Requests. On an approved PR that declares a single `ADR: docs/sprints/**/adr-NNN*.md` line, the runner certifies the ADR: the reviewer stays read-only, and the poller performs the commit and push (guarded by the `.git` integrity baseline and the `CERTIFIED_SHA` marker).
- `run:ingeniero` — primary executor. On an Issue labelled `state:go` it creates the `ms/issue-<N>` branch and a Pull Request with `Closes #<N>`; on a PR labelled `state:needs-changes` it pushes a correction commit to the PR branch. The allowlist comes from an `ALLOWED_PATHS:` / `END_ALLOWED_PATHS` block in the Issue or PR; writes stay inside it, symlinks are rejected, and diffs are secret-scanned before commit/push.
- `run:arquitecto` — sprint architect. On an Issue it can answer/governance-interview (`WAITING_HUMAN`) or push an `arch/issue-<N>` branch and a Pull Request (`READY_FOR_REVIEW`); on a PR it iterates docs on the PR branch. It may only create/modify `.md` files under `docs/sprints/`, and ADRs already marked `implementado` are protected. Configure it with `ARCHITECT_CMD`, `ARCHITECT_SKILL_DIR`, and `ARCHITECT_TIMEOUT_SEC`.

Multi-repo is opt-in via `REMOTE_REPOS`, a comma-separated list of `owner/repo` slugs. Each repository is processed in isolation with its own clone and `.git` integrity baseline under the data directory, per-repo deduplication, and failure isolation: an error in one repository is recorded and does not abort the tick for the others.

Configuration highlights: set `ENGINEER_CMD` (empty means no `run:ingeniero`, preserving reviewer-only setups), and keep `MAX_ENGINEER_RUNS` in `1..2` for a trusted-budget circuit breaker. `--dry-run` reports planned work without cloning, pushing, or mutating GitHub.

## Validation

```bash
./tests/test_remote_poller.sh
./tests/validate_skills.sh
./tests/test_validate_skills.sh
./tests/test_triad_skills.sh
./tests/test_install.sh
```

## License

Licensed under the [Apache License 2.0](LICENSE).
