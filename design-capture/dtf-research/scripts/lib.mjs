// Shared Playwright helpers for the dtf.ru research pack.
// Polite by design: one page at a time per session, 1-2 s pause between loads,
// logged out, no form submissions. Saves no fonts, icons or images as assets.
import { createRequire } from 'node:module';
const require = createRequire(import.meta.url);
let chromium;
try { ({ chromium } = require('playwright')); } catch { ({ chromium } = require('/opt/node-tools/node_modules/playwright')); }
import fs from 'node:fs';
import path from 'node:path';

export const ROOT = path.resolve(path.dirname(new URL(import.meta.url).pathname), '..');
export const SCRATCH = process.env.DTF_SCRATCH || '/tmp/claude-0/s/187685551222/scratchpad/dtf';
export const BASE = 'https://dtf.ru';
export const VIEWPORTS = [1920, 1440, 1280, 1024, 768, 390, 360];
export const THEMES = ['light', 'dark'];
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
export const pace = () => sleep(1000 + Math.random() * 1000);
fs.mkdirSync(SCRATCH, { recursive: true });

export const STYLE_PROPS = [
  'display', 'position', 'top', 'bottom', 'zIndex', 'boxSizing',
  'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft',
  'marginTop', 'marginRight', 'marginBottom', 'marginLeft', 'gap', 'rowGap', 'columnGap',
  'borderTopWidth', 'borderTopStyle', 'borderTopColor', 'borderBottomWidth', 'borderBottomColor',
  'borderLeftWidth', 'borderRightWidth',
  'borderTopLeftRadius', 'borderTopRightRadius', 'borderBottomRightRadius', 'borderBottomLeftRadius',
  'backgroundColor', 'backgroundImage', 'color',
  'fontFamily', 'fontSize', 'fontWeight', 'lineHeight', 'letterSpacing', 'textTransform', 'fontFeatureSettings', 'fontVariantNumeric',
  'boxShadow', 'opacity', 'backdropFilter', 'transition', 'transform', 'cursor',
  'outlineColor', 'outlineStyle', 'outlineWidth', 'outlineOffset',
  'maxWidth', 'gridTemplateColumns', 'flexDirection', 'justifyContent', 'alignItems',
  'textDecorationLine', 'textDecorationColor', 'textUnderlineOffset', 'textDecorationThickness',
  'fill', 'stroke', 'strokeWidth', 'strokeLinecap', 'strokeLinejoin',
];

export function hostLog() {
  const hosts = new Map();
  return {
    attach(page) {
      page.on('request', (r) => { try { const h = new URL(r.url()).host; hosts.set(h, (hosts.get(h) || 0) + 1); } catch {} });
      page.on('requestfailed', (r) => { try { const h = new URL(r.url()).host; hosts.set('FAILED ' + h, (hosts.get('FAILED ' + h) || 0) + 1); } catch {} });
    },
    dump: () => Object.fromEntries([...hosts.entries()].sort((a, b) => b[1] - a[1])),
  };
}

export async function launch() {
  return chromium.launch({ proxy: process.env.HTTPS_PROXY ? { server: process.env.HTTPS_PROXY, bypass: 'localhost,127.0.0.1' } : undefined });
}

// Mobile widths (<=430) get a phone context (touch, mobile UA) because dtf serves a mobile layout by UA as well as width.
export async function newContext(browser, { width, theme = 'light', height, dsf = 1, reducedMotion = 'no-preference', video } = {}) {
  const mobile = width <= 430;
  const opts = {
    viewport: { width, height: height || (mobile ? 844 : 1000) },
    deviceScaleFactor: dsf,
    colorScheme: theme,
    reducedMotion,
    locale: 'ru-RU',
    timezoneId: 'Europe/Moscow',
    isMobile: mobile,
    hasTouch: mobile,
    userAgent: mobile
      ? 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1'
      : 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36',
  };
  if (video) opts.recordVideo = { dir: video, size: opts.viewport };
  const ctx = await browser.newContext(opts);
  // Analytics and ad hosts are refused by the network policy anyway; abort them early.
  // Only dtf's own hosts and Google Fonts are allowed by this session's network policy; abort the rest
  // (analytics, ads, error tracker, websocket, third-party embeds) instead of letting them fail through the proxy.
  const ALLOWED = /^(dtf\.ru|api\.dtf\.ru|leonardo\.osnova\.io|fonts\.googleapis\.com|fonts\.gstatic\.com)$/;
  await ctx.route((u) => /^https?:/.test(u.protocol) && !ALLOWED.test(u.hostname), (r) => r.abort());
  return ctx;
}

