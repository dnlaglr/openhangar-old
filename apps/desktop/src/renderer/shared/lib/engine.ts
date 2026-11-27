import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { SystemService } from "@openhangar/protocol/client";

const transport = createConnectTransport({ baseUrl: "hangar://engine" });

export const systemClient = createClient(SystemService, transport);
