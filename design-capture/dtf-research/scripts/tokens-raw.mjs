// tokens-raw.json: every custom property per theme scope (raw from CSS + resolved on :root per theme),
// @font-face families/weights (names only), @media breakpoints, and fonts actually used by elements.
import fs from 'node:fs';
import path from 'node:path';
import { launch, newContext, goto, SCRATCH, writeJSON } from './lib.mjs';
const walk = (f) => JSON.parse(fs.readFileSync(path.join(SCRATCH, 'walk', f), 'utf8'));
const props = walk('css-props.json'); const fm = walk('css-fonts-media.json');
const names = new Set(); for (const v of Object.values(props.custom_properties_by_scope)) for (const k of Object.keys(v)) names.add(k);
const b = await launch(); const resolved = {}; const fontsUsed = {}; const htmlAttrs = {};
for (const theme of ['light', 'dark']) {
  const ctx = await newContext(b, { width: 1440, theme }); const p = await ctx.newPage();
  await goto(p, '/');
  resolved[theme] = await p.evaluate((names) => { const cs = getComputedStyle(document.documentElement); const o = {}; for (const n of names) { const v = cs.getPropertyValue(n).trim(); if (v) o[n] = v; } return o; }, [...names].sort());
  fontsUsed[theme] = await p.evaluate(() => { const c = {}; for (const el of document.querySelectorAll('body *')) { if (!el.childNodes.length || ![...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim())) continue; const f = getComputedStyle(el).fontFamily; c[f] = (c[f] || 0) + 1; } return c; });
  htmlAttrs[theme] = await p.evaluate(() => Object.fromEntries([...document.documentElement.attributes].map((a) => [a.name, a.value])));
  await ctx.close();
}
await b.close();
const scopes = props.custom_properties_by_scope;
const out = {
  $source: 'Captured ' + new Date().toISOString().slice(0, 10) + ' from https://dtf.ru stylesheets (assets/index-*.css, StickyStackSidebar-*.css, photoswipe-*.css, VideoFeedIcon-*.css, inline <style>) and getComputedStyle(document.documentElement) on the home page at 1440 px, logged out, colorScheme emulated.',
  html_attributes_logged_out: htmlAttrs,
  note: 'Logged-out visitors get data-theme=classic and data-color-mode=auto, so prefers-color-scheme picks light or dark. The other presets (contrast, gta, games, dtf) are selectable in /settings/appearance and preview through [data-theme-preview].',
  resolved_on_root: resolved,
  raw_by_scope: scopes,
  var_usage_counts: Object.fromEntries(props.var_usage_counts),
  font_faces: fm.font_faces.map(([family, weight, style, file]) => ({ family, weight, style, from: file === '7a559695.css' ? 'fonts.googleapis.com css2?family=Roboto' : 'dtf.ru assets' })),
  fonts_used_by_text_elements: fontsUsed,
  media_queries: fm.media.map(([q, n]) => ({ query: q, rules: n })),
};
writeJSON('tokens-raw.json', out);
console.log('props', names.size, 'resolved light', Object.keys(resolved.light).length, 'dark', Object.keys(resolved.dark).length);
console.log(htmlAttrs, fontsUsed);
