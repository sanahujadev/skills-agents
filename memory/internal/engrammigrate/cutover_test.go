package engrammigrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func cutoverWrite(t *testing.T, path string, mode os.FileMode, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod %s: %v", path, err)
	}
}

func cutoverRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

func cutoverUnmarshal(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v\n%s", err, raw)
	}
	return out
}

func cutoverBackups(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*.bak.*"))
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	sort.Strings(matches)
	return matches
}

func cutoverTemps(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, ".engram-migrate-cutover-*.tmp"))
	if err != nil {
		t.Fatalf("glob temps: %v", err)
	}
	return matches
}

func cutoverMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.Mode()
}

const openCodeFixture = `{
  "theme": "dark",
  "mcp": {
    "engram": {"type": "local", "command": ["engram"]},
    "gentle-ai-engram": {"type": "local"},
    "gentle-ai-engram_engram": {"type": "local"},
    "gentle-ai-engram_extra": {"type": "local"},
    "context7": {"type": "remote", "url": "https://example.invalid/context7"},
    "skills-memory-architect": {"type": "local", "command": ["skills-memory"]},
    "skills-memory-reviewer": {"type": "local", "command": ["skills-memory"]},
    "my-engram-notes": {"type": "local", "note": "decoy"},
    "engram-archive": {"type": "local", "note": "decoy2"}
  }
}`

const antigravityFixture = `{
  "rootKey": {"nested": [1, 2, 3]},
  "mcpServers": {
    "engram": {"command": "engram"},
    "gentle-ai-engram": {"command": "engram"},
    "gentle-ai-engram_engram": {"command": "engram"},
    "gentle-ai-engram_extra": {"command": "engram"},
    "context7": {"url": "https://example.invalid/context7"},
    "skills-memory-architect": {"command": "skills-memory"},
    "skills-memory-reviewer": {"command": "skills-memory"},
    "my-engram-notes": {"note": "decoy"},
    "engram-archive": {"note": "decoy2"}
  }
}`

const wantRemovedKeysAll = "engram,gentle-ai-engram,gentle-ai-engram_engram,gentle-ai-engram_extra"

