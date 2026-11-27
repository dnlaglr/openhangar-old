package worktree

import (
	"context"
	"errors"
	"io/fs"
	"os"

	"github.com/dnlaglr/openhangar/backend/internal/engine/git"
)

var ErrDirty = errors.New("worktree has uncommitted changes")

func Create(ctx context.Context, repo, path, branch, base string) error {
	_, err := git.Run(ctx, repo, "worktree", "add", "--quiet", "--no-track", "-b", branch, path, base)
	return err
}

func Remove(ctx context.Context, repo, path string) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		_, err := git.Run(ctx, repo, "worktree", "prune")
		return err
	}

	status, err := git.Run(ctx, path, "status", "--porcelain")
	if err != nil {
		return err
	}
	if status != "" {
		return ErrDirty
	}

	_, err = git.Run(ctx, repo, "worktree", "remove", path)
	return err
}
