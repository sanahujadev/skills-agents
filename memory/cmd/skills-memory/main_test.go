package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/ingest"
	"github.com/sanahujadev/skills-agents/memory/internal/portable"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/setupmcp"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

func gitRun(t *testing.T, dir string, args ...string) string {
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
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "config", "user.name", "test")
	gitRun(t, dir, "config", "user.email", "test@example.invalid")
	gitRun(t, dir, "config", "commit.gpgsign", "false")
	return dir
}

func writeFile(t *testing.T, dir, rel, content string) {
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
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", msg)
	return gitRun(t, dir, "rev-parse", "HEAD")
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "skills-memory")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/skills-memory")
	cmd.Dir = moduleRoot(t)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func runCLI(t *testing.T, bin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run %v: %v", args, err)
		}
	}
	return out.String(), errb.String(), code
}

func mustCode(t *testing.T, want int, stdout, stderr string, code int, args ...string) {
	t.Helper()
	if code != want {
		t.Fatalf("args %v: exit=%d want=%d\nstdout=%s\nstderr=%s", args, code, want, stdout, stderr)
	}
}

func TestCLIEndToEnd(t *testing.T) {
	bin := buildBinary(t)
	repoDir := newGitRepo(t)
	writeFile(t, repoDir, "a.txt", "hola\n")
	writeFile(t, repoDir, "docs/sprints/001/adr-001-demo.md", "# Demo\n\n| **Estado** | `implementado` |\n")
	head := commitAll(t, repoDir, "init")
	db := filepath.Join(t.TempDir(), "memory.db")

	// repo add (human) + derive/override slug
	stdout, stderr, code := runCLI(t, bin, "repo", "add", repoDir, "--slug", "acme/site", "--role", "human", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "repo add")

	// ingest without --role, --json after the subcommand (A3)
	stdout, stderr, code = runCLI(t, bin, "ingest", "--all", "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "ingest")
	var ingested []ingest.Result
	if err := json.Unmarshal([]byte(stdout), &ingested); err != nil || len(ingested) != 1 || ingested[0].CommitsProcessed != 1 {
		t.Fatalf("ingest json = %s (%v)", stdout, err)
	}

	// reviewer invariant with applies_to the ingested file
	stdout, stderr, code = runCLI(t, bin, "remember", "--role", "reviewer", "--kind", "invariant",
		"--title", "Nunca romper X", "--body", "idempotente", "--source", "session:1",
		"--repo", "acme/site", "--applies-to", "file:acme/site:a.txt", "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "remember invariant")
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(stdout), &created); err != nil || created.ID == "" {
		t.Fatalf("remember json = %s (%v)", stdout, err)
	}
	invID := created.ID

	// second reviewer invariant + contradicts link
	stdout, stderr, code = runCLI(t, bin, "remember", "--role", "reviewer", "--kind", "invariant",
		"--title", "Otra invariante", "--body", "idempotente", "--source", "session:2", "--repo", "acme/site", "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "remember invariant 2")
	var created2 struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(stdout), &created2)
	stdout, stderr, code = runCLI(t, bin, "link", "--role", "reviewer", "--from", invID, "--to", created2.ID,
		"--relation", "contradicts", "--source", "test", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "link contradicts")

	// architect contract + roadmap_item
	stdout, stderr, code = runCLI(t, bin, "remember", "--role", "architect", "--kind", "contract",
		"--title", "Cross repo", "--body", "idempotente contrato", "--source", "session:3", "--repo", "acme/site", "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "remember contract")
	stdout, stderr, code = runCLI(t, bin, "remember", "--role", "architect", "--kind", "roadmap_item",
		"--title", "Roadmap item", "--body", "", "--source", "session:4", "--repo", "acme/site", "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "remember roadmap")

	// recall: reviewer sees L1-L3, architect only L3; both flag positions (A3)
	stdout, stderr, code = runCLI(t, bin, "recall", "idempotente", "--role", "reviewer", "--json", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "recall reviewer")
	var revNodes []domain.Node
	if err := json.Unmarshal([]byte(stdout), &revNodes); err != nil || len(revNodes) < 3 {
		t.Fatalf("recall reviewer json = %s (%v)", stdout, err)
	}
	stdout, stderr, code = runCLI(t, bin, "--json", "recall", "idempotente", "--role", "architect", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "recall architect (global before subcommand)")
	var archNodes []domain.Node
	if err := json.Unmarshal([]byte(stdout), &archNodes); err != nil {
		t.Fatalf("recall architect json = %s (%v)", stdout, err)
	}
	for _, n := range archNodes {
		if n.Layer != domain.LayerMacro {
			t.Fatalf("architect recall leaked %s", n.ID)
		}
	}

	// impact reviewer vs architect (no L1/L2 leak in architect JSON, M2)
	stdout, stderr, code = runCLI(t, bin, "impact", "file:acme/site:a.txt", "--role", "reviewer", "--json", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "impact reviewer")
	var reviewerImpact query.ImpactResult
	if err := json.Unmarshal([]byte(stdout), &reviewerImpact); err != nil || reviewerImpact.Target == nil || len(reviewerImpact.Layer2.Invariants) < 1 {
		t.Fatalf("impact reviewer = %s (%v)", stdout, err)
	}
	stdout, stderr, code = runCLI(t, bin, "impact", "file:acme/site:a.txt", "--role", "architect", "--json", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "impact architect")
	for _, bad := range []string{`"kind":"file"`, `"kind":"commit"`, `"kind":"adr"`, `"kind":"pdr"`, `"kind":"invariant"`, `"kind":"gotcha"`} {
		if strings.Contains(stdout, bad) {
			t.Fatalf("architect impact leaked %s:\n%s", bad, stdout)
		}
	}
	// I1: architect text-mode impact must not panic on the nil Layer1/Layer2 views.
	stdout, stderr, code = runCLI(t, bin, "impact", "file:acme/site:a.txt", "--role", "architect", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "architect impact text")
	if !strings.Contains(stdout, "layer1=0") || !strings.Contains(stdout, "layer2=0") {
		t.Fatalf("architect text impact = %q", stdout)
	}

	// context-pack: reviewer invariants block, architect L3 only
	stdout, stderr, code = runCLI(t, bin, "context-pack", "file:acme/site:a.txt", "--role", "reviewer", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "context-pack reviewer")
	if !strings.Contains(stdout, "Invariantes de Capa 2") {
		t.Fatalf("reviewer context-pack missing invariants:\n%s", stdout)
	}
	stdout, stderr, code = runCLI(t, bin, "context-pack", "file:acme/site:a.txt", "--role", "architect", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "context-pack architect")
	if strings.Contains(stdout, "Invariantes") {
		t.Fatalf("architect context-pack leaked invariants:\n%s", stdout)
	}

	// roadmap
	stdout, stderr, code = runCLI(t, bin, "roadmap", "--role", "architect", "--json", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "roadmap")
	var roadmap []domain.Node
	if err := json.Unmarshal([]byte(stdout), &roadmap); err != nil || len(roadmap) != 1 {
		t.Fatalf("roadmap = %s (%v)", stdout, err)
	}

	// status transitions: reviewer needs_review -> active
	stdout, stderr, code = runCLI(t, bin, "status", "--role", "reviewer", "--id", invID, "--set", "needs_review", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "status -> needs_review")
	stdout, stderr, code = runCLI(t, bin, "status", "--role", "reviewer", "--id", invID, "--set", "active",
		"--verified-commit", head, "--db", db)
	mustCode(t, 0, stdout, stderr, code, "status -> active")

	// --role enforcement (C5) and permission matrix (C6/M6)
	for _, args := range [][]string{
		{"recall", "x", "--db", db},
		{"recall", "x", "--role", "engineer", "--db", db},
		{"repo", "add", repoDir, "--role", "reviewer", "--db", db},
		{"remember", "--role", "reviewer", "--kind", "contract", "--title", "t", "--source", "s", "--db", db},
		{"remember", "--role", "architect", "--kind", "invariant", "--title", "t", "--source", "s", "--db", db},
		{"status", "--role", "human", "--id", "file:acme/site:a.txt", "--set", "needs_review", "--db", db},
	} {
		stdout, stderr, code = runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
	}

	// A2: supersedes across layers must fail closed
	stdout, stderr, code = runCLI(t, bin, "link", "--role", "reviewer", "--from", invID, "--to", "contract:c",
		"--relation", "supersedes", "--source", "test", "--db", db)
	if code == 0 {
		t.Fatalf("cross-layer supersedes should fail: %s", stdout)
	}

	// repo remove non-destructive: soft facts survive and remain recallable
	stdout, stderr, code = runCLI(t, bin, "repo", "remove", "acme/site", "--role", "human", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "repo remove")
	stdout, stderr, code = runCLI(t, bin, "recall", "idempotente", "--role", "reviewer", "--json", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "recall after remove")
	var after []domain.Node
	if err := json.Unmarshal([]byte(stdout), &after); err != nil || len(after) == 0 {
		t.Fatalf("soft facts lost after remove: %s (%v)", stdout, err)
	}
}

// --- MCP E2E session helpers ------------------------------------------------

type mcpSession struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	dec    *json.Decoder
	stderr bytes.Buffer
}

func startMCP(t *testing.T, bin, role, db string) *mcpSession {
	t.Helper()
	cmd := exec.Command(bin, "mcp", "--role", role, "--db", db)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	s := &mcpSession{cmd: cmd, stdin: stdin, dec: json.NewDecoder(stdout)}
	cmd.Stderr = &s.stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start mcp: %v", err)
	}
	return s
}

func (s *mcpSession) request(t *testing.T, id int, method string, params any) map[string]any {
	t.Helper()
	req := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		req["params"] = params
	}
	b, _ := json.Marshal(req)
	if _, err := s.stdin.Write(append(b, '\n')); err != nil {
		t.Fatalf("write %s: %v", method, err)
	}
	var resp map[string]any
	if err := s.dec.Decode(&resp); err != nil {
		t.Fatalf("decode %s: %v (stderr=%s)", method, err, s.stderr.String())
	}
	return resp
}

