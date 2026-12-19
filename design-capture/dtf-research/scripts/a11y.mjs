// Accessibility survey: (1) target sizes of interactive elements at 390 and 360 (mobile context),
// (2) a Tab walk on the home page at 1440 recording each focus indicator, (3) skip link / landmarks / lang,
// (4) reduced-motion: whether modal animation is removed. Writes raw/a11y.json.
import { launch, newContext, goto, sleep, writeJSON } from './lib.mjs';
import { LONGREAD, COMMENTS } from './pages.config.mjs';
const b = await launch(); const out = { targets: [], tabWalk: [], structure: {}, reducedMotion: {} };
const INTERACTIVE = 'a[href], button, input, select, textarea, [role=button], [role=tab], [tabindex]:not([tabindex="-1"])';
for (const width of [390, 360]) for (const url of ['/', LONGREAD, COMMENTS, '/settings/appearance']) {
  const ctx = await newContext(b, { width }); const p = await ctx.newPage(); await goto(p, url); await sleep(1000);
  const rows = await p.evaluate((sel) => [...document.querySelectorAll(sel)].map((e) => { const r = e.getBoundingClientRect(); if (!r.width || !r.height || r.y > 3 * innerHeight) return null; const cs = getComputedStyle(e); if (cs.visibility === 'hidden') return null;
    const host = e.closest('[class]:not(svg)'); return { tag: e.tagName.toLowerCase(), cls: (e.getAttribute('class') || '').split(' ').slice(0, 2).join('.'), host: host?.className?.toString().split(' ')[0], label: (e.innerText || e.getAttribute('aria-label') || '').trim().slice(0, 30), w: +r.width.toFixed(1), h: +r.height.toFixed(1), ariaLabel: e.getAttribute('aria-label') }; }).filter(Boolean), INTERACTIVE);
  for (const r of rows) out.targets.push({ width, url, ...r });
  if (width === 390 && url === '/') out.structure = await p.evaluate(() => ({ lang: document.documentElement.lang, landmarks: { header: document.querySelectorAll('header, [role=banner]').length, nav: document.querySelectorAll('nav, [role=navigation]').length, main: document.querySelectorAll('main, [role=main]').length }, h1: document.querySelectorAll('h1').length, skipLink: !!document.querySelector('a[href="#main"], a[href^="#content"], [class*="skip"]'), imgsNoAlt: [...document.querySelectorAll('img')].filter((i) => !i.hasAttribute('alt')).length, imgs: document.querySelectorAll('img').length, iconButtonsNoName: [...document.querySelectorAll('button, a[href]')].filter((e) => !(e.innerText || '').trim() && !e.getAttribute('aria-label') && !e.getAttribute('title') && !e.querySelector('img[alt]:not([alt=""])')).length, viewportMeta: document.querySelector('meta[name=viewport]')?.content }));
  await ctx.close();
}
{ // Tab walk at 1440
  const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage(); await goto(p, '/'); await sleep(1000);
  for (let i = 0; i < 45; i++) { await p.keyboard.press('Tab'); await sleep(120);
    out.tabWalk.push(await p.evaluate(() => { const e = document.activeElement; if (!e || e === document.body) return null; const cs = getComputedStyle(e); const r = e.getBoundingClientRect();
      return { tag: e.tagName.toLowerCase(), cls: (e.getAttribute('class') || '').split(' ').slice(0, 2).join('.'), label: (e.innerText || e.getAttribute('aria-label') || '').trim().slice(0, 30), fv: e.matches(':focus-visible'), outline: `${cs.outlineStyle} ${cs.outlineWidth} ${cs.outlineColor} offset ${cs.outlineOffset}`, shadow: cs.boxShadow, bg: cs.backgroundColor, w: Math.round(r.width), h: Math.round(r.height), inView: r.y >= 0 && r.bottom <= innerHeight }; })); }
  await ctx.close();
}
{ // reduced motion
  for (const rm of ['no-preference', 'reduce']) { const ctx = await newContext(b, { width: 1440, reducedMotion: rm }); const p = await ctx.newPage(); await goto(p, '/');
    await p.click('.header__right .button--type-primary'); await sleep(60);
    out.reducedMotion[rm] = await p.evaluate(() => document.getAnimations().map((a) => ({ name: a.animationName || a.transitionProperty, target: a.effect?.target?.className?.toString().slice(0, 40), dur: a.effect?.getTiming().duration })));
    await ctx.close(); }
}
await b.close();
writeJSON('raw/a11y.json', out);
const small = out.targets.filter((t) => t.w < 24 || t.h < 24), mid = out.targets.filter((t) => (t.w < 44 || t.h < 44) && !(t.w < 24 || t.h < 24));
console.log('targets', out.targets.length, '<24px', small.length, '24-44px', mid.length); console.log(JSON.stringify(out.structure)); console.log('tab', out.tabWalk.filter(Boolean).map((t) => t.cls + ':' + t.outline + (t.fv ? '' : ' (not fv)')).slice(0, 12).join('\n'));
console.log('rm', JSON.stringify(out.reducedMotion).slice(0, 600));
