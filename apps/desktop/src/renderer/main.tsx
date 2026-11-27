import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { EngineStatus } from "./features/engineStatus/components/EngineStatus";

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <EngineStatus />
  </StrictMode>,
);
