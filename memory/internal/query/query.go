// Package query implements role-projected read services over the memory store.
// architect sees only layer 3; reviewer/human see layers 1-3 with a highlighted
// "Invariantes de Capa 2" block (I2).
package query

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

// ErrNotFound is returned when an impact/context target cannot be resolved.
var ErrNotFound = errors.New("query: target not found")

// Service exposes the role-projected read model.
type Service struct {
	st *store.Store
}

// New builds a query service over st.
func New(st *store.Store) *Service { return &Service{st: st} }

// RecallParams configures Recall.
type RecallParams struct {
	Query             string
	RepoSlug          string
	Kind              string
	IncludeSuperseded bool
	Limit             int
}

// Recall runs an FTS5 search restricted to the role's readable layers.
func (s *Service) Recall(ctx context.Context, role domain.Role, p RecallParams) ([]domain.Node, error) {
	if err := validRole(role); err != nil {
		return nil, err
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 20
	}
	return s.st.SearchFTS(ctx, p.Query, allowedLayers(role), p.RepoSlug, p.Kind, p.IncludeSuperseded, limit)
}

// ImpactParams configures Impact.
type ImpactParams struct {
	Target   string
	RepoSlug string
	Limit    int
}

// Layer1View is the hard, deterministic layer.
type Layer1View struct {
	Commits []domain.Node `json:"commits"`
	Docs    []domain.Node `json:"docs"`
}

// Layer2View is the soft layer, categorised and flagged.
type Layer2View struct {
	Invariants       []domain.Node `json:"invariants"`
	Gotchas          []domain.Node `json:"gotchas"`
	Runbooks         []domain.Node `json:"runbooks"`
	Incidents        []domain.Node `json:"incidents"`
	NeedsReviewCount int           `json:"needs_review_count"`
}

// Layer3View is the macro layer.
type Layer3View struct {
	Nodes []domain.Node `json:"nodes"`
	Edges []domain.Edge `json:"edges"`
}

// ImpactResult is the role-projected impact view.
type ImpactResult struct {
	Target *domain.Node `json:"target,omitempty"`
	Layer1 *Layer1View  `json:"layer1,omitempty"`
	Layer2 *Layer2View  `json:"layer2,omitempty"`
	Layer3 Layer3View   `json:"layer3"`
}

// Impact resolves a target and returns the role-projected neighbourhood.
func (s *Service) Impact(ctx context.Context, role domain.Role, p ImpactParams) (ImpactResult, error) {
	if err := validRole(role); err != nil {
		return ImpactResult{}, err
	}
	target, err := s.resolveTarget(ctx, p.Target, p.RepoSlug)
	if err != nil {
		return ImpactResult{}, err
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 10
	}
	if role == domain.RoleArchitect {
		return s.architectImpact(ctx, target, limit)
	}
	return s.fullImpact(ctx, target, limit)
}

// ContextPackParams configures ContextPack.
type ContextPackParams struct {
	Target   string
	RepoSlug string
}

// ContextPackResult is the compact prompt-ready bundle.
type ContextPackResult struct {
	Role           domain.Role   `json:"role"`
	Target         *domain.Node  `json:"target,omitempty"`
	Invariants     []domain.Node `json:"invariants,omitempty"`
	Gotchas        []domain.Node `json:"gotchas,omitempty"`
	RelatedDocs    []domain.Node `json:"related_docs,omitempty"`
	Contracts      []domain.Node `json:"contracts,omitempty"`
	CrossRepoEdges []domain.Edge `json:"cross_repo_edges,omitempty"`
	Text           string        `json:"text"`
}

