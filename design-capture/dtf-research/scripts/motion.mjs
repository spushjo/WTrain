// Motion capture: CDP screencast frames (timestamped) during each action + document.getAnimations() sampling,
// which reports the real duration/easing/delay of every CSS transition/animation that ran.
// Usage: node motion.mjs [item,item] ; output raw/motion/<item>.json and SCRATCH/motion/<item>/*.jpg
import fs from 'node:fs';
import path from 'node:path';
import { launch, newContext, goto, sleep, SCRATCH, writeJSON } from './lib.mjs';
import { LONGREAD } from './pages.config.mjs';

const anims = (page) => page.evaluate(() => document.getAnimations().map((a) => { const e = a.effect; const t = e?.getTiming?.() || {}; const tg = e?.target; const kf = e?.getKeyframes?.() || [];
  return { type: a.constructor.name, name: a.animationName || a.transitionProperty || a.id || '', target: tg ? (tg.tagName ? tg.tagName.toLowerCase() + '.' + [...tg.classList].slice(0, 3).join('.') : String(tg)) + (e.pseudoElement || '') : null,
    duration: t.duration, delay: t.delay, easing: t.easing, iterations: t.iterations, direction: t.direction, fill: t.fill, playState: a.playState,
    keyframes: kf.slice(0, 4).map((k) => Object.fromEntries(Object.entries(k).filter(([kk]) => !['computedOffset', 'composite'].includes(kk)).map(([kk, v]) => [kk, String(v).slice(0, 80)]))) }; }));

async function wheel(page, dy, steps = 10, pause = 60) { for (let i = 0; i < steps; i++) { await page.mouse.wheel(0, dy / steps); await sleep(pause); } }
async function hoverEl(page, sel) { const h = await page.$(sel); await h.scrollIntoViewIfNeeded().catch(() => {}); const b = await h.boundingBox(); await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2, { steps: 4 }); }
const away = (page) => page.mouse.move(5, 300, { steps: 4 });

export const MOTION = {
  'hover-nav': { url: '/', action: async (p) => { for (const s of ['/new', '/my', '/clips']) { await hoverEl(p, `.aside--left a[href="${s}"]`); await sleep(500); } await away(p); await sleep(500); } },
  'hover-button': { url: '/', action: async (p) => { for (const s of ['.header__right .button--type-secondary', '.header__right .button--type-primary', '.quick-search-button']) { await hoverEl(p, s); await sleep(600); await away(p); await sleep(400); } } },
  'hover-card': { url: '/', prep: async (p) => { await p.evaluate(() => scrollTo(0, 420)); await sleep(800); }, action: async (p) => { for (const s of ['.content--short', '.content--short .content-title a', '.content--short .reaction-item', '.content--short .content-footer .content-footer-button', '.content--short .andropov-image--zoom']) { await hoverEl(p, s); await sleep(600); } await away(p); await sleep(400); } },
  'show-more-post': { url: '/', action: async (p) => { const b = await p.$('.content__read-more .link-button'); await b.scrollIntoViewIfNeeded(); await sleep(400); await b.click(); await sleep(2500); } },
  'show-more-headlines': { url: '/', action: async (p) => { await sleep(300); await p.click('.news-widget__show-more'); await sleep(2500); } },
  'nav-group-collapse': { url: '/', action: async (p) => { const h = p.locator('.aside--left button.MaoZbL6q').first(); await h.click(); await sleep(1200); await h.click(); await sleep(1200); } },
  'dropdown-open-close': { url: '/', action: async (p, rec) => { await p.click('.feed-sorting .dropdown__label'); await sleep(1200); await p.keyboard.press('Escape'); await sleep(700);
    rec.escapeClosed = !(await p.locator('.popover').first().isVisible().catch(() => false)); if (!rec.escapeClosed) { await p.mouse.click(1300, 700); await sleep(1000); rec.closedBy = 'click outside'; } } },
  'signin-modal-open-close': { url: '/', action: async (p, rec) => { await p.click('.header__right .button--type-primary'); await sleep(1500); await p.keyboard.press('Escape'); await sleep(700);
    rec.escapeClosed = !(await p.locator('.modal-window').first().isVisible().catch(() => false)); if (!rec.escapeClosed) { await p.click('.modal-window__close'); await sleep(1200); rec.closedBy = 'close button'; } } },
  'search-open': { url: '/', action: async (p) => { await p.click('.quick-search-button'); await sleep(700); await p.keyboard.type('Elden Ring', { delay: 70 }); await sleep(2200); await p.keyboard.press('Escape'); await sleep(900); } },
  'image-lightbox': { url: '/', action: async (p) => { const i = await p.$('.content--short .andropov-image--zoom'); await i.scrollIntoViewIfNeeded(); await sleep(300); await i.click(); await sleep(1800); await p.keyboard.press('Escape'); await sleep(1300); } },
  'header-scroll': { url: '/', width: 390, action: async (p) => { await wheel(p, 900, 12, 70); await sleep(900); await wheel(p, -400, 8, 70); await sleep(900); await wheel(p, 600, 8, 70); await sleep(700); } },
  'header-scroll@1440': { item: 'header-scroll', url: '/', action: async (p) => { await wheel(p, 900, 12, 70); await sleep(900); await wheel(p, -400, 8, 70); await sleep(900); } },
  'bottombar-scroll': { url: LONGREAD, width: 390, action: async (p) => { await wheel(p, 1200, 12, 70); await sleep(1000); await wheel(p, -500, 8, 70); await sleep(1000); } },
  'infinite-scroll': { url: '/', prep: async (p) => { await p.evaluate(() => scrollTo(0, document.documentElement.scrollHeight - 2600)); await sleep(1500); }, action: async (p) => { await wheel(p, 2400, 16, 80); await sleep(3500); } },
  'action-pill-appear': { url: LONGREAD, action: async (p) => { await wheel(p, 1600, 16, 80); await sleep(1200); await wheel(p, -1500, 12, 80); await sleep(1200); } },
  'action-pill-appear@390': { item: 'action-pill-appear', url: LONGREAD, width: 390, action: async (p) => { await wheel(p, 1600, 16, 80); await sleep(1200); await wheel(p, -1500, 12, 80); await sleep(1200); } },
  'theme-switch': { url: '/settings/appearance', action: async (p) => { await p.click('.radio:has-text("Тёмная")'); await sleep(1500); await p.click('.radio:has-text("Светлая")'); await sleep(1500); await p.click('.radio:has-text("Системная")'); await sleep(800); } },
  'tabbar-press@390': { item: 'hover-button', url: '/', width: 390, action: async (p) => { const t = p.locator('.tabbar__item').nth(1); const b = await t.boundingBox(); await p.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await p.mouse.down(); await sleep(250); await p.mouse.move(5, 400); await p.mouse.up(); await sleep(800); } },
  'theme-tile-select': { item: 'theme-switch', url: '/settings/appearance', action: async (p) => { await hoverEl(p, 'button:has([data-theme-preview="contrast"])'); await sleep(700); await away(p); await sleep(500); } },
};

