package api

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"connectrpc.com/connect"

	hangarv1 "github.com/dnlaglr/openhangar/backend/gen/hangar/v1"
	"github.com/dnlaglr/openhangar/backend/internal/engine/git"
	"github.com/dnlaglr/openhangar/backend/internal/engine/store"
)

func TestWorkspaceLifecycle(t *testing.T) {
	ctx := t.Context()
	src := newRepo(t)
	dataDir := t.TempDir()
	db, err := store.Open(filepath.Join(dataDir, "hangar.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db, dataDir)

	added, err := s.AddProject(ctx, connect.NewRequest(&hangarv1.AddProjectRequest{Path: filepath.Join(src, "sub")}))
	if err != nil {
		t.Fatalf("add project: %v", err)
	}
	p := added.Msg.Project
	if p.SourcePath != src || p.DefaultBranch != "main" || p.Name != filepath.Base(src) {
		t.Fatalf("project = %+v", p)
	}
	if _, err := s.AddProject(ctx, connect.NewRequest(&hangarv1.AddProjectRequest{Path: src})); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("re-add project: got %v, want already exists", err)
	}

	commit(t, src, "after-add.txt")
	create := func(name string) *hangarv1.Workspace {
		res, err := s.CreateWorkspace(ctx, connect.NewRequest(&hangarv1.CreateWorkspaceRequest{ProjectId: p.Id, Name: name}))
		if err != nil {
			t.Fatalf("create workspace %q: %v", name, err)
		}
		return res.Msg.Workspace
	}
	w := create("Fix Login")
	if w.Branch != "hangar/fix-login" {
		t.Fatalf("branch = %q", w.Branch)
	}
	if _, err := os.Stat(filepath.Join(w.Path, "after-add.txt")); err != nil {
		t.Fatalf("workspace not cut from the latest default branch: %v", err)
	}
	if w2 := create("fix login!"); w2.Slug != "fix-login-2" {
		t.Fatalf("colliding slug = %q", w2.Slug)
	}

	if err := os.WriteFile(filepath.Join(w.Path, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	archive := func() error {
		_, err := s.ArchiveWorkspace(ctx, connect.NewRequest(&hangarv1.ArchiveWorkspaceRequest{Id: w.Id}))
		return err
	}
	if err := archive(); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("archive dirty workspace: got %v, want failed precondition", err)
	}
	os.Remove(filepath.Join(w.Path, "dirty.txt"))
	if err := archive(); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if _, err := os.Stat(w.Path); !os.IsNotExist(err) {
		t.Fatalf("worktree still on disk: %v", err)
	}
	if _, err := git.Run(ctx, s.repoDir(p.Id), "rev-parse", "--verify", "refs/heads/"+w.Branch); err != nil {
		t.Fatalf("branch deleted on archive: %v", err)
	}

	list, err := s.ListWorkspaces(ctx, connect.NewRequest(&hangarv1.ListWorkspacesRequest{ProjectId: p.Id}))
	if err != nil || len(list.Msg.Workspaces) != 1 {
		t.Fatalf("active workspaces after archive: %v, %v", list, err)
	}
	if _, err := s.RemoveProject(ctx, connect.NewRequest(&hangarv1.RemoveProjectRequest{Id: p.Id})); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("remove project with active workspace: got %v, want failed precondition", err)
	}
}

func TestSlugs(t *testing.T) {
	for name, want := range map[string]string{
		"Fix Login":                "fix-login",
		"  --feat/Ünïcode!! ":      "feat-n-code",
		"日本":                       "",
		strings.Repeat("abc-", 20): strings.Repeat("abc-", 9) + "abc",
	} {
		if got := slugify(name); got != want {
			t.Errorf("slugify(%q) = %q, want %q", name, got, want)
		}
	}

	if got := uniqueSlug("fix", map[string]bool{"fix": true, "fix-2": true}); got != "fix-3" {
		t.Errorf("uniqueSlug = %q, want fix-3", got)
	}
}

func TestHostPath(t *testing.T) {
	if got, _ := hostPath(t.Context(), "/home/me/repo"); got != "/home/me/repo" {
		t.Errorf("linux path changed to %q", got)
	}
	if _, err := exec.LookPath("wslpath"); err != nil {
		t.Skip("wslpath not available")
	}
	if got, err := hostPath(t.Context(), `C:\Users\me\repo`); err != nil || got != "/mnt/c/Users/me/repo" {
		t.Errorf("windows path = %q, %v", got, err)
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	for _, kv := range [][2]string{{"GIT_AUTHOR_NAME", "t"}, {"GIT_AUTHOR_EMAIL", "t@t"}, {"GIT_COMMITTER_NAME", "t"}, {"GIT_COMMITTER_EMAIL", "t@t"}} {
		t.Setenv(kv[0], kv[1])
	}

	dir := t.TempDir()
	if _, err := git.Run(t.Context(), dir, "init", "--quiet", "-b", "main"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	commit(t, dir, "sub/readme.txt")

	return dir
}

func commit(t *testing.T, repo, file string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, file), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "--quiet", "-m", file}} {
		if _, err := git.Run(t.Context(), repo, args...); err != nil {
			t.Fatal(err)
		}
	}
}
