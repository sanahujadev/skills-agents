package ingest

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

var (
	adrNameRe     = regexp.MustCompile(`^adr-([0-9]{3}).*\.md$`)
	pdrNameRe     = regexp.MustCompile(`^pdr-([0-9]{3}).*\.md$`)
	docTitleRe    = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	statusTableRe = regexp.MustCompile(`(?i)\|\s*\*\*Estado\*\*\s*\|\s*\x60([^\x60]+)\x60`)
	statusLineRe  = regexp.MustCompile(`(?im)^\s*>?\s*Estado:\s*\x60([^\x60]+)\x60`)
	superadoRe    = regexp.MustCompile(`(?i)superado por[^\n]*adr-([0-9]{3})`)
)

const docsRoot = "docs/sprints"

// parseDocs ingests numbered ADR/PDR metadata from the committed HEAD tree (A2).
//
// A1: only sprint documents with a numeric id (adr-NNN*/pdr-NNN*.md) enter Layer 1.
// Initiative PDRs without a number (e.g. pdr-memoria-arquitectonica-mcp.md) stay out
// of the deterministic graph; Implements: PDR-NNN/ADR-NNN trailers target the
// numbered ones.
func parseDocs(ctx context.Context, st *store.Store, slug, root string) (int, error) {
	paths, err := lsTreeHEAD(ctx, root, docsRoot)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, rel := range paths {
		base := path.Base(rel)
		var kind domain.NodeKind
		var id string
		if m := adrNameRe.FindStringSubmatch(base); m != nil {
			kind, id = domain.KindADR, m[1]
		} else if m := pdrNameRe.FindStringSubmatch(base); m != nil {
			kind, id = domain.KindPDR, m[1]
		} else {
			continue
		}

		content, err := showHEAD(ctx, root, rel)
		if err != nil {
			return count, err
		}
		title := ""
		if m := docTitleRe.FindStringSubmatch(content); m != nil {
			title = strings.TrimSpace(m[1])
		}
		status := docStatus(content)
		body := truncate(fmt.Sprintf("path=%s status=%s", rel, status), 240)
		nodeID := string(kind) + ":" + slug + ":" + id
		node := domain.Node{
			ID:       nodeID,
			Layer:    domain.LayerHard,
			Kind:     kind,
			RepoSlug: &slug,
			Title:    title,
			Body:     body,
			Source:   "doc:" + rel,
			Status:   domain.StatusActive,
		}
		if err := st.UpsertNodeAs(ctx, domain.RoleIngestor, node); err != nil {
			return count, err
		}
		count++

		if kind == domain.KindADR && strings.Contains(strings.ToLower(status), "superado") {
			if m := superadoRe.FindStringSubmatch(content); m != nil && m[1] != id {
				otherID := "adr:" + slug + ":" + m[1]
				if err := ensurePlaceholder(ctx, st, slug, domain.KindADR, m[1], "doc:placeholder"); err != nil {
					return count, err
				}
				if err := st.UpsertEdge(ctx, domain.Edge{FromID: otherID, ToID: nodeID, Relation: domain.RelSupersedes, Layer: domain.LayerHard, Source: "doc:" + rel}); err != nil {
					return count, err
				}
				// I3: soft facts attached to the now-superseded ADR need review.
				if _, err := markAllActiveNeedsReview(ctx, st, nodeID); err != nil {
					return count, err
				}
			}
		}
	}
	return count, nil
}

func docStatus(content string) string {
	if m := statusTableRe.FindStringSubmatch(content); m != nil {
		return strings.TrimSpace(m[1])
	}
	if m := statusLineRe.FindStringSubmatch(content); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}
