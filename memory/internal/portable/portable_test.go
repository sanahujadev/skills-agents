package portable_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/portable"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

const (
	tsCreated = "2026-12-09T10:00:00Z"
	tsOlder   = "2026-12-09T10:00:00Z"
	tsNewer   = "2026-12-10T10:00:00Z"
)

func ptr(s string) *string { return &s }

func newTestStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "memory.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st, path
}

func seedRepo(t *testing.T, st *store.Store, slug, root, sha string) {
	t.Helper()
	if err := st.AddRepo(context.Background(), domain.Repo{Slug: slug, RootPath: root, LastIngestedSHA: sha}); err != nil {
		t.Fatalf("AddRepo(%s): %v", slug, err)
	}
}

func seedNode(t *testing.T, st *store.Store, n domain.Node) {
	t.Helper()
	if n.CreatedAt == "" {
		n.CreatedAt = tsCreated
	}
	if n.UpdatedAt == "" {
		n.UpdatedAt = tsNewer
	}
	if n.Status == "" {
		n.Status = domain.StatusActive
	}
	if err := st.UpsertNode(context.Background(), n); err != nil {
		t.Fatalf("UpsertNode(%s): %v", n.ID, err)
	}
}

func seedEdge(t *testing.T, st *store.Store, e domain.Edge) {
	t.Helper()
	if e.CreatedAt == "" {
		e.CreatedAt = tsCreated
	}
	if e.Source == "" {
		e.Source = "ADR-014"
	}
	if err := st.UpsertEdge(context.Background(), e); err != nil {
		t.Fatalf("UpsertEdge(%s->%s): %v", e.FromID, e.ToID, err)
	}
}

func validSnapshot() *portable.Snapshot {
	return &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{2, 3}},
		Repos: []portable.SnapshotRepo{
			{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated},
		},
		Nodes: []portable.SnapshotNode{
			{ID: "inv:1", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "t", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
		},
		Edges: []portable.SnapshotEdge{},
	}
}

func nodesByID(nodes []portable.SnapshotNode) map[string]portable.SnapshotNode {
	out := make(map[string]portable.SnapshotNode, len(nodes))
	for _, n := range nodes {
		out[n.ID] = n
	}
	return out
}

