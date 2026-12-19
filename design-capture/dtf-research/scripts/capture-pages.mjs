// Full-page screenshots for every page x viewport x theme, plus layout boxes (light only) and style inventories.
// Usage: node capture-pages.mjs [--pages a,b] [--vps 1440,390] [--themes light,dark] [--force]
// PNGs go to SCRATCH/png; convert.py turns them into WebP in pages/.
import fs from 'node:fs';
import path from 'node:path';
import { launch, newContext, goto, sleep, SCRATCH, ROOT, VIEWPORTS, THEMES, setState, writeJSON } from './lib.mjs';
import { PAGES } from './pages.config.mjs';
const arg = (k, d) => { const i = process.argv.indexOf('--' + k); return i > 0 ? process.argv[i + 1].split(',') : d; };
const pages = arg('pages', Object.keys(PAGES)); const vps = arg('vps', VIEWPORTS).map(Number); const themes = arg('themes', THEMES);
const force = process.argv.includes('--force');
const inventoryFn = fs.readFileSync(path.join(ROOT, 'scripts/inventory.js'), 'utf8');
const state = JSON.parse(fs.readFileSync(path.join(ROOT, 'research-state.json'), 'utf8'));
const done = new Set(state.pages.filter((e) => e.status === 'done').map((e) => e.id));
const png = path.join(SCRATCH, 'png'); fs.mkdirSync(png, { recursive: true });
const MAX_SCREENS = 8;

async function layoutBoxes(page) {
  return page.evaluate(() => {
    const pick = { header: '.bar--top', headerInner: '.header__layout', layout: '.layout', asideLeft: '.aside--left', view: '.view', asideRight: '.aside--right', tabbar: '.bar--bottom', tabbarInner: '.tabbar', feedTabs: '.feed-sorting', content: '.content, .content-list__item', cookie: '.cookie-consent-banner', scrollTop: '.scroll-to-top' };
    const o = { scrollW: document.documentElement.scrollWidth, clientW: document.documentElement.clientWidth, docH: document.documentElement.scrollHeight, rootStyle: document.documentElement.getAttribute('style'), layoutAttr: document.documentElement.dataset.layout };
    for (const [k, s] of Object.entries(pick)) { const el = document.querySelector(s); if (!el) { o[k] = null; continue; } const r = el.getBoundingClientRect(); const cs = getComputedStyle(el); o[k] = { x: +r.x.toFixed(1), y: +(r.y + scrollY).toFixed(1), w: +r.width.toFixed(1), h: +r.height.toFixed(1), position: cs.position, top: cs.top, bottom: cs.bottom, display: cs.display, padL: cs.paddingLeft, padR: cs.paddingRight, gridCols: cs.gridTemplateColumns, gap: cs.columnGap, maxW: cs.maxWidth, z: cs.zIndex, bg: cs.backgroundColor, transform: cs.transform, backdrop: cs.backdropFilter }; }
    return o;
  });
}

const b = await launch();
for (const vp of vps) for (const theme of themes) {
  const todo = pages.filter((p) => force || !done.has(`page:${p}:${vp}:${theme}`)); if (!todo.length) continue;
  const ctx = await newContext(b, { width: vp, theme });
  for (const name of todo) {
    const id = `page:${name}:${vp}:${theme}`; const cfg = PAGES[name]; const page = await ctx.newPage();
    try {
      const res = await goto(page, cfg.url);
      const status = res?.status();
      const vh = page.viewportSize().height;
      if (!cfg.viewportOnly) { // walk down to trigger lazy media, then back up
        for (let y = 0; y < vh * MAX_SCREENS; y += Math.round(vh * 0.8)) { await page.evaluate((y) => scrollTo(0, y), y); await sleep(350); }
        await page.evaluate(() => scrollTo(0, 0)); await sleep(800);
      }
      if (cfg.action) await cfg.action(page);
      let clipY = 0;
      if (cfg.clipFrom) { clipY = await page.evaluate((s) => { const e = document.querySelector(s); return e ? Math.max(0, Math.round(e.getBoundingClientRect().y + scrollY - 120)) : 0; }, cfg.clipFrom); }
      if (!cfg.viewportOnly) { await page.evaluate(() => scrollTo(0, 0)); await sleep(600); }
      const remaining = await page.evaluate(() => [...document.querySelectorAll('.comments-limit__expand, .comment-tree-item__expand')].filter((e) => /^\d+\s+(ответ|комментари)/.test(e.innerText.trim())).length);
      const docH = await page.evaluate(() => document.documentElement.scrollHeight);
      const h = cfg.viewportOnly ? vh : Math.min(docH - clipY, vh * MAX_SCREENS);
      const file = path.join(png, `${name}--${vp}--${theme}.png`);
      if (cfg.tallViewport) { // virtualized lists render only inside the viewport: make the viewport as tall as the clip
        const vw = page.viewportSize(); await page.setViewportSize({ width: vw.width, height: h }); await page.evaluate((y) => scrollTo(0, y), clipY); await sleep(2500);
        await page.screenshot({ path: file }); await page.setViewportSize(vw);
      } else if (cfg.viewportOnly) await page.screenshot({ path: file });
      else await page.screenshot({ path: file, fullPage: true, clip: { x: 0, y: clipY, width: vp, height: h } });
      const inv = await page.evaluate(`(${inventoryFn})(${clipY + h})`);
      writeJSON(`raw/inventory/${name}--${vp}--${theme}.json`, { url: cfg.url, vp, theme, status, measuredHeight: h, inv });
      if (theme === 'light') writeJSON(`raw/layout/${name}--${vp}.json`, { url: cfg.url, vp, status, ...(await layoutBoxes(page)) });
      setState(id, 'done', `HTTP ${status}; ${cfg.viewportOnly ? 'viewport' : 'full page'} ${vp}x${h}${clipY ? ' from y=' + clipY : ''} of ${docH}${name === 'comments-expanded' ? '; expanders left ' + remaining : ''}`);
      console.log('ok', id, status, h, name === 'comments-expanded' ? 'expanders left ' + remaining : '');
    } catch (e) { console.log('FAIL', id, e.message.split('\n')[0]); setState(id, 'todo', 'last attempt failed: ' + e.message.split('\n')[0].slice(0, 120)); }
    await page.close();
  }
  await ctx.close();
}
await b.close();
