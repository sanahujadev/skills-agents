package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

// GIVEN a variety of role strings
// WHEN ParseRole is called
// THEN only architect/reviewer/human are accepted and everything else is forbidden
// WHY C5 forbids empty, engineer, ingestor and unknown roles before any storage access
func TestParseRole(t *testing.T) {
	tests := []struct {
		in      string
		want    domain.Role
		wantErr bool
	}{
		{"architect", domain.RoleArchitect, false},
		{"reviewer", domain.RoleReviewer, false},
		{"human", domain.RoleHuman, false},
		{" engineer ", "", true},
		{"", "", true},
		{"engineer", "", true},
		{"ingestor", "", true},
		{"admin", "", true},
	}
	for _, tc := range tests {
		got, err := domain.ParseRole(tc.in)
		if got != tc.want {
			t.Fatalf("ParseRole(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseRole(%q) error = %v, wantErr %v", tc.in, err, tc.wantErr)
		}
		if tc.wantErr && !errors.Is(err, domain.ErrForbiddenRole) {
			t.Fatalf("ParseRole(%q) error = %v, want ErrForbiddenRole", tc.in, err)
		}
	}
}

// GIVEN every node kind
// WHEN LayerForKind maps it
// THEN each kind resolves to its mandatory layer and unknown kinds fail
// WHY M1 requires a strict kind -> layer mapping enforced in both domain and SQLite
func TestLayerForKind(t *testing.T) {
	ok := map[domain.NodeKind]domain.Layer{
		domain.KindRepo: domain.LayerHard, domain.KindFile: domain.LayerHard,
		domain.KindCommit: domain.LayerHard, domain.KindADR: domain.LayerHard, domain.KindPDR: domain.LayerHard,
		domain.KindInvariant: domain.LayerGranular, domain.KindGotcha: domain.LayerGranular,
		domain.KindRunbook: domain.LayerGranular, domain.KindIncident: domain.LayerGranular,
		domain.KindContract: domain.LayerMacro, domain.KindInfra: domain.LayerMacro,
		domain.KindSolution: domain.LayerMacro, domain.KindGlossary: domain.LayerMacro,
		domain.KindDeadEnd: domain.LayerMacro, domain.KindRoadmapItem: domain.LayerMacro,
	}
	for kind, want := range ok {
		got, err := domain.LayerForKind(kind)
		if err != nil || got != want {
			t.Fatalf("LayerForKind(%q) = %v, %v; want %v", kind, got, err, want)
		}
	}
	if _, err := domain.LayerForKind("nope"); !errors.Is(err, domain.ErrInvalidNodeKind) {
		t.Fatalf("LayerForKind(nope) error = %v, want ErrInvalidNodeKind", err)
	}
}

// GIVEN relation/layer pairs
// WHEN ValidateEdgeLayer runs
// THEN only the relations allowed for that layer pass
// WHY M1 keeps the relation vocabulary layer-consistent
func TestValidateEdgeLayer(t *testing.T) {
	tests := []struct {
		rel   domain.EdgeRelation
		layer domain.Layer
		ok    bool
	}{
		{domain.RelTouches, domain.LayerHard, true},
		{domain.RelTouches, domain.LayerGranular, false},
		{domain.RelAppliesTo, domain.LayerGranular, true},
		{domain.RelAppliesTo, domain.LayerMacro, false},
		{domain.RelDependsOn, domain.LayerMacro, true},
		{domain.RelSupersedes, domain.LayerHard, true},
		{domain.RelSupersedes, domain.LayerGranular, true},
		{domain.RelSupersedes, domain.LayerMacro, true},
		{domain.EdgeRelation("unknown"), domain.LayerMacro, false},
	}
	for _, tc := range tests {
		err := domain.ValidateEdgeLayer(tc.rel, tc.layer)
		if (err == nil) != tc.ok {
			t.Fatalf("ValidateEdgeLayer(%q,%d) err=%v, want ok=%v", tc.rel, tc.layer, err, tc.ok)
		}
	}
}

// GIVEN an edge whose endpoints may be in inconsistent layers
// WHEN ValidateEdgeEndpoints runs
// THEN supersedes endpoints must match the edge layer and cross-layer relations are pinned (M3)
// WHY M3 prevents supersedes across incoherent layers
func TestValidateEdgeEndpoints(t *testing.T) {
	tests := []struct {
		name                       string
		rel                        domain.EdgeRelation
		layer, fromLayer, toLayer  domain.Layer
		ok                         bool
	}{
		{"supersedes L2 endpoints L2", domain.RelSupersedes, domain.LayerGranular, domain.LayerGranular, domain.LayerGranular, true},
		{"supersedes L2 endpoint L3", domain.RelSupersedes, domain.LayerGranular, domain.LayerGranular, domain.LayerMacro, false},
		{"applies_to L2->L1", domain.RelAppliesTo, domain.LayerGranular, domain.LayerGranular, domain.LayerHard, true},
		{"applies_to L1->L2 inverted", domain.RelAppliesTo, domain.LayerGranular, domain.LayerHard, domain.LayerGranular, false},
		{"touches L1->L1", domain.RelTouches, domain.LayerHard, domain.LayerHard, domain.LayerHard, true},
		{"depends_on L3->L3", domain.RelDependsOn, domain.LayerMacro, domain.LayerMacro, domain.LayerMacro, true},
		{"depends_on L2 endpoint", domain.RelDependsOn, domain.LayerMacro, domain.LayerGranular, domain.LayerMacro, false},
	}
	for _, tc := range tests {
		err := domain.ValidateEdgeEndpoints(tc.rel, tc.layer, tc.fromLayer, tc.toLayer)
		if (err == nil) != tc.ok {
			t.Fatalf("%s: err=%v, want ok=%v", tc.name, err, tc.ok)
		}
	}
}

