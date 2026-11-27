package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}

	return strings.TrimSpace(string(out)), nil
}

func Toplevel(ctx context.Context, dir string) (string, error) {
	return Run(ctx, dir, "rev-parse", "--show-toplevel")
}

func RemoteURL(ctx context.Context, dir string) string {
	url, _ := Run(ctx, dir, "config", "--get", "remote.origin.url")
	return url
}

func DefaultBranch(ctx context.Context, dir string) (string, error) {
	var candidates []string
	if ref, err := Run(ctx, dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		candidates = append(candidates, strings.TrimPrefix(ref, "origin/"))
	}
	if ref, err := Run(ctx, dir, "symbolic-ref", "--short", "HEAD"); err == nil {
		candidates = append(candidates, ref)
	}

	for _, branch := range candidates {
		if _, err := Run(ctx, dir, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
			return branch, nil
		}
	}

	return "", fmt.Errorf("no local default branch with commits found in %s", dir)
}

func Clone(ctx context.Context, src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, args := range [][]string{{"init", "--bare", "--quiet"}, {"remote", "add", "origin", src}} {
		if _, err := Run(ctx, dst, args...); err != nil {
			return err
		}
	}

	return Fetch(ctx, dst)
}

func Fetch(ctx context.Context, repo string) error {
	_, err := Run(ctx, repo, "fetch", "--prune", "--quiet", "origin")
	return err
}