func (s *mcpSession) notify(t *testing.T, method string) {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method})
	if _, err := s.stdin.Write(append(b, '\n')); err != nil {
		t.Fatalf("notify %s: %v", method, err)
	}
}

func (s *mcpSession) close(t *testing.T) {
	t.Helper()
	_ = s.stdin.Close()
	if err := s.cmd.Wait(); err != nil {
		t.Fatalf("mcp wait: %v (stderr=%s)", err, s.stderr.String())
	}
}

func rpcResult(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	r, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected result, got %+v", resp)
	}
	return r
}

func rpcToolText(t *testing.T, resp map[string]any) string {
	t.Helper()
	content, ok := rpcResult(t, resp)["content"].([]any)
	if !ok || len(content) == 0 {
		t.Fatalf("tool content missing: %+v", resp)
	}
	text, _ := content[0].(map[string]any)["text"].(string)
	return text
}

func rpcToolError(t *testing.T, resp map[string]any) bool {
	t.Helper()
	b, _ := rpcResult(t, resp)["isError"].(bool)
	return b
}

// GIVEN the compiled binary and a registered temp repo
// WHEN two real MCP sessions run (reviewer then architect)
// THEN tools are role-filtered, ingestion/curation work, and architect output omits L1/L2 (I1/I2/M3)
// WHY the transport must be exercised end-to-end over real pipes
func TestMCPEndToEnd(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "memory.db")
	repoDir := newGitRepo(t)
	writeFile(t, repoDir, "remote/poller.sh", "#!/bin/sh\n")
	writeFile(t, repoDir, "docs/sprints/001/adr-001-demo.md", "# Demo\n\n| **Estado** | `implementado` |\n")
	commitAll(t, repoDir, "init")
	stdout, stderr, code := runCLI(t, bin, "repo", "add", repoDir, "--slug", "acme/site", "--role", "human", "--db", db)
	mustCode(t, 0, stdout, stderr, code, "mcp repo add")

	// C5: no role / engineer exits 2 before reading stdin and writes no stdout.
	for _, args := range [][]string{
		{"mcp", "--db", db},
		{"mcp", "--role", "engineer", "--db", db},
	} {
		stdout, stderr, code = runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
		if strings.TrimSpace(stdout) != "" {
			t.Fatalf("mcp %v wrote stdout: %q", args, stdout)
		}
	}

	// Reviewer session.
	rs := startMCP(t, bin, "reviewer", db)
	if v := rpcResult(t, rs.request(t, 1, "initialize", map[string]any{"protocolVersion": "2024-11-05"}))["protocolVersion"]; v != "2024-11-05" {
		t.Fatalf("reviewer protocol = %v", v)
	}
	rs.notify(t, "notifications/initialized")
	tools := rpcResult(t, rs.request(t, 2, "tools/list", nil))["tools"].([]any)
	if len(tools) != 9 {
		t.Fatalf("reviewer tools = %d, want 9", len(tools))
	}
	if rpcToolError(t, rs.request(t, 3, "tools/call", map[string]any{"name": "memory_ingest", "arguments": map[string]any{"repo": "acme/site"}})) {
		t.Fatal("reviewer memory_ingest failed")
	}
	remember := rs.request(t, 4, "tools/call", map[string]any{"name": "memory_remember", "arguments": map[string]any{
		"kind": "invariant", "title": "Invariant X", "source": "adr:1", "repo": "acme/site",
		"applies_to": []string{"file:acme/site:remote/poller.sh"},
	}})
	if rpcToolError(t, remember) {
		t.Fatalf("reviewer memory_remember failed: %s", rpcToolText(t, remember))
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(rpcToolText(t, remember)), &created)
	pack := rs.request(t, 5, "tools/call", map[string]any{"name": "memory_context_pack", "arguments": map[string]any{"target": "remote/poller.sh", "repo": "acme/site"}})
	if !strings.Contains(rpcToolText(t, pack), created.ID) {
		t.Fatalf("reviewer context-pack missing invariant %s: %s", created.ID, rpcToolText(t, pack))
	}
	repos := rs.request(t, 6, "tools/call", map[string]any{"name": "memory_repos", "arguments": map[string]any{}})
	if strings.Contains(rpcToolText(t, repos), "root_path") {
		t.Fatal("reviewer memory_repos leaked root_path")
	}
	rs.close(t)

	// Architect session (same DB).
	as := startMCP(t, bin, "architect", db)
	as.request(t, 1, "initialize", nil)
	as.notify(t, "notifications/initialized")
	tools = rpcResult(t, as.request(t, 2, "tools/list", nil))["tools"].([]any)
	if len(tools) != 8 {
		t.Fatalf("architect tools = %d, want 8", len(tools))
	}
	remember = as.request(t, 3, "tools/call", map[string]any{"name": "memory_remember", "arguments": map[string]any{
		"kind": "contract", "title": "Remote contract", "source": "adr:10", "repo": "acme/site",
	}})
	if rpcToolError(t, remember) {
		t.Fatalf("architect memory_remember failed: %s", rpcToolText(t, remember))
	}
	impact := as.request(t, 4, "tools/call", map[string]any{"name": "memory_impact", "arguments": map[string]any{"target": "remote/poller.sh", "repo": "acme/site"}})
	impactText := rpcToolText(t, impact)
	if strings.Contains(impactText, `"layer1"`) || strings.Contains(impactText, `"layer2"`) {
		t.Fatalf("architect impact leaked layer1/layer2: %s", impactText)
	}
	repos = as.request(t, 5, "tools/call", map[string]any{"name": "memory_repos", "arguments": map[string]any{}})
	if strings.Contains(rpcToolText(t, repos), "root_path") {
		t.Fatal("architect memory_repos leaked root_path")
	}
	as.close(t)
}

