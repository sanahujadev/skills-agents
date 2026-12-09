// Package domain holds the typed contracts of the architectural memory:
// roles, layers, node kinds, edge relations, statuses and the permission matrix.
//
// The domain is pure: it never touches SQLite, Git or the filesystem. The store
// performs structural validation (kind/layer and relation/layer consistency) and the
// CLI/query layer enforces the user-facing role matrix. The deterministic Layer-1
// ingestor uses the internal RoleIngestor, which ParseRole deliberately rejects.
package domain

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// Role is a user-facing authorization role. RoleIngestor is internal.
type Role string

const (
	RoleArchitect Role = "architect"
	RoleReviewer  Role = "reviewer"
	RoleHuman     Role = "human"

	// RoleIngestor is the trusted, internal Layer-1 writer. It is intentionally not
	// accepted by ParseRole so it can never be supplied by a user or an LLM.
	RoleIngestor Role = "ingestor"
)

// ParseRole accepts only the three user roles. Empty, "engineer", "ingestor" and any
// unknown value are rejected with ErrForbiddenRole (C5).
func ParseRole(s string) (Role, error) {
	r := Role(strings.TrimSpace(s))
	switch r {
	case RoleArchitect, RoleReviewer, RoleHuman:
		return r, nil
	default:
		return "", ErrForbiddenRole
	}
}

var (
	ErrForbiddenRole   = errors.New("forbidden role")
	ErrInvalidLayer    = errors.New("invalid layer")
	ErrInvalidNodeKind = errors.New("invalid node kind")
	ErrInvalidNode     = errors.New("invalid node")
	ErrInvalidEdge     = errors.New("invalid edge")
)

// Layer is the architectural depth of a node or edge.
type Layer int

const (
	LayerHard     Layer = 1
	LayerGranular Layer = 2
	LayerMacro    Layer = 3
)

// Valid reports whether the layer is one of the three defined layers.
func (l Layer) Valid() bool { return l >= LayerHard && l <= LayerMacro }

// NodeKind is the typed nature of a node. Each kind belongs to exactly one layer.
type NodeKind string

const (
	KindRepo   NodeKind = "repo"
	KindFile   NodeKind = "file"
	KindCommit NodeKind = "commit"
	KindADR    NodeKind = "adr"
	KindPDR    NodeKind = "pdr"

	KindInvariant NodeKind = "invariant"
	KindGotcha    NodeKind = "gotcha"
	KindRunbook   NodeKind = "runbook"
	KindIncident  NodeKind = "incident"

	KindContract    NodeKind = "contract"
	KindInfra       NodeKind = "infra"
	KindSolution    NodeKind = "solution"
	KindGlossary    NodeKind = "glossary"
	KindDeadEnd     NodeKind = "dead_end"
	KindRoadmapItem NodeKind = "roadmap_item"
)

// LayerForKind maps a kind to its mandatory layer (M1). Unknown kinds fail closed.
func LayerForKind(k NodeKind) (Layer, error) {
	switch k {
	case KindRepo, KindFile, KindCommit, KindADR, KindPDR:
		return LayerHard, nil
	case KindInvariant, KindGotcha, KindRunbook, KindIncident:
		return LayerGranular, nil
	case KindContract, KindInfra, KindSolution, KindGlossary, KindDeadEnd, KindRoadmapItem:
		return LayerMacro, nil
	default:
		return 0, fmt.Errorf("%w: %q", ErrInvalidNodeKind, k)
	}
}

// EdgeRelation is the typed relation between two nodes.
type EdgeRelation string

const (
	RelTouches    EdgeRelation = "touches"
	RelImplements EdgeRelation = "implements"
	RelSupersedes EdgeRelation = "supersedes"

	RelAppliesTo   EdgeRelation = "applies_to"
	RelContradicts EdgeRelation = "contradicts"

	RelDependsOn         EdgeRelation = "depends_on"
	RelDefers            EdgeRelation = "defers"
	RelCrossRepoContract EdgeRelation = "cross_repo_contract"
)

// ValidateEdgeLayer enforces the relation -> layer consistency (M1). supersedes is
// allowed in every layer.
func ValidateEdgeLayer(rel EdgeRelation, layer Layer) error {
	if !layer.Valid() {
		return fmt.Errorf("%w: layer %d", ErrInvalidLayer, layer)
	}
	switch rel {
	case RelTouches, RelImplements:
		if layer == LayerHard {
			return nil
		}
	case RelAppliesTo, RelContradicts:
		if layer == LayerGranular {
			return nil
		}
	case RelDependsOn, RelDefers, RelCrossRepoContract:
		if layer == LayerMacro {
			return nil
		}
	case RelSupersedes:
		return nil
	default:
		return fmt.Errorf("%w: unknown relation %q", ErrInvalidEdge, rel)
	}
	return fmt.Errorf("%w: relation %q not allowed in layer %d", ErrInvalidEdge, rel, layer)
}

