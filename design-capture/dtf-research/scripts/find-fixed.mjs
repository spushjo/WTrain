// List fixed/sticky elements and floating things after scrolling; plus block type samples on an article.
import { launch, newContext, goto, sleep } from './lib.mjs';
const [url, w, y = '3000'] = process.argv.slice(2);
const b = await launch(); const ctx = await newContext(b, { width: +w }); const p = await ctx.newPage();
await goto(p, url);
for (const yy of [0, +y]) {
  await p.evaluate((v) => scrollTo(0, v), yy); await sleep(1800);
  const r = await p.evaluate(() => [...document.querySelectorAll('body *')].filter((e) => { const cs = getComputedStyle(e); return (cs.position === 'fixed' || cs.position === 'sticky'); }).map((e) => { const r = e.getBoundingClientRect(); return `${getComputedStyle(e).position} ${e.tagName.toLowerCase()}.${[...e.classList].join('.')} ${Math.round(r.x)},${Math.round(r.y)} ${Math.round(r.width)}x${Math.round(r.height)} "${e.innerText.trim().replace(/\s+/g, ' ').slice(0, 40)}"`; }));
  console.log('--- scrollY', yy); console.log(r.join('\n'));
}
const blocks = await p.evaluate(() => { const o = {}; for (const e of document.querySelectorAll('.content__blocks > *, .content__blocks [class*="block-"]')) { const k = [...e.classList].find((c) => /^block-[a-z]+(--[a-z-]+)?$/.test(c)); if (k && !o[k]) { const r = e.getBoundingClientRect(); o[k] = `${e.tagName.toLowerCase()}.${[...e.classList].join('.')} y=${Math.round(r.y + scrollY)} ${Math.round(r.width)}x${Math.round(r.height)} "${e.innerText.trim().slice(0, 40)}"`; } } return o; });
console.log(JSON.stringify(blocks, null, 1));
await b.close();
