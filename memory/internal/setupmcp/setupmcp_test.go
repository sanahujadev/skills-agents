package setupmcp

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var backupPattern = regexp.MustCompile(`\.bak\.\d{8}T\d{6}Z\.[0-9a-f]{4}$`)

type opencodeEntry struct {
	Enabled bool     `json:"enabled"`
	Type    string   `json:"type"`
	Command []string `json:"command"`
}

type antigravityEntry struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func writeFileMode(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	return string(data)
}

func backupFiles(t *testing.T, cfg string) []string {
	t.Helper()
	matches, err := filepath.Glob(cfg + ".bak.*")
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}
	return matches
}

func decodeRoot(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	var root map[string]json.RawMessage
	if err := json.Unmarshal([]byte(readFile(t, path)), &root); err != nil {
		t.Fatalf("decode root: %v", err)
	}
	return root
}

func TestRunOpenCodePreservesOthersAndBackup(t *testing.T) {
	// GIVEN an OpenCode config with context7, engram, extra root keys and a stale managed entry
	dir := t.TempDir()
	cfg := filepath.Join(dir, "opencode.json")
	bin := filepath.Join(dir, "skills-memory")
	original := `{
  "theme": "dark",
  "mcp": {
    "context7": {"type": "local", "command": ["ctx"]},
    "engram": {"type": "local", "command": ["engram"]},
    "skills-memory-architect": {"enabled": false, "type": "local", "command": ["old"]}
  }
}
`
	writeFileMode(t, cfg, original, 0o640)

	// WHEN merging as opencode
	report, err := Run(Options{Client: ClientOpenCode, BinPath: bin, OpenCodeConfig: cfg})
	// THEN it updates, creates a 0600 backup, preserves unrelated keys and preserves the file mode
	// WHY foreign MCP entries must never be lost and the original must be recoverable
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Results) != 1 || report.Results[0].Status != StatusUpdated {
		t.Fatalf("results = %+v", report.Results)
	}
	backup := report.Results[0].BackupPath
	if !backupPattern.MatchString(backup) {
		t.Fatalf("backup path = %q", backup)
	}
	if got := readFile(t, backup); got != original {
		t.Fatal("backup content differs from the original")
	}
	info, err := os.Stat(backup)
	if err != nil {
		t.Fatalf("Stat backup: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("backup mode = %o, want 600", info.Mode().Perm())
	}
	cfgInfo, err := os.Stat(cfg)
	if err != nil {
		t.Fatalf("Stat cfg: %v", err)
	}
	if cfgInfo.Mode().Perm() != 0o640 {
		t.Fatalf("config mode = %o, want 640", cfgInfo.Mode().Perm())
	}

	root := decodeRoot(t, cfg)
	if !reflect.DeepEqual(jsonValue(t, root["theme"]), any("dark")) {
		t.Fatalf("root theme not preserved: %s", root["theme"])
	}
	var container map[string]json.RawMessage
	if err := json.Unmarshal(root["mcp"], &container); err != nil {
		t.Fatalf("decode mcp: %v", err)
	}
	bctx := mustJSON(t, map[string]any{"type": "local", "command": []string{"ctx"}})
	if !reflect.DeepEqual(jsonValue(t, container["context7"]), jsonValue(t, bctx)) {
		t.Fatalf("context7 not preserved: %s", container["context7"])
	}
	beng := mustJSON(t, map[string]any{"type": "local", "command": []string{"engram"}})
	if !reflect.DeepEqual(jsonValue(t, container["engram"]), jsonValue(t, beng)) {
		t.Fatalf("engram not preserved: %s", container["engram"])
	}
	var arch opencodeEntry
	if err := json.Unmarshal(container["skills-memory-architect"], &arch); err != nil {
		t.Fatalf("decode architect: %v", err)
	}
	want := opencodeEntry{Enabled: true, Type: "local", Command: []string{bin, "mcp", "--role", "architect"}}
	if !reflect.DeepEqual(arch, want) {
		t.Fatalf("architect = %+v, want %+v", arch, want)
	}
}