// GIVEN common Git remote forms and a fallback dir name
// WHEN NormalizeRepoSlug runs
// THEN it returns lowercase owner/repo or local/<basename>
// WHY repository identity must be stable across https, ssh and scp-like remotes
func TestNormalizeRepoSlug(t *testing.T) {
	tests := []struct {
		url, dir, want string
	}{
		{"https://github.com/Owner/Repo.git", "ignored", "owner/repo"},
		{"https://github.com/Owner/Repo", "ignored", "owner/repo"},
		{"ssh://git@github.com/Owner/Repo.git", "ignored", "owner/repo"},
		{"git@github.com:Owner/Repo.git", "ignored", "owner/repo"},
		{"", "My Project", "local/my-project"},
		{"not a url", "/tmp/My_Repo", "local/my_repo"},
	}
	for _, tc := range tests {
		if got := domain.NormalizeRepoSlug(tc.url, tc.dir); got != tc.want {
			t.Fatalf("NormalizeRepoSlug(%q,%q) = %q, want %q", tc.url, tc.dir, got, tc.want)
		}
	}
}

// GIVEN every role/layer/relation combination relevant to the matrix
// WHEN the policy helpers run
// THEN projections, writes, transitions and deletes follow the three-layer contract
// WHY C5/C6/M6 are the security core of the memory tool
func TestPermissionMatrix(t *testing.T) {
	// architect: layer 3 only.
	if !domain.CanReadLayer(domain.RoleArchitect, domain.LayerMacro) || domain.CanReadLayer(domain.RoleArchitect, domain.LayerGranular) {
		t.Fatal("architect read projection is wrong")
	}
	if err := domain.CanWriteNode(domain.RoleArchitect, domain.LayerMacro); err != nil {
		t.Fatalf("architect should write layer 3: %v", err)
	}
	if err := domain.CanWriteNode(domain.RoleArchitect, domain.LayerGranular); err == nil {
		t.Fatal("architect must not write layer 2")
	}
	// reviewer: reads 1-3, writes layer 2.
	for _, l := range []domain.Layer{domain.LayerHard, domain.LayerGranular, domain.LayerMacro} {
		if !domain.CanReadLayer(domain.RoleReviewer, l) {
			t.Fatalf("reviewer must read layer %d", l)
		}
	}
	if err := domain.CanWriteNode(domain.RoleReviewer, domain.LayerGranular); err != nil {
		t.Fatalf("reviewer should write layer 2: %v", err)
	}
	if err := domain.CanWriteNode(domain.RoleReviewer, domain.LayerMacro); err == nil {
		t.Fatal("reviewer must not write layer 3")
	}
	// human: writes 2-3, never layer 1.
	if err := domain.CanWriteNode(domain.RoleHuman, domain.LayerGranular); err != nil {
		t.Fatalf("human should write layer 2: %v", err)
	}
	if err := domain.CanWriteNode(domain.RoleHuman, domain.LayerMacro); err != nil {
		t.Fatalf("human should write layer 3: %v", err)
	}
	if err := domain.CanWriteNode(domain.RoleHuman, domain.LayerHard); err == nil {
		t.Fatal("human must never write layer 1")
	}
	// ingestor: internal layer-1 writer, not a user role.
	if err := domain.CanWriteNode(domain.RoleIngestor, domain.LayerHard); err != nil {
		t.Fatalf("ingestor should write layer 1: %v", err)
	}
	if err := domain.CanWriteNode(domain.RoleIngestor, domain.LayerGranular); err == nil {
		t.Fatal("ingestor must not write layer 2 directly")
	}

	// Edges follow the edge layer write rule.
	if err := domain.CanWriteEdge(domain.RoleReviewer, domain.LayerGranular, domain.RelAppliesTo); err != nil {
		t.Fatalf("reviewer applies_to should pass: %v", err)
	}
	if err := domain.CanWriteEdge(domain.RoleHuman, domain.LayerHard, domain.RelTouches); err == nil {
		t.Fatal("human must not write layer-1 edges")
	}

	// Transitions.
	if err := domain.CanTransitionStatus(domain.RoleReviewer, domain.LayerGranular, domain.StatusActive, domain.StatusNeedsReview); err != nil {
		t.Fatalf("reviewer active->needs_review: %v", err)
	}
	if err := domain.CanTransitionStatus(domain.RoleReviewer, domain.LayerGranular, domain.StatusNeedsReview, domain.StatusActive); err != nil {
		t.Fatalf("reviewer needs_review->active: %v", err)
	}
	if err := domain.CanTransitionStatus(domain.RoleReviewer, domain.LayerMacro, domain.StatusActive, domain.StatusNeedsReview); err == nil {
		t.Fatal("reviewer must not transition layer 3")
	}
	if err := domain.CanTransitionStatus(domain.RoleHuman, domain.LayerHard, domain.StatusActive, domain.StatusNeedsReview); err == nil {
		t.Fatal("human must not transition layer 1")
	}

	// Deletes: only human on layers 2-3 (ingestor on layer 1 internally).
	if err := domain.CanDeleteNode(domain.RoleHuman, domain.LayerMacro); err != nil {
		t.Fatalf("human should delete layer 3: %v", err)
	}
	if err := domain.CanDeleteNode(domain.RoleReviewer, domain.LayerGranular); err == nil {
		t.Fatal("reviewer must not delete nodes")
	}
	if err := domain.CanDeleteNode(domain.RoleHuman, domain.LayerHard); err == nil {
		t.Fatal("human must not delete layer 1")
	}
}

