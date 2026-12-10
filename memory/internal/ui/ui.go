// Package ui implements a read-only, loopback-only web dashboard for the
// architectural memory. It serves embedded vanilla assets and JSON endpoints;
// every SQL statement is a parameterised SELECT (or query.Service), never DML.
package ui

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

//go:embed web
var webAssets embed.FS

const (
	cspHeader = "default-src 'self'; script-src 'self'; style-src 'self'"
	maxLimit  = 200
)

// NewHandler builds the full dashboard router. It never opens a socket, so it can
// be exercised directly with httptest.
func NewHandler(st *store.Store) http.Handler {
	s := &server{st: st, db: st.DB()}
	s.routes = map[string]http.HandlerFunc{
		"/":                  s.handleIndex,
		"/assets/styles.css": s.handleStyles,
		"/assets/app.js":     s.handleApp,
		"/api/summary":       s.handleSummary,
		"/api/repos":         s.handleRepos,
		"/api/nodes":         s.handleNodes,
		"/api/edges":         s.handleEdges,
		"/api/node":          s.handleNode,
		"/api/search":        s.handleSearch,
		"/api/needs-review":  s.handleNeedsReview,
	}
	return s
}

// Serve binds an explicit loopback listener on 127.0.0.1:port, prints the real
// URL (useful with port 0) and shuts down cleanly when ctx is cancelled.
func Serve(ctx context.Context, st *store.Store, port int, out io.Writer) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok && out != nil {
		fmt.Fprintf(out, "http://127.0.0.1:%d\n", tcp.Port)
	}
	srv := &http.Server{
		Handler:           NewHandler(st),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type server struct {
	st     *store.Store
	db     *sql.DB
	routes map[string]http.HandlerFunc
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", cspHeader)
	if !allowedHost(r.Host) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	handler, ok := s.routes[r.URL.Path]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodHead {
		w = &headWriter{ResponseWriter: w}
	}
	handler(w, r)
}

// allowedHost accepts only the loopback allowlist, with or without a port.
func allowedHost(raw string) bool {
	host := raw
	if h, _, err := net.SplitHostPort(raw); err == nil {
		host = h
	}
	return host == "127.0.0.1" || host == "localhost"
}

// headWriter suppresses the body while preserving the status and headers.
type headWriter struct {
	http.ResponseWriter
	wroteHeader bool
}

func (h *headWriter) WriteHeader(code int) {
	if h.wroteHeader {
		return
	}
	h.wroteHeader = true
	h.ResponseWriter.WriteHeader(code)
}

func (h *headWriter) Write(b []byte) (int, error) {
	if !h.wroteHeader {
		h.WriteHeader(http.StatusOK)
	}
	return len(b), nil
}

// --- Embedded assets ---------------------------------------------------------

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.writeAsset(w, "web/index.html", "text/html; charset=utf-8")
}

func (s *server) handleStyles(w http.ResponseWriter, r *http.Request) {
	s.writeAsset(w, "web/styles.css", "text/css; charset=utf-8")
}

func (s *server) handleApp(w http.ResponseWriter, r *http.Request) {
	s.writeAsset(w, "web/app.js", "application/javascript; charset=utf-8")
}

