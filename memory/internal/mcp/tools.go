package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/ingest"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

// RegisterMemoryTools registers the role-appropriate memory tool catalog on srv.
// architect: 8 tools; reviewer: 9 (+memory_ingest); human: 10 (+memory_delete).
func RegisterMemoryTools(srv *Server, st *store.Store, q *query.Service, role domain.Role) error {
	if srv == nil {
		return errors.New("mcp: nil server")
	}
	if st == nil {
		return errors.New("mcp: nil store")
	}
	if q == nil {
		return errors.New("mcp: nil query service")
	}
	switch role {
	case domain.RoleArchitect, domain.RoleReviewer, domain.RoleHuman:
	default:
		return fmt.Errorf("%w: %q", domain.ErrForbiddenRole, role)
	}

	srv.RegisterTool(recallTool(), makeRecallHandler(q, role))
	srv.RegisterTool(impactTool(), makeImpactHandler(q, role))
	srv.RegisterTool(contextPackTool(), makeContextPackHandler(q, role))
	srv.RegisterTool(roadmapTool(), makeRoadmapHandler(q, role))
	srv.RegisterTool(reposTool(), makeReposHandler(st, role))
	srv.RegisterTool(rememberTool(role), makeRememberHandler(st, role))
	srv.RegisterTool(linkTool(role), makeLinkHandler(st, role))
	srv.RegisterTool(statusTool(), makeStatusHandler(st, role))
	if role == domain.RoleReviewer || role == domain.RoleHuman {
		srv.RegisterTool(ingestTool(), makeIngestHandler(st))
	}
	if role == domain.RoleHuman {
		srv.RegisterTool(deleteTool(), makeDeleteHandler(st, role))
	}
	return nil
}

// --- input schemas ---------------------------------------------------------