func TestDisableEngramOpenCodeAntigravityBackupAndSemantics(t *testing.T) {
	// GIVEN OpenCode (XDG_CONFIG_HOME) and Antigravity configs with exact Engram keys, decoys and root keys
	// WHEN DisableEngram runs without an explicit client (defaults to all) with a fixed Now clock
	// THEN only exact Engram keys are removed, other values stay semantically equal, backups are 0600 exact
	//      with the deterministic timestamp, mode is preserved, and default path helpers match setupmcp
	// WHY I2/I3/M1/M3: strict key matching, semantic preservation, deterministic backups and XDG defaults
	tmp := t.TempDir()
	xdg := filepath.Join(tmp, "xdg")
	home := filepath.Join(tmp, "home")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("HOME", home)

	openCodeDefault, err := DefaultOpenCodeConfigPath()
	if err != nil {
		t.Fatalf("DefaultOpenCodeConfigPath: %v", err)
	}
	if want := filepath.Join(xdg, "opencode", "opencode.json"); openCodeDefault != want {
		t.Fatalf("DefaultOpenCodeConfigPath = %q, want %q", openCodeDefault, want)
	}
	antigravityDefault, err := DefaultAntigravityConfigPath()
	if err != nil {
		t.Fatalf("DefaultAntigravityConfigPath: %v", err)
	}
	if want := filepath.Join(home, ".gemini", "config", "mcp_config.json"); antigravityDefault != want {
		t.Fatalf("DefaultAntigravityConfigPath = %q, want %q", antigravityDefault, want)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	openCodeNoXDG, err := DefaultOpenCodeConfigPath()
	if err != nil {
		t.Fatalf("DefaultOpenCodeConfigPath (no XDG): %v", err)
	}
	if want := filepath.Join(home, ".config", "opencode", "opencode.json"); openCodeNoXDG != want {
		t.Fatalf("DefaultOpenCodeConfigPath (no XDG) = %q, want %q", openCodeNoXDG, want)
	}

	openCodePath := filepath.Join(tmp, "opencode", "opencode.json")
	antigravityPath := filepath.Join(tmp, "antigravity", "mcp_config.json")
	cutoverWrite(t, openCodePath, 0o640, openCodeFixture)
	cutoverWrite(t, antigravityPath, 0o600, antigravityFixture)

	report, err := DisableEngram(DisableEngramOptions{
		OpenCodeConfig:    openCodePath,
		AntigravityConfig: antigravityPath,
		Now:               fixedNow,
	})
	if err != nil {
		t.Fatalf("DisableEngram: %v", err)
	}
	if report.DryRun || len(report.Results) != 2 {
		t.Fatalf("report = %+v", report)
	}
	if report.Results[0].Client != ClientOpenCode || report.Results[1].Client != ClientAntigravity {
		t.Fatalf("result order = %+v", report.Results)
	}

	wantBackupRe := regexp.MustCompile(`^\.bak\.20300102T030405Z\.[0-9a-f]{4}$`)
	for i, tc := range []struct {
		result      ClientCutoverResult
		path        string
		container   string
		origFixture string
		wantMode    os.FileMode
	}{
		{report.Results[0], openCodePath, "mcp", openCodeFixture, 0o640},
		{report.Results[1], antigravityPath, "mcpServers", antigravityFixture, 0o600},
	} {
		res := tc.result
		if res.ConfigPath != tc.path || res.ContainerKey != tc.container || res.Action != "updated" {
			t.Fatalf("result[%d] = %+v", i, res)
		}
		if got := strings.Join(res.RemovedKeys, ","); got != wantRemovedKeysAll {
			t.Fatalf("removed_keys[%d] = %q, want %q", i, got, wantRemovedKeysAll)
		}
		if res.BackupPath == "" || !strings.HasPrefix(res.BackupPath, tc.path) {
			t.Fatalf("backup_path[%d] = %q", i, res.BackupPath)
		}
		suffix := strings.TrimPrefix(res.BackupPath, tc.path)
		if !wantBackupRe.MatchString(suffix) {
			t.Fatalf("backup suffix[%d] = %q, want %s", i, suffix, wantBackupRe)
		}
		if mode := cutoverMode(t, res.BackupPath).Perm(); mode != 0o600 {
			t.Fatalf("backup mode[%d] = %o, want 600", i, mode)
		}
		if !bytes.Equal(cutoverRead(t, res.BackupPath), []byte(tc.origFixture)) {
			t.Fatalf("backup content[%d] differs from original", i)
		}
		if mode := cutoverMode(t, tc.path).Perm(); mode != tc.wantMode {
			t.Fatalf("updated mode[%d] = %o, want %o", i, mode, tc.wantMode)
		}
		got := cutoverUnmarshal(t, cutoverRead(t, tc.path))
		var orig map[string]any
		if err := json.Unmarshal([]byte(tc.origFixture), &orig); err != nil {
			t.Fatalf("unmarshal fixture: %v", err)
		}
		if !reflect.DeepEqual(got["rootKey"], orig["rootKey"]) {
			t.Fatalf("rootKey changed for %s: got %#v want %#v", tc.path, got["rootKey"], orig["rootKey"])
		}
		if got["theme"] != orig["theme"] {
			t.Fatalf("root theme changed for %s: %v", tc.path, got["theme"])
		}
		origContainer, _ := orig[tc.container].(map[string]any)
		gotContainer, ok := got[tc.container].(map[string]any)
		if !ok || gotContainer == nil {
			t.Fatalf("container %q missing/not object for %s: %#v", tc.container, tc.path, got[tc.container])
		}
		for _, removed := range strings.Split(wantRemovedKeysAll, ",") {
			if _, exists := gotContainer[removed]; exists {
				t.Fatalf("key %q was not removed from %s", removed, tc.path)
			}
		}
		for _, kept := range []string{"context7", "skills-memory-architect", "skills-memory-reviewer", "my-engram-notes", "engram-archive"} {
			if !reflect.DeepEqual(gotContainer[kept], origContainer[kept]) {
				t.Fatalf("kept key %q changed for %s: got %#v want %#v", kept, tc.path, gotContainer[kept], origContainer[kept])
			}
		}
		if len(gotContainer) != 5 {
			t.Fatalf("unexpected remaining keys for %s: %#v", tc.path, gotContainer)
		}
		if temps := cutoverTemps(t, filepath.Dir(tc.path)); len(temps) != 0 {
			t.Fatalf("leftover temps for %s: %v", tc.path, temps)
		}
		if backups := cutoverBackups(t, filepath.Dir(tc.path)); len(backups) != 1 {
			t.Fatalf("backups for %s = %v, want 1", tc.path, backups)
		}
	}
}

func TestDisableEngramIdempotentSecondRun(t *testing.T) {
	// GIVEN a config that was just updated by DisableEngram
	// WHEN DisableEngram runs a second time with the same options
	// THEN the action is unchanged with non-nil empty RemovedKeys/BackupPath, no backup is created
	//      and the file content and mtime stay identical
	// WHY idempotency must avoid churn, extra backups and timestamp changes
	tmp := t.TempDir()
	configPath := filepath.Join(tmp, "opencode.json")
	cutoverWrite(t, configPath, 0o600, openCodeFixture)
	opts := DisableEngramOptions{Client: ClientOpenCode, OpenCodeConfig: configPath, Now: fixedNow}

	first, err := DisableEngram(opts)
	if err != nil {
		t.Fatalf("first DisableEngram: %v", err)
	}
	if first.Results[0].Action != "updated" {
		t.Fatalf("first result = %+v", first.Results[0])
	}
	contentBefore := cutoverRead(t, configPath)
	infoBefore, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	backupsBefore := cutoverBackups(t, tmp)

	second, err := DisableEngram(opts)
	if err != nil {
		t.Fatalf("second DisableEngram: %v", err)
	}
	if len(second.Results) != 1 {
		t.Fatalf("second results = %+v", second.Results)
	}
	res := second.Results[0]
	if res.Action != "unchanged" || res.BackupPath != "" || res.RemovedKeys == nil || len(res.RemovedKeys) != 0 {
		t.Fatalf("second result = %+v (removed nil=%v)", res, res.RemovedKeys == nil)
	}
	if !bytes.Equal(cutoverRead(t, configPath), contentBefore) {
		t.Fatal("second run changed content")
	}
	infoAfter, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("stat after: %v", err)
	}
	if !infoAfter.ModTime().Equal(infoBefore.ModTime()) {
		t.Fatalf("mtime changed: %v -> %v", infoBefore.ModTime(), infoAfter.ModTime())
	}
	if backupsAfter := cutoverBackups(t, tmp); !reflect.DeepEqual(backupsAfter, backupsBefore) {
		t.Fatalf("backups changed: before=%v after=%v", backupsBefore, backupsAfter)
	}
}