// GIVEN nodes with structural defects
// WHEN ValidateNode runs
// THEN kind/layer mismatches, empty source and oversized layer-1 bodies are rejected
// WHY structural validation is shared by the store and must fail closed early
func TestValidateNode(t *testing.T) {
	good := domain.Node{ID: "inv:1", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "t", Body: "b", Source: "session:1", Status: domain.StatusActive}
	if err := domain.ValidateNode(good); err != nil {
		t.Fatalf("valid node rejected: %v", err)
	}
	badKind := good
	badKind.Layer = domain.LayerMacro
	if err := domain.ValidateNode(badKind); err == nil {
		t.Fatal("kind/layer mismatch must be rejected")
	}
	noSource := good
	noSource.Source = "   "
	if err := domain.ValidateNode(noSource); err == nil {
		t.Fatal("empty source must be rejected")
	}
	longLayer1 := domain.Node{ID: "file:x", Layer: domain.LayerHard, Kind: domain.KindFile, Title: "t", Body: strings.Repeat("a", 241), Source: "git:abc", Status: domain.StatusActive}
	if err := domain.ValidateNode(longLayer1); err == nil {
		t.Fatal("layer-1 body over 240 chars must be rejected")
	}
}

// GIVEN relation/endpoint-layer combinations
// WHEN EdgeLayerFor runs
// THEN single-layer relations map correctly, supersedes derives its layer from equal endpoints, and cross-layer endpoint mismatches fail (I3)
// WHY the shared helper must replace the CLI-local mapping without semantic drift
func TestEdgeLayerFor(t *testing.T) {
	tests := []struct {
		rel            domain.EdgeRelation
		from, to       domain.Layer
		want           domain.Layer
		wantErr        bool
	}{
		{domain.RelTouches, domain.LayerHard, domain.LayerHard, domain.LayerHard, false},
		{domain.RelAppliesTo, domain.LayerGranular, domain.LayerHard, domain.LayerGranular, false},
		{domain.RelContradicts, domain.LayerGranular, domain.LayerGranular, domain.LayerGranular, false},
		{domain.RelDependsOn, domain.LayerMacro, domain.LayerMacro, domain.LayerMacro, false},
		{domain.RelCrossRepoContract, domain.LayerMacro, domain.LayerMacro, domain.LayerMacro, false},
		{domain.RelSupersedes, domain.LayerGranular, domain.LayerGranular, domain.LayerGranular, false},
		{domain.RelSupersedes, domain.LayerMacro, domain.LayerMacro, domain.LayerMacro, false},
		{domain.RelSupersedes, domain.LayerGranular, domain.LayerMacro, 0, true},
		{domain.RelAppliesTo, domain.LayerHard, domain.LayerGranular, 0, true},
		{domain.RelTouches, domain.LayerGranular, domain.LayerGranular, 0, true},
		{domain.EdgeRelation("unknown"), domain.LayerMacro, domain.LayerMacro, 0, true},
	}
	for _, tc := range tests {
		got, err := domain.EdgeLayerFor(tc.rel, tc.from, tc.to)
		if (err != nil) != tc.wantErr {
			t.Fatalf("EdgeLayerFor(%q,%d,%d) err=%v, wantErr=%v", tc.rel, tc.from, tc.to, err, tc.wantErr)
		}
		if !tc.wantErr && got != tc.want {
			t.Fatalf("EdgeLayerFor(%q,%d,%d) = %d, want %d", tc.rel, tc.from, tc.to, got, tc.want)
		}
	}
}
