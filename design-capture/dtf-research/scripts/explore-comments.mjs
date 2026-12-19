import { launch, newContext, goto, sleep } from './lib.mjs';
const b = await launch(); const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage();
await goto(p, process.argv[2]);
await p.evaluate(() => document.querySelector('#comments, .comments, [class*="comments"]')?.scrollIntoView());
await sleep(2500);
const info = await p.evaluate(() => {
  const root = document.querySelector('.comments') || document.querySelector('[class*="comments"]');
  const cls = {}; for (const el of (root || document).querySelectorAll('[class]')) for (const c of el.classList) cls[c] = (cls[c] || 0) + 1;
  const btns = [...(root || document).querySelectorAll('button, [role=button]')].map((b) => `${(b.getAttribute('class') || '').slice(0, 60)} "${b.innerText.trim().slice(0, 40)}"`);
  const r = root?.getBoundingClientRect();
  return { root: root?.className, top: r && r.y + scrollY, h: r?.height, cls: Object.entries(cls).sort((a, b) => b[1] - a[1]).slice(0, 80), btns: [...new Set(btns)].slice(0, 40) };
});
console.log(JSON.stringify(info, null, 1));
await b.close();
