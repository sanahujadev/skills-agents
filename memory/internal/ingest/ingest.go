// Package ingest implements the deterministic Layer-1 ingestor: incremental Git
// commit/file graph, docs/sprints metadata parsing and ancestry-based drift detection.
package ingest

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
)

const defaultMaxCommits = 500

// Options tunes one ingestion run.
type Options struct {
	MaxCommits int // default 500 when <= 0
}

// Result reports what one ingestion run did.
type Result struct {
	RepoSlug         string
	CommitsProcessed int
	FilesTouched     int
	DocsParsed       int
	DriftMarked      int
	Rebased          bool
	Incomplete       bool
	LastIngestedSHA  string
	HeadSHA          string
}

// IngestRepo incrementally ingests one registered repository.
//
// C1: when MaxCommits truncates the range, last_ingested_sha advances to the last
// processed commit (never HEAD). C2: a non-ancestor last_ingested_sha triggers a full
// re-ingestion with commit-node cleanup. M1: writes are event-consistent (the cursor
// advances only after a successful run).
func IngestRepo(ctx context.Context, st *store.Store, slug string, opts Options) (Result, error) {
	maxCommits := opts.MaxCommits
	if maxCommits <= 0 {
		maxCommits = defaultMaxCommits
	}

	repo, err := st.GetRepo(ctx, slug)
	if err != nil {
		return Result{}, err
	}

	head, ok, err := headSHA(ctx, repo.RootPath)
	if err != nil {
		return Result{}, err
	}
	if !ok {
		// A3: an initialised repo with no commits is a clean no-op, not an error.
		return Result{RepoSlug: slug}, nil
	}

	res := Result{RepoSlug: slug, HeadSHA: head}

	// M5: no-op when HEAD is unchanged (commits and docs included).
	if repo.LastIngestedSHA == head {
		res.LastIngestedSHA = repo.LastIngestedSHA
		return res, nil
	}

	revRange := head
	rebased := false
	if repo.LastIngestedSHA != "" {
		if mergeBaseIsAncestor(ctx, repo.RootPath, repo.LastIngestedSHA, head) {
			revRange = repo.LastIngestedSHA + ".." + head
		} else {
			// C2: rewritten history -> drop commit nodes (keep soft layers) and re-ingest.
			rebased = true
			if err := st.DeleteLayer1CommitsForRepo(ctx, slug); err != nil {
				return res, err
			}
		}
	}
	res.Rebased = rebased

	all, err := revList(ctx, repo.RootPath, revRange)
	if err != nil {
		return res, err
	}
	if len(all) == 0 {
		if rebased {
			if err := st.UpdateRepoLastIngestedSHA(ctx, slug, head); err != nil {
				return res, err
			}
			res.LastIngestedSHA = head
		} else {
			res.LastIngestedSHA = repo.LastIngestedSHA
		}
		return res, nil
	}

	// C1: slice the chronological rev-list, never git log --reverse -n.
	maxSHAs := all
	if len(all) > maxCommits {
		maxSHAs = all[:maxCommits]
		res.Incomplete = true
	}
	lastProcessed := maxSHAs[len(maxSHAs)-1]

	for _, sha := range maxSHAs {
		filesTouched, driftMarked, err := ingestCommit(ctx, st, repo.RootPath, slug, sha, head)
		if err != nil {
			return res, err
		}
		res.CommitsProcessed++
		res.FilesTouched += filesTouched
		res.DriftMarked += driftMarked
	}

	// Docs are read from HEAD, not the working tree (A2).
	docsParsed, err := parseDocs(ctx, st, slug, repo.RootPath)
	if err != nil {
		return res, err
	}
	res.DocsParsed = docsParsed

	if err := st.UpdateRepoLastIngestedSHA(ctx, slug, lastProcessed); err != nil {
		return res, err
	}
	res.LastIngestedSHA = lastProcessed
	return res, nil
}

// IngestAll ingests every registered repository in slug order.
func IngestAll(ctx context.Context, st *store.Store, opts Options) ([]Result, error) {
	repos, err := st.ListRepos(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(repos))
	for _, repo := range repos {
		res, err := IngestRepo(ctx, st, repo.Slug, opts)
		if err != nil {
			return results, err
		}
		results = append(results, res)
	}
	return results, nil
}

