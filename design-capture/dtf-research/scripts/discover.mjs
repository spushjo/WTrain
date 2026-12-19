// Discovery pass at 1440 light: stylesheets, class inventory, layout skeleton, candidate URLs.
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { launch, newContext, goto, SCRATCH, writeJSON } from './lib.mjs';
const cssDir = path.join(SCRATCH, 'css'); fs.mkdirSync(cssDir, { recursive: true });
const b = await launch(); const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage();
const sheets = [];
p.on('response', async (r) => {
  const ct = r.headers()['content-type'] || '';
  if (ct.includes('text/css')) { try { const t = await r.text(); const h = crypto.createHash('md5').update(r.url()).digest('hex').slice(0, 8); fs.writeFileSync(path.join(cssDir, h + '.css'), t); sheets.push({ url: r.url(), file: h + '.css', bytes: t.length }); } catch {} }
});
await goto(p, process.argv[2] || '/');
const out = await p.evaluate(() => {
  const cls = {}; for (const el of document.querySelectorAll('[class]')) for (const c of el.classList) cls[c] = (cls[c] || 0) + 1;
  const skel = []; const walk = (el, d) => { if (d > 6) return; for (const c of el.children) { const r = c.getBoundingClientRect(); if (r.width >= 150 && r.height >= 20) { skel.push({ d, tag: c.tagName.toLowerCase(), cls: (c.getAttribute('class') || '').slice(0, 100), x: Math.round(r.x), y: Math.round(r.y), w: Math.round(r.width), h: Math.round(r.height), pos: getComputedStyle(c).position }); } walk(c, d + 1); } };
  walk(document.body, 0);
  const links = [...document.querySelectorAll('a[href]')].map((a) => a.getAttribute('href')).filter((h) => h && !h.startsWith('#'));
  const inline = [...document.querySelectorAll('style')].map((s) => s.textContent.length);
  const rootAttrs = [...document.documentElement.attributes].map((a) => a.name + '=' + a.value.slice(0, 80));
  const bodyAttrs = [...document.body.attributes].map((a) => a.name + '=' + a.value.slice(0, 80));
  return { cls: Object.entries(cls).sort((a, b) => b[1] - a[1]), skel, links: [...new Set(links)], inline, rootAttrs, bodyAttrs, sheetHrefs: [...document.styleSheets].map((s) => s.href) };
});
// Inline <style> text too
const inlineCss = await p.evaluate(() => [...document.querySelectorAll('style')].map((s) => s.textContent).join('\n/* --- */\n'));
fs.writeFileSync(path.join(cssDir, 'inline-home.css'), inlineCss);
fs.writeFileSync(path.join(SCRATCH, 'discover-home.json'), JSON.stringify({ ...out, sheets }, null, 1));
console.log('classes', out.cls.length, 'skel', out.skel.length, 'links', out.links.length, 'sheets', sheets.length, 'inline styles', out.inline);
console.log('root', out.rootAttrs, 'body', out.bodyAttrs);
console.log(out.sheetHrefs);
await b.close();
