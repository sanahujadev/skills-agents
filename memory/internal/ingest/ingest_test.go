package ingest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

func runGitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGitTest(t, dir, "init", "-q")
	runGitTest(t, dir, "config", "user.name", "test")
	runGitTest(t, dir, "config", "user.email", "test@example.invalid")
	runGitTest(t, dir, "config", "commit.gpgsign", "false")
	return dir
}

func writeRepoFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	full := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitAll(t *testing.T, dir, msg string) string {
	t.Helper()
	runGitTest(t, dir, "add", "-A")
	runGitTest(t, dir, "commit", "-q", "-m", msg)
	return runGitTest(t, dir, "rev-parse", "HEAD")
}

func newMemStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func addRepo(t *testing.T, st *store.Store, slug, root string) {
	t.Helper()
	if err := st.AddRepo(context.Background(), domain.Repo{Slug: slug, RootPath: root}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
}

func nodeExists(t *testing.T, st *store.Store, id string) bool {
	t.Helper()
	_, err := st.GetNode(context.Background(), id)
	if err == nil {
		return true
	}
	if errors.Is(err, store.ErrNodeNotFound) {
		return false
	}
	t.Fatalf("GetNode(%s): %v", id, err)
	return false
}

func hasEdge(t *testing.T, st *store.Store, nodeID string, rel domain.EdgeRelation, toID string) bool {
	t.Helper()
	edges, err := st.ListEdgesForNode(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("ListEdgesForNode(%s): %v", nodeID, err)
	}
	for _, e := range edges {
		if e.Relation == rel && e.ToID == toID {
			return true
		}
	}
	return false
}

// GIVEN a repo with commits, Implements trailers and a numbered ADR
// WHEN it is ingested twice
// THEN layer-1 nodes/edges are created and the second run is a no-op
// WHY MS2 must be deterministic and idempotent
func TestIngestInitialAndIdempotent(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "src/app.go", "package app\n")
	c1 := commitAll(t, dir, "feat: init\n\nImplements: PDR-001 / ADR-001")
	writeRepoFile(t, dir, "docs/sprints/001/adr-001-demo.md", "# Demo ADR\n\n| **Estado** | `en implementación` |\n")
	commitAll(t, dir, "docs: add adr-001")
	writeRepoFile(t, dir, "src/app.go", "package app\n// v2\n")
	c3 := commitAll(t, dir, "feat: v2")

	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	res, err := IngestRepo(ctx, st, "acme/site", Options{})
	if err != nil {
		t.Fatalf("IngestRepo: %v", err)
	}
	if res.CommitsProcessed != 3 || res.Incomplete || res.LastIngestedSHA != c3 {
		t.Fatalf("result = %+v, want 3 commits, complete, last=%s", res, c3)
	}
	if !nodeExists(t, st, "commit:acme/site:"+shortSHA(c1)) {
		t.Fatal("commit node missing")
	}
	if !nodeExists(t, st, "file:acme/site:src/app.go") {
		t.Fatal("file node missing")
	}
	if !nodeExists(t, st, "adr:acme/site:001") || !nodeExists(t, st, "pdr:acme/site:001") {
		t.Fatal("adr/pdr placeholder missing")
	}
	if !hasEdge(t, st, "commit:acme/site:"+shortSHA(c1), domain.RelImplements, "pdr:acme/site:001") {
		t.Fatal("implements PDR edge missing")
	}
	if !hasEdge(t, st, "commit:acme/site:"+shortSHA(c1), domain.RelImplements, "adr:acme/site:001") {
		t.Fatal("implements ADR edge missing")
	}
	if !hasEdge(t, st, "commit:acme/site:"+shortSHA(c1), domain.RelTouches, "file:acme/site:src/app.go") {
		t.Fatal("touches edge missing")
	}
	adr, err := st.GetNode(ctx, "adr:acme/site:001")
	if err != nil || adr.Title != "Demo ADR" {
		t.Fatalf("adr node = %+v, %v", adr, err)
	}

	res2, err := IngestRepo(ctx, st, "acme/site", Options{})
	if err != nil || res2.CommitsProcessed != 0 || res2.LastIngestedSHA != c3 {
		t.Fatalf("second ingest = %+v, %v; want no-op", res2, err)
	}
}