func TestDisableEngramDryRunNoWritesNoBackup(t *testing.T) {
	// GIVEN an OpenCode config containing Engram entries
	// WHEN DisableEngram runs with DryRun=true
	// THEN it reports would_update with exact removed keys, without modifying the file or creating backups
	// WHY operators preview the cutover before confirming writes
	tmp := t.TempDir()
	configPath := filepath.Join(tmp, "opencode.json")
	cutoverWrite(t, configPath, 0o640, openCodeFixture)
	before := cutoverRead(t, configPath)
	infoBefore, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}

	report, err := DisableEngram(DisableEngramOptions{
		Client:         ClientOpenCode,
		OpenCodeConfig: configPath,
		DryRun:         true,
		Now:            fixedNow,
	})
	if err != nil {
		t.Fatalf("DisableEngram dry-run: %v", err)
	}
	if !report.DryRun || len(report.Results) != 1 {
		t.Fatalf("report = %+v", report)
	}
	res := report.Results[0]
	if res.Action != "would_update" || res.BackupPath != "" || strings.Join(res.RemovedKeys, ",") != wantRemovedKeysAll {
		t.Fatalf("result = %+v", res)
	}
	if !bytes.Equal(cutoverRead(t, configPath), before) {
		t.Fatal("dry-run modified config")
	}
	infoAfter, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("stat after: %v", err)
	}
	if !infoAfter.ModTime().Equal(infoBefore.ModTime()) {
		t.Fatalf("dry-run changed mtime: %v -> %v", infoBefore.ModTime(), infoAfter.ModTime())
	}
	if backups := cutoverBackups(t, tmp); len(backups) != 0 {
		t.Fatalf("dry-run created backups: %v", backups)
	}
	if temps := cutoverTemps(t, tmp); len(temps) != 0 {
		t.Fatalf("dry-run created temps: %v", temps)
	}
}