func TestValidateExportLayers(t *testing.T) {
	cases := []struct {
		name    string
		in      []int
		want    []int
		wantErr bool
	}{
		{"nil defaults to 2,3", nil, []int{2, 3}, false},
		{"explicit empty subset is rejected", []int{}, nil, true},
		{"layer 1 is rejected", []int{1}, nil, true},
		{"unsorted subset is normalized", []int{3, 2}, []int{2, 3}, false},
		{"single layer subset", []int{2}, []int{2}, false},
		{"duplicates are rejected", []int{2, 3, 2}, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN a requested layer subset
			// WHEN ValidateExportLayers normalizes it
			// THEN it returns an ascending copy or an ErrInvalidLayers error
			// WHY export must never leak layer 1 and must stay deterministic
			got, err := portable.ValidateExportLayers(tc.in)
			if tc.wantErr {
				if !errors.Is(err, portable.ErrInvalidLayers) {
					t.Fatalf("expected ErrInvalidLayers, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestValidateSnapshot(t *testing.T) {
	cases := []struct {
		name    string
		build   func() *portable.Snapshot
		wantErr bool
	}{
		{"valid snapshot passes", validSnapshot, false},
		{"nil snapshot is rejected", func() *portable.Snapshot { return nil }, true},
		{"wrong schema version", func() *portable.Snapshot {
			s := validSnapshot()
			s.SchemaVersion = 2
			return s
		}, true},
		{"layer 1 requires ref_only", func() *portable.Snapshot {
			s := validSnapshot()
			s.Nodes = []portable.SnapshotNode{{ID: "file:1", Layer: 1, Kind: "file", Title: "t", Body: "b", Source: "repo", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer, RefOnly: false}}
			return s
		}, true},
		{"layer 2 forbids ref_only", func() *portable.Snapshot {
			s := validSnapshot()
			s.Nodes[0].RefOnly = true
			return s
		}, true},
		{"duplicate node id", func() *portable.Snapshot {
			s := validSnapshot()
			s.Nodes = append(s.Nodes, s.Nodes[0])
			return s
		}, true},
		{"invalid repo slug", func() *portable.Snapshot {
			s := validSnapshot()
			s.Repos[0].Slug = "not a slug"
			return s
		}, true},
		{"duplicate edge tuple", func() *portable.Snapshot {
			s := validSnapshot()
			e := portable.SnapshotEdge{FromID: "inv:1", ToID: "inv:2", Relation: "contradicts", Layer: 2, Source: "ADR", CreatedAt: tsCreated}
			s.Edges = []portable.SnapshotEdge{e, e}
			return s
		}, true},
		{"kind does not match layer", func() *portable.Snapshot {
			s := validSnapshot()
			s.Nodes[0].Layer = 2
			s.Nodes[0].Kind = "contract"
			return s
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN a candidate snapshot
			// WHEN ValidateSnapshot runs
			// THEN it accepts only the fully consistent case
			// WHY import must reject inconsistent data before touching the DB
			err := portable.ValidateSnapshot(tc.build())
			if tc.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestExportDefaultClosureAndRepos(t *testing.T) {
	// GIVEN a source DB with an L2 invariant in repo A referencing an L1 file in repo B
	st, _ := newTestStore(t)
	seedRepo(t, st, "a/repo", "/a", "")
	seedRepo(t, st, "b/repo", "/b", "")
	seedNode(t, st, domain.Node{ID: "file:b/x.go", Layer: 1, Kind: domain.KindFile, RepoSlug: ptr("b/repo"), Title: "x.go", Source: "repo:b"})
	seedNode(t, st, domain.Node{ID: "inv:a", Layer: 2, Kind: domain.KindInvariant, RepoSlug: ptr("a/repo"), Title: "cache invariant", Body: "body", Source: "ADR-014"})
	seedNode(t, st, domain.Node{ID: "contract:cross", Layer: 3, Kind: domain.KindContract, Title: "cross", Body: "body", Source: "ADR-014"})
	seedEdge(t, st, domain.Edge{FromID: "inv:a", ToID: "file:b/x.go", Relation: domain.RelAppliesTo, Layer: 2, Source: "ADR-014"})

	// WHEN exporting with the default layer set
	snap, err := portable.Export(context.Background(), st.DB(), portable.ExportOptions{})
	// THEN the L1 file is pulled in as ref_only with its repo, ordering is deterministic
	// WHY the snapshot must stay FK-complete without exporting machine-local state
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if len(snap.Filters.Layers) != 2 || snap.Filters.Layers[0] != 2 || snap.Filters.Layers[1] != 3 {
		t.Fatalf("filters = %v, want [2 3]", snap.Filters.Layers)
	}
	if len(snap.Nodes) != 3 {
		t.Fatalf("nodes = %d, want 3", len(snap.Nodes))
	}
	byID := nodesByID(snap.Nodes)
	file, ok := byID["file:b/x.go"]
	if !ok || !file.RefOnly {
		t.Fatalf("expected ref_only L1 file, got %+v", file)
	}
	if byID["inv:a"].RefOnly || byID["contract:cross"].RefOnly {
		t.Fatal("layer 2/3 nodes must not be ref_only")
	}
	if snap.Nodes[0].ID != "file:b/x.go" {
		t.Fatalf("expected layer ordering, first node = %q", snap.Nodes[0].ID)
	}
	if len(snap.Repos) != 2 || snap.Repos[0].Slug != "a/repo" || snap.Repos[1].Slug != "b/repo" {
		t.Fatalf("repos = %+v, want [a/repo b/repo]", snap.Repos)
	}
	if len(snap.Edges) != 1 {
		t.Fatalf("edges = %d, want 1", len(snap.Edges))
	}

	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, banned := range []string{"root_path", "last_ingested_sha"} {
		if strings.Contains(string(raw), banned) {
			t.Fatalf("snapshot must not contain %q", banned)
		}
	}
}

func TestExportRepoFilterIncludesCrossRepoContract(t *testing.T) {
	// GIVEN a repo-scoped L3 contract that depends_on a cross-repo L3 (repo_slug NULL)
	st, _ := newTestStore(t)
	seedRepo(t, st, "a/repo", "/a", "")
	seedNode(t, st, domain.Node{ID: "contract:a", Layer: 3, Kind: domain.KindContract, RepoSlug: ptr("a/repo"), Title: "a", Body: "b", Source: "ADR"})
	seedNode(t, st, domain.Node{ID: "contract:cross", Layer: 3, Kind: domain.KindContract, Title: "cross", Body: "b", Source: "ADR"})
	seedEdge(t, st, domain.Edge{FromID: "contract:a", ToID: "contract:cross", Relation: domain.RelDependsOn, Layer: 3, Source: "ADR"})

	// WHEN exporting only repo a/repo with the default layers
	snap, err := portable.Export(context.Background(), st.DB(), portable.ExportOptions{Repo: "a/repo"})
	// THEN the cross-repo L3 node is included complete and not ref_only
	// WHY cross-repo contracts must survive a repo-scoped export without orphan edges
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	byID := nodesByID(snap.Nodes)
	cross, ok := byID["contract:cross"]
	if !ok {
		t.Fatal("expected cross-repo contract to be included")
	}
	if cross.RefOnly {
		t.Fatal("cross-repo L3 must be complete (ref_only false)")
	}
	if len(snap.Edges) != 1 {
		t.Fatalf("edges = %d, want 1", len(snap.Edges))
	}
	if snap.Filters.Repo != "a/repo" {
		t.Fatalf("filters.repo = %q", snap.Filters.Repo)
	}
}

func TestExportFiltersLayersReflectRequest(t *testing.T) {
	// GIVEN a source DB with an L2 invariant applying to an L1 file
	st, _ := newTestStore(t)
	seedRepo(t, st, "a/repo", "/a", "")
	seedNode(t, st, domain.Node{ID: "file:a/x.go", Layer: 1, Kind: domain.KindFile, RepoSlug: ptr("a/repo"), Title: "x.go", Source: "repo:a"})
	seedNode(t, st, domain.Node{ID: "inv:a", Layer: 2, Kind: domain.KindInvariant, RepoSlug: ptr("a/repo"), Title: "inv", Body: "b", Source: "ADR"})
	seedEdge(t, st, domain.Edge{FromID: "inv:a", ToID: "file:a/x.go", Relation: domain.RelAppliesTo, Layer: 2, Source: "ADR"})

	// WHEN exporting with an explicit --layers 2
	snap, err := portable.Export(context.Background(), st.DB(), portable.ExportOptions{Layers: []int{2}})
	// THEN filters.layers keeps the requested [2] even though the closure added L1
	// WHY filters must describe the request, not the referential closure
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if len(snap.Filters.Layers) != 1 || snap.Filters.Layers[0] != 2 {
		t.Fatalf("filters.layers = %v, want [2]", snap.Filters.Layers)
	}
	if n, ok := nodesByID(snap.Nodes)["file:a/x.go"]; !ok || !n.RefOnly {
		t.Fatal("expected ref_only L1 closure node")
	}
}

func TestImportReposPreservationAndUnlinked(t *testing.T) {
	// GIVEN a destination with repo A already linked locally and a snapshot adding repo B
	dst, _ := newTestStore(t)
	seedRepo(t, dst, "a/repo", "/local/path", "sha123")
	snap := &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{2}},
		Repos: []portable.SnapshotRepo{
			{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated},
			{Slug: "b/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated},
		},
		Nodes: []portable.SnapshotNode{
			{ID: "inv:a", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "a", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
			{ID: "inv:b", Layer: 2, Kind: "invariant", RepoSlug: ptr("b/repo"), Title: "b", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
		},
		Edges: []portable.SnapshotEdge{},
	}

	// WHEN importing
	report, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{})
	// THEN repo A keeps root_path/last_ingested_sha and repo B is inserted as unlinked
	// WHY machine-local repo state must never be overwritten by a snapshot
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if report.Repos.Inserted != 1 || report.Repos.Skipped != 1 {
		t.Fatalf("repo counts = %+v", report.Repos)
	}
	if len(report.UnlinkedRepos) != 1 || report.UnlinkedRepos[0] != "b/repo" {
		t.Fatalf("unlinked = %v, want [b/repo]", report.UnlinkedRepos)
	}
	repoA, err := dst.GetRepo(context.Background(), "a/repo")
	if err != nil {
		t.Fatalf("GetRepo a: %v", err)
	}
	if repoA.RootPath != "/local/path" || repoA.LastIngestedSHA != "sha123" {
		t.Fatalf("repo A mutated: %+v", repoA)
	}
	repoB, err := dst.GetRepo(context.Background(), "b/repo")
	if err != nil {
		t.Fatalf("GetRepo b: %v", err)
	}
	if repoB.RootPath != "" || repoB.LastIngestedSHA != "" {
		t.Fatalf("repo B should be unlinked: %+v", repoB)
	}
	if report.Nodes.Inserted != 2 {
		t.Fatalf("nodes inserted = %d, want 2", report.Nodes.Inserted)
	}
}

func TestImportNodeConflictPolicies(t *testing.T) {
	cases := []struct {
		policy      portable.ConflictPolicy
		wantUpdated int
		wantSkipped int
		wantTitle   string
	}{
		{portable.ConflictNewest, 0, 1, "old"},
		{portable.ConflictSkip, 0, 1, "old"},
		{portable.ConflictOverwrite, 1, 0, "new"},
	}
	for _, tc := range cases {
		t.Run(string(tc.policy), func(t *testing.T) {
			// GIVEN a destination node newer than the incoming snapshot node
			dst, _ := newTestStore(t)
			seedRepo(t, dst, "a/repo", "/a", "")
			seedNode(t, dst, domain.Node{ID: "inv:x", Layer: 2, Kind: domain.KindInvariant, RepoSlug: ptr("a/repo"), Title: "old", Body: "b", Source: "ADR", UpdatedAt: tsNewer})
			snap := &portable.Snapshot{
				SchemaVersion: portable.SchemaVersion,
				ExportedAt:    tsOlder,
				Filters:       portable.ExportFilters{Layers: []int{2}},
				Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
				Nodes: []portable.SnapshotNode{
					{ID: "inv:x", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "new", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsOlder},
				},
				Edges: []portable.SnapshotEdge{},
			}

			// WHEN importing with the given conflict policy
			report, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{OnConflict: tc.policy})
			// THEN only overwrite changes the row
			// WHY newest must not regress a newer local fact and overwrite must be conditional
			if err != nil {
				t.Fatalf("Import: %v", err)
			}
			if report.Nodes.Updated != tc.wantUpdated || report.Nodes.Skipped != tc.wantSkipped {
				t.Fatalf("node counts = %+v", report.Nodes)
			}
			node, err := dst.GetNode(context.Background(), "inv:x")
			if err != nil {
				t.Fatalf("GetNode: %v", err)
			}
			if node.Title != tc.wantTitle {
				t.Fatalf("title = %q, want %q", node.Title, tc.wantTitle)
			}
		})
	}
}

func TestImportEdgeConflictPolicies(t *testing.T) {
	cases := []struct {
		policy      portable.ConflictPolicy
		wantUpdated int
		wantSkipped int
		wantNote    string
	}{
		{portable.ConflictNewest, 0, 1, ""},
		{portable.ConflictSkip, 0, 1, ""},
		{portable.ConflictOverwrite, 1, 0, "changed"},
	}
	for _, tc := range cases {
		t.Run(string(tc.policy), func(t *testing.T) {
			// GIVEN a destination edge with an empty note
			dst, _ := newTestStore(t)
			seedRepo(t, dst, "a/repo", "/a", "")
			seedNode(t, dst, domain.Node{ID: "file:a/x.go", Layer: 1, Kind: domain.KindFile, RepoSlug: ptr("a/repo"), Title: "x.go", Source: "repo:a"})
			seedNode(t, dst, domain.Node{ID: "inv:x", Layer: 2, Kind: domain.KindInvariant, RepoSlug: ptr("a/repo"), Title: "inv", Body: "b", Source: "ADR"})
			seedEdge(t, dst, domain.Edge{FromID: "inv:x", ToID: "file:a/x.go", Relation: domain.RelAppliesTo, Layer: 2, Source: "ADR", Note: ""})
			snap := &portable.Snapshot{
				SchemaVersion: portable.SchemaVersion,
				ExportedAt:    tsNewer,
				Filters:       portable.ExportFilters{Layers: []int{2}},
				Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
				Nodes: []portable.SnapshotNode{
					{ID: "file:a/x.go", Layer: 1, Kind: "file", RepoSlug: ptr("a/repo"), Title: "x.go", Source: "repo:a", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer, RefOnly: true},
					{ID: "inv:x", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "inv", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
				},
				Edges: []portable.SnapshotEdge{
					{FromID: "inv:x", ToID: "file:a/x.go", Relation: "applies_to", Layer: 2, Source: "ADR", Note: "changed", CreatedAt: tsCreated},
				},
			}

			// WHEN importing with the given conflict policy
			report, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{OnConflict: tc.policy})
			// THEN only overwrite notes the change on edges
			// WHY edges lack updated_at, so newest and skip behave as pure skip
			if err != nil {
				t.Fatalf("Import: %v", err)
			}
			if report.Edges.Updated != tc.wantUpdated || report.Edges.Skipped != tc.wantSkipped {
				t.Fatalf("edge counts = %+v", report.Edges)
			}
			edges, err := dst.ListEdgesForNode(context.Background(), "inv:x")
			if err != nil {
				t.Fatalf("ListEdgesForNode: %v", err)
			}
			if len(edges) != 1 || edges[0].Note != tc.wantNote {
				t.Fatalf("edges = %+v, want note %q", edges, tc.wantNote)
			}
		})
	}
}

func TestImportNeverUpdatesLayer1(t *testing.T) {
	// GIVEN a destination L1 file and a snapshot that tries to rewrite it
	dst, _ := newTestStore(t)
	seedRepo(t, dst, "a/repo", "/a", "")
	seedNode(t, dst, domain.Node{ID: "file:a/x.go", Layer: 1, Kind: domain.KindFile, RepoSlug: ptr("a/repo"), Title: "orig", Source: "repo:a"})
	snap := &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{2}},
		Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
		Nodes: []portable.SnapshotNode{
			{ID: "file:a/x.go", Layer: 1, Kind: "file", RepoSlug: ptr("a/repo"), Title: "hacked", Source: "repo:a", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer, RefOnly: true},
		},
		Edges: []portable.SnapshotEdge{},
	}

	// WHEN importing
	report, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictOverwrite})
	// THEN the L1 node is skipped and keeps its original title
	// WHY layer 1 is exclusively owned by the ingestor (C6/M6)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if report.Nodes.Skipped != 1 || report.Nodes.Updated != 0 {
		t.Fatalf("node counts = %+v", report.Nodes)
	}
	node, err := dst.GetNode(context.Background(), "file:a/x.go")
	if err != nil {
		t.Fatalf("GetNode: %v", err)
	}
	if node.Title != "orig" {
		t.Fatalf("L1 title = %q, want orig", node.Title)
	}
}

func TestImportRejectsLayerChange(t *testing.T) {
	// GIVEN a destination L2 node and a snapshot reusing the id as an L3 node
	dst, _ := newTestStore(t)
	seedRepo(t, dst, "a/repo", "/a", "")
	seedNode(t, dst, domain.Node{ID: "inv:z", Layer: 2, Kind: domain.KindInvariant, RepoSlug: ptr("a/repo"), Title: "inv", Body: "b", Source: "ADR"})
	snap := &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{3}},
		Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
		Nodes: []portable.SnapshotNode{
			{ID: "inv:z", Layer: 3, Kind: "contract", RepoSlug: ptr("a/repo"), Title: "contract", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
		},
		Edges: []portable.SnapshotEdge{},
	}

	// WHEN importing a layer change
	_, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictOverwrite})
	// THEN it errors and the destination keeps the original layer
	// WHY mutating layer would leave incident edges inconsistent
	if err == nil {
		t.Fatal("expected error on layer change")
	}
	node, getErr := dst.GetNode(context.Background(), "inv:z")
	if getErr != nil {
		t.Fatalf("GetNode: %v", getErr)
	}
	if node.Layer != domain.LayerGranular {
		t.Fatalf("layer = %d, want 2", node.Layer)
	}
}

