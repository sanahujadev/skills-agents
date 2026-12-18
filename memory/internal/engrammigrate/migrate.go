package engrammigrate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/portable"
)

// --- Input contract (engram export JSON 0.2.0) -------------------------------

type EngramExport struct {
	Version      string              `json:"version"`
	ExportedAt   string              `json:"exported_at"`
	Sessions     []json.RawMessage   `json:"sessions"`
	Observations []EngramObservation `json:"observations"`
	Prompts      []json.RawMessage   `json:"prompts"`
	Relations    []EngramRelation    `json:"relations"`
}

type EngramObservation struct {
	ID             int64   `json:"id"`
	SessionID      string  `json:"session_id"`
	Type           string  `json:"type"`
	Title          string  `json:"title"`
	Content        string  `json:"content"`
	Project        string  `json:"project"`
	Scope          string  `json:"scope"`
	TopicKey       string  `json:"topic_key"`
	SyncID         string  `json:"sync_id"`
	RevisionCount  int     `json:"revision_count"`
	DuplicateCount int     `json:"duplicate_count"`
	Pinned         bool    `json:"pinned"`
	ReviewAfter    string  `json:"review_after"`
	LastSeenAt     string  `json:"last_seen_at"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	DeletedAt      *string `json:"deleted_at,omitempty"`
}

type EngramRelation struct {
	SyncID         string  `json:"sync_id"`
	SourceID       string  `json:"source_id"`
	TargetID       string  `json:"target_id"`
	Relation       string  `json:"relation"`
	Reason         string  `json:"reason"`
	Confidence     float64 `json:"confidence"`
	JudgmentStatus string  `json:"judgment_status"`
	MarkedByActor  string  `json:"marked_by_actor"`
	MarkedByKind   string  `json:"marked_by_kind"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// --- Exported API types (MS1 -> MS2 boundary) --------------------------------

type ConvertOptions struct {
	SlugMap     map[string]string
	RepoRoots   map[string]string
	InputSHA256 string
	Now         func() time.Time
}

type ConvertResult struct {
	Snapshot   portable.Snapshot
	Report     Report
	Quarantine []QuarantineItem
}

type Report struct {
	InputSHA256     string                    `json:"input_sha256"`
	ExportedAt      string                    `json:"exported_at"`
	OmittedSessions int                       `json:"omitted_sessions"`
	OmittedPrompts  int                       `json:"omitted_prompts"`
	Inventory       InventorySummary          `json:"inventory"`
	Relations       RelationsSummary          `json:"relations"`
	Scrub           ScrubSummary              `json:"scrub"`
	ADRCorpus       map[string]ADRCorpusEntry `json:"adr_corpus"`
	Promotions      []PromotionEvidence       `json:"promotions"`
}

type InventorySummary struct {
	TotalExport                int            `json:"total_export"`
	Automatico                 int            `json:"automatico"`
	Cuarentena                 int            `json:"cuarentena"`
	ExcluidasSessionSummary    int            `json:"excluidas_session_summary"`
	OtrasExclusionesReportadas int            `json:"otras_exclusiones_reportadas"`
	OtrasExclusionesByReason   map[string]int `json:"otras_exclusiones_by_reason"`
	CuarentenaByReason         map[string]int `json:"cuarentena_by_reason"`
}

type RelationsSummary struct {
	TotalRelations       int               `json:"total_relations"`
	MappedRelations      int               `json:"mapped_relations"`
	UnsupportedRelations int               `json:"unsupported_relations"`
	UnsupportedByType    map[string]int    `json:"unsupported_by_type"`
	SkippedRelations     int               `json:"skipped_relations"`
	SkippedDetails       []SkippedRelation `json:"skipped_details"`
}

type SkippedRelation struct {
	SyncID   string `json:"sync_id"`
	SourceID string `json:"source_id"`
	TargetID string `json:"target_id"`
	Relation string `json:"relation"`
	Reason   string `json:"reason"`
}

type ScrubSummary struct {
	TotalRedactions int            `json:"total_redactions"`
	ByCategory      map[string]int `json:"by_category"`
}

type ADRCorpusEntry struct {
	RepoRoot        string   `json:"repo_root"`
	ImplementedADRs []string `json:"implemented_adrs"`
}

type PromotionEvidence struct {
	SyncID      string `json:"sync_id"`
	LocalID     int64  `json:"local_id"`
	NodeID      string `json:"node_id"`
	RepoSlug    string `json:"repo_slug"`
	StatusFinal string `json:"status_final"`
	ADRPath     string `json:"adr_path,omitempty"`
	Motivo      string `json:"motivo"`
}

type QuarantineItem struct {
	SyncID  string `json:"sync_id"`
	LocalID int64  `json:"local_id"`
	Project string `json:"project"`
	Type    string `json:"type"`
	Reason  string `json:"reason"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type ScrubFinding struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type SnapshotScrubFinding struct {
	Location string `json:"location"`
	Category string `json:"category"`
	Count    int    `json:"count"`
}

// --- Slug map ----------------------------------------------------------------

var slugValueRe = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)

// DefaultSlugMap returns the verified explicit mapping project -> owner/repo.
func DefaultSlugMap() map[string]string {
	return map[string]string{
		"sanahuja-dev-backend":         "sanahujadev/sanahuja-dev-backend",
		"skills-agents":                "sanahujadev/skills-agents",
		"v0-dynamo-db-admin-dashboard": "sanahujadev/v0-dynamo-db-admin-dashboard",
		"agentes-n8n":                  "sanahujadev/agentes-n8n",
		"casa-lipa-web":                "sanahujadev/casa-lipa-web",
		"admin-tenant-vv":              "sanahujadev/admin-tenant-vv",
		"domino-online":                "sanahujadev/dominio-online",
		"dominio-online":               "sanahujadev/dominio-online",
	}
}

// ValidateSlugMap checks every value against owner/repo before conversion.
func ValidateSlugMap(m map[string]string) error {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := m[k]
		if !slugValueRe.MatchString(v) {
			return fmt.Errorf("engrammigrate: invalid slug value for %q: %q", k, v)
		}
	}
	return nil
}

// --- Classification table ----------------------------------------------------

var typeToKind = map[string]domain.NodeKind{
	"architecture": domain.KindSolution,
	"decision":     domain.KindContract,
	"config":       domain.KindInfra,
	"pattern":      domain.KindInvariant,
	"bugfix":       domain.KindIncident,
	"discovery":    domain.KindGotcha,
	"learning":     domain.KindGotcha,
	"preference":   domain.KindRunbook,
}

// --- Parsing / conversion ----------------------------------------------------

// ParseExport parses raw engram export (0.2.0) JSON bytes and returns the raw
// input SHA-256 (lowercase hex) of the exact bytes received.
func ParseExport(raw []byte) (EngramExport, string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return EngramExport{}, "", fmt.Errorf("engrammigrate: parse export: root is not a JSON object")
	}
	var exp EngramExport
	if err := json.Unmarshal(trimmed, &exp); err != nil {
		return EngramExport{}, "", fmt.Errorf("engrammigrate: parse export: %w", err)
	}
	sum := sha256.Sum256(raw)
	return exp, hex.EncodeToString(sum[:]), nil
}

// ConvertBytes computes the raw SHA-256 of raw, parses EngramExport and runs Convert.
func ConvertBytes(raw []byte, opts ConvertOptions) (*ConvertResult, error) {
	exp, sha, err := ParseExport(raw)
	if err != nil {
		return nil, err
	}
	opts.InputSHA256 = sha
	return Convert(exp, opts)
}

type autoCandidate struct {
	obs     EngramObservation
	slug    string
	kind    domain.NodeKind
	layer   domain.Layer
	id      string
	title   string
	created time.Time
	updated time.Time
	status  domain.Status
	motivo  string
	adrPath string
}

type scrubAccumulator struct {
	total      int
	byCategory map[string]int
}

func newScrubAccumulator() *scrubAccumulator {
	return &scrubAccumulator{byCategory: map[string]int{}}
}

func (a *scrubAccumulator) apply(s string) string {
	cleaned, findings := ScrubText(s)
	for _, f := range findings {
		a.total += f.Count
		a.byCategory[f.Category] += f.Count
	}
	return cleaned
}

// Convert runs the pure deterministic pipeline over a parsed EngramExport.
func Convert(exp EngramExport, opts ConvertOptions) (*ConvertResult, error) {
	slugMap := opts.SlugMap
	if slugMap == nil {
		slugMap = DefaultSlugMap()
	}
	if err := ValidateSlugMap(slugMap); err != nil {
		return nil, err
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	exportedAt := resolveExportedAt(exp.ExportedAt, nowFn)

	acc := newScrubAccumulator()
	quarantine := make([]QuarantineItem, 0)
	cuarentenaByReason := map[string]int{}
	addQuarantine := func(obs EngramObservation, reason, title, content string) {
		qTitle := acc.apply(title)
		qContent := acc.apply(content)
		quarantine = append(quarantine, QuarantineItem{
			SyncID:  obs.SyncID,
			LocalID: obs.ID,
			Project: obs.Project,
			Type:    obs.Type,
			Reason:  reason,
			Title:   qTitle,
			Content: qContent,
		})
		cuarentenaByReason[reason]++
	}

	otrasByReason := map[string]int{}
	otrasTotal := 0
	addOtras := func(reason string) {
		otrasByReason[reason]++
		otrasTotal++
	}
	excluidas := 0
	autoMap := map[string]*autoCandidate{}

	for _, obs := range exp.Observations {
		title := obs.Title
		content := obs.Content
		if strings.TrimSpace(title) == "" && strings.TrimSpace(content) != "" {
			title = deriveTitle(content)
		}

		if obs.DeletedAt != nil && strings.TrimSpace(*obs.DeletedAt) != "" {
			addOtras("soft_deleted")
			continue
		}
		normType := strings.ToLower(strings.TrimSpace(obs.Type))
		if normType == "session_summary" {
			excluidas++
			continue
		}
		mappedSlug, ok := slugMap[obs.Project]
		if !ok {
			addQuarantine(obs, "unmapped_project", title, content)
			continue
		}
		if strings.TrimSpace(title) == "" && strings.TrimSpace(content) == "" {
			addQuarantine(obs, "missing_title_or_content", title, content)
			continue
		}
		kind, ok := typeToKind[normType]
		if !ok {
			addQuarantine(obs, "unknown_or_ambiguous_type", title, content)
			continue
		}
		createdT, err := parseTimestamp(obs.CreatedAt)
		if err != nil {
			addQuarantine(obs, "invalid_timestamp", title, content)
			continue
		}
		updatedRaw := obs.UpdatedAt
		if strings.TrimSpace(updatedRaw) == "" {
			updatedRaw = obs.CreatedAt
		}
		updatedT, err := parseTimestamp(updatedRaw)
		if err != nil {
			addQuarantine(obs, "invalid_timestamp", title, content)
			continue
		}
		layer, err := domain.LayerForKind(kind)
		if err != nil || (layer != domain.LayerGranular && layer != domain.LayerMacro) {
			addQuarantine(obs, "unknown_or_ambiguous_type", title, content)
			continue
		}

		var id string
		switch {
		case strings.TrimSpace(obs.TopicKey) != "":
			id = "engram:topic:" + mappedSlug + ":" + strings.TrimSpace(obs.TopicKey)
		case strings.TrimSpace(obs.SyncID) != "":
			id = "engram:sync:" + strings.TrimSpace(obs.SyncID)
		default:
			id = "engram:hash:" + mappedSlug + ":" + sha256Hex16(normType+"\x00"+strings.TrimSpace(title))
		}

		cand := &autoCandidate{
			obs:     obs,
			slug:    mappedSlug,
			kind:    kind,
			layer:   layer,
			id:      id,
			title:   title,
			created: createdT,
			updated: updatedT,
		}
		if existing, exists := autoMap[id]; exists {
			addOtras("deduplicated_same_key")
			if candidateBetter(cand, existing) {
				autoMap[id] = cand
			}
		} else {
			autoMap[id] = cand
		}
	}

	autoList := make([]*autoCandidate, 0, len(autoMap))
	for _, c := range autoMap {
		autoList = append(autoList, c)
	}
	sort.Slice(autoList, func(i, j int) bool { return autoList[i].id < autoList[j].id })

	slugSet := map[string]bool{}
	for _, c := range autoList {
		slugSet[c.slug] = true
	}
	slugList := make([]string, 0, len(slugSet))
	for s := range slugSet {
		slugList = append(slugList, s)
	}
	sort.Strings(slugList)

	corpora := make(map[string]repoADRCorpus, len(slugList))
	adrCorpus := make(map[string]ADRCorpusEntry, len(slugList))
	for _, slug := range slugList {
		root := ""
		if opts.RepoRoots != nil {
			root = opts.RepoRoots[slug]
		}
		corpus := scanRepoADRCorpus(root)
		corpora[slug] = corpus
		paths := corpus.implementedPaths
		if paths == nil {
			paths = make([]string, 0)
		}
		adrCorpus[slug] = ADRCorpusEntry{RepoRoot: root, ImplementedADRs: paths}
	}

	promotions := make([]PromotionEvidence, 0, len(autoList))
	for _, c := range autoList {
		dec := decidePromotion(c.obs, c.slug, corpora, opts.RepoRoots)
		c.status = dec.status
		c.motivo = dec.motivo
		c.adrPath = dec.adrPath
		promotions = append(promotions, PromotionEvidence{
			SyncID:      c.obs.SyncID,
			LocalID:     c.obs.ID,
			NodeID:      c.id,
			RepoSlug:    c.slug,
			StatusFinal: string(dec.status),
			ADRPath:     dec.adrPath,
			Motivo:      dec.motivo,
		})
	}
	sort.Slice(promotions, func(i, j int) bool { return promotions[i].NodeID < promotions[j].NodeID })

	type repoAgg struct {
		created time.Time
		updated time.Time
	}
	repoTimes := map[string]*repoAgg{}
	nodes := make([]portable.SnapshotNode, 0, len(autoList))
	for _, c := range autoList {
		slugCopy := c.slug
		scrubbedTitle := acc.apply(c.title)
		scrubbedBody := acc.apply(c.obs.Content)
		nodes = append(nodes, portable.SnapshotNode{
			ID:             c.id,
			Layer:          int(c.layer),
			Kind:           string(c.kind),
			RepoSlug:       &slugCopy,
			Title:          scrubbedTitle,
			Body:           scrubbedBody,
			Source:         nodeSource(c.obs),
			Status:         string(c.status),
			VerifiedCommit: "",
			CreatedAt:      formatTimestamp(c.created),
			UpdatedAt:      formatTimestamp(c.updated),
			RefOnly:        false,
		})
		agg := repoTimes[c.slug]
		if agg == nil {
			repoTimes[c.slug] = &repoAgg{created: c.created, updated: c.updated}
		} else {
			if c.created.Before(agg.created) {
				agg.created = c.created
			}
			if c.updated.After(agg.updated) {
				agg.updated = c.updated
			}
		}
	}
	repos := make([]portable.SnapshotRepo, 0, len(repoTimes))
	for slug, agg := range repoTimes {
		repos = append(repos, portable.SnapshotRepo{
			Slug:      slug,
			CreatedAt: formatTimestamp(agg.created),
			UpdatedAt: formatTimestamp(agg.updated),
		})
	}
	sort.Slice(repos, func(i, j int) bool { return repos[i].Slug < repos[j].Slug })

	syncIndex := map[string]*autoCandidate{}
	localIndex := map[int64]*autoCandidate{}
	for _, c := range autoList {
		if key := strings.TrimSpace(c.obs.SyncID); key != "" {
			if _, exists := syncIndex[key]; !exists {
				syncIndex[key] = c
			}
		}
		if _, exists := localIndex[c.obs.ID]; !exists {
			localIndex[c.obs.ID] = c
		}
	}
	resolve := func(ref string) (*autoCandidate, bool) {
		key := strings.TrimSpace(ref)
		if key == "" {
			return nil, false
		}
		if c, ok := syncIndex[key]; ok {
			return c, true
		}
		if n, err := strconv.ParseInt(key, 10, 64); err == nil {
			c, ok := localIndex[n]
			return c, ok
		}
		return nil, false
	}

	rels := make([]EngramRelation, len(exp.Relations))
	copy(rels, exp.Relations)
	sort.SliceStable(rels, func(i, j int) bool { return relationSortKey(rels[i]) < relationSortKey(rels[j]) })

	edges := make([]portable.SnapshotEdge, 0)
	edgeSeen := map[string]bool{}
	skippedDetails := make([]SkippedRelation, 0)
	unsupportedByType := map[string]int{}
	mappedRelations := 0
	unsupportedRelations := 0

	for _, rel := range rels {
		relName := strings.ToLower(strings.TrimSpace(rel.Relation))
		if relName != "supersedes" {
			unsupportedRelations++
			unsupportedByType[relName]++
			continue
		}
		skip := func(reason string) {
			skippedDetails = append(skippedDetails, SkippedRelation{
				SyncID:   rel.SyncID,
				SourceID: rel.SourceID,
				TargetID: rel.TargetID,
				Relation: "supersedes",
				Reason:   reason,
			})
		}
		fromCand, okFrom := resolve(rel.SourceID)
		toCand, okTo := resolve(rel.TargetID)
		if !okFrom || !okTo {
			skip("endpoint_not_in_snapshot")
			continue
		}
		if fromCand.id == toCand.id {
			skip("self_loop")
			continue
		}
		layer := fromCand.layer
		if fromCand.layer != toCand.layer ||
			(layer != domain.LayerGranular && layer != domain.LayerMacro) ||
			domain.ValidateEdgeLayer(domain.RelSupersedes, layer) != nil ||
			domain.ValidateEdgeEndpoints(domain.RelSupersedes, layer, fromCand.layer, toCand.layer) != nil {
			skip("layer_mismatch")
			continue
		}
		createdT, err := parseTimestamp(rel.CreatedAt)
		if err != nil {
			skip("invalid_timestamp")
			continue
		}
		ekey := fromCand.id + "\x00" + toCand.id + "\x00supersedes"
		if edgeSeen[ekey] {
			skip("duplicate_edge")
			continue
		}
		edgeSource := "engram:rel:" + fromCand.id + "->" + toCand.id
		if s := strings.TrimSpace(rel.SyncID); s != "" {
			edgeSource = "engram:rel:" + s
		}
		edges = append(edges, portable.SnapshotEdge{
			FromID:    fromCand.id,
			ToID:      toCand.id,
			Relation:  "supersedes",
			Layer:     int(layer),
			Source:    edgeSource,
			Note:      acc.apply(rel.Reason),
			CreatedAt: formatTimestamp(createdT),
		})
		edgeSeen[ekey] = true
		mappedRelations++
	}

	sort.Slice(edges, func(i, j int) bool {
		a, b := edges[i], edges[j]
		if a.FromID != b.FromID {
			return a.FromID < b.FromID
		}
		if a.ToID != b.ToID {
			return a.ToID < b.ToID
		}
		return a.Relation < b.Relation
	})
	sort.Slice(skippedDetails, func(i, j int) bool {
		a, b := skippedDetails[i], skippedDetails[j]
		if a.SyncID != b.SyncID {
			return a.SyncID < b.SyncID
		}
		if a.SourceID != b.SourceID {
			return a.SourceID < b.SourceID
		}
		if a.TargetID != b.TargetID {
			return a.TargetID < b.TargetID
		}
		if a.Relation != b.Relation {
			return a.Relation < b.Relation
		}
		return a.Reason < b.Reason
	})

	totalExport := len(exp.Observations)
	autoCount := len(autoMap)
	if totalExport != autoCount+len(quarantine)+excluidas+otrasTotal {
		return nil, fmt.Errorf("engrammigrate: inventory equation mismatch: total=%d auto=%d quarantine=%d excluded=%d other=%d",
			totalExport, autoCount, len(quarantine), excluidas, otrasTotal)
	}
	skippedCount := len(skippedDetails)
	if len(exp.Relations) != mappedRelations+unsupportedRelations+skippedCount {
		return nil, fmt.Errorf("engrammigrate: relations equation mismatch: total=%d mapped=%d unsupported=%d skipped=%d",
			len(exp.Relations), mappedRelations, unsupportedRelations, skippedCount)
	}

	sort.SliceStable(quarantine, func(i, j int) bool { return quarantineLess(quarantine[i], quarantine[j]) })

	snap := portable.Snapshot{
		SchemaVersion: portable.SchemaVersion,
		ExportedAt:    exportedAt,
		Filters:       portable.ExportFilters{Layers: []int{2, 3}, Repo: ""},
		Repos:         repos,
		Nodes:         nodes,
		Edges:         edges,
	}
	if err := portable.ValidateSnapshot(&snap); err != nil {
		return nil, fmt.Errorf("engrammigrate: invalid snapshot: %w", err)
	}

	report := Report{
		InputSHA256:     opts.InputSHA256,
		ExportedAt:      exportedAt,
		OmittedSessions: len(exp.Sessions),
		OmittedPrompts:  len(exp.Prompts),
		Inventory: InventorySummary{
			TotalExport:                totalExport,
			Automatico:                 autoCount,
			Cuarentena:                 len(quarantine),
			ExcluidasSessionSummary:    excluidas,
			OtrasExclusionesReportadas: otrasTotal,
			OtrasExclusionesByReason:   otrasByReason,
			CuarentenaByReason:         cuarentenaByReason,
		},
		Relations: RelationsSummary{
			TotalRelations:       len(exp.Relations),
			MappedRelations:      mappedRelations,
			UnsupportedRelations: unsupportedRelations,
			UnsupportedByType:    unsupportedByType,
			SkippedRelations:     skippedCount,
			SkippedDetails:       skippedDetails,
		},
		Scrub:      ScrubSummary{TotalRedactions: acc.total, ByCategory: acc.byCategory},
		ADRCorpus:  adrCorpus,
		Promotions: promotions,
	}
	return &ConvertResult{Snapshot: snap, Report: report, Quarantine: quarantine}, nil
}

// RenderQuarantineMarkdown renders the (already scrubbed) quarantine entries in
// deterministic (Project, SyncID, LocalID) order, defensively scrubbing again.
func RenderQuarantineMarkdown(items []QuarantineItem) string {
	sorted := make([]QuarantineItem, len(items))
	copy(sorted, items)
	sort.SliceStable(sorted, func(i, j int) bool { return quarantineLess(sorted[i], sorted[j]) })

	var b strings.Builder
	b.WriteString("# Engram Migration Quarantine\n\n")
	fmt.Fprintf(&b, "Total: %d\n", len(sorted))
	for i, item := range sorted {
		title, _ := ScrubText(item.Title)
		content, _ := ScrubText(item.Content)
		fmt.Fprintf(&b, "\n## Item %d: project=%s type=%s reason=%s\n", i+1, item.Project, item.Type, item.Reason)
		fmt.Fprintf(&b, "- sync_id: %s\n", item.SyncID)
		fmt.Fprintf(&b, "- local_id: %d\n", item.LocalID)
		fmt.Fprintf(&b, "- title: %s\n", title)
		fmt.Fprintf(&b, "- content:\n%s\n", content)
	}
	return b.String()
}

func quarantineLess(a, b QuarantineItem) bool {
	if a.Project != b.Project {
		return a.Project < b.Project
	}
	if a.SyncID != b.SyncID {
		return a.SyncID < b.SyncID
	}
	if a.LocalID != b.LocalID {
		return a.LocalID < b.LocalID
	}
	if a.Type != b.Type {
		return a.Type < b.Type
	}
	if a.Reason != b.Reason {
		return a.Reason < b.Reason
	}
	if a.Title != b.Title {
		return a.Title < b.Title
	}
	return a.Content < b.Content
}

// --- Helpers -----------------------------------------------------------------

func parseTimestamp(raw string) (time.Time, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return time.Time{}, fmt.Errorf("empty timestamp")
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, v); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid timestamp %q", raw)
}

func formatTimestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func resolveExportedAt(raw string, nowFn func() time.Time) string {
	if t, err := parseTimestamp(raw); err == nil {
		return formatTimestamp(t)
	}
	return formatTimestamp(nowFn())
}

func deriveTitle(content string) string {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if t != "" {
			return truncateUTF8(t, 120)
		}
	}
	return ""
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	b := []byte(s[:maxBytes])
	for len(b) > 0 && !utf8.Valid(b) {
		b = b[:len(b)-1]
	}
	return string(b)
}

func sha256Hex16(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:16]
}

func nodeSource(obs EngramObservation) string {
	if s := strings.TrimSpace(obs.SyncID); s != "" {
		return "engram:" + s
	}
	return fmt.Sprintf("engram:%d", obs.ID)
}

func candidateBetter(a, b *autoCandidate) bool {
	if !a.updated.Equal(b.updated) {
		return a.updated.After(b.updated)
	}
	if a.obs.ID != b.obs.ID {
		return a.obs.ID > b.obs.ID
	}
	return candidateCanonicalKey(a) > candidateCanonicalKey(b)
}

func candidateCanonicalKey(c *autoCandidate) string {
	o := c.obs
	return strings.Join([]string{
		o.Type, o.Title, o.Content, o.Project, o.Scope, o.TopicKey, o.SyncID,
		strconv.FormatInt(o.ID, 10), o.CreatedAt, o.UpdatedAt, o.ReviewAfter, o.LastSeenAt,
	}, "\x00")
}

func relationSortKey(r EngramRelation) string {
	return strings.Join([]string{
		strings.ToLower(strings.TrimSpace(r.Relation)),
		strings.TrimSpace(r.SourceID),
		strings.TrimSpace(r.TargetID),
		strings.TrimSpace(r.SyncID),
		strings.TrimSpace(r.CreatedAt),
		r.Reason,
		strconv.FormatFloat(r.Confidence, 'g', -1, 64),
		r.JudgmentStatus,
		r.MarkedByActor,
		r.MarkedByKind,
		r.UpdatedAt,
	}, "\x00")
}