// seedPortableDB creates a real SQLite memory DB with one repo, an L2 invariant
// applying to an L1 file, and an L3 contract, so export/import have the full
// layer 1/2/3 + referential-closure shape.
func seedPortableDB(t *testing.T, db string) {
	t.Helper()
	st, err := store.Open(db)
	if err != nil {
		t.Fatalf("store.Open(%s): %v", db, err)
	}
	defer func() { _ = st.Close() }()
	ctx := context.Background()
	slug := "acme/site"
	if err := st.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: "/tmp/acme-site"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	if err := st.UpsertNode(ctx, domain.Node{ID: "file:acme/site:a.txt", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: &slug, Title: "a.txt", Source: "repo:acme/site", Status: domain.StatusActive}); err != nil {
		t.Fatalf("UpsertNode file: %v", err)
	}
	if err := st.UpsertNode(ctx, domain.Node{ID: "inv:1", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: &slug, Title: "Cache invariant", Body: "body", Source: "adr:1", Status: domain.StatusActive}); err != nil {
		t.Fatalf("UpsertNode invariant: %v", err)
	}
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: "inv:1", ToID: "file:acme/site:a.txt", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "adr:1"}); err != nil {
		t.Fatalf("UpsertEdge: %v", err)
	}
	if err := st.UpsertNode(ctx, domain.Node{ID: "contract:1", Layer: domain.LayerMacro, Kind: domain.KindContract, Title: "Contract", Body: "body", Source: "adr:2", Status: domain.StatusActive}); err != nil {
		t.Fatalf("UpsertNode contract: %v", err)
	}
}