export async function goto(page, url, { wait = 'load', timeout = 45000 } = {}) {
  await pace();
  const full = /^(https?|data):/.test(url) ? url : BASE + url;
  const res = await page.goto(full, { waitUntil: 'domcontentloaded', timeout });
  try { await page.waitForLoadState(wait, { timeout: 12000 }); } catch {}
  await sleep(1200);
  if (full.includes('dtf.ru')) {
    // The main stylesheet occasionally fails through the proxy; detect an unstyled page and reload once.
    const styled = () => page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--layout-max-width').trim() !== '').catch(() => false);
    if (!(await styled())) {
      await sleep(2000);
      await page.reload({ waitUntil: 'domcontentloaded', timeout }).catch(() => {});
      try { await page.waitForLoadState(wait, { timeout: 12000 }); } catch {}
  await sleep(1200);
      if (!(await styled())) throw new Error('UNSTYLED ' + full);
    }
    // The 1.5 MB app bundle is occasionally aborted through the proxy; then the SPA never hydrates
    // (no body.app-loaded, header buttons missing). Wait for hydration and reload once if needed.
    const hydrated = () => page.waitForSelector('body.app-loaded', { timeout: 10000 }).then(() => true).catch(() => false);
    if (!(await hydrated())) {
      await sleep(2000); await page.reload({ waitUntil: 'domcontentloaded', timeout }).catch(() => {});
      if (!(await hydrated())) throw new Error('NOT HYDRATED ' + full);
    }
  }
  await sleep(800);
  return res;
}

// Dismiss the cookie banner without accepting tracking if a reject/close exists; otherwise leave it.
export async function closeCookie(page) {
  for (const sel of ['button:has-text("Отклонить")', 'button:has-text("Понятно")', 'button:has-text("Закрыть")', '[class*="cookie"] button']) {
    const b = page.locator(sel).first();
    if (await b.isVisible().catch(() => false)) { await b.click().catch(() => {}); await sleep(400); return sel; }
  }
  return null;
}

// Computed styles + box for the first n matches of a selector.
export async function probe(page, selector, n = 3) {
  return page.evaluate(({ selector, n, props }) => {
    const els = [...document.querySelectorAll(selector)].filter((e) => { const r = e.getBoundingClientRect(); return r.width > 0 && r.height > 0; }).slice(0, n);
    return els.map((el) => {
      const cs = getComputedStyle(el); const r = el.getBoundingClientRect();
      const o = { selector, tag: el.tagName.toLowerCase(), cls: (el.getAttribute('class') || '').slice(0, 160), text: (el.innerText || '').trim().slice(0, 60), box: { x: Math.round(r.x), y: Math.round(r.y + scrollY), w: +r.width.toFixed(2), h: +r.height.toFixed(2) } };
      for (const p of props) { const v = cs[p]; if (v !== undefined && v !== '' ) o[p] = v; }
      return o;
    });
  }, { selector, n, props: STYLE_PROPS });
}

export async function probeHandle(handle) {
  return handle.evaluate((el, props) => {
    const cs = getComputedStyle(el); const r = el.getBoundingClientRect();
    const o = { tag: el.tagName.toLowerCase(), cls: (el.getAttribute('class') || '').slice(0, 160), text: (el.innerText || '').trim().slice(0, 60), box: { x: Math.round(r.x), y: Math.round(r.y), w: +r.width.toFixed(2), h: +r.height.toFixed(2) } };
    for (const p of props) o[p] = cs[p];
    return o;
  }, STYLE_PROPS);
}

export function writeJSON(rel, data) {
  const f = path.join(ROOT, rel); fs.mkdirSync(path.dirname(f), { recursive: true });
  fs.writeFileSync(f, JSON.stringify(data, null, 1)); return f;
}

// Update research-state.json entries by id.
export function setState(id, status, note = '') {
  const f = path.join(ROOT, 'research-state.json');
  const s = JSON.parse(fs.readFileSync(f, 'utf8'));
  for (const g of ['pages', 'components', 'motion', 'other']) for (const e of s[g]) if (e.id === id) { e.status = status; if (note) e.note = note; }
  s.updated = new Date().toISOString();
  fs.writeFileSync(f, JSON.stringify(s, null, 1));
}
