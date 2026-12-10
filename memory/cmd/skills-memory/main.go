// Command skills-memory is the deterministic CLI for the architectural memory index.
// It is opt-in, CGO-free and role-gated: --role is mandatory for every read/write
// command (never defaults to human, C5); only ingest runs without a role.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/ingest"
	"github.com/sanahujadev/skills-agents/memory/internal/mcp"
	"github.com/sanahujadev/skills-agents/memory/internal/portable"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/setupmcp"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
	"github.com/sanahujadev/skills-agents/memory/internal/ui"
)

var errUsage = errors.New("usage")

func usagef(format string, a ...any) error {
	return fmt.Errorf("%w: %s", errUsage, fmt.Sprintf(format, a...))
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type cliOptions struct {
	subcommand  string
	positionals []string
	flags       map[string][]string
}

func (o cliOptions) last(name string) string {
	v := o.flags[name]
	if len(v) == 0 {
		return ""
	}
	return v[len(v)-1]
}

func (o cliOptions) all(name string) []string { return o.flags[name] }

func (o cliOptions) has(name string) bool { return len(o.flags[name]) > 0 }

var boolFlags = map[string]bool{
	"json": true, "all": true, "purge-soft": true, "include-superseded": true, "help": true,
	"dry-run": true,
}

var valueFlags = map[string]bool{
	"db": true, "role": true, "slug": true, "repo": true, "max-commits": true,
	"kind": true, "title": true, "body": true, "source": true, "id": true,
	"verified-commit": true, "applies-to": true, "from": true, "to": true,
	"relation": true, "note": true, "set": true, "limit": true, "status": true,
	"layers": true, "out": true, "on-conflict": true, "in": true, "port": true,
	"client": true, "opencode-config": true, "antigravity-config": true, "bin-path": true,
}

// parseArgs accepts flags in any position (A3), so "--json recall q" and
// "recall q --json" behave identically.
func parseArgs(args []string) (cliOptions, error) {
	o := cliOptions{flags: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-h" || a == "--help" {
			o.flags["help"] = append(o.flags["help"], "true")
			continue
		}
		if strings.HasPrefix(a, "--") {
			name := strings.TrimPrefix(a, "--")
			val := ""
			hasVal := false
			if eq := strings.Index(name, "="); eq >= 0 {
				val = name[eq+1:]
				name = name[:eq]
				hasVal = true
			}
			switch {
			case boolFlags[name]:
				if hasVal {
					switch val {
					case "true":
						o.flags[name] = append(o.flags[name], "true")
					case "false":
						// explicit false: leave unset
					default:
						return o, usagef("flag --%s expects true/false", name)
					}
				} else {
					o.flags[name] = append(o.flags[name], "true")
				}
			case valueFlags[name]:
				if !hasVal {
					if i+1 >= len(args) {
						return o, usagef("flag --%s requires a value", name)
					}
					i++
					val = args[i]
				}
				o.flags[name] = append(o.flags[name], val)
			default:
				return o, usagef("unknown flag --%s", name)
			}
			continue
		}
		if o.subcommand == "" {
			o.subcommand = a
		} else {
			o.positionals = append(o.positionals, a)
		}
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runWithContext(ctx, args, os.Stdin, stdout, stderr)
}

func runWithIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runWithContext(context.Background(), args, stdin, stdout, stderr)
}

func runWithContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opt, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if opt.has("help") || opt.subcommand == "help" {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	if opt.subcommand == "" {
		fmt.Fprint(stderr, usageText)
		return 2
	}

	dbPath := opt.last("db")
	if dbPath == "" {
		dbPath = os.Getenv("SKILLS_MEMORY_DB")
	}
	if dbPath == "" {
		dbPath = defaultDBPath()
	}

	// C5: every command except ingest requires an explicit valid role.
	var role domain.Role
	if opt.subcommand != "ingest" {
		roleStr := opt.last("role")
		if roleStr == "" {
			roleStr = os.Getenv("SKILLS_MEMORY_ROLE")
		}
		parsed, err := domain.ParseRole(roleStr)
		if err != nil {
			fmt.Fprintf(stderr, "invalid role: %v\n", err)
			return 2
		}
		role = parsed
	}

	// PDR-014/015/016: export/import/ui/setup-mcp narrow the global role set per
	// subcommand and must reject BEFORE store.Open, so a forbidden role never
	// creates or touches the DB.
	switch opt.subcommand {
	case "export", "import", "ui", "setup-mcp":
		if !roleAllowedForSubcommand(opt.subcommand, role) {
			fmt.Fprintf(stderr, "invalid role: %q is not allowed for %s\n", role, opt.subcommand)
			return 2
		}
	}
	// setup-mcp only merges JSON configs: run it before store.Open and never create
	// or touch the SQLite database (works on a fresh machine before the first ingest).
	if opt.subcommand == "setup-mcp" {
		return runSetupMCP(opt, stdout, stderr)
	}
	// Validate subcommand arguments that must fail with exit 2 before any DB I/O.
	switch opt.subcommand {
	case "export":
		if _, err := parseExportOptions(opt); err != nil {
			fmt.Fprintln(stderr, err)
			return exitCode(err)
		}
		// M3: export never creates a database as a side effect.
		if _, err := os.Stat(dbPath); err != nil {
			fmt.Fprintf(stderr, "export: database not found: %s\n", dbPath)
			return 1
		}
	case "import":
		if _, err := resolveImportSource(opt); err != nil {
			fmt.Fprintln(stderr, err)
			return exitCode(err)
		}
		if _, err := parseConflictPolicy(opt); err != nil {
			fmt.Fprintln(stderr, err)
			return exitCode(err)
		}
	case "ui":
		if _, err := parseUIOptions(opt); err != nil {
			fmt.Fprintln(stderr, err)
			return exitCode(err)
		}
		// ui, like export, never creates a database as a side effect.
		if _, err := os.Stat(dbPath); err != nil {
			fmt.Fprintf(stderr, "ui: database not found: %s\n", dbPath)
			return 1
		}
	}

	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = st.Close() }()

	if err := dispatch(ctx, opt, role, st, stdin, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, err)
		return exitCode(err)
	}
	return 0
}

func dispatch(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdin io.Reader, stdout, stderr io.Writer) error {
	switch opt.subcommand {
	case "ingest":
		return cmdIngest(ctx, opt, st, stdout)
	case "repo":
		return cmdRepo(ctx, opt, role, st, stdout)
	case "remember":
		return cmdRemember(ctx, opt, role, st, stdout)
	case "link":
		return cmdLink(ctx, opt, role, st, stdout)
	case "status":
		return cmdStatus(ctx, opt, role, st, stdout)
	case "recall":
		return cmdRecall(ctx, opt, role, st, stdout)
	case "impact":
		return cmdImpact(ctx, opt, role, st, stdout)
	case "context-pack":
		return cmdContextPack(ctx, opt, role, st, stdout)
	case "roadmap":
		return cmdRoadmap(ctx, opt, role, st, stdout)
	case "export":
		return cmdExport(ctx, opt, role, st, stdout)
	case "import":
		return cmdImport(ctx, opt, role, st, stdout)
	case "ui":
		return cmdUI(ctx, opt, role, st, stdout)
	case "mcp":
		if len(opt.positionals) != 0 {
			return usagef("mcp takes no positional arguments")
		}
		srv, err := mcp.NewServer("skills-memory", "0.2.0", role)
		if err != nil {
			return err
		}
		if err := mcp.RegisterMemoryTools(srv, st, query.New(st), role); err != nil {
			return err
		}
		return srv.Serve(ctx, stdin, stdout, stderr)
	default:
		return usagef("unknown subcommand %q", opt.subcommand)
	}
}

