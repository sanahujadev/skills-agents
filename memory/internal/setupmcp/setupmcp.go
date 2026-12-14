// Package setupmcp merges the skills-memory MCP entries into user tool configs
// (OpenCode and Antigravity) safely: it preserves unrelated keys as raw JSON,
// is semantically idempotent, writes atomically with a timestamped backup and
// fails closed on invalid JSON, .jsonc, null roots or non-object containers.
package setupmcp

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"
)

// Supported clients.
const (
	ClientAll         = "all"
	ClientOpenCode    = "opencode"
	ClientAntigravity = "antigravity"
)

// Per-client merge result statuses.
const (
	StatusUpdated               = "updated"
	StatusUnchanged             = "unchanged"
	StatusWouldUpdate           = "would_update"
	StatusSkippedMissing        = "skipped_missing"
	StatusErrorInvalidJSON      = "error_invalid_json"
	StatusErrorInvalidContainer = "error_invalid_container"
	statusErrorIO               = "error_io"
)

// ErrInvalidClient is returned for an unknown --client value (mapped to exit 2).
var ErrInvalidClient = errors.New("setupmcp: invalid client")

var (
	errInvalidJSON      = errors.New("setupmcp: invalid JSON")
	errInvalidContainer = errors.New("setupmcp: invalid container")
)

// Options configures a setup-mcp run.
type Options struct {
	Client            string
	BinPath           string
	OpenCodeConfig    string
	AntigravityConfig string
	DryRun            bool
}

// ClientResult reports the outcome for one client config.
type ClientResult struct {
	Client     string `json:"client"`
	ConfigPath string `json:"config_path"`
	Status     string `json:"status"`
	BackupPath string `json:"backup_path,omitempty"`
	Message    string `json:"message,omitempty"`
	Snippet    string `json:"snippet,omitempty"`
}

// Report is the full setup-mcp result.
type Report struct {
	DryRun  bool           `json:"dry_run"`
	BinPath string         `json:"bin_path"`
	Results []ClientResult `json:"results"`
}

// DefaultOpenCodeConfig returns ${XDG_CONFIG_HOME:-~/.config}/opencode/opencode.json.
func DefaultOpenCodeConfig() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "opencode", "opencode.json")
}

// DefaultAntigravityConfig returns ~/.gemini/config/mcp_config.json.
func DefaultAntigravityConfig() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "config", "mcp_config.json")
}

// ResolveBinPath returns the absolute path used inside the MCP entries. When no
// explicit path is given it resolves the current executable through symlinks.
func ResolveBinPath(explicit string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

func containerKey(client string) (string, error) {
	switch client {
	case ClientOpenCode:
		return "mcp", nil
	case ClientAntigravity:
		return "mcpServers", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidClient, client)
	}
}

func canonicalEntries(client, binPath string) (map[string]json.RawMessage, error) {
	entry := func(role string) (json.RawMessage, error) {
		switch client {
		case ClientOpenCode:
			return json.Marshal(map[string]any{
				"enabled": true,
				"type":    "local",
				"command": []string{binPath, "mcp", "--role", role},
			})
		case ClientAntigravity:
			return json.Marshal(map[string]any{
				"command": binPath,
				"args":    []string{"mcp", "--role", role},
			})
		default:
			return nil, fmt.Errorf("%w: %q", ErrInvalidClient, client)
		}
	}
	architect, err := entry("architect")
	if err != nil {
		return nil, err
	}
	reviewer, err := entry("reviewer")
	if err != nil {
		return nil, err
	}
	return map[string]json.RawMessage{
		"skills-memory-architect": architect,
		"skills-memory-reviewer":  reviewer,
	}, nil
}

// RenderSnippet returns the ready-to-copy container JSON for a client.
func RenderSnippet(client, binPath string) (string, error) {
	container, err := containerKey(client)
	if err != nil {
		return "", err
	}
	entries, err := canonicalEntries(client, binPath)
	if err != nil {
		return "", err
	}
	entriesRaw, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	root := map[string]json.RawMessage{container: entriesRaw}
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}

// Run merges the managed entries into the selected client configs. It returns a
// complete report even when some client failed, plus a non-nil error in that case
// so the CLI can exit 1 while still printing the structured report.
func Run(opts Options) (*Report, error) {
	client := opts.Client
	if client == "" {
		client = ClientAll
	}
	switch client {
	case ClientAll, ClientOpenCode, ClientAntigravity:
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidClient, client)
	}

	binPath, err := ResolveBinPath(opts.BinPath)
	if err != nil {
		return nil, err
	}

	report := &Report{DryRun: opts.DryRun, BinPath: binPath, Results: make([]ClientResult, 0, 2)}
	var firstErr error
	if client == ClientAll || client == ClientOpenCode {
		res, ferr := mergeClient(ClientOpenCode, opts.OpenCodeConfig, DefaultOpenCodeConfig(), binPath, opts.DryRun)
		report.Results = append(report.Results, res)
		if ferr != nil && firstErr == nil {
			firstErr = ferr
		}
	}
	if client == ClientAll || client == ClientAntigravity {
		res, ferr := mergeClient(ClientAntigravity, opts.AntigravityConfig, DefaultAntigravityConfig(), binPath, opts.DryRun)
		report.Results = append(report.Results, res)
		if ferr != nil && firstErr == nil {
			firstErr = ferr
		}
	}
	if firstErr != nil {
		return report, firstErr
	}
	return report, nil
}

