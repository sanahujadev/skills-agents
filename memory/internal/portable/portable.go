// Package portable implements versioned JSON snapshots of the architectural memory
// for moving facts between machines without collisions.
//
// A snapshot never carries machine-local state (repos.root_path,
// repos.last_ingested_sha), internal keys (edges.id, nodes_fts) or autoincremental
// identities. Import is transactional (BEGIN IMMEDIATE) and idempotent across the
// newest|skip|overwrite conflict policies.
package portable

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

// SchemaVersion is the only snapshot schema this package reads or writes.
const SchemaVersion = 1

var (
	ErrInvalidLayers         = errors.New("portable: invalid layers")
	ErrInvalidConflictPolicy = errors.New("portable: invalid conflict policy")
)

// ConflictPolicy selects how Import resolves an already-present row.
type ConflictPolicy string

const (
	ConflictNewest    ConflictPolicy = "newest"
	ConflictSkip      ConflictPolicy = "skip"
	ConflictOverwrite ConflictPolicy = "overwrite"
)

// Snapshot is the canonical, deterministic JSON v1 representation.
type Snapshot struct {
	SchemaVersion int            `json:"schema_version"`
	ExportedAt    string         `json:"exported_at"`
	Filters       ExportFilters  `json:"filters"`
	Repos         []SnapshotRepo `json:"repos"`
	Nodes         []SnapshotNode `json:"nodes"`
	Edges         []SnapshotEdge `json:"edges"`
}

// ExportFilters records what was requested (not the referential closure).
type ExportFilters struct {
	Layers []int  `json:"layers"`
	Repo   string `json:"repo"`
}

// SnapshotRepo is the minimal repo metadata carried by a snapshot.
type SnapshotRepo struct {
	Slug      string `json:"slug"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// SnapshotNode is a complete node payload; RefOnly is true only for layer-1 nodes
// pulled in to satisfy foreign keys.
type SnapshotNode struct {
	ID             string  `json:"id"`
	Layer          int     `json:"layer"`
	Kind           string  `json:"kind"`
	RepoSlug       *string `json:"repo_slug"`
	Title          string  `json:"title"`
	Body           string  `json:"body"`
	Source         string  `json:"source"`
	Status         string  `json:"status"`
	VerifiedCommit string  `json:"verified_commit"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	RefOnly        bool    `json:"ref_only"`
}