func TestRunSemanticIdempotencyAndExtraFields(t *testing.T) {
	// GIVEN a config already updated but reformatted, and a managed entry with an extra field
	dir := t.TempDir()
	bin := filepath.Join(dir, "skills-memory")
	cfg := filepath.Join(dir, "opencode.json")
	writeFileMode(t, cfg, `{"mcp":{}}`, 0o600)
	if _, err := Run(Options{Client: ClientOpenCode, BinPath: bin, OpenCodeConfig: cfg}); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	backupCount := len(backupFiles(t, cfg))

	// Recompact the file: same semantics, different formatting.
	var root map[string]any
	if err := json.Unmarshal([]byte(readFile(t, cfg)), &root); err != nil {
		t.Fatalf("decode: %v", err)
	}
	compact, err := json.Marshal(root)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	writeFileMode(t, cfg, string(compact), 0o600)

	// WHEN merging again
	report, err := Run(Options{Client: ClientOpenCode, BinPath: bin, OpenCodeConfig: cfg})
	// THEN it is unchanged and creates no extra backup
	// WHY idempotency is semantic, not textual
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if report.Results[0].Status != StatusUnchanged || report.Results[0].BackupPath != "" {
		t.Fatalf("second result = %+v", report.Results[0])
	}
	if got := len(backupFiles(t, cfg)); got != backupCount {
		t.Fatalf("backups = %d, want %d", got, backupCount)
	}

	// GIVEN a managed entry with an extra user field
	root = map[string]any{}
	if err := json.Unmarshal([]byte(readFile(t, cfg)), &root); err != nil {
		t.Fatalf("decode2: %v", err)
	}
	container := root["mcp"].(map[string]any)
	container["skills-memory-architect"].(map[string]any)["extra"] = true
	modified, err := json.Marshal(root)
	if err != nil {
		t.Fatalf("marshal2: %v", err)
	}
	writeFileMode(t, cfg, string(modified), 0o600)

	// WHEN merging
	report, err = Run(Options{Client: ClientOpenCode, BinPath: bin, OpenCodeConfig: cfg})
	// THEN the managed entry is replaced by the canonical one (extra fields dropped)
	// WHY managed entries are owned by the tool (documented)
	if err != nil {
		t.Fatalf("third Run: %v", err)
	}
	if report.Results[0].Status != StatusUpdated {
		t.Fatalf("third result = %+v", report.Results[0])
	}
	rootRaw := decodeRoot(t, cfg)
	var containerRaw map[string]json.RawMessage
	if err := json.Unmarshal(rootRaw["mcp"], &containerRaw); err != nil {
		t.Fatalf("decode mcp3: %v", err)
	}
	var arch map[string]any
	if err := json.Unmarshal(containerRaw["skills-memory-architect"], &arch); err != nil {
		t.Fatalf("decode arch3: %v", err)
	}
	if _, ok := arch["extra"]; ok {
		t.Fatalf("managed entry kept extra field: %+v", arch)
	}
}

func TestRunDryRunDoesNotWrite(t *testing.T) {
	// GIVEN a config requiring an update and DryRun=true
	dir := t.TempDir()
	cfg := filepath.Join(dir, "opencode.json")
	original := "{\n  \"mcp\": {\"context7\": {\"command\": [\"ctx\"]}}\n}\n"
	writeFileMode(t, cfg, original, 0o600)

	// WHEN merging with DryRun
	report, err := Run(Options{Client: ClientOpenCode, BinPath: "/bin/skills-memory", OpenCodeConfig: cfg, DryRun: true})
	// THEN it reports would_update, writes nothing and creates no backup
	// WHY dry-run must be a pure preview
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	res := report.Results[0]
	if !report.DryRun || res.Status != StatusWouldUpdate || res.BackupPath != "" || res.Snippet == "" {
		t.Fatalf("result = %+v (report dry=%t)", res, report.DryRun)
	}
	if got := readFile(t, cfg); got != original {
		t.Fatal("dry-run modified the config")
	}
	if got := len(backupFiles(t, cfg)); got != 0 {
		t.Fatalf("dry-run created %d backups", got)
	}
}

func TestRunSkippedMissing(t *testing.T) {
	// GIVEN a nonexistent config path
	dir := t.TempDir()
	cfg := filepath.Join(dir, "missing.json")
	bin := "/opt/skills-agents/skills-memory"

	// WHEN merging
	report, err := Run(Options{Client: ClientOpenCode, BinPath: bin, OpenCodeConfig: cfg})
	// THEN it is skipped_missing, no file is created and a rendered snippet is returned
	// WHY we never create configs for tools that are not installed
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	res := report.Results[0]
	if res.Status != StatusSkippedMissing || res.Snippet == "" {
		t.Fatalf("result = %+v", res)
	}
	if !strings.Contains(res.Snippet, bin) || !strings.Contains(res.Snippet, "skills-memory-architect") {
		t.Fatalf("snippet missing wiring: %s", res.Snippet)
	}
	if _, statErr := os.Stat(cfg); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("config was created: %v", statErr)
	}
}