func TestImportDryRunLeavesDataIntact(t *testing.T) {
	// GIVEN an empty destination and a snapshot with one node
	dst, _ := newTestStore(t)
	snap := &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{2}},
		Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
		Nodes: []portable.SnapshotNode{
			{ID: "inv:needle", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "needle invariant", Body: "needle", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
		},
		Edges: []portable.SnapshotEdge{},
	}

	// WHEN importing with DryRun
	dry, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{DryRun: true})
	// THEN counters are reported but no visible row is written
	// WHY --dry-run must simulate the merge without mutating repos/nodes/edges/fts
	if err != nil {
		t.Fatalf("dry-run Import: %v", err)
	}
	if !dry.DryRun || dry.Nodes.Inserted != 1 || dry.Repos.Inserted != 1 {
		t.Fatalf("dry-run report = %+v", dry)
	}
	repos, err := dst.ListRepos(context.Background())
	if err != nil {
		t.Fatalf("ListRepos: %v", err)
	}
	if len(repos) != 0 {
		t.Fatalf("repos after dry-run = %d, want 0", len(repos))
	}
	if _, err := dst.GetNode(context.Background(), "inv:needle"); !errors.Is(err, store.ErrNodeNotFound) {
		t.Fatalf("expected node to be absent, got %v", err)
	}
	hits, err := dst.SearchFTS(context.Background(), "needle", []domain.Layer{domain.LayerGranular}, "", "", false, 10)
	if err != nil {
		t.Fatalf("SearchFTS: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("fts hits after dry-run = %d, want 0", len(hits))
	}

	// Real import afterwards yields the same counters.
	real, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{})
	if err != nil {
		t.Fatalf("real Import: %v", err)
	}
	if real.Nodes != dry.Nodes || real.Repos != dry.Repos {
		t.Fatalf("real %+v != dry %+v", real, dry)
	}
}

