package mcp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

func newToolsServer(t *testing.T, role domain.Role) (*Server, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	srv, err := NewServer("test", "0.2.0", role)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	if err := RegisterMemoryTools(srv, st, query.New(st), role); err != nil {
		t.Fatalf("RegisterMemoryTools: %v", err)
	}
	return srv, st
}

func seedNode(t *testing.T, st *store.Store, n domain.Node) {
	t.Helper()
	if err := st.UpsertNode(context.Background(), n); err != nil {
		t.Fatalf("UpsertNode(%s): %v", n.ID, err)
	}
}

func callLine(id int, name string, args map[string]any) string {
	payload := map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}}
	b, _ := json.Marshal(payload)
	return string(b)
}

func toolText(t *testing.T, resp map[string]any) string {
	t.Helper()
	result := resultMap(t, resp)
	content, ok := result["content"].([]any)
	if !ok || len(content) == 0 {
		t.Fatalf("tool result content missing: %+v", result)
	}
	item, ok := content[0].(map[string]any)
	if !ok {
		t.Fatalf("content item shape: %+v", content[0])
	}
	text, _ := item["text"].(string)
	return text
}

func toolIsError(t *testing.T, resp map[string]any) bool {
	t.Helper()
	result := resultMap(t, resp)
	b, _ := result["isError"].(bool)
	return b
}

func toolNames(t *testing.T, resp map[string]any) []string {
	t.Helper()
	tools, ok := resultMap(t, resp)["tools"].([]any)
	if !ok {
		t.Fatalf("tools missing: %+v", resp)
	}
	var names []string
	for _, raw := range tools {
		m := raw.(map[string]any)
		names = append(names, m["name"].(string))
	}
	return names
}

func toolByName(t *testing.T, resp map[string]any, name string) map[string]any {
	t.Helper()
	tools, ok := resultMap(t, resp)["tools"].([]any)
	if !ok {
		t.Fatalf("tools missing")
	}
	for _, raw := range tools {
		m := raw.(map[string]any)
		if m["name"] == name {
			return m
		}
	}
	t.Fatalf("tool %q not found", name)
	return nil
}

func schemaProperties(t *testing.T, tool map[string]any) map[string]any {
	t.Helper()
	schema, ok := tool["inputSchema"].(map[string]any)
	if !ok {
		t.Fatalf("inputSchema missing for %v", tool["name"])
	}
	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("properties missing for %v", tool["name"])
	}
	return props
}

func enumOf(t *testing.T, tool map[string]any, prop string) []string {
	t.Helper()
	p, ok := schemaProperties(t, tool)[prop].(map[string]any)
	if !ok {
		t.Fatalf("property %q missing in %v", prop, tool["name"])
	}
	raw, ok := p["enum"].([]any)
	if !ok {
		t.Fatalf("enum missing for %q", prop)
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		out = append(out, v.(string))
	}
	return out
}

func containsAll(names []string, want ...string) bool {
	set := map[string]bool{}
	for _, n := range names {
		set[n] = true
	}
	for _, w := range want {
		if !set[w] {
			return false
		}
	}
	return true
}

