package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

const (
	ts1 = "2026-12-10T08:00:00Z"
	ts2 = "2026-12-10T09:00:00Z"
	ts3 = "2026-12-10T10:00:00Z"
	ts4 = "2026-12-10T11:00:00Z"
	ts5 = "2026-12-10T12:00:00Z"
)

func newFixture(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	slug := "acme/site"
	if err := st.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: "/local/acme", LastIngestedSHA: "sha-abc"}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}
	addNode := func(n domain.Node) {
		if n.Status == "" {
			n.Status = domain.StatusActive
		}
		if n.CreatedAt == "" {
			n.CreatedAt = ts1
		}
		if n.UpdatedAt == "" {
			n.UpdatedAt = ts1
		}
		if err := st.UpsertNode(ctx, n); err != nil {
			t.Fatalf("UpsertNode(%s): %v", n.ID, err)
		}
	}
	addNode(domain.Node{ID: "file:acme/site:remote/poller.sh", Layer: domain.LayerHard, Kind: domain.KindFile, RepoSlug: &slug, Title: "poller.sh", Body: "entry", Source: "repo:acme/site", VerifiedCommit: "sha-abc", UpdatedAt: ts2})
	addNode(domain.Node{ID: "adr:001", Layer: domain.LayerHard, Kind: domain.KindADR, RepoSlug: &slug, Title: "ADR-001", Source: "repo:acme/site", UpdatedAt: ts2})
	addNode(domain.Node{ID: "inv:cache", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: &slug, Title: "Cache invariant needle", Body: "needle", Source: "adr:001", UpdatedAt: ts3})
	addNode(domain.Node{ID: "inv:old", Layer: domain.LayerGranular, Kind: domain.KindInvariant, RepoSlug: &slug, Title: "Old invariant", Body: "needle old", Source: "adr:001", Status: domain.StatusSuperseded, UpdatedAt: ts1})
	addNode(domain.Node{ID: "gotcha:cache'quote", Layer: domain.LayerGranular, Kind: domain.KindGotcha, RepoSlug: &slug, Title: "Gotcha review", Body: "review", Source: "adr:001", Status: domain.StatusNeedsReview, UpdatedAt: ts4})
	addNode(domain.Node{ID: "gotcha:stale", Layer: domain.LayerGranular, Kind: domain.KindGotcha, RepoSlug: &slug, Title: "Stale gotcha", Body: "review stale", Source: "adr:001", Status: domain.StatusNeedsReview, UpdatedAt: ts5})
	addNode(domain.Node{ID: "contract:cross", Layer: domain.LayerMacro, Kind: domain.KindContract, Title: "Cross contract", Body: "contract", Source: "adr:001", UpdatedAt: ts3})
	addNode(domain.Node{ID: "contract:other", Layer: domain.LayerMacro, Kind: domain.KindContract, Title: "Other contract", Body: "contract", Source: "adr:001", UpdatedAt: ts3})
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: "inv:cache", ToID: "file:acme/site:remote/poller.sh", Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "adr:001"}); err != nil {
		t.Fatalf("UpsertEdge applies_to: %v", err)
	}
	if err := st.UpsertEdge(ctx, domain.Edge{FromID: "contract:cross", ToID: "contract:other", Relation: domain.RelDependsOn, Layer: domain.LayerMacro, Source: "adr:001"}); err != nil {
		t.Fatalf("UpsertEdge depends_on: %v", err)
	}
	return st
}

func do(h http.Handler, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://127.0.0.1"+target, nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func decode[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode JSON: %v\nbody=%s", err, rr.Body.String())
	}
	return v
}