func TestDisableEngramPreflightAllOrNothing(t *testing.T) {
	// GIVEN a valid OpenCode config with Engram entries and a corrupt Antigravity config
	// WHEN DisableEngram runs for all clients (and in a second subtest with a non-object container)
	// THEN it fails and leaves OpenCode byte-identical with zero backups and zero temp files in both dirs
	// WHY I3 global preflight forbids partial mutations across clients
	cases := []struct {
		name string
		bad  string
	}{
		{"jsonc comment", "{\n  \"mcpServers\": {\"engram\": {}}\n  // comment not allowed\n}\n"},
		{"array container", `{"mcpServers": []}`},
		{"null container", `{"mcpServers": null}`},
		{"truncated", `{"mcpServers": {`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			openCodePath := filepath.Join(tmp, "oc", "opencode.json")
			antiPath := filepath.Join(tmp, "ag", "mcp_config.json")
			cutoverWrite(t, openCodePath, 0o640, openCodeFixture)
			cutoverWrite(t, antiPath, 0o600, tc.bad)
			openBefore := cutoverRead(t, openCodePath)
			antiBefore := cutoverRead(t, antiPath)

			report, err := DisableEngram(DisableEngramOptions{
				Client:            ClientAll,
				OpenCodeConfig:    openCodePath,
				AntigravityConfig: antiPath,
				Now:               fixedNow,
			})
			if err == nil {
				t.Fatalf("expected preflight error, got report=%+v", report)
			}
			if !bytes.Equal(cutoverRead(t, openCodePath), openBefore) {
				t.Fatal("OpenCode was mutated after Antigravity preflight failure")
			}
			if !bytes.Equal(cutoverRead(t, antiPath), antiBefore) {
				t.Fatal("Antigravity corrupt file was mutated")
			}
			for _, dir := range []string{filepath.Dir(openCodePath), filepath.Dir(antiPath)} {
				if backups := cutoverBackups(t, dir); len(backups) != 0 {
					t.Fatalf("preflight failure created backups in %s: %v", dir, backups)
				}
				if temps := cutoverTemps(t, dir); len(temps) != 0 {
					t.Fatalf("preflight failure created temps in %s: %v", dir, temps)
				}
			}
		})
	}
}