// ContextPack builds a compact, deterministic prompt bundle.
func (s *Service) ContextPack(ctx context.Context, role domain.Role, p ContextPackParams) (ContextPackResult, error) {
	if err := validRole(role); err != nil {
		return ContextPackResult{}, err
	}
	target, err := s.resolveTarget(ctx, p.Target, p.RepoSlug)
	if err != nil {
		return ContextPackResult{}, err
	}
	repoSlug := ""
	if target.RepoSlug != nil {
		repoSlug = *target.RepoSlug
	}

	if role == domain.RoleArchitect {
		l3 := Layer3View{}
		if target.Layer == domain.LayerMacro {
			l3, err = s.layer3Context(ctx, repoSlug, target.ID, 0)
			if err != nil {
				return ContextPackResult{}, err
			}
			t := target
			return ContextPackResult{Role: role, Target: &t, Contracts: l3.Nodes, CrossRepoEdges: l3.Edges, Text: architectText(l3)}, nil
		}
		if repoSlug != "" {
			l3, err = s.layer3Context(ctx, repoSlug, "", 0)
			if err != nil {
				return ContextPackResult{}, err
			}
		}
		return ContextPackResult{Role: role, Contracts: l3.Nodes, CrossRepoEdges: l3.Edges, Text: architectText(l3)}, nil
	}

	l2, err := s.layer2ForTarget(ctx, target, 0)
	if err != nil {
		return ContextPackResult{}, err
	}
	docs, err := s.relatedDocs(ctx, target, 0)
	if err != nil {
		return ContextPackResult{}, err
	}
	l3, err := s.layer3Context(ctx, repoSlug, "", 0)
	if err != nil {
		return ContextPackResult{}, err
	}
	res := ContextPackResult{
		Role:           role,
		Target:         &target,
		Invariants:     l2.Invariants,
		Gotchas:        l2.Gotchas,
		RelatedDocs:    docs,
		Contracts:      l3.Nodes,
		CrossRepoEdges: l3.Edges,
	}
	res.Text = reviewerText(res)
	return res, nil
}

// RoadmapParams configures Roadmap.
type RoadmapParams struct {
	RepoSlug          string
	Status            string
	IncludeSuperseded bool
	Limit             int
}

// Roadmap lists layer-3 roadmap_item/dead_end nodes.
func (s *Service) Roadmap(ctx context.Context, role domain.Role, p RoadmapParams) ([]domain.Node, error) {
	if err := validRole(role); err != nil {
		return nil, err
	}
	nodes, err := s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerMacro}, p.RepoSlug,
		[]domain.NodeKind{domain.KindRoadmapItem, domain.KindDeadEnd}, p.IncludeSuperseded, 0)
	if err != nil {
		return nil, err
	}
	if p.Status != "" {
		filtered := nodes[:0]
		for _, n := range nodes {
			if string(n.Status) == p.Status {
				filtered = append(filtered, n)
			}
		}
		nodes = filtered
	}
	nodes = sortNodes(dedupNodes(nodes))
	if p.Limit > 0 && len(nodes) > p.Limit {
		nodes = nodes[:p.Limit]
	}
	return nodes, nil
}

func validRole(role domain.Role) error {
	switch role {
	case domain.RoleArchitect, domain.RoleReviewer, domain.RoleHuman:
		return nil
	default:
		return fmt.Errorf("%w: %q", domain.ErrForbiddenRole, role)
	}
}

func allowedLayers(role domain.Role) []domain.Layer {
	if role == domain.RoleArchitect {
		return []domain.Layer{domain.LayerMacro}
	}
	return []domain.Layer{domain.LayerHard, domain.LayerGranular, domain.LayerMacro}
}

func (s *Service) resolveTarget(ctx context.Context, target, repoSlug string) (domain.Node, error) {
	if n, err := s.st.GetNode(ctx, target); err == nil {
		return n, nil
	} else if !errors.Is(err, store.ErrNodeNotFound) {
		return domain.Node{}, err
	}
	if repoSlug != "" {
		if n, err := s.st.GetNode(ctx, "file:"+repoSlug+":"+target); err == nil {
			return n, nil
		} else if !errors.Is(err, store.ErrNodeNotFound) {
			return domain.Node{}, err
		}
	}
	if n, err := s.st.GetNode(ctx, "repo:"+target); err == nil {
		return n, nil
	} else if !errors.Is(err, store.ErrNodeNotFound) {
		return domain.Node{}, err
	}
	return domain.Node{}, ErrNotFound
}