func TestRunFailClosed(t *testing.T) {
	cases := []struct {
		name      string
		client    string
		content   string
		wantErr   error
		wantStats string
	}{
		{"root null", ClientOpenCode, "null\n", errInvalidJSON, StatusErrorInvalidJSON},
		{"root array", ClientOpenCode, "[]\n", errInvalidJSON, StatusErrorInvalidJSON},
		{"jsonc comment", ClientOpenCode, "{\n  // note\n  \"mcp\": {}\n}\n", errInvalidJSON, StatusErrorInvalidJSON},
		{"truncated", ClientOpenCode, "{\"mcp\": {\n", errInvalidJSON, StatusErrorInvalidJSON},
		{"container null", ClientOpenCode, "{\"mcp\": null}\n", errInvalidContainer, StatusErrorInvalidContainer},
		{"container array", ClientOpenCode, "{\"mcp\": []}\n", errInvalidContainer, StatusErrorInvalidContainer},
		{"container string", ClientAntigravity, "{\"mcpServers\": \"x\"}\n", errInvalidContainer, StatusErrorInvalidContainer},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// GIVEN a corrupt or structurally invalid config
			dir := t.TempDir()
			cfg := filepath.Join(dir, "config.json")
			writeFileMode(t, cfg, tc.content, 0o600)

			// WHEN merging
			report, err := Run(Options{Client: tc.client, BinPath: "/bin/skills-memory", OpenCodeConfig: cfg, AntigravityConfig: cfg})
			// THEN it fails closed with the expected error/status, leaving the file and backups untouched
			// WHY invalid user configs must never be rewritten (fail-closed)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if report == nil || len(report.Results) != 1 || report.Results[0].Status != tc.wantStats {
				t.Fatalf("report = %+v", report)
			}
			if report.Results[0].Snippet == "" {
				t.Fatal("fail-closed result must include a snippet")
			}
			if got := readFile(t, cfg); got != tc.content {
				t.Fatal("invalid config was modified")
			}
			if got := len(backupFiles(t, cfg)); got != 0 {
				t.Fatalf("fail-closed created %d backups", got)
			}
		})
	}
}

func TestRunAntigravitySchema(t *testing.T) {
	// GIVEN an Antigravity config with engram and an extra root key
	dir := t.TempDir()
	cfg := filepath.Join(dir, "mcp_config.json")
	bin := filepath.Join(dir, "skills-memory")
	writeFileMode(t, cfg, `{"version":1,"mcpServers":{"engram":{"command":"engram","args":[]}}}`, 0o600)

	// WHEN merging as antigravity
	report, err := Run(Options{Client: ClientAntigravity, BinPath: bin, AntigravityConfig: cfg})
	// THEN it injects command+args entries and preserves engram/root keys
	// WHY Antigravity uses a different (command, args) shape
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Results[0].Status != StatusUpdated {
		t.Fatalf("result = %+v", report.Results[0])
	}
	root := decodeRoot(t, cfg)
	var version any
	if err := json.Unmarshal(root["version"], &version); err != nil || version.(float64) != 1 {
		t.Fatalf("root version not preserved: %s", root["version"])
	}
	var container map[string]json.RawMessage
	if err := json.Unmarshal(root["mcpServers"], &container); err != nil {
		t.Fatalf("decode mcpServers: %v", err)
	}
	if _, ok := container["engram"]; !ok {
		t.Fatal("engram not preserved")
	}
	var arch antigravityEntry
	if err := json.Unmarshal(container["skills-memory-architect"], &arch); err != nil {
		t.Fatalf("decode architect: %v", err)
	}
	want := antigravityEntry{Command: bin, Args: []string{"mcp", "--role", "architect"}}
	if !reflect.DeepEqual(arch, want) {
		t.Fatalf("architect = %+v, want %+v", arch, want)
	}
}