func objectSchema(properties map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp() map[string]any            { return map[string]any{"type": "string"} }
func boolProp() map[string]any           { return map[string]any{"type": "boolean"} }
func intProp() map[string]any            { return map[string]any{"type": "integer"} }
func enumProp(v []string) map[string]any { return map[string]any{"type": "string", "enum": v} }
func arrayProp(item map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func recallTool() ToolDef {
	return ToolDef{
		Name:        "memory_recall",
		Description: "Search the memory index restricted to the server role's readable layers.",
		InputSchema: objectSchema(map[string]any{
			"query": strProp(), "repo": strProp(), "kind": strProp(),
			"include_superseded": boolProp(), "limit": intProp(),
		}, []string{"query"}),
	}
}

func impactTool() ToolDef {
	return ToolDef{
		Name:        "memory_impact",
		Description: "Resolve a target and return its role-projected impact context.",
		InputSchema: objectSchema(map[string]any{"target": strProp(), "repo": strProp(), "limit": intProp()}, []string{"target"}),
	}
}

func contextPackTool() ToolDef {
	return ToolDef{
		Name:        "memory_context_pack",
		Description: "Build a compact prompt-ready context pack for the target.",
		InputSchema: objectSchema(map[string]any{"target": strProp(), "repo": strProp()}, []string{"target"}),
	}
}

func roadmapTool() ToolDef {
	return ToolDef{
		Name:        "memory_roadmap",
		Description: "List layer-3 roadmap items and dead-ends.",
		InputSchema: objectSchema(map[string]any{"repo": strProp(), "status": strProp(), "include_superseded": boolProp(), "limit": intProp()}, nil),
	}
}

func reposTool() ToolDef {
	return ToolDef{
		Name:        "memory_repos",
		Description: "List registered repositories (root_path only for human).",
		InputSchema: objectSchema(map[string]any{}, nil),
	}
}

func layer2Kinds() []string {
	return []string{"invariant", "gotcha", "runbook", "incident"}
}

func layer3Kinds() []string {
	return []string{"contract", "infra", "solution", "glossary", "dead_end", "roadmap_item"}
}

func rememberTool(role domain.Role) ToolDef {
	var kinds []string
	switch role {
	case domain.RoleArchitect:
		kinds = layer3Kinds()
	case domain.RoleReviewer:
		kinds = layer2Kinds()
	default:
		kinds = append(layer2Kinds(), layer3Kinds()...)
	}
	props := map[string]any{
		"kind": enumProp(kinds), "title": strProp(), "body": strProp(), "source": strProp(),
		"repo": strProp(), "id": strProp(), "verified_commit": strProp(),
	}
	if role != domain.RoleArchitect {
		props["applies_to"] = arrayProp(strProp())
	}
	return ToolDef{
		Name:        "memory_remember",
		Description: "Create a layer-2/3 fact (layer 1 belongs to ingest).",
		InputSchema: objectSchema(props, []string{"kind", "title", "source"}),
	}
}

func linkTool(role domain.Role) ToolDef {
	var relations []string
	switch role {
	case domain.RoleArchitect:
		relations = []string{"depends_on", "defers", "cross_repo_contract", "supersedes"}
	case domain.RoleReviewer:
		relations = []string{"applies_to", "contradicts", "supersedes"}
	default:
		relations = []string{"applies_to", "contradicts", "depends_on", "defers", "cross_repo_contract", "supersedes"}
	}
	return ToolDef{
		Name:        "memory_link",
		Description: "Create a typed edge between two existing nodes.",
		InputSchema: objectSchema(map[string]any{
			"from": strProp(), "to": strProp(), "relation": enumProp(relations),
			"source": strProp(), "note": strProp(),
		}, []string{"from", "to", "relation"}),
	}
}

func statusTool() ToolDef {
	return ToolDef{
		Name:        "memory_status",
		Description: "Transition a node status (role and layer permitting).",
		InputSchema: objectSchema(map[string]any{
			"id": strProp(), "status": enumProp([]string{"active", "needs_review", "superseded"}),
			"verified_commit": strProp(),
		}, []string{"id", "status"}),
	}
}

func ingestTool() ToolDef {
	return ToolDef{
		Name:        "memory_ingest",
		Description: "Run the deterministic layer-1 ingestor for one repo or all repos.",
		InputSchema: objectSchema(map[string]any{"repo": strProp(), "all": boolProp(), "max_commits": intProp()}, nil),
	}
}

func deleteTool() ToolDef {
	return ToolDef{
		Name:        "memory_delete",
		Description: "Delete a layer-2/3 node (human only; layer 1 is rejected).",
		InputSchema: objectSchema(map[string]any{"id": strProp()}, []string{"id"}),
	}
}

// --- argument helpers ------------------------------------------------------

func stringArg(args map[string]any, key string) (string, bool) {
	v, ok := args[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func boolArg(args map[string]any, key string) bool {
	v, ok := args[key]
	if !ok {
		return false
	}
	b, _ := v.(bool)
	return b
}

func intArg(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n)
		}
	}
	return 0
}

func stringSliceArg(args map[string]any, key string) ([]string, bool) {
	raw, ok := args[key]
	if !ok {
		return nil, false
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(arr))
	for _, v := range arr {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out, true
}

func toolError(err error) ToolResult {
	return ToolResult{IsError: true, Content: []ContentItem{{Type: "text", Text: err.Error()}}}
}

func toolOK(v any) (ToolResult, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return ToolResult{}, err
	}
	return ToolResult{Content: []ContentItem{{Type: "text", Text: string(b)}}}, nil
}

// --- handlers --------------------------------------------------------------

func makeRecallHandler(q *query.Service, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		queryStr, _ := stringArg(args, "query")
		if queryStr == "" {
			return toolError(errors.New("query is required")), nil
		}
		repo, _ := stringArg(args, "repo")
		kind, _ := stringArg(args, "kind")
		nodes, err := q.Recall(ctx, role, query.RecallParams{
			Query: queryStr, RepoSlug: repo, Kind: kind,
			IncludeSuperseded: boolArg(args, "include_superseded"), Limit: intArg(args, "limit"),
		})
		if err != nil {
			return toolError(err), nil
		}
		return toolOK(nodes)
	}
}

