package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func strptr(s string) *string { return &s }

func mustNode(t *testing.T, s *Store, n domain.Node) {
	t.Helper()
	if err := s.UpsertNode(context.Background(), n); err != nil {
		t.Fatalf("UpsertNode(%s): %v", n.ID, err)
	}
}

// GIVEN a fresh database with a repo, a layer-2 invariant and a layer-3 contract
// WHEN it is opened, closed and reopened
// THEN the migration applies once, the repo node exists and FTS5 filters by layer
// WHY MS1 requires idempotent migrations and a working FTS5 index without CGO
func TestOpenMigratesIdempotentlyAndFTS5(t *testing.T) {
	path := filepath.Join(t.TempDir(), "memory.db")
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.AddRepo(ctx, domain.Repo{Slug: "acme/site", RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	repoNode, err := s.GetNode(ctx, "repo:acme/site")
	if err != nil || repoNode.Kind != domain.KindRepo || repoNode.Layer != domain.LayerHard || repoNode.RepoSlug == nil {
		t.Fatalf("repo node = %+v, %v", repoNode, err)
	}
	mustNode(t, s, domain.Node{ID: "inv:fts", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: strptr("acme/site"), Title: "FTS invariant", Body: "la migracion es idempotente y segura", Source: "session:1", Status: domain.StatusActive})
	mustNode(t, s, domain.Node{ID: "contract:fts", Layer: domain.LayerMacro, Kind: domain.KindContract, RepoSlug: strptr("acme/site"), Title: "Contract", Body: "idempotente contrato", Source: "session:2", Status: domain.StatusActive})

	onlyL2, err := s.SearchFTS(ctx, "idempotente", []domain.Layer{domain.LayerGranular}, "", "", false, 10)
	if err != nil {
		t.Fatalf("SearchFTS L2: %v", err)
	}
	if len(onlyL2) != 1 || onlyL2[0].ID != "inv:fts" {
		t.Fatalf("layer-2 projection = %+v, want only inv:fts", onlyL2)
	}
	onlyL3, err := s.SearchFTS(ctx, "idempotente", []domain.Layer{domain.LayerMacro}, "", "", false, 10)
	if err != nil || len(onlyL3) != 1 || onlyL3[0].ID != "contract:fts" {
		t.Fatalf("layer-3 projection = %+v, %v", onlyL3, err)
	}
	all, err := s.SearchFTS(ctx, "idempotente", []domain.Layer{domain.LayerHard, domain.LayerGranular, domain.LayerMacro}, "", "", false, 10)
	if err != nil || len(all) != 2 {
		t.Fatalf("all-layer projection = %+v, %v", all, err)
	}

	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	var migrations int
	if err := reopened.db.QueryRow("SELECT COUNT(1) FROM schema_migrations").Scan(&migrations); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if migrations != 1 {
		t.Fatalf("schema_migrations = %d, want 1", migrations)
	}
	again, err := reopened.SearchFTS(ctx, "idempotente", []domain.Layer{domain.LayerGranular}, "", "", false, 10)
	if err != nil || len(again) != 1 {
		t.Fatalf("search after reopen = %+v, %v", again, err)
	}
}

// GIVEN the raw SQLite schema
// WHEN invalid kind/layer and relation/layer rows are inserted directly
// THEN SQLite CHECK constraints reject them independently of the domain
// WHY M1 is enforced twice (domain + DB) as defense in depth
func TestSQLiteCheckConstraints(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	_, err := s.db.ExecContext(ctx, `INSERT INTO nodes(id, layer, kind, title, body, source, status, verified_commit, created_at, updated_at)
		VALUES('bad-kind', 3, 'invariant', 't', '', 's', 'active', '', 'now', 'now')`)
	if err == nil {
		t.Fatal("SQLite CHECK must reject an invariant in layer 3")
	}
	mustNode(t, s, domain.Node{ID: "inv:edge", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "inv", Body: "b", Source: "s", Status: domain.StatusActive})
	mustNode(t, s, domain.Node{ID: "file:edge", Layer: domain.LayerHard, Kind: domain.KindFile, Title: "file", Body: "", Source: "s", Status: domain.StatusActive})
	_, err = s.db.ExecContext(ctx, `INSERT INTO edges(from_id, to_id, relation, layer, source, note, created_at)
		VALUES('inv:edge', 'file:edge', 'touches', 2, 's', '', 'now')`)
	if err == nil {
		t.Fatal("SQLite CHECK must reject touches in layer 2")
	}
}

// GIVEN a repo with layer-1, layer-2 (active + superseded) and layer-3 nodes plus an applies_to edge
// WHEN RemoveRepo runs non-destructively
// THEN L1 file nodes and applies_to edges survive, soft facts are detached and only active ones become needs_review
// WHY A2 prevents knowledge loss and avoids resurrecting superseded facts
func TestRemoveRepoSoftPreservesAppliesTo(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	const slug = "acme/site"
	if err := s.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	file := domain.Node{ID: "file:acme/site:src/app.go", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: strptr(slug), Title: "src/app.go", Body: "", Source: "git:abc", Status: domain.StatusActive}
	commit := domain.Node{ID: "commit:acme/site:abc123456789", Layer: domain.LayerHard, Kind: domain.KindCommit, RepoSlug: strptr(slug), Title: "abc1234", Body: "subject", Source: "git:abc", Status: domain.StatusActive}
	inv := domain.Node{ID: "inv:1", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: strptr(slug), Title: "inv", Body: "the app is idempotent", Source: "session:1", Status: domain.StatusActive}
	sup := domain.Node{ID: "inv:2", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: strptr(slug), Title: "old", Body: "old", Source: "session:1", Status: domain.StatusSuperseded}
	contract := domain.Node{ID: "contract:1", Layer: domain.LayerMacro, Kind: domain.KindContract, RepoSlug: strptr(slug), Title: "contract", Body: "cross repo", Source: "session:1", Status: domain.StatusActive}
	for _, n := range []domain.Node{file, commit, inv, sup, contract} {
		mustNode(t, s, n)
	}
	if err := s.UpsertEdge(ctx, domain.Edge{FromID: inv.ID, ToID: file.ID, Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "test"}); err != nil {
		t.Fatalf("UpsertEdge: %v", err)
	}

	if err := s.RemoveRepo(ctx, slug, false); err != nil {
		t.Fatalf("RemoveRepo soft: %v", err)
	}
	if _, err := s.GetRepo(ctx, slug); !errors.Is(err, ErrRepoNotFound) {
		t.Fatalf("repo should be gone, got %v", err)
	}
	gotFile, err := s.GetNode(ctx, file.ID)
	if err != nil || gotFile.RepoSlug != nil {
		t.Fatalf("file node must survive detached: %+v, %v", gotFile, err)
	}
	if _, err := s.GetNode(ctx, commit.ID); !errors.Is(err, ErrNodeNotFound) {
		t.Fatalf("commit node must be deleted, got %v", err)
	}
	gotInv, err := s.GetNode(ctx, inv.ID)
	if err != nil || gotInv.Status != domain.StatusNeedsReview || gotInv.RepoSlug != nil {
		t.Fatalf("active L2 must become needs_review detached: %+v, %v", gotInv, err)
	}
	gotSup, err := s.GetNode(ctx, sup.ID)
	if err != nil || gotSup.Status != domain.StatusSuperseded || gotSup.RepoSlug != nil {
		t.Fatalf("superseded L2 must keep its status: %+v, %v", gotSup, err)
	}
	gotContract, err := s.GetNode(ctx, contract.ID)
	if err != nil || gotContract.Status != domain.StatusNeedsReview || gotContract.RepoSlug != nil {
		t.Fatalf("active L3 must become needs_review detached: %+v, %v", gotContract, err)
	}
	edges, err := s.ListEdgesForNode(ctx, inv.ID)
	if err != nil || len(edges) != 1 || edges[0].ToID != file.ID || edges[0].Relation != domain.RelAppliesTo {
		t.Fatalf("applies_to edge must survive soft removal: %+v, %v", edges, err)
	}

	// Re-registering the repo and re-ingesting the file re-links the surviving edge.
	if err := s.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("re-AddRepo: %v", err)
	}
	file.RepoSlug = strptr(slug)
	mustNode(t, s, file)
	relinked, err := s.GetNode(ctx, file.ID)
	if err != nil || relinked.RepoSlug == nil || *relinked.RepoSlug != slug {
		t.Fatalf("file must be re-linked after re-ingest: %+v, %v", relinked, err)
	}
	edges, _ = s.ListEdgesForNode(ctx, inv.ID)
	if len(edges) != 1 {
		t.Fatalf("applies_to edge lost after re-link: %+v", edges)
	}
}

// GIVEN a repo with layer-1..3 nodes
// WHEN RemoveRepo runs with purgeSoft=true
// THEN every node of that repo is deleted and edges are gone
// WHY C6 allows a deliberate hard purge only on explicit request
func TestRemoveRepoPurge(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	const slug = "acme/site"
	if err := s.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	file := domain.Node{ID: "file:acme/site:x", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: strptr(slug), Title: "x", Body: "", Source: "s", Status: domain.StatusActive}
	inv := domain.Node{ID: "inv:1", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: strptr(slug), Title: "i", Body: "b", Source: "s", Status: domain.StatusActive}
	for _, n := range []domain.Node{file, inv} {
		mustNode(t, s, n)
	}
	if err := s.UpsertEdge(ctx, domain.Edge{FromID: inv.ID, ToID: file.ID, Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "t"}); err != nil {
		t.Fatalf("UpsertEdge: %v", err)
	}
	if err := s.RemoveRepo(ctx, slug, true); err != nil {
		t.Fatalf("RemoveRepo purge: %v", err)
	}
	for _, id := range []string{file.ID, inv.ID} {
		if _, err := s.GetNode(ctx, id); !errors.Is(err, ErrNodeNotFound) {
			t.Fatalf("node %s must be purged, got %v", id, err)
		}
	}
	edges, err := s.ListEdgesForNode(ctx, inv.ID)
	if err != nil || len(edges) != 0 {
		t.Fatalf("edges must be purged: %+v, %v", edges, err)
	}
}

// GIVEN a node awaiting re-verification
// WHEN UpdateNodeStatus moves it to active with a HEAD commit
// THEN verified_commit is updated to that commit (M4)
// WHY drift detection depends on a fresh verified_commit after re-verification
func TestUpdateNodeStatusUpdatesVerifiedCommit(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	mustNode(t, s, domain.Node{ID: "inv:m4", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "t", Body: "b", Source: "s", Status: domain.StatusNeedsReview})
	if err := s.UpdateNodeStatus(ctx, "inv:m4", domain.StatusActive, "headsha"); err != nil {
		t.Fatalf("UpdateNodeStatus: %v", err)
	}
	got, err := s.GetNode(ctx, "inv:m4")
	if err != nil || got.Status != domain.StatusActive || got.VerifiedCommit != "headsha" {
		t.Fatalf("re-verified node = %+v, %v", got, err)
	}
}

// GIVEN the role-aware write helper
// WHEN the internal ingestor writes layer 1 and user roles try the same
// THEN only the ingestor succeeds while human/reviewer/architect are rejected
// WHY A1 separates structural store validation from the CLI role enforcement
func TestUpsertNodeAsRoleMatrix(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	layer1 := domain.Node{ID: "file:acme/site:x", Layer: domain.LayerHard, Kind: domain.KindFile, Title: "x", Body: "", Source: "git:abc", Status: domain.StatusActive}
	if err := s.UpsertNodeAs(ctx, domain.RoleIngestor, layer1); err != nil {
		t.Fatalf("ingestor must write layer 1: %v", err)
	}
	if err := s.UpsertNodeAs(ctx, domain.RoleHuman, layer1); err == nil {
		t.Fatal("human must not write layer 1")
	}
	layer2 := domain.Node{ID: "inv:role", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "i", Body: "b", Source: "s", Status: domain.StatusActive}
	if err := s.UpsertNodeAs(ctx, domain.RoleReviewer, layer2); err != nil {
		t.Fatalf("reviewer must write layer 2: %v", err)
	}
	layer3 := domain.Node{ID: "contract:role", Layer: domain.LayerMacro, Kind: domain.KindContract, Title: "c", Body: "b", Source: "s", Status: domain.StatusActive}
	if err := s.UpsertNodeAs(ctx, domain.RoleArchitect, layer3); err != nil {
		t.Fatalf("architect must write layer 3: %v", err)
	}
	if err := s.UpsertNodeAs(ctx, domain.RoleReviewer, layer3); err == nil {
		t.Fatal("reviewer must not write layer 3")
	}
}

// GIVEN a layer-2 invariant and a layer-3 contract
// WHEN a supersedes edge is upserted with mismatched endpoint layers
// THEN the store rejects it (M3)
// WHY supersedes must never connect incoherent layers
func TestUpsertEdgeRejectsCrossLayerSupersedes(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	mustNode(t, s, domain.Node{ID: "inv:x", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "i", Body: "b", Source: "s", Status: domain.StatusActive})
	mustNode(t, s, domain.Node{ID: "contract:x", Layer: domain.LayerMacro, Kind: domain.KindContract, Title: "c", Body: "b", Source: "s", Status: domain.StatusActive})
	if err := s.UpsertEdge(ctx, domain.Edge{FromID: "inv:x", ToID: "contract:x", Relation: domain.RelSupersedes, Layer: domain.LayerGranular, Source: "t"}); err == nil {
		t.Fatal("supersedes with L2->L3 must be rejected")
	}
	if err := s.UpsertEdge(ctx, domain.Edge{FromID: "inv:x", ToID: "contract:x", Relation: domain.RelSupersedes, Layer: domain.LayerMacro, Source: "t"}); err == nil {
		t.Fatal("supersedes with L2 endpoint in a layer-3 edge must be rejected")
	}
}

// GIVEN a node whose body matches a term and arbitrary user punctuation
// WHEN SearchFTS runs with FTS5 metacharacters
// THEN it never panics or errors and returns safe results
// WHY M2 requires sanitizing FTS5 input before building MATCH
func TestSearchFTSSanitizesPunctuation(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	mustNode(t, s, domain.Node{ID: "inv:fts", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "i", Body: "idempotente", Source: "s", Status: domain.StatusActive})
	for _, q := range []string{"idempotente-", "idempotente (foo)", "-idempotente", `"idempotente"`} {
		if _, err := s.SearchFTS(ctx, q, []domain.Layer{domain.LayerGranular}, "", "", false, 10); err != nil {
			t.Fatalf("SearchFTS(%q) errored: %v", q, err)
		}
	}
}

// GIVEN a stored node whose body changes
// WHEN it is upserted again and FTS is queried
// THEN the new term is found and the old term no longer is
// WHY the external-content FTS triggers must stay in sync on UPDATE (MS1 advisory)
func TestFTS5SyncOnUpdate(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	n := domain.Node{ID: "inv:update", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "t", Body: "foo", Source: "s", Status: domain.StatusActive}
	mustNode(t, s, n)
	n.Body = "bar"
	mustNode(t, s, n)
	bar, err := s.SearchFTS(ctx, "bar", []domain.Layer{domain.LayerGranular}, "", "", false, 10)
	if err != nil || len(bar) != 1 || bar[0].ID != n.ID {
		t.Fatalf("SearchFTS(bar) = %+v, %v", bar, err)
	}
	foo, err := s.SearchFTS(ctx, "foo", []domain.Layer{domain.LayerGranular}, "", "", false, 10)
	if err != nil || len(foo) != 0 {
		t.Fatalf("SearchFTS(foo) must be empty after update, got %+v, %v", foo, err)
	}
}

// GIVEN a repo already tracked with a last_ingested_sha
// WHEN AddRepo is called again with an empty sha
// THEN the cursor is preserved (never reset by re-registration)
// WHY re-running repo add must not rewind the ingestor
func TestAddRepoPreservesLastIngestedSHA(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	if err := s.AddRepo(ctx, domain.Repo{Slug: "acme/site", RootPath: "/tmp/acme", LastIngestedSHA: "abc123"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	if err := s.AddRepo(ctx, domain.Repo{Slug: "acme/site", RootPath: "/tmp/acme", LastIngestedSHA: ""}); err != nil {
		t.Fatalf("AddRepo second: %v", err)
	}
	repo, err := s.GetRepo(ctx, "acme/site")
	if err != nil || repo.LastIngestedSHA != "abc123" {
		t.Fatalf("last_ingested_sha = %q, %v; want abc123", repo.LastIngestedSHA, err)
	}
	if err := s.UpdateRepoLastIngestedSHA(ctx, "acme/site", "def456"); err != nil {
		t.Fatalf("UpdateRepoLastIngestedSHA: %v", err)
	}
	repo, _ = s.GetRepo(ctx, "acme/site")
	if repo.LastIngestedSHA != "def456" {
		t.Fatalf("last_ingested_sha = %q, want def456", repo.LastIngestedSHA)
	}
}

// GIVEN layer-1/2/3 nodes in various statuses
// WHEN UpdateNodeStatusAs runs for different roles
// THEN reviewer/architect obey their layers, human never mutates layer 1 (C6/M6)
// WHY the role-aware transition helper is the security gate for the CLI
func TestUpdateNodeStatusAsPermissions(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	mustNode(t, s, domain.Node{ID: "file:x", Layer: domain.LayerHard, Kind: domain.KindFile, Title: "x", Body: "", Source: "s", Status: domain.StatusActive})
	mustNode(t, s, domain.Node{ID: "inv:x", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "i", Body: "b", Source: "s", Status: domain.StatusNeedsReview})
	mustNode(t, s, domain.Node{ID: "contract:x", Layer: domain.LayerMacro, Kind: domain.KindContract, Title: "c", Body: "b", Source: "s", Status: domain.StatusNeedsReview})

	if err := s.UpdateNodeStatusAs(ctx, domain.RoleReviewer, "inv:x", domain.StatusActive, "head"); err != nil {
		t.Fatalf("reviewer needs_review->active: %v", err)
	}
	if err := s.UpdateNodeStatusAs(ctx, domain.RoleHuman, "file:x", domain.StatusNeedsReview, ""); err == nil {
		t.Fatal("human must not transition layer 1")
	}
	if err := s.UpdateNodeStatusAs(ctx, domain.RoleArchitect, "contract:x", domain.StatusActive, "head"); err != nil {
		t.Fatalf("architect needs_review->active on layer 3: %v", err)
	}
	if err := s.UpdateNodeStatusAs(ctx, domain.RoleReviewer, "contract:x", domain.StatusNeedsReview, ""); err == nil {
		t.Fatal("reviewer must not transition layer 3")
	}
}

// GIVEN an edge that does not exist
// WHEN DeleteEdge runs
// THEN it is a no-op (A2)
// WHY rename ingestion must not fail when the old relation is absent
func TestDeleteEdgeNoOp(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	if err := s.DeleteEdge(ctx, "missing-from", "missing-to", domain.RelAppliesTo); err != nil {
		t.Fatalf("DeleteEdge on missing edge = %v, want nil", err)
	}
}
