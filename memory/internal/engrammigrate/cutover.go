package engrammigrate

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// CutoverClient selects which MCP client configs to process.
type CutoverClient string

const (
	ClientOpenCode    CutoverClient = "opencode"
	ClientAntigravity CutoverClient = "antigravity"
	ClientAll         CutoverClient = "all"
)

// ErrInvalidCutoverClient is returned for an unknown --client value.
var ErrInvalidCutoverClient = errors.New("engrammigrate: invalid cutover client")

// DisableEngramOptions configures the assisted Engram cutover.
type DisableEngramOptions struct {
	Client            CutoverClient // "" equivale a ClientAll
	OpenCodeConfig    string        // default ${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json
	AntigravityConfig string        // default $HOME/.gemini/config/mcp_config.json
	DryRun            bool
	Now               func() time.Time
}

// ClientCutoverResult reports the outcome for one client config.
type ClientCutoverResult struct {
	Client       CutoverClient `json:"client"`
	ConfigPath   string        `json:"config_path"`
	ContainerKey string        `json:"container_key"`
	Action       string        `json:"action"`
	RemovedKeys  []string      `json:"removed_keys"`
	BackupPath   string        `json:"backup_path,omitempty"`
}

// DisableEngramReport is the full cutover result.
type DisableEngramReport struct {
	DryRun  bool                  `json:"dry_run"`
	Results []ClientCutoverResult `json:"results"`
}

// DefaultOpenCodeConfigPath returns ${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json.
func DefaultOpenCodeConfigPath() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "opencode", "opencode.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cutover: resolve home directory: %w", err)
	}
	if strings.TrimSpace(home) == "" {
		return "", errors.New("cutover: empty home directory")
	}
	return filepath.Join(home, ".config", "opencode", "opencode.json"), nil
}

// DefaultAntigravityConfigPath returns $HOME/.gemini/config/mcp_config.json.
func DefaultAntigravityConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cutover: resolve home directory: %w", err)
	}
	if strings.TrimSpace(home) == "" {
		return "", errors.New("cutover: empty home directory")
	}
	return filepath.Join(home, ".gemini", "config", "mcp_config.json"), nil
}

func isEngramCutoverKey(k string) bool {
	lk := strings.ToLower(k)
	return lk == "engram" ||
		lk == "gentle-ai-engram" ||
		lk == "gentle-ai-engram_engram" ||
		strings.HasPrefix(lk, "gentle-ai-engram_")
}

// planEngramRemoval performs strict JSON parsing (root object, container object)
// and computes the re-serialized payload + removed keys (sorted, non-nil).
func planEngramRemoval(data []byte, containerKey string) ([]byte, []string, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, nil, errors.New("root is not a JSON object (invalid, .jsonc, null or array)")
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &root); err != nil {
		return nil, nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if root == nil {
		return nil, nil, errors.New("root is not a JSON object")
	}

	containerMap := map[string]json.RawMessage{}
	if raw, exists := root[containerKey]; exists {
		ctrim := bytes.TrimSpace(raw)
		if len(ctrim) == 0 || ctrim[0] != '{' {
			return nil, nil, fmt.Errorf("container %q is not a JSON object", containerKey)
		}
		if err := json.Unmarshal(ctrim, &containerMap); err != nil {
			return nil, nil, fmt.Errorf("container %q is not a JSON object", containerKey)
		}
		if containerMap == nil {
			return nil, nil, fmt.Errorf("container %q is not a JSON object", containerKey)
		}
	}

	removed := make([]string, 0)
	for k := range containerMap {
		if isEngramCutoverKey(k) {
			removed = append(removed, k)
		}
	}
	sort.Strings(removed)
	if len(removed) == 0 {
		return nil, removed, nil
	}

	for _, k := range removed {
		delete(containerMap, k)
	}
	containerRaw, err := json.Marshal(containerMap)
	if err != nil {
		return nil, nil, err
	}
	root[containerKey] = containerRaw
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	out = append(out, '\n')
	return out, removed, nil
}

// writeCutoverBackupWithRand creates an O_EXCL 0600 backup with up to 8 attempts,
// changing only the random 4-hex suffix on collision (same timestamp).
func writeCutoverBackupWithRand(targetPath string, data []byte, timestamp string, randFn func([]byte) (int, error)) (string, error) {
	for attempt := 0; attempt < 8; attempt++ {
		var suffix [2]byte
		if _, err := randFn(suffix[:]); err != nil {
			return "", err
		}
		path := fmt.Sprintf("%s.bak.%s.%x", targetPath, timestamp, suffix)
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
	return "", errors.New("cutover: could not allocate a unique backup name")
}

func writeCutoverAtomic(targetPath string, data []byte, mode os.FileMode) error {
	if mode == 0 {
		mode = 0o600
	}
	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, ".engram-migrate-cutover-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpPath)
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
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return err
	}
	ok = true
	return nil
}