func cmdRepo(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if len(opt.positionals) == 0 {
		return usagef("repo requires add|list|remove")
	}
	switch opt.positionals[0] {
	case "list":
		repos, err := st.ListRepos(ctx)
		if err != nil {
			return err
		}
		if opt.has("json") {
			return writeJSON(stdout, repos)
		}
		for _, r := range repos {
			fmt.Fprintf(stdout, "%s\t%s\n", r.Slug, r.RootPath)
		}
		return nil
	case "add":
		// M5: repo add is a trusted Layer-1 registration operation gated by human (C6).
		if role != domain.RoleHuman {
			return fmt.Errorf("%w: repo add requires human", domain.ErrForbiddenRole)
		}
		if len(opt.positionals) < 2 {
			return usagef("repo add requires <path>")
		}
		path := opt.positionals[1]
		if !ingest.IsGitRepo(ctx, path) {
			return fmt.Errorf("not a git repository: %s", path)
		}
		slug := opt.last("slug")
		if slug == "" {
			remote, _ := ingest.RepoRemoteURL(ctx, path)
			slug = domain.NormalizeRepoSlug(remote, filepath.Base(path))
		}
		if err := st.AddRepo(ctx, domain.Repo{Slug: slug, RootPath: path}); err != nil {
			return err
		}
		if opt.has("json") {
			return writeJSON(stdout, map[string]string{"slug": slug, "root_path": path})
		}
		fmt.Fprintln(stdout, slug)
		return nil
	case "remove":
		// M5: repo remove is a trusted Layer-1 registration operation gated by human (C6).
		if role != domain.RoleHuman {
			return fmt.Errorf("%w: repo remove requires human", domain.ErrForbiddenRole)
		}
		if len(opt.positionals) < 2 {
			return usagef("repo remove requires <slug>")
		}
		if err := st.RemoveRepo(ctx, opt.positionals[1], opt.has("purge-soft")); err != nil {
			return err
		}
		if opt.has("json") {
			return writeJSON(stdout, map[string]string{"removed": opt.positionals[1]})
		}
		fmt.Fprintln(stdout, "removed "+opt.positionals[1])
		return nil
	default:
		return usagef("invalid repo subcommand: %s", opt.positionals[0])
	}
}

func cmdIngest(ctx context.Context, opt cliOptions, st *store.Store, stdout io.Writer) error {
	opts := ingest.Options{}
	if v := opt.last("max-commits"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return usagef("invalid --max-commits: %s", v)
		}
		opts.MaxCommits = n
	}
	var results []ingest.Result
	var err error
	switch {
	case opt.has("all"):
		results, err = ingest.IngestAll(ctx, st, opts)
	case opt.last("repo") != "":
		var r ingest.Result
		r, err = ingest.IngestRepo(ctx, st, opt.last("repo"), opts)
		results = []ingest.Result{r}
	default:
		return usagef("ingest requires --repo <slug> or --all")
	}
	if err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, results)
	}
	for _, r := range results {
		fmt.Fprintf(stdout, "%s commits=%d files=%d docs=%d drift=%d rebased=%t incomplete=%t last=%s\n",
			r.RepoSlug, r.CommitsProcessed, r.FilesTouched, r.DocsParsed, r.DriftMarked, r.Rebased, r.Incomplete, r.LastIngestedSHA)
	}
	return nil
}

func cmdRemember(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	kindStr := opt.last("kind")
	title := opt.last("title")
	source := opt.last("source")
	if kindStr == "" || title == "" || source == "" {
		return usagef("remember requires --kind, --title and --source")
	}
	kind := domain.NodeKind(kindStr)
	layer, err := domain.LayerForKind(kind)
	if err != nil {
		return usagef("invalid --kind: %v", err)
	}
	if layer == domain.LayerHard {
		return usagef("remember does not apply to layer 1 (reserved to ingest, C6)")
	}
	id := opt.last("id")
	if id == "" {
		id = string(kind) + "-" + randomHex(8)
	}
	var repo *string
	if r := opt.last("repo"); r != "" {
		repo = &r
	}
	node := domain.Node{
		ID: id, Layer: layer, Kind: kind, RepoSlug: repo,
		Title: title, Body: opt.last("body"), Source: source,
		Status: domain.StatusActive, VerifiedCommit: opt.last("verified-commit"),
	}
	if err := st.UpsertNodeAs(ctx, role, node); err != nil {
		return err
	}
	for _, target := range opt.all("applies-to") {
		edge := domain.Edge{FromID: id, ToID: target, Relation: domain.RelAppliesTo, Layer: domain.LayerGranular, Source: source}
		if err := st.UpsertEdgeAs(ctx, role, edge); err != nil {
			return err
		}
	}
	if opt.has("json") {
		return writeJSON(stdout, map[string]string{"id": id})
	}
	fmt.Fprintln(stdout, id)
	return nil
}