func (s *Service) architectImpact(ctx context.Context, target domain.Node, limit int) (ImpactResult, error) {
	res := ImpactResult{}
	repoSlug := ""
	if target.RepoSlug != nil {
		repoSlug = *target.RepoSlug
	}
	if target.Layer == domain.LayerMacro {
		t := target
		res.Target = &t
		l3, err := s.layer3Context(ctx, repoSlug, target.ID, limit)
		if err != nil {
			return res, err
		}
		res.Layer3 = l3
		return res, nil
	}
	// L1/L2 target: expose only the layer-3 context of its repo, never the target.
	if repoSlug == "" {
		return res, nil
	}
	l3, err := s.layer3Context(ctx, repoSlug, "", limit)
	if err != nil {
		return res, err
	}
	res.Layer3 = l3
	return res, nil
}

func (s *Service) fullImpact(ctx context.Context, target domain.Node, limit int) (ImpactResult, error) {
	t := target
	res := ImpactResult{Target: &t}
	repoSlug := ""
	if target.RepoSlug != nil {
		repoSlug = *target.RepoSlug
	}
	commits, err := s.recentCommits(ctx, target, limit)
	if err != nil {
		return res, err
	}
	docs, err := s.relatedDocs(ctx, target, limit)
	if err != nil {
		return res, err
	}
	l2, err := s.layer2ForTarget(ctx, target, limit)
	if err != nil {
		return res, err
	}
	l3, err := s.layer3Context(ctx, repoSlug, "", limit)
	if err != nil {
		return res, err
	}
	res.Layer1 = &Layer1View{Commits: commits, Docs: docs}
	res.Layer2 = &l2
	res.Layer3 = l3
	return res, nil
}

func (s *Service) recentCommits(ctx context.Context, target domain.Node, limit int) ([]domain.Node, error) {
	var nodes []domain.Node
	switch target.Kind {
	case domain.KindCommit:
		return []domain.Node{target}, nil
	case domain.KindFile:
		edges, err := s.st.ListEdgesByTarget(ctx, target.ID, []domain.EdgeRelation{domain.RelTouches})
		if err != nil {
			return nil, err
		}
		nodes, err = s.nodesForIDs(ctx, edgeSources(edges))
		if err != nil {
			return nil, err
		}
	case domain.KindADR, domain.KindPDR:
		edges, err := s.st.ListEdgesByTarget(ctx, target.ID, []domain.EdgeRelation{domain.RelImplements})
		if err != nil {
			return nil, err
		}
		nodes, err = s.nodesForIDs(ctx, edgeSources(edges))
		if err != nil {
			return nil, err
		}
	default:
		if target.RepoSlug != nil {
			var err error
			nodes, err = s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerHard}, *target.RepoSlug, []domain.NodeKind{domain.KindCommit}, false, 0)
			if err != nil {
				return nil, err
			}
		}
	}
	sortNodesNewestFirst(nodes)
	if limit > 0 && len(nodes) > limit {
		nodes = nodes[:limit]
	}
	return nodes, nil
}

func (s *Service) relatedDocs(ctx context.Context, target domain.Node, limit int) ([]domain.Node, error) {
	var docs []domain.Node
	if target.Kind == domain.KindFile {
		// M4: for a file, only link ADRs/PDRs through commits that touched it
		// (touches -> commit -> implements -> adr/pdr) plus docs linked directly to
		// the file node. Unrelated repo docs must not leak into the file context.
		touches, err := s.st.ListEdgesByTarget(ctx, target.ID, []domain.EdgeRelation{domain.RelTouches})
		if err != nil {
			return nil, err
		}
		for _, te := range touches {
			impls, err := s.st.ListEdgesBySource(ctx, te.FromID, []domain.EdgeRelation{domain.RelImplements})
			if err != nil {
				return nil, err
			}
			for _, ie := range impls {
				if n, err := s.st.GetNode(ctx, ie.ToID); err == nil && (n.Kind == domain.KindADR || n.Kind == domain.KindPDR) {
					docs = append(docs, n)
				}
			}
		}
	} else if target.RepoSlug != nil {
		d, err := s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerHard}, *target.RepoSlug,
			[]domain.NodeKind{domain.KindADR, domain.KindPDR}, false, 0)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d...)
	}
	edges, err := s.st.ListEdgesForNode(ctx, target.ID)
	if err != nil {
		return nil, err
	}
	for _, e := range edges {
		other := e.ToID
		if other == target.ID {
			other = e.FromID
		}
		if n, err := s.st.GetNode(ctx, other); err == nil && (n.Kind == domain.KindADR || n.Kind == domain.KindPDR) {
			docs = append(docs, n)
		}
	}
	docs = sortNodes(dedupNodes(docs))
	if limit > 0 && len(docs) > limit {
		docs = docs[:limit]
	}
	return docs, nil
}