func TestSummaryReposNodesEdges(t *testing.T) {
	// GIVEN a real SQLite memory with repos, L1/L2/L3 nodes (incl. NULL repo and needs_review) and edges
	st := newFixture(t)
	h := NewHandler(st)

	// WHEN reading the summary and paginated collections
	// THEN counts, filters and paging are exact and deterministic
	// WHY the dashboard must reflect the DB faithfully with bounded pagination
	summary := decode[summaryResponse](t, do(h, "GET", "/api/summary"))
	if summary.Repos != 1 || summary.NodesTotal != 9 || summary.EdgesTotal != 2 {
		t.Fatalf("summary totals = %+v", summary)
	}
	if summary.NodesByLayer["1"] != 3 || summary.NodesByLayer["2"] != 4 || summary.NodesByLayer["3"] != 2 {
		t.Fatalf("nodes_by_layer = %+v", summary.NodesByLayer)
	}
	if summary.NodesByStatus["active"] != 6 || summary.NodesByStatus["needs_review"] != 2 || summary.NodesByStatus["superseded"] != 1 {
		t.Fatalf("nodes_by_status = %+v", summary.NodesByStatus)
	}

	repos := decode[reposResponse](t, do(h, "GET", "/api/repos"))
	if repos.Total != 1 || len(repos.Items) != 1 {
		t.Fatalf("repos = %+v", repos)
	}
	if repos.Items[0].Slug != "acme/site" || repos.Items[0].RootPath != "/local/acme" || repos.Items[0].NodeCount != 7 {
		t.Fatalf("repo item = %+v", repos.Items[0])
	}

	all := decode[nodesResponse](t, do(h, "GET", "/api/nodes"))
	if all.Total != 9 || len(all.Items) != 9 || all.Limit != 50 {
		t.Fatalf("nodes default = %+v", all)
	}
	layer2 := decode[nodesResponse](t, do(h, "GET", "/api/nodes?layer=2"))
	if layer2.Total != 4 || len(layer2.Items) != 4 {
		t.Fatalf("nodes layer=2 = %+v", layer2)
	}
	for _, n := range layer2.Items {
		if n.Layer != 2 {
			t.Fatalf("layer filter leaked %s", n.ID)
		}
	}
	none := decode[nodesResponse](t, do(h, "GET", "/api/nodes?repo=__none__"))
	if none.Total != 2 {
		t.Fatalf("repo __none__ total = %d, want 2", none.Total)
	}
	repoOnly := decode[nodesResponse](t, do(h, "GET", "/api/nodes?repo=acme/site"))
	if repoOnly.Total != 7 {
		t.Fatalf("repo-only filter total = %d, want 7", repoOnly.Total)
	}
	needs := decode[nodesResponse](t, do(h, "GET", "/api/nodes?status=needs_review"))
	if needs.Total != 2 {
		t.Fatalf("status filter total = %d, want 2", needs.Total)
	}
	kindInv := decode[nodesResponse](t, do(h, "GET", "/api/nodes?kind=invariant"))
	if kindInv.Total != 2 {
		t.Fatalf("kind filter total = %d, want 2", kindInv.Total)
	}
	page := decode[nodesResponse](t, do(h, "GET", "/api/nodes?limit=2&offset=1"))
	if page.Limit != 2 || page.Offset != 1 || len(page.Items) != 2 || page.Total != 9 {
		t.Fatalf("nodes page = %+v", page)
	}
	clamped := decode[nodesResponse](t, do(h, "GET", "/api/nodes?limit=999"))
	if clamped.Limit != 200 {
		t.Fatalf("limit clamp = %d, want 200", clamped.Limit)
	}

	for _, target := range []string{
		"/api/nodes?limit=0", "/api/nodes?limit=abc", "/api/nodes?offset=-1",
		"/api/nodes?layer=9", "/api/nodes?status=nope",
		"/api/edges?layer=0", "/api/repos?offset=-2",
	} {
		if rr := do(h, "GET", target); rr.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", target, rr.Code)
		}
	}

	edges := decode[edgesResponse](t, do(h, "GET", "/api/edges"))
	if edges.Total != 2 || len(edges.Items) != 2 {
		t.Fatalf("edges = %+v", edges)
	}
	applies := decode[edgesResponse](t, do(h, "GET", "/api/edges?relation=applies_to"))
	if applies.Total != 1 {
		t.Fatalf("edges relation filter total = %d, want 1", applies.Total)
	}
	layer3Edges := decode[edgesResponse](t, do(h, "GET", "/api/edges?layer=3"))
	if layer3Edges.Total != 1 {
		t.Fatalf("edges layer=3 total = %d, want 1", layer3Edges.Total)
	}
}

