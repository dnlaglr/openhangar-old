package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

//go:embed migrations/*.sql
var migrations embed.FS

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
)

type WorkspaceStatus string

const (
	WorkspaceActive   WorkspaceStatus = "active"
	WorkspaceArchived WorkspaceStatus = "archived"
)

type Project struct {
	ID            string
	Name          string
	SourcePath    string
	RemoteURL     string
	DefaultBranch string
	CreatedAt     time.Time
}

type Workspace struct {
	ID        string
	ProjectID string
	Name      string
	Slug      string
	Branch    string
	Path      string
	Status    WorkspaceStatus
	CreatedAt time.Time
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()

		return nil, fmt.Errorf("migrate %s: %w", path, err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func migrate(db *sql.DB) error {
	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}

	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(files) {
		return fmt.Errorf("database version %d is newer than this engine (%d)", version, len(files))
	}

	for i, f := range files[version:] {
		script, err := migrations.ReadFile("migrations/" + f.Name())
		if err != nil {
			return err
		}
		if err := inTx(db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(string(script)); err != nil {
				return fmt.Errorf("%s: %w", f.Name(), err)
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version+i+1))
			return err
		}); err != nil {
			return err
		}
	}

	return nil
}

func inTx(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (s *Store) InsertProject(ctx context.Context, p Project) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO projects (id, name, source_path, remote_url, default_branch, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		p.ID, p.Name, p.SourcePath, p.RemoteURL, p.DefaultBranch, p.CreatedAt.UnixMilli())

	return conflict(err)
}

func (s *Store) GetProject(ctx context.Context, id string) (Project, error) {
	p, err := scanProject(s.db.QueryRowContext(ctx, "SELECT "+projectColumns+" FROM projects WHERE id = ?", id))
	return p, notFound(err, "project", id)
}

func (s *Store) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+projectColumns+" FROM projects ORDER BY name, id")
	if err != nil {
		return nil, err
	}

	return collect(rows, scanProject)
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM projects WHERE id = ?", id)
	return err
}

func (s *Store) InsertWorkspace(ctx context.Context, w Workspace) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO workspaces (id, project_id, name, slug, branch, path, status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		w.ID, w.ProjectID, w.Name, w.Slug, w.Branch, w.Path, w.Status, w.CreatedAt.UnixMilli())

	return conflict(err)
}

func (s *Store) GetWorkspace(ctx context.Context, id string) (Workspace, error) {
	w, err := scanWorkspace(s.db.QueryRowContext(ctx, "SELECT "+workspaceColumns+" FROM workspaces WHERE id = ?", id))
	return w, notFound(err, "workspace", id)
}

func (s *Store) ListWorkspaces(ctx context.Context, projectID string, status WorkspaceStatus) ([]Workspace, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+workspaceColumns+" FROM workspaces WHERE project_id = ? AND status = ? ORDER BY created_at, id",
		projectID, status)
	if err != nil {
		return nil, err
	}

	return collect(rows, scanWorkspace)
}

func (s *Store) WorkspaceSlugs(ctx context.Context, projectID string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT slug FROM workspaces WHERE project_id = ?", projectID)
	if err != nil {
		return nil, err
	}
	slugs, err := collect(rows, func(r scanner) (string, error) {
		var slug string
		return slug, r.Scan(&slug)
	})
	if err != nil {
		return nil, err
	}

	taken := make(map[string]bool, len(slugs))
	for _, slug := range slugs {
		taken[slug] = true
	}

	return taken, nil
}

func (s *Store) SetWorkspaceStatus(ctx context.Context, id string, status WorkspaceStatus) error {
	_, err := s.db.ExecContext(ctx, "UPDATE workspaces SET status = ? WHERE id = ?", status, id)
	return err
}

func (s *Store) DeleteWorkspace(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM workspaces WHERE id = ?", id)
	return err
}

const (
	projectColumns   = "id, name, source_path, remote_url, default_branch, created_at"
	workspaceColumns = "id, project_id, name, slug, branch, path, status, created_at"
)

type scanner interface {
	Scan(dest ...any) error
}

func scanProject(r scanner) (Project, error) {
	var p Project
	var created int64
	err := r.Scan(&p.ID, &p.Name, &p.SourcePath, &p.RemoteURL, &p.DefaultBranch, &created)
	p.CreatedAt = time.UnixMilli(created)

	return p, err
}

func scanWorkspace(r scanner) (Workspace, error) {
	var w Workspace
	var created int64
	err := r.Scan(&w.ID, &w.ProjectID, &w.Name, &w.Slug, &w.Branch, &w.Path, &w.Status, &created)
	w.CreatedAt = time.UnixMilli(created)

	return w, err
}

func collect[T any](rows *sql.Rows, scan func(scanner) (T, error)) ([]T, error) {
	defer rows.Close()

	var items []T
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func notFound(err error, kind, id string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s %s: %w", kind, id, ErrNotFound)
	}

	return err
}

func conflict(err error) error {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return ErrConflict
	}

	return err
}