func TestDisableEngramSymlinks(t *testing.T) {
	// GIVEN (a) a valid symlink to a regular target with Engram entries and (b) broken/target-dir symlinks
	// WHEN DisableEngram runs against the symlink path
	// THEN the valid target is updated with backup beside the target while the link stays a symlink,
	//      and broken/non-regular targets fail closed in write and dry-run modes with no side effects
	// WHY I1: one symlink policy, preserve links, fail closed on broken or non-regular targets
	t.Run("valid symlink resolves target", func(t *testing.T) {
		tmp := t.TempDir()
		targetDir := filepath.Join(tmp, "target")
		linkDir := filepath.Join(tmp, "links")
		targetPath := filepath.Join(targetDir, "real-opencode.json")
		linkPath := filepath.Join(linkDir, "opencode.json")
		cutoverWrite(t, targetPath, 0o640, openCodeFixture)
		if err := os.MkdirAll(linkDir, 0o755); err != nil {
			t.Fatalf("mkdir links: %v", err)
		}
		if err := os.Symlink(targetPath, linkPath); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		originalTarget := cutoverRead(t, targetPath)

		report, err := DisableEngram(DisableEngramOptions{
			Client:         ClientOpenCode,
			OpenCodeConfig: linkPath,
			Now:            fixedNow,
		})
		if err != nil {
			t.Fatalf("DisableEngram: %v", err)
		}
		res := report.Results[0]
		if res.Action != "updated" || res.ConfigPath != linkPath {
			t.Fatalf("result = %+v", res)
		}
		if filepath.Dir(res.BackupPath) != targetDir {
			t.Fatalf("backup dir = %q, want target dir %q", filepath.Dir(res.BackupPath), targetDir)
		}
		if !bytes.Equal(cutoverRead(t, res.BackupPath), originalTarget) {
			t.Fatal("backup content differs from original target")
		}
		updated := cutoverUnmarshal(t, cutoverRead(t, targetPath))
		mcp, _ := updated["mcp"].(map[string]any)
		if _, exists := mcp["engram"]; exists {
			t.Fatal("engram key still present in resolved target")
		}
		linfo, err := os.Lstat(linkPath)
		if err != nil {
			t.Fatalf("Lstat link: %v", err)
		}
		if linfo.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("link is no longer a symlink: %v", linfo.Mode())
		}
		resolved, err := filepath.EvalSymlinks(linkPath)
		if err != nil {
			t.Fatalf("EvalSymlinks link: %v", err)
		}
		if resolved != targetPath {
			t.Fatalf("link target = %q, want %q", resolved, targetPath)
		}
		if backups := cutoverBackups(t, linkDir); len(backups) != 0 {
			t.Fatalf("backup created beside link instead of target: %v", backups)
		}
	})

	t.Run("broken symlink fails closed", func(t *testing.T) {
		tmp := t.TempDir()
		linkDir := filepath.Join(tmp, "links")
		if err := os.MkdirAll(linkDir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		linkPath := filepath.Join(linkDir, "opencode.json")
		missingTarget := filepath.Join(tmp, "does-not-exist.json")
		if err := os.Symlink(missingTarget, linkPath); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		for _, dryRun := range []bool{false, true} {
			report, err := DisableEngram(DisableEngramOptions{
				Client:         ClientOpenCode,
				OpenCodeConfig: linkPath,
				DryRun:         dryRun,
				Now:            fixedNow,
			})
			if err == nil {
				t.Fatalf("dryRun=%v: expected error, got %+v", dryRun, report)
			}
			if _, statErr := os.Stat(missingTarget); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("dryRun=%v: target created unexpectedly: %v", dryRun, statErr)
			}
			linfo, lerr := os.Lstat(linkPath)
			if lerr != nil || linfo.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("dryRun=%v: broken symlink changed: %v %v", dryRun, linfo, lerr)
			}
			if backups := cutoverBackups(t, linkDir); len(backups) != 0 {
				t.Fatalf("dryRun=%v: backups created: %v", dryRun, backups)
			}
			if temps := cutoverTemps(t, linkDir); len(temps) != 0 {
				t.Fatalf("dryRun=%v: temps created: %v", dryRun, temps)
			}
		}
	})

	t.Run("symlink to directory fails closed", func(t *testing.T) {
		tmp := t.TempDir()
		dirTarget := filepath.Join(tmp, "dir-target")
		if err := os.MkdirAll(dirTarget, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		linkPath := filepath.Join(tmp, "opencode.json")
		if err := os.Symlink(dirTarget, linkPath); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		if _, err := DisableEngram(DisableEngramOptions{
			Client:         ClientOpenCode,
			OpenCodeConfig: linkPath,
			Now:            fixedNow,
		}); err == nil {
			t.Fatal("expected fail-closed error for symlink to directory")
		}
		if backups := cutoverBackups(t, tmp); len(backups) != 0 {
			t.Fatalf("backups created: %v", backups)
		}
	})
}