func TestNodeDetailClosesTxBeforeImpact(t *testing.T) {
	// GIVEN a node id containing '/' and ':' with an incoming applies_to edge
	st := newFixture(t)
	h := NewHandler(st)
	id := "file:acme/site:remote/poller.sh"

	// WHEN requesting /api/node with a short deadline
	// THEN it returns node + incoming edge + impact without deadlocking the 1-conn pool
	// WHY holding a ReadOnly tx while query.Impact runs would block on SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req := httptest.NewRequest("GET", "http://127.0.0.1/api/node?id="+url.QueryEscape(id), nil).WithContext(ctx)
	rr := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("node detail = %d, want 200 (body=%s)", rr.Code, rr.Body.String())
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("node detail took %s; suspected deadlock", elapsed)
	}
	resp := decode[nodeResponse](t, rr)
	if resp.Node.ID != id || resp.Node.Layer != 1 {
		t.Fatalf("node = %+v", resp.Node)
	}
	if len(resp.Incoming) != 1 || resp.Incoming[0].Edge.FromID != "inv:cache" {
		t.Fatalf("incoming = %+v", resp.Incoming)
	}
	if resp.Outgoing == nil || resp.Incoming == nil {
		t.Fatal("edge slices must not be null")
	}
	if resp.Impact.Target == nil || resp.Impact.Target.ID != id {
		t.Fatalf("impact target = %+v", resp.Impact.Target)
	}

	if rr := do(h, "GET", "/api/node"); rr.Code != http.StatusBadRequest {
		t.Fatalf("missing id = %d, want 400", rr.Code)
	}
	if rr := do(h, "GET", "/api/node?id=does-not-exist"); rr.Code != http.StatusNotFound {
		t.Fatalf("unknown id = %d, want 404", rr.Code)
	}
}

func TestSearchFilters(t *testing.T) {
	// GIVEN FTS-indexed nodes with active, needs_review and superseded statuses
	st := newFixture(t)
	h := NewHandler(st)

	// WHEN searching with and without layer/status filters
	// THEN only the intersection is returned, invalid filters are 400 and empty q is empty
	// WHY /api/search must combine FTS5 with explicit deterministic layer/status filtering
	base := decode[searchResponse](t, do(h, "GET", "/api/search?q=needle"))
	if base.Total != 1 || len(base.Items) != 1 || base.Items[0].ID != "inv:cache" {
		t.Fatalf("search needle = %+v", base)
	}
	withSuperseded := decode[searchResponse](t, do(h, "GET", "/api/search?q=needle&include_superseded=true"))
	if withSuperseded.Total != 2 {
		t.Fatalf("include_superseded total = %d, want 2", withSuperseded.Total)
	}
	superseded := decode[searchResponse](t, do(h, "GET", "/api/search?q=needle&status=superseded"))
	if superseded.Total != 1 || superseded.Items[0].ID != "inv:old" {
		t.Fatalf("status=superseded = %+v", superseded)
	}
	active := decode[searchResponse](t, do(h, "GET", "/api/search?q=needle&status=active"))
	if active.Total != 1 || active.Items[0].ID != "inv:cache" {
		t.Fatalf("status=active = %+v", active)
	}
	layer3 := decode[searchResponse](t, do(h, "GET", "/api/search?q=needle&layer=3"))
	if layer3.Total != 0 || len(layer3.Items) != 0 {
		t.Fatalf("layer=3 = %+v", layer3)
	}
	limited := decode[searchResponse](t, do(h, "GET", "/api/search?q=needle&include_superseded=true&limit=1"))
	if limited.Total != 1 || len(limited.Items) != 1 {
		t.Fatalf("limit=1 = %+v", limited)
	}
	empty := do(h, "GET", "/api/search?q=%20")
	if empty.Code != http.StatusOK {
		t.Fatalf("empty q status = %d", empty.Code)
	}
	if !strings.Contains(empty.Body.String(), `"items":[]`) {
		t.Fatalf("empty q items must be []: %s", empty.Body.String())
	}
	for _, target := range []string{
		"/api/search?q=x&layer=9",
		"/api/search?q=x&status=nope",
		"/api/search?q=x&include_superseded=maybe",
		"/api/search?q=x&limit=0",
	} {
		if rr := do(h, "GET", target); rr.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", target, rr.Code)
		}
	}
}

