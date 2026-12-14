import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { afterEach, describe, expect, it } from "vitest";
import { checkStyles } from "./check-styles.mjs";

const reference = '@reference "@/shared/ui/tailwind.css";';
const script = fileURLToPath(new URL("./check-styles.mjs", import.meta.url));
let dirs: string[] = [];

// Writes the files into a fresh src/ directory and returns its path.
function srcWith(files: Record<string, string>): string {
  const src = mkdtempSync(join(tmpdir(), "wtrain-styles-"));
  dirs.push(src);
  for (const [path, content] of Object.entries(files)) {
    mkdirSync(dirname(join(src, path)), { recursive: true });
    writeFileSync(join(src, path), content);
  }
  return src;
}

function component(template: string, style: string, attrs = "scoped"): string {
  return `<template>\n${template}\n</template>\n\n<style ${attrs}>\n${style}\n</style>\n`;
}

const goodStyle = `${reference}\n\n.chip {\n  @apply flex gap-2;\n}\n\n.chip__label {\n  @apply text-sm;\n}\n\n.chip--on .chip__label {\n  @apply text-ink;\n}\n`;
const goodTemplate = `<div class="chip" :class="{ 'chip--on': mode === 'on' }"><span class="chip__label">x</span></div>`;
const file = "shared/ui/chip/AppChip.vue";

describe("check-styles", () => {
  afterEach(() => {
    for (const dir of dirs) rmSync(dir, { recursive: true, force: true });
    dirs = [];
  });

  it("accepts a component that follows ADR-0020 and the five global stylesheets", () => {
    const src = srcWith({
      [file]: component(goodTemplate, goodStyle),
      "shared/ui/tokens.css": ":root { --wt-ink: #000; }\n",
      "shared/ui/tailwind.css": '@import "tailwindcss" source(none);\n',
      "app/styles/index.css": '@import "./base.css";\n',
      "app/styles/fonts.css": "",
      "app/styles/base.css": "html { @apply text-ink; }\n",
      "shared/ui/chip/Plain.vue": "<template>\n<slot />\n</template>\n",
    });
    expect(checkStyles(src), "a conforming tree was rejected").toEqual([]);
  });

  it("rejects a template class its own style block does not define", () => {
    const template = `<div class="chip"><span class="chip__label">x</span><b class="chip__icon">!</b></div>`;
    const src = srcWith({ [file]: component(template, goodStyle) });
    expect(checkStyles(src)).toEqual([
      `${file}: class "chip__icon" is not defined in this file's style block`,
    ]);
  });

  it("rejects an unscoped style block and :deep", () => {
    const src = srcWith({
      "shared/ui/a/Unscoped.vue": component(goodTemplate, goodStyle, ""),
      "shared/ui/b/Deep.vue": component(
        goodTemplate,
        `${goodStyle}\n.chip :deep(.other) {\n  @apply flex;\n}\n`,
      ),
    });
    const errors = checkStyles(src);
    expect(errors).toContain(
      "shared/ui/a/Unscoped.vue: <style> must be scoped",
    );
    expect(errors).toContain(
      "shared/ui/b/Deep.vue: :deep() and :global() are not allowed",
    );
  });

  it.each([
    {
      rule: "a selector not rooted at its block",
      style: `${goodStyle}\n.other {\n  @apply flex;\n}\n`,
      error: 'selector ".other" does not start with the block class ".chip"',
    },
    {
      rule: "a block class used inside another block's selector",
      style: `${goodStyle}\n.chip .stepper__value {\n  @apply flex;\n}\n`,
      error:
        'selector ".chip .stepper__value" uses class "stepper__value" outside block "chip"',
    },
    {
      rule: "an arbitrary value in @apply",
      style: `${goodStyle}\n.chip__label {\n  @apply p-[13px];\n}\n`,
      error: "@apply uses an arbitrary value; add a token instead",
    },
    {
      rule: "!important in @apply",
      style: `${goodStyle}\n.chip__label {\n  @apply flex!;\n}\n`,
      error: "@apply uses !important",
    },
    {
      rule: "rounded-full in @apply",
      style: `${goodStyle}\n.chip__label {\n  @apply rounded-full;\n}\n`,
      error: "@apply uses rounded-full; the radius scale has no pill shape",
    },
    {
      rule: "a style block without the @reference line",
      style: ".chip {\n  @apply flex;\n}\n",
      error: `<style> must begin with ${reference}`,
    },
    {
      rule: ":global()",
      style: `${goodStyle}\n.chip :global(.x) {\n  @apply flex;\n}\n`,
      error: ":deep() and :global() are not allowed",
    },
  ])("rejects $rule", ({ style, error }) => {
    const src = srcWith({ [file]: component(goodTemplate, style) });
    expect(checkStyles(src)).toContain(`${file}: ${error}`);
  });

  it.each([
    {
      rule: "a lang attribute",
      attrs: 'scoped lang="scss"',
      error: "<style> must be plain CSS (no lang or module)",
    },
    {
      rule: "a CSS module",
      attrs: "scoped module",
      error: "<style> must be plain CSS (no lang or module)",
    },
  ])("rejects a style block with $rule", ({ attrs, error }) => {
    const src = srcWith({ [file]: component(goodTemplate, goodStyle, attrs) });
    expect(checkStyles(src)).toContain(`${file}: ${error}`);
  });

  it("rejects a second style block", () => {
    const twice = `${component(goodTemplate, goodStyle)}\n<style scoped>\n${goodStyle}\n</style>\n`;
    const src = srcWith({ [file]: twice });
    expect(checkStyles(src)).toContain(`${file}: one <style> block at most`);
  });

  it.each([
    { rule: "concatenation", binding: `'chip--' + size` },
    { rule: "a template string", binding: "`chip--${size}`" },
    { rule: "a computed name", binding: "classes" },
  ])("rejects :class built with $rule", ({ binding }) => {
    const template = `<div class="chip" :class="${binding}"><span class="chip__label">x</span></div>`;
    const src = srcWith({ [file]: component(template, goodStyle) });
    expect(checkStyles(src)).toContain(
      `${file}: :class must list literal class names (object syntax), never build them`,
    );
  });

  it("rejects a template class that is not BEM", () => {
    const template = `<div class="chip"><span class="chip__label md:flex">x</span></div>`;
    const src = srcWith({ [file]: component(template, goodStyle) });
    expect(checkStyles(src)).toEqual([`${file}: class "md:flex" is not BEM`]);
  });

  it("rejects a new .css file under src", () => {
    const src = srcWith({
      "pages/today/ui/today.css": ".today { color: red; }\n",
    });
    expect(checkStyles(src)).toEqual([
      "pages/today/ui/today.css: no stylesheets besides tokens.css, tailwind.css and app/styles/{index,fonts,base}.css; put styles in the component",
    ]);
  });

  it("reports the file and the rule and exits non-zero from the command line", () => {
    const src = srcWith({ [file]: component(goodTemplate, goodStyle, "") });
    const run = spawnSync(process.execPath, [script, src], {
      encoding: "utf8",
    });
    expect(run.status, "check-styles exited 0 on a broken tree").toBe(1);
    expect(run.stderr).toContain(`${file}: <style> must be scoped`);
  });
});
