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
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sanahujadev/skills-agents/memory/internal/domain"
	"github.com/sanahujadev/skills-agents/memory/internal/ingest"
	"github.com/sanahujadev/skills-agents/memory/internal/query"
	"github.com/sanahujadev/skills-agents/memory/internal/store"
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
}

var valueFlags = map[string]bool{
	"db": true, "role": true, "slug": true, "repo": true, "max-commits": true,
	"kind": true, "title": true, "body": true, "source": true, "id": true,
	"verified-commit": true, "applies-to": true, "from": true, "to": true,
	"relation": true, "note": true, "set": true, "limit": true, "status": true,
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

	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = st.Close() }()

	if err := dispatch(context.Background(), opt, role, st, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return exitCode(err)
	}
	return 0
}

func dispatch(ctx context.Context, opt cliOptions, role domain.Role, st *store.Store, stdout io.Writer) error {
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
	layer, err := edgeLayerFor(rel, fromNode.Layer, toNode.Layer)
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

// edgeLayerFor derives the edge layer from the endpoints (A2). supersedes exists in
// all three layers, so the relation alone is not enough.
func edgeLayerFor(rel domain.EdgeRelation, fromLayer, toLayer domain.Layer) (domain.Layer, error) {
	switch rel {
	case domain.RelTouches, domain.RelImplements:
		return domain.LayerHard, nil
	case domain.RelAppliesTo:
		if fromLayer != domain.LayerGranular || toLayer != domain.LayerHard {
			return 0, fmt.Errorf("%w: applies_to requires layer 2 -> layer 1", domain.ErrInvalidEdge)
		}
		return domain.LayerGranular, nil
	case domain.RelContradicts:
		return domain.LayerGranular, nil
	case domain.RelDependsOn, domain.RelDefers, domain.RelCrossRepoContract:
		return domain.LayerMacro, nil
	case domain.RelSupersedes:
		if fromLayer != toLayer {
			return 0, fmt.Errorf("%w: supersedes endpoints must share a layer", domain.ErrInvalidEdge)
		}
		return fromLayer, nil
	default:
		return 0, fmt.Errorf("%w: unknown relation %q", domain.ErrInvalidEdge, rel)
	}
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
	if errors.Is(err, errUsage) || errors.Is(err, domain.ErrForbiddenRole) {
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

Exit codes: 0 success; 1 operational/not found; 2 invalid usage or forbidden role.
`
