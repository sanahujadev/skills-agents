// Package store implements the embedded SQLite persistence for the architectural
// memory index. It uses the pure-Go modernc.org/sqlite driver (no CGO) with FTS5.
//
// The store does structural validation (kind/layer, relation/layer, edge endpoints)
// but does not enforce the user-facing role matrix: role enforcement lives in the CLI
// and query layers. The *As methods are role-aware conveniences for those callers.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var (
	ErrRepoNotFound = errors.New("store: repo not found")
	ErrNodeNotFound = errors.New("store: node not found")
)

// Store wraps the SQLite database.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the database, applies the PRAGMAs and runs pending
// migrations idempotently.
func Open(dbPath string) (*Store, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, errors.New("store: empty db path")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	// One connection keeps foreign_keys and busy_timeout in effect for every query.
	db.SetMaxOpenConns(1)
	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode=WAL;").Scan(&journalMode); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA busy_timeout=5000;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return err
	}
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		version, err := migrationVersion(name)
		if err != nil {
			return err
		}
		var applied int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM schema_migrations WHERE version = ?`, version).Scan(&applied); err != nil {
			return err
		}
		if applied > 0 {
			continue
		}
		content, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		// The embedded migrations separate top-level statements with a blank line, so
		// trigger bodies (which contain internal semicolons) stay intact.
		for _, stmt := range strings.Split(string(content), "\n\n") {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("store: migration %s failed: %w", name, err)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`, version, nowString()); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func migrationVersion(name string) (int, error) {
	base := strings.SplitN(name, "_", 2)[0]
	v, err := strconv.Atoi(base)
	if err != nil {
		return 0, fmt.Errorf("store: invalid migration name %q", name)
	}
	return v, nil
}

// AddRepo upserts the repository row and its layer-1 repo node.
func (s *Store) AddRepo(ctx context.Context, repo domain.Repo) error {
	slug := strings.TrimSpace(repo.Slug)
	if slug == "" {
		return fmt.Errorf("%w: empty repo slug", domain.ErrInvalidNode)
	}
	if strings.TrimSpace(repo.RootPath) == "" {
		return fmt.Errorf("%w: empty root path", domain.ErrInvalidNode)
	}
	now := nowString()
	createdAt := repo.CreatedAt
	if createdAt == "" {
		createdAt = now
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO repos(slug, root_path, last_ingested_sha, created_at, updated_at) VALUES(?,?,?,?,?)
		ON CONFLICT(slug) DO UPDATE SET root_path = excluded.root_path, last_ingested_sha = CASE WHEN excluded.last_ingested_sha = '' THEN repos.last_ingested_sha ELSE excluded.last_ingested_sha END, updated_at = excluded.updated_at`,
		slug, repo.RootPath, repo.LastIngestedSHA, createdAt, now); err != nil {
		return err
	}
	node := domain.Node{
		ID:             "repo:" + slug,
		Layer:          domain.LayerHard,
		Kind:           domain.KindRepo,
		RepoSlug:       &slug,
		Title:          slug,
		Body:           "",
		Source:         "repo:" + slug,
		Status:         domain.StatusActive,
		VerifiedCommit: "",
		CreatedAt:      createdAt,
		UpdatedAt:      now,
	}
	if err := upsertNodeTx(ctx, tx, node); err != nil {
		return err
	}
	return tx.Commit()
}

// ListRepos returns every registered repository ordered by slug.
func (s *Store) ListRepos(ctx context.Context) ([]domain.Repo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug, root_path, last_ingested_sha, created_at, updated_at FROM repos ORDER BY slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Repo
	for rows.Next() {
		var r domain.Repo
		if err := rows.Scan(&r.Slug, &r.RootPath, &r.LastIngestedSHA, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetRepo returns one repository or ErrRepoNotFound.
func (s *Store) GetRepo(ctx context.Context, slug string) (domain.Repo, error) {
	var r domain.Repo
	err := s.db.QueryRowContext(ctx, `SELECT slug, root_path, last_ingested_sha, created_at, updated_at FROM repos WHERE slug = ?`, slug).
		Scan(&r.Slug, &r.RootPath, &r.LastIngestedSHA, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Repo{}, ErrRepoNotFound
	}
	if err != nil {
		return domain.Repo{}, err
	}
	return r, nil
}

// UpdateRepoLastIngestedSHA advances the incremental cursor for a repo.
func (s *Store) UpdateRepoLastIngestedSHA(ctx context.Context, slug, sha string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE repos SET last_ingested_sha = ?, updated_at = ? WHERE slug = ?`, sha, nowString(), slug)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrRepoNotFound
	}
	return nil
}

