// Command engram-migrate is a one-off, standalone CLI that converts an Engram
// export (JSON 0.2.0) into a portable Snapshot JSON v1 plus audit artifacts, and
// audits any Snapshot JSON v1 for potential secrets/PII.
//
// It is intentionally invoked outside $PATH (e.g. `cd memory && go run
// ./cmd/engram-migrate convert ...`) to preserve C1 and never alters skills-memory.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sanahujadev/skills-agents/memory/internal/engrammigrate"
	"github.com/sanahujadev/skills-agents/memory/internal/portable"
)

const usageRoot = `Usage: engram-migrate <command> [options]

Commands:
  convert        Convert an engram export (0.2.0) into Snapshot JSON v1 + report.json + quarantine.md
  scrub-check    Scan a Snapshot JSON v1 for potential secrets/PII
  disable-engram Remove Engram entries from OpenCode/Antigravity MCP configs with backups
  -h, --help     Show this help and exit 0

Exit codes:
  0 success / clean scrub-check
  1 I/O, invalid JSON, validation or conversion error
  2 invalid usage, unknown subcommand or invalid options
  3 scrub-check found at least one potential secret/PII
`

const usageConvert = `Usage: engram-migrate convert --in <export.json> [options]

Options:
  --in <path>               Engram export JSON 0.2.0 (required)
  --out <path>              Snapshot JSON v1 output (required unless --dry-run)
  --report <path>           report.json output (required unless --dry-run)
  --quarantine <path>       quarantine.md output (required unless --dry-run)
  --slug-map <path>         JSON map {"engram_project": "owner/repo"} (optional)
  --repo-root <slug=dir>    Local repo root for ADR promotion (repeatable)
  --dry-run                 Run the pipeline without writing or creating dirs
  -h, --help                Show this help and exit 0
`

const usageScrubCheck = `Usage: engram-migrate scrub-check --in <snapshot.json> [--json]

Options:
  --in <path>   Snapshot JSON v1 to scan (required)
  --json        Emit a JSON report on stdout
  -h, --help    Show this help and exit 0

Exit codes: 0 clean, 1 I/O or invalid snapshot, 2 usage error, 3 findings.
`