const only = process.argv[2] ? process.argv[2].split(',') : Object.keys(MOTION);
const b = await launch();
for (const key of only) {
  const m = MOTION[key]; const width = m.width || 1440;
  const ctx = await newContext(b, { width, theme: 'light' }); const page = await ctx.newPage();
  const dir = path.join(SCRATCH, 'motion', key); fs.rmSync(dir, { recursive: true, force: true }); fs.mkdirSync(dir, { recursive: true });
  const rec = { key, item: m.item || key.split('@')[0], url: m.url, width, frames: [], samples: [] };
  try {
    await goto(page, m.url); if (m.prep) await m.prep(page); await page.mouse.move(5, 300); await sleep(500);
    const cdp = await ctx.newCDPSession(page); let n = 0; let t0 = null;
    cdp.on('Page.screencastFrame', async (f) => { const ts = f.metadata.timestamp; if (t0 === null) t0 = ts; const name = `f${String(n++).padStart(4, '0')}.jpg`; fs.writeFileSync(path.join(dir, name), Buffer.from(f.data, 'base64')); rec.frames.push({ name, t: +(ts - t0).toFixed(4) }); await cdp.send('Page.screencastFrameAck', { sessionId: f.sessionId }).catch(() => {}); });
    await cdp.send('Page.startScreencast', { format: 'jpeg', quality: 85, maxWidth: width, maxHeight: 2000, everyNthFrame: 1 });
    let sampling = true; const start = Date.now();
    rec.track = [];
    const track = () => page.evaluate(() => ({ y: Math.round(scrollY), els: ['.header', '.tabbar', '.content-footer--floating', '.feed-sorting'].map((sel) => { const e = document.querySelector(sel); if (!e) return null; const r = e.getBoundingClientRect(); const cs = getComputedStyle(e); return [sel, Math.round(r.top), cs.transform === 'none' ? '' : cs.transform, +(+cs.opacity).toFixed(2)]; }).filter(Boolean) }));
    const sampler = (async () => { const seen = new Set(); while (sampling) { const tr = await track().catch(() => null); if (tr) rec.track.push({ atMs: Date.now() - start, ...tr }); for (const a of await anims(page).catch(() => [])) { const k = a.type + a.name + a.target + a.duration; if (!seen.has(k)) { seen.add(k); rec.samples.push({ atMs: Date.now() - start, ...a }); } } await sleep(40); } })();
    await sleep(400); await m.action(page, rec); await sleep(300);
    sampling = false; await sampler; await cdp.send('Page.stopScreencast');
    rec.durationS = (Date.now() - start) / 1000;
  } catch (e) { rec.error = e.message.split('\n')[0]; console.log('ERR', key, rec.error); }
  writeJSON(`raw/motion/${key}.json`, rec); console.log('motion', key, 'frames', rec.frames.length, 'anims', rec.samples.length, rec.durationS);
  await ctx.close();
}
await b.close();