// ValidateEdgeEndpoints additionally checks that both endpoints belong to the layers
// implied by the relation (M3). supersedes requires both endpoints in the edge layer.
func ValidateEdgeEndpoints(rel EdgeRelation, layer, fromLayer, toLayer Layer) error {
	if err := ValidateEdgeLayer(rel, layer); err != nil {
		return err
	}
	switch rel {
	case RelTouches, RelImplements:
		if fromLayer != LayerHard || toLayer != LayerHard {
			return fmt.Errorf("%w: %q endpoints must be layer 1", ErrInvalidEdge, rel)
		}
	case RelAppliesTo:
		if fromLayer != LayerGranular || toLayer != LayerHard {
			return fmt.Errorf("%w: applies_to must go layer 2 -> layer 1", ErrInvalidEdge)
		}
	case RelContradicts:
		if fromLayer != LayerGranular || toLayer != LayerGranular {
			return fmt.Errorf("%w: contradicts endpoints must be layer 2", ErrInvalidEdge)
		}
	case RelDependsOn, RelDefers, RelCrossRepoContract:
		if fromLayer != LayerMacro || toLayer != LayerMacro {
			return fmt.Errorf("%w: %q endpoints must be layer 3", ErrInvalidEdge, rel)
		}
	case RelSupersedes:
		if fromLayer != layer || toLayer != layer {
			return fmt.Errorf("%w: supersedes endpoints must match the edge layer", ErrInvalidEdge)
		}
	}
	return nil
}

// EdgeLayerFor derives the edge layer from the relation and both endpoint layers.
// supersedes exists in all three layers, so the relation alone is insufficient (I3).
func EdgeLayerFor(rel EdgeRelation, fromLayer, toLayer Layer) (Layer, error) {
	var layer Layer
	switch rel {
	case RelTouches, RelImplements:
		layer = LayerHard
	case RelAppliesTo, RelContradicts:
		layer = LayerGranular
	case RelDependsOn, RelDefers, RelCrossRepoContract:
		layer = LayerMacro
	case RelSupersedes:
		if !fromLayer.Valid() || fromLayer != toLayer {
			return 0, fmt.Errorf("%w: supersedes endpoints must share a valid layer", ErrInvalidEdge)
		}
		layer = fromLayer
	default:
		return 0, fmt.Errorf("%w: unknown relation %q", ErrInvalidEdge, rel)
	}
	if err := ValidateEdgeEndpoints(rel, layer, fromLayer, toLayer); err != nil {
		return 0, err
	}
	return layer, nil
}

// Status is the lifecycle of a node.
type Status string

const (
	StatusActive      Status = "active"
	StatusNeedsReview Status = "needs_review"
	StatusSuperseded  Status = "superseded"
)

// Valid reports whether the status is one of the three defined statuses.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusNeedsReview, StatusSuperseded:
		return true
	default:
		return false
	}
}

// CanReadLayer implements the read projection: architect sees only layer 3;
// reviewer/human see layers 1..3. The internal ingestor reads layer 1.
func CanReadLayer(role Role, layer Layer) bool {
	switch role {
	case RoleArchitect:
		return layer == LayerMacro
	case RoleReviewer, RoleHuman:
		return layer.Valid()
	case RoleIngestor:
		return layer == LayerHard
	default:
		return false
	}
}

// CanWriteNode implements the write matrix. Layer 1 is reserved for the internal
// ingestor (C6): no user role can write it.
func CanWriteNode(role Role, layer Layer) error {
	switch role {
	case RoleArchitect:
		if layer == LayerMacro {
			return nil
		}
	case RoleReviewer:
		if layer == LayerGranular {
			return nil
		}
	case RoleHuman:
		if layer == LayerGranular || layer == LayerMacro {
			return nil
		}
	case RoleIngestor:
		if layer == LayerHard {
			return nil
		}
	default:
		return ErrForbiddenRole
	}
	return fmt.Errorf("%w: role %q cannot write layer %d", ErrForbiddenRole, role, layer)
}

// CanWriteEdge validates the relation/layer pair and then the role's layer write rule.
func CanWriteEdge(role Role, layer Layer, rel EdgeRelation) error {
	if err := ValidateEdgeLayer(rel, layer); err != nil {
		return err
	}
	return CanWriteNode(role, layer)
}

