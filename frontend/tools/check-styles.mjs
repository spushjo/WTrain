#!/usr/bin/env node
// Component-style checker: the ADR-0020 rules Stylelint cannot express. Usage: node tools/check-styles.mjs [srcDir]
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
  let buffer = "";
  for (const char of stripComments(css)) {
    if (char === "{" || char === "}" || char === ";") {
      const text = buffer.trim();
      if (char === "{" && text && !text.startsWith("@")) selectors.push(text);
      if (char === ";" && text.startsWith("@apply "))
        applies.push(text.slice(7));
      buffer = "";
    } else {
      buffer += char;
    }
  }
  return { selectors, applies };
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
    if (/\brounded-full\b/.test(args)) {
      report("@apply uses rounded-full, which is not a token; use rounded-pill");
    }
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
    const { selectors, applies } = scanCss(style.content);
    checkApply(applies, report);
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

export function checkStyles(srcDir) {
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