func ingestCommit(ctx context.Context, st *store.Store, root, slug, sha, head string) (int, int, error) {
	subject, body, err := commitMeta(ctx, root, sha)
	if err != nil {
		return 0, 0, err
	}
	commitID := "commit:" + slug + ":" + shortSHA(sha)
	commitNode := domain.Node{
		ID:             commitID,
		Layer:          domain.LayerHard,
		Kind:           domain.KindCommit,
		RepoSlug:       &slug,
		Title:          subject,
		Body:           truncate(subject, 240),
		Source:         "git:" + sha,
		Status:         domain.StatusActive,
		VerifiedCommit: "",
	}
	if err := st.UpsertNodeAs(ctx, domain.RoleIngestor, commitNode); err != nil {
		return 0, 0, err
	}
	if err := ingestImplements(ctx, st, slug, sha, commitID, body); err != nil {
		return 0, 0, err
	}

	entries, err := nameStatusFor(ctx, root, sha)
	if err != nil {
		return 0, 0, err
	}
	drift := 0
	for _, e := range entries {
		switch {
		case strings.HasPrefix(e.Status, "R") || strings.HasPrefix(e.Status, "C"):
			newID := fileID(slug, e.New)
			if err := upsertFile(ctx, st, slug, e.New, sha); err != nil {
				return 0, 0, err
			}
			if err := st.UpsertEdge(ctx, domain.Edge{FromID: commitID, ToID: newID, Relation: domain.RelTouches, Layer: domain.LayerHard, Source: "git:" + sha}); err != nil {
				return 0, 0, err
			}
			if strings.HasPrefix(e.Status, "R") {
				oldID := fileID(slug, e.Old)
				nodes, err := st.ListLayer2NodesApplyingTo(ctx, oldID)
				if err != nil {
					return 0, 0, err
				}
				for _, n := range nodes {
					if err := st.UpsertEdge(ctx, domain.Edge{FromID: n.ID, ToID: newID, Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: "git:" + sha}); err != nil {
						return 0, 0, err
					}
					// Pure migration: the old applies_to must not survive (A2 no-op safe).
					if err := st.DeleteEdge(ctx, n.ID, oldID, domain.RelAppliesTo); err != nil {
						return 0, 0, err
					}
					if n.Status == domain.StatusActive {
						if err := st.UpdateNodeStatus(ctx, n.ID, domain.StatusNeedsReview, n.VerifiedCommit); err != nil {
							return 0, 0, err
						}
						drift++
					}
				}
			}
		case strings.HasPrefix(e.Status, "D"):
			fid := fileID(slug, e.New)
			if err := upsertFile(ctx, st, slug, e.New, sha); err != nil {
				return 0, 0, err
			}
			if err := st.UpsertEdge(ctx, domain.Edge{FromID: commitID, ToID: fid, Relation: domain.RelTouches, Layer: domain.LayerHard, Source: "git:" + sha}); err != nil {
				return 0, 0, err
			}
			marked, err := markAllActiveNeedsReview(ctx, st, fid)
			if err != nil {
				return 0, 0, err
			}
			drift += marked
		default: // A, M, T
			fid := fileID(slug, e.New)
			if err := upsertFile(ctx, st, slug, e.New, sha); err != nil {
				return 0, 0, err
			}
			if err := st.UpsertEdge(ctx, domain.Edge{FromID: commitID, ToID: fid, Relation: domain.RelTouches, Layer: domain.LayerHard, Source: "git:" + sha}); err != nil {
				return 0, 0, err
			}
			marked, err := markDrift(ctx, st, root, fid, sha, head)
			if err != nil {
				return 0, 0, err
			}
			drift += marked
		}
	}
	return len(entries), drift, nil
}

func upsertFile(ctx context.Context, st *store.Store, slug, path, sha string) error {
	// M3: deleted paths still get a detached file anchor so applies_to edges can point
	// at a stable node; the file node itself stays active (only soft facts are graded).
	node := domain.Node{
		ID:             fileID(slug, path),
		Layer:          domain.LayerHard,
		Kind:           domain.KindFile,
		RepoSlug:       &slug,
		Title:          path,
		Body:           "",
		Source:         "git:" + sha,
		Status:         domain.StatusActive,
		VerifiedCommit: "",
	}
	return st.UpsertNodeAs(ctx, domain.RoleIngestor, node)
}

