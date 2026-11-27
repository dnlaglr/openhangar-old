import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const backend = fileURLToPath(new URL("../backend", import.meta.url));
const env = process.platform === "win32" ? { ...process.env, GOOS: "linux", GOARCH: "amd64" } : process.env;

execFileSync("go", ["build", "-o", "bin/engine", "./cmd/engine"], { cwd: backend, env, stdio: "inherit" });