func cmdLink(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	from := opt.last("from")
	to := opt.last("to")
	relStr := opt.last("relation")
	source := opt.last("source")
	if from == "" || to == "" || relStr == "" || source == "" {
		return usagef("link requires --from, --to, --relation and --source")
	}
	fromNode, err := st.GetNode(ctx, from)
	if err != nil {
		return err
	}
	toNode, err := st.GetNode(ctx, to)
	if err != nil {
		return err
	}
	rel := domain.EdgeRelation(relStr)
	layer, err := domain.EdgeLayerFor(rel, fromNode.Layer, toNode.Layer)
	if err != nil {
		return err
	}
	edge := domain.Edge{FromID: from, ToID: to, Relation: rel, Layer: layer, Source: source, Note: opt.last("note")}
	if err := st.UpsertEdgeAs(ctx, role, edge); err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, edge)
	}
	fmt.Fprintf(stdout, "%s %s %s\n", from, rel, to)
	return nil
}

func cmdStatus(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	id := opt.last("id")
	set := opt.last("set")
	if id == "" || set == "" {
		return usagef("status requires --id and --set")
	}
	status := domain.Status(set)
	if !status.Valid() {
		return usagef("invalid --set: %s", set)
	}
	if err := st.UpdateNodeStatusAs(ctx, role, id, status, opt.last("verified-commit")); err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, map[string]string{"id": id, "status": string(status)})
	}
	fmt.Fprintf(stdout, "%s -> %s\n", id, status)
	return nil
}

func cmdRecall(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if len(opt.positionals) == 0 {
		return usagef("recall requires <query>")
	}
	limit, err := parseLimit(opt)
	if err != nil {
		return err
	}
	nodes, err := query.New(st).Recall(ctx, role, query.RecallParams{
		Query: opt.positionals[0], RepoSlug: opt.last("repo"), Kind: opt.last("kind"),
		IncludeSuperseded: opt.has("include-superseded"), Limit: limit,
	})
	if err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, nodes)
	}
	for _, n := range nodes {
		fmt.Fprintf(stdout, "%s [%s] %s\n", n.ID, n.Kind, n.Title)
	}
	return nil
}

func cmdImpact(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if len(opt.positionals) == 0 {
		return usagef("impact requires <target>")
	}
	limit, err := parseLimit(opt)
	if err != nil {
		return err
	}
	res, err := query.New(st).Impact(ctx, role, query.ImpactParams{Target: opt.positionals[0], RepoSlug: opt.last("repo"), Limit: limit})
	if err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, res)
	}
	// I1: architect results have nil Layer1/Layer2; guard before formatting text.
	layer1 := 0
	if res.Layer1 != nil {
		layer1 = len(res.Layer1.Commits) + len(res.Layer1.Docs)
	}
	layer2 := 0
	if res.Layer2 != nil {
		layer2 = len(res.Layer2.Invariants) + len(res.Layer2.Gotchas) + len(res.Layer2.Runbooks) + len(res.Layer2.Incidents)
	}
	fmt.Fprintf(stdout, "target=%s layer1=%d layer2=%d layer3=%d\n", opt.positionals[0], layer1, layer2, len(res.Layer3.Nodes))
	return nil
}

