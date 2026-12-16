package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/engrammigrate"
	"github.com/sanahujadev/skills-agents/memory/internal/portable"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func writeFileT(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func mustMarshalT(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func permOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.Mode().Perm()
}

func noTempFiles(t *testing.T, dir string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".engram-migrate-*.tmp"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("leftover temp files: %v", matches)
	}
}

func simpleValidExport(t *testing.T) []byte {
	t.Helper()
	exp := engrammigrate.EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []engrammigrate.EngramObservation{
			{ID: 1, Type: "pattern", Title: "Cache pattern", Content: "safe body", Project: "skills-agents", SyncID: "s1", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		},
		Relations: []engrammigrate.EngramRelation{},
	}
	return mustMarshalT(t, exp)
}

func TestConvertDryRunDoesNotWriteOrCreateDirs(t *testing.T) {
	// GIVEN a valid export and output paths under a nonexistent nested directory
	// WHEN convert runs with --dry-run (with and without output flags)
	// THEN it exits 0, prints a summary and creates neither files nor directories
	// WHY M5: dry-run must be a pure preview with zero filesystem side effects
	dir := t.TempDir()
	inPath := filepath.Join(dir, "export.json")
	writeFileT(t, inPath, simpleValidExport(t))

	code, stdout, stderr := runCLI("convert", "--in", inPath, "--dry-run")
	if code != 0 || stderr != "" {
		t.Fatalf("dry-run rc=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "convert [dry-run]") || !strings.Contains(stdout, "inventory total=1") {
		t.Fatalf("dry-run stdout = %q", stdout)
	}

	outBase := filepath.Join(dir, "deep", "nested")
	outPath := filepath.Join(outBase, "snap.json")
	reportPath := filepath.Join(outBase, "report.json")
	quarantinePath := filepath.Join(outBase, "quarantine.md")
	code, stdout, stderr = runCLI("convert", "--in", inPath, "--dry-run",
		"--out", outPath, "--report", reportPath, "--quarantine", quarantinePath,
		"--repo-root", "sanahujadev/skills-agents="+dir)
	if code != 0 || stderr != "" {
		t.Fatalf("dry-run outputs rc=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "convert [dry-run]") {
		t.Fatalf("stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, "deep")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry-run created directory tree: %v", err)
	}
	noTempFiles(t, dir)
}

func TestConvertRealPermissionsJSONAndNoSecrets(t *testing.T) {
	// GIVEN an export with secrets, quarantine, relations and a local repo ADR implemented
	// WHEN convert writes Snapshot/report/quarantine to a nested output dir
	// THEN files are 0600, dirs 0700, outputs validate, promotion/report are exact and no secret leaks
	// WHY RF-01..RF-04 require auditable artifacts with restrictive permissions and scrub
	dir := t.TempDir()
	repoRoot := filepath.Join(dir, "localrepo")
	writeFileT(t, filepath.Join(repoRoot, "docs/sprints/001/adr-001-footprint.md"),
		[]byte("# ADR-001\n\nEstado: implementado\n"))

	ghToken := "ghp_" + strings.Repeat("G", 36)
	awsKey := "AKIA" + strings.Repeat("W", 16)
	badEmail := "bob@corp.example"
	edgeEmail := "carol@corp.example"
	safeEmail := "user@example.com"

	exp := engrammigrate.EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []engrammigrate.EngramObservation{
			{ID: 1, Type: "pattern", Project: "skills-agents", SyncID: "s1", Title: "Cache pattern ADR-001", Content: "gh token " + ghToken + " safe " + safeEmail, CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T02:00:00Z"},
			{ID: 2, Type: "learning", Project: "skills-agents", SyncID: "s2", Title: "Learning", Content: "aws " + awsKey, CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 3, Type: "feature", Project: "skills-agents", SyncID: "s3", Title: "Feature " + badEmail, Content: "safe " + safeEmail, CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 4, Type: "pattern", Project: "gentle-ai-engram", SyncID: "s4", Title: "Gentle", Content: "gentle body", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 5, Type: "session_summary", Project: "skills-agents", SyncID: "s5", Title: "Summary", Content: "summary", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		},
		Relations: []engrammigrate.EngramRelation{
			{SyncID: "r1", SourceID: "s2", TargetID: "s1", Relation: "supersedes", Reason: "edge note " + edgeEmail, CreatedAt: "2026-12-16T03:00:00Z"},
			{SyncID: "r2", SourceID: "s1", TargetID: "s2", Relation: "related", Reason: "rel", CreatedAt: "2026-12-16T03:00:00Z"},
		},
	}
	raw := mustMarshalT(t, exp)
	inPath := filepath.Join(dir, "export.json")
	writeFileT(t, inPath, raw)

	outBase := filepath.Join(dir, "artifacts", "sub")
	outPath := filepath.Join(outBase, "snap.json")
	reportPath := filepath.Join(outBase, "report.json")
	quarantinePath := filepath.Join(outBase, "quarantine.md")
	code, stdout, stderr := runCLI("convert", "--in", inPath,
		"--out", outPath, "--report", reportPath, "--quarantine", quarantinePath,
		"--repo-root", "sanahujadev/skills-agents="+repoRoot)
	if code != 0 || stderr != "" {
		t.Fatalf("convert rc=%d stderr=%q", code, stderr)
	}
	if strings.TrimSpace(stdout) == "" || strings.Contains(stdout, "ERR") {
		t.Fatalf("summary stdout = %q", stdout)
	}

	if perm := permOf(t, filepath.Join(dir, "artifacts")); perm != 0o700 {
		t.Fatalf("artifacts perm = %o, want 700", perm)
	}
	if perm := permOf(t, outBase); perm != 0o700 {
		t.Fatalf("sub perm = %o, want 700", perm)
	}
	for _, p := range []string{outPath, reportPath, quarantinePath} {
		if perm := permOf(t, p); perm != 0o600 {
			t.Fatalf("%s perm = %o, want 600", p, perm)
		}
	}
	noTempFiles(t, outBase)

	snap, err := portable.ReadSnapshotFile(outPath)
	if err != nil {
		t.Fatalf("ReadSnapshotFile: %v", err)
	}
	if len(snap.Nodes) != 2 || len(snap.Edges) != 1 || len(snap.Repos) != 1 {
		t.Fatalf("snapshot counts nodes=%d edges=%d repos=%d", len(snap.Nodes), len(snap.Edges), len(snap.Repos))
	}
	nodesByID := map[string]portable.SnapshotNode{}
	for _, n := range snap.Nodes {
		nodesByID[n.ID] = n
	}
	s1, ok := nodesByID["engram:sync:s1"]
	if !ok || s1.Status != "active" || !strings.Contains(s1.Body, "[REDACTED:github_token]") || !strings.Contains(s1.Body, safeEmail) {
		t.Fatalf("s1 = %+v", s1)
	}
	s2, ok := nodesByID["engram:sync:s2"]
	if !ok || s2.Status != "needs_review" || !strings.Contains(s2.Body, "[REDACTED:aws_access_key]") {
		t.Fatalf("s2 = %+v", s2)
	}
	if !strings.Contains(snap.Edges[0].Note, "[REDACTED:email]") {
		t.Fatalf("edge note not scrubbed: %q", snap.Edges[0].Note)
	}

	var report engrammigrate.Report
	reportRaw, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	if err := json.Unmarshal(reportRaw, &report); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if report.InputSHA256 != sha256Hex(raw) {
		t.Fatalf("input_sha256 = %q, want %q", report.InputSHA256, sha256Hex(raw))
	}
	inv := report.Inventory
	if inv.TotalExport != 5 || inv.Automatico != 2 || inv.Cuarentena != 2 || inv.ExcluidasSessionSummary != 1 || inv.OtrasExclusionesReportadas != 0 {
		t.Fatalf("inventory = %+v", inv)
	}
	if inv.TotalExport != inv.Automatico+inv.Cuarentena+inv.ExcluidasSessionSummary+inv.OtrasExclusionesReportadas {
		t.Fatal("inventory equation failed")
	}
	rel := report.Relations
	if rel.TotalRelations != 2 || rel.MappedRelations != 1 || rel.UnsupportedRelations != 1 || rel.SkippedRelations != 0 {
		t.Fatalf("relations = %+v", rel)
	}
	if rel.TotalRelations != rel.MappedRelations+rel.UnsupportedRelations+rel.SkippedRelations {
		t.Fatal("relations equation failed")
	}
	wantScrub := map[string]int{"github_token": 1, "aws_access_key": 1, "email": 2}
	if report.Scrub.TotalRedactions != 4 || len(report.Scrub.ByCategory) != len(wantScrub) {
		t.Fatalf("scrub = %+v", report.Scrub)
	}
	for k, v := range wantScrub {
		if report.Scrub.ByCategory[k] != v {
			t.Fatalf("scrub category %s = %d, want %d", k, report.Scrub.ByCategory[k], v)
		}
	}
	promos := map[string]engrammigrate.PromotionEvidence{}
	for _, p := range report.Promotions {
		promos[p.NodeID] = p
	}
	p1 := promos["engram:sync:s1"]
	if p1.StatusFinal != "active" || p1.Motivo != "matched_adr_implementado" || p1.ADRPath != "docs/sprints/001/adr-001-footprint.md" {
		t.Fatalf("promotion s1 = %+v", p1)
	}
	p2 := promos["engram:sync:s2"]
	if p2.StatusFinal != "needs_review" || p2.Motivo != "sin_respaldo_adr_implementado" || p2.ADRPath != "" {
		t.Fatalf("promotion s2 = %+v", p2)
	}
	corpus := report.ADRCorpus["sanahujadev/skills-agents"]
	if corpus.RepoRoot != repoRoot || len(corpus.ImplementedADRs) != 1 || corpus.ImplementedADRs[0] != "docs/sprints/001/adr-001-footprint.md" {
		t.Fatalf("adr corpus = %+v", corpus)
	}

	quarantineData, err := os.ReadFile(quarantinePath)
	if err != nil {
		t.Fatalf("read quarantine: %v", err)
	}
	snapData, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	secrets := []string{ghToken, awsKey, badEmail, edgeEmail}
	outputs := map[string]string{
		"stdout":        stdout,
		"stderr":        stderr,
		"report.json":   string(reportRaw),
		"quarantine.md": string(quarantineData),
		"snapshot.json": string(snapData),
	}
	for name, body := range outputs {
		for _, secret := range secrets {
			if strings.Contains(body, secret) {
				t.Fatalf("%s leaked secret %q", name, secret)
			}
		}
	}
	if !strings.Contains(string(quarantineData), "[REDACTED:email]") || !strings.Contains(string(quarantineData), "unmapped_project") {
		t.Fatalf("quarantine markdown = %q", string(quarantineData))
	}
}

func TestConvertImportE2EQueryRolesAndParseRole(t *testing.T) {
	// GIVEN a realistic export with L2/L3 nodes, a supersedes relation, quarantine and an excluded summary
	// WHEN convert produces the snapshot and it is imported (dry-run, real, re-import) into a scratch DB
	// THEN counters/idempotency are exact and query.Service projects roles while engineer is rejected
	// WHY PDR-020 §2/RF-05 defines the end-to-end contract against store/portable/query/domain
	dir := t.TempDir()
	exp := engrammigrate.EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []engrammigrate.EngramObservation{
			{ID: 1, Type: "pattern", Project: "skills-agents", SyncID: "e1", Title: "Kernel invariant", Content: "Kernel invariant body", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 2, Type: "bugfix", Project: "skills-agents", SyncID: "e2", Title: "Kernel incident", Content: "Kernel incident body", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T02:00:00Z"},
			{ID: 3, Type: "architecture", Project: "skills-agents", SyncID: "e3", Title: "Kernel solution", Content: "Kernel architecture body", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 4, Type: "feature", Project: "skills-agents", SyncID: "e4", Title: "Feature", Content: "q", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 5, Type: "pattern", Project: "gentle-ai-engram", SyncID: "e5", Title: "Gentle", Content: "g", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 6, Type: "session_summary", Project: "skills-agents", SyncID: "e6", Title: "Summary", Content: "s", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		},
		Relations: []engrammigrate.EngramRelation{
			{SyncID: "er1", SourceID: "e2", TargetID: "e1", Relation: "supersedes", Reason: "e2 replaces e1", CreatedAt: "2026-12-16T03:00:00Z"},
			{SyncID: "er2", SourceID: "e1", TargetID: "e2", Relation: "related", Reason: "x", CreatedAt: "2026-12-16T03:00:00Z"},
		},
	}
	inPath := filepath.Join(dir, "export.json")
	writeFileT(t, inPath, mustMarshalT(t, exp))
	outPath := filepath.Join(dir, "snap.json")
	reportPath := filepath.Join(dir, "report.json")
	quarantinePath := filepath.Join(dir, "quarantine.md")

	code, _, stderr := runCLI("convert", "--in", inPath, "--out", outPath, "--report", reportPath, "--quarantine", quarantinePath)
	if code != 0 {
		t.Fatalf("convert rc=%d stderr=%q", code, stderr)
	}
	snap, err := portable.ReadSnapshotFile(outPath)
	if err != nil {
		t.Fatalf("ReadSnapshotFile: %v", err)
	}
	if len(snap.Repos) != 1 || len(snap.Nodes) != 3 || len(snap.Edges) != 1 {
		t.Fatalf("snapshot counts repos=%d nodes=%d edges=%d", len(snap.Repos), len(snap.Nodes), len(snap.Edges))
	}

	st, err := store.Open(filepath.Join(dir, "memory.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	ctx := context.Background()

	dry, err := portable.Import(ctx, st.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictNewest, DryRun: true})
	if err != nil {
		t.Fatalf("Import dry-run: %v", err)
	}
	if !dry.DryRun || dry.Repos.Inserted != 1 || dry.Nodes.Inserted != 3 || dry.Edges.Inserted != 1 {
		t.Fatalf("dry-run report = %+v", dry)
	}
	reposAfterDry, err := st.ListRepos(ctx)
	if err != nil || len(reposAfterDry) != 0 {
		t.Fatalf("dry-run mutated repos: %v %v", reposAfterDry, err)
	}
	nodesAfterDry, err := st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerHard, domain.LayerGranular, domain.LayerMacro}, "", nil, true, 0)
	if err != nil || len(nodesAfterDry) != 0 {
		t.Fatalf("dry-run mutated nodes: %v %v", nodesAfterDry, err)
	}

	first, err := portable.Import(ctx, st.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("Import first: %v", err)
	}
	if first.Repos.Inserted != 1 || first.Nodes.Inserted != 3 || first.Edges.Inserted != 1 {
		t.Fatalf("first import = %+v", first)
	}
	if len(first.UnlinkedRepos) != 1 || first.UnlinkedRepos[0] != "sanahujadev/skills-agents" {
		t.Fatalf("unlinked repos = %+v", first.UnlinkedRepos)
	}

	second, err := portable.Import(ctx, st.DB(), snap, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("Import second: %v", err)
	}
	if second.Nodes.Inserted != 0 || second.Nodes.Updated != 0 || second.Edges.Inserted != 0 || second.Edges.Updated != 0 || second.Repos.Inserted != 0 {
		t.Fatalf("second import not idempotent: %+v", second)
	}

	svc := query.New(st)
	arch, err := svc.Recall(ctx, domain.RoleArchitect, query.RecallParams{Query: "Kernel"})
	if err != nil {
		t.Fatalf("architect recall: %v", err)
	}
	if len(arch) == 0 {
		t.Fatal("architect recall returned no nodes")
	}
	for _, n := range arch {
		if n.Layer != domain.LayerMacro {
			t.Fatalf("architect leaked layer %d node %s", n.Layer, n.ID)
		}
	}
	rev, err := svc.Recall(ctx, domain.RoleReviewer, query.RecallParams{Query: "Kernel"})
	if err != nil {
		t.Fatalf("reviewer recall: %v", err)
	}
	human, err := svc.Recall(ctx, domain.RoleHuman, query.RecallParams{Query: "Kernel"})
	if err != nil {
		t.Fatalf("human recall: %v", err)
	}
	layersOf := func(nodes []domain.Node) map[domain.Layer]bool {
		out := map[domain.Layer]bool{}
		for _, n := range nodes {
			out[n.Layer] = true
		}
		return out
	}
	for name, nodes := range map[string][]domain.Node{"reviewer": rev, "human": human} {
		layers := layersOf(nodes)
		if len(nodes) != 3 || !layers[domain.LayerGranular] || !layers[domain.LayerMacro] || layers[domain.LayerHard] {
			t.Fatalf("%s recall layers=%v len=%d", name, layers, len(nodes))
		}
	}

	if _, err := domain.ParseRole("engineer"); !errors.Is(err, domain.ErrForbiddenRole) {
		t.Fatalf("ParseRole(engineer) err = %v, want ErrForbiddenRole", err)
	}
	if _, err := svc.Recall(ctx, domain.Role("engineer"), query.RecallParams{Query: "Kernel"}); err == nil {
		t.Fatal("Recall(engineer) should fail")
	}
}

func TestScrubCheckCleanDirtyJSONAndText(t *testing.T) {
	// GIVEN a clean converted snapshot (with safe example emails) and a synthetic dirty snapshot
	// WHEN scrub-check runs in text and --json modes
	// THEN clean exits 0 with findings [] and dirty exits 3 without leaking literal secrets
	// WHY RF-04 requires exit 0/3 and findings [] (not null) without exposing values
	dir := t.TempDir()
	inPath := filepath.Join(dir, "export.json")
	writeFileT(t, inPath, simpleValidExport(t))
	outPath := filepath.Join(dir, "snap.json")
	reportPath := filepath.Join(dir, "report.json")
	quarantinePath := filepath.Join(dir, "quarantine.md")
	if code, _, stderr := runCLI("convert", "--in", inPath, "--out", outPath, "--report", reportPath, "--quarantine", quarantinePath); code != 0 {
		t.Fatalf("convert rc=%d stderr=%q", code, stderr)
	}

	code, stdout, stderr := runCLI("scrub-check", "--in", outPath, "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("clean json rc=%d stderr=%q", code, stderr)
	}
	var payload struct {
		Clean         bool                                 `json:"clean"`
		FindingsCount int                                  `json:"findings_count"`
		Findings      []engrammigrate.SnapshotScrubFinding `json:"findings"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("decode scrub-check json: %v\n%s", err, stdout)
	}
	if !payload.Clean || payload.FindingsCount != 0 || payload.Findings == nil || len(payload.Findings) != 0 {
		t.Fatalf("clean payload = %+v", payload)
	}
	if !strings.Contains(stdout, `"findings": []`) || strings.Contains(stdout, `"findings": null`) {
		t.Fatalf("clean findings must be [] not null: %s", stdout)
	}
	code, stdout, stderr = runCLI("scrub-check", "--in", outPath)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "clean") {
		t.Fatalf("clean text rc=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	ghToken := "ghp_" + strings.Repeat("K", 36)
	awsKey := "AKIA" + strings.Repeat("Q", 16)
	badEmail := "leak@corp.example"
	dirty := portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    "2026-12-16T00:00:00Z",
		Filters:       portable.ExportFilters{Layers: []int{2, 3}, Repo: ""},
		Repos:         []portable.SnapshotRepo{},
		Nodes: []portable.SnapshotNode{
			{ID: "node-1", Layer: 2, Kind: "invariant", Title: "leak " + ghToken, Body: "aws " + awsKey + " mail " + badEmail, Source: "engram:s1", Status: "active", VerifiedCommit: "", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z", RefOnly: false},
		},
		Edges: []portable.SnapshotEdge{},
	}
	dirtyRaw := mustMarshalT(t, dirty)
	dirtyPath := filepath.Join(dir, "dirty.json")
	writeFileT(t, dirtyPath, dirtyRaw)

	code, stdout, stderr = runCLI("scrub-check", "--in", dirtyPath, "--json")
	if code != 3 {
		t.Fatalf("dirty json rc=%d, want 3; stderr=%q", code, stderr)
	}
	var dirtyPayload struct {
		Clean         bool                                 `json:"clean"`
		FindingsCount int                                  `json:"findings_count"`
		Findings      []engrammigrate.SnapshotScrubFinding `json:"findings"`
	}
	if err := json.Unmarshal([]byte(stdout), &dirtyPayload); err != nil {
		t.Fatalf("decode dirty json: %v\n%s", err, stdout)
	}
	if dirtyPayload.Clean || dirtyPayload.FindingsCount < 1 || len(dirtyPayload.Findings) != dirtyPayload.FindingsCount {
		t.Fatalf("dirty payload = %+v", dirtyPayload)
	}
	for _, f := range dirtyPayload.Findings {
		if f.Location == "" || f.Category == "" || f.Count < 1 {
			t.Fatalf("invalid finding = %+v", f)
		}
	}
	for _, secret := range []string{ghToken, awsKey, badEmail} {
		if strings.Contains(stdout, secret) || strings.Contains(stderr, secret) {
			t.Fatalf("scrub-check leaked secret %q", secret)
		}
	}

	code, stdout, stderr = runCLI("scrub-check", "--in", dirtyPath)
	if code != 3 {
		t.Fatalf("dirty text rc=%d, want 3", code)
	}
	if !strings.Contains(stdout, "finding") || !strings.Contains(stdout, "node:node-1:title") {
		t.Fatalf("dirty text stdout = %q", stdout)
	}
	for _, secret := range []string{ghToken, awsKey, badEmail} {
		if strings.Contains(stdout, secret) || strings.Contains(stderr, secret) {
			t.Fatalf("dirty text leaked secret %q", secret)
		}
	}
}

func TestCLIUsageHelpAndErrors(t *testing.T) {
	// GIVEN valid/invalid files and malformed CLI invocations
	// WHEN running root/convert/scrub-check with help, bad flags, bad files and bad slug maps
	// THEN exit codes are exact (0 help, 1 I/O/invalid data, 2 usage) and nothing is written
	// WHY deterministic exit codes and --slug-map I/O-vs-usage distinctions are contractual
	dir := t.TempDir()
	validIn := filepath.Join(dir, "valid.json")
	writeFileT(t, validIn, simpleValidExport(t))
	badJSON := filepath.Join(dir, "bad.json")
	writeFileT(t, badJSON, []byte("{not json"))
	missing := filepath.Join(dir, "missing.json")
	outPath := filepath.Join(dir, "out.json")
	reportPath := filepath.Join(dir, "report.json")

	badSlugMap := filepath.Join(dir, "slug-bad.json")
	writeFileT(t, badSlugMap, []byte(`{"proj":"sin-owner"}`))
	badSlugJSON := filepath.Join(dir, "slug-json.json")
	writeFileT(t, badSlugJSON, []byte(`{bad`))

	for _, args := range [][]string{
		{"--help"}, {"-h"}, {"help"},
	} {
		code, stdout, stderr := runCLI(args...)
		if code != 0 || !strings.Contains(stdout, "Usage: engram-migrate") || !strings.Contains(stdout, "convert") || !strings.Contains(stdout, "scrub-check") || stderr != "" {
			t.Fatalf("root help %v rc=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}
	for _, args := range [][]string{
		{"convert", "--help"}, {"convert", "-h"}, {"convert", "help"},
	} {
		code, stdout, stderr := runCLI(args...)
		if code != 0 || !strings.Contains(stdout, "engram-migrate convert") || stderr != "" {
			t.Fatalf("convert help %v rc=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}
	for _, args := range [][]string{
		{"scrub-check", "--help"}, {"scrub-check", "-h"}, {"scrub-check", "help"},
	} {
		code, stdout, stderr := runCLI(args...)
		if code != 0 || !strings.Contains(stdout, "engram-migrate scrub-check") || stderr != "" {
			t.Fatalf("scrub-check help %v rc=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}

	for _, args := range [][]string{
		{},
		{"bogus"},
		{"convert"},
		{"convert", "--in", validIn},
		{"convert", "--in", validIn, "--out", outPath, "--report", reportPath},
		{"convert", "--in", validIn, "--dry-run", "--repo-root", "noequals"},
		{"convert", "--in", validIn, "--dry-run", "--unknown"},
		{"convert", "--in", validIn, "--dry-run", "extra"},
		{"convert", "--in", validIn, "--dry-run", "--slug-map", badSlugMap},
		{"convert", "--in", validIn, "--dry-run", "--slug-map", badSlugJSON},
		{"scrub-check"},
		{"scrub-check", "--in", validIn, "--unknown"},
		{"scrub-check", "--in", validIn, "extra"},
	} {
		code, _, stderr := runCLI(args...)
		if code != 2 {
			t.Fatalf("args %v rc=%d, want 2 (stderr=%q)", args, code, stderr)
		}
	}

	for _, args := range [][]string{
		{"convert", "--in", missing, "--dry-run"},
		{"convert", "--in", badJSON, "--dry-run"},
		{"convert", "--in", validIn, "--dry-run", "--slug-map", missing},
		{"scrub-check", "--in", missing},
		{"scrub-check", "--in", badJSON},
	} {
		code, _, stderr := runCLI(args...)
		if code != 1 {
			t.Fatalf("args %v rc=%d, want 1 (stderr=%q)", args, code, stderr)
		}
	}

	// Valid custom slug map still works in dry-run.
	validSlugMap := filepath.Join(dir, "slug-ok.json")
	writeFileT(t, validSlugMap, []byte(`{"other":"myorg/myrepo"}`))
	code, _, stderr := runCLI("convert", "--in", validIn, "--dry-run", "--slug-map", validSlugMap)
	if code != 0 || stderr != "" {
		t.Fatalf("valid slug map rc=%d stderr=%q", code, stderr)
	}
}

func cutoverCLIBackups(t *testing.T, path string) []string {
	t.Helper()
	matches, err := filepath.Glob(path + ".bak.*")
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	sort.Strings(matches)
	return matches
}

func TestDisableEngramCLIHelpGuardDryRunApplyAndErrors(t *testing.T) {
	// GIVEN OpenCode/Antigravity configs with Engram entries, a corrupt config, and malformed invocations
	// WHEN running disable-engram via the CLI with help, missing confirmation, --dry-run, --yes, bad client/positionals
	// THEN help exits 0 on stdout, missing --dry-run/--yes exits 2 without touching files, dry-run reports
	//      would_update without writes/backups, --yes --client opencode updates one result with a 0600 backup,
	//      corrupt config exits 1 fail-closed, and bad client/positionals exit 2
	// WHY PDR-021 §4.2 and review M2: explicit guard, machine-readable JSON, deterministic exit codes and help
	dir := t.TempDir()
	openCodePath := filepath.Join(dir, "opencode", "opencode.json")
	antigravityPath := filepath.Join(dir, "antigravity", "mcp_config.json")
	openCodeContent := `{"theme":"dark","mcp":{"engram":{"command":"engram"},"context7":{"url":"https://example.invalid"},"my-engram-notes":{"note":"decoy"}}}`
	antiContent := `{"mcpServers":{"engram":{"command":"engram"},"gentle-ai-engram_extra":{"command":"x"},"skills-memory-architect":{"command":"skills-memory"}}}`
	writeFileT(t, openCodePath, []byte(openCodeContent))
	writeFileT(t, antigravityPath, []byte(antiContent))

	// Root and subcommand help (review M2).
	code, stdout, stderr := runCLI("--help")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "disable-engram") {
		t.Fatalf("root help rc=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	for _, args := range [][]string{
		{"disable-engram", "--help"},
		{"disable-engram", "-h"},
		{"disable-engram", "help"},
	} {
		code, stdout, stderr = runCLI(args...)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "engram-migrate disable-engram") || !strings.Contains(stdout, "--dry-run") || !strings.Contains(stdout, "--yes") {
			t.Fatalf("help %v rc=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}

	// Guard: neither --dry-run nor --yes => exit 2, no mutation/backup.
	code, stdout, stderr = runCLI("disable-engram", "--client", "opencode", "--opencode-config", openCodePath)
	if code != 2 {
		t.Fatalf("guard rc=%d, want 2 (stdout=%q stderr=%q)", code, stdout, stderr)
	}
	if stdout != "" || !strings.Contains(stderr, "--dry-run") || !strings.Contains(stderr, "--yes") {
		t.Fatalf("guard output stdout=%q stderr=%q", stdout, stderr)
	}
	if got, _ := os.ReadFile(openCodePath); string(got) != openCodeContent {
		t.Fatalf("guard mutated config: %q", got)
	}
	if backups := cutoverCLIBackups(t, openCodePath); len(backups) != 0 {
		t.Fatalf("guard created backups: %v", backups)
	}

	// Dry-run --json => exit 0, would_update, no writes/backups.
	code, stdout, stderr = runCLI("disable-engram", "--client", "opencode", "--opencode-config", openCodePath, "--dry-run", "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("dry-run rc=%d stderr=%q", code, stderr)
	}
	var dryReport engrammigrate.DisableEngramReport
	if err := json.Unmarshal([]byte(stdout), &dryReport); err != nil {
		t.Fatalf("decode dry-run report: %v\n%s", err, stdout)
	}
	if !dryReport.DryRun || len(dryReport.Results) != 1 {
		t.Fatalf("dry-run report = %+v", dryReport)
	}
	dryRes := dryReport.Results[0]
	if dryRes.Client != engrammigrate.ClientOpenCode || dryRes.Action != "would_update" || dryRes.ConfigPath != openCodePath ||
		!reflect.DeepEqual(dryRes.RemovedKeys, []string{"engram"}) || dryRes.BackupPath != "" {
		t.Fatalf("dry-run result = %+v", dryRes)
	}
	if got, _ := os.ReadFile(openCodePath); string(got) != openCodeContent {
		t.Fatalf("dry-run mutated config: %q", got)
	}
	if backups := cutoverCLIBackups(t, openCodePath); len(backups) != 0 {
		t.Fatalf("dry-run created backups: %v", backups)
	}

	// Human dry-run summary on antigravity.
	code, stdout, stderr = runCLI("disable-engram", "--client", "antigravity", "--antigravity-config", antigravityPath, "--dry-run")
	if code != 0 || stderr != "" {
		t.Fatalf("human dry-run rc=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "disable-engram [dry-run]") || !strings.Contains(stdout, "client=antigravity") ||
		!strings.Contains(stdout, "action=would_update") || !strings.Contains(stdout, "engram,gentle-ai-engram_extra") {
		t.Fatalf("human dry-run stdout = %q", stdout)
	}
	if got, _ := os.ReadFile(antigravityPath); string(got) != antiContent {
		t.Fatalf("human dry-run mutated config: %q", got)
	}

	// Apply --yes --json --client opencode => exit 0, exactly 1 result, non-null removed_keys, 0600 backup.
	code, stdout, stderr = runCLI("disable-engram", "--client", "opencode", "--opencode-config", openCodePath, "--yes", "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("apply rc=%d stderr=%q", code, stderr)
	}
	var applyReport engrammigrate.DisableEngramReport
	if err := json.Unmarshal([]byte(stdout), &applyReport); err != nil {
		t.Fatalf("decode apply report: %v\n%s", err, stdout)
	}
	if applyReport.DryRun || len(applyReport.Results) != 1 {
		t.Fatalf("apply report = %+v", applyReport)
	}
	applyRes := applyReport.Results[0]
	if applyRes.Client != engrammigrate.ClientOpenCode || applyRes.Action != "updated" ||
		applyRes.RemovedKeys == nil || !reflect.DeepEqual(applyRes.RemovedKeys, []string{"engram"}) ||
		applyRes.BackupPath == "" || applyRes.ContainerKey != "mcp" {
		t.Fatalf("apply result = %+v", applyRes)
	}
	if mode := permOf(t, applyRes.BackupPath); mode != 0o600 {
		t.Fatalf("backup mode = %o, want 600", mode)
	}
	if got, _ := os.ReadFile(applyRes.BackupPath); string(got) != openCodeContent {
		t.Fatalf("backup content = %q", got)
	}
	var updated map[string]any
	updatedRaw, err := os.ReadFile(openCodePath)
	if err != nil {
		t.Fatalf("read updated config: %v", err)
	}
	if err := json.Unmarshal(updatedRaw, &updated); err != nil {
		t.Fatalf("decode updated config: %v", err)
	}
	mcpMap, _ := updated["mcp"].(map[string]any)
	if _, exists := mcpMap["engram"]; exists {
		t.Fatal("engram key not removed from OpenCode config")
	}
	if _, exists := mcpMap["context7"]; !exists {
		t.Fatal("context7 key lost from OpenCode config")
	}
	if _, exists := mcpMap["my-engram-notes"]; !exists {
		t.Fatal("decoy my-engram-notes key lost from OpenCode config")
	}
	if updated["theme"] != "dark" {
		t.Fatalf("root theme changed: %#v", updated["theme"])
	}
	if got, _ := os.ReadFile(antigravityPath); string(got) != antiContent {
		t.Fatalf("opencode-only run mutated antigravity config: %q", got)
	}
	if backups := cutoverCLIBackups(t, antigravityPath); len(backups) != 0 {
		t.Fatalf("opencode-only run created antigravity backups: %v", backups)
	}

	// Missing config reports not_found with non-null empty removed_keys.
	missingPath := filepath.Join(dir, "missing", "mcp_config.json")
	code, stdout, stderr = runCLI("disable-engram", "--client", "antigravity", "--antigravity-config", missingPath, "--dry-run", "--json")
	if code != 0 || stderr != "" {
		t.Fatalf("not_found rc=%d stderr=%q", code, stderr)
	}
	var missingReport engrammigrate.DisableEngramReport
	if err := json.Unmarshal([]byte(stdout), &missingReport); err != nil {
		t.Fatalf("decode not_found report: %v\n%s", err, stdout)
	}
	if len(missingReport.Results) != 1 || missingReport.Results[0].Action != "not_found" ||
		missingReport.Results[0].RemovedKeys == nil || len(missingReport.Results[0].RemovedKeys) != 0 {
		t.Fatalf("not_found report = %+v", missingReport)
	}
	if strings.Contains(stdout, `"removed_keys": null`) {
		t.Fatalf("not_found removed_keys must not be null: %s", stdout)
	}

	// Corrupt config => exit 1 fail-closed without mutation or backup.
	corruptPath := filepath.Join(dir, "corrupt.json")
	corruptContent := "{\"mcp\": {\"engram\": {}}} // invalid jsonc\n"
	writeFileT(t, corruptPath, []byte(corruptContent))
	code, stdout, stderr = runCLI("disable-engram", "--client", "opencode", "--opencode-config", corruptPath, "--yes", "--json")
	if code != 1 {
		t.Fatalf("corrupt rc=%d, want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "disable-engram") {
		t.Fatalf("corrupt stderr = %q", stderr)
	}
	if got, _ := os.ReadFile(corruptPath); string(got) != corruptContent {
		t.Fatalf("corrupt config mutated: %q", got)
	}
	if backups := cutoverCLIBackups(t, corruptPath); len(backups) != 0 {
		t.Fatalf("corrupt config created backups: %v", backups)
	}

	// Invalid client and positional arguments => exit 2.
	freshPath := filepath.Join(dir, "fresh.json")
	writeFileT(t, freshPath, []byte(openCodeContent))
	for _, args := range [][]string{
		{"disable-engram", "--client", "foo", "--opencode-config", freshPath, "--dry-run"},
		{"disable-engram", "--opencode-config", freshPath, "--dry-run", "extra"},
		{"disable-engram", "extra", "--opencode-config", freshPath, "--dry-run"},
		{"disable-engram", "--opencode-config", freshPath, "--dry-run", "--unknown"},
	} {
		code, _, stderr = runCLI(args...)
		if code != 2 {
			t.Fatalf("args %v rc=%d, want 2 (stderr=%q)", args, code, stderr)
		}
	}
	if got, _ := os.ReadFile(freshPath); string(got) != openCodeContent {
		t.Fatalf("usage error mutated config: %q", got)
	}
	if backups := cutoverCLIBackups(t, freshPath); len(backups) != 0 {
		t.Fatalf("usage error created backups: %v", backups)
	}
}

func reposBySlugT(t *testing.T, st *store.Store, ctx context.Context) map[string]domain.Repo {
	t.Helper()
	repos, err := st.ListRepos(ctx)
	if err != nil {
		t.Fatalf("ListRepos: %v", err)
	}
	out := make(map[string]domain.Repo, len(repos))
	for _, r := range repos {
		out[r.Slug] = r
	}
	return out
}

func recallNodeSetT(t *testing.T, st *store.Store, ctx context.Context, role domain.Role, q string) (map[string]domain.Node, []string) {
	t.Helper()
	nodes, err := query.New(st).Recall(ctx, role, query.RecallParams{Query: q, Limit: 100})
	if err != nil {
		t.Fatalf("Recall(%s): %v", role, err)
	}
	byID := make(map[string]domain.Node, len(nodes))
	ids := make([]string, 0, len(nodes))
	for _, n := range nodes {
		byID[n.ID] = n
		ids = append(ids, n.ID)
	}
	sort.Strings(ids)
	return byID, ids
}

func TestE2EBidirectionalUnification(t *testing.T) {
	// GIVEN two independent stores (PC and laptop) with different root_path values for skills-agents,
	//       a converted Engram snapshot (L2/L3 nodes + supersedes edge + second repo agentes-n8n) and
	//       a laptop-only L3 fact
	// WHEN exporting/scanning/importing PC -> laptop, linking unlinked repos, exporting/importing laptop -> PC,
	//      re-importing both directions, and querying role projections
	// THEN UnlinkedRepos is exact, local root_path values are preserved, the laptop fact reaches PC,
	//      re-imports are idempotent (0 inserted/updated), and architect/reviewer/human Recall sets converge
	//      while per-machine L1 repo:<slug> nodes stay local
	// WHY PDR-021 §4.3 / RF-07 defines the bidirectional unification contract over portable + store + query
	ctx := context.Background()
	tmp := t.TempDir()
	pcSkillsDir := filepath.Join(tmp, "pc", "skills-agents")
	laptopSkillsDir := filepath.Join(tmp, "laptop", "work", "skills-agents")
	laptopN8nDir := filepath.Join(tmp, "laptop", "work", "agentes-n8n")
	for _, d := range []string{pcSkillsDir, laptopSkillsDir, laptopN8nDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	pcStore, err := store.Open(filepath.Join(tmp, "pc.db"))
	if err != nil {
		t.Fatalf("open pc store: %v", err)
	}
	defer func() { _ = pcStore.Close() }()
	laptopStore, err := store.Open(filepath.Join(tmp, "laptop.db"))
	if err != nil {
		t.Fatalf("open laptop store: %v", err)
	}
	defer func() { _ = laptopStore.Close() }()

	if err := pcStore.AddRepo(ctx, domain.Repo{Slug: "sanahujadev/skills-agents", RootPath: pcSkillsDir}); err != nil {
		t.Fatalf("pc AddRepo: %v", err)
	}
	if err := laptopStore.AddRepo(ctx, domain.Repo{Slug: "sanahujadev/skills-agents", RootPath: laptopSkillsDir}); err != nil {
		t.Fatalf("laptop AddRepo: %v", err)
	}

	// Convert an Engram export and import it into PC.
	export := engrammigrate.EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []engrammigrate.EngramObservation{
			{ID: 1, Type: "pattern", Project: "skills-agents", SyncID: "pc-l2-a", Title: "Unification invariant alpha", Content: "unification body alpha", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 2, Type: "bugfix", Project: "skills-agents", SyncID: "pc-l2-b", Title: "Unification incident beta", Content: "unification body beta", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T02:00:00Z"},
			{ID: 3, Type: "architecture", Project: "skills-agents", SyncID: "pc-l3-a", Title: "Unification architecture gamma", Content: "unification body gamma", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 4, Type: "pattern", Project: "agentes-n8n", SyncID: "n8n-l2", Title: "Unification n8n invariant", Content: "unification body n8n", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		},
		Relations: []engrammigrate.EngramRelation{
			{SyncID: "pc-rel-1", SourceID: "pc-l2-a", TargetID: "pc-l2-b", Relation: "supersedes", Reason: "newer invariant", CreatedAt: "2026-12-16T03:00:00Z"},
		},
	}
	inPath := filepath.Join(tmp, "export.json")
	writeFileT(t, inPath, mustMarshalT(t, export))
	snapPath := filepath.Join(tmp, "converted", "snap.json")
	reportPath := filepath.Join(tmp, "converted", "report.json")
	quarantinePath := filepath.Join(tmp, "converted", "quarantine.md")
	code, _, stderr := runCLI("convert", "--in", inPath, "--out", snapPath, "--report", reportPath, "--quarantine", quarantinePath)
	if code != 0 {
		t.Fatalf("convert rc=%d stderr=%q", code, stderr)
	}
	convertedSnap, err := portable.ReadSnapshotFile(snapPath)
	if err != nil {
		t.Fatalf("ReadSnapshotFile: %v", err)
	}
	if len(convertedSnap.Nodes) != 4 || len(convertedSnap.Edges) != 1 || len(convertedSnap.Repos) != 2 {
		t.Fatalf("converted snapshot counts nodes=%d edges=%d repos=%d", len(convertedSnap.Nodes), len(convertedSnap.Edges), len(convertedSnap.Repos))
	}
	pcInitialImport, err := portable.Import(ctx, pcStore.DB(), convertedSnap, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("pc initial Import: %v", err)
	}
	if pcInitialImport.Nodes.Inserted != 4 || pcInitialImport.Edges.Inserted != 1 {
		t.Fatalf("pc initial import = %+v", pcInitialImport)
	}
	if !reflect.DeepEqual(pcInitialImport.UnlinkedRepos, []string{"sanahujadev/agentes-n8n"}) {
		t.Fatalf("pc initial UnlinkedRepos = %v", pcInitialImport.UnlinkedRepos)
	}

	// Laptop-only L3 fact (newer updated_at and unique ID).
	slugSkills := "sanahujadev/skills-agents"
	laptopNodeID := "laptop:contract:unification"
	if err := laptopStore.UpsertNode(ctx, domain.Node{
		ID:        laptopNodeID,
		Layer:     domain.LayerMacro,
		Kind:      domain.KindContract,
		RepoSlug:  &slugSkills,
		Title:     "Unification laptop solution",
		Body:      "unification laptop body",
		Source:    "laptop:manual",
		Status:    domain.StatusActive,
		CreatedAt: "2026-12-17T00:00:00Z",
		UpdatedAt: "2026-12-17T00:00:00Z",
	}); err != nil {
		t.Fatalf("laptop UpsertNode: %v", err)
	}

	// PC -> laptop.
	snapPC, err := portable.Export(ctx, pcStore.DB(), portable.ExportOptions{Layers: []int{2, 3}})
	if err != nil {
		t.Fatalf("Export PC: %v", err)
	}
	if findings := engrammigrate.ScanSnapshot(snapPC); len(findings) != 0 {
		t.Fatalf("snapPC scrub findings = %+v", findings)
	}
	if len(snapPC.Nodes) != 4 || len(snapPC.Edges) != 1 || len(snapPC.Repos) != 2 {
		t.Fatalf("snapPC counts nodes=%d edges=%d repos=%d", len(snapPC.Nodes), len(snapPC.Edges), len(snapPC.Repos))
	}
	pcToLaptop, err := portable.Import(ctx, laptopStore.DB(), snapPC, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("Import PC -> laptop: %v", err)
	}
	if pcToLaptop.Nodes.Inserted != 4 || pcToLaptop.Edges.Inserted != 1 || pcToLaptop.Repos.Inserted != 1 {
		t.Fatalf("pc->laptop report = %+v", pcToLaptop)
	}
	wantUnlinked := []string{"sanahujadev/agentes-n8n"}
	if !reflect.DeepEqual(pcToLaptop.UnlinkedRepos, wantUnlinked) {
		t.Fatalf("pc->laptop UnlinkedRepos = %v, want %v", pcToLaptop.UnlinkedRepos, wantUnlinked)
	}
	laptopRepos := reposBySlugT(t, laptopStore, ctx)
	if got := laptopRepos[slugSkills].RootPath; got != laptopSkillsDir {
		t.Fatalf("laptop skills-agents root_path = %q, want %q", got, laptopSkillsDir)
	}
	laptopSkillRepo, err := laptopStore.GetRepo(ctx, slugSkills)
	if err != nil || laptopSkillRepo.RootPath != laptopSkillsDir {
		t.Fatalf("laptop GetRepo skills-agents = %+v, err=%v", laptopSkillRepo, err)
	}
	if err := laptopStore.AddRepo(ctx, domain.Repo{Slug: "sanahujadev/agentes-n8n", RootPath: laptopN8nDir}); err != nil {
		t.Fatalf("laptop AddRepo n8n: %v", err)
	}
	laptopRepos = reposBySlugT(t, laptopStore, ctx)
	if got := laptopRepos["sanahujadev/agentes-n8n"].RootPath; got != laptopN8nDir {
		t.Fatalf("laptop n8n root_path = %q, want %q", got, laptopN8nDir)
	}
	if n8nRepoNode, err := laptopStore.GetNode(ctx, "repo:sanahujadev/agentes-n8n"); err != nil || n8nRepoNode.Layer != domain.LayerHard || n8nRepoNode.Kind != domain.KindRepo {
		t.Fatalf("laptop L1 n8n node = %+v, err=%v", n8nRepoNode, err)
	}

	// Laptop -> PC.
	snapLaptop, err := portable.Export(ctx, laptopStore.DB(), portable.ExportOptions{Layers: []int{2, 3}})
	if err != nil {
		t.Fatalf("Export laptop: %v", err)
	}
	if findings := engrammigrate.ScanSnapshot(snapLaptop); len(findings) != 0 {
		t.Fatalf("snapLaptop scrub findings = %+v", findings)
	}
	if len(snapLaptop.Nodes) != 5 || len(snapLaptop.Edges) != 1 {
		t.Fatalf("snapLaptop counts nodes=%d edges=%d", len(snapLaptop.Nodes), len(snapLaptop.Edges))
	}
	for _, n := range snapLaptop.Nodes {
		if n.Layer == 1 {
			t.Fatalf("snapLaptop unexpectedly exported L1 node %s (ref_only=%v)", n.ID, n.RefOnly)
		}
	}
	laptopToPC, err := portable.Import(ctx, pcStore.DB(), snapLaptop, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("Import laptop -> PC: %v", err)
	}
	if laptopToPC.Nodes.Inserted != 1 || laptopToPC.Nodes.Updated != 0 || laptopToPC.Edges.Inserted != 0 || laptopToPC.Edges.Updated != 0 {
		t.Fatalf("laptop->PC report = %+v", laptopToPC)
	}
	if len(laptopToPC.UnlinkedRepos) != 0 {
		t.Fatalf("laptop->PC UnlinkedRepos = %v, want empty", laptopToPC.UnlinkedRepos)
	}
	if gotNode, err := pcStore.GetNode(ctx, laptopNodeID); err != nil || gotNode.Layer != domain.LayerMacro || gotNode.Kind != domain.KindContract {
		t.Fatalf("pc laptop node = %+v, err=%v", gotNode, err)
	}
	pcRepos := reposBySlugT(t, pcStore, ctx)
	if got := pcRepos[slugSkills].RootPath; got != pcSkillsDir {
		t.Fatalf("pc skills-agents root_path = %q, want %q", got, pcSkillsDir)
	}
	pcSkillRepo, err := pcStore.GetRepo(ctx, slugSkills)
	if err != nil || pcSkillRepo.RootPath != pcSkillsDir {
		t.Fatalf("pc GetRepo skills-agents = %+v, err=%v", pcSkillRepo, err)
	}

	// Convergence and idempotency in both directions.
	pcReimport, err := portable.Import(ctx, pcStore.DB(), snapLaptop, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("pc re-import: %v", err)
	}
	if pcReimport.Nodes.Inserted != 0 || pcReimport.Nodes.Updated != 0 || pcReimport.Edges.Inserted != 0 || pcReimport.Edges.Updated != 0 {
		t.Fatalf("pc re-import not idempotent: %+v", pcReimport)
	}
	laptopReimport, err := portable.Import(ctx, laptopStore.DB(), snapPC, portable.ImportOptions{OnConflict: portable.ConflictNewest})
	if err != nil {
		t.Fatalf("laptop re-import: %v", err)
	}
	if laptopReimport.Nodes.Inserted != 0 || laptopReimport.Nodes.Updated != 0 || laptopReimport.Edges.Inserted != 0 || laptopReimport.Edges.Updated != 0 {
		t.Fatalf("laptop re-import not idempotent: %+v", laptopReimport)
	}

	// Local L1 repo:<slug> nodes stay per-machine (PC only linked skills-agents; laptop linked both).
	if n, err := pcStore.GetNode(ctx, "repo:"+slugSkills); err != nil || n.Layer != domain.LayerHard || n.Kind != domain.KindRepo {
		t.Fatalf("pc L1 skills-agents node = %+v, err=%v", n, err)
	}
	if _, err := pcStore.GetNode(ctx, "repo:sanahujadev/agentes-n8n"); !errors.Is(err, store.ErrNodeNotFound) {
		t.Fatalf("pc unexpectedly has local L1 n8n node: err=%v", err)
	}
	for _, slug := range []string{slugSkills, "sanahujadev/agentes-n8n"} {
		if n, err := laptopStore.GetNode(ctx, "repo:"+slug); err != nil || n.Layer != domain.LayerHard || n.Kind != domain.KindRepo {
			t.Fatalf("laptop L1 %s node = %+v, err=%v", slug, n, err)
		}
	}

	// Role projections converge for L3 (architect) and L2-L3 (reviewer/human), with 0 L1/L2 for architect.
	archPC, archPCIDs := recallNodeSetT(t, pcStore, ctx, domain.RoleArchitect, "unification")
	archLaptop, archLaptopIDs := recallNodeSetT(t, laptopStore, ctx, domain.RoleArchitect, "unification")
	if !reflect.DeepEqual(archPCIDs, archLaptopIDs) {
		t.Fatalf("architect IDs differ: pc=%v laptop=%v", archPCIDs, archLaptopIDs)
	}
	if len(archPCIDs) != 2 {
		t.Fatalf("architect results = %v, want 2 L3 nodes", archPCIDs)
	}
	for _, set := range []map[string]domain.Node{archPC, archLaptop} {
		for id, n := range set {
			if n.Layer != domain.LayerMacro {
				t.Fatalf("architect saw non-L3 node %s (layer=%d)", id, n.Layer)
			}
			if strings.HasPrefix(id, "repo:") {
				t.Fatalf("architect saw L1 repo node %s", id)
			}
		}
	}
	wantArch := map[string]bool{
		"engram:sync:pc-l3-a": true,
		laptopNodeID:          true,
	}
	for id := range archPC {
		if !wantArch[id] {
			t.Fatalf("unexpected architect node %s", id)
		}
	}
	for id := range wantArch {
		if _, ok := archPC[id]; !ok {
			t.Fatalf("missing architect node %s", id)
		}
	}

	wantReviewerIDs := []string{
		"engram:sync:n8n-l2",
		"engram:sync:pc-l2-a",
		"engram:sync:pc-l2-b",
		"engram:sync:pc-l3-a",
		laptopNodeID,
	}
	sort.Strings(wantReviewerIDs)
	for _, role := range []domain.Role{domain.RoleReviewer, domain.RoleHuman} {
		pcSet, pcIDs := recallNodeSetT(t, pcStore, ctx, role, "unification")
		laptopSet, laptopIDs := recallNodeSetT(t, laptopStore, ctx, role, "unification")
		if !reflect.DeepEqual(pcIDs, laptopIDs) {
			t.Fatalf("%s IDs differ: pc=%v laptop=%v", role, pcIDs, laptopIDs)
		}
		if !reflect.DeepEqual(pcIDs, wantReviewerIDs) {
			t.Fatalf("%s IDs = %v, want %v", role, pcIDs, wantReviewerIDs)
		}
		for _, set := range []map[string]domain.Node{pcSet, laptopSet} {
			for id, n := range set {
				if n.Layer != domain.LayerGranular && n.Layer != domain.LayerMacro {
					t.Fatalf("%s saw unexpected layer %d for %s", role, n.Layer, id)
				}
				if strings.HasPrefix(id, "repo:") {
					t.Fatalf("%s saw local L1 repo node %s", role, id)
				}
			}
		}
	}
}