const usageDisableEngram = `Usage: engram-migrate disable-engram [options]

Removes only exact Engram MCP entries (engram, gentle-ai-engram,
gentle-ai-engram_engram, gentle-ai-engram_*) from the selected client configs,
preserving other servers and root keys. Requires --dry-run or --yes.

Options:
  --client <name>             opencode | antigravity | all (default "all")
  --opencode-config <path>    default ${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json
  --antigravity-config <path> default $HOME/.gemini/config/mcp_config.json
  --dry-run                   Preview changes without writing or creating backups
  --yes                       Confirm writes (creates 0600 .bak.<ts>.<4hex> backups)
  --json                      Emit the report as JSON on stdout
  -h, --help                  Show this help and exit 0

Exit codes: 0 success, 1 I/O or invalid config, 2 usage/confirmation error.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "engram-migrate: missing subcommand")
		fmt.Fprint(stderr, usageRoot)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usageRoot)
		return 0
	case "convert":
		return runConvert(args[1:], stdout, stderr)
	case "scrub-check":
		return runScrubCheck(args[1:], stdout, stderr)
	case "disable-engram":
		return runDisableEngram(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "engram-migrate: unknown subcommand %q\n", args[0])
		return 2
	}
}

// repoRootFlag collects repeatable --repo-root slug=dir entries.
type repoRootFlag struct {
	values map[string]string
}

func newRepoRootFlag() *repoRootFlag {
	return &repoRootFlag{values: map[string]string{}}
}

func (r *repoRootFlag) String() string { return "" }

func (r *repoRootFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return fmt.Errorf("want slug=dir, got %q", value)
	}
	r.values[parts[0]] = parts[1]
	return nil
}

func runConvert(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "help" {
		fmt.Fprint(stdout, usageConvert)
		return 0
	}
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	var inPath, outPath, reportPath, quarantinePath, slugMapPath string
	var dryRun bool
	roots := newRepoRootFlag()

	fs.StringVar(&inPath, "in", "", "engram export JSON")
	fs.StringVar(&outPath, "out", "", "snapshot output")
	fs.StringVar(&reportPath, "report", "", "report output")
	fs.StringVar(&quarantinePath, "quarantine", "", "quarantine markdown output")
	fs.StringVar(&slugMapPath, "slug-map", "", "optional slug map JSON")
	fs.BoolVar(&dryRun, "dry-run", false, "do not write or create directories")
	fs.Var(roots, "repo-root", "repeatable slug=dir for ADR promotion")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageConvert)
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "convert: unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if inPath == "" {
		fmt.Fprintln(stderr, "convert: --in is required")
		return 2
	}
	if !dryRun && (outPath == "" || reportPath == "" || quarantinePath == "") {
		fmt.Fprintln(stderr, "convert: --out, --report and --quarantine are required unless --dry-run")
		return 2
	}

	var slugMap map[string]string
	if slugMapPath != "" {
		data, err := os.ReadFile(slugMapPath)
		if err != nil {
			fmt.Fprintf(stderr, "convert: read --slug-map: %v\n", err)
			return 1
		}
		var parsed map[string]string
		if err := json.Unmarshal(data, &parsed); err != nil || parsed == nil {
			fmt.Fprintf(stderr, "convert: invalid --slug-map JSON: %s\n", slugMapPath)
			return 2
		}
		if err := engrammigrate.ValidateSlugMap(parsed); err != nil {
			fmt.Fprintf(stderr, "convert: %v\n", err)
			return 2
		}
		slugMap = parsed
	}

	raw, err := os.ReadFile(inPath)
	if err != nil {
		fmt.Fprintf(stderr, "convert: read --in: %v\n", err)
		return 1
	}

	var repoRoots map[string]string
	if len(roots.values) > 0 {
		repoRoots = roots.values
	}
	res, err := engrammigrate.ConvertBytes(raw, engrammigrate.ConvertOptions{
		SlugMap:   slugMap,
		RepoRoots: repoRoots,
	})
	if err != nil {
		fmt.Fprintf(stderr, "convert: %v\n", err)
		return 1
	}

	if !dryRun {
		snapData, err := json.MarshalIndent(res.Snapshot, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "convert: encode snapshot: %v\n", err)
			return 1
		}
		snapData = append(snapData, '\n')
		reportData, err := json.MarshalIndent(res.Report, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "convert: encode report: %v\n", err)
			return 1
		}
		reportData = append(reportData, '\n')
		quarantineData := []byte(engrammigrate.RenderQuarantineMarkdown(res.Quarantine))

		if err := writeFileAtomic0600(outPath, snapData); err != nil {
			fmt.Fprintf(stderr, "convert: write --out: %v\n", err)
			return 1
		}
		if err := writeFileAtomic0600(reportPath, reportData); err != nil {
			fmt.Fprintf(stderr, "convert: write --report: %v\n", err)
			return 1
		}
		if err := writeFileAtomic0600(quarantinePath, quarantineData); err != nil {
			fmt.Fprintf(stderr, "convert: write --quarantine: %v\n", err)
			return 1
		}
	}

	inv := res.Report.Inventory
	rel := res.Report.Relations
	active, needsReview := 0, 0
	for _, p := range res.Report.Promotions {
		if p.StatusFinal == "active" {
			active++
		} else {
			needsReview++
		}
	}
	label := "convert"
	if dryRun {
		label = "convert [dry-run]"
	}
	fmt.Fprintf(stdout, "%s: inventory total=%d auto=%d quarantine=%d excluded_session_summary=%d other=%d | relations total=%d mapped=%d unsupported=%d skipped=%d | scrub_redactions=%d | promotions active=%d needs_review=%d\n",
		label, inv.TotalExport, inv.Automatico, inv.Cuarentena, inv.ExcluidasSessionSummary, inv.OtrasExclusionesReportadas,
		rel.TotalRelations, rel.MappedRelations, rel.UnsupportedRelations, rel.SkippedRelations,
		res.Report.Scrub.TotalRedactions, active, needsReview)
	if !dryRun {
		fmt.Fprintf(stdout, "wrote snapshot=%s report=%s quarantine=%s\n", outPath, reportPath, quarantinePath)
	}
	return 0
}

func runScrubCheck(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "help" {
		fmt.Fprint(stdout, usageScrubCheck)
		return 0
	}
	fs := flag.NewFlagSet("scrub-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	var inPath string
	var jsonOut bool
	fs.StringVar(&inPath, "in", "", "snapshot JSON v1 input")
	fs.BoolVar(&jsonOut, "json", false, "JSON output")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageScrubCheck)
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "scrub-check: unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if inPath == "" {
		fmt.Fprintln(stderr, "scrub-check: --in is required")
		return 2
	}

	snap, err := portable.ReadSnapshotFile(inPath)
	if err != nil {
		fmt.Fprintf(stderr, "scrub-check: read snapshot: %v\n", err)
		return 1
	}
	findings := engrammigrate.ScanSnapshot(snap)
	if findings == nil {
		findings = make([]engrammigrate.SnapshotScrubFinding, 0)
	}

	if jsonOut {
		payload := struct {
			Clean         bool                                 `json:"clean"`
			FindingsCount int                                  `json:"findings_count"`
			Findings      []engrammigrate.SnapshotScrubFinding `json:"findings"`
		}{
			Clean:         len(findings) == 0,
			FindingsCount: len(findings),
			Findings:      findings,
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(payload); err != nil {
			fmt.Fprintf(stderr, "scrub-check: encode output: %v\n", err)
			return 1
		}
	} else if len(findings) == 0 {
		fmt.Fprintln(stdout, "scrub-check: clean (0 findings)")
	} else {
		fmt.Fprintf(stdout, "scrub-check: %d finding(s)\n", len(findings))
		for _, f := range findings {
			fmt.Fprintf(stdout, "- %s [%s] x%d\n", f.Location, f.Category, f.Count)
		}
	}

	if len(findings) == 0 {
		return 0
	}
	return 3
}

// writeFileAtomic0600 creates parent directories (0700) and atomically replaces
// path with data (temp file in the same directory + chmod 0600 + sync + rename).
func writeFileAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".engram-migrate-*.tmp")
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
	if err := tmp.Chmod(0o600); err != nil {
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
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	ok = true
	return nil
}

func runDisableEngram(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "help" {
		fmt.Fprint(stdout, usageDisableEngram)
		return 0
	}
	fs := flag.NewFlagSet("disable-engram", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	var client, openCodeConfig, antigravityConfig string
	var dryRun, yes, jsonOut bool
	fs.StringVar(&client, "client", "all", "opencode | antigravity | all")
	fs.StringVar(&openCodeConfig, "opencode-config", "", "OpenCode config path")
	fs.StringVar(&antigravityConfig, "antigravity-config", "", "Antigravity config path")
	fs.BoolVar(&dryRun, "dry-run", false, "preview without writing")
	fs.BoolVar(&yes, "yes", false, "confirm writes")
	fs.BoolVar(&jsonOut, "json", false, "JSON output")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usageDisableEngram)
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "disable-engram: unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if !dryRun && !yes {
		fmt.Fprintln(stderr, "disable-engram: refusing to modify configs without confirmation; pass --dry-run to preview or --yes to write with backups")
		return 2
	}

	report, err := engrammigrate.DisableEngram(engrammigrate.DisableEngramOptions{
		Client:            engrammigrate.CutoverClient(client),
		OpenCodeConfig:    openCodeConfig,
		AntigravityConfig: antigravityConfig,
		DryRun:            dryRun,
	})
	if err != nil {
		if errors.Is(err, engrammigrate.ErrInvalidCutoverClient) {
			fmt.Fprintf(stderr, "disable-engram: %v\n", err)
			return 2
		}
		fmt.Fprintf(stderr, "disable-engram: %v\n", err)
		return 1
	}

	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintf(stderr, "disable-engram: encode output: %v\n", err)
			return 1
		}
		return 0
	}

	mode := "applied"
	if report.DryRun {
		mode = "dry-run"
	}
	fmt.Fprintf(stdout, "disable-engram [%s]: %d result(s)\n", mode, len(report.Results))
	for _, res := range report.Results {
		fmt.Fprintf(stdout, "- client=%s action=%s config=%s container=%s removed=%s\n",
			res.Client, res.Action, res.ConfigPath, res.ContainerKey, strings.Join(res.RemovedKeys, ","))
		if res.BackupPath != "" {
			fmt.Fprintf(stdout, "  backup=%s\n", res.BackupPath)
		}
	}
	return 0
}