func cmdContextPack(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if len(opt.positionals) == 0 {
		return usagef("context-pack requires <target>")
	}
	res, err := query.New(st).ContextPack(ctx, role, query.ContextPackParams{Target: opt.positionals[0], RepoSlug: opt.last("repo")})
	if err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, res)
	}
	fmt.Fprint(stdout, res.Text)
	return nil
}

func cmdRoadmap(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	limit, err := parseLimit(opt)
	if err != nil {
		return err
	}
	nodes, err := query.New(st).Roadmap(ctx, role, query.RoadmapParams{
		RepoSlug: opt.last("repo"), Status: opt.last("status"),
		IncludeSuperseded: opt.has("include-superseded"), Limit: limit,
	})
	if err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, nodes)
	}
	for _, n := range nodes {
		fmt.Fprintf(stdout, "%s [%s] %s\n", n.ID, n.Kind, n.Title)
	}
	return nil
}

func cmdExport(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if role != domain.RoleHuman && role != domain.RoleReviewer {
		return fmt.Errorf("%w: export requires human or reviewer", domain.ErrForbiddenRole)
	}
	exportOpts, err := parseExportOptions(opt)
	if err != nil {
		return err
	}
	snap, err := portable.Export(ctx, st.DB(), exportOpts)
	if err != nil {
		return err
	}
	written, err := portable.WriteSnapshotFile(snap, exportOpts.OutPath, defaultExportsDir())
	if err != nil {
		return err
	}
	refOnly := 0
	for _, n := range snap.Nodes {
		if n.RefOnly {
			refOnly++
		}
	}
	report := portable.ExportReport{
		Path: written, SchemaVersion: snap.SchemaVersion, Filters: snap.Filters,
		Repos: len(snap.Repos), Nodes: len(snap.Nodes), RefOnlyNodes: refOnly, Edges: len(snap.Edges),
	}
	if opt.has("json") {
		return writeJSON(stdout, report)
	}
	fmt.Fprintf(stdout, "exported %s schema_version=%d layers=%v repo=%q repos=%d nodes=%d ref_only_nodes=%d edges=%d\n",
		report.Path, report.SchemaVersion, report.Filters.Layers, report.Filters.Repo,
		report.Repos, report.Nodes, report.RefOnlyNodes, report.Edges)
	return nil
}

func cmdImport(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if role != domain.RoleHuman {
		return fmt.Errorf("%w: import requires human", domain.ErrForbiddenRole)
	}
	inPath, err := resolveImportSource(opt)
	if err != nil {
		return err
	}
	policy, err := parseConflictPolicy(opt)
	if err != nil {
		return err
	}
	snap, err := portable.ReadSnapshotFile(inPath)
	if err != nil {
		return err
	}
	report, err := portable.Import(ctx, st.DB(), snap, portable.ImportOptions{OnConflict: policy, DryRun: opt.has("dry-run")})
	if err != nil {
		return err
	}
	if opt.has("json") {
		return writeJSON(stdout, report)
	}
	fmt.Fprintf(stdout, "dry_run=%t repos(inserted=%d updated=%d skipped=%d) nodes(inserted=%d updated=%d skipped=%d) edges(inserted=%d updated=%d skipped=%d)\n",
		report.DryRun,
		report.Repos.Inserted, report.Repos.Updated, report.Repos.Skipped,
		report.Nodes.Inserted, report.Nodes.Updated, report.Nodes.Skipped,
		report.Edges.Inserted, report.Edges.Updated, report.Edges.Skipped)
	if len(report.UnlinkedRepos) > 0 {
		fmt.Fprintln(stdout, "Unlinked repos (bind local path and ingest):")
		for _, slug := range report.UnlinkedRepos {
			fmt.Fprintf(stdout, "  skills-memory --role human repo add <local-path> --slug %s\n", slug)
			fmt.Fprintf(stdout, "  skills-memory ingest --repo %s\n", slug)
		}
	}
	return nil
}