func TestCLIExportRoleAndLayerGuards(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "guarded.db")

	// GIVEN an export request with a forbidden role or invalid layer set
	// WHEN the CLI validates it
	// THEN it exits 2, writes no stdout, and never creates the DB
	// WHY role/layer rejection must happen before any store side effect (I2)
	cases := [][]string{
		{"export", "--db", db},
		{"export", "--role", "architect", "--db", db},
		{"export", "--role", "engineer", "--db", db},
		{"export", "--role", "unknown", "--db", db},
		{"export", "--role", "human", "--layers", "1", "--db", db},
		{"export", "--role", "human", "--layers", "", "--db", db},
		{"export", "--role", "human", "--layers", "2,4", "--db", db},
		{"export", "--role", "human", "--layers", "nope", "--db", db},
		{"export", "--role", "human", "stray", "--db", db},
	}
	for _, args := range cases {
		stdout, stderr, code := runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
		if strings.TrimSpace(stdout) != "" {
			t.Fatalf("args %v wrote stdout: %q", args, stdout)
		}
		if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("args %v created DB %s (stat err=%v)", args, db, err)
		}
	}
}

func TestCLIExportMissingDatabase(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "absent.db")

	// GIVEN export over a DB path that does not exist
	// WHEN running a valid export
	// THEN it exits 1, explains on stderr, keeps stdout empty, and creates no DB
	// WHY export must not create a database as a side effect (M3)
	stdout, stderr, code := runCLI(t, bin, "export", "--role", "human", "--db", db, "--json")
	mustCode(t, 1, stdout, stderr, code, "export missing db")
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "database not found") {
		t.Fatalf("stderr = %q, want database not found", stderr)
	}
	if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("export created DB %s", db)
	}
}

func TestCLIExportSuccessXDGAndJSON(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "memory.db")
	seedPortableDB(t, db)
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)

	// GIVEN a populated DB and XDG_DATA_HOME set
	// WHEN exporting as human with --json and no --out
	// THEN stdout is pure JSON with the default XDG exports path
	// WHY --json must carry only JSON and the default path must follow XDG
	stdout, stderr, code := runCLI(t, bin, "export", "--role", "human", "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "export human json")
	var report portable.ExportReport
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("export stdout is not pure JSON: %v\n%s", err, stdout)
	}
	wantDir := filepath.Join(xdg, "skills-agents-memory", "exports")
	if filepath.Dir(report.Path) != wantDir {
		t.Fatalf("export path %q not under %q", report.Path, wantDir)
	}
	if report.SchemaVersion != portable.SchemaVersion || report.Repos != 1 || report.Nodes != 3 || report.RefOnlyNodes != 1 || report.Edges != 1 {
		t.Fatalf("report = %+v", report)
	}
	if _, err := os.Stat(report.Path); err != nil {
		t.Fatalf("export file missing: %v", err)
	}

	// GIVEN --layers 2 and an explicit --out file
	// WHEN exporting as reviewer with --json
	// THEN filters.layers stays [2] and the closure still includes the L1 file
	// WHY filters must describe the request, not the referential closure (M3 portable)
	outFile := filepath.Join(t.TempDir(), "layers2.json")
	stdout, stderr, code = runCLI(t, bin, "export", "--role", "reviewer", "--layers", "2", "--out", outFile, "--db", db, "--json")
	mustCode(t, 0, stdout, stderr, code, "export layers 2")
	var layersReport portable.ExportReport
	if err := json.Unmarshal([]byte(stdout), &layersReport); err != nil {
		t.Fatalf("layers export json: %v\n%s", err, stdout)
	}
	if len(layersReport.Filters.Layers) != 1 || layersReport.Filters.Layers[0] != 2 {
		t.Fatalf("filters.layers = %v, want [2]", layersReport.Filters.Layers)
	}
	if layersReport.Nodes != 2 || layersReport.RefOnlyNodes != 1 {
		t.Fatalf("layers export report = %+v", layersReport)
	}
	if layersReport.Path != outFile {
		t.Fatalf("explicit --out = %q, want %q", layersReport.Path, outFile)
	}

	// GIVEN a text-mode export
	// WHEN exporting as reviewer without --json
	// THEN stdout is a readable summary (not JSON) and the file exists
	// WHY default output stays human-readable while --json is opt-in
	textOut := filepath.Join(t.TempDir(), "text.json")
	stdout, stderr, code = runCLI(t, bin, "export", "--role", "reviewer", "--out", textOut, "--db", db)
	mustCode(t, 0, stdout, stderr, code, "export text")
	if !strings.Contains(stdout, "exported") || strings.Contains(stdout, "{") {
		t.Fatalf("text export stdout = %q", stdout)
	}
	if _, err := os.Stat(textOut); err != nil {
		t.Fatalf("text export file missing: %v", err)
	}
}

