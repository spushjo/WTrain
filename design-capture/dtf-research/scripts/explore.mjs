// Quick look at a page: status, height, and visible interactive elements near the top.
import { launch, newContext, goto } from './lib.mjs';
const [url, w = '1440'] = process.argv.slice(2);
const b = await launch(); const ctx = await newContext(b, { width: +w }); const p = await ctx.newPage();
const res = await goto(p, url);
const info = await p.evaluate(() => ({ title: document.title, h: document.documentElement.scrollHeight,
  els: [...document.querySelectorAll('button, a, input, [role=tab], [role=button]')].filter((e) => { const r = e.getBoundingClientRect(); return r.width && r.height && r.y < 1400; }).slice(0, 80).map((e) => `${e.tagName.toLowerCase()}.${(e.getAttribute('class') || '').split(' ').slice(0, 3).join('.')} "${(e.innerText || e.getAttribute('aria-label') || e.placeholder || '').trim().slice(0, 30)}" ${Math.round(e.getBoundingClientRect().x)},${Math.round(e.getBoundingClientRect().y)}`) }));
console.log(res?.status(), info.title, info.h); console.log(info.els.join('\n'));
await b.close();
