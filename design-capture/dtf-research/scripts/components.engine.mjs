// Component capture engine: computed styles for parts (>=3 instances), state diffs on interactive targets,
// 2x crops per state. Writes raw/components/<id>--<theme>.json and components/<name>/<state>--<theme>--<n>.webp (via PNG in scratch).
import fs from 'node:fs';
import path from 'node:path';
import { launch, newContext, goto, sleep, SCRATCH, ROOT, STYLE_PROPS, writeJSON } from './lib.mjs';

const LIGHT = ['color', 'backgroundColor', 'backgroundImage', 'borderTopColor', 'borderBottomColor', 'borderTopWidth', 'boxShadow', 'opacity', 'transform', 'outlineStyle', 'outlineColor', 'outlineWidth', 'outlineOffset', 'textDecorationLine', 'textDecorationColor', 'fill', 'stroke', 'filter', 'backdropFilter', 'scale', 'borderTopLeftRadius', 'paddingLeft', 'width', 'height'];
const cropDir = path.join(SCRATCH, 'crops');

export async function deep(page, handle) {
  return handle.evaluate((el, props) => {
    const pick = (e) => { const cs = getComputedStyle(e); const r = e.getBoundingClientRect(); const o = { el: e.tagName.toLowerCase() + '.' + [...e.classList].slice(0, 3).join('.'), w: +r.width.toFixed(1), h: +r.height.toFixed(1) }; for (const p of props) o[p] = cs[p]; return o; };
    const out = [pick(el)];
    const kids = [...el.querySelectorAll('*')].filter((e) => { const r = e.getBoundingClientRect(); return r.width && r.height; }).slice(0, 8);
    for (const k of kids) out.push(pick(k));
    const b = getComputedStyle(el, '::before'), a = getComputedStyle(el, '::after');
    if (b.content !== 'none') out.push({ el: '::before', backgroundColor: b.backgroundColor, opacity: b.opacity, transform: b.transform, boxShadow: b.boxShadow, borderTopLeftRadius: b.borderTopLeftRadius, inset: [b.top, b.left, b.right, b.bottom].join(' ') });
    if (a.content !== 'none') out.push({ el: '::after', backgroundColor: a.backgroundColor, opacity: a.opacity, transform: a.transform, boxShadow: a.boxShadow, borderTopLeftRadius: a.borderTopLeftRadius, inset: [a.top, a.left, a.right, a.bottom].join(' ') });
    return out;
  }, LIGHT);
}
function diff(a, b) { // per-node property changes
  const out = [];
  b.forEach((nb, i) => { const na = a[i]; if (!na || na.el !== nb.el) return; const ch = {}; for (const k of Object.keys(nb)) if (k !== 'el' && na[k] !== nb[k]) ch[k] = [na[k], nb[k]]; if (Object.keys(ch).length) out.push({ el: nb.el, changes: ch }); });
  return out;
}
async function crop(page, handle, file, pad = 8) {
  await handle.scrollIntoViewIfNeeded().catch(() => {});
  const r = await handle.boundingBox(); if (!r) return null;
  const vp = page.viewportSize();
  const x = Math.max(0, r.x - pad), y = Math.max(0, r.y - pad);
  const w = Math.min(vp.width - x, r.width + pad * 2), h = Math.min(vp.height - y, r.height + pad * 2);
  if (w < 2 || h < 2) return null;
  fs.mkdirSync(path.dirname(file), { recursive: true });
  await page.screenshot({ path: file, clip: { x, y, width: w, height: h } });
  return path.basename(file);
}
// Pointer target: centre of the first line box (multi-line inline links have empty space at the bounding-box centre),
// falling back to the bounding box; verified with elementFromPoint.
async function pointAt(handle) {
  return handle.evaluate((el) => { const rs = [...el.getClientRects()].filter((r) => r.width > 2 && r.height > 2); const r = rs[0] || el.getBoundingClientRect();
    const x = r.x + Math.min(r.width / 2, 40), y = r.y + r.height / 2; const hit = document.elementFromPoint(x, y); return { x, y, hits: !!hit && (hit === el || el.contains(hit)) }; });
}
async function keyboardFocus(page, handle) {
  // Prefer a real Tab: focus the previous focusable in tab order, press Tab, check we landed on the target.
  const ok = await handle.evaluate((el) => {
    const f = [...document.querySelectorAll('a[href], button, input, select, textarea, [tabindex]:not([tabindex="-1"]), [contenteditable=true]')].filter((e) => !e.disabled && e.getBoundingClientRect().width > 0);
    const i = f.indexOf(el); if (i <= 0) return false; f[i - 1].focus(); return true;
  }).catch(() => false);
  if (ok) await page.keyboard.press('Tab'); else { await page.keyboard.press('Shift'); await handle.evaluate((el) => el.focus()); }
  await sleep(350);
  return handle.evaluate((el) => ({ active: document.activeElement === el || el.contains(document.activeElement), focusVisible: el.matches(':focus-visible') || !!el.querySelector(':focus-visible'), via: '' })).then((r) => ({ ...r, via: ok ? 'Tab from previous focusable' : 'Shift + focus()' }));
}