func TestCLIImportEndToEnd(t *testing.T) {
	bin := buildBinary(t)
	srcDB := filepath.Join(t.TempDir(), "src.db")
	seedPortableDB(t, srcDB)
	snapPath := filepath.Join(t.TempDir(), "snap.json")
	stdout, stderr, code := runCLI(t, bin, "export", "--role", "human", "--db", srcDB, "--out", snapPath, "--json")
	mustCode(t, 0, stdout, stderr, code, "export source snapshot")

	// GIVEN a valid snapshot and a fresh destination DB
	// WHEN importing with --dry-run and --json (flags in any position)
	// THEN counters are reported but no repo/node/edge is persisted
	// WHY --dry-run must simulate the merge without mutating or leaving partial data
	dstDB := filepath.Join(t.TempDir(), "dst.db")
	stdout, stderr, code = runCLI(t, bin, "--json", "--db", dstDB, "--role", "human", "import", "--dry-run", snapPath)
	mustCode(t, 0, stdout, stderr, code, "import dry-run json")
	var dry portable.ImportReport
	if err := json.Unmarshal([]byte(stdout), &dry); err != nil {
		t.Fatalf("dry-run stdout is not pure JSON: %v\n%s", err, stdout)
	}
	if !dry.DryRun || dry.Repos.Inserted != 1 || dry.Nodes.Inserted != 3 || dry.Edges.Inserted != 1 {
		t.Fatalf("dry-run report = %+v", dry)
	}
	st, err := store.Open(dstDB)
	if err != nil {
		t.Fatalf("reopen dst after dry-run: %v", err)
	}
	repos, err := st.ListRepos(context.Background())
	if err != nil {
		t.Fatalf("ListRepos: %v", err)
	}
	if len(repos) != 0 {
		t.Fatalf("dry-run persisted %d repos", len(repos))
	}
	_ = st.Close()

	// WHEN importing for real with --json
	// THEN repos/nodes/edges are inserted and the unlinked repo is reported
	// WHY import must persist the snapshot and surface repos needing local binding (M4)
	stdout, stderr, code = runCLI(t, bin, "import", "--role", "human", "--db", dstDB, "--json", snapPath)
	mustCode(t, 0, stdout, stderr, code, "import json")
	var rep portable.ImportReport
	if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
		t.Fatalf("import stdout is not pure JSON: %v\n%s", err, stdout)
	}
	if rep.DryRun || rep.Repos.Inserted != 1 || rep.Nodes.Inserted != 3 || rep.Edges.Inserted != 1 {
		t.Fatalf("import report = %+v", rep)
	}
	if len(rep.UnlinkedRepos) != 1 || rep.UnlinkedRepos[0] != "acme/site" {
		t.Fatalf("unlinked_repos = %v", rep.UnlinkedRepos)
	}

	// WHEN importing the same snapshot again via --in with overwrite
	// THEN the second run is idempotent (inserted=0, updated=0)
	// WHY re-import must not duplicate rows or churn counters
	stdout, stderr, code = runCLI(t, bin, "--json", "--db", dstDB, "--role", "human", "import", "--on-conflict", "overwrite", "--in", snapPath)
	mustCode(t, 0, stdout, stderr, code, "import idempotent --in")
	var rep2 portable.ImportReport
	if err := json.Unmarshal([]byte(stdout), &rep2); err != nil {
		t.Fatalf("second import json: %v\n%s", err, stdout)
	}
	if rep2.Repos.Inserted != 0 || rep2.Nodes.Inserted != 0 || rep2.Nodes.Updated != 0 || rep2.Edges.Inserted != 0 || rep2.Edges.Updated != 0 {
		t.Fatalf("second import not idempotent: %+v", rep2)
	}

	// GIVEN a fresh DB and a text-mode import of a snapshot with a new repo
	// WHEN importing without --json
	// THEN the readable summary prints the repo-add/ingest binding guide
	// WHY operators need actionable guidance for unlinked repos (M4)
	dst2 := filepath.Join(t.TempDir(), "dst2.db")
	stdout, stderr, code = runCLI(t, bin, "import", "--role", "human", "--db", dst2, "--in", snapPath)
	mustCode(t, 0, stdout, stderr, code, "import text guide")
	if !strings.Contains(stdout, "Unlinked repos") || !strings.Contains(stdout, "repo add") {
		t.Fatalf("text import missing binding guide:\n%s", stdout)
	}
}