// markDrift applies C3 to the active layer-2 facts applying to fileID.
func markDrift(ctx context.Context, st *store.Store, root, fileID, touchingSHA, headSHA string) (int, error) {
	nodes, err := st.ListLayer2NodesApplyingTo(ctx, fileID)
	if err != nil {
		return 0, err
	}
	marked := 0
	for _, n := range nodes {
		if n.Status != domain.StatusActive {
			continue
		}
		if !isCommitAfter(ctx, root, n.VerifiedCommit, touchingSHA, headSHA) {
			continue
		}
		if err := st.UpdateNodeStatus(ctx, n.ID, domain.StatusNeedsReview, n.VerifiedCommit); err != nil {
			return marked, err
		}
		marked++
	}
	return marked, nil
}

func markAllActiveNeedsReview(ctx context.Context, st *store.Store, targetNodeID string) (int, error) {
	nodes, err := st.ListLayer2NodesApplyingTo(ctx, targetNodeID)
	if err != nil {
		return 0, err
	}
	marked := 0
	for _, n := range nodes {
		if n.Status != domain.StatusActive {
			continue
		}
		if err := st.UpdateNodeStatus(ctx, n.ID, domain.StatusNeedsReview, n.VerifiedCommit); err != nil {
			return marked, err
		}
		marked++
	}
	return marked, nil
}

// isCommitAfter implements C3: a fact verified at V must go needs_review when a
// touching commit is strictly after V, or V is unreachable (conservative).
func isCommitAfter(ctx context.Context, root, verifiedCommit, touchingCommit, headSHA string) bool {
	if verifiedCommit == "" {
		return true
	}
	if verifiedCommit == touchingCommit {
		return false
	}
	if !mergeBaseIsAncestor(ctx, root, verifiedCommit, headSHA) {
		return true
	}
	return mergeBaseIsAncestor(ctx, root, verifiedCommit, touchingCommit)
}

var (
	implementsRe = regexp.MustCompile(`(?i)implements:[^\n]*`)
	pdrRefRe     = regexp.MustCompile(`(?i)pdr-([0-9]{3})`)
	adrRefRe     = regexp.MustCompile(`(?i)adr-([0-9]{3})`)
)

func ingestImplements(ctx context.Context, st *store.Store, slug, sha, commitID, body string) error {
	for _, line := range implementsRe.FindAllString(body, -1) {
		for _, ref := range pdrRefRe.FindAllStringSubmatch(line, -1) {
			if err := ensurePlaceholder(ctx, st, slug, domain.KindPDR, ref[1], "git:"+sha); err != nil {
				return err
			}
			if err := linkImplements(ctx, st, commitID, domain.KindPDR, slug, ref[1], sha); err != nil {
				return err
			}
		}
		for _, ref := range adrRefRe.FindAllStringSubmatch(line, -1) {
			if err := ensurePlaceholder(ctx, st, slug, domain.KindADR, ref[1], "git:"+sha); err != nil {
				return err
			}
			if err := linkImplements(ctx, st, commitID, domain.KindADR, slug, ref[1], sha); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensurePlaceholder(ctx context.Context, st *store.Store, slug string, kind domain.NodeKind, nnn, source string) error {
	id := string(kind) + ":" + slug + ":" + nnn
	if _, err := st.GetNode(ctx, id); err == nil {
		return nil
	} else if !errors.Is(err, store.ErrNodeNotFound) {
		return err
	}
	node := domain.Node{
		ID:       id,
		Layer:    domain.LayerHard,
		Kind:     kind,
		RepoSlug: &slug,
		Title:    strings.ToUpper(string(kind)) + " " + nnn,
		Body:     "",
		Source:   source,
		Status:   domain.StatusActive,
	}
	return st.UpsertNodeAs(ctx, domain.RoleIngestor, node)
}

func linkImplements(ctx context.Context, st *store.Store, commitID string, kind domain.NodeKind, slug, nnn, sha string) error {
	to := string(kind) + ":" + slug + ":" + nnn
	return st.UpsertEdge(ctx, domain.Edge{FromID: commitID, ToID: to, Relation: domain.RelImplements, Layer: domain.LayerHard, Source: "git:" + sha})
}

func fileID(slug, path string) string { return "file:" + slug + ":" + path }

func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// truncate limits s to at most max bytes without splitting a UTF-8 rune.
func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

