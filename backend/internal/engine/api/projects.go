package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"uuid"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	hangarv1 "github.com/dnlaglr/openhangar/backend/gen/hangar/v1"
	"github.com/dnlaglr/openhangar/backend/internal/engine/git"
	"github.com/dnlaglr/openhangar/backend/internal/engine/store"
)

var windowsPath = regexp.MustCompile(`^([A-Za-z]:[\\/]|\\\\)`)

func (s *Server) AddProject(ctx context.Context, req *connect.Request[hangarv1.AddProjectRequest]) (*connect.Response[hangarv1.AddProjectResponse], error) {
	path, err := hostPath(ctx, req.Msg.Path)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	root, err := git.Toplevel(ctx, path)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%s is not a git repository", path))
	}
	branch, err := git.DefaultBranch(ctx, root)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	p := store.Project{
		ID:            uuid.NewV7().String(),
		Name:          filepath.Base(root),
		SourcePath:    root,
		RemoteURL:     git.RemoteURL(ctx, root),
		DefaultBranch: branch,
		CreatedAt:     time.Now(),
	}
	if err := s.store.InsertProject(ctx, p); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, connect.NewError(connect.CodeAlreadyExists, fmt.Errorf("%s is already a project", root))
		}
		return nil, err
	}
	if err := git.Clone(ctx, root, s.repoDir(p.ID)); err != nil {
		_ = os.RemoveAll(s.projectDir(p.ID))
		_ = s.store.DeleteProject(context.WithoutCancel(ctx), p.ID)
		return nil, err
	}

	return connect.NewResponse(&hangarv1.AddProjectResponse{Project: projectToProto(p)}), nil
}

func (s *Server) ListProjects(ctx context.Context, _ *connect.Request[hangarv1.ListProjectsRequest]) (*connect.Response[hangarv1.ListProjectsResponse], error) {
	projects, err := s.store.ListProjects(ctx)
	if err != nil {
		return nil, err
	}

	res := &hangarv1.ListProjectsResponse{}
	for _, p := range projects {
		res.Projects = append(res.Projects, projectToProto(p))
	}

	return connect.NewResponse(res), nil
}

func (s *Server) RemoveProject(ctx context.Context, req *connect.Request[hangarv1.RemoveProjectRequest]) (*connect.Response[hangarv1.RemoveProjectResponse], error) {
	if _, err := s.store.GetProject(ctx, req.Msg.Id); err != nil {
		return nil, toConnect(err)
	}
	active, err := s.store.ListWorkspaces(ctx, req.Msg.Id, store.WorkspaceActive)
	if err != nil {
		return nil, err
	}
	if len(active) > 0 {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("archive the project's workspaces first"))
	}

	if err := os.RemoveAll(s.projectDir(req.Msg.Id)); err != nil {
		return nil, err
	}
	if err := s.store.DeleteProject(ctx, req.Msg.Id); err != nil {
		return nil, err
	}

	return connect.NewResponse(&hangarv1.RemoveProjectResponse{}), nil
}

func hostPath(ctx context.Context, path string) (string, error) {
	if !windowsPath.MatchString(path) {
		return path, nil
	}

	out, err := exec.CommandContext(ctx, "wslpath", "-u", path).Output()
	if err != nil {
		return "", fmt.Errorf("translate %s: %w", path, err)
	}

	return strings.TrimSpace(string(out)), nil
}

func projectToProto(p store.Project) *hangarv1.Project {
	return &hangarv1.Project{
		Id:            p.ID,
		Name:          p.Name,
		SourcePath:    p.SourcePath,
		RemoteUrl:     p.RemoteURL,
		DefaultBranch: p.DefaultBranch,
		CreateTime:    timestamppb.New(p.CreatedAt),
	}
}
