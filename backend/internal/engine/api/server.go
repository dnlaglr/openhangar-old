package api

import (
	"errors"
	"path/filepath"

	"connectrpc.com/connect"

	"github.com/dnlaglr/openhangar/backend/internal/engine/runtime/worktree"
	"github.com/dnlaglr/openhangar/backend/internal/engine/store"
)

type Server struct {
	store   *store.Store
	dataDir string
}

func New(s *store.Store, dataDir string) *Server {
	return &Server{store: s, dataDir: dataDir}
}

func (s *Server) projectDir(projectID string) string {
	return filepath.Join(s.dataDir, "projects", projectID)
}

func (s *Server) repoDir(projectID string) string {
	return filepath.Join(s.projectDir(projectID), "repo.git")
}

func (s *Server) workspaceDir(projectID, slug string) string {
	return filepath.Join(s.projectDir(projectID), "workspaces", slug)
}

func toConnect(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, store.ErrConflict):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, worktree.ErrDirty):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}

	return err
}
