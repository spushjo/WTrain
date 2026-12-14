import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { afterAll, describe, expect, it } from "vitest";

const configFile = fileURLToPath(
  new URL("../../../vite.config.ts", import.meta.url),
);
const dir = mkdtempSync(join(tmpdir(), "wtrain-tailwind-"));

// Builds one component with the app's real Vite config and returns the error message, or "" on success.
async function buildComponent(name: string, style: string): Promise<string> {
  const file = join(dir, `${name}.vue`);
  writeFileSync(
    file,
    `<template><div class="probe">x</div></template>\n<style scoped>\n${style}\n</style>\n`,
  );
  const { build } = await import("vite");
  try {
    await build({
      configFile,
      logLevel: "silent",
      build: {
        write: false,
        emptyOutDir: false,
        rollupOptions: { input: file, external: ["vue"] },
      },
    });
    return "";
  } catch (err) {
    return err instanceof Error ? err.message : String(err);
  }
}

const reference = '@reference "@/shared/ui/tailwind.css";';

describe("tailwind token reset", () => {
  afterAll(() => rmSync(dir, { recursive: true, force: true }));

  it(
    "builds a component that applies only token utilities",
    { timeout: 30_000 },
    async () => {
      expect(
        await buildComponent(
          "Tokens",
          `${reference}\n.probe { @apply bg-surface p-4 text-ink; }`,
        ),
      ).toBe("");
    },
  );

  it(
    "fails the build on a utility outside the tokens",
    { timeout: 30_000 },
    async () => {
      expect(
        await buildComponent(
          "OffToken",
          `${reference}\n.probe { @apply bg-red-500; }`,
        ),
      ).toContain("Cannot apply unknown utility class");
    },
  );

  it(
    "fails the build when the style block lacks the @reference line",
    { timeout: 30_000 },
    async () => {
      expect(
        await buildComponent("NoReference", ".probe { @apply bg-surface; }"),
      ).toContain("Cannot apply unknown utility class");
    },
  );
});
