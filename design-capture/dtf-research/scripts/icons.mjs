// Icon style survey: per svg.icon -> name, rendered size, viewBox, sprite or inline, fill/stroke usage,
// stroke-width, caps/joins, host component. Records attributes only; never saves path data.
import { launch, newContext, goto, sleep, writeJSON } from './lib.mjs';
import { LONGREAD } from './pages.config.mjs';
const b = await launch(); const out = [];
for (const [url, width] of [['/', 1440], ['/', 390], [LONGREAD, 1440], ['/settings/appearance', 1440]]) {
  const ctx = await newContext(b, { width }); const p = await ctx.newPage(); await goto(p, url); await sleep(1500);
  const rows = await p.evaluate(() => [...document.querySelectorAll('svg')].map((s) => {
    const r = s.getBoundingClientRect(); if (!r.width) return null;
    const use = s.querySelector('use'); const ref = use ? (use.getAttribute('href') || use.getAttribute('xlink:href')) : null;
    const src = ref && ref.startsWith('#') ? document.querySelector(ref) : s;
    const shapes = src ? [...src.querySelectorAll('path, circle, rect, line, polyline, polygon, ellipse')] : [];
    const attr = (e, a) => e.getAttribute(a);
    const sh = shapes.map((e) => { const cs = getComputedStyle(e); return { tag: e.tagName, fillAttr: attr(e, 'fill'), strokeAttr: attr(e, 'stroke'), sw: attr(e, 'stroke-width'), cap: attr(e, 'stroke-linecap'), join: attr(e, 'stroke-linejoin'), fillRule: attr(e, 'fill-rule'), csFill: cs.fill, csStroke: cs.stroke, csSW: cs.strokeWidth }; });
    const host = s.closest('[class]:not(svg):not(.icon)');
    const name = [...s.classList].find((c) => c.startsWith('icon--')) || (s.parentElement?.className || '').toString().slice(0, 40);
    const cs = getComputedStyle(s);
    return { name, w: +r.width.toFixed(1), h: +r.height.toFixed(1), viewBox: (src && src.getAttribute('viewBox')) || s.getAttribute('viewBox'), sprite: !!ref, host: host ? host.tagName.toLowerCase() + '.' + [...host.classList].slice(0, 2).join('.') : null, color: cs.color, svgFill: cs.fill, svgStroke: cs.stroke, shapes: sh.length,
      fillShapes: sh.filter((x) => x.fillAttr !== 'none' && x.csFill !== 'none').length, strokeShapes: sh.filter((x) => (x.strokeAttr && x.strokeAttr !== 'none') || (x.csStroke && x.csStroke !== 'none')).length,
      strokeWidths: [...new Set(sh.map((x) => x.sw || (x.csStroke !== 'none' ? x.csSW : null)).filter(Boolean))], caps: [...new Set(sh.map((x) => x.cap).filter(Boolean))], joins: [...new Set(sh.map((x) => x.join).filter(Boolean))], fillRules: [...new Set(sh.map((x) => x.fillRule).filter(Boolean))] };
  }).filter(Boolean));
  for (const r of rows) out.push({ url, width, ...r });
  await ctx.close();
}
await b.close();
writeJSON('raw/icons.json', out);
const by = {}; for (const r of out) { const k = r.name; (by[k] ||= []).push(r); }
console.log('icons', out.length, 'distinct', Object.keys(by).length);
for (const [k, v] of Object.entries(by).slice(0, 80)) { const r = v[0]; console.log(k.padEnd(28), `${r.w}x${r.h}`, 'vb', r.viewBox, r.sprite ? 'sprite' : 'inline', 'fill', r.fillShapes, 'stroke', r.strokeShapes, r.strokeWidths.join('/'), r.caps.join('/'), r.joins.join('/'), '|', r.host, '| n=' + v.length); }
