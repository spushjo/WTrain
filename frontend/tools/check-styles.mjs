#!/usr/bin/env node
// Component-style checker: the ADR-0020 rules Stylelint cannot express, with the visual-direction v2 rules of ADR-0023.
// Usage: node tools/check-styles.mjs [srcDir]
import { readdirSync, readFileSync, statSync } from "node:fs";
import { extname, join, relative, resolve, sep } from "node:path";
import { pathToFileURL } from "node:url";
import { parse } from "vue/compiler-sfc";

const BEM =
  /^[a-z][a-z0-9]*(?:-[a-z0-9]+)*(?:__[a-z0-9]+(?:-[a-z0-9]+)*)?(?:--[a-z0-9]+(?:-[a-z0-9]+)*)?$/;
const REFERENCE = '@reference "@/shared/ui/tailwind.css";';
const STYLESHEETS = [
  "shared/ui/tokens.css",
  "shared/ui/tailwind.css",
  "app/styles/index.css",
  "app/styles/fonts.css",
  "app/styles/base.css",
];
const ELEMENT = 1;
const TEXT = 2;
// ADR-0023: the container widths components may query. They mirror --bp-sm/md/lg in tokens.css (checked below).
const CONTAINER = /^shell \(width < (\d+)px\)$/;
// Media queries are for user preferences only; layout follows the shell container.
const MEDIA = /^\(prefers-reduced-motion: reduce\)$/;
// Blocks that float above the page, and so may use shadow-floating, glass and blur.
const FLOATING = new Set(["nav-bar", "action-bar", "rest-timer", "toast", "dialog", "select-input", "chart", "app-shell"]);
// Blocks whose controls are raised by a pixel or two (shadow-raised*).
const RAISED = new Set(["button", "segmented", "appearance"]);
// Components that draw an island; one may not sit inside another (no card-in-card).
const ISLANDS = new Set(["AppPanel", "WorkoutList", "LoginPage"]);
const ATTRIBUTE = 6;
const DIRECTIVE = 7;

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) walk(path, out);
    else out.push(path);
  }
  return out;
}

