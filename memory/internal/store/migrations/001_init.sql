CREATE TABLE IF NOT EXISTS repos (
    slug TEXT PRIMARY KEY,
    root_path TEXT NOT NULL,
    last_ingested_sha TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS nodes (
    id TEXT PRIMARY KEY,
    layer INTEGER NOT NULL CHECK (layer IN (1, 2, 3)),
    kind TEXT NOT NULL,
    repo_slug TEXT REFERENCES repos(slug) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    source TEXT NOT NULL CHECK (length(trim(source)) > 0),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'needs_review', 'superseded')),
    verified_commit TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CHECK (
        (layer = 1 AND kind IN ('repo', 'file', 'commit', 'adr', 'pdr')) OR
        (layer = 2 AND kind IN ('invariant', 'gotcha', 'runbook', 'incident')) OR
        (layer = 3 AND kind IN ('contract', 'infra', 'solution', 'glossary', 'dead_end', 'roadmap_item'))
    )
);

CREATE INDEX IF NOT EXISTS idx_nodes_repo_layer ON nodes(repo_slug, layer);
CREATE INDEX IF NOT EXISTS idx_nodes_kind_status ON nodes(kind, status);

CREATE TABLE IF NOT EXISTS edges (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    to_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    relation TEXT NOT NULL,
    layer INTEGER NOT NULL CHECK (layer IN (1, 2, 3)),
    source TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE(from_id, to_id, relation),
    CHECK (
        (layer = 1 AND relation IN ('touches', 'implements', 'supersedes')) OR
        (layer = 2 AND relation IN ('applies_to', 'contradicts', 'supersedes')) OR
        (layer = 3 AND relation IN ('depends_on', 'defers', 'cross_repo_contract', 'supersedes'))
    )
);

CREATE INDEX IF NOT EXISTS idx_edges_from ON edges(from_id);
CREATE INDEX IF NOT EXISTS idx_edges_to ON edges(to_id);

CREATE VIRTUAL TABLE IF NOT EXISTS nodes_fts USING fts5(
    title,
    body,
    content='nodes',
    content_rowid='rowid'
);

CREATE TRIGGER IF NOT EXISTS nodes_ai AFTER INSERT ON nodes BEGIN
    INSERT INTO nodes_fts(rowid, title, body) VALUES (new.rowid, new.title, new.body);
END;

CREATE TRIGGER IF NOT EXISTS nodes_ad AFTER DELETE ON nodes BEGIN
    INSERT INTO nodes_fts(nodes_fts, rowid, title, body) VALUES ('delete', old.rowid, old.title, old.body);
END;

CREATE TRIGGER IF NOT EXISTS nodes_au AFTER UPDATE ON nodes BEGIN
    INSERT INTO nodes_fts(nodes_fts, rowid, title, body) VALUES ('delete', old.rowid, old.title, old.body);
    INSERT INTO nodes_fts(rowid, title, body) VALUES (new.rowid, new.title, new.body);
END;