// GIVEN the three user roles
// WHEN RegisterMemoryTools runs and tools/list is requested
// THEN the tool counts, enums and absence of a role property match the contract (C1/C2/C3/M3)
// WHY tools must be filtered by construction so a role cannot see tools it may not use
func TestToolsCatalogByRole(t *testing.T) {
	cases := []struct {
		role       domain.Role
		count      int
		ingest     bool
		delete     bool
		remember   []string
		relations  []string
	}{
		{domain.RoleArchitect, 8, false, false,
			[]string{"contract", "infra", "solution", "glossary", "dead_end", "roadmap_item"},
			[]string{"depends_on", "defers", "cross_repo_contract", "supersedes"}},
		{domain.RoleReviewer, 9, true, false,
			[]string{"invariant", "gotcha", "runbook", "incident"},
			[]string{"applies_to", "contradicts", "supersedes"}},
		{domain.RoleHuman, 10, true, true,
			[]string{"invariant", "gotcha", "runbook", "incident", "contract", "infra", "solution", "glossary", "dead_end", "roadmap_item"},
			[]string{"applies_to", "contradicts", "depends_on", "defers", "cross_repo_contract", "supersedes"}},
	}
	for _, tc := range cases {
		srv, _ := newToolsServer(t, tc.role)
		responses := serve(t, srv, initLine, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
		names := toolNames(t, responses[1])
		if len(names) != tc.count {
			t.Fatalf("%s tools = %d (%v), want %d", tc.role, len(names), names, tc.count)
		}
		if containsAll(names, "memory_ingest") != tc.ingest || containsAll(names, "memory_delete") != tc.delete {
			t.Fatalf("%s tool membership wrong: %v", tc.role, names)
		}
		remember := toolByName(t, responses[1], "memory_remember")
		if got := enumOf(t, remember, "kind"); strings.Join(got, ",") != strings.Join(tc.remember, ",") {
			t.Fatalf("%s remember kinds = %v, want %v", tc.role, got, tc.remember)
		}
		link := toolByName(t, responses[1], "memory_link")
		if got := enumOf(t, link, "relation"); strings.Join(got, ",") != strings.Join(tc.relations, ",") {
			t.Fatalf("%s link relations = %v, want %v", tc.role, got, tc.relations)
		}
		status := toolByName(t, responses[1], "memory_status")
		if got := enumOf(t, status, "status"); strings.Join(got, ",") != "active,needs_review,superseded" {
			t.Fatalf("%s status enum = %v", tc.role, got)
		}
		for _, name := range names {
			tool := toolByName(t, responses[1], name)
			if _, ok := schemaProperties(t, tool)["role"]; ok {
				t.Fatalf("tool %s exposes a role property", name)
			}
		}
		if tc.role == domain.RoleArchitect {
			if _, ok := schemaProperties(t, remember)["applies_to"]; ok {
				t.Fatal("architect remember must not expose applies_to")
			}
		} else if _, ok := schemaProperties(t, remember)["applies_to"]; !ok {
			t.Fatalf("%s remember must expose applies_to", tc.role)
		}
	}
}

// GIVEN a registered repo with a root path
// WHEN memory_repos runs for architect/reviewer vs human
// THEN root_path is hidden for non-human roles (I2)
// WHY filesystem roots are human-only data
func TestMemoryReposHidesRootPath(t *testing.T) {
	for _, tc := range []struct {
		role       domain.Role
		wantRoot   bool
	}{
		{domain.RoleArchitect, false},
		{domain.RoleReviewer, false},
		{domain.RoleHuman, true},
	} {
		srv, st := newToolsServer(t, tc.role)
		if err := st.AddRepo(context.Background(), domain.Repo{Slug: "acme/site", RootPath: "/tmp/acme"}); err != nil {
			t.Fatalf("AddRepo: %v", err)
		}
		responses := serve(t, srv, initLine, callLine(2, "memory_repos", map[string]any{}))
		text := toolText(t, responses[1])
		if strings.Contains(text, "root_path") != tc.wantRoot {
			t.Fatalf("%s memory_repos = %s (wantRoot=%v)", tc.role, text, tc.wantRoot)
		}
		if !strings.Contains(text, "acme/site") || !strings.Contains(text, "last_ingested_sha") {
			t.Fatalf("%s memory_repos missing basic fields: %s", tc.role, text)
		}
	}
}

// GIVEN the architect role
// WHEN it writes layer 2, links L3 contracts, impacts a file, or calls ingest/delete
// THEN layer-2 writes fail, L3 cross_repo_contract works, impact has no L1/L2, tools missing are -32602
// WHY the architect projection and write boundaries must hold end-to-end
func TestArchitectToolGuards(t *testing.T) {
	srv, st := newToolsServer(t, domain.RoleArchitect)
	ctx := context.Background()
	if err := st.AddRepo(ctx, domain.Repo{Slug: "acme/site", RootPath: "/tmp/acme"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	seedNode(t, st, domain.Node{ID: "file:acme/site:a.txt", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: ptr("acme/site"), Title: "a.txt", Source: "git:c1", Status: domain.StatusActive})
	seedNode(t, st, domain.Node{ID: "contract:c1", Layer: domain.LayerMacro, Kind: domain.KindContract, RepoSlug: ptr("acme/site"), Title: "c1", Source: "s", Status: domain.StatusActive})
	seedNode(t, st, domain.Node{ID: "contract:c2", Layer: domain.LayerMacro, Kind: domain.KindContract, RepoSlug: ptr("acme/site"), Title: "c2", Source: "s", Status: domain.StatusActive})

	responses := serve(t, srv, initLine,
		callLine(2, "memory_remember", map[string]any{"kind": "invariant", "title": "bad", "source": "s"}),
		callLine(3, "memory_link", map[string]any{"from": "contract:c1", "to": "contract:c2", "relation": "cross_repo_contract", "source": "s"}),
		callLine(4, "memory_impact", map[string]any{"target": "a.txt", "repo": "acme/site"}),
		callLine(5, "memory_ingest", map[string]any{"all": true}),
		callLine(6, "memory_delete", map[string]any{"id": "contract:c1"}),
	)
	if !toolIsError(t, responses[1]) {
		t.Fatal("architect remember layer-2 must be isError")
	}
	if toolIsError(t, responses[2]) {
		t.Fatalf("architect cross_repo_contract failed: %s", toolText(t, responses[2]))
	}
	impactText := toolText(t, responses[3])
	if strings.Contains(impactText, `"layer1"`) || strings.Contains(impactText, `"layer2"`) {
		t.Fatalf("architect impact leaked layer1/layer2: %s", impactText)
	}
	if errorCode(t, responses[4]) != -32602 || errorCode(t, responses[5]) != -32602 {
		t.Fatal("architect must not see memory_ingest/memory_delete (-32602)")
	}
}

// GIVEN the reviewer role
// WHEN it writes L2 with applies_to, uses context_pack, tries L3 status, and ingests
// THEN L2 curation works and L3/delete are blocked (I1/I2)
// WHY reviewer boundaries must match the domain matrix
func TestReviewerToolGuards(t *testing.T) {
	srv, st := newToolsServer(t, domain.RoleReviewer)
	ctx := context.Background()
	repoDir := newTestGitRepo(t)
	if err := st.AddRepo(ctx, domain.Repo{Slug: "acme/site", RootPath: repoDir}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	seedNode(t, st, domain.Node{ID: "file:acme/site:a.txt", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: ptr("acme/site"), Title: "a.txt", Source: "git:c1", Status: domain.StatusActive})
	seedNode(t, st, domain.Node{ID: "contract:c1", Layer: domain.LayerMacro, Kind: domain.KindContract, RepoSlug: ptr("acme/site"), Title: "c1", Source: "s", Status: domain.StatusActive})

	responses := serve(t, srv, initLine,
		callLine(2, "memory_remember", map[string]any{"kind": "contract", "title": "bad", "source": "s"}),
		callLine(3, "memory_remember", map[string]any{"kind": "invariant", "title": "Invariant X", "source": "s", "repo": "acme/site", "applies_to": []string{"file:acme/site:a.txt"}}),
		callLine(4, "memory_status", map[string]any{"id": "contract:c1", "status": "needs_review"}),
		callLine(5, "memory_ingest", map[string]any{"repo": "unknown/repo"}),
		callLine(6, "memory_delete", map[string]any{"id": "contract:c1"}),
	)
	if !toolIsError(t, responses[1]) {
		t.Fatal("reviewer remember layer-3 must be isError")
	}
	if toolIsError(t, responses[2]) {
		t.Fatalf("reviewer invariant applies_to failed: %s", toolText(t, responses[2]))
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(toolText(t, responses[2])), &created)
	if !toolIsError(t, responses[3]) {
		t.Fatal("reviewer status on layer 3 must be isError")
	}
	if !toolIsError(t, responses[4]) {
		t.Fatal("reviewer ingest of an unknown repo must be isError")
	}
	if errorCode(t, responses[5]) != -32602 {
		t.Fatal("reviewer must not see memory_delete (-32602)")
	}

	// context-pack includes the layer-2 invariant (I2).
	responses = serve(t, srv, initLine,
		callLine(7, "memory_context_pack", map[string]any{"target": "a.txt", "repo": "acme/site"}))
	packText := toolText(t, responses[1])
	if !strings.Contains(packText, "invariants") || !strings.Contains(packText, created.ID) {
		t.Fatalf("context-pack missing invariant %s: %s", created.ID, packText)
	}

	// Ingest via the tool (repo and all) over the real temp repo.
	responses = serve(t, srv, initLine,
		callLine(8, "memory_ingest", map[string]any{"repo": "acme/site"}),
		callLine(9, "memory_ingest", map[string]any{"all": true}),
	)
	if toolIsError(t, responses[1]) || toolIsError(t, responses[2]) {
		t.Fatalf("reviewer ingest failed: %s / %s", toolText(t, responses[1]), toolText(t, responses[2]))
	}
}

// GIVEN the human role
// WHEN memory_delete targets layer 2/3 vs layer 1
// THEN soft layers are deleted and layer 1 is rejected (C6)
// WHY human never mutates layer 1 directly
func TestHumanDelete(t *testing.T) {
	srv, st := newToolsServer(t, domain.RoleHuman)
	seedNode(t, st, domain.Node{ID: "inv:x", Layer: domain.LayerGranular, Kind: domain.KindInvariant, Title: "i", Body: "b", Source: "s", Status: domain.StatusActive})
	seedNode(t, st, domain.Node{ID: "file:x", Layer: domain.LayerHard, Kind: domain.KindFile, Title: "f", Body: "", Source: "s", Status: domain.StatusActive})
	responses := serve(t, srv, initLine,
		callLine(2, "memory_delete", map[string]any{"id": "inv:x"}),
		callLine(3, "memory_delete", map[string]any{"id": "file:x"}),
	)
	if toolIsError(t, responses[1]) {
		t.Fatalf("human delete L2 failed: %s", toolText(t, responses[1]))
	}
	if !toolIsError(t, responses[2]) {
		t.Fatal("human delete L1 must be isError")
	}
}

func newTestGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "test")
	runGit(t, dir, "config", "user.email", "test@example.invalid")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "c1")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func ptr(s string) *string { return &s }