// GIVEN five commits and MaxCommits=2
// WHEN ingestion runs repeatedly
// THEN it advances last_ingested_sha to the last processed commit with no gaps (C1)
// WHY the truncated range must resume exactly where it stopped, never at HEAD
func TestIngestMaxCommits(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	var shas []string
	for i := 1; i <= 5; i++ {
		writeRepoFile(t, dir, fmt.Sprintf("f%d.txt", i), fmt.Sprintf("v%d\n", i))
		shas = append(shas, commitAll(t, dir, fmt.Sprintf("c%d", i)))
	}
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)

	res1, err := IngestRepo(ctx, st, "acme/site", Options{MaxCommits: 2})
	if err != nil || res1.CommitsProcessed != 2 || !res1.Incomplete || res1.LastIngestedSHA != shas[1] {
		t.Fatalf("run1 = %+v, %v; want 2 commits, incomplete, last=%s", res1, err, shas[1])
	}
	res2, err := IngestRepo(ctx, st, "acme/site", Options{MaxCommits: 2})
	if err != nil || res2.CommitsProcessed != 2 || !res2.Incomplete || res2.LastIngestedSHA != shas[3] {
		t.Fatalf("run2 = %+v, %v; want 2 commits, incomplete, last=%s", res2, err, shas[3])
	}
	res3, err := IngestRepo(ctx, st, "acme/site", Options{MaxCommits: 2})
	if err != nil || res3.CommitsProcessed != 1 || res3.Incomplete || res3.LastIngestedSHA != shas[4] {
		t.Fatalf("run3 = %+v, %v; want 1 commit, complete, last=%s", res3, err, shas[4])
	}
	for _, sha := range shas {
		if !nodeExists(t, st, "commit:acme/site:"+shortSHA(sha)) {
			t.Fatalf("commit %s missing after incremental runs", sha)
		}
	}
}

// GIVEN a repo ingested at HEAD1, then reset and rewritten to HEAD2
// WHEN ingestion runs
// THEN it detects the non-ancestor cursor, re-ingests and preserves soft layers (C2)
// WHY force-push/rebase must not lose Layer-2 knowledge
func TestIngestRebase(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "a.txt", "1\n")
	commitAll(t, dir, "c1")
	writeRepoFile(t, dir, "a.txt", "2\n")
	c2 := commitAll(t, dir, "c2")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("first ingest: %v", err)
	}
	inv := domain.Node{ID: "inv:keep", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: ptr("acme/site"), Title: "keep", Body: "soft fact", Source: "session:1", Status: domain.StatusActive}
	if err := st.UpsertNodeAs(ctx, domain.RoleReviewer, inv); err != nil {
		t.Fatalf("insert invariant: %v", err)
	}

	runGitTest(t, dir, "reset", "--hard", "HEAD~1")
	writeRepoFile(t, dir, "b.txt", "new\n")
	c3 := commitAll(t, dir, "c3 rewritten")
	res, err := IngestRepo(ctx, st, "acme/site", Options{})
	if err != nil || !res.Rebased || res.LastIngestedSHA != c3 {
		t.Fatalf("rebase result = %+v, %v", res, err)
	}
	if !nodeExists(t, st, "inv:keep") {
		t.Fatal("soft fact lost after rebase")
	}
	if nodeExists(t, st, "commit:acme/site:"+shortSHA(c2)) {
		t.Fatal("old commit node must be cleaned on rebase")
	}
}