// SnapshotEdge omits edges.id; identity is (from_id, to_id, relation).
type SnapshotEdge struct {
	FromID    string `json:"from_id"`
	ToID      string `json:"to_id"`
	Relation  string `json:"relation"`
	Layer     int    `json:"layer"`
	Source    string `json:"source"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

// ExportOptions configure Export and WriteSnapshotFile.
type ExportOptions struct {
	Layers  []int
	Repo    string
	OutPath string
}

// ExportReport is the machine-readable summary produced by the CLI.
type ExportReport struct {
	Path          string        `json:"path"`
	SchemaVersion int           `json:"schema_version"`
	Filters       ExportFilters `json:"filters"`
	Repos         int           `json:"repos"`
	Nodes         int           `json:"nodes"`
	RefOnlyNodes  int           `json:"ref_only_nodes"`
	Edges         int           `json:"edges"`
}

// ImportOptions configure Import.
type ImportOptions struct {
	OnConflict ConflictPolicy
	DryRun     bool
}

// TableCounts holds per-table merge counters.
type TableCounts struct {
	Inserted int `json:"inserted"`
	Updated  int `json:"updated"`
	Skipped  int `json:"skipped"`
}

// ImportReport is the result of an Import (real or dry-run).
type ImportReport struct {
	DryRun        bool        `json:"dry_run"`
	Repos         TableCounts `json:"repos"`
	Nodes         TableCounts `json:"nodes"`
	Edges         TableCounts `json:"edges"`
	UnlinkedRepos []string    `json:"unlinked_repos"`
}

var repoSlugRe = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)

// ValidateExportLayers normalizes the requested layers. nil means the default
// {2,3}; an explicit empty subset is rejected; only non-empty subsets of {2,3}
// are accepted. The returned slice is a new ascending copy.
func ValidateExportLayers(layers []int) ([]int, error) {
	if layers == nil {
		return []int{2, 3}, nil
	}
	if len(layers) == 0 {
		return nil, fmt.Errorf("%w: empty layer subset", ErrInvalidLayers)
	}
	seen := make(map[int]bool, len(layers))
	for _, l := range layers {
		if l != 2 && l != 3 {
			return nil, fmt.Errorf("%w: layer %d not allowed (only 2 and 3)", ErrInvalidLayers, l)
		}
		if seen[l] {
			return nil, fmt.Errorf("%w: duplicate layer %d", ErrInvalidLayers, l)
		}
		seen[l] = true
	}
	out := make([]int, 0, len(seen))
	for _, l := range []int{2, 3} {
		if seen[l] {
			out = append(out, l)
		}
	}
	return out, nil
}

// ValidateSnapshot enforces every pre-transactional invariant of a snapshot.
func ValidateSnapshot(s *Snapshot) error {
	if s == nil {
		return fmt.Errorf("%w: nil snapshot", domain.ErrInvalidNode)
	}
	if s.SchemaVersion != SchemaVersion {
		return fmt.Errorf("%w: unsupported schema_version %d", domain.ErrInvalidNode, s.SchemaVersion)
	}

	seenSlugs := make(map[string]bool, len(s.Repos))
	for _, r := range s.Repos {
		if !repoSlugRe.MatchString(r.Slug) {
			return fmt.Errorf("%w: invalid repo slug %q", domain.ErrInvalidNode, r.Slug)
		}
		if seenSlugs[r.Slug] {
			return fmt.Errorf("%w: duplicate repo slug %q", domain.ErrInvalidNode, r.Slug)
		}
		seenSlugs[r.Slug] = true
		if err := validateTimestamp("repo.created_at", r.CreatedAt); err != nil {
			return err
		}
		if err := validateTimestamp("repo.updated_at", r.UpdatedAt); err != nil {
			return err
		}
	}

	seenIDs := make(map[string]bool, len(s.Nodes))
	for _, n := range s.Nodes {
		if strings.TrimSpace(n.ID) == "" {
			return fmt.Errorf("%w: empty node id", domain.ErrInvalidNode)
		}
		if seenIDs[n.ID] {
			return fmt.Errorf("%w: duplicate node id %q", domain.ErrInvalidNode, n.ID)
		}
		seenIDs[n.ID] = true
		if !domain.Layer(n.Layer).Valid() {
			return fmt.Errorf("%w: node %q invalid layer %d", domain.ErrInvalidLayer, n.ID, n.Layer)
		}
		kindLayer, err := domain.LayerForKind(domain.NodeKind(n.Kind))
		if err != nil {
			return fmt.Errorf("%w: node %q: %v", domain.ErrInvalidNode, n.ID, err)
		}
		if int(kindLayer) != n.Layer {
			return fmt.Errorf("%w: node %q kind %q belongs to layer %d, got %d", domain.ErrInvalidNode, n.ID, n.Kind, kindLayer, n.Layer)
		}
		if !domain.Status(n.Status).Valid() {
			return fmt.Errorf("%w: node %q invalid status %q", domain.ErrInvalidNode, n.ID, n.Status)
		}
		if strings.TrimSpace(n.Source) == "" {
			return fmt.Errorf("%w: node %q empty source", domain.ErrInvalidNode, n.ID)
		}
		if n.RefOnly != (n.Layer == 1) {
			return fmt.Errorf("%w: node %q ref_only must be true iff layer == 1", domain.ErrInvalidNode, n.ID)
		}
		if err := validateTimestamp("node.created_at", n.CreatedAt); err != nil {
			return fmt.Errorf("node %q: %w", n.ID, err)
		}
		if err := validateTimestamp("node.updated_at", n.UpdatedAt); err != nil {
			return fmt.Errorf("node %q: %w", n.ID, err)
		}
	}

	seenEdges := make(map[string]bool, len(s.Edges))
	for _, e := range s.Edges {
		if strings.TrimSpace(e.FromID) == "" {
			return fmt.Errorf("%w: edge with empty from_id", domain.ErrInvalidEdge)
		}
		if strings.TrimSpace(e.ToID) == "" {
			return fmt.Errorf("%w: edge with empty to_id", domain.ErrInvalidEdge)
		}
		if strings.TrimSpace(e.Relation) == "" {
			return fmt.Errorf("%w: edge with empty relation", domain.ErrInvalidEdge)
		}
		if strings.TrimSpace(e.Source) == "" {
			return fmt.Errorf("%w: edge %s->%s empty source", domain.ErrInvalidEdge, e.FromID, e.ToID)
		}
		if err := domain.ValidateEdgeLayer(domain.EdgeRelation(e.Relation), domain.Layer(e.Layer)); err != nil {
			return err
		}
		if err := validateTimestamp("edge.created_at", e.CreatedAt); err != nil {
			return fmt.Errorf("edge %s->%s: %w", e.FromID, e.ToID, err)
		}
		key := e.FromID + "\x00" + e.ToID + "\x00" + e.Relation
		if seenEdges[key] {
			return fmt.Errorf("%w: duplicate edge (%s, %s, %s)", domain.ErrInvalidEdge, e.FromID, e.ToID, e.Relation)
		}
		seenEdges[key] = true
	}
	return nil
}

func validateTimestamp(field, value string) error {
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		return fmt.Errorf("%w: %s is not RFC3339: %q", domain.ErrInvalidNode, field, value)
	}
	return nil
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Export reads a deterministic snapshot inside a read-only transaction.
func Export(ctx context.Context, db *sql.DB, opts ExportOptions) (*Snapshot, error) {
	layers, err := ValidateExportLayers(opts.Layers)
	if err != nil {
		return nil, err
	}

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	nodes, err := selectNodes(ctx, tx, layers, opts.Repo)
	if err != nil {
		return nil, err
	}

	edges, missing, err := selectEdges(ctx, tx, nodes)
	if err != nil {
		return nil, err
	}

	for _, id := range missing {
		if _, ok := nodes[id]; ok {
			continue
		}
		n, err := loadSnapshotNode(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		nodes[id] = n
	}

	repos, err := loadRepos(ctx, tx, nodes)
	if err != nil {
		return nil, err
	}

	snap := &Snapshot{
		SchemaVersion: SchemaVersion,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Filters:       ExportFilters{Layers: layers, Repo: opts.Repo},
		Repos:         repos,
		Nodes:         make([]SnapshotNode, 0, len(nodes)),
		Edges:         edges,
	}
	for _, n := range nodes {
		snap.Nodes = append(snap.Nodes, n)
	}
	sort.Slice(snap.Nodes, func(i, j int) bool {
		if snap.Nodes[i].Layer != snap.Nodes[j].Layer {
			return snap.Nodes[i].Layer < snap.Nodes[j].Layer
		}
		return snap.Nodes[i].ID < snap.Nodes[j].ID
	})
	sort.Slice(snap.Edges, func(i, j int) bool {
		a, b := snap.Edges[i], snap.Edges[j]
		if a.Layer != b.Layer {
			return a.Layer < b.Layer
		}
		if a.FromID != b.FromID {
			return a.FromID < b.FromID
		}
		if a.ToID != b.ToID {
			return a.ToID < b.ToID
		}
		return a.Relation < b.Relation
	})
	return snap, nil
}

func selectNodes(ctx context.Context, q querier, layers []int, repo string) (map[string]SnapshotNode, error) {
	placeholders := make([]string, len(layers))
	args := make([]any, 0, len(layers)+1)
	for i, l := range layers {
		placeholders[i] = "?"
		args = append(args, l)
	}
	query := `SELECT id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at
		FROM nodes WHERE layer IN (` + strings.Join(placeholders, ",") + `)`
	if repo != "" {
		query += " AND repo_slug = ?"
		args = append(args, repo)
	}
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]SnapshotNode)
	for rows.Next() {
		n, err := scanSnapshotNode(rows)
		if err != nil {
			return nil, err
		}
		out[n.ID] = n
	}
	return out, rows.Err()
}

func selectEdges(ctx context.Context, q querier, nodes map[string]SnapshotNode) ([]SnapshotEdge, []string, error) {
	edges := make([]SnapshotEdge, 0)
	if len(nodes) == 0 {
		return edges, nil, nil
	}
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids)*2)
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	args = append(args, args[:len(ids)]...)
	in := strings.Join(placeholders, ",")
	query := `SELECT from_id, to_id, relation, layer, source, note, created_at FROM edges
		WHERE from_id IN (` + in + `) OR to_id IN (` + in + `)
		ORDER BY layer, from_id, to_id, relation`
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	missingSet := make(map[string]bool)
	for rows.Next() {
		var e SnapshotEdge
		if err := rows.Scan(&e.FromID, &e.ToID, &e.Relation, &e.Layer, &e.Source, &e.Note, &e.CreatedAt); err != nil {
			return nil, nil, err
		}
		edges = append(edges, e)
		if _, ok := nodes[e.FromID]; !ok {
			missingSet[e.FromID] = true
		}
		if _, ok := nodes[e.ToID]; !ok {
			missingSet[e.ToID] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	missing := make([]string, 0, len(missingSet))
	for id := range missingSet {
		missing = append(missing, id)
	}
	sort.Strings(missing)
	return edges, missing, nil
}

func loadSnapshotNode(ctx context.Context, q querier, id string) (SnapshotNode, error) {
	row := q.QueryRowContext(ctx, `SELECT id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at FROM nodes WHERE id = ?`, id)
	n, err := scanSnapshotNode(row)
	if err != nil {
		return SnapshotNode{}, err
	}
	return n, nil
}

func loadRepos(ctx context.Context, q querier, nodes map[string]SnapshotNode) ([]SnapshotRepo, error) {
	slugSet := make(map[string]bool)
	for _, n := range nodes {
		if n.RepoSlug != nil && strings.TrimSpace(*n.RepoSlug) != "" {
			slugSet[*n.RepoSlug] = true
		}
	}
	out := make([]SnapshotRepo, 0, len(slugSet))
	if len(slugSet) == 0 {
		return out, nil
	}
	slugs := make([]string, 0, len(slugSet))
	for slug := range slugSet {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)
	placeholders := make([]string, len(slugs))
	args := make([]any, 0, len(slugs))
	for i, s := range slugs {
		placeholders[i] = "?"
		args = append(args, s)
	}
	rows, err := q.QueryContext(ctx, `SELECT slug, created_at, updated_at FROM repos WHERE slug IN (`+strings.Join(placeholders, ",")+`) ORDER BY slug`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r SnapshotRepo
		if err := rows.Scan(&r.Slug, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSnapshotNode(scanner rowScanner) (SnapshotNode, error) {
	var n SnapshotNode
	var repo sql.NullString
	if err := scanner.Scan(&n.ID, &n.Layer, &n.Kind, &repo, &n.Title, &n.Body, &n.Source, &n.Status, &n.VerifiedCommit, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return SnapshotNode{}, err
	}
	if repo.Valid {
		v := repo.String
		n.RepoSlug = &v
	}
	n.RefOnly = n.Layer == 1
	return n, nil
}

// WriteSnapshotFile serializes s atomically into outPath (or defaultDir when
// outPath is empty). It returns the final file path.
func WriteSnapshotFile(s *Snapshot, outPath string, defaultDir string) (string, error) {
	destFile, err := resolveDestFile(outPath, defaultDir)
	if err != nil {
		return "", err
	}
	destDir := filepath.Dir(destFile)
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(destDir, ".memory-export-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, destFile); err != nil {
		return "", err
	}
	cleanup = false
	return destFile, nil
}

func resolveDestFile(outPath, defaultDir string) (string, error) {
	target := outPath
	asDir := false
	if target == "" {
		target = defaultDir
		asDir = true
	} else if strings.HasSuffix(target, "/") || strings.HasSuffix(target, string(os.PathSeparator)) {
		asDir = true
	} else if info, err := os.Stat(target); err == nil && info.IsDir() {
		asDir = true
	}
	if !asDir {
		if strings.TrimSpace(target) == "" {
			return "", errors.New("portable: empty destination path")
		}
		return target, nil
	}
	if strings.TrimSpace(target) == "" {
		return "", errors.New("portable: empty destination directory")
	}
	name, err := randomExportName()
	if err != nil {
		return "", err
	}
	return filepath.Join(target, name), nil
}

func randomExportName() (string, error) {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("memory-export-%s-%x.json", time.Now().UTC().Format("20060102T150405Z"), b), nil
}

// ReadSnapshotFile decodes strict JSON v1 and validates it before returning.
func ReadSnapshotFile(path string) (*Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var s Snapshot
	if err := dec.Decode(&s); err != nil {
		return nil, err
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("portable: unexpected trailing JSON value")
		}
		return nil, fmt.Errorf("portable: trailing data: %w", err)
	}
	if err := ValidateSnapshot(&s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Import merges s into db inside a single BEGIN IMMEDIATE transaction. Every
// query runs on the dedicated db.Conn, never on the shared store/db handle.
func Import(ctx context.Context, db *sql.DB, s *Snapshot, opts ImportOptions) (*ImportReport, error) {
	policy, err := normalizeConflictPolicy(opts.OnConflict)
	if err != nil {
		return nil, err
	}
	if err := ValidateSnapshot(s); err != nil {
		return nil, err
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	report := &ImportReport{DryRun: opts.DryRun, UnlinkedRepos: make([]string, 0)}

	repoSet, err := importRepos(ctx, conn, s, report)
	if err != nil {
		return nil, err
	}
	if err := importNodes(ctx, conn, s, policy, repoSet, report); err != nil {
		return nil, err
	}
	if err := importEdges(ctx, conn, s, policy, report); err != nil {
		return nil, err
	}

	var end string
	if opts.DryRun {
		end = "ROLLBACK"
	} else {
		end = "COMMIT"
	}
	if _, err := conn.ExecContext(ctx, end); err != nil {
		return nil, err
	}
	committed = true

	sort.Strings(report.UnlinkedRepos)
	return report, nil
}

func normalizeConflictPolicy(p ConflictPolicy) (ConflictPolicy, error) {
	switch p {
	case "", ConflictNewest:
		return ConflictNewest, nil
	case ConflictSkip:
		return ConflictSkip, nil
	case ConflictOverwrite:
		return ConflictOverwrite, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidConflictPolicy, p)
	}
}

func importRepos(ctx context.Context, q querier, s *Snapshot, report *ImportReport) (map[string]bool, error) {
	repoSet := make(map[string]bool)
	rows, err := q.QueryContext(ctx, `SELECT slug FROM repos`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			rows.Close()
			return nil, err
		}
		repoSet[slug] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for _, r := range s.Repos {
		if repoSet[r.Slug] {
			report.Repos.Skipped++
			continue
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO repos(slug, root_path, last_ingested_sha, created_at, updated_at) VALUES(?,?,?,?,?)`,
			r.Slug, "", "", r.CreatedAt, r.UpdatedAt); err != nil {
			return nil, err
		}
		repoSet[r.Slug] = true
		report.Repos.Inserted++
		report.UnlinkedRepos = append(report.UnlinkedRepos, r.Slug)
	}
	return repoSet, nil
}