func TestDisableEngramFailClosedMissingAndAbsentContainer(t *testing.T) {
	// GIVEN malformed JSON/containers, a missing config, a directory path and a config without a container
	// WHEN DisableEngram runs (write and dry-run where relevant)
	// THEN malformed shapes fail closed without mutations, missing yields not_found with non-nil empty keys,
	//      absent container yields unchanged, and directories are rejected fail-closed
	// WHY fail-closed parsing and deterministic not_found/unchanged actions are contractual
	badCases := []struct {
		name string
		raw  string
	}{
		{"jsonc", "{\"mcp\": {\"engram\": {}}} // trailing comment\n"},
		{"truncated", `{"mcp": {"engram": {}}`},
		{"root null", `null`},
		{"root array", `[]`},
		{"root primitive", `"hello"`},
		{"container null", `{"mcp": null}`},
		{"container array", `{"mcp": []}`},
		{"container string", `{"mcp": "engram"}`},
		{"container primitive", `{"mcp": 42}`},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			configPath := filepath.Join(tmp, "opencode.json")
			cutoverWrite(t, configPath, 0o640, tc.raw)
			before := cutoverRead(t, configPath)
			for _, dryRun := range []bool{false, true} {
				report, err := DisableEngram(DisableEngramOptions{
					Client:         ClientOpenCode,
					OpenCodeConfig: configPath,
					DryRun:         dryRun,
					Now:            fixedNow,
				})
				if err == nil {
					t.Fatalf("dryRun=%v: expected error, got %+v", dryRun, report)
				}
				if !bytes.Equal(cutoverRead(t, configPath), before) {
					t.Fatalf("dryRun=%v: file mutated", dryRun)
				}
				if backups := cutoverBackups(t, tmp); len(backups) != 0 {
					t.Fatalf("dryRun=%v: backups created: %v", dryRun, backups)
				}
				if temps := cutoverTemps(t, tmp); len(temps) != 0 {
					t.Fatalf("dryRun=%v: temps created: %v", dryRun, temps)
				}
			}
		})
	}

	t.Run("missing file is not_found", func(t *testing.T) {
		tmp := t.TempDir()
		missing := filepath.Join(tmp, "nope", "opencode.json")
		report, err := DisableEngram(DisableEngramOptions{
			Client:         ClientOpenCode,
			OpenCodeConfig: missing,
			Now:            fixedNow,
		})
		if err != nil {
			t.Fatalf("DisableEngram: %v", err)
		}
		if len(report.Results) != 1 {
			t.Fatalf("results = %+v", report.Results)
		}
		res := report.Results[0]
		if res.Action != "not_found" || res.ConfigPath != missing || res.BackupPath != "" ||
			res.RemovedKeys == nil || len(res.RemovedKeys) != 0 || res.ContainerKey != "mcp" {
			t.Fatalf("result = %+v (removed nil=%v)", res, res.RemovedKeys == nil)
		}
		if _, statErr := os.Stat(missing); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("missing file was created: %v", statErr)
		}
	})

	t.Run("absent container is unchanged", func(t *testing.T) {
		tmp := t.TempDir()
		configPath := filepath.Join(tmp, "opencode.json")
		raw := "{\n  \"theme\": \"dark\"\n}\n"
		cutoverWrite(t, configPath, 0o640, raw)
		report, err := DisableEngram(DisableEngramOptions{
			Client:         ClientOpenCode,
			OpenCodeConfig: configPath,
			Now:            fixedNow,
		})
		if err != nil {
			t.Fatalf("DisableEngram: %v", err)
		}
		res := report.Results[0]
		if res.Action != "unchanged" || res.BackupPath != "" || res.RemovedKeys == nil || len(res.RemovedKeys) != 0 {
			t.Fatalf("result = %+v", res)
		}
		if got := string(cutoverRead(t, configPath)); got != raw {
			t.Fatalf("file changed: %q", got)
		}
		if backups := cutoverBackups(t, tmp); len(backups) != 0 {
			t.Fatalf("backups created: %v", backups)
		}
	})

	t.Run("directory path fails closed", func(t *testing.T) {
		tmp := t.TempDir()
		dirPath := filepath.Join(tmp, "opencode.json")
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if _, err := DisableEngram(DisableEngramOptions{
			Client:         ClientOpenCode,
			OpenCodeConfig: dirPath,
			Now:            fixedNow,
		}); err == nil {
			t.Fatal("expected error for non-regular config path")
		}
		if backups := cutoverBackups(t, tmp); len(backups) != 0 {
			t.Fatalf("backups created: %v", backups)
		}
	})
}