func TestNeedsReviewAndCliHint(t *testing.T) {
	// GIVEN two needs_review nodes ordered by updated_at and one id with an apostrophe
	st := newFixture(t)
	h := NewHandler(st)

	// WHEN listing needs-review
	// THEN items are newest-first and cli_hint is POSIX-quoted
	// WHY operators copy the command verbatim to re-activate a stale fact
	resp := decode[needsReviewResponse](t, do(h, "GET", "/api/needs-review"))
	if resp.Total != 2 || len(resp.Items) != 2 {
		t.Fatalf("needs-review = %+v", resp)
	}
	if resp.Items[0].ID != "gotcha:stale" || resp.Items[1].ID != "gotcha:cache'quote" {
		t.Fatalf("needs-review order = %s, %s", resp.Items[0].ID, resp.Items[1].ID)
	}
	hint := resp.Items[1].CliHint
	if !strings.Contains(hint, `--id 'gotcha:cache'\''quote'`) {
		t.Fatalf("cli_hint not POSIX-quoted: %q", hint)
	}
	if !strings.Contains(resp.Items[0].CliHint, "--set active") {
		t.Fatalf("cli_hint missing --set active: %q", resp.Items[0].CliHint)
	}
	if repo := decode[needsReviewResponse](t, do(h, "GET", "/api/needs-review?repo=acme/site")); repo.Total != 2 {
		t.Fatalf("needs-review repo filter = %d, want 2", repo.Total)
	}
	if layer3 := decode[needsReviewResponse](t, do(h, "GET", "/api/needs-review?layer=3")); layer3.Total != 0 {
		t.Fatalf("needs-review layer=3 = %d, want 0", layer3.Total)
	}
	if rr := do(h, "GET", "/api/needs-review?layer=0"); rr.Code != http.StatusBadRequest {
		t.Fatalf("needs-review layer=0 = %d, want 400", rr.Code)
	}
}

func TestSecurityMethodsHostHead(t *testing.T) {
	// GIVEN the dashboard handler
	st := newFixture(t)
	h := NewHandler(st)

	// WHEN hitting endpoints with allowed/forbidden methods and hosts
	// THEN CSP/nosniff/no-store are present, 405/404/403 are exact and HEAD has no body
	// WHY the UI must be read-only, non-rebindable and leak-free
	summary := do(h, "GET", "/api/summary")
	if summary.Code != http.StatusOK {
		t.Fatalf("summary status = %d", summary.Code)
	}
	if got := summary.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("nosniff = %q", got)
	}
	if got := summary.Header().Get("Content-Security-Policy"); got != cspHeader {
		t.Fatalf("csp = %q", got)
	}
	if got := summary.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("cache-control = %q", got)
	}
	if ct := summary.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}

	for _, tc := range []struct{ method, target string }{
		{"POST", "/api/nodes"},
		{"PUT", "/api/edges"},
		{"PATCH", "/api/node?id=x"},
		{"DELETE", "/api/search?q=x"},
	} {
		rr := do(h, tc.method, tc.target)
		if rr.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s = %d, want 405", tc.method, tc.target, rr.Code)
		}
		if allow := rr.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Fatalf("%s %s Allow = %q", tc.method, tc.target, allow)
		}
	}

	if rr := do(h, "GET", "/api/nope"); rr.Code != http.StatusNotFound {
		t.Fatalf("unknown route = %d, want 404", rr.Code)
	}
	if rr := do(h, "GET", "/assets/nope.js"); rr.Code != http.StatusNotFound {
		t.Fatalf("unknown asset = %d, want 404", rr.Code)
	}

	head := do(h, "HEAD", "/api/summary")
	if head.Code != http.StatusOK {
		t.Fatalf("HEAD status = %d", head.Code)
	}
	if head.Body.Len() != 0 {
		t.Fatalf("HEAD body = %q, want empty", head.Body.String())
	}
	if ct := head.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("HEAD content-type = %q", ct)
	}

	req := httptest.NewRequest("GET", "http://127.0.0.1/api/summary", nil)
	req.Host = "evil.com"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("evil host = %d, want 403", rr.Code)
	}
	req = httptest.NewRequest("GET", "http://localhost:8787/api/summary", nil)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("localhost host = %d, want 200", rr.Code)
	}
}