func TestCLIImportGuardsAndHelp(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "guarded.db")
	missingSnap := filepath.Join(t.TempDir(), "does-not-exist.json")

	// GIVEN an import request with a forbidden role
	// WHEN validating before reading the file or opening the DB
	// THEN it exits 2 and never creates the DB
	// WHY role rejection must win over file-not-found and DB side effects (I2)
	for _, args := range [][]string{
		{"import", "--db", db, missingSnap},
		{"import", "--role", "reviewer", "--db", db, missingSnap},
		{"import", "--role", "architect", "--db", db, missingSnap},
		{"import", "--role", "engineer", "--db", db, missingSnap},
	} {
		stdout, stderr, code := runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
		if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("args %v created DB %s", args, db)
		}
	}

	// GIVEN malformed source/flag combinations
	// WHEN validating usage before any DB I/O
	// THEN each exits 2 without creating the DB
	// WHY --in/positional exclusivity and policy validation are usage errors
	for _, args := range [][]string{
		{"import", "--role", "human", "--db", db},
		{"import", "--role", "human", "--db", db, "--in", missingSnap, "extra.json"},
		{"import", "--role", "human", "--db", db, "a.json", "b.json"},
		{"import", "--role", "human", "--db", db, "--on-conflict", "bogus", "--in", missingSnap},
		{"import", "--role", "human", "--db", db, "--in", ""},
	} {
		stdout, stderr, code := runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
		if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("args %v created DB %s", args, db)
		}
	}

	// GIVEN a snapshot file with an unknown field
	// WHEN importing it
	// THEN it exits 1 (operational/validation), not 2
	// WHY corrupt snapshots are data errors, distinct from usage errors
	badSnap := filepath.Join(t.TempDir(), "bad.json")
	writeFile(t, filepath.Dir(badSnap), filepath.Base(badSnap), `{"schema_version": 1, "unexpected": true}`)
	stdout, stderr, code := runCLI(t, bin, "import", "--role", "human", "--db", db, badSnap)
	mustCode(t, 1, stdout, stderr, code, "import corrupt snapshot")

	// GIVEN the CLI help
	// WHEN printing usage
	// THEN export and import are documented
	// WHY operators must discover the portability subcommands
	stdout, stderr, code = runCLI(t, bin, "--help")
	mustCode(t, 0, stdout, stderr, code, "--help")
	if !strings.Contains(stdout, "export") || !strings.Contains(stdout, "import") {
		t.Fatalf("usage missing export/import:\n%s", stdout)
	}
}

func TestCLIUIGuards(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "guarded.db")

	// GIVEN a ui request with a forbidden role or invalid flags (and a missing DB)
	// WHEN the CLI validates it
	// THEN it exits 2, writes no stdout, and never creates the DB
	// WHY role/flag rejection must happen before os.Stat/store.Open (I1)
	for _, args := range [][]string{
		{"ui", "--db", db},
		{"ui", "--role", "architect", "--db", db},
		{"ui", "--role", "reviewer", "--db", db},
		{"ui", "--role", "engineer", "--db", db},
		{"ui", "--role", "unknown", "--db", db},
		{"ui", "--role", "human", "--port", "-1", "--db", db},
		{"ui", "--role", "human", "--port", "70000", "--db", db},
		{"ui", "--role", "human", "--port", "abc", "--db", db},
		{"ui", "--role", "human", "extra", "--db", db},
		{"ui", "--role", "human", "--json", "--db", db},
	} {
		stdout, stderr, code := runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
		if strings.TrimSpace(stdout) != "" {
			t.Fatalf("args %v wrote stdout: %q", args, stdout)
		}
		if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("args %v created DB %s", args, db)
		}
	}

	// GIVEN a valid ui invocation whose DB does not exist
	// WHEN running ui
	// THEN it exits 1, explains on stderr, and never creates the DB
	// WHY ui must not create a database as a side effect (M4)
	stdout, stderr, code := runCLI(t, bin, "ui", "--role", "human", "--port", "0", "--db", db)
	mustCode(t, 1, stdout, stderr, code, "ui missing db")
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "database not found") {
		t.Fatalf("stderr = %q, want database not found", stderr)
	}
	if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ui created DB %s", db)
	}

	// GIVEN the CLI help
	// WHEN printing usage
	// THEN ui and --port are documented
	// WHY operators must discover the dashboard subcommand
	stdout, stderr, code = runCLI(t, bin, "--help")
	mustCode(t, 0, stdout, stderr, code, "--help")
	if !strings.Contains(stdout, "ui") || !strings.Contains(stdout, "--port") {
		t.Fatalf("usage missing ui/--port:\n%s", stdout)
	}
}

