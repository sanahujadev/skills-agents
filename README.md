# skills-agents

Personal dotfiles repository of reusable skills for AI coding agents.

## Product Posture & Support

- **Personal-first**: Designed and maintained primarily for the author's own workflows and tooling.
- **Linux-only by design**: Built and verified on Linux. Windows is out of scope; any use on other platforms is limited to manual copying.
- **No-support SLA**: Issues are addressed solely at the author's discretion and interest. Improvements and fixes are welcome via Pull Request.

## Available Skills

| Skill | Path | Purpose |
| --- | --- | --- |
| `arquitecto-sprint` | `skills/arquitecto-sprint/` | Designs technical solutions and leads structured sprints using pseudo-immutable PDRs, screen-emitted mini-sprint orders, and incremental cumulative ADRs. |
| `arquitecto-revisor` | `skills/arquitecto-revisor/` | Performs critical architectural reviews of PDRs, ADRs, and mini-sprint `git diff` implementations to enforce technical coherence and prevent technical debt. |

## Repository Layout

- `skills/` — Self-contained skill packages (`SKILL.md` and `assets/`).
- `docs/sprints/` — Sprint PDRs and incremental ADRs documenting repository evolution.
- `tests/` — Automated validation scripts and test suites (to be populated in Mini-Sprint 2).

## Manual Installation (Interim)

Until the interactive `./install.sh` installer is introduced in Sprints `003`–`004`, copy or symlink the desired skill directories into `~/.agents/skills/`:

```bash
cp -r skills/* ~/.agents/skills/
```

## Validation

Automated structural validation (`./tests/validate_skills.sh` and `./tests/test_validate_skills.sh`) will be added in **Mini-Sprint 2** of Sprint `001`.

## License

Licensed under the [Apache License 2.0](LICENSE).