const stripComments = (css) => css.replace(/\/\*[\s\S]*?\*\//g, "");

// Selector preludes and @apply arguments, from a flat scan: our CSS has no braces inside strings.
function scanCss(css) {
  const selectors = [];
  const applies = [];
  const atRules = [];
  const declarations = [];
  let buffer = "";
  for (const char of stripComments(css)) {
    if (char === "{" || char === "}" || char === ";") {
      const text = buffer.trim();
      if (char === "{" && text && !text.startsWith("@")) selectors.push(text);
      if (char === "{" && text.startsWith("@")) atRules.push(text);
      if ((char === ";" || char === "}") && text && !text.startsWith("@") && text.includes(":"))
        declarations.push(text);
      if (char === ";" && text.startsWith("@apply "))
        applies.push(text.slice(7));
      buffer = "";
    } else {
      buffer += char;
    }
  }
  return { selectors, applies, atRules, declarations };
}

function splitSelectorList(prelude) {
  const parts = [];
  let depth = 0;
  let current = "";
  for (const char of prelude) {
    if (char === "(") depth++;
    if (char === ")") depth--;
    if (char === "," && depth === 0) {
      parts.push(current.trim());
      current = "";
    } else {
      current += char;
    }
  }
  parts.push(current.trim());
  return parts;
}

function checkApply(applies, report) {
  for (const args of applies) {
    if (args.includes("["))
      report("@apply uses an arbitrary value; add a token instead");
    if (/(^|\s)!|!(\s|$)/.test(args)) report("@apply uses !important");
    if (/\bitalic\b/.test(args)) report("@apply uses italic; italics are not an accent (ADR-0023)");
    if (/\b(bg-(linear|radial|conic)|from|via|to)-/.test(args))
      report("@apply uses a gradient; gradients are excluded (ADR-0023)");
    if (/\bborder-(l|r|s|e|x)(-|\b)/.test(args))
      report("@apply sets one side's border; coloured side stripes are excluded (ADR-0023)");
  }
}

const belongsTo = (cls, block) =>
  cls === block || cls.startsWith(`${block}__`) || cls.startsWith(`${block}--`);

// Static classes and :class bindings of every element, the root element first.
function templateClasses(ast, report) {
  const classes = [];
  let rootClasses = null;
  const visit = (node) => {
    if (node.type !== ELEMENT) return;
    const own = [];
    for (const prop of node.props) {
      if (prop.type === ATTRIBUTE && prop.name === "class" && prop.value) {
        own.push(...prop.value.content.split(/\s+/).filter(Boolean));
      }
      if (
        prop.type === DIRECTIVE &&
        prop.name === "bind" &&
        prop.arg?.content === "class"
      ) {
        const expression = (prop.exp?.content ?? "").trim();
        // Only quoted object keys are classes; quoted values are conditions ('variant === "primary"').
        const keys = [...expression.matchAll(/(['"])([^'"]+)\1\s*:/g)].map(
          (m) => m[2],
        );
        if (
          !/^\{[\s\S]*\}$/.test(expression) ||
          /[`+]/.test(expression) ||
          keys.length === 0
        ) {
          report(
            ":class must list literal class names (object syntax), never build them",
          );
        }
        own.push(...keys.flatMap((key) => key.split(/\s+/)).filter(Boolean));
      }
    }
    rootClasses ??= own;
    classes.push(...own);
    node.children?.forEach(visit);
  };
  const visitText = (node, islandDepth) => {
    if (node.type === TEXT && /(^|\s)0\d\s*(\/|·|—|\.)\s*(0\d)?(\s|$)/.test(node.content))
      report(`numbered label "${node.content.trim().slice(0, 20)}"; "01 / 02" labels are excluded (ADR-0023)`);
    if (node.type !== ELEMENT) return;
    const island = ISLANDS.has(node.tag);
    if (island && islandDepth > 0) report(`<${node.tag}> inside another island; cards are never nested (ADR-0023)`);
    node.children?.forEach((child) => visitText(child, islandDepth + (island ? 1 : 0)));
  };
  ast?.children?.forEach((child) => visitText(child, 0));
  ast?.children?.forEach(visit);
  return { classes, rootClasses: rootClasses ?? [] };
}

function checkVue(source, report) {
  const { descriptor } = parse(source);
  const { classes, rootClasses } = templateClasses(
    descriptor.template?.ast,
    report,
  );
  const defined = new Set();
  if (descriptor.styles.length > 1) report("one <style> block at most");
  for (const style of descriptor.styles) {
    if (!style.scoped) report("<style> must be scoped");
    if (style.lang || style.module)
      report("<style> must be plain CSS (no lang or module)");
    if (!stripComments(style.content).trim().startsWith(REFERENCE)) {
      report(`<style> must begin with ${REFERENCE}`);
    }
    if (/:(deep|global)\(/.test(style.content))
      report(":deep() and :global() are not allowed");
    const { selectors, applies, atRules, declarations } = scanCss(style.content);
    checkApply(applies, report);
    checkV2(rootClasses[0], { atRules, declarations, applies }, report);
    const block = rootClasses[0];
    if (!block) {
      report("the root element must carry the block class");
      continue;
    }
    for (const selector of selectors.flatMap(splitSelectorList)) {
      if (
        !new RegExp(`^\\.${block}(?![a-z0-9]|-[a-z0-9]|_[a-z0-9])`).test(
          selector,
        )
      ) {
        report(
          `selector "${selector}" does not start with the block class ".${block}"`,
        );
      }
      for (const [, cls] of selector.matchAll(/\.([a-zA-Z_][a-zA-Z0-9_-]*)/g)) {
        if (!belongsTo(cls, block)) {
          report(
            `selector "${selector}" uses class "${cls}" outside block "${block}"`,
          );
        }
        defined.add(cls);
      }
    }
  }
  for (const cls of new Set(classes)) {
    if (!BEM.test(cls)) report(`class "${cls}" is not BEM`);
    else if (!defined.has(cls))
      report(`class "${cls}" is not defined in this file's style block`);
  }
}

// ADR-0023: container queries on the shell only, at the three breakpoints; media queries for reduced motion only;
// every animation or transition removed under reduced motion and timed by tokens; shadows and glass only where they float.
function checkV2(block, { atRules, declarations, applies }, report) {
  for (const prelude of atRules) {
    const [, name, rest] = /^@([a-z-]+)\s*(.*)$/.exec(prelude) ?? [];
    if (name === "container") {
      const width = CONTAINER.exec(rest)?.[1];
      if (!width || !BREAKPOINTS.includes(Number(width)))
        report(`@container ${rest}: use "shell (width < N px)" with N one of ${BREAKPOINTS.join(", ")} (ADR-0023)`);
    }
    if (name === "media" && !MEDIA.test(rest))
      report(`@media ${rest}: layout follows the shell container; @media is for prefers-reduced-motion only (ADR-0023)`);
  }
  const moving = declarations.filter((d) => /^(animation|transition)(-[a-z-]+)?\s*:/.test(d) && !/:\s*none$/.test(d));
  const reduced = atRules.some((p) => p.startsWith("@media") && MEDIA.test(p.replace(/^@media\s*/, "")));
  if ((moving.length || applies.some((a) => /\b(animate|transition)-/.test(a))) && !reduced)
    report("animation or transition without a @media (prefers-reduced-motion: reduce) rule that removes it (ADR-0023)");
  for (const d of moving) {
    if (/\d(m?s)\b/.test(d) && !/var\(--duration-/.test(d))
      report(`"${d.slice(0, 60)}": time it with a --duration-* token (ADR-0023)`);
    if (/(ease|cubic-bezier)/.test(d) && !/var\(--easing-/.test(d))
      report(`"${d.slice(0, 60)}": ease it with an --easing-* token (ADR-0023)`);
  }
  const all = [...declarations, ...applies].join("\n");
  if (/shadow-floating|blur-glass|wt-glass/.test(all) && !FLOATING.has(block))
    report(`block "${block}" uses a floating shadow or glass; only floating bars, popovers and dialogs do (ADR-0023)`);
  if (/shadow-raised/.test(all) && !RAISED.has(block) && !FLOATING.has(block))
    report(`block "${block}" uses shadow-raised; islands and rows are flat (ADR-0023)`);
}

// The breakpoints, read from tokens.css so a container query cannot drift from them.
let BREAKPOINTS = [];
function readBreakpoints(srcDir) {
  const tokens = readFileSync(join(srcDir, "shared/ui/tokens.css"), "utf8");
  BREAKPOINTS = [...tokens.matchAll(/--bp-(?:sm|md|lg):\s*(\d+)px;/g)].map((m) => Number(m[1]));
}

export function checkStyles(srcDir) {
  readBreakpoints(srcDir);
  const errors = [];
  for (const path of walk(srcDir)) {
    const file = relative(srcDir, path).split(sep).join("/");
    const report = (message) => errors.push(`${file}: ${message}`);
    if (extname(path) === ".vue") {
      checkVue(readFileSync(path, "utf8"), report);
    } else if (extname(path) === ".css") {
      if (!STYLESHEETS.includes(file)) {
        report(
          "no stylesheets besides tokens.css, tailwind.css and app/styles/{index,fonts,base}.css; put styles in the component",
        );
      } else if (file !== "shared/ui/tokens.css") {
        checkApply(scanCss(readFileSync(path, "utf8")).applies, report);
      }
    }
  }
  return [...new Set(errors)];
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  const srcDir = resolve(process.argv[2] ?? "src");
  const errors = checkStyles(srcDir);
  if (errors.length > 0) {
    console.error(errors.join("\n"));
    console.error(`check-styles: ${errors.length} problem(s)`);
    process.exit(1);
  }
  console.log("check-styles: OK");
}
