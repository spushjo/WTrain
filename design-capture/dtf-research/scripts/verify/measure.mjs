// Independent re-measurement of the claims picked by scripts/verify/pick.py (reads scripts/verify/picks.json).
// Written for verification.md; it does not import anything from the pack's own toolkit.
// Usage (from the pack root): node scripts/verify/measure.mjs
// Output: a table on stdout, results JSON and screenshots in $VERIFY_OUT (default the session scratchpad).
// One browser, a fresh context per (viewport, theme), one page load per (context, url), 1.5 s pause between loads.
// Logged out; read-only (no typing, no form submission); only the cookie banner "OK" is clicked.
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
const require = createRequire(import.meta.url);
let pw; try { pw = require('playwright'); } catch { pw = require('/opt/node-tools/node_modules/playwright'); }
const { chromium } = pw;

const HERE = path.dirname(fileURLToPath(import.meta.url));
const OUT = process.env.VERIFY_OUT || '/tmp/claude-0/s/187685551222/scratchpad/verify';
fs.mkdirSync(OUT, { recursive: true });
const ORIGIN = 'https://dtf.ru';
const ALLOWED = new Set(['dtf.ru', 'api.dtf.ru', 'leonardo.osnova.io', 'fonts.googleapis.com', 'fonts.gstatic.com']);
const MAX_LOADS = 39;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// Selectors for the picked parts (learned from the pack's components.config.mjs, as the pack tables name parts only),
// with the page state each table was measured in. order: lower runs first on a shared page.
const scrollTop = async (page) => { await page.evaluate(() => scrollTo(0, 0)); await sleep(500); };
const scrollPill = async (page) => { await page.evaluate(() => scrollTo(0, 3000)); await sleep(1500); };
const toComments = async (page) => { await page.locator('.comments').scrollIntoViewIfNeeded().catch(() => {}); await sleep(1200); };
const PARTS = {
  'header@390:logo': { sel: '.header__logo', order: 0 },
  'header:logo': { sel: '.header__logo', order: 0 },
  'action-pill@390:button': { sel: '.content-footer--floating .content-footer-button', prep: scrollPill, order: 2 },
  'action-pill:button': { sel: '.content-footer--floating .content-footer-button', prep: scrollPill, order: 2 },
  'action-pill:scrollToTop': { sel: '.scroll-to-top', prep: scrollPill, order: 2 },
  'action-pill:scrollNext': { sel: '.scroll-next-button', prep: scrollPill, order: 2 },
  'headline-card:widget': { sel: '.news-widget', order: 0 },
  'post-card:card': { sel: '.content--short', order: 0 },
  'post-card:pinnedCommentText': { sel: '.content-comment__text', order: 0 },
  'skeleton-loader:skeletonCircle': { sel: '.skeleton-circle', order: 0 },
  'feed-tabs@topic:tab': { sel: '.tabs__tab', order: 0 },
  'right-rail-widget:section': { sel: '.sticky-stack-sidebar-section', order: 0 },
  'article-typography:quote': { sel: '.block-quote', prep: scrollTop, order: 1 },
  'article-typography:quoteText': { sel: '.block-quote > *', prep: scrollTop, order: 1 },
  'comments:text': { sel: '.comment-text', prep: toComments, order: 3 },
};

const picks = JSON.parse(fs.readFileSync(path.join(HERE, 'picks.json'), 'utf8'));

// ---- helpers running in the page ----
const MEASURE_FN = (els) => {
  const hex = (c) => {
    const m = c.match(/rgba?\(([^)]+)\)/); if (!m) return c;
    const p = m[1].split(/[ ,/]+/).filter(Boolean).map(Number);
    const h = '#' + p.slice(0, 3).map((x) => Math.round(x).toString(16).padStart(2, '0')).join('').toUpperCase();
    if (p.length > 3 && p[3] < 1) return p[3] === 0 ? 'transparent' : h + '/' + +p[3].toFixed(2);
    return h;
  };
  return els.map((e) => {
    const cs = getComputedStyle(e); const r = e.getBoundingClientRect();
    return { cls: (e.getAttribute('class') || '').slice(0, 80), text: (e.innerText || '').trim().slice(0, 40),
      box: { x: +r.x.toFixed(2), y: +r.y.toFixed(2), w: +r.width.toFixed(2), h: +r.height.toFixed(2) },
      size: `${+r.width.toFixed(2)}×${+r.height.toFixed(2)}`, padding: cs.padding, radius: cs.borderRadius,
      bg: hex(cs.backgroundColor), color: hex(cs.color), font: `${cs.fontSize}/${cs.lineHeight} ${cs.fontWeight}`, family: cs.fontFamily.split(',')[0] };
  });
};

