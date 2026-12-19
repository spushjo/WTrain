// Open search, dump the focused input's ancestors and the popup; then dump settings radios and tiles.
import { launch, newContext, goto, sleep } from './lib.mjs';
const b = await launch(); const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage();
const anc = () => p.evaluate(() => { const out = []; let e = document.activeElement; while (e && e !== document.body) { const r = e.getBoundingClientRect(); out.push(`${e.tagName.toLowerCase()}.${[...e.classList].join('.')} ${Math.round(r.x)},${Math.round(r.y)} ${Math.round(r.width)}x${Math.round(r.height)}`); e = e.parentElement; } return out; });
await goto(p, '/');
await p.click('.quick-search-button'); await sleep(1200);
console.log('SEARCH active ancestors:\n' + (await anc()).join('\n'));
await p.keyboard.type('Elden Ring', { delay: 50 }); await sleep(2500);
console.log(await p.evaluate(() => [...document.querySelectorAll('body *')].filter((e) => { const r = e.getBoundingClientRect(); return r.y < 400 && r.y > 50 && r.x > 340 && r.x < 1000 && r.width > 200 && getComputedStyle(e).position !== 'static'; }).map((e) => `${getComputedStyle(e).position} ${e.tagName.toLowerCase()}.${[...e.classList].join('.')} ${Math.round(e.getBoundingClientRect().width)}x${Math.round(e.getBoundingClientRect().height)}`).join('\n')));
console.log(await p.evaluate(() => [...document.querySelectorAll('[class*="search"]')].map((e) => `${e.tagName.toLowerCase()}.${[...e.classList].join('.')} ${Math.round(e.getBoundingClientRect().x)},${Math.round(e.getBoundingClientRect().y)} ${Math.round(e.getBoundingClientRect().width)}x${Math.round(e.getBoundingClientRect().height)}`).slice(0, 40).join('\n')));
await goto(p, '/settings/appearance');
console.log(await p.evaluate(() => { const v = document.querySelector('.view'); const out = []; const walk = (el, d) => { if (d > 7) return; const r = el.getBoundingClientRect(); if (r.width && r.height) out.push(`${'  '.repeat(d)}${el.tagName.toLowerCase()}.${[...el.classList].join('.')}${el.dataset.themePreview ? '[preview=' + el.dataset.themePreview + ']' : ''} ${Math.round(r.x)},${Math.round(r.y)} ${Math.round(r.width)}x${Math.round(r.height)} "${[...el.childNodes].filter((n) => n.nodeType === 3).map((n) => n.textContent.trim()).join('').slice(0, 30)}"`); for (const c of el.children) if (c.tagName !== 'svg') walk(c, d + 1); }; walk(v, 0); return out.slice(0, 90).join('\n'); }));
await b.close();