type existingNode struct {
	layer          int
	kind           string
	repoSlug       sql.NullString
	title          string
	body           string
	source         string
	status         string
	verifiedCommit string
	createdAt      string
	updatedAt      string
}

func importNodes(ctx context.Context, q querier, s *Snapshot, policy ConflictPolicy, repoSet map[string]bool, report *ImportReport) error {
	for _, n := range s.Nodes {
		repoSlug := normalizeRepoSlug(n.RepoSlug)
		if repoSlug != "" && !repoSet[repoSlug] {
			return fmt.Errorf("%w: node %q references unknown repo %q", domain.ErrInvalidNode, n.ID, repoSlug)
		}

		existing, found, err := loadExistingNode(ctx, q, n.ID)
		if err != nil {
			return err
		}
		if !found {
			if _, err := q.ExecContext(ctx, `INSERT INTO nodes(id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
				n.ID, n.Layer, n.Kind, nullRepoArg(repoSlug), n.Title, n.Body, n.Source, n.Status, n.VerifiedCommit, n.CreatedAt, n.UpdatedAt); err != nil {
				return err
			}
			report.Nodes.Inserted++
			continue
		}

		if n.Layer == 1 {
			report.Nodes.Skipped++
			continue
		}
		if existing.layer != n.Layer {
			return fmt.Errorf("%w: node %q cannot change layer %d -> %d", domain.ErrInvalidNode, n.ID, existing.layer, n.Layer)
		}

		switch policy {
		case ConflictSkip:
			report.Nodes.Skipped++
		case ConflictOverwrite:
			if nodeDiffers(existing, n, repoSlug) {
				if err := updateNode(ctx, q, n, repoSlug); err != nil {
					return err
				}
				report.Nodes.Updated++
			} else {
				report.Nodes.Skipped++
			}
		case ConflictNewest:
			incoming, err := time.Parse(time.RFC3339, n.UpdatedAt)
			if err != nil {
				return err
			}
			current, err := time.Parse(time.RFC3339, existing.updatedAt)
			if err != nil {
				return err
			}
			if incoming.After(current) {
				if err := updateNode(ctx, q, n, repoSlug); err != nil {
					return err
				}
				report.Nodes.Updated++
			} else {
				report.Nodes.Skipped++
			}
		}
	}
	return nil
}

func loadExistingNode(ctx context.Context, q querier, id string) (existingNode, bool, error) {
	var e existingNode
	err := q.QueryRowContext(ctx, `SELECT layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at FROM nodes WHERE id = ?`, id).
		Scan(&e.layer, &e.kind, &e.repoSlug, &e.title, &e.body, &e.source, &e.status, &e.verifiedCommit, &e.createdAt, &e.updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return existingNode{}, false, nil
	}
	if err != nil {
		return existingNode{}, false, err
	}
	return e, true, nil
}

func nodeDiffers(existing existingNode, n SnapshotNode, repoSlug string) bool {
	return existing.kind != n.Kind ||
		nullString(existing.repoSlug) != repoSlug ||
		existing.title != n.Title ||
		existing.body != n.Body ||
		existing.source != n.Source ||
		existing.status != n.Status ||
		existing.verifiedCommit != n.VerifiedCommit ||
		existing.updatedAt != n.UpdatedAt
}

func updateNode(ctx context.Context, q querier, n SnapshotNode, repoSlug string) error {
	_, err := q.ExecContext(ctx, `UPDATE nodes SET kind = ?, repo_slug = ?, title = ?, body = ?, source = ?, status = ?, verified_commit = ?, updated_at = ? WHERE id = ?`,
		n.Kind, nullRepoArg(repoSlug), n.Title, n.Body, n.Source, n.Status, n.VerifiedCommit, n.UpdatedAt, n.ID)
	return err
}

type existingEdge struct {
	layer  int
	source string
	note   string
}

func importEdges(ctx context.Context, q querier, s *Snapshot, policy ConflictPolicy, report *ImportReport) error {
	nodeSet, err := loadNodeIDSet(ctx, q)
	if err != nil {
		return err
	}
	for _, e := range s.Edges {
		if !nodeSet[e.FromID] {
			return fmt.Errorf("%w: edge from %q does not exist", domain.ErrInvalidEdge, e.FromID)
		}
		if !nodeSet[e.ToID] {
			return fmt.Errorf("%w: edge to %q does not exist", domain.ErrInvalidEdge, e.ToID)
		}

		existing, found, err := loadExistingEdge(ctx, q, e)
		if err != nil {
			return err
		}
		if !found {
			if _, err := q.ExecContext(ctx, `INSERT INTO edges(from_id, to_id, relation, layer, source, note, created_at) VALUES(?,?,?,?,?,?,?)`,
				e.FromID, e.ToID, e.Relation, e.Layer, e.Source, e.Note, e.CreatedAt); err != nil {
				return err
			}
			report.Edges.Inserted++
			continue
		}

		switch policy {
		case ConflictSkip, ConflictNewest:
			report.Edges.Skipped++
		case ConflictOverwrite:
			if existing.layer != e.Layer || existing.source != e.Source || existing.note != e.Note {
				if _, err := q.ExecContext(ctx, `UPDATE edges SET layer = ?, source = ?, note = ? WHERE from_id = ? AND to_id = ? AND relation = ?`,
					e.Layer, e.Source, e.Note, e.FromID, e.ToID, e.Relation); err != nil {
					return err
				}
				report.Edges.Updated++
			} else {
				report.Edges.Skipped++
			}
		}
	}
	return nil
}

func loadNodeIDSet(ctx context.Context, q querier) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM nodes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func loadExistingEdge(ctx context.Context, q querier, e SnapshotEdge) (existingEdge, bool, error) {
	var x existingEdge
	err := q.QueryRowContext(ctx, `SELECT layer, source, note FROM edges WHERE from_id = ? AND to_id = ? AND relation = ?`,
		e.FromID, e.ToID, e.Relation).Scan(&x.layer, &x.source, &x.note)
	if errors.Is(err, sql.ErrNoRows) {
		return existingEdge{}, false, nil
	}
	if err != nil {
		return existingEdge{}, false, err
	}
	return x, true, nil
}

func normalizeRepoSlug(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func nullRepoArg(slug string) any {
	if slug == "" {
		return nil
	}
	return slug
}

func nullString(v sql.NullString) string {
	if !v.Valid {
		return ""
	}
	return v.String
}
