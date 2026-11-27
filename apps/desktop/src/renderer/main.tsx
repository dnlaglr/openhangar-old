import { TransportProvider } from "@connectrpc/connect-query";
import { MutationCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { EngineStatus } from "./features/engineStatus/components/EngineStatus";
import { Sidebar } from "./features/projects/components/Sidebar";
import { transport } from "./shared/lib/engine";

const queryClient: QueryClient = new QueryClient({
  mutationCache: new MutationCache({ onSuccess: () => queryClient.invalidateQueries() }),
});

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <TransportProvider transport={transport}>
      <QueryClientProvider client={queryClient}>
        <div className="flex h-screen bg-neutral-950 text-sm text-neutral-200">
          <aside className="flex w-72 flex-col border-r border-neutral-800 bg-neutral-900">
            <Sidebar />
            <footer className="border-t border-neutral-800 p-3 text-xs text-neutral-500">
              <EngineStatus />
            </footer>
          </aside>
          <main className="flex flex-1 items-center justify-center text-neutral-500">
            Add a project, then create a workspace.
          </main>
        </div>
      </QueryClientProvider>
    </TransportProvider>
  </StrictMode>,
);