export async function runComponent(browser, spec, theme, log = console.log) {
  const id = spec.id || spec.name; const width = spec.width || 1440; const touch = width <= 430;
  const ctx = await newContext(browser, { width, theme, dsf: 2 });
  if (spec.permissions) await ctx.grantPermissions(spec.permissions, { origin: 'https://dtf.ru' }).catch(() => {});
  const page = await ctx.newPage();
  const rec = { id, name: spec.name, url: spec.url, width, theme, measured: new Date().toISOString(), parts: {}, states: {}, notes: [] };
  const cdir = path.join(cropDir, spec.name); let shots = 0;
  const shot = async (h, state, n) => crop(page, h, path.join(cdir, `${state}--${theme}--${spec.variant ? spec.variant + '-' : ''}${n}.png`));
  try {
    await goto(page, spec.url);
    // Parts of the header and rails hydrate after load: wait for the first target (or root) to be visible.
    const waitSel = spec.waitFor || spec.targets?.[0]?.sel || spec.root;
    if (waitSel) await page.waitForSelector(waitSel, { state: 'visible', timeout: 12000 }).catch(() => rec.notes.push('waitFor timed out: ' + waitSel));
    await sleep(600);
    if (spec.prep) await spec.prep(page, rec);
    for (const [part, sel] of Object.entries(spec.parts || {})) {
      const n = spec.n || 3;
      const els = await page.$$(sel); const vis = [];
      for (const e of els) { if (vis.length >= n) break; if (await e.isVisible().catch(() => false)) vis.push(e); }
      rec.parts[part] = { selector: sel, found: els.length, samples: [] };
      for (const e of vis) rec.parts[part].samples.push(await e.evaluate((el, props) => { const cs = getComputedStyle(el); const r = el.getBoundingClientRect(); const o = { cls: (el.getAttribute('class') || '').slice(0, 120), text: (el.innerText || '').trim().slice(0, 50), box: { w: +r.width.toFixed(2), h: +r.height.toFixed(2), x: +r.x.toFixed(1) } }; for (const p of props) o[p] = cs[p]; return o; }, STYLE_PROPS));
    }
    // default crops of the root
    if (spec.root) { const roots = (await page.$$(spec.root)); let i = 0; for (const r of roots) { if (i >= (spec.rootCrops || 3)) break; if (!(await r.isVisible().catch(() => false))) continue; if (await shot(r, 'default', ++i)) shots++; } }
    for (const t of spec.targets || []) {
      const h = await page.$(t.sel); if (!h || !(await h.isVisible().catch(() => false))) { rec.states[t.label] = { selector: t.sel, missing: true }; continue; }
      await h.scrollIntoViewIfNeeded().catch(() => {}); await page.mouse.move(2, 2); await sleep(300);
      const base = await deep(page, h); const st = { selector: t.sel, default: base[0], defaultChildren: base.slice(1) };
      if (await shot(h, 'default', t.label)) shots++;
      for (const s of t.states || ['focus-visible', 'hover', 'pressed']) {
        try {
          if (s === 'hover') { if (touch) { st.hover = { na: 'touch device: no hover' }; continue; } const pt = await pointAt(h); st.pointerHits = pt.hits; await page.mouse.move(pt.x, pt.y); await sleep(t.hoverWait || 450); }
          else if (s === 'focus-visible') { st.focusInfo = await keyboardFocus(page, h); }
          else if (s === 'pressed') { const pt = await pointAt(h); await page.mouse.move(pt.x, pt.y); await sleep(250); await page.mouse.down(); await sleep(160); }
          const now = await deep(page, h);
          st[s] = { diff: diff(base, now) };
          if (await shot(h, s, t.label)) shots++;
        } finally {
          if (s === 'pressed') { await page.mouse.move(1, (page.viewportSize().height) - 2); await sleep(100); await page.mouse.up(); }
          if (s === 'focus-visible') await page.evaluate(() => document.activeElement?.blur());
          await page.mouse.move(2, 2); await sleep(350);
        }
      }
      rec.states[t.label] = st;
    }
    for (const [state, sel] of Object.entries(spec.special || {})) { // selected / disabled / loading samples present in the DOM
      const els = await page.$$(sel); rec.states[state] = { selector: sel, samples: [] }; let i = 0;
      for (const e of els) { if (i >= 3) break; if (!(await e.isVisible().catch(() => false))) continue; i++; rec.states[state].samples.push((await deep(page, e))); if (await shot(e, state, i)) shots++; }
    }
    if (spec.extra) await spec.extra(page, rec, { shot, deep: (h) => deep(page, h), sleep });
  } catch (e) { rec.error = e.message.split('\n')[0]; log('ERR', id, theme, rec.error); }
  writeJSON(`raw/components/${id}--${theme}.json`, rec);
  await ctx.close();
  log('done', id, theme, 'parts', Object.keys(rec.parts).length, 'states', Object.keys(rec.states).length, 'crops', shots);
  return rec;
}
