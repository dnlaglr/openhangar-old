import { ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { SystemService } from "@openhangar/protocol/client";

export const transport = createConnectTransport({ baseUrl: "hangar://engine" });

export const systemClient = createClient(SystemService, transport);

export function errorMessage(err: unknown): string {
  return ConnectError.from(err).rawMessage;
}