func cmdUI(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
	if role != domain.RoleHuman {
		return fmt.Errorf("%w: ui requires human", domain.ErrForbiddenRole)
	}
	port, err := parseUIOptions(opt)
	if err != nil {
		return err
	}
	return ui.Serve(ctx, st, port, stdout)
}

// parseUIOptions validates every ui argument that must fail fast with exit 2,
// before the store is opened (the runWithContext pre-validation also uses it).
func parseUIOptions(opt cliOptions) (int, error) {
	if opt.has("json") {
		return 0, usagef("--json is not supported by ui")
	}
	if len(opt.positionals) > 0 {
		return 0, usagef("ui does not accept positional arguments")
	}
	port := 8787
	if opt.has("port") {
		raw := strings.TrimSpace(opt.last("port"))
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 65535 {
			return 0, usagef("invalid --port: %q", raw)
		}
		port = n
	}
	return port, nil
}

// runSetupMCP merges the MCP configs without opening the SQLite store, so it also
// works on a brand-new machine (before any database exists).
func runSetupMCP(opt cliOptions, stdout, stderr io.Writer) int {
	if len(opt.positionals) > 0 {
		fmt.Fprintln(stderr, usagef("setup-mcp does not accept positional arguments"))
		return 2
	}
	report, err := setupmcp.Run(setupmcp.Options{
		Client:            opt.last("client"),
		BinPath:           opt.last("bin-path"),
		OpenCodeConfig:    opt.last("opencode-config"),
		AntigravityConfig: opt.last("antigravity-config"),
		DryRun:            opt.has("dry-run"),
	})
	if report == nil {
		// Invalid client (exit 2) or an early resolution error (exit 1).
		fmt.Fprintln(stderr, err)
		return exitCode(err)
	}
	if opt.has("json") {
		if werr := writeJSON(stdout, report); werr != nil {
			fmt.Fprintln(stderr, werr)
			return 1
		}
	} else {
		printSetupMCPReport(stdout, report)
	}
	if err != nil {
		// M3: one concise stderr line; the structured report already went to stdout.
		fmt.Fprintf(stderr, "setup-mcp: %s\n", err)
		return exitCode(err)
	}
	return 0
}

func printSetupMCPReport(w io.Writer, report *setupmcp.Report) {
	fmt.Fprintf(w, "dry_run=%t bin_path=%s\n", report.DryRun, report.BinPath)
	for _, res := range report.Results {
		fmt.Fprintf(w, "%s: %s (%s)\n", res.Client, res.Status, res.ConfigPath)
		if res.BackupPath != "" {
			fmt.Fprintf(w, "  backup: %s\n", res.BackupPath)
		}
		if res.Message != "" {
			fmt.Fprintf(w, "  note: %s\n", res.Message)
		}
		if res.Snippet != "" && (res.Status == setupmcp.StatusSkippedMissing || strings.HasPrefix(res.Status, "error_")) {
			fmt.Fprintf(w, "%s", res.Snippet)
		}
	}
}

func roleAllowedForSubcommand(sub string, role domain.Role) bool {
	switch sub {
	case "export":
		return role == domain.RoleHuman || role == domain.RoleReviewer
	case "import", "ui", "setup-mcp":
		return role == domain.RoleHuman
	default:
		return true
	}
}

func parseExportOptions(opt cliOptions) (portable.ExportOptions, error) {
	if len(opt.positionals) > 0 {
		return portable.ExportOptions{}, usagef("export takes no positional arguments")
	}
	var layers []int
	if opt.has("layers") {
		normalized, err := parseLayersCSV(opt.last("layers"))
		if err != nil {
			return portable.ExportOptions{}, err
		}
		layers = normalized
	}
	return portable.ExportOptions{Layers: layers, Repo: opt.last("repo"), OutPath: opt.last("out")}, nil
}

