import { useMutation, useQuery } from "@connectrpc/connect-query";
import { type Project, ProjectService, WorkspaceService } from "@openhangar/protocol/client";
import { type FormEvent, useState } from "react";
import { errorMessage } from "../../../shared/lib/engine";

const iconButton = "rounded px-1.5 text-neutral-500 hover:bg-neutral-800 hover:text-neutral-200 disabled:opacity-50";

export function ProjectItem({ project }: { project: Project }) {
  const [name, setName] = useState("");
  const workspaces = useQuery(WorkspaceService.method.listWorkspaces, { projectId: project.id });
  const createWorkspace = useMutation(WorkspaceService.method.createWorkspace, { onSuccess: () => setName("") });
  const archiveWorkspace = useMutation(WorkspaceService.method.archiveWorkspace);
  const removeProject = useMutation(ProjectService.method.removeProject);
  const error = workspaces.error ?? createWorkspace.error ?? archiveWorkspace.error ?? removeProject.error;

  function create(event: FormEvent) {
    event.preventDefault();
    createWorkspace.mutate({ projectId: project.id, name });
  }

  function remove() {
    if (
      window.confirm(
        `Remove ${project.name}? Hangar deletes its clone and archived branches. ${project.sourcePath} is not touched.`,
      )
    ) {
      removeProject.mutate({ id: project.id });
    }
  }

  return (
    <li className="flex flex-col gap-1">
      <div className="group flex items-center justify-between">
        <span className="truncate font-medium" title={project.sourcePath}>
          {project.name}
        </span>
        <button
          type="button"
          onClick={remove}
          disabled={removeProject.isPending}
          aria-label={`Remove ${project.name}`}
          className={`${iconButton} opacity-0 group-hover:opacity-100 focus:opacity-100`}
        >
          ×
        </button>
      </div>
      <ul className="flex flex-col">
        {workspaces.data?.workspaces.map((workspace) => (
          <li key={workspace.id} className="group flex items-center justify-between rounded py-0.5 pl-3">
            <span className="truncate" title={workspace.path}>
              {workspace.name} <span className="text-xs text-neutral-500">{workspace.branch}</span>
            </span>
            <button
              type="button"
              onClick={() => archiveWorkspace.mutate({ id: workspace.id })}
              disabled={archiveWorkspace.isPending}
              className={`${iconButton} text-xs opacity-0 group-hover:opacity-100 focus:opacity-100`}
            >
              Archive
            </button>
          </li>
        ))}
      </ul>
      <form onSubmit={create} className="pl-3">
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          disabled={createWorkspace.isPending}
          placeholder={createWorkspace.isPending ? "Creating…" : "New workspace"}
          aria-label={`New workspace in ${project.name}`}
          className="w-full rounded border border-transparent bg-transparent px-1 py-0.5 text-xs placeholder:text-neutral-600 focus:border-neutral-700 focus:outline-none"
        />
      </form>
      {error && (
        <p role="alert" className="pl-3 text-xs text-red-400">
          {errorMessage(error)}
        </p>
      )}
    </li>
  );
}