func mergeClient(client, override, defaultPath, binPath string, dryRun bool) (ClientResult, error) {
	cfg := override
	if cfg == "" {
		cfg = defaultPath
	}
	if abs, err := filepath.Abs(cfg); err == nil {
		cfg = abs
	}
	container, err := containerKey(client)
	if err != nil {
		return ClientResult{Client: client, ConfigPath: cfg, Status: StatusErrorInvalidContainer, Message: err.Error()}, err
	}
	entries, err := canonicalEntries(client, binPath)
	if err != nil {
		return ClientResult{Client: client, ConfigPath: cfg, Status: StatusErrorInvalidContainer, Message: err.Error()}, err
	}
	snippet, err := RenderSnippet(client, binPath)
	if err != nil {
		return ClientResult{Client: client, ConfigPath: cfg, Status: StatusErrorInvalidContainer, Message: err.Error()}, err
	}
	res := ClientResult{Client: client, ConfigPath: cfg, Snippet: snippet}

	data, readErr := os.ReadFile(cfg)
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			res.Status = StatusSkippedMissing
			res.Message = "config not found; create it or paste the snippet manually"
			return res, nil
		}
		res.Status = statusErrorIO
		res.Message = fmt.Sprintf("cannot read config: %v", readErr)
		return res, fmt.Errorf("setupmcp: read %s: %w", cfg, readErr)
	}

	trimmed := bytes.TrimSpace(data)
	// ISSUE-004: an empty (0-byte/whitespace-only) config is a legitimate
	// "no config yet" state (e.g. a fresh Antigravity install leaves the file
	// empty); initialize it as {} and merge. Non-empty configs that are not JSON
	// objects (invalid/.jsonc/null/array) still fail closed.
	if len(trimmed) > 0 && trimmed[0] != '{' {
		res.Status = StatusErrorInvalidJSON
		res.Message = "root is not a JSON object (invalid, null or .jsonc); failing closed"
		return res, fmt.Errorf("%w: %s", errInvalidJSON, cfg)
	}
	root := map[string]json.RawMessage{}
	if len(trimmed) > 0 {
		if err := json.Unmarshal(trimmed, &root); err != nil || root == nil {
			res.Status = StatusErrorInvalidJSON
			res.Message = "invalid JSON (comments/.jsonc or corrupt); failing closed"
			return res, fmt.Errorf("%w: %s", errInvalidJSON, cfg)
		}
	}

	containerMap := map[string]json.RawMessage{}
	if raw, ok := root[container]; ok {
		ctrim := bytes.TrimSpace(raw)
		if len(ctrim) == 0 || ctrim[0] != '{' {
			res.Status = StatusErrorInvalidContainer
			res.Message = fmt.Sprintf("%q must be a JSON object", container)
			return res, fmt.Errorf("%w: %s", errInvalidContainer, cfg)
		}
		if err := json.Unmarshal(ctrim, &containerMap); err != nil || containerMap == nil {
			res.Status = StatusErrorInvalidContainer
			res.Message = fmt.Sprintf("%q must be a JSON object", container)
			return res, fmt.Errorf("%w: %s", errInvalidContainer, cfg)
		}
	}

	managedMatch := true
	for key, want := range entries {
		got, ok := containerMap[key]
		if !ok || !semanticallyEqual(got, want) {
			managedMatch = false
			break
		}
	}
	if managedMatch {
		res.Status = StatusUnchanged
		res.Message = "already configured"
		res.Snippet = ""
		return res, nil
	}

	if dryRun {
		res.Status = StatusWouldUpdate
		res.Message = "would update the managed entries"
		return res, nil
	}

	for key, want := range entries {
		containerMap[key] = want
	}
	containerRaw, err := json.Marshal(containerMap)
	if err != nil {
		res.Status = statusErrorIO
		res.Message = fmt.Sprintf("cannot encode container: %v", err)
		return res, err
	}
	root[container] = containerRaw
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		res.Status = statusErrorIO
		res.Message = fmt.Sprintf("cannot encode config: %v", err)
		return res, err
	}
	out = append(out, '\n')

	backup, err := writeBackup(cfg, data)
	if err != nil {
		res.Status = statusErrorIO
		res.Message = fmt.Sprintf("cannot write backup: %v", err)
		return res, err
	}
	if err := atomicWrite(cfg, out); err != nil {
		res.Status = statusErrorIO
		res.Message = fmt.Sprintf("cannot write config: %v", err)
		return res, err
	}
	res.Status = StatusUpdated
	res.BackupPath = backup
	res.Message = "updated the managed entries"
	res.Snippet = ""
	return res, nil
}

func semanticallyEqual(a, b json.RawMessage) bool {
	var va, vb any
	if err := json.Unmarshal(a, &va); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &vb); err != nil {
		return false
	}
	return reflect.DeepEqual(va, vb)
}

func writeBackup(cfg string, data []byte) (string, error) {
	timestamp := time.Now().UTC().Format("20060102T150405Z")
	for attempt := 0; attempt < 8; attempt++ {
		var suffix [2]byte
		if _, err := rand.Read(suffix[:]); err != nil {
			return "", err
		}
		path := fmt.Sprintf("%s.bak.%s.%x", cfg, timestamp, suffix)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			_ = f.Close()
			_ = os.Remove(path)
			return "", err
		}
		if err := f.Sync(); err != nil {
			_ = f.Close()
			_ = os.Remove(path)
			return "", err
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(path)
			return "", err
		}
		return path, nil
	}
	return "", errors.New("setupmcp: could not allocate a unique backup name")
}

func atomicWrite(cfg string, data []byte) error {
	mode := os.FileMode(0o600)
	if info, err := os.Stat(cfg); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(cfg), ".setup-mcp-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, cfg); err != nil {
		return err
	}
	cleanup = false
	return nil
}
