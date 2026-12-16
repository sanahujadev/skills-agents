# `memory/` — Architectural Memory (opt-in)

`memory/` is an isolated, **opt-in** Go subpackage that builds `skills-memory`, a
deterministic, role-projected index of architectural knowledge for this monorepo.
It is **not** a skill and is not part of the hot path: `install.sh`, the five Bash
test suites, `README.md` (root), `T7` and `#36` are untouched. Nothing here runs
unless you build/install and invoke `skills-memory` explicitly.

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

## Build & opt-in install

The installer builds a static binary and installs it **outside `$PATH`** by design
(engineer isolation). It is idempotent and atomic (`mktemp` + `mv`):

```bash
./memory/scripts/install-memory.sh
# default target:
#   ${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory
./memory/scripts/install-memory.sh --bin-dir /custom/dir   # override
./memory/scripts/install-memory.sh --dry-run               # validate only
```

Equivalent manual build to the same out-of-`$PATH` location:

```bash
cd memory
CGO_ENABLED=0 go build \
  -o "${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/bin/skills-memory" \
  ./cmd/skills-memory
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

## Portability (`export` / `import`)

`skills-memory` snapshots the index to a versioned JSON file and merges it back on
another machine, idempotently and without machine-local state.

```bash
# Export layers 2 and 3 (default), optionally scoped to one repo
skills-memory --role human export [--layers 2,3] [--repo owner/repo] [--out <path>] [--json]
skills-memory --role reviewer export --out /tmp/memory.json

# Import (human only); preview with --dry-run first
skills-memory --role human import --dry-run snapshot.json
skills-memory --role human import --on-conflict overwrite --in snapshot.json
```

- **Roles are mandatory and narrowed per subcommand:** `export` accepts
  `human | reviewer`; `import` accepts `human` only. A missing, forbidden or
  `engineer` role exits `2` **before** the database is opened or created.
- **`--layers`:** a non-empty subset of `{2,3}` (default `2,3`). Passing `1`, an
  empty value, a duplicate or a non-numeric layer exits `2`.
- **`--on-conflict`:** `newest` (default), `skip` or `overwrite`. `overwrite` is
  conditional (only rows whose mutable fields differ are updated) and Layer-1 nodes
  are never updated.
- **`--dry-run`:** applies the merge inside the transaction and rolls it back; the
  counters match a real import and the visible tables stay untouched.
- **`--json`:** `export` prints an `ExportReport` and `import` prints an
  `ImportReport`; in JSON mode `stdout` carries only JSON (errors go to `stderr`).
- **Default export path:**
  `${XDG_DATA_HOME:-$HOME/.local/share}/skills-agents-memory/exports/memory-export-<UTC>-<4hex>.json`.
  `--out` may name a file, an existing directory, or a path ending in `/`. `export`
  requires the database to already exist and never creates it as a side effect.
- **Snapshot JSON v1 (`schema_version: 1`)** omits `edges.id`, `nodes_fts`,
  `repos.root_path` and `repos.last_ingested_sha`. Layer-1 nodes enter the snapshot
  only through referential closure with `ref_only: true`; cross-repo Layer-3
  contracts are included complete. Unknown fields are rejected on import.
- **Unlinked repos:** repositories inserted by `import` start with `root_path=""`.
  Bind each reported `unlinked_repos` entry locally with
  `skills-memory --role human repo add <local-path> --slug <slug>` and then
  `skills-memory ingest --repo <slug>`.

## MCP connection (`skills-memory setup-mcp`)

`skills-memory --role human setup-mcp` idempotently merges the two managed MCP
entries (`skills-memory-architect`, `skills-memory-reviewer`) into the OpenCode and
Antigravity configs. It never opens or creates the SQLite database, so it works on a
fresh machine and can reconnect MCPs after reinstalling the binary without
recompiling.

```bash
skills-memory --role human setup-mcp [--client all|opencode|antigravity] \
  [--opencode-config <path>] [--antigravity-config <path>] \
  [--bin-path <path>] [--dry-run] [--json]
