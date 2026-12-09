package query_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

func pstr(s string) *string { return &s }

func seed(t *testing.T) (*store.Store, *query.Service) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.AddRepo(ctx, domain.Repo{Slug: "acme/site", RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	nodes := []domain.Node{
		{ID: "file:acme/site:a.txt", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: pstr("acme/site"), Title: "a.txt", Body: "", Source: "git:abc", Status: domain.StatusActive},
		{ID: "commit:acme/site:abc", Layer: domain.LayerHard, Kind: domain.KindCommit, RepoSlug: pstr("acme/site"), Title: "c1", Body: "c1", Source: "git:abc", Status: domain.StatusActive},
		{ID: "adr:acme/site:001", Layer: domain.LayerHard, Kind: domain.KindADR, RepoSlug: pstr("acme/site"), Title: "ADR 1", Body: "path=docs status=implementado", Source: "doc:x", Status: domain.StatusActive},
		{ID: "inv:a", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: pstr("acme/site"), Title: "inv a", Body: "idempotente", Source: "s", Status: domain.StatusActive},
		{ID: "inv:b", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: pstr("acme/site"), Title: "inv b", Body: "idempotente", Source: "s", Status: domain.StatusNeedsReview},
		{ID: "contract:c", Layer: domain.LayerMacro, Kind: domain.KindContract, RepoSlug: pstr("acme/site"), Title: "contract", Body: "idempotente contrato", Source: "s", Status: domain.StatusActive},
		{ID: "roadmap:r", Layer: domain.LayerMacro, Kind: domain.KindRoadmapItem, RepoSlug: pstr("acme/site"), Title: "roadmap", Body: "", Source: "s", Status: domain.StatusActive},
	}
	for _, n := range nodes {
		if err := st.UpsertNode(ctx, n); err != nil {
			t.Fatalf("UpsertNode(%s): %v", n.ID, err)
		}
	}
	edges := []domain.Edge{
		{FromID: "commit:acme/site:abc", ToID: "file:acme/site:a.txt", Relation: domain.RelTouches, Layer: domain.LayerHard, Source: "git:abc"},
		{FromID: "commit:acme/site:abc", ToID: "adr:acme/site:001", Relation: domain.RelImplements, Layer: domain.LayerHard, Source: "git:abc"},
		{FromID: "inv:a", ToID: "file:acme/site:a.txt", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "s"},
		{FromID: "inv:b", ToID: "file:acme/site:a.txt", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "s"},
		{FromID: "contract:c", ToID: "roadmap:r", Relation: domain.RelDependsOn, Layer: domain.LayerMacro, Source: "s"},
	}
	for _, e := range edges {
		if err := st.UpsertEdge(ctx, e); err != nil {
			t.Fatalf("UpsertEdge(%s->%s): %v", e.FromID, e.ToID, err)
		}
	}
	return st, query.New(st)
}

// GIVEN a seeded store
// WHEN Recall runs for reviewer vs architect
// THEN reviewer sees layers 1-3 and architect sees only layer 3
// WHY read projections are the primary role boundary (I1/C5)
func TestRecallProjections(t *testing.T) {
	ctx := context.Background()
	_, svc := seed(t)
	rev, err := svc.Recall(ctx, domain.RoleReviewer, query.RecallParams{Query: "idempotente"})
	if err != nil || len(rev) < 3 {
		t.Fatalf("reviewer recall = %+v, %v", rev, err)
	}
	arch, err := svc.Recall(ctx, domain.RoleArchitect, query.RecallParams{Query: "idempotente"})
	if err != nil {
		t.Fatalf("architect recall: %v", err)
	}
	for _, n := range arch {
		if n.Layer != domain.LayerMacro {
			t.Fatalf("architect recall leaked layer %d node %s", n.Layer, n.ID)
		}
	}
	if len(arch) == 0 {
		t.Fatal("architect recall should include the layer-3 contract")
	}
	if _, err := svc.Recall(ctx, domain.RoleIngestor, query.RecallParams{Query: "idempotente"}); !errors.Is(err, domain.ErrForbiddenRole) {
		t.Fatalf("ingestor recall error = %v, want ErrForbiddenRole", err)
	}
}

// GIVEN a layer-1 file target
// WHEN architect Impact runs
// THEN it never exposes the L1/L2 target or facts, only layer-3 context (M2)
// WHY architect must not learn file/commit/invariant details
func TestImpactArchitectOnlyLayer3(t *testing.T) {
	ctx := context.Background()
	_, svc := seed(t)
	res, err := svc.Impact(ctx, domain.RoleArchitect, query.ImpactParams{Target: "file:acme/site:a.txt"})
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	if res.Target != nil {
		t.Fatalf("architect target leaked: %+v", res.Target)
	}
	if res.Layer1 != nil || res.Layer2 != nil {
		t.Fatalf("architect leaked L1/L2 data: %+v", res)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal architect impact: %v", err)
	}
	if strings.Contains(string(raw), `"layer1"`) || strings.Contains(string(raw), `"layer2"`) {
		t.Fatalf("architect JSON must omit layer1/layer2: %s", raw)
	}
	if len(res.Layer3.Nodes) == 0 {
		t.Fatal("architect should see the layer-3 context")
	}
	for _, n := range res.Layer3.Nodes {
		if n.Layer != domain.LayerMacro {
			t.Fatalf("architect layer3 view contains layer %d node %s", n.Layer, n.ID)
		}
	}
	l3, err := svc.Impact(ctx, domain.RoleArchitect, query.ImpactParams{Target: "contract:c"})
	if err != nil || l3.Target == nil || l3.Target.ID != "contract:c" {
		t.Fatalf("layer-3 target = %+v, %v", l3.Target, err)
	}
}

// GIVEN a layer-1 file target
// WHEN reviewer Impact runs
// THEN it returns commits/docs (L1), invariants (L2, needs_review flagged) and contracts (L3) (I2)
// WHY reviewer needs the full, structured context
func TestImpactReviewerAllLayers(t *testing.T) {
	ctx := context.Background()
	_, svc := seed(t)
	res, err := svc.Impact(ctx, domain.RoleReviewer, query.ImpactParams{Target: "file:acme/site:a.txt"})
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	if res.Target == nil || res.Target.ID != "file:acme/site:a.txt" {
		t.Fatalf("target = %+v", res.Target)
	}
	if len(res.Layer1.Commits) != 1 || res.Layer1.Commits[0].ID != "commit:acme/site:abc" {
		t.Fatalf("layer1 commits = %+v", res.Layer1.Commits)
	}
	if len(res.Layer1.Docs) != 1 || res.Layer1.Docs[0].ID != "adr:acme/site:001" {
		t.Fatalf("layer1 docs = %+v", res.Layer1.Docs)
	}
	if len(res.Layer2.Invariants) != 2 {
		t.Fatalf("layer2 invariants = %+v", res.Layer2.Invariants)
	}
	if res.Layer2.NeedsReviewCount != 1 {
		t.Fatalf("needs_review count = %d, want 1", res.Layer2.NeedsReviewCount)
	}
	if len(res.Layer3.Nodes) == 0 {
		t.Fatal("layer3 context missing")
	}
}

// GIVEN a seeded store
// WHEN ContextPack runs for reviewer and architect
// THEN reviewer gets the "Invariantes de Capa 2" block while architect gets L3 only
// WHY context packs must be safe to paste into prompts for each role
func TestContextPackSections(t *testing.T) {
	ctx := context.Background()
	_, svc := seed(t)
	rev, err := svc.ContextPack(ctx, domain.RoleReviewer, query.ContextPackParams{Target: "file:acme/site:a.txt"})
	if err != nil {
		t.Fatalf("reviewer context-pack: %v", err)
	}
	if !strings.Contains(rev.Text, "Invariantes de Capa 2") {
		t.Fatalf("reviewer text missing invariants block:\n%s", rev.Text)
	}
	if len(rev.Invariants) != 2 {
		t.Fatalf("reviewer invariants = %+v", rev.Invariants)
	}
	arch, err := svc.ContextPack(ctx, domain.RoleArchitect, query.ContextPackParams{Target: "file:acme/site:a.txt"})
	if err != nil {
		t.Fatalf("architect context-pack: %v", err)
	}
	if strings.Contains(arch.Text, "Invariantes de Capa 2") || len(arch.Invariants) != 0 {
		t.Fatalf("architect leaked layer-2 invariants: %+v", arch)
	}
	if !strings.Contains(arch.Text, "Contexto Capa 3") {
		t.Fatalf("architect text missing layer-3 section:\n%s", arch.Text)
	}
}

// GIVEN a roadmap_item and a dead_end in layer 3
// WHEN Roadmap runs with status filters
// THEN only layer-3 roadmap kinds are returned
// WHY roadmap is a layer-3-only projection
func TestRoadmap(t *testing.T) {
	ctx := context.Background()
	_, svc := seed(t)
	nodes, err := svc.Roadmap(ctx, domain.RoleArchitect, query.RoadmapParams{})
	if err != nil || len(nodes) != 1 || nodes[0].ID != "roadmap:r" {
		t.Fatalf("roadmap = %+v, %v", nodes, err)
	}
	active, err := svc.Roadmap(ctx, domain.RoleReviewer, query.RoadmapParams{Status: "active"})
	if err != nil || len(active) != 1 {
		t.Fatalf("roadmap active = %+v, %v", active, err)
	}
	missing, err := svc.Roadmap(ctx, domain.RoleReviewer, query.RoadmapParams{Status: "superseded"})
	if err != nil || len(missing) != 0 {
		t.Fatalf("roadmap superseded = %+v, %v", missing, err)
	}
}

// GIVEN short target forms and a repo hint
// WHEN Impact resolves targets
// THEN it finds the exact node, file under the repo, or repo node; unknown -> ErrNotFound
// WHY the CLI must accept convenient target forms safely
func TestImpactTargetResolution(t *testing.T) {
	ctx := context.Background()
	_, svc := seed(t)
	byPath, err := svc.Impact(ctx, domain.RoleReviewer, query.ImpactParams{Target: "a.txt", RepoSlug: "acme/site"})
	if err != nil || byPath.Target == nil || byPath.Target.ID != "file:acme/site:a.txt" {
		t.Fatalf("path resolution = %+v, %v", byPath.Target, err)
	}
	byRepo, err := svc.Impact(ctx, domain.RoleReviewer, query.ImpactParams{Target: "acme/site"})
	if err != nil || byRepo.Target == nil || byRepo.Target.ID != "repo:acme/site" {
		t.Fatalf("repo resolution = %+v, %v", byRepo.Target, err)
	}
	if _, err := svc.Impact(ctx, domain.RoleReviewer, query.ImpactParams{Target: "nope"}); !errors.Is(err, query.ErrNotFound) {
		t.Fatalf("unknown target error = %v, want ErrNotFound", err)
	}
}

// GIVEN two repo ADRs where only ADR-001 was implemented by a commit touching a.go
// WHEN reviewer Impact runs on a.go
// THEN related docs contain ADR-001 and exclude the unrelated ADR-002 (M4)
// WHY file context must not leak every ADR in the repository
func TestRelatedDocsBounded(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	const slug = "acme/site"
	if err := st.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	nodes := []domain.Node{
		{ID: "file:acme/site:a.go", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: pstr(slug), Title: "a.go", Source: "git:c1", Status: domain.StatusActive},
		{ID: "commit:acme/site:c1", Layer: domain.LayerHard, Kind: domain.KindCommit, RepoSlug: pstr(slug), Title: "c1", Body: "c1", Source: "git:c1", Status: domain.StatusActive},
		{ID: "adr:acme/site:001", Layer: domain.LayerHard, Kind: domain.KindADR, RepoSlug: pstr(slug), Title: "ADR 1", Source: "doc:a", Status: domain.StatusActive},
		{ID: "adr:acme/site:002", Layer: domain.LayerHard, Kind: domain.KindADR, RepoSlug: pstr(slug), Title: "ADR 2", Source: "doc:b", Status: domain.StatusActive},
	}
	for _, n := range nodes {
		if err := st.UpsertNode(ctx, n); err != nil {
			t.Fatalf("UpsertNode(%s): %v", n.ID, err)
		}
	}
	edges := []domain.Edge{
		{FromID: "commit:acme/site:c1", ToID: "file:acme/site:a.go", Relation: domain.RelTouches, Layer: domain.LayerHard, Source: "git:c1"},
		{FromID: "commit:acme/site:c1", ToID: "adr:acme/site:001", Relation: domain.RelImplements, Layer: domain.LayerHard, Source: "git:c1"},
	}
	for _, e := range edges {
		if err := st.UpsertEdge(ctx, e); err != nil {
			t.Fatalf("UpsertEdge(%s->%s): %v", e.FromID, e.ToID, err)
		}
	}
	res, err := query.New(st).Impact(ctx, domain.RoleReviewer, query.ImpactParams{Target: "a.go", RepoSlug: slug})
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	if res.Layer1 == nil {
		t.Fatal("reviewer layer1 must be present")
	}
	ids := map[string]bool{}
	for _, d := range res.Layer1.Docs {
		ids[d.ID] = true
	}
	if !ids["adr:acme/site:001"] {
		t.Fatalf("related ADR-001 missing: %+v", ids)
	}
	if ids["adr:acme/site:002"] {
		t.Fatalf("unrelated ADR-002 leaked into file context: %+v", ids)
	}
}