func (s *Service) layer2ForTarget(ctx context.Context, target domain.Node, limit int) (Layer2View, error) {
	var nodes []domain.Node
	switch {
	case target.Kind == domain.KindRepo && target.RepoSlug != nil:
		var err error
		nodes, err = s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerGranular}, *target.RepoSlug, nil, false, 0)
		if err != nil {
			return Layer2View{}, err
		}
	case target.Layer == domain.LayerHard:
		edges, err := s.st.ListEdgesByTarget(ctx, target.ID, []domain.EdgeRelation{domain.RelAppliesTo})
		if err != nil {
			return Layer2View{}, err
		}
		nodes, err = s.nodesForIDs(ctx, edgeSources(edges))
		if err != nil {
			return Layer2View{}, err
		}
	case target.Layer == domain.LayerGranular:
		nodes = append(nodes, target)
		neigh, err := s.layer2Neighbors(ctx, target.ID)
		if err != nil {
			return Layer2View{}, err
		}
		nodes = append(nodes, neigh...)
	default: // layer 3
		if target.RepoSlug != nil {
			var err error
			nodes, err = s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerGranular}, *target.RepoSlug, nil, false, 0)
			if err != nil {
				return Layer2View{}, err
			}
		}
	}
	nodes = sortNodes(dedupNodes(nodes))
	if limit > 0 && len(nodes) > limit {
		nodes = nodes[:limit]
	}
	return classifyLayer2(nodes), nil
}

func (s *Service) layer2Neighbors(ctx context.Context, nodeID string) ([]domain.Node, error) {
	edges, err := s.st.ListEdgesForNode(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	var out []domain.Node
	for _, e := range edges {
		if e.Layer != domain.LayerGranular {
			continue
		}
		other := e.ToID
		if other == nodeID {
			other = e.FromID
		}
		if n, err := s.st.GetNode(ctx, other); err == nil && n.Layer == domain.LayerGranular {
			out = append(out, n)
		}
	}
	return out, nil
}

func (s *Service) layer3Context(ctx context.Context, repoSlug, targetID string, limit int) (Layer3View, error) {
	var nodes []domain.Node
	if repoSlug != "" {
		n, err := s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerMacro}, repoSlug, nil, false, 0)
		if err != nil {
			return Layer3View{}, err
		}
		nodes = append(nodes, n...)
	} else {
		n, err := s.st.ListNodesByFilter(ctx, []domain.Layer{domain.LayerMacro}, "", nil, false, 0)
		if err != nil {
			return Layer3View{}, err
		}
		nodes = append(nodes, n...)
	}
	if targetID != "" {
		if n, err := s.st.GetNode(ctx, targetID); err == nil && n.Layer == domain.LayerMacro {
			nodes = append(nodes, n)
		}
		edges, err := s.st.ListEdgesForNode(ctx, targetID)
		if err != nil {
			return Layer3View{}, err
		}
		for _, e := range edges {
			if e.Layer != domain.LayerMacro {
				continue
			}
			other := e.ToID
			if other == targetID {
				other = e.FromID
			}
			if n, err := s.st.GetNode(ctx, other); err == nil && n.Layer == domain.LayerMacro {
				nodes = append(nodes, n)
			}
		}
	}
	nodes = sortNodes(dedupNodes(nodes))
	if limit > 0 && len(nodes) > limit {
		nodes = nodes[:limit]
	}
	var edges []domain.Edge
	for _, n := range nodes {
		ne, err := s.st.ListEdgesForNode(ctx, n.ID)
		if err != nil {
			return Layer3View{}, err
		}
		for _, e := range ne {
			if e.Layer == domain.LayerMacro {
				edges = append(edges, e)
			}
		}
	}
	return Layer3View{Nodes: nodes, Edges: sortEdges(dedupEdges(edges))}, nil
}

