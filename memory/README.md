# `memory/` — Architectural Memory (opt-in)

`memory/` is an isolated, **opt-in** Go subpackage that builds `skills-memory`, a
deterministic, role-projected index of architectural knowledge for this monorepo.
It is **not** a skill and is not part of the hot path: `install.sh`, the five Bash
test suites, `README.md` (root), `T7` and `#36` are untouched. Nothing here runs
unless you build and invoke `skills-memory` explicitly.

The binary is static (`CGO_ENABLED=0`) and uses the pure-Go `modernc.org/sqlite`
driver with FTS5 (roughly 10 MB per platform build). The database is SQLite in WAL
mode with embedded, idempotent migrations.

## Ownership boundary

- **Layer 1 (hard, deterministic):** written **only** by the ingestor (`ingest`),
  from Git history and `docs/sprints/**/adr-*.md` / `pdr-*.md`. It records `repo`,
  `file`, `commit`, `adr` and `pdr` nodes plus `touches` / `implements` edges and
  minimal metadata (never full PDR/ADR bodies or diffs).
- **Layer 2 (soft, curated):** invariants, gotchas, runbooks and incidents. Written
  and re-verified by `@Revisor Técnico` (`reviewer`) and the human operator.
- **Layer 3 (macro):** cross-repo contracts, infra, solutions, glossary, dead-ends
  and deferred roadmap items. Written by `@Arquitecto` (`architect`) and the human
  operator.

| Role        | Reads            | Writes / transitions        |
| ----------- | ---------------- | --------------------------- |
| `architect` | layer 3 only     | layer 3 only                |
| `reviewer`  | layers 1, 2, 3   | layer 2 (and re-verify it)  |
| `human`     | layers 1, 2, 3   | layers 2 and 3 (never L1)   |
| `engineer`  | rejected         | rejected (`exit 2`)         |

`--role` is mandatory for every command except `ingest`; there is no default role.
`repo add` / `repo remove` are trusted repository-registration operations gated by
`--role human`; they manage the Layer-1 `repo` anchor and history cursor.

## Build

```bash
cd memory
CGO_ENABLED=0 go build -o ~/.local/bin/skills-memory ./cmd/skills-memory
```

## Configuration

- Database: `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/memory.db`
  (override with `--db <path>` or `SKILLS_MEMORY_DB`).
- Role: `--role architect|reviewer|human` or `SKILLS_MEMORY_ROLE` (mandatory except
  `ingest`).
- Output: `--json` for deterministic machine-readable output.
- Global flags (`--db`, `--role`, `--json`) may appear **before or after** the
  subcommand.

## Commands

```bash
# Repository lifecycle (human)
skills-memory --role human repo add /abs/path/to/repo [--slug owner/repo] [--json]
skills-memory --role architect repo list [--json]
skills-memory --role human repo remove owner/repo [--purge-soft] [--json]

# Deterministic Layer-1 ingestion (no role required)
skills-memory ingest --repo owner/repo [--max-commits N] [--json]
skills-memory ingest --all [--json]

# Layer 2/3 memory (role-gated)
skills-memory --role reviewer remember --kind invariant --title "..." --body "..." \
  --source "adr:008" --repo owner/repo --applies-to "file:owner/repo:remote/poller.sh"
skills-memory --role architect remember --kind contract --title "..." --source "adr:010"

skills-memory --role reviewer link --from <id> --to <id> --relation contradicts --source "..."
skills-memory --role reviewer status --id <id> --set needs_review [--verified-commit <sha>]

# Queries (role projections)
skills-memory --role reviewer recall "poller" [--repo owner/repo] [--kind invariant] [--json]
skills-memory --role reviewer impact remote/poller.sh --repo owner/repo [--json]
skills-memory --role reviewer context-pack remote/poller.sh --repo owner/repo [--json]
skills-memory --role architect roadmap [--repo owner/repo] [--status active] [--json]
```

Notes:

- `remember` targets layers 2 and 3 only; Layer 1 is reserved for `ingest`.
  `--applies-to` links the new fact (Layer 2) to a Layer-1 anchor such as a `file:`
  or `adr:` node. For Layer-3 relations use `link`.
- `link` derives the edge layer from its endpoints; `supersedes` requires both
  endpoints in the same layer and fails closed otherwise.
- `repo remove` is non-destructive: it deletes Layer-1 nodes and preserves Layer-2/3
  facts with `repo_slug = NULL` and `needs_review` (superseded facts keep their
  status). Use `--purge-soft` to remove soft facts too.
- `ingest` advances its cursor to the last processed commit when `--max-commits`
  truncates the range (`Incomplete: true`); a rebase/force-push triggers a clean
  re-ingestion of Layer 1 while preserving Layers 2 and 3.
- `architect` queries never expose Layer-1/2 data; `reviewer`/`human` queries return
  the full structured context, including an **Invariants of Layer 2** block with
  explicit `needs_review` markers.

## Exit codes

- `0` success.
- `1` operational error or not found.
- `2` invalid usage or forbidden role/layer (including `engineer`).

## Validation

```bash
cd memory
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

The MCP stdio transport is planned for Sprint 012 and the skill integration for
Sprint 013. Local embeddings are out of scope for now.
