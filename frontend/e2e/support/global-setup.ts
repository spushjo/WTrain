import { type ChildProcess, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline";

const basePath = "/k3d9x2qv/";
const binary = resolve(
  import.meta.dirname,
  "../../../bin",
  process.platform === "win32" ? "wtrain.exe" : "wtrain",
);

// Starts bin/wtrain on a temp data dir and a free port; the config's baseURL reads WTRAIN_E2E_URL.
export default async function globalSetup(): Promise<() => Promise<void>> {
  const dataDir = await mkdtemp(join(tmpdir(), "wtrain-e2e-"));
  const server = spawn(binary, ["run"], {
    env: {
      ...process.env,
      WTRAIN_DATA_DIR: dataDir,
      WTRAIN_LISTEN: "127.0.0.1:0",
      WTRAIN_BASE_PATH: basePath,
      WTRAIN_LOG_FORMAT: "json",
    },
    stdio: ["ignore", "pipe", "inherit"],
  });
  const listen = await boundAddress(server);
  process.env.WTRAIN_E2E_URL = `http://${listen}${basePath}`;
  return async () => {
    server.kill();
    await once(server, "exit");
    await rm(dataDir, { recursive: true, force: true });
  };
}

// The server logs its bound address because WTRAIN_LISTEN=127.0.0.1:0 picks a free port.
function boundAddress(server: ChildProcess): Promise<string> {
  return new Promise((resolveAddress, reject) => {
    const timer = setTimeout(
      () => reject(new Error(`${binary} did not start within 10 s`)),
      10_000,
    );
    server.once("error", (err) =>
      reject(
        new Error(`cannot start ${binary} (run make build): ${err.message}`),
      ),
    );
    server.once("exit", (code) =>
      reject(new Error(`${binary} exited with code ${code} before it started`)),
    );
    createInterface({ input: server.stdout! }).on("line", (line) => {
      const entry = parseLogLine(line);
      if (entry?.msg === "wtrain started" && typeof entry.listen === "string") {
        clearTimeout(timer);
        resolveAddress(entry.listen);
      }
    });
  });
}

function parseLogLine(line: string): Record<string, unknown> | undefined {
  try {
    return JSON.parse(line) as Record<string, unknown>;
  } catch {
    return undefined;
  }
}