func (s *server) writeAsset(w http.ResponseWriter, name, contentType string) {
	data, err := webAssets.ReadFile(name)
	if err != nil {
		http.Error(w, "asset not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// --- JSON helpers ------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func withReadTx(ctx context.Context, db *sql.DB, fn func(q queryer) error) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return fn(tx)
}

// --- DTOs --------------------------------------------------------------------

type nodeDTO struct {
	ID             string  `json:"id"`
	Layer          int     `json:"layer"`
	Kind           string  `json:"kind"`
	RepoSlug       *string `json:"repo_slug"`
	Title          string  `json:"title"`
	Body           string  `json:"body"`
	Source         string  `json:"source"`
	Status         string  `json:"status"`
	VerifiedCommit string  `json:"verified_commit"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type edgeDTO struct {
	ID        int64  `json:"id"`
	FromID    string `json:"from_id"`
	ToID      string `json:"to_id"`
	Relation  string `json:"relation"`
	Layer     int    `json:"layer"`
	Source    string `json:"source"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

type repoDTO struct {
	Slug            string `json:"slug"`
	RootPath        string `json:"root_path"`
	LastIngestedSHA string `json:"last_ingested_sha"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	NodeCount       int    `json:"node_count"`
}

type summaryResponse struct {
	Repos         int            `json:"repos"`
	NodesTotal    int            `json:"nodes_total"`
	EdgesTotal    int            `json:"edges_total"`
	NodesByLayer  map[string]int `json:"nodes_by_layer"`
	NodesByStatus map[string]int `json:"nodes_by_status"`
}

type reposResponse struct {
	Items  []repoDTO `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

type nodesResponse struct {
	Items  []nodeDTO `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

type edgesResponse struct {
	Items  []edgeDTO `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

type needsReviewDTO struct {
	nodeDTO
	CliHint string `json:"cli_hint"`
}

type needsReviewResponse struct {
	Items  []needsReviewDTO `json:"items"`
	Total  int              `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

type searchResponse struct {
	Query string    `json:"query"`
	Items []nodeDTO `json:"items"`
	Total int       `json:"total"`
}

type outgoingItem struct {
	Edge   edgeDTO `json:"edge"`
	Target nodeDTO `json:"target"`
}

type incomingItem struct {
	Edge   edgeDTO `json:"edge"`
	Source nodeDTO `json:"source"`
}

type nodeResponse struct {
	Node     nodeDTO            `json:"node"`
	Outgoing []outgoingItem     `json:"outgoing"`
	Incoming []incomingItem     `json:"incoming"`
	Impact   query.ImpactResult `json:"impact"`
}

func toNodeDTO(n domain.Node) nodeDTO {
	return nodeDTO{
		ID: n.ID, Layer: int(n.Layer), Kind: string(n.Kind), RepoSlug: n.RepoSlug,
		Title: n.Title, Body: n.Body, Source: n.Source, Status: string(n.Status),
		VerifiedCommit: n.VerifiedCommit, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
	}
}

func toEdgeDTO(e domain.Edge) edgeDTO {
	return edgeDTO{
		ID: e.ID, FromID: e.FromID, ToID: e.ToID, Relation: string(e.Relation),
		Layer: int(e.Layer), Source: e.Source, Note: e.Note, CreatedAt: e.CreatedAt,
	}
}

func scanNodeRow(scanner rowScanner) (nodeDTO, error) {
	var n nodeDTO
	var layer int
	var repo sql.NullString
	if err := scanner.Scan(&n.ID, &layer, &n.Kind, &repo, &n.Title, &n.Body, &n.Source, &n.Status, &n.VerifiedCommit, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return nodeDTO{}, err
	}
	n.Layer = layer
	if repo.Valid {
		v := repo.String
		n.RepoSlug = &v
	}
	return n, nil
}

func scanEdgeRow(scanner rowScanner) (edgeDTO, error) {
	var e edgeDTO
	var layer int
	if err := scanner.Scan(&e.ID, &e.FromID, &e.ToID, &e.Relation, &layer, &e.Source, &e.Note, &e.CreatedAt); err != nil {
		return edgeDTO{}, err
	}
	e.Layer = layer
	return e, nil
}

const nodeColumns = `id, layer, kind, repo_slug, title, body, source, status, verified_commit, created_at, updated_at`
const edgeColumns = `id, from_id, to_id, relation, layer, source, note, created_at`

// --- Pagination and filters --------------------------------------------------

func parsePagination(r *http.Request) (limit, offset int, err error) {
	limit = 50
	if v := r.URL.Query().Get("limit"); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n <= 0 {
			return 0, 0, fmt.Errorf("invalid limit %q", v)
		}
		if n > maxLimit {
			n = maxLimit
		}
		limit = n
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 0 {
			return 0, 0, fmt.Errorf("invalid offset %q", v)
		}
		offset = n
	}
	return limit, offset, nil
}

func parseLimit(r *http.Request) (int, error) {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("invalid limit %q", v)
		}
		if n > maxLimit {
			n = maxLimit
		}
		limit = n
	}
	return limit, nil
}

func parseLayerParam(r *http.Request) (int, bool, error) {
	v := r.URL.Query().Get("layer")
	if v == "" {
		return 0, false, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 3 {
		return 0, false, fmt.Errorf("invalid layer %q", v)
	}
	return n, true, nil
}

func parseStatusParam(r *http.Request) (string, bool, error) {
	v := r.URL.Query().Get("status")
	if v == "" {
		return "", false, nil
	}
	if !domain.Status(v).Valid() {
		return "", false, fmt.Errorf("invalid status %q", v)
	}
	return v, true, nil
}

func repoClause(clauses []string, args []any, repo string) ([]string, []any) {
	switch repo {
	case "":
		return clauses, args
	case "__none__":
		return append(clauses, "repo_slug IS NULL"), args
	default:
		return append(clauses, "repo_slug = ?"), append(args, repo)
	}
}

func whereClause(clauses []string) string {
	if len(clauses) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(clauses, " AND ")
}

// --- Endpoints ---------------------------------------------------------------

func (s *server) handleSummary(w http.ResponseWriter, r *http.Request) {
	resp := summaryResponse{
		NodesByLayer:  map[string]int{"1": 0, "2": 0, "3": 0},
		NodesByStatus: map[string]int{"active": 0, "needs_review": 0, "superseded": 0},
	}
	err := withReadTx(r.Context(), s.db, func(q queryer) error {
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM repos`).Scan(&resp.Repos); err != nil {
			return err
		}
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM nodes`).Scan(&resp.NodesTotal); err != nil {
			return err
		}
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM edges`).Scan(&resp.EdgesTotal); err != nil {
			return err
		}
		rows, err := q.QueryContext(r.Context(), `SELECT layer, COUNT(*) FROM nodes GROUP BY layer`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var layer, count int
			if err := rows.Scan(&layer, &count); err != nil {
				rows.Close()
				return err
			}
			resp.NodesByLayer[strconv.Itoa(layer)] = count
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		statusRows, err := q.QueryContext(r.Context(), `SELECT status, COUNT(*) FROM nodes GROUP BY status`)
		if err != nil {
			return err
		}
		defer statusRows.Close()
		for statusRows.Next() {
			var status string
			var count int
			if err := statusRows.Scan(&status, &count); err != nil {
				return err
			}
			resp.NodesByStatus[status] = count
		}
		return statusRows.Err()
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) handleRepos(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp := reposResponse{Items: make([]repoDTO, 0), Limit: limit, Offset: offset}
	err = withReadTx(r.Context(), s.db, func(q queryer) error {
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM repos`).Scan(&resp.Total); err != nil {
			return err
		}
		rows, err := q.QueryContext(r.Context(), `SELECT r.slug, r.root_path, r.last_ingested_sha, r.created_at, r.updated_at,
			(SELECT COUNT(*) FROM nodes n WHERE n.repo_slug = r.slug) AS node_count
			FROM repos r ORDER BY r.slug ASC LIMIT ? OFFSET ?`, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var dto repoDTO
			if err := rows.Scan(&dto.Slug, &dto.RootPath, &dto.LastIngestedSHA, &dto.CreatedAt, &dto.UpdatedAt, &dto.NodeCount); err != nil {
				return err
			}
			resp.Items = append(resp.Items, dto)
		}
		return rows.Err()
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) handleNodes(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	layer, hasLayer, err := parseLayerParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status, hasStatus, err := parseStatusParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	repo := r.URL.Query().Get("repo")

	clauses := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if hasLayer {
		clauses = append(clauses, "layer = ?")
		args = append(args, layer)
	}
	if kind != "" {
		clauses = append(clauses, "kind = ?")
		args = append(args, kind)
	}
	if hasStatus {
		clauses = append(clauses, "status = ?")
		args = append(args, status)
	}
	if repo != "" {
		clauses, args = repoClause(clauses, args, repo)
	}
	where := whereClause(clauses)

	resp := nodesResponse{Items: make([]nodeDTO, 0), Limit: limit, Offset: offset}
	err = withReadTx(r.Context(), s.db, func(q queryer) error {
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM nodes`+where, args...).Scan(&resp.Total); err != nil {
			return err
		}
		queryArgs := append(append([]any{}, args...), limit, offset)
		rows, err := q.QueryContext(r.Context(), `SELECT `+nodeColumns+` FROM nodes`+where+` ORDER BY updated_at DESC, id ASC LIMIT ? OFFSET ?`, queryArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			n, err := scanNodeRow(rows)
			if err != nil {
				return err
			}
			resp.Items = append(resp.Items, n)
		}
		return rows.Err()
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) handleEdges(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	layer, hasLayer, err := parseLayerParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	relation := strings.TrimSpace(r.URL.Query().Get("relation"))
	fromID := strings.TrimSpace(r.URL.Query().Get("from_id"))
	toID := strings.TrimSpace(r.URL.Query().Get("to_id"))

	clauses := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if hasLayer {
		clauses = append(clauses, "layer = ?")
		args = append(args, layer)
	}
	if relation != "" {
		clauses = append(clauses, "relation = ?")
		args = append(args, relation)
	}
	if fromID != "" {
		clauses = append(clauses, "from_id = ?")
		args = append(args, fromID)
	}
	if toID != "" {
		clauses = append(clauses, "to_id = ?")
		args = append(args, toID)
	}
	where := whereClause(clauses)

	resp := edgesResponse{Items: make([]edgeDTO, 0), Limit: limit, Offset: offset}
	err = withReadTx(r.Context(), s.db, func(q queryer) error {
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM edges`+where, args...).Scan(&resp.Total); err != nil {
			return err
		}
		queryArgs := append(append([]any{}, args...), limit, offset)
		rows, err := q.QueryContext(r.Context(), `SELECT `+edgeColumns+` FROM edges`+where+` ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?`, queryArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			e, err := scanEdgeRow(rows)
			if err != nil {
				return err
			}
			resp.Items = append(resp.Items, e)
		}
		return rows.Err()
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) handleNode(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing id")
		return
	}
	resp := nodeResponse{Outgoing: make([]outgoingItem, 0), Incoming: make([]incomingItem, 0)}
	found := false
	// I1: the read transaction is fully closed before query.Impact runs, because
	// store.Open caps the pool at one connection (holding a tx would deadlock).
	err := withReadTx(r.Context(), s.db, func(q queryer) error {
		node, ok, err := getNodeDTO(r.Context(), q, id)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		found = true
		resp.Node = node

		outEdges, err := queryEdges(r.Context(), q, "from_id", id)
		if err != nil {
			return err
		}
		for _, e := range outEdges {
			target, ok, err := getNodeDTO(r.Context(), q, e.ToID)
			if err != nil {
				return err
			}
			if ok {
				resp.Outgoing = append(resp.Outgoing, outgoingItem{Edge: e, Target: target})
			}
		}

		inEdges, err := queryEdges(r.Context(), q, "to_id", id)
		if err != nil {
			return err
		}
		for _, e := range inEdges {
			source, ok, err := getNodeDTO(r.Context(), q, e.FromID)
			if err != nil {
				return err
			}
			if ok {
				resp.Incoming = append(resp.Incoming, incomingItem{Edge: e, Source: source})
			}
		}
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	impact, err := query.New(s.st).Impact(r.Context(), domain.RoleHuman, query.ImpactParams{Target: id})
	if err != nil {
		if errors.Is(err, query.ErrNotFound) {
			writeError(w, http.StatusNotFound, "node not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp.Impact = impact
	writeJSON(w, http.StatusOK, resp)
}

func queryEdges(ctx context.Context, q queryer, column, id string) ([]edgeDTO, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+edgeColumns+` FROM edges WHERE `+column+` = ? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]edgeDTO, 0)
	for rows.Next() {
		e, err := scanEdgeRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func getNodeDTO(ctx context.Context, q queryer, id string) (nodeDTO, bool, error) {
	row := q.QueryRowContext(ctx, `SELECT `+nodeColumns+` FROM nodes WHERE id = ?`, id)
	n, err := scanNodeRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nodeDTO{}, false, nil
	}
	if err != nil {
		return nodeDTO{}, false, err
	}
	return n, true, nil
}

func (s *server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit, err := parseLimit(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	layer, hasLayer, err := parseLayerParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status, hasStatus, err := parseStatusParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	repo := r.URL.Query().Get("repo")
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))

	includeSuperseded := false
	if v := r.URL.Query().Get("include_superseded"); v != "" {
		switch v {
		case "true":
			includeSuperseded = true
		case "false":
			includeSuperseded = false
		default:
			writeError(w, http.StatusBadRequest, "invalid include_superseded")
			return
		}
	}
	resp := searchResponse{Query: q, Items: make([]nodeDTO, 0)}
	if strings.TrimSpace(q) == "" {
		writeJSON(w, http.StatusOK, resp)
		return
	}

	// M1: with an extra layer/status filter, recall up to the shared ceiling (200)
	// and filter/trim afterwards; a very selective filter may miss matches beyond 200.
	recallLimit := limit
	if hasLayer || hasStatus {
		recallLimit = maxLimit
	}
	incSup := includeSuperseded || status == string(domain.StatusSuperseded)
	nodes, err := query.New(s.st).Recall(r.Context(), domain.RoleHuman, query.RecallParams{
		Query: q, RepoSlug: repo, Kind: kind, IncludeSuperseded: incSup, Limit: recallLimit,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, n := range nodes {
		if hasLayer && int(n.Layer) != layer {
			continue
		}
		if hasStatus && string(n.Status) != status {
			continue
		}
		resp.Items = append(resp.Items, toNodeDTO(n))
		if len(resp.Items) >= limit {
			break
		}
	}
	resp.Total = len(resp.Items)
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) handleNeedsReview(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	layer, hasLayer, err := parseLayerParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	repo := r.URL.Query().Get("repo")

	clauses := []string{"status = ?"}
	args := []any{string(domain.StatusNeedsReview)}
	if hasLayer {
		clauses = append(clauses, "layer = ?")
		args = append(args, layer)
	}
	if repo != "" {
		clauses, args = repoClause(clauses, args, repo)
	}
	where := whereClause(clauses)

	resp := needsReviewResponse{Items: make([]needsReviewDTO, 0), Limit: limit, Offset: offset}
	err = withReadTx(r.Context(), s.db, func(q queryer) error {
		if err := q.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM nodes`+where, args...).Scan(&resp.Total); err != nil {
			return err
		}
		queryArgs := append(append([]any{}, args...), limit, offset)
		rows, err := q.QueryContext(r.Context(), `SELECT `+nodeColumns+` FROM nodes`+where+` ORDER BY updated_at DESC, id ASC LIMIT ? OFFSET ?`, queryArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			n, err := scanNodeRow(rows)
			if err != nil {
				return err
			}
			resp.Items = append(resp.Items, needsReviewDTO{nodeDTO: n, CliHint: cliHint(n.ID)})
		}
		return rows.Err()
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func cliHint(id string) string {
	return fmt.Sprintf("skills-memory --role human status --id '%s' --set active", shellSingleQuote(id))
}

func shellSingleQuote(s string) string {
	return strings.ReplaceAll(s, "'", `'\''`)
}
