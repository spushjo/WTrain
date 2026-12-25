#!/usr/bin/env node
// Mockup-only checker for the per-block CSS files the static pages use (ADR-0020, Consequences). No dependencies.
// Usage: node check-styles.mjs [stylesDir] [templateDir ...]   (defaults: src/styles and the mockup HTML)
// The app checks its .vue components with its own frontend/tools/check-styles.mjs (F-005).
import { readFileSync, readdirSync, statSync } from "node:fs";
import { basename, extname, join } from "node:path";

const BEM = /^[a-z][a-z0-9]*(?:-[a-z0-9]+)*(?:__[a-z0-9]+(?:-[a-z0-9]+)*)?(?:--[a-z0-9]+(?:-[a-z0-9]+)*)?$/;
const args = process.argv.slice(2);
const stylesDir = args[0] ?? "src/styles";
const templateDirs = args.length > 1 ? args.slice(1) : ["."];
const errors = [];

function walk(dir, exts, out = []) {
  for (const name of readdirSync(dir)) {
    if (name === "node_modules" || name === "dist" || name.startsWith(".")) continue;
    const p = join(dir, name);
    if (statSync(p).isDirectory()) walk(p, exts, out);
    else if (exts.includes(extname(p))) out.push(p);
  }
  return out;
}

const stripComments = (css) => css.replace(/\/\*[\s\S]*?\*\//g, "");

// 1. Block files: one block per file, wrapped in @layer components, classes prefixed by the block name.
const defined = new Set();
const blocksDir = join(stylesDir, "blocks");
for (const file of walk(blocksDir, [".css"])) {
  const block = basename(file, ".css");
  const css = stripComments(readFileSync(file, "utf8"));
  if (!BEM.test(block) || block.includes("__") || block.includes("--")) {
    errors.push(`${file}: file name must be a block name`);
  }
  if (!/^\s*@layer components\s*\{/.test(css)) {
    errors.push(`${file}: must start with "@layer components {"`);
  }
  const selectorText = css
    .split("\n")
    .filter((line) => !/^\s*(@apply|content:|stroke-|src:)/.test(line))
    .join("\n");
  for (const m of selectorText.matchAll(/\.([a-zA-Z_][a-zA-Z0-9_-]*)/g)) {
    const cls = m[1];
    if (cls !== block && !cls.startsWith(`${block}__`) && !cls.startsWith(`${block}--`)) {
      errors.push(`${file}: class .${cls} does not belong to block "${block}"`);
    }
    defined.add(cls);
  }
}

// 2. Every stylesheet except tokens.css: no arbitrary values, no !important, no rounded-full in @apply.
for (const file of walk(stylesDir, [".css"])) {
  if (basename(file) === "tokens.css") continue;
  stripComments(readFileSync(file, "utf8"))
    .split("\n")
    .forEach((line, i) => {
      if (!/^\s*@apply\b/.test(line)) return;
      if (line.includes("[")) errors.push(`${file}:${i + 1}: arbitrary value in @apply; add a token instead`);
      if (/(^|\s)!|!(\s|;|$)/.test(line)) errors.push(`${file}:${i + 1}: !important in @apply`);
      if (/\brounded-full\b/.test(line)) errors.push(`${file}:${i + 1}: rounded-full is not a token; use rounded-pill`);
    });
}

// 3. Templates (.html mockups, .vue components): only BEM classes that a block defines; no <style> in SFCs.
const templates = templateDirs.flatMap((d) => walk(d, [".html", ".vue"]));
for (const file of templates) {
  const src = readFileSync(file, "utf8");
  if (extname(file) === ".vue" && /<style[\s>]/.test(src)) {
    errors.push(`${file}: <style> blocks are not allowed; put styles in src/styles/blocks/<block>.css`);
  }
  const found = [];
  for (const m of src.matchAll(/(?<![:\w-])class="([^"]*)"/g)) found.push(...m[1].split(/\s+/).filter(Boolean));
  for (const m of src.matchAll(/:class="([^"]*)"/g)) {
    if (/[`+]/.test(m[1])) errors.push(`${file}: :class must use literal class names (no concatenation or template strings)`);
    for (const lit of m[1].matchAll(/'([^']+)'/g)) found.push(...lit[1].split(/\s+/).filter(Boolean));
  }
  for (const cls of found) {
    if (!BEM.test(cls)) errors.push(`${file}: class "${cls}" is not BEM`);
    else if (!defined.has(cls)) errors.push(`${file}: class "${cls}" is not defined in ${blocksDir}`);
  }
}

if (errors.length) {
  console.error(errors.join("\n"));
  console.error(`check-styles: ${errors.length} problem(s)`);
  process.exit(1);
}
console.log(`check-styles: OK (${defined.size} classes, ${templates.length} templates)`);