// GIVEN two commits where C1 is an ancestor of C2
// WHEN isCommitAfter evaluates drift conditions
// THEN only strictly-later or orphan verifications trigger needs_review (C3)
// WHY ancestry drift must avoid false positives for older touching commits
func TestIsCommitAfter(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "a.txt", "1\n")
	c1 := commitAll(t, dir, "c1")
	writeRepoFile(t, dir, "a.txt", "2\n")
	c2 := commitAll(t, dir, "c2")
	cases := []struct {
		name                          string
		verified, touching, head      string
		want                          bool
	}{
		{"never verified", "", c1, c2, true},
		{"same commit", c2, c1, c2, false},
		{"touching after verified", c1, c2, c2, true},
		{"touching same as verified", c1, c1, c2, false},
		{"orphan verified", "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", c1, c2, true},
	}
	for _, tc := range cases {
		if got := isCommitAfter(ctx, dir, tc.verified, tc.touching, tc.head); got != tc.want {
			t.Fatalf("%s: isCommitAfter = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// GIVEN an active invariant verified at C1 applying to a file
// WHEN a later commit touches that file
// THEN the invariant becomes needs_review (C3)
// WHY unverified/stale facts must be resurfaced after code changes
func TestIngestDriftOnTouch(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "a.txt", "1\n")
	c1 := commitAll(t, dir, "c1")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest c1: %v", err)
	}
	inv := domain.Node{ID: "inv:drift", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: ptr("acme/site"), Title: "drift", Body: "fact", Source: "session:1", Status: domain.StatusActive, VerifiedCommit: c1}
	if err := st.UpsertNodeAs(ctx, domain.RoleReviewer, inv); err != nil {
		t.Fatalf("invariant: %v", err)
	}
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: inv.ID, ToID: "file:acme/site:a.txt", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "test"}); err != nil {
		t.Fatalf("applies_to: %v", err)
	}

	writeRepoFile(t, dir, "a.txt", "2\n")
	commitAll(t, dir, "c2")
	res, err := IngestRepo(ctx, st, "acme/site", Options{})
	if err != nil || res.DriftMarked < 1 {
		t.Fatalf("ingest c2 = %+v, %v; want drift", res, err)
	}
	got, err := st.GetNode(ctx, inv.ID)
	if err != nil || got.Status != domain.StatusNeedsReview {
		t.Fatalf("invariant after drift = %+v, %v", got, err)
	}
}

// GIVEN invariants attached to files that are later renamed or deleted
// WHEN those commits are ingested
// THEN applies_to migrates to the new path and active facts go needs_review (C4/M3)
// WHY renames/deletes must never orphan soft facts
func TestIngestRenameAndDelete(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "Email.java", "class Email {}\n")
	writeRepoFile(t, dir, "AuthFilter.java", "class AuthFilter {}\n")
	c1 := commitAll(t, dir, "c1")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest c1: %v", err)
	}
	emailInv := domain.Node{ID: "inv:email", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: ptr("acme/site"), Title: "email", Body: "fact", Source: "session:1", Status: domain.StatusActive, VerifiedCommit: c1}
	authInv := domain.Node{ID: "inv:auth", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: ptr("acme/site"), Title: "auth", Body: "fact", Source: "session:1", Status: domain.StatusActive, VerifiedCommit: c1}
	for _, n := range []domain.Node{emailInv, authInv} {
		if err := st.UpsertNodeAs(ctx, domain.RoleReviewer, n); err != nil {
			t.Fatalf("invariant %s: %v", n.ID, err)
		}
	}
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: emailInv.ID, ToID: "file:acme/site:Email.java", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "test"}); err != nil {
		t.Fatalf("email applies_to: %v", err)
	}
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: authInv.ID, ToID: "file:acme/site:AuthFilter.java", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "test"}); err != nil {
		t.Fatalf("auth applies_to: %v", err)
	}

	runGitTest(t, dir, "mv", "Email.java", "EmailService.java")
	commitAll(t, dir, "rename email")
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest rename: %v", err)
	}
	if !hasEdge(t, st, emailInv.ID, domain.RelAppliesTo, "file:acme/site:EmailService.java") {
		t.Fatal("applies_to was not migrated to the renamed file")
	}
	if hasEdge(t, st, emailInv.ID, domain.RelAppliesTo, "file:acme/site:Email.java") {
		t.Fatal("old applies_to edge must be removed by the pure rename")
	}
	if got, _ := st.GetNode(ctx, emailInv.ID); got.Status != domain.StatusNeedsReview {
		t.Fatalf("email invariant status = %q, want needs_review", got.Status)
	}

	runGitTest(t, dir, "rm", "-q", "AuthFilter.java")
	commitAll(t, dir, "delete auth")
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest delete: %v", err)
	}
	if got, _ := st.GetNode(ctx, authInv.ID); got.Status != domain.StatusNeedsReview {
		t.Fatalf("auth invariant status = %q, want needs_review", got.Status)
	}
	// M3: the deleted file keeps a stable anchor node.
	if !nodeExists(t, st, "file:acme/site:AuthFilter.java") {
		t.Fatal("deleted file anchor must remain for applies_to edges")
	}
}

