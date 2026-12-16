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