func TestCLIUIEndToEnd(t *testing.T) {
	// GIVEN a populated DB and runWithContext driving `ui --port 0`
	db := filepath.Join(t.TempDir(), "memory.db")
	seedPortableDB(t, db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	var stderrBuf bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- runWithContext(ctx, []string{"--role", "human", "--db", db, "ui", "--port", "0"}, strings.NewReader(""), pw, &stderrBuf)
	}()

	// WHEN reading the announced loopback URL and probing the dashboard
	// THEN / and /api/summary are 200, POST /api/nodes is 405
	// WHY --port 0 must announce the real port and serve a read-only surface
	urlCh := make(chan string, 1)
	go func() {
		line, err := bufio.NewReader(pr).ReadString('\n')
		if err != nil {
			urlCh <- ""
			return
		}
		urlCh <- strings.TrimSpace(line)
	}()
	var baseURL string
	select {
	case baseURL = <-urlCh:
	case <-time.After(5 * time.Second):
		t.Fatal("ui did not announce a URL")
	}
	if !strings.HasPrefix(baseURL, "http://127.0.0.1:") || strings.HasSuffix(baseURL, ":0") {
		t.Fatalf("announced URL = %q", baseURL)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/", http.StatusOK},
		{"GET", "/api/summary", http.StatusOK},
		{"POST", "/api/nodes", http.StatusMethodNotAllowed},
	} {
		req, err := http.NewRequest(tc.method, baseURL+tc.path, nil)
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		_ = res.Body.Close()
		if res.StatusCode != tc.want {
			t.Fatalf("%s %s = %d, want %d", tc.method, tc.path, res.StatusCode, tc.want)
		}
	}

	// WHEN the context is cancelled (the CLI's signal path)
	// THEN runWithContext returns 0 (clean shutdown)
	// WHY SIGINT/SIGTERM must stop the server without an error exit
	cancel()
	select {
	case got := <-done:
		if got != 0 {
			t.Fatalf("ui exit = %d, want 0; stderr=%s", got, stderrBuf.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("ui did not shut down after context cancellation")
	}
}

func countBackups(t *testing.T, cfg string) int {
	t.Helper()
	matches, err := filepath.Glob(cfg + ".bak.*")
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}
	return len(matches)
}

func TestCLISetupMCPGuards(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	cfg := filepath.Join(dir, "opencode.json")
	original := `{"mcp":{"context7":{"command":["ctx"]}}}`
	writeFile(t, dir, "opencode.json", original)
	db := filepath.Join(dir, "missing.db")

	// GIVEN setup-mcp with a forbidden role, an unknown client or a stray positional
	// WHEN the CLI validates it (with a nonexistent DB)
	// THEN it exits 2, leaves the config untouched and never creates the DB
	// WHY validation must run before reading configs or touching SQLite (C5)
	for _, args := range [][]string{
		{"setup-mcp", "--db", db, "--opencode-config", cfg},
		{"setup-mcp", "--role", "architect", "--db", db, "--opencode-config", cfg},
		{"setup-mcp", "--role", "reviewer", "--db", db, "--opencode-config", cfg},
		{"setup-mcp", "--role", "engineer", "--db", db, "--opencode-config", cfg},
		{"setup-mcp", "--role", "unknown", "--db", db, "--opencode-config", cfg},
		{"setup-mcp", "--role", "human", "--client", "bogus", "--db", db, "--opencode-config", cfg},
		{"setup-mcp", "--role", "human", "stray", "--db", db, "--opencode-config", cfg},
	} {
		stdout, stderr, code := runCLI(t, bin, args...)
		mustCode(t, 2, stdout, stderr, code, args...)
		if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("args %v created DB %s", args, db)
		}
		if got, err := os.ReadFile(cfg); err != nil || string(got) != original {
			t.Fatalf("args %v modified config: %q (%v)", args, got, err)
		}
	}
}