// ListLayer2NodesApplyingTo returns every layer-2 node connected to targetNodeID via
// an applies_to edge (active, needs_review and superseded alike; callers filter).
func (s *Store) ListLayer2NodesApplyingTo(ctx context.Context, targetNodeID string) ([]domain.Node, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT n.id, n.layer, n.kind, n.repo_slug, n.title, n.body, n.source, n.status, n.verified_commit, n.created_at, n.updated_at
		FROM edges e JOIN nodes n ON n.id = e.from_id
		WHERE e.to_id = ? AND e.relation = 'applies_to' AND n.layer = 2
		ORDER BY n.id`, targetNodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Node
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// DeleteLayer1CommitsForRepo removes the layer-1 commit nodes of a repo (used after a
// rebase/force-push, C2). File/ADR/PDR anchors and layers 2-3 are preserved.
func (s *Store) DeleteLayer1CommitsForRepo(ctx context.Context, slug string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM nodes WHERE repo_slug = ? AND layer = 1 AND kind = 'commit'`, slug)
	return err
}

// RemoveRepo removes a repository without destroying soft knowledge (C6).
//
// purgeSoft=false: layer 2/3 facts are detached (repo_slug = NULL); only active ones
// are moved to needs_review (superseded/needs_review keep their status). Layer-1 file
// nodes are retained (detached) so cross-layer applies_to edges survive; other layer-1
// nodes are deleted. The repo row is then removed.
//
// purgeSoft=true: every node of the repo is deleted.
func (s *Store) RemoveRepo(ctx context.Context, slug string, purgeSoft bool) error {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return fmt.Errorf("%w: empty repo slug", domain.ErrInvalidNode)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowString()
	if purgeSoft {
		if _, err := tx.ExecContext(ctx, `DELETE FROM nodes WHERE repo_slug = ?`, slug); err != nil {
			return err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET repo_slug = NULL, status = CASE WHEN status = 'active' THEN 'needs_review' ELSE status END, updated_at = ? WHERE repo_slug = ? AND layer IN (2, 3)`, now, slug); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET repo_slug = NULL, updated_at = ? WHERE repo_slug = ? AND layer = 1 AND kind = 'file'`, now, slug); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM nodes WHERE repo_slug = ? AND layer = 1 AND kind <> 'file'`, slug); err != nil {
			return err
		}
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM repos WHERE slug = ?`, slug)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrRepoNotFound
	}
	return tx.Commit()
}

// UpsertNode performs structural validation and an idempotent upsert (trusted path
// used by the ingestor and tests). User-facing callers should use UpsertNodeAs.
func (s *Store) UpsertNode(ctx context.Context, node domain.Node) error {
	if err := domain.ValidateNode(node); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := upsertNodeTx(ctx, tx, node); err != nil {
		return err
	}
	return tx.Commit()
}

// UpsertNodeAs applies the role write matrix before the structural upsert.
func (s *Store) UpsertNodeAs(ctx context.Context, role domain.Role, node domain.Node) error {
	if err := domain.CanWriteNode(role, node.Layer); err != nil {
		return err
	}
	return s.UpsertNode(ctx, node)
}