func makeImpactHandler(q *query.Service, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		target, _ := stringArg(args, "target")
		if target == "" {
			return toolError(errors.New("target is required")), nil
		}
		repo, _ := stringArg(args, "repo")
		res, err := q.Impact(ctx, role, query.ImpactParams{Target: target, RepoSlug: repo, Limit: intArg(args, "limit")})
		if err != nil {
			return toolError(err), nil
		}
		return toolOK(res)
	}
}

func makeContextPackHandler(q *query.Service, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		target, _ := stringArg(args, "target")
		if target == "" {
			return toolError(errors.New("target is required")), nil
		}
		repo, _ := stringArg(args, "repo")
		res, err := q.ContextPack(ctx, role, query.ContextPackParams{Target: target, RepoSlug: repo})
		if err != nil {
			return toolError(err), nil
		}
		return toolOK(res)
	}
}

func makeRoadmapHandler(q *query.Service, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		repo, _ := stringArg(args, "repo")
		status, _ := stringArg(args, "status")
		nodes, err := q.Roadmap(ctx, role, query.RoadmapParams{
			RepoSlug: repo, Status: status, IncludeSuperseded: boolArg(args, "include_superseded"), Limit: intArg(args, "limit"),
		})
		if err != nil {
			return toolError(err), nil
		}
		return toolOK(nodes)
	}
}

type repoProjection struct {
	Slug            string `json:"slug"`
	LastIngestedSHA string `json:"last_ingested_sha"`
	RootPath        string `json:"root_path,omitempty"`
}

func makeReposHandler(st *store.Store, role domain.Role) ToolHandler {
	return func(ctx context.Context, _ map[string]any) (ToolResult, error) {
		repos, err := st.ListRepos(ctx)
		if err != nil {
			return toolError(err), nil
		}
		out := make([]repoProjection, 0, len(repos))
		for _, r := range repos {
			p := repoProjection{Slug: r.Slug, LastIngestedSHA: r.LastIngestedSHA}
			if role == domain.RoleHuman {
				p.RootPath = r.RootPath
			}
			out = append(out, p)
		}
		return toolOK(out)
	}
}

func makeRememberHandler(st *store.Store, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		kindStr, _ := stringArg(args, "kind")
		title, _ := stringArg(args, "title")
		source, _ := stringArg(args, "source")
		if kindStr == "" || title == "" || source == "" {
			return toolError(errors.New("kind, title and source are required")), nil
		}
		kind := domain.NodeKind(kindStr)
		layer, err := domain.LayerForKind(kind)
		if err != nil {
			return toolError(err), nil
		}
		if layer == domain.LayerHard {
			return toolError(errors.New("remember does not apply to layer 1 (reserved to ingest)")), nil
		}
		appliesTo, hasApplies := stringSliceArg(args, "applies_to")
		if hasApplies && len(appliesTo) > 0 && layer != domain.LayerGranular {
			return toolError(errors.New("applies_to is only valid for layer-2 facts")), nil
		}

		id, _ := stringArg(args, "id")
		if id == "" {
			id = string(kind) + "-" + randomHex16()
		}
		var repoSlug *string
		if r, ok := stringArg(args, "repo"); ok && r != "" {
			repoSlug = &r
		}
		body, _ := stringArg(args, "body")
		verified, _ := stringArg(args, "verified_commit")
		node := domain.Node{
			ID: id, Layer: layer, Kind: kind, RepoSlug: repoSlug,
			Title: title, Body: body, Source: source,
			Status: domain.StatusActive, VerifiedCommit: verified,
		}
		if err := st.UpsertNodeAs(ctx, role, node); err != nil {
			return toolError(err), nil
		}
		for _, target := range appliesTo {
			if _, err := st.GetNode(ctx, target); err != nil {
				return toolError(fmt.Errorf("applies_to target %q: %w", target, err)), nil
			}
			edge := domain.Edge{FromID: id, ToID: target, Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: source}
			if err := st.UpsertEdgeAs(ctx, role, edge); err != nil {
				return toolError(err), nil
			}
		}
		return toolOK(map[string]string{"id": id})
	}
}