// DisableEngram removes only exact Engram MCP entries from the selected client
// configs, with a global preflight (all-or-nothing), safe symlink handling,
// 0600 backups and atomic writes preserving permissions.
func DisableEngram(opts DisableEngramOptions) (*DisableEngramReport, error) {
	client := opts.Client
	if client == "" {
		client = ClientAll
	}
	switch client {
	case ClientAll, ClientOpenCode, ClientAntigravity:
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidCutoverClient, client)
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	type targetSpec struct {
		client       CutoverClient
		containerKey string
		configPath   string
	}
	targets := make([]targetSpec, 0, 2)
	if client == ClientAll || client == ClientOpenCode {
		p := opts.OpenCodeConfig
		if p == "" {
			resolved, err := DefaultOpenCodeConfigPath()
			if err != nil {
				return nil, err
			}
			p = resolved
		}
		targets = append(targets, targetSpec{client: ClientOpenCode, containerKey: "mcp", configPath: p})
	}
	if client == ClientAll || client == ClientAntigravity {
		p := opts.AntigravityConfig
		if p == "" {
			resolved, err := DefaultAntigravityConfigPath()
			if err != nil {
				return nil, err
			}
			p = resolved
		}
		targets = append(targets, targetSpec{client: ClientAntigravity, containerKey: "mcpServers", configPath: p})
	}

	type plan struct {
		result     ClientCutoverResult
		targetPath string
		origMode   os.FileMode
		original   []byte
		newData    []byte
		notFound   bool
	}
	plans := make([]plan, 0, len(targets))

	// Phase 1: global preflight (no writes/backups here).
	for _, spec := range targets {
		result := ClientCutoverResult{
			Client:       spec.client,
			ConfigPath:   spec.configPath,
			ContainerKey: spec.containerKey,
			RemovedKeys:  make([]string, 0),
		}
		p := plan{result: result}

		linfo, lerr := os.Lstat(spec.configPath)
		if lerr != nil {
			if errors.Is(lerr, os.ErrNotExist) {
				p.notFound = true
				p.result.Action = "not_found"
				plans = append(plans, p)
				continue
			}
			return nil, fmt.Errorf("cutover: stat %s: %w", spec.configPath, lerr)
		}

		targetPath := spec.configPath
		var info os.FileInfo
		if linfo.Mode()&os.ModeSymlink != 0 {
			resolved, err := filepath.EvalSymlinks(spec.configPath)
			if err != nil {
				return nil, fmt.Errorf("cutover: resolve symlink %s: %w", spec.configPath, err)
			}
			tinfo, err := os.Stat(resolved)
			if err != nil {
				return nil, fmt.Errorf("cutover: stat symlink target %s: %w", resolved, err)
			}
			if !tinfo.Mode().IsRegular() {
				return nil, fmt.Errorf("cutover: symlink target %s is not a regular file", resolved)
			}
			targetPath = resolved
			info = tinfo
		} else {
			if !linfo.Mode().IsRegular() {
				return nil, fmt.Errorf("cutover: %s is not a regular file", spec.configPath)
			}
			info = linfo
		}

		data, err := os.ReadFile(targetPath)
		if err != nil {
			return nil, fmt.Errorf("cutover: read %s: %w", targetPath, err)
		}
		newData, removedKeys, err := planEngramRemoval(data, spec.containerKey)
		if err != nil {
			return nil, fmt.Errorf("cutover: %s: %w", spec.configPath, err)
		}
		mode := info.Mode().Perm()
		if mode == 0 {
			mode = 0o600
		}
		p.targetPath = targetPath
		p.origMode = mode
		p.original = data
		p.newData = newData
		p.result.RemovedKeys = removedKeys
		plans = append(plans, p)
	}

	// Phase 2: apply only after every selected client passed preflight.
	report := &DisableEngramReport{DryRun: opts.DryRun, Results: make([]ClientCutoverResult, 0, len(plans))}
	timestamp := nowFn().UTC().Format("20060102T150405Z")
	for _, p := range plans {
		if p.notFound {
			report.Results = append(report.Results, p.result)
			continue
		}
		if len(p.result.RemovedKeys) == 0 {
			p.result.Action = "unchanged"
			report.Results = append(report.Results, p.result)
			continue
		}
		if opts.DryRun {
			p.result.Action = "would_update"
			report.Results = append(report.Results, p.result)
			continue
		}
		backupPath, err := writeCutoverBackupWithRand(p.targetPath, p.original, timestamp, rand.Read)
		if err != nil {
			return nil, fmt.Errorf("cutover: backup %s: %w", p.targetPath, err)
		}
		if err := writeCutoverAtomic(p.targetPath, p.newData, p.origMode); err != nil {
			_ = os.Remove(backupPath)
			return nil, fmt.Errorf("cutover: write %s: %w", p.targetPath, err)
		}
		p.result.Action = "updated"
		p.result.BackupPath = backupPath
		report.Results = append(report.Results, p.result)
	}
	return report, nil
}