func TestDisableEngramClientSelection(t *testing.T) {
	// GIVEN both client configs with Engram entries and an unknown client value
	// WHEN DisableEngram is called with empty, opencode, antigravity, all and invalid clients
	// THEN empty equals all with order [opencode, antigravity], single selections report only their client
	//      without touching the other config, and invalid clients wrap ErrInvalidCutoverClient
	// WHY deterministic selection prevents touching unrequested client configs
	t.Run("empty equals all in deterministic order", func(t *testing.T) {
		tmp := t.TempDir()
		oc := filepath.Join(tmp, "oc", "opencode.json")
		ag := filepath.Join(tmp, "ag", "mcp_config.json")
		cutoverWrite(t, oc, 0o600, openCodeFixture)
		cutoverWrite(t, ag, 0o600, antigravityFixture)
		report, err := DisableEngram(DisableEngramOptions{OpenCodeConfig: oc, AntigravityConfig: ag, DryRun: true, Now: fixedNow})
		if err != nil {
			t.Fatalf("DisableEngram: %v", err)
		}
		if len(report.Results) != 2 || report.Results[0].Client != ClientOpenCode || report.Results[1].Client != ClientAntigravity {
			t.Fatalf("results = %+v", report.Results)
		}
	})

	t.Run("opencode only leaves antigravity untouched and unvalidated", func(t *testing.T) {
		tmp := t.TempDir()
		oc := filepath.Join(tmp, "oc", "opencode.json")
		ag := filepath.Join(tmp, "ag", "mcp_config.json")
		cutoverWrite(t, oc, 0o600, openCodeFixture)
		// Corrupt Antigravity: still must be ignored when only opencode is selected.
		cutoverWrite(t, ag, 0o600, "{\n")
		agBefore := cutoverRead(t, ag)

		report, err := DisableEngram(DisableEngramOptions{
			Client:            ClientOpenCode,
			OpenCodeConfig:    oc,
			AntigravityConfig: ag,
			Now:               fixedNow,
		})
		if err != nil {
			t.Fatalf("DisableEngram: %v", err)
		}
		if len(report.Results) != 1 || report.Results[0].Client != ClientOpenCode || report.Results[0].Action != "updated" {
			t.Fatalf("results = %+v", report.Results)
		}
		if !bytes.Equal(cutoverRead(t, ag), agBefore) {
			t.Fatal("antigravity config was modified when only opencode was selected")
		}
		if backups := cutoverBackups(t, filepath.Dir(ag)); len(backups) != 0 {
			t.Fatalf("antigravity backups created: %v", backups)
		}
	})

	t.Run("antigravity only", func(t *testing.T) {
		tmp := t.TempDir()
		oc := filepath.Join(tmp, "oc", "opencode.json")
		ag := filepath.Join(tmp, "ag", "mcp_config.json")
		cutoverWrite(t, oc, 0o600, openCodeFixture)
		cutoverWrite(t, ag, 0o600, antigravityFixture)
		ocBefore := cutoverRead(t, oc)

		report, err := DisableEngram(DisableEngramOptions{
			Client:            ClientAntigravity,
			OpenCodeConfig:    oc,
			AntigravityConfig: ag,
			Now:               fixedNow,
		})
		if err != nil {
			t.Fatalf("DisableEngram: %v", err)
		}
		if len(report.Results) != 1 || report.Results[0].Client != ClientAntigravity || report.Results[0].ContainerKey != "mcpServers" || report.Results[0].Action != "updated" {
			t.Fatalf("results = %+v", report.Results)
		}
		if !bytes.Equal(cutoverRead(t, oc), ocBefore) {
			t.Fatal("opencode config was modified when only antigravity was selected")
		}
	})

	t.Run("invalid client wraps sentinel", func(t *testing.T) {
		_, err := DisableEngram(DisableEngramOptions{Client: CutoverClient("foo")})
		if !errors.Is(err, ErrInvalidCutoverClient) {
			t.Fatalf("err = %v, want ErrInvalidCutoverClient", err)
		}
	})
}