func TestCLISetupMCPEndToEnd(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	oc := filepath.Join(dir, "opencode.json")
	ag := filepath.Join(dir, "mcp_config.json")
	writeFile(t, dir, "opencode.json", `{"mcp":{"context7":{"type":"local","command":["ctx"]},"engram":{"command":["engram"]}}}`)
	writeFile(t, dir, "mcp_config.json", `{"mcpServers":{"engram":{"command":"engram","args":[]}}}`)
	binPath := filepath.Join(dir, "skills-memory")
	dbMissing := filepath.Join(dir, "missing.db")

	// GIVEN both configs and a nonexistent DB
	// WHEN setup-mcp runs with --client all --json
	// THEN both are updated, backups are created, unrelated entries preserved and no DB is created
	// WHY setup-mcp must work on a fresh machine without SQLite
	stdout, stderr, code := runCLI(t, bin, "--role", "human", "--db", dbMissing, "setup-mcp",
		"--client", "all", "--opencode-config", oc, "--antigravity-config", ag, "--bin-path", binPath, "--json")
	mustCode(t, 0, stdout, stderr, code, "setup-mcp all")
	var report setupmcp.Report
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("setup-mcp stdout not pure JSON: %v\n%s", err, stdout)
	}
	if len(report.Results) != 2 {
		t.Fatalf("results = %+v", report.Results)
	}
	for _, res := range report.Results {
		if res.Status != setupmcp.StatusUpdated || res.BackupPath == "" {
			t.Fatalf("result = %+v", res)
		}
	}
	if _, err := os.Stat(dbMissing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("setup-mcp created DB %s", dbMissing)
	}
	if countBackups(t, oc) != 1 || countBackups(t, ag) != 1 {
		t.Fatalf("backups oc=%d ag=%d", countBackups(t, oc), countBackups(t, ag))
	}
	if !strings.Contains(readFileAt(t, oc), "context7") {
		t.Fatal("context7 lost in opencode config")
	}
	if !strings.Contains(readFileAt(t, oc), "engram") {
		t.Fatal("engram lost in opencode config")
	}
	if !strings.Contains(readFileAt(t, ag), "engram") {
		t.Fatal("engram lost in antigravity config")
	}

	// WHEN running the same merge again
	// THEN it is unchanged and adds no backups
	// WHY semantic idempotency must avoid churn
	stdout, stderr, code = runCLI(t, bin, "setup-mcp", "--role", "human", "--client", "all",
		"--opencode-config", oc, "--antigravity-config", ag, "--bin-path", binPath, "--json")
	mustCode(t, 0, stdout, stderr, code, "setup-mcp again")
	var again setupmcp.Report
	if err := json.Unmarshal([]byte(stdout), &again); err != nil {
		t.Fatalf("second stdout: %v\n%s", err, stdout)
	}
	for _, res := range again.Results {
		if res.Status != setupmcp.StatusUnchanged {
			t.Fatalf("second result = %+v", res)
		}
	}
	if countBackups(t, oc) != 1 || countBackups(t, ag) != 1 {
		t.Fatalf("second run added backups: oc=%d ag=%d", countBackups(t, oc), countBackups(t, ag))
	}

	// GIVEN a config needing changes and --dry-run
	// WHEN setup-mcp runs
	// THEN it reports would_update without writing or creating backups
	// WHY dry-run must be a pure preview
	ocDry := filepath.Join(dir, "dry.json")
	writeFile(t, dir, "dry.json", `{"mcp":{"context7":{"command":["ctx"]}}}`)
	before := readFileAt(t, ocDry)
	stdout, stderr, code = runCLI(t, bin, "setup-mcp", "--role", "human", "--client", "opencode",
		"--opencode-config", ocDry, "--bin-path", binPath, "--dry-run", "--json")
	mustCode(t, 0, stdout, stderr, code, "setup-mcp dry-run")
	var dry setupmcp.Report
	if err := json.Unmarshal([]byte(stdout), &dry); err != nil {
		t.Fatalf("dry-run stdout: %v\n%s", err, stdout)
	}
	if !dry.DryRun || dry.Results[0].Status != setupmcp.StatusWouldUpdate {
		t.Fatalf("dry-run result = %+v", dry.Results)
	}
	if readFileAt(t, ocDry) != before || countBackups(t, ocDry) != 0 {
		t.Fatal("dry-run modified the config")
	}

	// GIVEN a missing config
	// WHEN setup-mcp runs
	// THEN it is skipped_missing with a rendered snippet and creates no file
	// WHY we never create tool configs implicitly
	missing := filepath.Join(dir, "nope.json")
	stdout, stderr, code = runCLI(t, bin, "setup-mcp", "--role", "human", "--client", "opencode",
		"--opencode-config", missing, "--bin-path", binPath, "--json")
	mustCode(t, 0, stdout, stderr, code, "setup-mcp missing")
	var skip setupmcp.Report
	if err := json.Unmarshal([]byte(stdout), &skip); err != nil {
		t.Fatalf("missing stdout: %v\n%s", err, stdout)
	}
	if skip.Results[0].Status != setupmcp.StatusSkippedMissing || !strings.Contains(skip.Results[0].Snippet, binPath) {
		t.Fatalf("missing result = %+v", skip.Results[0])
	}
	if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("setup-mcp created %s", missing)
	}

	// GIVEN a fail-closed config (container null) and --json
	// WHEN setup-mcp runs
	// THEN it exits 1, prints the structured report and a single stderr line, leaving the file intact
	// WHY invalid user configs are never rewritten (fail-closed, M3)
	bad := filepath.Join(dir, "bad.json")
	badContent := `{"mcp": null}`
	writeFile(t, dir, "bad.json", badContent)
	stdout, stderr, code = runCLI(t, bin, "setup-mcp", "--role", "human", "--client", "opencode",
		"--opencode-config", bad, "--bin-path", binPath, "--json")
	mustCode(t, 1, stdout, stderr, code, "setup-mcp container null")
	var badReport setupmcp.Report
	if err := json.Unmarshal([]byte(stdout), &badReport); err != nil {
		t.Fatalf("fail-closed stdout is not JSON: %v\n%s", err, stdout)
	}
	if badReport.Results[0].Status != setupmcp.StatusErrorInvalidContainer {
		t.Fatalf("fail-closed result = %+v", badReport.Results[0])
	}
	if readFileAt(t, bad) != badContent || countBackups(t, bad) != 0 {
		t.Fatal("fail-closed modified the config")
	}
	if got := strings.Count(stderr, "setup-mcp:"); got != 1 {
		t.Fatalf("stderr must have one setup-mcp line, got %d: %q", got, stderr)
	}

	// GIVEN a root null config
	// WHEN setup-mcp runs
	// THEN it exits 1 with error_invalid_json (M1)
	// WHY a null root would otherwise leave a nil map and panic
	rootNull := filepath.Join(dir, "root-null.json")
	writeFile(t, dir, "root-null.json", "null")
	stdout, stderr, code = runCLI(t, bin, "setup-mcp", "--role", "human", "--client", "opencode",
		"--opencode-config", rootNull, "--bin-path", binPath, "--json")
	mustCode(t, 1, stdout, stderr, code, "setup-mcp root null")
	var nullReport setupmcp.Report
	if err := json.Unmarshal([]byte(stdout), &nullReport); err != nil {
		t.Fatalf("root null stdout: %v\n%s", err, stdout)
	}
	if nullReport.Results[0].Status != setupmcp.StatusErrorInvalidJSON {
		t.Fatalf("root null result = %+v", nullReport.Results[0])
	}
}

func readFileAt(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	return string(data)
}
