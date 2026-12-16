package engrammigrate

import (
	"regexp"
	"strings"

	"github.com/sanahujadev/skills-agents/memory/internal/portable"
)

// Scrub categories are applied in a fixed deterministic order (RE2 only).
type scrubCategory struct {
	name string
	re   *regexp.Regexp
	skip func(string) bool
}

var (
	reGitHubToken   = regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}`)
	reAWSAccessKey  = regexp.MustCompile(`AKIA[0-9A-Z]{16}`)
	reGoogleAPIKey  = regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}`)
	reBearerToken   = regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._~+/-]{20,}=*`)
	rePrivateKey    = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	reCredentialURL = regexp.MustCompile(`https?://[^\s:/@]+:[^\s/@]+@`)
	reInlineSecret  = regexp.MustCompile(`(?i)(password|passwd|secret|api[_-]?key|access[_-]?token)\s*[:=]\s*["']?[^\s"'` + "`" + `]{8,}["']?`)
	reEmail         = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
)

var scrubCategories = []scrubCategory{
	{name: "github_token", re: reGitHubToken},
	{name: "aws_access_key", re: reAWSAccessKey},
	{name: "google_api_key", re: reGoogleAPIKey},
	{name: "bearer_token", re: reBearerToken},
	{name: "private_key", re: rePrivateKey},
	{name: "credential_url", re: reCredentialURL},
	{name: "inline_secret", re: reInlineSecret},
	{name: "email", re: reEmail, skip: skipExampleEmail},
}

func skipExampleEmail(match string) bool {
	lower := strings.ToLower(match)
	return strings.HasSuffix(lower, "@example.com") || strings.HasSuffix(lower, "@example.org")
}

// ScrubText redacts best-effort secrets/PII in s, returning the cleaned text and
// per-category counts (never the literal matched values).
func ScrubText(s string) (string, []ScrubFinding) {
	cleaned := s
	findings := make([]ScrubFinding, 0)
	for _, cat := range scrubCategories {
		count := 0
		cleaned = cat.re.ReplaceAllStringFunc(cleaned, func(match string) string {
			if cat.skip != nil && cat.skip(match) {
				return match
			}
			count++
			return "[REDACTED:" + cat.name + "]"
		})
		if count > 0 {
			findings = append(findings, ScrubFinding{Category: cat.name, Count: count})
		}
	}
	return cleaned, findings
}

// ScanSnapshot scans a Snapshot JSON v1 (Title, Body, Source, Note) for scrub
// findings, returning deterministic locations and category counts.
func ScanSnapshot(snap *portable.Snapshot) []SnapshotScrubFinding {
	if snap == nil {
		return nil
	}
	findings := make([]SnapshotScrubFinding, 0)
	scan := func(location, value string) {
		_, found := ScrubText(value)
		for _, f := range found {
			findings = append(findings, SnapshotScrubFinding{
				Location: location,
				Category: f.Category,
				Count:    f.Count,
			})
		}
	}
	for _, n := range snap.Nodes {
		scan("node:"+n.ID+":title", n.Title)
		scan("node:"+n.ID+":body", n.Body)
		scan("node:"+n.ID+":source", n.Source)
	}
	for _, e := range snap.Edges {
		prefix := "edge:" + e.FromID + "->" + e.ToID + ":" + e.Relation
		scan(prefix+":source", e.Source)
		scan(prefix+":note", e.Note)
	}
	return findings
}