func TestImportIdempotentAndFTS(t *testing.T) {
	// GIVEN an empty destination and a snapshot with one invariant
	dst, _ := newTestStore(t)
	snap := &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{2}},
		Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
		Nodes: []portable.SnapshotNode{
			{ID: "inv:needle", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "needle invariant", Body: "needle body", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
		},
		Edges: []portable.SnapshotEdge{},
	}

	// WHEN importing the same snapshot twice
	if _, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictOverwrite}); err != nil {
		t.Fatalf("first Import: %v", err)
	}
	second, err := portable.Import(context.Background(), dst.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictOverwrite})
	// THEN the second run is a pure skip and FTS5 finds the imported node
	// WHY re-import must be idempotent in state and counters
	if err != nil {
		t.Fatalf("second Import: %v", err)
	}
	if second.Repos.Inserted != 0 || second.Nodes.Inserted != 0 || second.Nodes.Updated != 0 || second.Nodes.Skipped != 1 {
		t.Fatalf("second run counts = %+v", second)
	}
	hits, err := dst.SearchFTS(context.Background(), "needle", []domain.Layer{domain.LayerGranular}, "", "", false, 10)
	if err != nil {
		t.Fatalf("SearchFTS: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != "inv:needle" {
		t.Fatalf("fts hits = %+v", hits)
	}
}