// GIVEN adr-001 that becomes superado por adr-002 with a soft fact attached
// WHEN the change is ingested
// THEN a supersedes edge is created and the fact goes needs_review (I3)
// WHY superseded ADRs must cascade review to dependent soft facts
func TestIngestAdrSuperado(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "docs/sprints/001/adr-001-old.md", "# Old ADR\n\n| **Estado** | `en implementación` |\n")
	writeRepoFile(t, dir, "docs/sprints/002/adr-002-new.md", "# New ADR\n\n| **Estado** | `implementado` |\n")
	commitAll(t, dir, "docs v1")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest docs: %v", err)
	}
	inv := domain.Node{ID: "inv:adr", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: ptr("acme/site"), Title: "adr fact", Body: "fact", Source: "session:1", Status: domain.StatusActive}
	if err := st.UpsertNodeAs(ctx, domain.RoleReviewer, inv); err != nil {
		t.Fatalf("invariant: %v", err)
	}
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: inv.ID, ToID: "adr:acme/site:001", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "test"}); err != nil {
		t.Fatalf("applies_to adr: %v", err)
	}

	writeRepoFile(t, dir, "docs/sprints/001/adr-001-old.md", "# Old ADR\n\n| **Estado** | `superado` |\n\nSuperado por: [adr-002](adr-002-new.md)\n")
	commitAll(t, dir, "docs supersede")
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest supersede: %v", err)
	}
	edges, err := st.ListEdgesForNode(ctx, "adr:acme/site:001")
	if err != nil {
		t.Fatalf("edges: %v", err)
	}
	found := false
	for _, e := range edges {
		if e.Relation == domain.RelSupersedes && e.FromID == "adr:acme/site:002" {
			found = true
		}
	}
	if !found {
		t.Fatal("supersedes adr-002 -> adr-001 edge missing")
	}
	if got, _ := st.GetNode(ctx, inv.ID); got.Status != domain.StatusNeedsReview {
		t.Fatalf("adr-dependent fact status = %q, want needs_review", got.Status)
	}
}

// GIVEN an uncommitted working-tree edit to a doc plus a separate commit
// WHEN ingestion runs
// THEN docs are read from HEAD, not from the dirty working tree (A2)
// WHY ingestion must be reproducible and independent of local uncommitted state
func TestIngestDocsFromHEADNotWorktree(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "docs/sprints/001/adr-001.md", "# ADR\n\n| **Estado** | `en implementación` |\n")
	commitAll(t, dir, "docs committed")
	// Dirty working-tree edit that is NOT committed.
	writeRepoFile(t, dir, "docs/sprints/001/adr-001.md", "# ADR\n\n| **Estado** | `implementado` |\n")
	writeRepoFile(t, dir, "other.txt", "x\n")
	runGitTest(t, dir, "add", "other.txt")
	runGitTest(t, dir, "commit", "-q", "-m", "other only")

	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("IngestRepo: %v", err)
	}
	node, err := st.GetNode(ctx, "adr:acme/site:001")
	if err != nil {
		t.Fatalf("adr node: %v", err)
	}
	if !strings.Contains(node.Body, "en implementación") {
		t.Fatalf("adr body = %q; expected HEAD status, not the dirty worktree", node.Body)
	}
}

