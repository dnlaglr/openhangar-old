import { ConnectError } from "@connectrpc/connect";
import { useEffect, useState } from "react";
import { systemClient } from "../../../shared/lib/engine";

type Status = { state: "connecting" } | { state: "connected"; version: string } | { state: "error"; message: string };

export function EngineStatus() {
  const [status, setStatus] = useState<Status>({ state: "connecting" });

  useEffect(() => {
    systemClient.health({}).then(
      ({ version }) => setStatus({ state: "connected", version }),
      (err) => setStatus({ state: "error", message: ConnectError.from(err).message }),
    );
  }, []);

  switch (status.state) {
    case "connecting":
      return <p>Connecting to engine…</p>;
    case "connected":
      return <p>Engine connected · {status.version}</p>;
    case "error":
      return <p role="alert">Engine unavailable: {status.message}</p>;
  }
}
