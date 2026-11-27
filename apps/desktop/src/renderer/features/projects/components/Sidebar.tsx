import { useMutation, useQuery } from "@connectrpc/connect-query";
import { ProjectService } from "@openhangar/protocol/client";
import { errorMessage } from "../../../shared/lib/engine";
import { ProjectItem } from "./ProjectItem";

export function Sidebar() {
  const projects = useQuery(ProjectService.method.listProjects, {});
  const addProject = useMutation(ProjectService.method.addProject);

  async function pickAndAdd() {
    const path = await window.hangar.pickFolder();
    if (path) {
      addProject.mutate({ path });
    }
  }

  return (
    <nav className="flex flex-1 flex-col gap-3 overflow-y-auto p-3">
      <header className="flex items-center justify-between">
        <h1 className="text-xs font-semibold uppercase tracking-wide text-neutral-400">Projects</h1>
        <button
          type="button"
          onClick={pickAndAdd}
          disabled={addProject.isPending}
          className="rounded px-2 py-1 text-xs text-neutral-300 hover:bg-neutral-800 disabled:opacity-50"
        >
          {addProject.isPending ? "Adding…" : "Add project"}
        </button>
      </header>
      {addProject.error && (
        <p role="alert" className="text-xs text-red-400">
          {errorMessage(addProject.error)}
        </p>
      )}
      {projects.error && (
        <p role="alert" className="text-xs text-red-400">
          {errorMessage(projects.error)}
        </p>
      )}
      {projects.data?.projects.length === 0 && <p className="text-xs text-neutral-500">No projects yet.</p>}
      <ul className="flex flex-col gap-3">
        {projects.data?.projects.map((project) => (
          <ProjectItem key={project.id} project={project} />
        ))}
      </ul>
    </nav>
  );
}
