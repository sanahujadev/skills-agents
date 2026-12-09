package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/ingest"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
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