async function cssVar(page, name) {
  return page.evaluate((name) => {
    const raw = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    const t = document.createElement('div'); t.style.color = raw; document.body.appendChild(t);
    const c = getComputedStyle(t).color; t.remove();
    const m = c.match(/rgba?\(([^)]+)\)/); const p = m ? m[1].split(/[ ,/]+/).filter(Boolean).map(Number) : [];
    const h = p.length ? '#' + p.slice(0, 3).map((x) => Math.round(x).toString(16).padStart(2, '0')).join('').toUpperCase() : raw;
    return { raw, resolved: p.length > 3 && p[3] < 1 ? h + '/' + +p[3].toFixed(2) : h };
  }, name);
}

// Pixel colour at the centre of a clip, from a real screenshot, decoded with a canvas in the page.
async function pixel(page, clip) {
  const buf = await page.screenshot({ clip });
  return page.evaluate(async (b64) => {
    const img = new Image(); img.src = 'data:image/png;base64,' + b64; await img.decode();
    const c = document.createElement('canvas'); c.width = img.width; c.height = img.height; const x = c.getContext('2d'); x.drawImage(img, 0, 0);
    const d = x.getImageData(Math.floor(img.width / 2), Math.floor(img.height / 2), 1, 1).data;
    return '#' + [d[0], d[1], d[2]].map((v) => v.toString(16).padStart(2, '0')).join('').toUpperCase();
  }, buf.toString('base64'));
}

// ---- comparison ----
const nums = (s) => (String(s).match(/-?\d+(\.\d+)?/g) || []).map(Number);
function expand4(s) { const v = nums(s); if (v.length === 1) return [v[0], v[0], v[0], v[0]]; if (v.length === 2) return [v[0], v[1], v[0], v[1]]; if (v.length === 3) return [v[0], v[1], v[2], v[1]]; return v; }
function compare(field, packVal, fresh) {
  if (fresh == null) return false;
  if (/Size/.test(field)) { const a = nums(packVal), b = nums(fresh); return a.length === 2 && b.length === 2 && Math.abs(a[0] - b[0]) <= (a[0] % 1 || b[0] % 1 ? 1 : 0.5) && Math.abs(a[1] - b[1]) <= 0.5; }
  if (/Padding|Radius/.test(field)) { const a = expand4(packVal), b = expand4(fresh); return a.length === b.length && a.every((x, i) => Math.abs(x - b[i]) <= 0.5); }
  if (/Font/.test(field)) return packVal.trim() === fresh.trim();
  // colours
  const norm = (c) => String(c).toUpperCase().replace(/\s/g, '');
  const [ah, aa = '1'] = norm(packVal).split('/'); const [bh, ba = '1'] = norm(fresh).split('/');
  return ah === bh && Math.abs(Number(aa) - Number(ba)) <= 0.01;
}
const fieldOf = (c) => ({ 'Size (px)': 'size', Padding: 'padding', Radius: 'radius', 'Background light': 'bg', 'Background dark': 'bg', 'Text colour light': 'color', 'Text colour dark': 'color', Font: 'font' })[c.field];

// ---- run ----
const groups = new Map();
for (const c of picks.picks) {
  const key = `${c.viewport}|${c.theme}`; if (!groups.has(key)) groups.set(key, new Map());
  const g = groups.get(key); const url = c.how.url; if (!g.has(url)) g.set(url, []); g.get(url).push(c);
}