func upsertNodeTx(ctx context.Context, tx *sql.Tx, node domain.Node) error {
	now := nowString()
	createdAt := node.CreatedAt
	if createdAt == "" {
		createdAt = now
	}
	updatedAt := node.UpdatedAt
	if updatedAt == "" {
		updatedAt = now
	}
	var repoArg any
	if node.RepoSlug != nil {
		repoArg = *node.RepoSlug
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO nodes(id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET layer = excluded.layer, kind = excluded.kind, repo_slug = excluded.repo_slug, title = excluded.title, body = excluded.body, source = excluded.source, status = excluded.status, verified_commit = excluded.verified_commit, updated_at = excluded.updated_at`,
		node.ID, int(node.Layer), string(node.Kind), repoArg, node.Title, node.Body, node.Source, string(node.Status), node.VerifiedCommit, createdAt, updatedAt)
	return err
}

// GetNode returns one node or ErrNodeNotFound.
func (s *Store) GetNode(ctx context.Context, id string) (domain.Node, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at FROM nodes WHERE id = ?`, id)
	n, err := scanNode(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Node{}, ErrNodeNotFound
	}
	if err != nil {
		return domain.Node{}, err
	}
	return n, nil
}

// UpdateNodeStatus sets the lifecycle status and verified commit (the caller passes
// the repo HEAD when re-verifying needs_review -> active, M4).
func (s *Store) UpdateNodeStatus(ctx context.Context, id string, status domain.Status, verifiedCommit string) error {
	if !status.Valid() {
		return fmt.Errorf("%w: invalid status %q", domain.ErrInvalidNode, status)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE nodes SET status = ?, verified_commit = ?, updated_at = ? WHERE id = ?`, string(status), verifiedCommit, nowString(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNodeNotFound
	}
	return nil
}

// UpdateNodeStatusAs resolves the node, enforces the lifecycle matrix from its current
// layer/status and updates it. Layer 1 is never mutable by user roles (C6/M6). This
// replaces the unused MS1 signature and is the role-aware entry point for the CLI.
func (s *Store) UpdateNodeStatusAs(ctx context.Context, role domain.Role, id string, to domain.Status, verifiedCommit string) error {
	node, err := s.GetNode(ctx, id)
	if err != nil {
		return err
	}
	if err := domain.CanTransitionStatus(role, node.Layer, node.Status, to); err != nil {
		return err
	}
	return s.UpdateNodeStatus(ctx, id, to, verifiedCommit)
}

// DeleteNode deletes a node; incident edges cascade.
func (s *Store) DeleteNode(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM nodes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNodeNotFound
	}
	return nil
}

// DeleteNodeAs enforces the delete matrix before deletion.
func (s *Store) DeleteNodeAs(ctx context.Context, role domain.Role, layer domain.Layer, id string) error {
	if err := domain.CanDeleteNode(role, layer); err != nil {
		return err
	}
	return s.DeleteNode(ctx, id)
}

// UpsertEdge validates the relation/layer pair and both endpoint layers, then upserts.
func (s *Store) UpsertEdge(ctx context.Context, edge domain.Edge) error {
	fromLayer, err := s.nodeLayer(ctx, edge.FromID)
	if err != nil {
		return err
	}
	toLayer, err := s.nodeLayer(ctx, edge.ToID)
	if err != nil {
		return err
	}
	if err := domain.ValidateEdgeEndpoints(edge.Relation, edge.Layer, fromLayer, toLayer); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowString()
	createdAt := edge.CreatedAt
	if createdAt == "" {
		createdAt = now
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO edges(from_id, to_id, relation, layer, source, note, created_at)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(from_id, to_id, relation) DO UPDATE SET layer = excluded.layer, source = excluded.source, note = excluded.note`,
		edge.FromID, edge.ToID, string(edge.Relation), int(edge.Layer), edge.Source, edge.Note, createdAt); err != nil {
		return err
	}
	return tx.Commit()
}

// UpsertEdgeAs applies the role edge matrix before the structural upsert.
func (s *Store) UpsertEdgeAs(ctx context.Context, role domain.Role, edge domain.Edge) error {
	if err := domain.CanWriteEdge(role, edge.Layer, edge.Relation); err != nil {
		return err
	}
	return s.UpsertEdge(ctx, edge)
}

// DeleteEdge removes an edge if it exists. A missing edge is a no-op (A2) so a
// rename without a prior relation, or a double rename, never breaks ingestion.
func (s *Store) DeleteEdge(ctx context.Context, fromID, toID string, rel domain.EdgeRelation) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM edges WHERE from_id = ? AND to_id = ? AND relation = ?`, fromID, toID, string(rel))
	return err
}

func (s *Store) nodeLayer(ctx context.Context, id string) (domain.Layer, error) {
	var layer int
	err := s.db.QueryRowContext(ctx, `SELECT layer FROM nodes WHERE id = ?`, id).Scan(&layer)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w: %s", ErrNodeNotFound, id)
	}
	if err != nil {
		return 0, err
	}
	return domain.Layer(layer), nil
}

// ListEdgesForNode returns edges where the node is either endpoint.
func (s *Store) ListEdgesForNode(ctx context.Context, nodeID string) ([]domain.Edge, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, from_id, to_id, relation, layer, source, note, created_at FROM edges WHERE from_id = ? OR to_id = ? ORDER BY id`, nodeID, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Edge
	for rows.Next() {
		var e domain.Edge
		var rel string
		var layer int
		if err := rows.Scan(&e.ID, &e.FromID, &e.ToID, &rel, &layer, &e.Source, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Relation = domain.EdgeRelation(rel)
		e.Layer = domain.Layer(layer)
		out = append(out, e)
	}
	return out, rows.Err()
}

// ListNodesByFilter returns nodes filtered by layer (required), optional repo/kinds,
// superseded exclusion and an optional limit, ordered by id for determinism.
func (s *Store) ListNodesByFilter(ctx context.Context, layers []domain.Layer, repoSlug string, kinds []domain.NodeKind, includeSuperseded bool, limit int) ([]domain.Node, error) {
	if len(layers) == 0 {
		return nil, nil
	}
	args := make([]any, 0, len(layers)+len(kinds)+3)
	placeholders := make([]string, len(layers))
	for i, l := range layers {
		placeholders[i] = "?"
		args = append(args, int(l))
	}
	q := fmt.Sprintf(`SELECT id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at FROM nodes WHERE layer IN (%s)`, strings.Join(placeholders, ","))
	if repoSlug != "" {
		q += " AND repo_slug = ?"
		args = append(args, repoSlug)
	}
	if len(kinds) > 0 {
		kph := make([]string, len(kinds))
		for i, k := range kinds {
			kph[i] = "?"
			args = append(args, string(k))
		}
		q += fmt.Sprintf(" AND kind IN (%s)", strings.Join(kph, ","))
	}
	if !includeSuperseded {
		q += " AND status <> 'superseded'"
	}
	q += " ORDER BY id"
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Node
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ListEdgesByTarget returns edges whose to_id is toID, optionally filtered by relation.
func (s *Store) ListEdgesByTarget(ctx context.Context, toID string, relations []domain.EdgeRelation) ([]domain.Edge, error) {
	return s.listEdges(ctx, "to_id", toID, relations)
}

// ListEdgesBySource returns edges whose from_id is fromID, optionally filtered.
func (s *Store) ListEdgesBySource(ctx context.Context, fromID string, relations []domain.EdgeRelation) ([]domain.Edge, error) {
	return s.listEdges(ctx, "from_id", fromID, relations)
}

func (s *Store) listEdges(ctx context.Context, column, id string, relations []domain.EdgeRelation) ([]domain.Edge, error) {
	args := []any{id}
	q := fmt.Sprintf(`SELECT id, from_id, to_id, relation, layer, source, note, created_at FROM edges WHERE %s = ?`, column)
	if len(relations) > 0 {
		ph := make([]string, len(relations))
		for i, r := range relations {
			ph[i] = "?"
			args = append(args, string(r))
		}
		q += fmt.Sprintf(" AND relation IN (%s)", strings.Join(ph, ","))
	}
	q += " ORDER BY id"
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Edge
	for rows.Next() {
		var e domain.Edge
		var rel string
		var layer int
		if err := rows.Scan(&e.ID, &e.FromID, &e.ToID, &rel, &layer, &e.Source, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Relation = domain.EdgeRelation(rel)
		e.Layer = domain.Layer(layer)
		out = append(out, e)
	}
	return out, rows.Err()
}

// SearchFTS runs an FTS5 MATCH restricted to the allowed layers, with optional
// repo/kind filters. The query is sanitized (each term quoted) so punctuation cannot
// break or panic the FTS5 parser.
func (s *Store) SearchFTS(ctx context.Context, query string, allowedLayers []domain.Layer, repoSlug, kind string, includeSuperseded bool, limit int) ([]domain.Node, error) {
	ftsQuery := sanitizeFTSQuery(query)
	if ftsQuery == "" || len(allowedLayers) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(allowedLayers))
	args := make([]any, 0, len(allowedLayers)+4)
	args = append(args, ftsQuery)
	for i, l := range allowedLayers {
		placeholders[i] = "?"
		args = append(args, int(l))
	}
	q := fmt.Sprintf(`SELECT n.id, n.layer, n.kind, n.repo_slug, n.title, n.body, n.source, n.status, n.verified_commit, n.created_at, n.updated_at
		FROM nodes_fts JOIN nodes n ON n.rowid = nodes_fts.rowid
		WHERE nodes_fts MATCH ? AND n.layer IN (%s)`, strings.Join(placeholders, ","))
	if repoSlug != "" {
		q += " AND n.repo_slug = ?"
		args = append(args, repoSlug)
	}
	if kind != "" {
		q += " AND n.kind = ?"
		args = append(args, kind)
	}
	if !includeSuperseded {
		q += " AND n.status <> 'superseded'"
	}
	q += " ORDER BY nodes_fts.rank"
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Node
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func sanitizeFTSQuery(query string) string {
	fields := strings.Fields(query)
	if len(fields) == 0 {
		return ""
	}
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.ReplaceAll(f, `"`, `""`)
		parts = append(parts, `"`+f+`"`)
	}
	return strings.Join(parts, " AND ")
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNode(scanner rowScanner) (domain.Node, error) {
	var n domain.Node
	var layer int
	var kind, status string
	var repo sql.NullString
	if err := scanner.Scan(&n.ID, &layer, &kind, &repo, &n.Title, &n.Body, &n.Source, &status, &n.VerifiedCommit, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return domain.Node{}, err
	}
	n.Layer = domain.Layer(layer)
	n.Kind = domain.NodeKind(kind)
	n.Status = domain.Status(status)
	if repo.Valid {
		v := repo.String
		n.RepoSlug = &v
	}
	return n, nil
}

func nowString() string { return time.Now().UTC().Format(time.RFC3339) }
