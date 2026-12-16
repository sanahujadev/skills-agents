package engrammigrate

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
)

const adrStateLinesLimit = 60

var (
	adrFileIDRe     = regexp.MustCompile(`(?i)^adr-(s?)(\d+)(?:[-._].*)?\.md$`)
	adrTableStateRe = regexp.MustCompile(`(?i)\|\s*(?:\*\*)?Estado(?:\*\*)?\s*\|\s*([^|]+)\|`)
	adrLineStateRe  = regexp.MustCompile(`(?i)^\s*(?:>\s*)?(?:\*\*)?Estado(?:\*\*)?\s*:\s*(.+)$`)
	citeIDRe        = regexp.MustCompile(`(?i)\b(?:ADR|PDR)-(s?)(\d+)\b`)
)

type adrDoc struct {
	relPath string
	keys    map[string]bool
}

type repoADRCorpus struct {
	repoRoot          string
	hasDir            bool
	totalADRFileCount int
	implemented       []adrDoc
	implementedPaths  []string
}

// normalizeADRState removes backticks/asterisks and trims; exact match is done
// case-insensitively against "implementado".
func normalizeADRState(raw string) string {
	s := strings.NewReplacer("`", "", "*", "").Replace(raw)
	return strings.ToLower(strings.TrimSpace(s))
}

func readADRState(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lines := 0
	for sc.Scan() {
		lines++
		if lines > adrStateLinesLimit {
			break
		}
		line := sc.Text()
		if m := adrTableStateRe.FindStringSubmatch(line); m != nil {
			return normalizeADRState(m[1]), nil
		}
		if m := adrLineStateRe.FindStringSubmatch(line); m != nil {
			return normalizeADRState(m[1]), nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", nil
}

func adrKeysFromName(base string) map[string]bool {
	m := adrFileIDRe.FindStringSubmatch(base)
	if m == nil {
		return nil
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return nil
	}
	prefix := ""
	if m[1] != "" {
		prefix = "S"
	}
	return map[string]bool{prefix + strconv.Itoa(n): true}
}

func extractCiteKeys(text string) map[string]bool {
	out := map[string]bool{}
	for _, m := range citeIDRe.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(m[2])
		if err != nil {
			continue
		}
		prefix := ""
		if m[1] != "" {
			prefix = "S"
		}
		out[prefix+strconv.Itoa(n)] = true
	}
	return out
}

// scanRepoADRCorpus walks strictly <repo_root>/docs/sprints/**/adr-*.md regular
// files. It never reads code or anything outside docs/sprints.
func scanRepoADRCorpus(repoRoot string) repoADRCorpus {
	corpus := repoADRCorpus{
		repoRoot:         repoRoot,
		implemented:      make([]adrDoc, 0),
		implementedPaths: make([]string, 0),
	}
	if strings.TrimSpace(repoRoot) == "" {
		return corpus
	}
	sprintsDir := filepath.Join(repoRoot, "docs", "sprints")
	info, err := os.Stat(sprintsDir)
	if err != nil || !info.IsDir() {
		return corpus
	}
	corpus.hasDir = true

	entries := make([]adrDoc, 0)
	_ = filepath.WalkDir(sprintsDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		name := d.Name()
		lower := strings.ToLower(name)
		if !strings.HasPrefix(lower, "adr-") || !strings.HasSuffix(lower, ".md") {
			return nil
		}
		corpus.totalADRFileCount++
		state, err := readADRState(path)
		if err != nil || state != "implementado" {
			return nil
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			rel = path
		}
		entries = append(entries, adrDoc{
			relPath: filepath.ToSlash(rel),
			keys:    adrKeysFromName(name),
		})
		return nil
	})
	sort.Slice(entries, func(i, j int) bool { return entries[i].relPath < entries[j].relPath })
	corpus.implemented = entries
	for _, e := range entries {
		corpus.implementedPaths = append(corpus.implementedPaths, e.relPath)
	}
	return corpus
}

type promotionDecision struct {
	status  domain.Status
	adrPath string
	motivo  string
}

// decidePromotion applies the deterministic needs_review -> active rule based
// exclusively on implemented ADRs under docs/sprints.
func decidePromotion(obs EngramObservation, slug string, corpora map[string]repoADRCorpus, repoRoots map[string]string) promotionDecision {
	root := ""
	if repoRoots != nil {
		root = repoRoots[slug]
	}
	if strings.TrimSpace(root) == "" {
		return promotionDecision{status: domain.StatusNeedsReview, motivo: "repo_no_local"}
	}
	corpus, ok := corpora[slug]
	if !ok || !corpus.hasDir || corpus.totalADRFileCount == 0 {
		return promotionDecision{status: domain.StatusNeedsReview, motivo: "repo_sin_adrs"}
	}

	keys := map[string]bool{}
	for _, field := range []string{obs.Title, obs.TopicKey, obs.Content} {
		for k := range extractCiteKeys(field) {
			keys[k] = true
		}
	}
	for _, doc := range corpus.implemented {
		for k := range keys {
			if doc.keys != nil && doc.keys[k] {
				return promotionDecision{
					status:  domain.StatusActive,
					adrPath: doc.relPath,
					motivo:  "matched_adr_implementado",
				}
			}
		}
	}
	return promotionDecision{status: domain.StatusNeedsReview, motivo: "sin_respaldo_adr_implementado"}
}
