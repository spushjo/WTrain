import { type ChildProcess, execFile, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline";
import { promisify } from "node:util";
import { test } from "@playwright/test";

const basePath = "/k3d9x2qv/";
const binary = resolve(
  import.meta.dirname,
  "../../../bin",
  process.platform === "win32" ? "wtrain.exe" : "wtrain",
);

export interface Owner {
  username: string;
  password: string;
}

export interface Wtrain {
  url: string;
  owner: Owner;
}

// Gives the calling spec file its own binary, data directory and owner (07, "Critical end-to-end journeys").
// It starts with the file's first test, as Playwright resolves baseURL before beforeAll hooks.
export function serveFreshBinary(): () => Wtrain {
  let started: ReturnType<typeof start> | undefined;
  let wtrain: Wtrain | undefined;
  test.use({
    baseURL: async ({}, use) => {
      started ??= start();
      wtrain = (await started).wtrain;
      await use(wtrain.url);
    },
  });
  test.afterAll(async () => (await started)?.stop());
  return () => {
    if (!wtrain) throw new Error("the spec's wtrain has not started");
    return wtrain;
  };
}

async function start(): Promise<{ wtrain: Wtrain; stop: () => Promise<void> }> {
  const dataDir = await mkdtemp(join(tmpdir(), "wtrain-e2e-"));
  const env = {
    ...process.env,
    WTRAIN_DATA_DIR: dataDir,
    WTRAIN_LISTEN: "127.0.0.1:0",
    WTRAIN_BASE_PATH: basePath,
    WTRAIN_LOG_FORMAT: "json",
  };
  const owner = await adminInit(env);
  const server = spawn(binary, ["run"], {
    env,
    stdio: ["ignore", "pipe", "inherit"],
  });
  const listen = await boundAddress(server);
  return {
    wtrain: { url: `http://${listen}${basePath}`, owner },
    stop: async () => {
      server.kill();
      await once(server, "exit");
      await rm(dataDir, { recursive: true, force: true });
    },
  };
}

// The owner's credentials, read from the framed block `wtrain admin init` prints.
async function adminInit(env: NodeJS.ProcessEnv): Promise<Owner> {
  const { stdout } = await promisify(execFile)(binary, ["admin", "init"], {
    env,
  }).catch((err: Error) => {
    throw new Error(
      `${binary} admin init failed (run make build): ${err.message}`,
    );
  });
  const username = /^\| {2}Username: (\S+)/m.exec(stdout)?.[1];
  const password = /^\| {2}Password: (\S+)/m.exec(stdout)?.[1];
  if (!username || !password)
    throw new Error(`admin init printed no credentials:\n${stdout}`);
  return { username, password };
}

// The server logs its bound address because WTRAIN_LISTEN=127.0.0.1:0 picks a free port.
function boundAddress(server: ChildProcess): Promise<string> {
  return new Promise((resolveAddress, reject) => {
    const timer = setTimeout(
      () => reject(new Error(`${binary} did not start within 10 s`)),
      10_000,
    );
    server.once("error", (err) =>
      reject(new Error(`cannot start ${binary}: ${err.message}`)),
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
