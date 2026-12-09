package ingest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrNotGitRepo is returned when a registered root_path is not a Git work tree.
var ErrNotGitRepo = errors.New("ingest: not a git repository")

func runGit(ctx context.Context, root string, args ...string) (string, error) {
	full := append([]string{"-C", root}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// isGitRepo distinguishes "not a repo" (A3) from an initialised repo with no commits.
func isGitRepo(ctx context.Context, root string) bool {
	out, err := runGit(ctx, root, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// headSHA returns (sha, true, nil) for a repo with at least one commit, (\"\", false,
// nil) for an empty repo and ErrNotGitRepo when the path is not a Git work tree.
func headSHA(ctx context.Context, root string) (string, bool, error) {
	if !isGitRepo(ctx, root) {
		return "", false, ErrNotGitRepo
	}
	out, err := runGit(ctx, root, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", false, nil
	}
	sha := strings.TrimSpace(out)
	if sha == "" {
		return "", false, nil
	}
	return sha, true, nil
}

func mergeBaseIsAncestor(ctx context.Context, root, ancestor, descendant string) bool {
	if ancestor == "" || descendant == "" {
		return false
	}
	_, err := runGit(ctx, root, "merge-base", "--is-ancestor", ancestor, descendant)
	return err == nil
}

// revList returns the chronological first-parent history for revRange (A4 phase 1).
func revList(ctx context.Context, root, revRange string) ([]string, error) {
	out, err := runGit(ctx, root, "rev-list", "--reverse", "--first-parent", revRange)
	if err != nil {
		return nil, err
	}
	return splitLines(out), nil
}

// commitMeta returns the subject and body separated by NUL (A4 non-ambiguous).
func commitMeta(ctx context.Context, root, sha string) (subject, body string, err error) {
	out, err := runGit(ctx, root, "show", "-s", "--format=%s%x00%b", sha)
	if err != nil {
		return "", "", err
	}
	parts := strings.SplitN(out, "\x00", 2)
	subject = strings.TrimSpace(parts[0])
	if len(parts) == 2 {
		body = parts[1]
	}
	return subject, body, nil
}

type nameStatus struct {
	Status string
	Old    string
	New    string
}

// nameStatusFor returns the first-parent name-status records for a commit as NUL-
// delimited tokens (A4 phase 2). Rename/copy statuses carry old and new paths.
func nameStatusFor(ctx context.Context, root, sha string) ([]nameStatus, error) {
	out, err := runGit(ctx, root, "show", "--first-parent", "-m", "--name-status", "-M", "-z", "--format=", sha)
	if err != nil {
		return nil, err
	}
	toks := splitNUL(out)
	var res []nameStatus
	for i := 0; i < len(toks); {
		st := toks[i]
		i++
		if st == "" {
			continue
		}
		if strings.HasPrefix(st, "R") || strings.HasPrefix(st, "C") {
			if i+1 >= len(toks) {
				break
			}
			res = append(res, nameStatus{Status: st, Old: toks[i], New: toks[i+1]})
			i += 2
			continue
		}
		if i >= len(toks) {
			break
		}
		res = append(res, nameStatus{Status: st, Old: toks[i], New: toks[i]})
		i++
	}
	return res, nil
}

// lsTreeHEAD lists files under dir from the committed HEAD tree (A2), never the
// working tree.
func lsTreeHEAD(ctx context.Context, root, dir string) ([]string, error) {
	out, err := runGit(ctx, root, "ls-tree", "-r", "-z", "--name-only", "HEAD", "--", dir)
	if err != nil {
		return nil, err
	}
	return splitNUL(out), nil
}

// showHEAD reads a file from the committed HEAD tree (A2).
func showHEAD(ctx context.Context, root, path string) (string, error) {
	return runGit(ctx, root, "show", "HEAD:"+path)
}

func splitLines(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func splitNUL(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "\x00")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// IsGitRepo reports whether root is inside a Git work tree (exported for the CLI).
func IsGitRepo(ctx context.Context, root string) bool { return isGitRepo(ctx, root) }

// RepoRemoteURL returns the origin URL, or "" when the repo has no origin remote.
func RepoRemoteURL(ctx context.Context, root string) (string, error) {
	out, err := runGit(ctx, root, "remote", "get-url", "origin")
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(out), nil
}
