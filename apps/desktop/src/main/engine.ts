import { type ChildProcess, spawn } from "node:child_process";
import { connect } from "node:net";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { setTimeout } from "node:timers/promises";

export type EngineConnection = {
  url: string;
  token: string;
  version: string;
};

type Handshake = {
  port: number;
  token: string;
  version: string;
};

const startTimeoutMS = 30_000;

export function startEngine(binDir: string): { process: ChildProcess; connection: Promise<EngineConnection> } {
  const child = spawnEngine(binDir);
  const signal = AbortSignal.timeout(startTimeoutMS);
  const connection = readHandshake(child, signal).then(async ({ port, token, version }) => {
    await waitForPort(port, signal);
    return { url: `http://127.0.0.1:${port}`, token, version };
  });
  connection.catch(() => child.kill());

  return { process: child, connection };
}

function spawnEngine(binDir: string): ChildProcess {
  const stdio: ["pipe", "pipe", "inherit"] = ["pipe", "pipe", "inherit"];
  if (process.platform !== "win32") {
    return spawn(join(binDir, "engine"), [], { stdio });
  }

  const distro = process.env.HANGAR_WSL_DISTRO;
  const distroArgs = distro ? ["-d", distro] : [];

  return spawn("wsl.exe", [...distroArgs, "--cd", binDir, "--exec", "./engine"], { stdio });
}

function readHandshake(child: ChildProcess, signal: AbortSignal): Promise<Handshake> {
  return new Promise((resolve, reject) => {
    signal.addEventListener("abort", () => reject(new Error("engine handshake timed out")));
    child.once("error", reject);
    child.once("exit", (code) => reject(new Error(`engine timed out with code ${code}`)));

    createInterface({ input: child.stdout as NodeJS.ReadableStream }).once("line", (line) => {
      try {
        resolve(parseHandshake(line));
      } catch (err) {
        reject(err);
      }
    });
  });
}

function parseHandshake(rawLine: string): Handshake {
  const line = rawLine.replaceAll("\0", "");
  const invalid = new Error(`invalid engine handshake: ${line.replace(/hng_\S+/, "hng_***")}`);

  let handshake: Partial<Handshake>;
  try {
    handshake = JSON.parse(line);
  } catch {
    throw invalid;
  }

  const { port, token, version } = handshake;
  if (
    !Number.isInteger(port) ||
    typeof token !== "string" ||
    !token.startsWith("hng_") ||
    typeof version !== "string"
  ) {
    throw invalid;
  }

  return { port: port as number, token, version };
}

async function waitForPort(port: number, signal: AbortSignal): Promise<void> {
  while (!(await canConnect(port))) {
    if (signal.aborted) {
      throw new Error(`engine port ${port} did not become reachable`);
    }

    await setTimeout(50);
  }
}

function canConnect(port: number): Promise<boolean> {
  return new Promise((resolve) => {
    const socket = connect(port, "127.0.0.1");
    socket.once("connect", () => {
      socket.destroy();
      resolve(true);
    });
    socket.once("error", () => resolve(false));
  });
}