func TestEmbeddedAssets(t *testing.T) {
	// GIVEN the embedded frontend assets
	st := newFixture(t)
	h := NewHandler(st)

	// WHEN serving /, /assets/styles.css and /assets/app.js
	// THEN content-types are correct and assets avoid innerHTML and inline styles
	// WHY CSP style-src 'self' forbids inline styles and DOM data must stay textContent-only
	index := do(h, "GET", "/")
	if index.Code != http.StatusOK || !strings.Contains(index.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("index = %d ct=%q", index.Code, index.Header().Get("Content-Type"))
	}
	indexBody := index.Body.String()
	if !strings.Contains(indexBody, "skills-memory") || !strings.Contains(indexBody, "/assets/app.js") || !strings.Contains(indexBody, "/assets/styles.css") {
		t.Fatalf("index missing wiring: %s", indexBody)
	}
	for _, banned := range []string{"innerHTML", "style=", "<style"} {
		if strings.Contains(indexBody, banned) {
			t.Fatalf("index.html contains %q", banned)
		}
	}

	css := do(h, "GET", "/assets/styles.css")
	if css.Code != http.StatusOK || !strings.Contains(css.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("css = %d ct=%q", css.Code, css.Header().Get("Content-Type"))
	}
	if !strings.Contains(css.Body.String(), ".hidden") {
		t.Fatal("styles.css missing .hidden class")
	}

	js := do(h, "GET", "/assets/app.js")
	if js.Code != http.StatusOK || !strings.Contains(js.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("js = %d ct=%q", js.Code, js.Header().Get("Content-Type"))
	}
	jsBody := js.Body.String()
	for _, want := range []string{"createElement", "textContent", "classList"} {
		if !strings.Contains(jsBody, want) {
			t.Fatalf("app.js missing %q", want)
		}
	}
	for _, banned := range []string{"innerHTML", "style="} {
		if strings.Contains(jsBody, banned) {
			t.Fatalf("app.js contains %q", banned)
		}
	}
}

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestServeLoopbackLifecycle(t *testing.T) {
	// GIVEN Serve with port 0 and a cancelable context
	st := newFixture(t)
	out := &safeBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() { errCh <- Serve(ctx, st, 0, out) }()

	// WHEN the loopback URL is printed and /api/summary is fetched, then the context is cancelled
	var baseURL string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "http://127.0.0.1:") {
				baseURL = line
			}
		}
		if baseURL != "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	// THEN it binds a real 127.0.0.1 port, serves 200 and shuts down returning nil
	// WHY --port 0 must announce the real port and stop cleanly on cancellation
	if baseURL == "" {
		t.Fatalf("Serve did not print a loopback URL; out=%q", out.String())
	}
	if strings.HasSuffix(baseURL, ":0") {
		t.Fatalf("Serve printed port 0: %q", baseURL)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(baseURL + "/api/summary")
	if err != nil {
		t.Fatalf("GET summary: %v", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET summary status = %d", res.StatusCode)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Serve returned error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not shut down after context cancellation")
	}
}
