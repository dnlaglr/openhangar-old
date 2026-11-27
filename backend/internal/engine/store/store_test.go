package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrationsAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hangar.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open fresh: %v", err)
	}

	ctx := t.Context()
	p := Project{ID: "p1", Name: "repo", SourcePath: "/src/repo", DefaultBranch: "main", CreatedAt: time.UnixMilli(1)}
	if err := s.InsertProject(ctx, p); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	if err := s.InsertProject(ctx, Project{ID: "p2", SourcePath: p.SourcePath}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate source path: got %v, want ErrConflict", err)
	}
	w := Workspace{ID: "w1", ProjectID: p.ID, Slug: "fix", Status: WorkspaceActive, CreatedAt: time.UnixMilli(2)}
	if err := s.InsertWorkspace(ctx, w); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	s.Close()

	s, err = Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s.Close()

	got, err := s.GetProject(ctx, p.ID)
	if err != nil || got != p {
		t.Fatalf("project after reopen: got %+v, %v; want %+v", got, err, p)
	}
	if err := s.DeleteProject(ctx, p.ID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	if _, err := s.GetWorkspace(ctx, w.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("workspace after project delete: got %v, want ErrNotFound", err)
	}
}
