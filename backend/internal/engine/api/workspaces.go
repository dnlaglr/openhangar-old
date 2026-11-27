package api

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"uuid"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	hangarv1 "github.com/dnlaglr/openhangar/backend/gen/hangar/v1"
	"github.com/dnlaglr/openhangar/backend/internal/engine/git"
	"github.com/dnlaglr/openhangar/backend/internal/engine/runtime/worktree"
	"github.com/dnlaglr/openhangar/backend/internal/engine/store"
)

const maxSlugLen = 40

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func (s *Server) CreateWorkspace(ctx context.Context, req *connect.Request[hangarv1.CreateWorkspaceRequest]) (*connect.Response[hangarv1.CreateWorkspaceResponse], error) {
	name := strings.TrimSpace(req.Msg.Name)
	base := slugify(name)
	if base == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("workspace name needs at least one letter or digit"))
	}
	p, err := s.store.GetProject(ctx, req.Msg.ProjectId)
	if err != nil {
		return nil, toConnect(err)
	}
	taken, err := s.store.WorkspaceSlugs(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	slug := uniqueSlug(base, taken)
	w := store.Workspace{
		ID:        uuid.NewV7().String(),
		ProjectID: p.ID,
		Name:      name,
		Slug:      slug,
		Branch:    "hangar/" + slug,
		Path:      s.workspaceDir(p.ID, slug),
		Status:    store.WorkspaceActive,
		CreatedAt: time.Now(),
	}
	if err := s.store.InsertWorkspace(ctx, w); err != nil {
		return nil, toConnect(err)
	}

	repo := s.repoDir(p.ID)
	if err := git.Fetch(ctx, repo); err == nil {
		err = worktree.Create(ctx, repo, w.Path, w.Branch, "origin/"+p.DefaultBranch)
	}
	if err != nil {
		_ = s.store.DeleteWorkspace(context.WithoutCancel(ctx), w.ID)
		return nil, err
	}

	return connect.NewResponse(&hangarv1.CreateWorkspaceResponse{Workspace: workspaceToProto(w)}), nil
}

func (s *Server) ListWorkspaces(ctx context.Context, req *connect.Request[hangarv1.ListWorkspacesRequest]) (*connect.Response[hangarv1.ListWorkspacesResponse], error) {
	workspaces, err := s.store.ListWorkspaces(ctx, req.Msg.ProjectId, store.WorkspaceActive)
	if err != nil {
		return nil, err
	}

	res := &hangarv1.ListWorkspacesResponse{}
	for _, w := range workspaces {
		res.Workspaces = append(res.Workspaces, workspaceToProto(w))
	}

	return connect.NewResponse(res), nil
}

func (s *Server) ArchiveWorkspace(ctx context.Context, req *connect.Request[hangarv1.ArchiveWorkspaceRequest]) (*connect.Response[hangarv1.ArchiveWorkspaceResponse], error) {
	w, err := s.store.GetWorkspace(ctx, req.Msg.Id)
	if err != nil {
		return nil, toConnect(err)
	}
	if w.Status == store.WorkspaceArchived {
		return connect.NewResponse(&hangarv1.ArchiveWorkspaceResponse{}), nil
	}

	if err := worktree.Remove(ctx, s.repoDir(w.ProjectID), w.Path); err != nil {
		return nil, toConnect(err)
	}
	if err := s.store.SetWorkspaceStatus(ctx, w.ID, store.WorkspaceArchived); err != nil {
		return nil, err
	}

	return connect.NewResponse(&hangarv1.ArchiveWorkspaceResponse{}), nil
}

func slugify(name string) string {
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(slug) > maxSlugLen {
		slug = strings.TrimRight(slug[:maxSlugLen], "-")
	}

	return slug
}

func uniqueSlug(base string, taken map[string]bool) string {
	slug := base
	for i := 2; taken[slug]; i++ {
		slug = fmt.Sprintf("%s-%d", base, i)
	}

	return slug
}

func workspaceToProto(w store.Workspace) *hangarv1.Workspace {
	status := hangarv1.WorkspaceStatus_WORKSPACE_STATUS_ACTIVE
	if w.Status == store.WorkspaceArchived {
		status = hangarv1.WorkspaceStatus_WORKSPACE_STATUS_ARCHIVED
	}

	return &hangarv1.Workspace{
		Id:         w.ID,
		ProjectId:  w.ProjectID,
		Name:       w.Name,
		Slug:       w.Slug,
		Branch:     w.Branch,
		Path:       w.Path,
		Status:     status,
		CreateTime: timestamppb.New(w.CreatedAt),
	}
}