func (s *Service) nodesForIDs(ctx context.Context, ids []string) ([]domain.Node, error) {
	var out []domain.Node
	for _, id := range ids {
		n, err := s.st.GetNode(ctx, id)
		if errors.Is(err, store.ErrNodeNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func classifyLayer2(nodes []domain.Node) Layer2View {
	view := Layer2View{}
	for _, n := range nodes {
		if n.Status == domain.StatusNeedsReview {
			view.NeedsReviewCount++
		}
		switch n.Kind {
		case domain.KindInvariant:
			view.Invariants = append(view.Invariants, n)
		case domain.KindGotcha:
			view.Gotchas = append(view.Gotchas, n)
		case domain.KindRunbook:
			view.Runbooks = append(view.Runbooks, n)
		case domain.KindIncident:
			view.Incidents = append(view.Incidents, n)
		}
	}
	return view
}

func edgeSources(edges []domain.Edge) []string {
	out := make([]string, 0, len(edges))
	for _, e := range edges {
		out = append(out, e.FromID)
	}
	return out
}

func sortNodes(nodes []domain.Node) []domain.Node {
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	return nodes
}

func sortNodesNewestFirst(nodes []domain.Node) {
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].CreatedAt != nodes[j].CreatedAt {
			return nodes[i].CreatedAt > nodes[j].CreatedAt
		}
		return nodes[i].ID > nodes[j].ID
	})
}

func sortEdges(edges []domain.Edge) []domain.Edge {
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })
	return edges
}

func dedupNodes(nodes []domain.Node) []domain.Node {
	seen := make(map[string]struct{}, len(nodes))
	out := nodes[:0]
	for _, n := range nodes {
		if _, ok := seen[n.ID]; ok {
			continue
		}
		seen[n.ID] = struct{}{}
		out = append(out, n)
	}
	return out
}

func dedupEdges(edges []domain.Edge) []domain.Edge {
	seen := make(map[int64]struct{}, len(edges))
	out := edges[:0]
	for _, e := range edges {
		if _, ok := seen[e.ID]; ok {
			continue
		}
		seen[e.ID] = struct{}{}
		out = append(out, e)
	}
	return out
}

func architectText(l3 Layer3View) string {
	var b strings.Builder
	b.WriteString("## Contexto Capa 3\n")
	if len(l3.Nodes) == 0 {
		b.WriteString("(sin nodos de Capa 3)\n")
	}
	for _, n := range l3.Nodes {
		fmt.Fprintf(&b, "- %s [%s] %s\n", n.ID, n.Kind, n.Title)
	}
	return b.String()
}

func reviewerText(res ContextPackResult) string {
	var b strings.Builder
	b.WriteString("## Invariantes de Capa 2\n")
	writeNodeList(&b, res.Invariants)
	b.WriteString("## Gotchas de Capa 2\n")
	writeNodeList(&b, res.Gotchas)
	b.WriteString("## Docs relacionados\n")
	writeNodeList(&b, res.RelatedDocs)
	b.WriteString("## Contratos de Capa 3\n")
	writeNodeList(&b, res.Contracts)
	return b.String()
}

func writeNodeList(b *strings.Builder, nodes []domain.Node) {
	if len(nodes) == 0 {
		b.WriteString("(vacio)\n")
		return
	}
	for _, n := range nodes {
		flag := ""
		if n.Status == domain.StatusNeedsReview {
			flag = " [needs_review]"
		}
		fmt.Fprintf(b, "- %s%s: %s\n", n.ID, flag, n.Title)
	}
}