func TestWriteSnapshotFileAtomicAndNaming(t *testing.T) {
	snap := validSnapshot()
	dir := t.TempDir()

	// GIVEN a snapshot and a directory
	// WHEN writing to an exact file path
	// THEN the file is 0600, ends with a newline and no temp file is left behind
	// WHY atomic writes must not expose partial snapshots or stray temporaries
	outFile := filepath.Join(dir, "out.json")
	got, err := portable.WriteSnapshotFile(snap, outFile, "")
	if err != nil {
		t.Fatalf("WriteSnapshotFile: %v", err)
	}
	if got != outFile {
		t.Fatalf("path = %q, want %q", got, outFile)
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.HasPrefix(string(data), "{") || !strings.HasSuffix(string(data), "\n") {
		t.Fatal("snapshot file must be indented JSON with a trailing newline")
	}
	info, err := os.Stat(outFile)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o, want 600", info.Mode().Perm())
	}
	assertNoTempFiles(t, dir)

	// WHEN writing into a directory target twice
	// THEN each call generates a distinct, correctly named file inside it
	// WHY 4-hex suffixes avoid same-second collisions
	p1, err := portable.WriteSnapshotFile(snap, dir+string(os.PathSeparator), "")
	if err != nil {
		t.Fatalf("WriteSnapshotFile dir: %v", err)
	}
	p2, err := portable.WriteSnapshotFile(snap, dir, "")
	if err != nil {
		t.Fatalf("WriteSnapshotFile dir2: %v", err)
	}
	if p1 == p2 {
		t.Fatalf("expected distinct export names, both %q", p1)
	}
	for _, p := range []string{p1, p2} {
		if filepath.Dir(p) != dir {
			t.Fatalf("export %q not inside %q", p, dir)
		}
		base := filepath.Base(p)
		if !strings.HasPrefix(base, "memory-export-") || !strings.HasSuffix(base, ".json") {
			t.Fatalf("unexpected export name %q", base)
		}
	}
	assertNoTempFiles(t, dir)
}