func TestCutoverBackupCollisionRetriesSuffix(t *testing.T) {
	// GIVEN a fixed timestamp whose first candidate backup already exists
	// WHEN writeCutoverBackupWithRand is called and a random suffix collides with an existing backup
	// THEN it retries O_EXCL with a new 4-hex suffix keeping the same timestamp, preserves the existing file
	//      and writes the new backup 0600; exhausting all attempts errors without overwriting
	// WHY M3: O_EXCL collision handling must retry only the suffix, never change timestamp or clobber backups
	tmp := t.TempDir()
	targetPath := filepath.Join(tmp, "opencode.json")
	timestamp := "20300102T030405Z"
	existing := targetPath + ".bak." + timestamp + ".aaaa"
	cutoverWrite(t, existing, 0o600, "already-here")

	calls := 0
	suffixes := [][2]int{{0xaa, 0xaa}, {0xbb, 0xcc}}
	randFn := func(b []byte) (int, error) {
		if calls >= len(suffixes) {
			t.Fatalf("unexpected extra rand call %d", calls)
		}
		b[0] = byte(suffixes[calls][0])
		b[1] = byte(suffixes[calls][1])
		calls++
		return len(b), nil
	}

	backupPath, err := writeCutoverBackupWithRand(targetPath, []byte("original-content"), timestamp, randFn)
	if err != nil {
		t.Fatalf("writeCutoverBackupWithRand: %v", err)
	}
	wantPath := targetPath + ".bak." + timestamp + ".bbcc"
	if backupPath != wantPath {
		t.Fatalf("backupPath = %q, want %q", backupPath, wantPath)
	}
	if calls != 2 {
		t.Fatalf("rand calls = %d, want 2", calls)
	}
	if got := string(cutoverRead(t, existing)); got != "already-here" {
		t.Fatalf("existing backup overwritten: %q", got)
	}
	if got := string(cutoverRead(t, backupPath)); got != "original-content" {
		t.Fatalf("new backup content = %q", got)
	}
	if mode := cutoverMode(t, backupPath).Perm(); mode != 0o600 {
		t.Fatalf("new backup mode = %o, want 600", mode)
	}

	// All 8 attempts colliding must return an error and leave the pre-existing file intact.
	deadPath := targetPath + ".bak." + timestamp + ".dead"
	cutoverWrite(t, deadPath, 0o600, "dead")
	allCollide := func(b []byte) (int, error) {
		b[0] = 0xde
		b[1] = 0xad
		return len(b), nil
	}
	if _, err = writeCutoverBackupWithRand(targetPath, []byte("x"), timestamp, allCollide); err == nil {
		t.Fatal("expected collision exhaustion error")
	}
	if got := string(cutoverRead(t, deadPath)); got != "dead" {
		t.Fatalf("collision target overwritten after exhaustion: %q", got)
	}
	if got := string(cutoverRead(t, existing)); got != "already-here" {
		t.Fatalf("existing backup overwritten after exhaustion: %q", got)
	}
}
