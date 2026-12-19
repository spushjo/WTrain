import { launch, newContext, goto, sleep } from './lib.mjs';
import { COMMENTS } from './pages.config.mjs';
const b = await launch(); const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage();
await goto(p, COMMENTS);
const count = () => p.evaluate(() => ({ items: document.querySelectorAll('.comment-tree-item').length, exp: [...document.querySelectorAll('.comments-limit__expand, .comment-tree-item__expand')].map((e) => e.className.split(' ').pop() + ':' + e.innerText.trim() + ':' + e.tagName) }));
await p.locator('.comments').scrollIntoViewIfNeeded(); await sleep(1500);
console.log('before', await count());
for (let i = 0; i < 8; i++) {
  const b2 = p.locator('.comments-limit__expand').first();
  if (await b2.isVisible().catch(() => false)) { await b2.click(); await sleep(1500); console.log('limit click', await count()); continue; }
  const e = p.locator('.comment-tree-item__expand:visible').first();
  if (await e.count()) { const t = await e.innerText(); await e.click(); await sleep(1500); console.log('expand click', JSON.stringify(t), await count()); }
}
const html = await p.evaluate(() => document.querySelector('.comment-tree-item__expand')?.outerHTML.slice(0, 400));
console.log(html);
await b.close();