// GIVEN numbered and unnumbered PDR documents
// WHEN ingestion parses docs
// THEN only numbered sprint PDRs enter Layer 1 (A1)
// WHY unnumbered initiative PDRs are explicitly out of the deterministic graph
func TestIngestUnnumberedPdrExcluded(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "docs/sprints/pdr-memoria.md", "# Functional PDR\n\n| **Estado** | `aprobado` |\n")
	writeRepoFile(t, dir, "docs/sprints/001/pdr-001-x.md", "# Sprint PDR\n\n| **Estado** | `aprobado` |\n")
	commitAll(t, dir, "docs")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("IngestRepo: %v", err)
	}
	if !nodeExists(t, st, "pdr:acme/site:001") {
		t.Fatal("numbered sprint PDR missing")
	}
	if nodeExists(t, st, "pdr:acme/site:pdr-memoria") {
		t.Fatal("unnumbered PDR must not be indexed")
	}
}

// GIVEN a path that is not a Git work tree
// WHEN ingestion runs
// THEN it returns ErrNotGitRepo (A3)
// WHY invalid roots must not be confused with empty repos
func TestIngestNotGitRepo(t *testing.T) {
	ctx := context.Background()
	st := newMemStore(t)
	dir := t.TempDir()
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); !errors.Is(err, ErrNotGitRepo) {
		t.Fatalf("IngestRepo(non-repo) = %v, want ErrNotGitRepo", err)
	}
}

// GIVEN an initialised repo with no commits
// WHEN ingestion runs
// THEN it is a clean no-op (A3)
// WHY an empty repo is not an error
func TestIngestEmptyRepo(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	res, err := IngestRepo(ctx, st, "acme/site", Options{})
	if err != nil {
		t.Fatalf("IngestRepo(empty) error: %v", err)
	}
	if res.CommitsProcessed != 0 || res.HeadSHA != "" {
		t.Fatalf("empty repo result = %+v", res)
	}
}

func ptr(s string) *string { return &s }

// GIVEN a rename with no attached layer-2 fact
// WHEN the rename commit is ingested
// THEN it succeeds (DeleteEdge on a missing edge is a no-op, A2)
// WHY a pure rename or a double rename must never break ingestion
func TestIngestRenameWithoutInvariant(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "Email.java", "class Email {}\n")
	commitAll(t, dir, "c1")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest c1: %v", err)
	}
	runGitTest(t, dir, "mv", "Email.java", "EmailService.java")
	commitAll(t, dir, "rename without invariant")
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("ingest rename without invariant: %v", err)
	}
	if !nodeExists(t, st, "file:acme/site:EmailService.java") {
		t.Fatal("renamed file node missing")
	}
}

// GIVEN adr-001 marked superado por adr-002 where adr-002 is absent from docs
// WHEN docs are ingested
// THEN the adr-002 placeholder uses source "doc:placeholder"
// WHY placeholders without a commit must not claim a git source
func TestIngestSuperadorPlaceholderSource(t *testing.T) {
	ctx := context.Background()
	dir := newGitRepo(t)
	writeRepoFile(t, dir, "docs/sprints/001/adr-001-old.md", "# Old\n\n| **Estado** | `superado` |\n\nSuperado por: [adr-002](adr-002-new.md)\n")
	commitAll(t, dir, "docs")
	st := newMemStore(t)
	addRepo(t, st, "acme/site", dir)
	if _, err := IngestRepo(ctx, st, "acme/site", Options{}); err != nil {
		t.Fatalf("IngestRepo: %v", err)
	}
	node, err := st.GetNode(ctx, "adr:acme/site:002")
	if err != nil {
		t.Fatalf("placeholder adr-002: %v", err)
	}
	if node.Source != "doc:placeholder" {
		t.Fatalf("placeholder source = %q, want doc:placeholder", node.Source)
	}
}