func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".memory-export-") {
			t.Fatalf("leftover temp file %q", e.Name())
		}
	}
}

func TestReadSnapshotFileStrict(t *testing.T) {
	// GIVEN a valid snapshot serialized to disk
	dir := t.TempDir()
	path := filepath.Join(dir, "snap.json")
	if _, err := portable.WriteSnapshotFile(validSnapshot(), path, ""); err != nil {
		t.Fatalf("WriteSnapshotFile: %v", err)
	}

	// WHEN reading it back
	// THEN a round trip preserves the schema and validation passes
	// WHY ReadSnapshotFile must decode strict JSON v1
	snap, err := portable.ReadSnapshotFile(path)
	if err != nil {
		t.Fatalf("ReadSnapshotFile: %v", err)
	}
	if snap.SchemaVersion != portable.SchemaVersion || len(snap.Nodes) != 1 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	valid, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	cases := []struct {
		name    string
		content string
	}{
		{"unknown field is rejected", strings.Replace(string(valid), "{", "{\n  \"extra\": 1,", 1)},
		{"trailing value is rejected", string(valid) + " {}"},
		{"wrong schema version is rejected", strings.Replace(string(valid), "\"schema_version\": 1", "\"schema_version\": 2", 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN a malformed snapshot file
			// WHEN ReadSnapshotFile decodes it
			// THEN it returns an error instead of a partial snapshot
			// WHY guards against silently importing future or junk fields
			p := filepath.Join(dir, "bad.json")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			if _, err := portable.ReadSnapshotFile(p); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestImportBeginImmediateLock(t *testing.T) {
	// GIVEN a source DB and a second connection holding an IMMEDIATE write lock
	st, path := newTestStore(t)
	seedRepo(t, st, "a/repo", "/a", "")
	seedNode(t, st, domain.Node{ID: "inv:1", Layer: 2, Kind: domain.KindInvariant, RepoSlug: ptr("a/repo"), Title: "inv", Body: "b", Source: "ADR"})
	snap := &portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    tsNewer,
		Filters:       portable.ExportFilters{Layers: []int{2}},
		Repos:         []portable.SnapshotRepo{{Slug: "a/repo", CreatedAt: tsCreated, UpdatedAt: tsCreated}},
		Nodes: []portable.SnapshotNode{
			{ID: "inv:1", Layer: 2, Kind: "invariant", RepoSlug: ptr("a/repo"), Title: "inv", Body: "b", Source: "ADR", Status: "active", CreatedAt: tsCreated, UpdatedAt: tsNewer},
		},
		Edges: []portable.SnapshotEdge{},
	}

	lockDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open lock: %v", err)
	}
	defer lockDB.Close()
	lockDB.SetMaxOpenConns(1)
	lockConn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("lock Conn: %v", err)
	}
	if _, err := lockConn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatalf("lock BEGIN IMMEDIATE: %v", err)
	}

	// WHEN Import tries BEGIN IMMEDIATE with a short deadline
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, importErr := portable.Import(ctx, st.DB(), snap, portable.ImportOptions{})
	// THEN Import fails because the write lock is held by another connection
	// WHY proves Import really starts a write transaction via db.Conn + BEGIN IMMEDIATE
	if importErr == nil {
		t.Fatal("expected Import to fail while another connection holds the write lock")
	}

	if _, err := lockConn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
		t.Fatalf("lock ROLLBACK: %v", err)
	}
	_ = lockConn.Close()

	// Once the lock is released, the same import succeeds.
	if _, err := portable.Import(context.Background(), st.DB(), snap, portable.ImportOptions{}); err != nil {
		t.Fatalf("Import after unlock: %v", err)
	}
}
