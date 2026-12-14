import { readdirSync, readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const srcDir = new URL("../../", import.meta.url);
const catalogueFile = new URL(
  "../../../../internal/i18n/translation/en-US.json",
  import.meta.url,
);

// api.* keys are reached through the error envelope's codes, never written in source.
const envelopePrefix = "api.";
const keyUse =
  /(?:\$t|\bte?)\(\s*(["'`])([\w.-]+)\1|\bkeypath=(["'])([\w.-]+)\3/g;

function catalogueKeys(messages: object, prefix = ""): string[] {
  return Object.entries(messages).flatMap(([name, value]) => {
    if (typeof value === "string") return [prefix + name];
    if (typeof value === "object" && value !== null && !Array.isArray(value))
      return catalogueKeys(value, `${prefix}${name}.`);
    throw new Error(`en-US.json: ${prefix + name} is neither text nor a group`);
  });
}

function keysUsedIn(source: string): string[] {
  return [...source.matchAll(keyUse)].map((match) => match[2] ?? match[4]!);
}

function sourceFiles(): string[] {
  return readdirSync(srcDir, { recursive: true, encoding: "utf8" })
    .map((path) => path.replaceAll("\\", "/"))
    .filter((path) => /\.(vue|ts)$/.test(path) && !path.endsWith(".test.ts"));
}

describe("translation keys", () => {
  it.each([
    ['<h1>{{ t("login.title") }}</h1>', ["login.title"]],
    [`:label="$t('login.username')"`, ["login.username"]],
    ['<i18n-t keypath="today.since_last" tag="p">', ["today.since_last"]],
    ["if (te(`setup.finish`)) return", ["setup.finish"]],
    ["t(`api.error.${code}`); sort(list); format('x')", []],
  ])("finds the keys used in %s", (source, keys) => {
    expect(keysUsedIn(source), "the key scanner misread a t() call").toEqual(
      keys,
    );
  });

  it("every used key exists and every key is used", () => {
    const defined = new Set(
      catalogueKeys(JSON.parse(readFileSync(catalogueFile, "utf8"))),
    );
    const used = new Set(
      sourceFiles().flatMap((path) =>
        keysUsedIn(readFileSync(new URL(path, srcDir), "utf8")),
      ),
    );
    const missing = [...used].filter((key) => !defined.has(key)).sort();
    const dead = [...defined]
      .filter((key) => !used.has(key) && !key.startsWith(envelopePrefix))
      .sort();
    expect(missing, "keys used in src/ but missing from en-US.json").toEqual(
      [],
    );
    expect(dead, "keys in en-US.json that no .vue or .ts file uses").toEqual(
      [],
    );
  });
});