let loads = 0; let ignoreTLS = false; const results = []; const log = (...a) => console.log(new Date().toISOString().slice(11, 19), ...a);
const browser = await chromium.launch({ proxy: process.env.HTTPS_PROXY ? { server: process.env.HTTPS_PROXY } : undefined });
try {
  for (const [key, byUrl] of groups) {
    const [vp, theme] = key.split('|'); const w = +vp;
    const opts = { colorScheme: theme, locale: 'ru-RU', ignoreHTTPSErrors: ignoreTLS,
      ...(w === 390 ? { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, deviceScaleFactor: 3 } : { viewport: { width: 1440, height: 1000 } }) };
    let ctx = await browser.newContext(opts);
    const blocked = new Set();
    const route = (r) => { let h = ''; try { h = new URL(r.request().url()).hostname; } catch {} if (ALLOWED.has(h) || r.request().url().startsWith('data:')) return r.continue(); blocked.add(h); return r.abort(); };
    await ctx.route('**/*', route);
    for (const [url, claims] of byUrl) {
      if (loads >= MAX_LOADS) throw new Error('page-load budget reached');
      if (loads) await sleep(1500);
      let page = await ctx.newPage();
      const go = async () => { loads++; await page.goto(ORIGIN + url, { waitUntil: 'domcontentloaded', timeout: 60000 }); };
      try { await go(); } catch (e) {
        if (/CERT|SSL/i.test(e.message) && !ignoreTLS) { log('TLS failure, retrying with ignoreHTTPSErrors'); ignoreTLS = true; await ctx.close(); ctx = await browser.newContext({ ...opts, ignoreHTTPSErrors: true }); await ctx.route('**/*', route); page = await ctx.newPage(); await sleep(1500); await go(); } else throw e;
      }
      let ok = await page.waitForSelector('body.app-loaded', { timeout: 15000 }).then(() => true).catch(() => false);
      if (!ok) { log('no app-loaded, reloading once'); await sleep(1500); loads++; await page.reload({ waitUntil: 'domcontentloaded' }); ok = await page.waitForSelector('body.app-loaded', { timeout: 15000 }).then(() => true).catch(() => false); }
      await sleep(1500);
      const ck = page.locator('.cookie-consent-banner button', { hasText: /^\s*OK\s*$/i }).first();
      const hadBanner = await ck.isVisible().catch(() => false);
      if (hadBanner) { await ck.click(); await sleep(500); }
      const tag = `${w}-${theme}-${url === '/' ? 'home' : url.split('/').filter(Boolean)[0]}`;
      await page.screenshot({ path: path.join(OUT, `${tag}--viewport.png`) });
      log(`load ${loads}: ${url} @${w} ${theme} app-loaded=${ok} cookieBannerClosed=${hadBanner}`);
      claims.sort((a, b) => (PARTS[`${a.how.table}:${a.how.part}`]?.order || 0) - (PARTS[`${b.how.table}:${b.how.part}`]?.order || 0));
      let lastPrep = null;
      for (const c of claims) {
        const r = { n: c.n, id: c.id, page: url, viewport: w, theme, pack: c.value, field: c.field };
        if (c.how.kind === 'cssvar') {
          const v = await cssVar(page, c.how.var); r.selector = `:root ${c.how.var}`; r.fresh = v.resolved; r.raw = v.raw;
        } else if (c.how.kind === 'part') {
          const spec = PARTS[`${c.how.table}:${c.how.part}`];
          if (!spec) { r.fresh = null; r.note = 'no selector mapping'; results.push(r); continue; }
          if (spec.prep && spec.prep !== lastPrep) { await spec.prep(page); lastPrep = spec.prep; }
          r.selector = spec.sel;
          const handles = await page.$$(spec.sel); const vis = [];
          for (const h of handles) { if (vis.length >= 3) break; if (await h.isVisible().catch(() => false)) vis.push(h); }
          r.found = handles.length; r.visible = vis.length;
          const m = vis.length ? await page.evaluate(MEASURE_FN, vis) : [];
          r.samples = m; const f = fieldOf(c);
          const vals = [...new Set(m.map((s) => s[f]))]; r.freshAll = vals; r.fresh = vals.join(', ') || null;
          r.match = vals.length > 0 && vals.every((v) => compare(c.field, c.value, v));
          // pixel cross-check for background claims and anything that does not match: scroll the element into view,
          // sample the centre pixel of a real screenshot, and keep crops of every sample that disagrees with the pack.
          if (vis.length && (f === 'bg' || !r.match)) {
            await vis[0].scrollIntoViewIfNeeded().catch(() => {}); await sleep(600);
            const b = (await page.evaluate(MEASURE_FN, [vis[0]]))[0].box;
            r.pixelCentre = b.w >= 2 && b.h >= 2 ? await pixel(page, { x: b.x, y: b.y, width: b.w, height: b.h }).catch((e) => 'err ' + e.message.slice(0, 40)) : 'too small';
            await vis[0].screenshot({ path: path.join(OUT, `claim${c.n}--${tag}--1.png`) }).catch(() => {});
            for (let i = 1; i < vis.length; i++) if (!compare(c.field, c.value, m[i][f])) {
              const parent = await vis[i].evaluateHandle((e) => e.parentElement);
              await parent.asElement().scrollIntoViewIfNeeded().catch(() => {}); await sleep(400);
              await parent.asElement().screenshot({ path: path.join(OUT, `claim${c.n}--${tag}--${i + 1}-parent.png`) }).catch(() => {});
            }
          }
          results.push(r); continue;
        }
        r.match = compare(c.field, c.value, r.fresh); results.push(r);
      }
      await page.close();
    }
    if (blocked.size) log(`  blocked hosts (${key}):`, [...blocked].slice(0, 12).join(' '));
    await ctx.close();
  }
} finally { await browser.close(); }

results.sort((a, b) => a.n - b.n);
fs.writeFileSync(path.join(OUT, 'results.json'), JSON.stringify({ seed: picks.seed, measured: new Date().toISOString(), loads, ignoreTLS, results }, null, 1));
console.log(`\nseed ${picks.seed}; page loads ${loads}; ignoreHTTPSErrors ${ignoreTLS}`);
for (const r of results) console.log(`${String(r.n).padStart(2)}. ${r.match ? 'MATCH   ' : 'MISMATCH'} ${r.id} | ${r.page} @${r.viewport} ${r.theme} | ${r.selector} | pack ${r.pack} | fresh ${r.fresh}${r.visible != null ? ` (visible ${r.visible}/${r.found})` : ''}${r.pixelCentre ? ` | px ${r.pixelCentre}` : ''}`);
console.log(`matched ${results.filter((r) => r.match).length}/${results.length}`);