func parseLayersCSV(raw string) ([]int, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, usagef("--layers requires a non-empty value")
	}
	parts := strings.Split(raw, ",")
	layers := make([]int, 0, len(parts))
	for _, p := range parts {
		value := strings.TrimSpace(p)
		n, err := strconv.Atoi(value)
		if err != nil {
			return nil, usagef("invalid --layers value %q", value)
		}
		layers = append(layers, n)
	}
	return portable.ValidateExportLayers(layers)
}

func resolveImportSource(opt cliOptions) (string, error) {
	in := opt.last("in")
	if opt.has("in") && strings.TrimSpace(in) == "" {
		return "", usagef("--in requires a non-empty path")
	}
	switch {
	case in != "" && len(opt.positionals) > 0:
		return "", usagef("import accepts either <snapshot.json> or --in, not both")
	case in == "" && len(opt.positionals) == 0:
		return "", usagef("import requires <snapshot.json> or --in <path>")
	case in == "" && len(opt.positionals) > 1:
		return "", usagef("import accepts a single snapshot path")
	case in != "":
		return in, nil
	default:
		return opt.positionals[0], nil
	}
}

func parseConflictPolicy(opt cliOptions) (portable.ConflictPolicy, error) {
	switch v := opt.last("on-conflict"); v {
	case "", string(portable.ConflictNewest):
		return portable.ConflictNewest, nil
	case string(portable.ConflictSkip):
		return portable.ConflictSkip, nil
	case string(portable.ConflictOverwrite):
		return portable.ConflictOverwrite, nil
	default:
		return "", fmt.Errorf("%w: %q", portable.ErrInvalidConflictPolicy, v)
	}
}

func parseLimit(opt cliOptions) (int, error) {
	v := opt.last("limit")
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, usagef("invalid --limit: %s", v)
	}
	return n, nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, errUsage) || errors.Is(err, domain.ErrForbiddenRole) ||
		errors.Is(err, portable.ErrInvalidLayers) || errors.Is(err, portable.ErrInvalidConflictPolicy) ||
		errors.Is(err, setupmcp.ErrInvalidClient) {
		return 2
	}
	return 1
}

func defaultDBPath() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "skills-agents-memory", "memory.db")
}

func defaultExportsDir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "skills-agents-memory", "exports")
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

const usageText = `Usage: skills-memory [--db <path>] [--role <architect|reviewer|human>] [--json] <command> ...

Global flags may appear before or after the subcommand.
  --db <path>      Database path (or SKILLS_MEMORY_DB).
  --role <role>    architect | reviewer | human (or SKILLS_MEMORY_ROLE; mandatory except ingest).
  --json           Deterministic JSON output.

Commands:
  repo add <path> [--slug <slug>]
  repo list
  repo remove <slug> [--purge-soft]
  ingest [--repo <slug> | --all] [--max-commits N]
  remember --kind <k> --title <t> --body <b> --source <s> [--repo <slug>] [--id <id>] [--verified-commit <sha>] [--applies-to <nodeID>...]
  link --from <id> --to <id> --relation <rel> --source <s> [--note <n>]
  status --id <id> --set <active|needs_review|superseded> [--verified-commit <sha>]
  recall <query> [--repo <slug>] [--kind <k>] [--include-superseded] [--limit N]
  impact <target> [--repo <slug>] [--limit N]
  context-pack <target> [--repo <slug>]
  roadmap [--repo <slug>] [--status <s>] [--include-superseded]
  export --role <human|reviewer> [--layers <2,3>] [--repo <slug>] [--out <path>] [--json]
  import --role <human> (<snapshot.json> | --in <path>) [--on-conflict newest|skip|overwrite] [--dry-run] [--json]
  ui --role human [--port <0..65535>] [--db <path>]   read-only dashboard on 127.0.0.1
  setup-mcp --role human [--client all|opencode|antigravity] [--opencode-config <path>] [--antigravity-config <path>] [--bin-path <path>] [--dry-run] [--json]
  mcp [--db <path>] --role <architect|reviewer|human>   JSON-RPC 2.0 stdio server

Exit codes: 0 success; 1 operational/not found; 2 invalid usage or forbidden role.
`
