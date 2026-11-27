# skills-agents

Personal dotfiles repository of reusable skills for AI coding agents.

## Product Posture & Support

- **Personal-first**: Designed and maintained primarily for the author's own workflows and tooling.
- **Linux-only by design**: Built and verified on Linux. Windows is out of scope; any use on other platforms is limited to manual copying.
- **No-support SLA**: Issues are addressed solely at the author's discretion and interest. Improvements and fixes are welcome via Pull Request.

## Available Skills

| Skill | Path | Purpose |
| --- | --- | --- |
| `arquitecto-sprint` | `skills/arquitecto-sprint/` | Leads conditional governance (`AGENTS.md`, `docs/technical-notes.md`), functional/technical PDRs under `docs/sprints/`, `.minisprints/` orders, triage of review findings, and ADR initialization. |
| `arquitecto-revisor` | `skills/arquitecto-revisor/` | Acts as critical advisor auditing PDRs, `.minisprints/` orders, and `git diff --cached` statically (without running tests/builds), and certifies ADRs on disk upon `APROBADO para merge`. |
| `ingeniero-sprint` | `skills/ingeniero-sprint/` | Executes `.minisprints/` orders under conditional governance, applies non-decisional adjustments, writes sociable `GIVEN/WHEN/THEN/WHY` tests, and stages clean increments with deterministic evidence. |

## Repository Layout

- `skills/` — Self-contained skill packages (`SKILL.md`, `assets/`, and `references/`).
- `docs/sprints/` — Sprint PDRs and incremental ADRs documenting repository evolution.
- `tests/` — Automated validation scripts and test suites.

## Manual Installation (Interim)

Until the interactive `./install.sh` installer is introduced in Sprints `004`–`005`, copy or symlink the desired skill directories into `~/.agents/skills/`:

```bash
cp -r skills/* ~/.agents/skills/
```

## Validation

Run the structural validator against the repository (or a custom directory via `--root <dir>`, see `--help`):

```bash
./tests/validate_skills.sh
```

Run the isolated structural test suite (independent of working directory):

```bash
./tests/test_validate_skills.sh
```

Run the triad contract validator and isolated test suite (`T1`–`T7`, supporting `--root <dir>` and `--help`):

```bash
./tests/test_triad_skills.sh
```

## License

Licensed under the [Apache License 2.0](LICENSE).