// CanTransitionStatus implements the lifecycle matrix (M6). The ingestor may only
// move layer 2 between active and needs_review (drift handling); user roles follow
// the reviewer/architect/human rules.
func CanTransitionStatus(role Role, layer Layer, from, to Status) error {
	if !from.Valid() || !to.Valid() {
		return fmt.Errorf("%w: invalid status transition %q -> %q", ErrInvalidNode, from, to)
	}

	var allowed bool
	switch role {
	case RoleReviewer, RoleIngestor:
		allowed = layer == LayerGranular
	case RoleArchitect:
		allowed = layer == LayerMacro
	case RoleHuman:
		allowed = layer == LayerGranular || layer == LayerMacro
	default:
		return ErrForbiddenRole
	}
	if !allowed {
		return fmt.Errorf("%w: role %q cannot transition layer %d", ErrForbiddenRole, role, layer)
	}

	switch {
	case from == StatusActive && (to == StatusNeedsReview || to == StatusSuperseded):
		return nil
	case from == StatusNeedsReview && to == StatusActive:
		return nil
	default:
		return fmt.Errorf("%w: invalid transition %q -> %q", ErrInvalidNode, from, to)
	}
}

// CanDeleteNode allows only humans to delete soft layers (2-3); the internal ingestor
// may delete layer 1 during re-ingestion.
func CanDeleteNode(role Role, layer Layer) error {
	switch role {
	case RoleHuman:
		if layer == LayerGranular || layer == LayerMacro {
			return nil
		}
	case RoleIngestor:
		if layer == LayerHard {
			return nil
		}
	default:
		return ErrForbiddenRole
	}
	return fmt.Errorf("%w: role %q cannot delete layer %d", ErrForbiddenRole, role, layer)
}

// Repo is the registered repository identity.
type Repo struct {
	Slug            string
	RootPath        string
	LastIngestedSHA string
	CreatedAt       string
	UpdatedAt       string
}

// Node is a typed memory fact. RepoSlug is nil for cross-repo layer-3 facts and for
// soft-preserved facts after a non-destructive repo removal (C6).
type Node struct {
	ID             string
	Layer          Layer
	Kind           NodeKind
	RepoSlug       *string
	Title          string
	Body           string
	Source         string
	Status         Status
	VerifiedCommit string
	CreatedAt      string
	UpdatedAt      string
}

// Edge is a typed, directed relation between two nodes.
type Edge struct {
	ID        int64
	FromID    string
	ToID      string
	Relation  EdgeRelation
	Layer     Layer
	Source    string
	Note      string
	CreatedAt string
}

// ValidateNode performs the structural validation shared by the store and callers.
// It enforces kind->layer, a non-empty source, a valid status and the layer-1 body
// budget (metadata only, max 240 chars, M2).
func ValidateNode(n Node) error {
	if strings.TrimSpace(n.ID) == "" {
		return fmt.Errorf("%w: empty id", ErrInvalidNode)
	}
	kindLayer, err := LayerForKind(n.Kind)
	if err != nil {
		return err
	}
	if !n.Layer.Valid() {
		return fmt.Errorf("%w: layer %d", ErrInvalidLayer, n.Layer)
	}
	if kindLayer != n.Layer {
		return fmt.Errorf("%w: kind %q belongs to layer %d, got layer %d", ErrInvalidNode, n.Kind, kindLayer, n.Layer)
	}
	if strings.TrimSpace(n.Source) == "" {
		return fmt.Errorf("%w: empty source", ErrInvalidNode)
	}
	if !n.Status.Valid() {
		return fmt.Errorf("%w: invalid status %q", ErrInvalidNode, n.Status)
	}
	if n.Layer == LayerHard && len(n.Body) > 240 {
		return fmt.Errorf("%w: layer 1 body must be metadata only (<= 240 chars)", ErrInvalidNode)
	}
	return nil
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9._/-]+`)

// NormalizeRepoSlug derives owner/repo (lowercase) from common Git remote URLs, or
// local/<basename> when there is no usable remote.
func NormalizeRepoSlug(remoteURL, dirName string) string {
	raw := strings.TrimSpace(remoteURL)
	if raw != "" {
		candidate := raw
		if strings.Contains(candidate, "@") && !strings.Contains(candidate, "://") {
			if i := strings.Index(candidate, ":"); i > 0 {
				candidate = "ssh://" + candidate[:i] + "/" + candidate[i+1:]
			}
		}
		if parsed, err := url.Parse(candidate); err == nil {
			p := strings.TrimPrefix(parsed.Path, "/")
			p = strings.TrimSuffix(p, ".git")
			parts := strings.Split(p, "/")
			if len(parts) >= 2 {
				owner := sanitizeSlugPart(parts[len(parts)-2])
				repo := sanitizeSlugPart(parts[len(parts)-1])
				if owner != "" && repo != "" {
					return strings.ToLower(owner + "/" + repo)
				}
			}
		}
	}
	base := strings.TrimSpace(dirName)
	base = path.Base(strings.TrimRight(base, "/"))
	if base == "" || base == "." || base == "/" {
		base = "repo"
	}
	base = sanitizeSlugPart(base)
	if base == "" {
		base = "repo"
	}
	return "local/" + strings.ToLower(base)
}

func sanitizeSlugPart(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-./")
	return s
}