func makeLinkHandler(st *store.Store, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		from, _ := stringArg(args, "from")
		to, _ := stringArg(args, "to")
		relStr, _ := stringArg(args, "relation")
		if from == "" || to == "" || relStr == "" {
			return toolError(errors.New("from, to and relation are required")), nil
		}
		fromNode, err := st.GetNode(ctx, from)
		if err != nil {
			return toolError(err), nil
		}
		toNode, err := st.GetNode(ctx, to)
		if err != nil {
			return toolError(err), nil
		}
		rel := domain.EdgeRelation(relStr)
		layer, err := domain.EdgeLayerFor(rel, fromNode.Layer, toNode.Layer)
		if err != nil {
			return toolError(err), nil
		}
		source, ok := stringArg(args, "source")
		if !ok || source == "" {
			source = "mcp:" + string(role)
		}
		note, _ := stringArg(args, "note")
		edge := domain.Edge{FromID: from, ToID: to, Relation: rel, Layer: layer, Source: source, Note: note}
		if err := st.UpsertEdgeAs(ctx, role, edge); err != nil {
			return toolError(err), nil
		}
		return toolOK(edge)
	}
}

func makeStatusHandler(st *store.Store, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		id, _ := stringArg(args, "id")
		statusStr, _ := stringArg(args, "status")
		if id == "" || statusStr == "" {
			return toolError(errors.New("id and status are required")), nil
		}
		status := domain.Status(statusStr)
		if !status.Valid() {
			return toolError(fmt.Errorf("invalid status %q", statusStr)), nil
		}
		verified, _ := stringArg(args, "verified_commit")
		if err := st.UpdateNodeStatusAs(ctx, role, id, status, verified); err != nil {
			return toolError(err), nil
		}
		return toolOK(map[string]string{"id": id, "status": string(status)})
	}
}

func makeIngestHandler(st *store.Store) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		repo, _ := stringArg(args, "repo")
		_, hasAllKey := args["all"]
		all := boolArg(args, "all")
		if repo != "" && hasAllKey && all {
			return toolError(errors.New("provide exactly one of repo or all:true")), nil
		}
		if repo == "" && (!hasAllKey || !all) {
			return toolError(errors.New("provide exactly one of repo or all:true")), nil
		}
		if _, ok := args["max_commits"]; ok && intArg(args, "max_commits") < 0 {
			return toolError(errors.New("max_commits must be >= 0")), nil
		}
		opts := ingest.Options{MaxCommits: intArg(args, "max_commits")}
		if all {
			results, err := ingest.IngestAll(ctx, st, opts)
			if err != nil {
				return toolError(err), nil
			}
			return toolOK(results)
		}
		res, err := ingest.IngestRepo(ctx, st, repo, opts)
		if err != nil {
			return toolError(err), nil
		}
		return toolOK(res)
	}
}

func makeDeleteHandler(st *store.Store, role domain.Role) ToolHandler {
	return func(ctx context.Context, args map[string]any) (ToolResult, error) {
		id, _ := stringArg(args, "id")
		if id == "" {
			return toolError(errors.New("id is required")), nil
		}
		node, err := st.GetNode(ctx, id)
		if err != nil {
			return toolError(err), nil
		}
		if err := st.DeleteNodeAs(ctx, role, node.Layer, id); err != nil {
			return toolError(err), nil
		}
		return toolOK(map[string]string{"deleted": id})
	}
}

func randomHex16() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%016x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