```

- **Defaults:** OpenCode `${XDG_CONFIG_HOME:-~/.config}/opencode/opencode.json`
  (`"mcp"` container) and Antigravity `~/.gemini/config/mcp_config.json`
  (`"mcpServers"` container). `--bin-path` defaults to the resolved executable.
- **Safe merge:** only the two managed entries are written; every other root key and
  container entry (`context7`, `engram`, ...) is preserved verbatim. The managed
  entries are canonical: updating them replaces the whole entry, dropping any extra
  fields a user added inside those two entries.
- **Idempotent:** when both managed entries already match semantically, it reports
  `unchanged` and writes nothing.
- **Backups + atomic writes:** before an update it writes
  `<config>.bak.<YYYYMMDDTHHMMSSZ>.<4hex>` (`0600`) and replaces the file atomically
  (temp in the same dir + rename, preserving permissions).
- **Fail-closed:** an invalid/corrupt JSON, a `.jsonc` (comments/trailing commas), a
  `null` root, or a non-object `"mcp"`/`"mcpServers"` is never rewritten; it reports
  `error_invalid_json`/`error_invalid_container`, exits `1`, and prints a copyable
  snippet.
- **Missing config / dry-run:** a missing config is `skipped_missing` with a snippet
  (never created); `--dry-run` reports `would_update` without writing.
- **Role:** `--role human` is mandatory (`exit 2` otherwise); `--json` prints the
  structured report (even for fail-closed runs).
- **`zmem` alias:** `memory/scripts/install-memory.sh --install-alias` adds an
  interactive `zmem` function to bash/zsh (or a fish function); remove it with
  `--uninstall-alias`. The binary stays outside `$PATH` (`C1`).

## Dashboard (`skills-memory ui`)

`skills-memory --role human ui` serves an ephemeral, 100% read-only dashboard bound
strictly to `127.0.0.1`. It prints the URL and stops cleanly with `Ctrl+C` (SIGINT)
or SIGTERM.

```bash
skills-memory --role human ui [--port 8787] [--db <path>]
```

- **Role:** `--role human` is mandatory; any other role (or missing) exits `2`
  **before** opening the database or the socket.
- **Bind & port:** always `127.0.0.1`; `--port` defaults to `8787` and must be in
  `0..65535` (`--port 0` picks a free port and prints the real URL).
- **Existing DB only:** a missing database exits `1`; `ui` never creates one.
- **No JSON mode:** `--json` is rejected (`exit 2`); stdout carries the URL.
- **Read-only surface:** only `GET`/`HEAD` (`405` otherwise), unknown routes `404`,
  non-loopback `Host` `403`, strict CSP without inline styles. Views: **Needs
  Review**, **Nodes**, **Edges**, **Repositories**, instant FTS5 search and a
  per-concept panel with incoming/outgoing edges plus a per-layer impact summary.
- **Curation stays in the CLI:** stale facts show a copyable, POSIX-quoted
  `skills-memory --role human status --id '...' --set active` hint.

## MCP server (`skills-memory mcp`)

`skills-memory mcp --role <architect|reviewer|human> [--db <path>]` serves the tool
catalog over JSON-RPC 2.0 on stdin/stdout. `SKILLS_MEMORY_ROLE`/`SKILLS_MEMORY_DB`
may be used instead of the flags. The role is immutable server-side:

- `stdout` is reserved strictly for JSON-RPC frames; diagnostics go to `stderr`.
- A missing, `engineer` or unknown role exits `2` **before** reading `stdin`.
- `tools/call` arguments containing `role` are rejected (`isError: true`) without
  invoking the tool.

| Tool | architect | reviewer | human |
| --- | --- | --- | --- |
| `memory_recall` | yes | yes | yes |
| `memory_impact` | yes | yes | yes |
| `memory_context_pack` | yes | yes | yes |
| `memory_roadmap` | yes | yes | yes |
| `memory_repos` | yes (no `root_path`) | yes (no `root_path`) | yes (`root_path`) |
| `memory_remember` | L3 only | L2 only | L2 + L3 |
| `memory_link` | L3 relations | L2 relations | L2 + L3 relations |
| `memory_status` | L3 | L2 | L2 + L3 |
| `memory_ingest` | no | yes | yes |
| `memory_delete` | no | no | yes (L2/L3) |

`memory_repos` hides `root_path` from non-`human` roles. `memory_delete` is human
only and rejects Layer 1.

## Client setup (`opencode` & Antigravity)

Copy the matching template and replace `/ABS/PATH/TO/...` with the absolute path
printed by `install-memory.sh`:

- `memory/examples/opencode-mcp.json` — two instances,
  `skills-memory-architect` and `skills-memory-reviewer`, in the `opencode` `mcp`
  object with `type: "local"` and `command: [...]`.
- `memory/examples/antigravity-mcp.json` — the same two instances in the
  `mcpServers` object with `command` + `args`.

Notes:

- The `opencode` template targets the **V1** schema (`mcp.<name>`, `enabled`,
  `type: "local"`, `command: [...]`), as used by `opencode` 1.17.10. If you migrate
  to a V2 schema (`mcp.servers` + `disabled`), adapt the template.
- The Antigravity template uses the common `mcpServers` + `command`/`args` shape.
  The installer test validates the JSON shape, not the Antigravity loader; confirm
  your Antigravity version's config file path/version and adapt if needed.

## Engineer isolation (`C1`)

Three layers of defense keep the memory MCP away from `@Ingeniero`:

1. **Out of `$PATH`:** the binary installs under the data directory, not `~/.local/bin`.
2. **Never seed it:** do **not** register this MCP in the `AGENT_CONFIG_SEED` used by
   `run:ingeniero`, nor in any `@Ingeniero` profile. In this repository the seed is
   `~/.config/opencode`; registering the memory MCP in that live config would make the
   engineer inherit it. Register it in a profile/file **excluded** from the seed, or
   use a curated seed directory that does not contain it. Being out of `$PATH` is not
   enough if the seeded config contains the server.
3. **OS-level residual:** without `AGENT_SANDBOX_CMD` (e.g. `bwrap`/container), a
   non-confined process with `bash` could still invoke absolute paths if it knows
   them; `AGENT_SANDBOX_CMD` closes that residual vector at the OS level.

## Exit codes

- `0` success.
- `1` operational error or not found.
- `2` invalid usage or forbidden role/layer (including `engineer`).

## Validation

```bash
cd memory
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
# from the repo root (or by absolute path from /tmp):
./memory/scripts/test_install_memory.sh
```

The installer test validates the opt-in install and both MCP templates. It requires
`jq` for JSON validation and fails early with a clear message if `jq` is missing.

## Migration from Engram

For a one-off migration from Engram (export → `go run ./cmd/engram-migrate convert`
→ quarantine review → import) and for unifying databases across machines with
`scrub-check` and explicit human confirmation, follow the step-by-step runbook
[`docs/runbooks/migracion-engram-zmem.md`](../docs/runbooks/migracion-engram-zmem.md).
It also covers per-role/MCP/UI verification and the assisted `disable-engram` cutover.

## Roadmap

The MCP `stdio` transport is implemented in Sprint 012. Integration with the
`arquitecto-sprint` / `arquitecto-revisor` skills is planned for Sprint 013. Local
embeddings are out of scope for now.