func TestRunEmptyConfigInitializes(t *testing.T) {
	// GIVEN an empty (0-byte) Antigravity config, as a fresh install leaves it
	dir := t.TempDir()
	cfg := filepath.Join(dir, "mcp_config.json")
	bin := filepath.Join(dir, "skills-memory")
	writeFileMode(t, cfg, "", 0o600)

	// WHEN merging as antigravity
	report, err := Run(Options{Client: ClientAntigravity, BinPath: bin, AntigravityConfig: cfg})
	// THEN it initializes {} and writes the managed entries (with a backup)
	// WHY an empty file is "no config yet", not corrupt (ISSUE-004 / ADR-016 Addendum)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	res := report.Results[0]
	if res.Status != StatusUpdated || res.BackupPath == "" {
		t.Fatalf("result = %+v", res)
	}
	root := decodeRoot(t, cfg)
	var container map[string]json.RawMessage
	if err := json.Unmarshal(root["mcpServers"], &container); err != nil {
		t.Fatalf("decode mcpServers: %v", err)
	}
	if len(container) != 2 {
		t.Fatalf("mcpServers has %d entries, want 2: %+v", len(container), container)
	}
	for _, key := range []string{"skills-memory-architect", "skills-memory-reviewer"} {
		if _, ok := container[key]; !ok {
			t.Fatalf("missing %s", key)
		}
	}

	// WHEN running again on the now-populated config
	report, err = Run(Options{Client: ClientAntigravity, BinPath: bin, AntigravityConfig: cfg})
	// THEN it is idempotent (unchanged)
	// WHY setup-mcp must be safe to re-run
	if err != nil {
		t.Fatalf("Run again: %v", err)
	}
	if report.Results[0].Status != StatusUnchanged {
		t.Fatalf("second run = %+v", report.Results[0])
	}
}

func TestRunAllClientsAndInvalidClient(t *testing.T) {
	// GIVEN both configs
	dir := t.TempDir()
	bin := filepath.Join(dir, "skills-memory")
	oc := filepath.Join(dir, "opencode.json")
	ag := filepath.Join(dir, "mcp_config.json")
	writeFileMode(t, oc, `{"mcp":{}}`, 0o600)
	writeFileMode(t, ag, `{"mcpServers":{}}`, 0o600)

	// WHEN merging all clients
	report, err := Run(Options{Client: ClientAll, BinPath: bin, OpenCodeConfig: oc, AntigravityConfig: ag})
	// THEN both are updated in a stable order
	// WHY the default client is all
	if err != nil {
		t.Fatalf("Run all: %v", err)
	}
	if len(report.Results) != 2 || report.Results[0].Client != ClientOpenCode || report.Results[1].Client != ClientAntigravity {
		t.Fatalf("results = %+v", report.Results)
	}

	// WHEN the client is unknown
	_, err = Run(Options{Client: "bogus", BinPath: bin})
	// THEN it returns ErrInvalidClient and no report
	// WHY the CLI maps this to exit 2 before touching files
	if !errors.Is(err, ErrInvalidClient) {
		t.Fatalf("err = %v, want ErrInvalidClient", err)
	}
}

func TestResolveBinPathAndRenderSnippet(t *testing.T) {
	// GIVEN explicit and implicit bin paths
	explicit := filepath.Join(t.TempDir(), "skills-memory")
	abs, err := ResolveBinPath(explicit)
	if err != nil {
		t.Fatalf("ResolveBinPath explicit: %v", err)
	}
	if !filepath.IsAbs(abs) {
		t.Fatalf("explicit path not absolute: %q", abs)
	}
	implicit, err := ResolveBinPath("")
	if err != nil {
		t.Fatalf("ResolveBinPath implicit: %v", err)
	}
	if implicit == "" || !filepath.IsAbs(implicit) {
		t.Fatalf("implicit path = %q", implicit)
	}

	// WHEN rendering snippets
	oc, err := RenderSnippet(ClientOpenCode, explicit)
	if err != nil {
		t.Fatalf("RenderSnippet opencode: %v", err)
	}
	ag, err := RenderSnippet(ClientAntigravity, explicit)
	if err != nil {
		t.Fatalf("RenderSnippet antigravity: %v", err)
	}
	// THEN each matches its expected container/schema
	// WHY snippets are the safe fallback for missing configs
	if !strings.Contains(oc, "\"mcp\"") || !strings.Contains(oc, "\"type\": \"local\"") || !strings.Contains(oc, explicit) {
		t.Fatalf("opencode snippet = %s", oc)
	}
	if !strings.Contains(ag, "\"mcpServers\"") || !strings.Contains(ag, "\"args\"") || !strings.Contains(ag, explicit) {
		t.Fatalf("antigravity snippet = %s", ag)
	}
	if _, err := RenderSnippet(ClientAll, explicit); !errors.Is(err, ErrInvalidClient) {
		t.Fatalf("RenderSnippet(all) err = %v", err)
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return data
}

func jsonValue(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return v
}
