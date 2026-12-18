package engrammigrate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/sanahujadev/skills-agents/memory/internal/portable"
)

func ptrStr(s string) *string { return &s }

func fixedNow() time.Time {
	return time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func sha256Raw(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func nodeMap(snap portable.Snapshot) map[string]portable.SnapshotNode {
	out := map[string]portable.SnapshotNode{}
	for _, n := range snap.Nodes {
		out[n.ID] = n
	}
	return out
}

func promotionMap(promos []PromotionEvidence) map[string]PromotionEvidence {
	out := map[string]PromotionEvidence{}
	for _, p := range promos {
		out[p.NodeID] = p
	}
	return out
}

func TestConvertRealisticExportFixture(t *testing.T) {
	// GIVEN a realistic engram export 0.2.0 with observations, relations, sessions and prompts
	// WHEN converting the raw bytes
	// THEN the Snapshot validates, both inventory equations hold, relation mapping and quarantine are exact
	// WHY MS1 must transform the real artifact deterministically without losing data
	obs := []EngramObservation{
		{ID: 1, SessionID: "sess-1", Type: "pattern", Title: "Keep A", Content: "body A", Project: "skills-agents", Scope: "repo", TopicKey: "topic-a", SyncID: "sync-a", CreatedAt: "2026-12-15 10:00:00", UpdatedAt: "2026-12-15 11:00:00"},
		{ID: 2, Type: "decision", Title: "Decision B", Content: "body B", Project: "skills-agents", SyncID: "sync-b", CreatedAt: "2026-12-15T12:00:00Z", UpdatedAt: ""},
		{ID: 3, Type: "learning", Title: "Learning C", Content: "body C", Project: "skills-agents", SyncID: "sync-c", CreatedAt: "2026-12-15T13:00:00Z", UpdatedAt: "2026-12-15T14:00:00Z"},
		{ID: 4, Type: "feature", Title: "Feature D", Content: "body D", Project: "skills-agents", SyncID: "sync-d", CreatedAt: "2026-12-15T10:00:00Z", UpdatedAt: "2026-12-15T10:00:00Z"},
		{ID: 5, Type: "pattern", Title: "Gentle", Content: "body E", Project: "gentle-ai-engram", SyncID: "sync-e", CreatedAt: "2026-12-15T10:00:00Z", UpdatedAt: "2026-12-15T10:00:00Z"},
		{ID: 6, Type: "session_summary", Title: "Summary", Content: "summary", Project: "skills-agents", SyncID: "sync-f", CreatedAt: "2026-12-15T10:00:00Z", UpdatedAt: "2026-12-15T10:00:00Z"},
		{ID: 7, Type: "pattern", Title: "Deleted", Content: "del", Project: "skills-agents", SyncID: "sync-g", CreatedAt: "2026-12-15T10:00:00Z", UpdatedAt: "2026-12-15T10:00:00Z", DeletedAt: ptrStr("2026-12-15T11:00:00Z")},
	}
	relations := []EngramRelation{
		{SyncID: "rel-1", SourceID: "sync-c", TargetID: "sync-a", Relation: "supersedes", Reason: "replaced A", CreatedAt: "2026-12-15T15:00:00Z"},
		{SyncID: "rel-2", SourceID: "sync-a", TargetID: "sync-b", Relation: "related", Reason: "r", CreatedAt: "2026-12-15T15:00:00Z"},
		{SyncID: "rel-3", SourceID: "sync-a", TargetID: "sync-b", Relation: "pending", Reason: "p", CreatedAt: "2026-12-15T15:00:00Z"},
	}
	exp := EngramExport{
		Version:      "0.2.0",
		ExportedAt:   "2026-12-16 10:00:00",
		Sessions:     []json.RawMessage{json.RawMessage(`{"id":"s1"}`)},
		Observations: obs,
		Prompts:      []json.RawMessage{json.RawMessage(`{"id":"p1"}`), json.RawMessage(`{"id":"p2"}`)},
		Relations:    relations,
	}
	raw := mustJSON(t, exp)

	res, err := ConvertBytes(raw, ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes: %v", err)
	}
	snap := res.Snapshot
	if err := portable.ValidateSnapshot(&snap); err != nil {
		t.Fatalf("ValidateSnapshot: %v", err)
	}
	if snap.SchemaVersion != 1 || snap.ExportedAt != "2026-12-16T10:00:00Z" {
		t.Fatalf("snapshot header = %d/%s", snap.SchemaVersion, snap.ExportedAt)
	}
	if !reflect.DeepEqual(snap.Filters, portable.ExportFilters{Layers: []int{2, 3}, Repo: ""}) {
		t.Fatalf("filters = %+v", snap.Filters)
	}
	if len(snap.Repos) != 1 {
		t.Fatalf("repos = %+v", snap.Repos)
	}
	repo := snap.Repos[0]
	if repo.Slug != "sanahujadev/skills-agents" || repo.CreatedAt != "2026-12-15T10:00:00Z" || repo.UpdatedAt != "2026-12-15T14:00:00Z" {
		t.Fatalf("repo = %+v", repo)
	}
	if len(snap.Nodes) != 3 {
		t.Fatalf("nodes = %d, want 3", len(snap.Nodes))
	}
	byID := nodeMap(snap)
	id1 := "engram:topic:sanahujadev/skills-agents:topic-a"
	id2 := "engram:sync:sync-b"
	id3 := "engram:sync:sync-c"
	for _, id := range []string{id1, id2, id3} {
		n, ok := byID[id]
		if !ok {
			t.Fatalf("missing node %s", id)
		}
		if n.RefOnly || n.VerifiedCommit != "" || n.RepoSlug == nil || *n.RepoSlug != "sanahujadev/skills-agents" {
			t.Fatalf("node invariants broken: %+v", n)
		}
		if n.Status != "needs_review" {
			t.Fatalf("node %s status = %s, want needs_review (no repo roots)", id, n.Status)
		}
		if n.Layer != 2 && n.Layer != 3 {
			t.Fatalf("node %s layer = %d", id, n.Layer)
		}
	}
	if byID[id1].Layer != 2 || byID[id1].Kind != "invariant" || byID[id1].Source != "engram:sync-a" {
		t.Fatalf("node1 = %+v", byID[id1])
	}
	if byID[id2].Layer != 3 || byID[id2].Kind != "contract" || byID[id2].UpdatedAt != "2026-12-15T12:00:00Z" {
		t.Fatalf("node2 = %+v", byID[id2])
	}
	if byID[id3].Layer != 2 || byID[id3].Kind != "gotcha" || byID[id3].CreatedAt != "2026-12-15T13:00:00Z" {
		t.Fatalf("node3 = %+v", byID[id3])
	}

	if len(snap.Edges) != 1 {
		t.Fatalf("edges = %+v", snap.Edges)
	}
	edge := snap.Edges[0]
	if edge.FromID != id3 || edge.ToID != id1 || edge.Relation != "supersedes" || edge.Layer != 2 ||
		edge.Source != "engram:rel:rel-1" || edge.Note != "replaced A" || edge.CreatedAt != "2026-12-15T15:00:00Z" {
		t.Fatalf("edge = %+v", edge)
	}

	if len(res.Quarantine) != 2 {
		t.Fatalf("quarantine = %+v", res.Quarantine)
	}
	if res.Quarantine[0].Project != "gentle-ai-engram" || res.Quarantine[0].Reason != "unmapped_project" || res.Quarantine[0].LocalID != 5 {
		t.Fatalf("q0 = %+v", res.Quarantine[0])
	}
	if res.Quarantine[1].LocalID != 4 || res.Quarantine[1].Reason != "unknown_or_ambiguous_type" || res.Quarantine[1].Type != "feature" {
		t.Fatalf("q1 = %+v", res.Quarantine[1])
	}

	rep := res.Report
	if rep.InputSHA256 != sha256Raw(raw) || len(rep.InputSHA256) != 64 {
		t.Fatalf("input_sha256 = %q, want %q", rep.InputSHA256, sha256Raw(raw))
	}
	if rep.ExportedAt != snap.ExportedAt || rep.OmittedSessions != 1 || rep.OmittedPrompts != 2 {
		t.Fatalf("report header = %+v", rep)
	}
	inv := rep.Inventory
	if inv.TotalExport != 7 || inv.Automatico != 3 || inv.Cuarentena != 2 || inv.ExcluidasSessionSummary != 1 || inv.OtrasExclusionesReportadas != 1 {
		t.Fatalf("inventory = %+v", inv)
	}
	if inv.TotalExport != inv.Automatico+inv.Cuarentena+inv.ExcluidasSessionSummary+inv.OtrasExclusionesReportadas {
		t.Fatal("inventory equation failed")
	}
	if !reflect.DeepEqual(inv.OtrasExclusionesByReason, map[string]int{"soft_deleted": 1}) {
		t.Fatalf("otras by reason = %+v", inv.OtrasExclusionesByReason)
	}
	if !reflect.DeepEqual(inv.CuarentenaByReason, map[string]int{"unmapped_project": 1, "unknown_or_ambiguous_type": 1}) {
		t.Fatalf("cuarentena by reason = %+v", inv.CuarentenaByReason)
	}
	rel := rep.Relations
	if rel.TotalRelations != 3 || rel.MappedRelations != 1 || rel.UnsupportedRelations != 2 || rel.SkippedRelations != 0 {
		t.Fatalf("relations = %+v", rel)
	}
	if rel.TotalRelations != rel.MappedRelations+rel.UnsupportedRelations+rel.SkippedRelations {
		t.Fatal("relations equation failed")
	}
	if !reflect.DeepEqual(rel.UnsupportedByType, map[string]int{"related": 1, "pending": 1}) {
		t.Fatalf("unsupported = %+v", rel.UnsupportedByType)
	}
	if rel.SkippedDetails == nil || len(rel.SkippedDetails) != rel.SkippedRelations {
		t.Fatalf("skipped details len = %d / %d", len(rel.SkippedDetails), rel.SkippedRelations)
	}
	if rep.Scrub.TotalRedactions != 0 || len(rep.Scrub.ByCategory) != 0 {
		t.Fatalf("scrub summary = %+v", rep.Scrub)
	}
	if len(rep.Promotions) != 3 {
		t.Fatalf("promotions = %+v", rep.Promotions)
	}
	for _, p := range rep.Promotions {
		if p.StatusFinal != "needs_review" || p.Motivo != "repo_no_local" || p.ADRPath != "" || p.RepoSlug != "sanahujadev/skills-agents" {
			t.Fatalf("promotion = %+v", p)
		}
	}
	corpus, ok := rep.ADRCorpus["sanahujadev/skills-agents"]
	if !ok || corpus.RepoRoot != "" || corpus.ImplementedADRs == nil || len(corpus.ImplementedADRs) != 0 {
		t.Fatalf("adr corpus = %+v", rep.ADRCorpus)
	}

	// Report JSON schema keys.
	var reportMap map[string]any
	if err := json.Unmarshal(mustJSON(t, rep), &reportMap); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	for _, key := range []string{"input_sha256", "exported_at", "omitted_sessions", "omitted_prompts", "inventory", "relations", "scrub", "adr_corpus", "promotions"} {
		if _, ok := reportMap[key]; !ok {
			t.Fatalf("report missing key %q", key)
		}
	}
	invMap := reportMap["inventory"].(map[string]any)
	for _, key := range []string{"total_export", "automatico", "cuarentena", "excluidas_session_summary", "otras_exclusiones_reportadas", "otras_exclusiones_by_reason", "cuarentena_by_reason"} {
		if _, ok := invMap[key]; !ok {
			t.Fatalf("inventory missing key %q", key)
		}
	}
	relMap := reportMap["relations"].(map[string]any)
	for _, key := range []string{"total_relations", "mapped_relations", "unsupported_relations", "unsupported_by_type", "skipped_relations", "skipped_details"} {
		if _, ok := relMap[key]; !ok {
			t.Fatalf("relations missing key %q", key)
		}
	}
	promos := reportMap["promotions"].([]any)
	if len(promos) != 3 {
		t.Fatalf("json promotions len = %d", len(promos))
	}
	firstPromo := promos[0].(map[string]any)
	for _, key := range []string{"sync_id", "local_id", "node_id", "repo_slug", "status_final", "motivo"} {
		if _, ok := firstPromo[key]; !ok {
			t.Fatalf("promotion missing key %q: %+v", key, firstPromo)
		}
	}
	snapJSON := string(mustJSON(t, snap))
	if !strings.Contains(snapJSON, `"ref_only":false`) {
		t.Fatalf("snapshot json missing ref_only false: %s", snapJSON)
	}
}

func TestQuarantineEdgeTriggers(t *testing.T) {
	// GIVEN observations triggering each quarantine rule plus fractional/derived-title auto rows
	// WHEN converting
	// THEN each goes to the right reason, timestamps normalize, and the long title truncates on UTF-8
	// WHY edge triggers must be quarantined deterministically without aborting
	exp := EngramExport{
		Version:    "0.2.0",
		ExportedAt: "",
		Observations: []EngramObservation{
			{ID: 1, Type: "pattern", Title: "bad ts", Content: "c", Project: "skills-agents", SyncID: "q1", CreatedAt: "not-a-date", UpdatedAt: "2026-12-15T00:00:00Z"},
			{ID: 2, Type: "pattern", Title: "  ", Content: "\n\t ", Project: "skills-agents", SyncID: "q2", CreatedAt: "2026-12-15T00:00:00Z", UpdatedAt: "2026-12-15T00:00:00Z"},
			{ID: 3, Type: "pattern", Title: "x", Content: "y", Project: "", SyncID: "q3", CreatedAt: "2026-12-15T00:00:00Z", UpdatedAt: "2026-12-15T00:00:00Z"},
			{ID: 4, Type: "pattern", Title: "x", Content: "y", Project: "another-unknown", SyncID: "q4", CreatedAt: "2026-12-15T00:00:00Z", UpdatedAt: "2026-12-15T00:00:00Z"},
			{ID: 5, Type: "manual", Title: "m", Content: "c", Project: "skills-agents", SyncID: "q5", CreatedAt: "2026-12-15T00:00:00Z", UpdatedAt: "2026-12-15T00:00:00Z"},
			{ID: 6, Type: "pattern", Title: "bad upd", Content: "c", Project: "skills-agents", SyncID: "q6", CreatedAt: "2026-12-15T10:00:00Z", UpdatedAt: "2026-13-99 00:00:00"},
			{ID: 7, Type: "preference", Title: "fractional", Content: "ok", Project: "skills-agents", SyncID: "a7", CreatedAt: "2026-12-16 10:20:30.123456789", UpdatedAt: ""},
			{ID: 8, Type: "discovery", Title: "", Content: "\n\n  Derived title here\nsecond", Project: "skills-agents", SyncID: "a8", CreatedAt: "2026-12-16T10:00:00Z", UpdatedAt: "2026-12-16T11:00:00.999Z"},
			{ID: 9, Type: "bugfix", Title: "", Content: strings.Repeat("a", 119) + "ézz", Project: "skills-agents", SyncID: "a9", CreatedAt: "2026-12-16T10:00:00Z", UpdatedAt: "2026-12-16T10:00:00Z"},
		},
	}
	raw := mustJSON(t, exp)
	res, err := ConvertBytes(raw, ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes: %v", err)
	}
	if res.Report.ExportedAt != "2030-01-02T03:04:05Z" || res.Snapshot.ExportedAt != "2030-01-02T03:04:05Z" {
		t.Fatalf("fallback exported_at = %s", res.Report.ExportedAt)
	}
	if err := portable.ValidateSnapshot(&res.Snapshot); err != nil {
		t.Fatalf("ValidateSnapshot: %v", err)
	}
	if len(res.Snapshot.Nodes) != 3 {
		t.Fatalf("auto nodes = %d, want 3", len(res.Snapshot.Nodes))
	}
	if len(res.Quarantine) != 6 {
		t.Fatalf("quarantine = %d, want 6", len(res.Quarantine))
	}
	byID := nodeMap(res.Snapshot)
	n7 := byID["engram:sync:a7"]
	if n7.CreatedAt != "2026-12-16T10:20:30Z" || n7.UpdatedAt != "2026-12-16T10:20:30Z" || n7.Kind != "runbook" {
		t.Fatalf("n7 = %+v", n7)
	}
	n8 := byID["engram:sync:a8"]
	if n8.Title != "Derived title here" || n8.UpdatedAt != "2026-12-16T11:00:00Z" {
		t.Fatalf("n8 = %+v", n8)
	}
	n9 := byID["engram:sync:a9"]
	if !utf8.ValidString(n9.Title) || len(n9.Title) > 120 || len(n9.Title) != 119 || n9.Title != strings.Repeat("a", 119) {
		t.Fatalf("n9 title len=%d valid=%v", len(n9.Title), utf8.ValidString(n9.Title))
	}
	wantReasons := map[string]int{"invalid_timestamp": 2, "missing_title_or_content": 1, "unmapped_project": 2, "unknown_or_ambiguous_type": 1}
	if !reflect.DeepEqual(res.Report.Inventory.CuarentenaByReason, wantReasons) {
		t.Fatalf("quarantine reasons = %+v", res.Report.Inventory.CuarentenaByReason)
	}
	inv := res.Report.Inventory
	if inv.TotalExport != 9 || inv.Automatico != 3 || inv.Cuarentena != 6 || inv.ExcluidasSessionSummary != 0 || inv.OtrasExclusionesReportadas != 0 {
		t.Fatalf("inventory = %+v", inv)
	}
	if inv.TotalExport != inv.Automatico+inv.Cuarentena+inv.ExcluidasSessionSummary+inv.OtrasExclusionesReportadas {
		t.Fatal("inventory equation failed")
	}
}

func TestSupersedesDirectionAndRelationSkips(t *testing.T) {
	// GIVEN auto nodes and relations covering valid supersedes, numeric fallback, skips and unsupported types
	// WHEN converting
	// THEN source_id maps to FromID, target_id to ToID, every skip is reported and unsupported never aborts
	// WHY RF-02 requires explicit relation direction and complete accounting
	obs := []EngramObservation{
		{ID: 10, Type: "pattern", Title: "A", Content: "a", Project: "skills-agents", SyncID: "sync-a", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 11, Type: "learning", Title: "B", Content: "b", Project: "skills-agents", SyncID: "sync-b", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 12, Type: "decision", Title: "C", Content: "c", Project: "skills-agents", SyncID: "sync-c", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 13, Type: "bugfix", Title: "D", Content: "d", Project: "skills-agents", TopicKey: "topic-d", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
	}
	relations := []EngramRelation{
		{SyncID: "r1", SourceID: "sync-b", TargetID: "sync-a", Relation: "supersedes", Reason: "B replaces A", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-num", SourceID: "13", TargetID: "10", Relation: "supersedes", Reason: "D replaces A num", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-miss", SourceID: "sync-a", TargetID: "sync-zzz", Relation: "supersedes", Reason: "missing", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-self", SourceID: "sync-a", TargetID: "sync-a", Relation: "supersedes", Reason: "self", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-layer", SourceID: "sync-a", TargetID: "sync-c", Relation: "supersedes", Reason: "layer", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-badts", SourceID: "13", TargetID: "11", Relation: "supersedes", Reason: "bad ts", CreatedAt: "nope"},
		{SyncID: "r1dup", SourceID: "sync-b", TargetID: "sync-a", Relation: "supersedes", Reason: "dup", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-rel", SourceID: "sync-a", TargetID: "sync-b", Relation: "related", Reason: "x", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-pend", SourceID: "sync-a", TargetID: "sync-b", Relation: "pending", Reason: "x", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-nc", SourceID: "sync-a", TargetID: "sync-b", Relation: "not_conflict", Reason: "x", CreatedAt: "2026-12-16T01:00:00Z"},
		{SyncID: "r-compat", SourceID: "sync-a", TargetID: "sync-b", Relation: "compatible", Reason: "x", CreatedAt: "2026-12-16T01:00:00Z"},
	}
	exp := EngramExport{Version: "0.2.0", ExportedAt: "2026-12-16T00:00:00Z", Observations: obs, Relations: relations}
	res, err := ConvertBytes(mustJSON(t, exp), ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes: %v", err)
	}
	if err := portable.ValidateSnapshot(&res.Snapshot); err != nil {
		t.Fatalf("ValidateSnapshot: %v", err)
	}
	idA := "engram:sync:sync-a"
	idB := "engram:sync:sync-b"
	idC := "engram:sync:sync-c"
	idD := "engram:topic:sanahujadev/skills-agents:topic-d"
	if len(res.Snapshot.Edges) != 2 {
		t.Fatalf("edges = %+v", res.Snapshot.Edges)
	}
	e0 := res.Snapshot.Edges[0]
	if e0.FromID != idB || e0.ToID != idA || e0.Relation != "supersedes" || e0.Layer != 2 || e0.Source != "engram:rel:r1" || e0.Note != "B replaces A" {
		t.Fatalf("edge0 = %+v", e0)
	}
	e1 := res.Snapshot.Edges[1]
	if e1.FromID != idD || e1.ToID != idA || e1.Relation != "supersedes" || e1.Layer != 2 || e1.Source != "engram:rel:r-num" || e1.Note != "D replaces A num" {
		t.Fatalf("edge1 = %+v", e1)
	}
	_ = idC

	rel := res.Report.Relations
	if rel.TotalRelations != 11 || rel.MappedRelations != 2 || rel.UnsupportedRelations != 4 || rel.SkippedRelations != 5 {
		t.Fatalf("relations = %+v", rel)
	}
	if !reflect.DeepEqual(rel.UnsupportedByType, map[string]int{"related": 1, "pending": 1, "not_conflict": 1, "compatible": 1}) {
		t.Fatalf("unsupported = %+v", rel.UnsupportedByType)
	}
	if rel.SkippedDetails == nil || len(rel.SkippedDetails) != rel.SkippedRelations {
		t.Fatalf("skipped details = %d/%d", len(rel.SkippedDetails), rel.SkippedRelations)
	}
	skipByID := map[string]SkippedRelation{}
	for i, s := range rel.SkippedDetails {
		skipByID[s.SyncID] = s
		if i > 0 && rel.SkippedDetails[i-1].SyncID > s.SyncID {
			t.Fatalf("skipped details not sorted at %d: %+v", i, rel.SkippedDetails)
		}
		if s.Relation != "supersedes" {
			t.Fatalf("skipped relation name = %q", s.Relation)
		}
	}
	wantReasons := map[string]string{
		"r-miss":  "endpoint_not_in_snapshot",
		"r-self":  "self_loop",
		"r-layer": "layer_mismatch",
		"r-badts": "invalid_timestamp",
		"r1dup":   "duplicate_edge",
	}
	for id, reason := range wantReasons {
		if s, ok := skipByID[id]; !ok || s.Reason != reason {
			t.Fatalf("skip %s = %+v, want %s", id, s, reason)
		}
	}
	if rel.TotalRelations != rel.MappedRelations+rel.UnsupportedRelations+rel.SkippedRelations {
		t.Fatal("relations equation failed")
	}
	if res.Report.Inventory.TotalExport != res.Report.Inventory.Automatico {
		t.Fatalf("inventory = %+v", res.Report.Inventory)
	}
}

func TestDeterminismSameBytesAndReorderedInput(t *testing.T) {
	// GIVEN the same logical export with observations/relations in different orders
	// WHEN ConvertBytes runs twice on identical bytes and once on reordered bytes
	// THEN identical bytes are byte-equal; reordered bytes equal except input_sha256
	// WHY cross-machine reproducibility must not depend on array order
	baseObs := []EngramObservation{
		{ID: 1, Type: "pattern", Title: "One", Content: "alpha", Project: "skills-agents", SyncID: "d1", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		{ID: 2, Type: "learning", Title: "Two", Content: "beta", Project: "skills-agents", SyncID: "d2", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T02:00:00Z"},
		{ID: 3, Type: "feature", Title: "Feat", Content: "gamma", Project: "skills-agents", SyncID: "d3", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		{ID: 4, Type: "session_summary", Title: "Sum", Content: "summary", Project: "skills-agents", SyncID: "d4", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
		{ID: 5, Type: "pattern", Title: "Del", Content: "del", Project: "skills-agents", SyncID: "d5", CreatedAt: "2026-12-16T01:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z", DeletedAt: ptrStr("2026-12-16T01:00:00Z")},
	}
	baseRel := []EngramRelation{
		{SyncID: "dr1", SourceID: "d2", TargetID: "d1", Relation: "supersedes", Reason: "two replaces one", CreatedAt: "2026-12-16T03:00:00Z"},
		{SyncID: "dr2", SourceID: "d1", TargetID: "d2", Relation: "related", Reason: "r", CreatedAt: "2026-12-16T03:00:00Z"},
	}
	revObs := make([]EngramObservation, len(baseObs))
	for i := range baseObs {
		revObs[len(baseObs)-1-i] = baseObs[i]
	}
	revRel := make([]EngramRelation, len(baseRel))
	for i := range baseRel {
		revRel[len(baseRel)-1-i] = baseRel[i]
	}
	exp1 := EngramExport{Version: "0.2.0", ExportedAt: "2026-12-16T00:00:00Z", Observations: baseObs, Relations: baseRel}
	exp2 := EngramExport{Version: "0.2.0", ExportedAt: "2026-12-16T00:00:00Z", Observations: revObs, Relations: revRel}
	raw1 := mustJSON(t, exp1)
	raw2 := mustJSON(t, exp2)
	if string(raw1) == string(raw2) {
		t.Fatal("reordered raw bytes unexpectedly equal")
	}

	a1, err := ConvertBytes(raw1, ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes a1: %v", err)
	}
	a2, err := ConvertBytes(raw1, ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes a2: %v", err)
	}
	for name, pair := range map[string][2][]byte{
		"snapshot":   {mustJSON(t, a1.Snapshot), mustJSON(t, a2.Snapshot)},
		"report":     {mustJSON(t, a1.Report), mustJSON(t, a2.Report)},
		"quarantine": {mustJSON(t, a1.Quarantine), mustJSON(t, a2.Quarantine)},
	} {
		if string(pair[0]) != string(pair[1]) {
			t.Fatalf("%s differs between identical-byte runs", name)
		}
	}
	if RenderQuarantineMarkdown(a1.Quarantine) != RenderQuarantineMarkdown(a2.Quarantine) {
		t.Fatal("quarantine markdown differs between identical-byte runs")
	}
	if a1.Report.InputSHA256 != sha256Raw(raw1) {
		t.Fatalf("input_sha256 = %q", a1.Report.InputSHA256)
	}

	b, err := ConvertBytes(raw2, ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes b: %v", err)
	}
	if string(mustJSON(t, b.Snapshot)) != string(mustJSON(t, a1.Snapshot)) {
		t.Fatal("snapshot depends on input array order")
	}
	if RenderQuarantineMarkdown(b.Quarantine) != RenderQuarantineMarkdown(a1.Quarantine) {
		t.Fatal("quarantine markdown depends on input array order")
	}
	if string(mustJSON(t, b.Quarantine)) != string(mustJSON(t, a1.Quarantine)) {
		t.Fatal("quarantine items depend on input array order")
	}
	if b.Report.InputSHA256 != sha256Raw(raw2) || b.Report.InputSHA256 == a1.Report.InputSHA256 {
		t.Fatalf("input hashes should differ: %q vs %q", a1.Report.InputSHA256, b.Report.InputSHA256)
	}
	rb := b.Report
	rb.InputSHA256 = a1.Report.InputSHA256
	if string(mustJSON(t, rb)) != string(mustJSON(t, a1.Report)) {
		t.Fatal("report (excluding input_sha256) depends on input array order")
	}
}

func TestDedupAndDeletedAtDefensive(t *testing.T) {
	// GIVEN two observations sharing topic_key (different updated_at) and one soft-deleted row
	// WHEN converting
	// THEN the newest wins, displaced counts as deduplicated_same_key and deleted_at is soft_deleted
	// WHY cross-machine idempotency requires deterministic dedupe and defensive deleted handling
	exp := EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []EngramObservation{
			{ID: 1, Type: "pattern", Title: "older", Content: "old", Project: "skills-agents", TopicKey: "dup", SyncID: "s1", CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-01T00:00:00Z"},
			{ID: 2, Type: "pattern", Title: "newer", Content: "new", Project: "skills-agents", TopicKey: "dup", SyncID: "s2", CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-02T00:00:00Z"},
			{ID: 3, Type: "pattern", Title: "deleted", Content: "del", Project: "skills-agents", SyncID: "s3", CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-03T00:00:00Z", DeletedAt: ptrStr("2026-01-03T00:00:00Z")},
		},
	}
	res, err := ConvertBytes(mustJSON(t, exp), ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes: %v", err)
	}
	if err := portable.ValidateSnapshot(&res.Snapshot); err != nil {
		t.Fatalf("ValidateSnapshot: %v", err)
	}
	if len(res.Snapshot.Nodes) != 1 {
		t.Fatalf("nodes = %d, want 1", len(res.Snapshot.Nodes))
	}
	node := res.Snapshot.Nodes[0]
	if node.ID != "engram:topic:sanahujadev/skills-agents:dup" || node.Title != "newer" || node.Body != "new" || node.Source != "engram:s2" {
		t.Fatalf("node = %+v", node)
	}
	inv := res.Report.Inventory
	if inv.TotalExport != 3 || inv.Automatico != 1 || inv.Cuarentena != 0 || inv.ExcluidasSessionSummary != 0 || inv.OtrasExclusionesReportadas != 2 {
		t.Fatalf("inventory = %+v", inv)
	}
	if !reflect.DeepEqual(inv.OtrasExclusionesByReason, map[string]int{"deduplicated_same_key": 1, "soft_deleted": 1}) {
		t.Fatalf("otras reasons = %+v", inv.OtrasExclusionesByReason)
	}
	if inv.TotalExport != inv.Automatico+inv.Cuarentena+inv.ExcluidasSessionSummary+inv.OtrasExclusionesReportadas {
		t.Fatal("inventory equation failed")
	}
	if len(res.Report.Promotions) != 1 || res.Report.Promotions[0].LocalID != 2 || res.Report.Promotions[0].SyncID != "s2" {
		t.Fatalf("promotions = %+v", res.Report.Promotions)
	}
	if len(res.Quarantine) != 0 {
		t.Fatalf("quarantine = %+v", res.Quarantine)
	}
}

func TestScrubCategoriesAndScanSnapshot(t *testing.T) {
	// GIVEN an export and a manual snapshot carrying all 8 secret/PII categories plus safe example emails
	// WHEN converting and scanning
	// THEN all secrets are redacted in snapshot/quarantine/report, safe emails survive, ScanSnapshot locates leaks
	// WHY RF-04 requires best-effort scrub without exposing literal secrets anywhere
	ghToken := "ghp_" + strings.Repeat("A", 36)
	awsKey := "AKIAIOSFODNN7EXAMPLE"
	awsKey2 := "AKIAZZZZZZZZZZZZZZZZ"
	googleKey := "AIza" + strings.Repeat("B", 35)
	bearer := "Bearer " + strings.Repeat("c", 30)
	privKey := "-----BEGIN RSA PRIVATE KEY-----\nMIIBsecret\n-----END RSA PRIVATE KEY-----"
	credURL := "https://svc:SuperSecretP4ss@internal.corp.example/path"
	inline := "password=InlineSecret123"
	badEmail := "alice@corp.example"
	safe1 := "user@example.com"
	safe2 := "ops@example.org"

	exp := EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []EngramObservation{
			{ID: 1, Type: "pattern", Title: ghToken + " " + badEmail, Content: awsKey + "\n" + googleKey + "\n" + credURL + "\n" + safe1 + " " + safe2, Project: "skills-agents", SyncID: "s1", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T01:00:00Z"},
			{ID: 2, Type: "learning", Title: bearer + " " + inline, Content: privKey, Project: "skills-agents", SyncID: "s2", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T02:00:00Z"},
			{ID: 3, Type: "feature", Title: "Feature " + awsKey2, Content: "quarantine contact carol@corp.example " + safe2, Project: "skills-agents", SyncID: "s3", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		},
		Relations: []EngramRelation{
			{SyncID: "rel1", SourceID: "s2", TargetID: "s1", Relation: "supersedes", Reason: "edge contact bob@corp.example", CreatedAt: "2026-12-16T03:00:00Z"},
		},
	}
	res, err := ConvertBytes(mustJSON(t, exp), ConvertOptions{Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes: %v", err)
	}
	secrets := []string{ghToken, awsKey, awsKey2, googleKey, bearer, privKey, credURL, inline, badEmail, "bob@corp.example", "carol@corp.example"}

	snapJSON := string(mustJSON(t, res.Snapshot))
	reportJSON := string(mustJSON(t, res.Report))
	quarantineJSON := string(mustJSON(t, res.Quarantine))
	md := RenderQuarantineMarkdown(res.Quarantine)
	for _, secret := range secrets {
		if strings.Contains(snapJSON, secret) {
			t.Fatalf("snapshot leaks secret %q", secret)
		}
		if strings.Contains(reportJSON, secret) {
			t.Fatalf("report leaks secret %q", secret)
		}
		if strings.Contains(quarantineJSON, secret) {
			t.Fatalf("quarantine JSON leaks secret %q", secret)
		}
		if strings.Contains(md, secret) {
			t.Fatalf("quarantine markdown leaks secret %q", secret)
		}
	}
	if !strings.Contains(snapJSON, safe1) || !strings.Contains(snapJSON, safe2) {
		t.Fatal("safe @example.* emails must be preserved in the snapshot")
	}
	if !strings.Contains(md, "[REDACTED:aws_access_key]") || !strings.Contains(md, "[REDACTED:email]") {
		t.Fatalf("quarantine markdown missing redactions:\n%s", md)
	}
	if !strings.Contains(md, safe2) {
		t.Fatal("safe example email should survive quarantine rendering")
	}
	if len(res.Quarantine) != 1 {
		t.Fatalf("quarantine = %+v", res.Quarantine)
	}
	q := res.Quarantine[0]
	if strings.Contains(q.Title, awsKey2) || !strings.Contains(q.Title, "[REDACTED:aws_access_key]") {
		t.Fatalf("quarantine title not scrubbed: %q", q.Title)
	}
	if strings.Contains(q.Content, "carol@corp.example") || !strings.Contains(q.Content, "[REDACTED:email]") {
		t.Fatalf("quarantine content not scrubbed: %q", q.Content)
	}

	wantByCategory := map[string]int{
		"github_token":   1,
		"aws_access_key": 2,
		"google_api_key": 1,
		"bearer_token":   1,
		"private_key":    1,
		"credential_url": 1,
		"inline_secret":  1,
		"email":          3,
	}
	if !reflect.DeepEqual(res.Report.Scrub.ByCategory, wantByCategory) {
		t.Fatalf("scrub by category = %+v, want %+v", res.Report.Scrub.ByCategory, wantByCategory)
	}
	total := 0
	for _, c := range wantByCategory {
		total += c
	}
	if res.Report.Scrub.TotalRedactions != total {
		t.Fatalf("total redactions = %d, want %d", res.Report.Scrub.TotalRedactions, total)
	}

	// ScanSnapshot on a clean snapshot (with safe example emails) yields no findings.
	if got := ScanSnapshot(&res.Snapshot); len(got) != 0 {
		t.Fatalf("clean snapshot findings = %+v", got)
	}

	// Dirty manual snapshot: ScanSnapshot locates Title, Body, Source and Note leaks.
	dirty := &portable.Snapshot{
		SchemaVersion: 1,
		ExportedAt:    "2026-12-16T00:00:00Z",
		Filters:       portable.ExportFilters{Layers: []int{2, 3}},
		Repos:         []portable.SnapshotRepo{},
		Nodes: []portable.SnapshotNode{
			{ID: "n1", Layer: 2, Kind: "invariant", Title: ghToken, Body: awsKey + " " + badEmail, Source: bearer, Status: "active", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
			{ID: "n2", Layer: 2, Kind: "invariant", Title: "clean", Body: safe1 + " " + safe2, Source: "engram:ok", Status: "active", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		},
		Edges: []portable.SnapshotEdge{
			{FromID: "n1", ToID: "n2", Relation: "supersedes", Layer: 2, Source: "src " + credURL, Note: inline + "\n" + privKey, CreatedAt: "2026-12-16T00:00:00Z"},
		},
	}
	findings := ScanSnapshot(dirty)
	type key struct{ loc, cat string }
	got := map[key]int{}
	for _, f := range findings {
		got[key{f.Location, f.Category}] += f.Count
	}
	for _, want := range []key{
		{"node:n1:title", "github_token"},
		{"node:n1:body", "aws_access_key"},
		{"node:n1:body", "email"},
		{"node:n1:source", "bearer_token"},
		{"edge:n1->n2:supersedes:source", "credential_url"},
		{"edge:n1->n2:supersedes:note", "inline_secret"},
		{"edge:n1->n2:supersedes:note", "private_key"},
	} {
		if got[want] == 0 {
			t.Fatalf("missing scan finding %+v in %+v", want, findings)
		}
	}
	for k := range got {
		if k.loc == "node:n2:title" || k.loc == "node:n2:body" || k.loc == "node:n2:source" {
			t.Fatalf("clean node n2 reported finding %+v", k)
		}
	}
	if ScanSnapshot(nil) != nil {
		t.Fatal("ScanSnapshot(nil) should return nil")
	}
}

func TestADRPromotionStrictAndNoCodeScanning(t *testing.T) {
	// GIVEN heterogeneous docs/sprints layouts, decoy .go files and observations citing ADRs
	// WHEN converting with RepoRoots
	// THEN only exact implemented ADR-*.md states promote, late state lines and code mentions are ignored
	// WHY RF-03 promotes only on implemented ADRs with zero code scanning
	base := t.TempDir()
	root1 := filepath.Join(base, "repo1")
	root2 := filepath.Join(base, "repo2")
	root3 := filepath.Join(base, "repo3")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/014-memoria-portable/014/adr-014-foo.md"),
		"# ADR-014\n\n| Campo | Valor |\n|---|---|\n| **ID** | ADR-014 |\n| **Estado** | `implementado` |\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/001/adr-s001-special.md"),
		"# ADR-S001\n\n> **Estado**: Implementado\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/006/adr-006-upper.md"),
		"# ADR-006\n\n| **Estado** | IMPLEMENTADO |\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/002/adr-002-vigente.md"),
		"# ADR-002\n\n| **Estado** | vigente |\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/003/adr-003-aprobado.md"),
		"# ADR-003\n\nEstado: aprobado\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/004/adr-004-enimpl.md"),
		"# ADR-004\n\n| **Estado** | en implementación |\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/005/adr-005-late.md"),
		strings.Repeat("# filler\n", 60)+"Estado: implementado\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/notes.go"),
		"// ADR-099 implementado\n// Estado: implementado\n")
	writeTestFile(t, filepath.Join(root1, "docs/sprints/999/adr-099-fake.go"),
		"// Estado: implementado\n// ADR-099\n")
	writeTestFile(t, filepath.Join(root1, "internal/foo.go"),
		"// ADR-099 Estado: implementado\n")
	if err := os.MkdirAll(root2, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root3, "docs/sprints/001/adr-001-old.md"),
		"# ADR-001\n\nEstado: borrador\n")

	slugMap := map[string]string{
		"proj1": "org/repo1",
		"proj2": "org/repo2",
		"proj3": "org/repo3",
		"proj4": "org/repo4",
	}
	obs := []EngramObservation{
		{ID: 1, Type: "decision", Title: "Implements ADR-014", Content: "see ADR-014", Project: "proj1", SyncID: "a1", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 2, Type: "decision", Title: "PDR backing", Content: "nothing", Project: "proj1", TopicKey: "pdr-s001", SyncID: "a2", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 3, Type: "decision", Title: "Mentions ADR-002 only", Content: "ADR-002 is vigente", Project: "proj1", SyncID: "a3", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 4, Type: "decision", Title: "Cites ADR-099 in code", Content: "ADR-099", Project: "proj1", SyncID: "a4", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 5, Type: "decision", Title: "Upper ADR-006", Content: "ADR-006", Project: "proj1", SyncID: "a5", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 6, Type: "decision", Title: "Late ADR-005", Content: "ADR-005", Project: "proj1", SyncID: "a6", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 7, Type: "pattern", Title: "Repo2", Content: "no sprints", Project: "proj2", SyncID: "a7", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 8, Type: "pattern", Title: "ADR-001 but draft", Content: "ADR-001", Project: "proj3", SyncID: "a8", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		{ID: 9, Type: "pattern", Title: "ADR-014 elsewhere", Content: "ADR-014", Project: "proj4", SyncID: "a9", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
	}
	exp := EngramExport{Version: "0.2.0", ExportedAt: "2026-12-16T00:00:00Z", Observations: obs}
	res, err := ConvertBytes(mustJSON(t, exp), ConvertOptions{
		SlugMap:   slugMap,
		RepoRoots: map[string]string{"org/repo1": root1, "org/repo2": root2, "org/repo3": root3},
		Now:       fixedNow,
	})
	if err != nil {
		t.Fatalf("ConvertBytes: %v", err)
	}
	if err := portable.ValidateSnapshot(&res.Snapshot); err != nil {
		t.Fatalf("ValidateSnapshot: %v", err)
	}
	if len(res.Snapshot.Nodes) != 9 {
		t.Fatalf("nodes = %d, want 9", len(res.Snapshot.Nodes))
	}
	promos := promotionMap(res.Report.Promotions)
	if len(res.Report.Promotions) != 9 {
		t.Fatalf("promotions = %d, want 9", len(res.Report.Promotions))
	}
	checks := []struct {
		id      string
		status  string
		motivo  string
		adrPath string
	}{
		{"engram:sync:a1", "active", "matched_adr_implementado", "docs/sprints/014-memoria-portable/014/adr-014-foo.md"},
		{"engram:topic:org/repo1:pdr-s001", "active", "matched_adr_implementado", "docs/sprints/001/adr-s001-special.md"},
		{"engram:sync:a3", "needs_review", "sin_respaldo_adr_implementado", ""},
		{"engram:sync:a4", "needs_review", "sin_respaldo_adr_implementado", ""},
		{"engram:sync:a5", "active", "matched_adr_implementado", "docs/sprints/006/adr-006-upper.md"},
		{"engram:sync:a6", "needs_review", "sin_respaldo_adr_implementado", ""},
		{"engram:sync:a7", "needs_review", "repo_sin_adrs", ""},
		{"engram:sync:a8", "needs_review", "sin_respaldo_adr_implementado", ""},
		{"engram:sync:a9", "needs_review", "repo_no_local", ""},
	}
	byNode := nodeMap(res.Snapshot)
	for _, c := range checks {
		p, ok := promos[c.id]
		if !ok {
			t.Fatalf("missing promotion for %s", c.id)
		}
		if p.StatusFinal != c.status || p.Motivo != c.motivo || p.ADRPath != c.adrPath {
			t.Fatalf("promotion %s = %+v, want %+v", c.id, p, c)
		}
		if byNode[c.id].Status != c.status {
			t.Fatalf("node %s status = %s, want %s", c.id, byNode[c.id].Status, c.status)
		}
	}
	if res.Report.Promotions[0].NodeID > res.Report.Promotions[len(res.Report.Promotions)-1].NodeID {
		t.Fatal("promotions not sorted by node_id")
	}

	c1 := res.Report.ADRCorpus["org/repo1"]
	wantPaths := []string{
		"docs/sprints/001/adr-s001-special.md",
		"docs/sprints/006/adr-006-upper.md",
		"docs/sprints/014-memoria-portable/014/adr-014-foo.md",
	}
	if c1.RepoRoot != root1 || !reflect.DeepEqual(c1.ImplementedADRs, wantPaths) {
		t.Fatalf("repo1 corpus = %+v", c1)
	}
	if c2, ok := res.Report.ADRCorpus["org/repo2"]; !ok || c2.RepoRoot != root2 || c2.ImplementedADRs == nil || len(c2.ImplementedADRs) != 0 {
		t.Fatalf("repo2 corpus = %+v", res.Report.ADRCorpus["org/repo2"])
	}
	if c3, ok := res.Report.ADRCorpus["org/repo3"]; !ok || c3.RepoRoot != root3 || len(c3.ImplementedADRs) != 0 {
		t.Fatalf("repo3 corpus = %+v", res.Report.ADRCorpus["org/repo3"])
	}
	if c4, ok := res.Report.ADRCorpus["org/repo4"]; !ok || c4.RepoRoot != "" || len(c4.ImplementedADRs) != 0 {
		t.Fatalf("repo4 corpus = %+v", res.Report.ADRCorpus["org/repo4"])
	}
}

func TestDefaultSlugMapValidationParseAndRender(t *testing.T) {
	// GIVEN the default slug map, invalid maps/JSON and unsorted quarantine items
	// WHEN validating, parsing and rendering
	// THEN the map is exact, invalid values/JSON fail, custom maps apply, and rendering is deterministic/scrubbed
	// WHY the MS1 API boundary must fail closed and remain safe for MS2
	want := map[string]string{
		"sanahuja-dev-backend":         "sanahujadev/sanahuja-dev-backend",
		"skills-agents":                "sanahujadev/skills-agents",
		"v0-dynamo-db-admin-dashboard": "sanahujadev/v0-dynamo-db-admin-dashboard",
		"agentes-n8n":                  "sanahujadev/agentes-n8n",
		"casa-lipa-web":                "sanahujadev/casa-lipa-web",
		"admin-tenant-vv":              "sanahujadev/admin-tenant-vv",
		"domino-online":                "sanahujadev/dominio-online",
		"dominio-online":               "sanahujadev/dominio-online",
	}
	dm := DefaultSlugMap()
	if !reflect.DeepEqual(dm, want) {
		t.Fatalf("DefaultSlugMap = %+v", dm)
	}
	if err := ValidateSlugMap(dm); err != nil {
		t.Fatalf("ValidateSlugMap(default): %v", err)
	}
	if err := ValidateSlugMap(map[string]string{"x": "bad slug"}); err == nil {
		t.Fatal("expected invalid slug error")
	}
	if err := ValidateSlugMap(map[string]string{"x": "owner/"}); err == nil {
		t.Fatal("expected invalid slug error")
	}
	if err := ValidateSlugMap(map[string]string{}); err != nil {
		t.Fatalf("empty map should be valid: %v", err)
	}

	validRaw := []byte(`{"version":"0.2.0","exported_at":"2026-12-16T00:00:00Z","observations":[],"relations":[]}`)
	exp, sha, err := ParseExport(validRaw)
	if err != nil {
		t.Fatalf("ParseExport: %v", err)
	}
	if exp.Version != "0.2.0" || sha != sha256Raw(validRaw) || len(sha) != 64 {
		t.Fatalf("parsed = %+v sha=%q", exp, sha)
	}
	for _, bad := range [][]byte{nil, []byte("null"), []byte("[]"), []byte("{bad")} {
		if _, _, err := ParseExport(bad); err == nil {
			t.Fatalf("expected ParseExport error for %q", bad)
		}
	}
	if _, err := ConvertBytes([]byte("[]"), ConvertOptions{}); err == nil {
		t.Fatal("expected ConvertBytes error on invalid root")
	}

	customExp := EngramExport{
		Version:    "0.2.0",
		ExportedAt: "2026-12-16T00:00:00Z",
		Observations: []EngramObservation{
			{ID: 1, Type: "pattern", Title: "Custom", Content: "body", Project: "proj", CreatedAt: "2026-12-16T00:00:00Z", UpdatedAt: "2026-12-16T00:00:00Z"},
		},
	}
	res, err := ConvertBytes(mustJSON(t, customExp), ConvertOptions{SlugMap: map[string]string{"proj": "myorg/myrepo"}, Now: fixedNow})
	if err != nil {
		t.Fatalf("ConvertBytes custom map: %v", err)
	}
	if len(res.Snapshot.Repos) != 1 || res.Snapshot.Repos[0].Slug != "myorg/myrepo" {
		t.Fatalf("custom repos = %+v", res.Snapshot.Repos)
	}
	if len(res.Snapshot.Nodes) != 1 || res.Snapshot.Nodes[0].RepoSlug == nil || *res.Snapshot.Nodes[0].RepoSlug != "myorg/myrepo" {
		t.Fatalf("custom nodes = %+v", res.Snapshot.Nodes)
	}
	if !strings.HasPrefix(res.Snapshot.Nodes[0].ID, "engram:hash:myorg/myrepo:") {
		t.Fatalf("hash id = %q", res.Snapshot.Nodes[0].ID)
	}

	items := []QuarantineItem{
		{Project: "b", SyncID: "s2", LocalID: 2, Type: "feature", Reason: "unknown_or_ambiguous_type", Title: "second", Content: "x"},
		{Project: "a", SyncID: "s2", LocalID: 9, Type: "feature", Reason: "unknown_or_ambiguous_type", Title: "secret AKIAIOSFODNN7EXAMPLE", Content: "mail carol@corp.example"},
		{Project: "a", SyncID: "s1", LocalID: 1, Type: "pattern", Reason: "unmapped_project", Title: "first", Content: "x"},
	}
	md1 := RenderQuarantineMarkdown(items)
	md2 := RenderQuarantineMarkdown(items)
	if md1 != md2 {
		t.Fatal("RenderQuarantineMarkdown is not deterministic")
	}
	if strings.Contains(md1, "AKIAIOSFODNN7EXAMPLE") || strings.Contains(md1, "carol@corp.example") {
		t.Fatalf("render leaked a secret:\n%s", md1)
	}
	if !strings.Contains(md1, "[REDACTED:aws_access_key]") || !strings.Contains(md1, "[REDACTED:email]") {
		t.Fatalf("render missing redactions:\n%s", md1)
	}
	idxFirst := strings.Index(md1, "first")
	idxSecret := strings.Index(md1, "second")
	idxA9 := strings.Index(md1, "sync_id: s2")
	if idxFirst < 0 || idxSecret < 0 || idxA9 < 0 || idxFirst > idxSecret {
		t.Fatalf("unexpected quarantine order:\n%s", md1)
	}
	if md := RenderQuarantineMarkdown(nil); !strings.Contains(md, "Total: 0") {
		t.Fatalf("empty render = %q", md)
	}
}
