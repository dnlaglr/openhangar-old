import { join } from "node:path";
import { app, BrowserWindow, net, protocol } from "electron";
import { type EngineConnection, startEngine } from "./engine";

protocol.registerSchemesAsPrivileged([
  {
    scheme: "hangar",
    privileges: { standard: true, secure: true, supportFetchAPI: true, corsEnabled: true, stream: true },
  },
]);

const engine = startEngine(join(app.getAppPath(), "../../backend/bin"));

async function forwardToEngine(req: Request): Promise<Response> {
  let connection: EngineConnection;
  try {
    connection = await engine.connection;
  } catch (err) {
    return Response.json({ code: "unavailable", message: (err as Error).message }, { status: 503 });
  }

  const { pathname, search } = new URL(req.url);
  const headers = new Headers(req.headers);
  headers.set("Authorization", `Bearer ${connection.token}`);

  return net.fetch(connection.url + pathname + search, {
    method: req.method,
    headers,
    body: req.body,
    duplex: "half",
  } as RequestInit);
}

function createWindow() {
  const window = new BrowserWindow({ width: 900, height: 600, webPreferences: { sandbox: true } });
  if (process.env.ELECTRON_RENDERER_URL) {
    window.loadURL(process.env.ELECTRON_RENDERER_URL);
  } else {
    window.loadFile(join(import.meta.dirname, "../renderer/index.html"));
  }
}

app.whenReady().then(() => {
  protocol.handle("hangar", forwardToEngine);
  createWindow();
});

app.on("window-all-closed", () => app.quit());
app.on("will-quit", () => engine.process.kill());
