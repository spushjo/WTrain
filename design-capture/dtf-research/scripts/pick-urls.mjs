// Inspect candidate posts: block types, comment count, length. Prints a table to choose page URLs.
import { launch, newContext, goto } from './lib.mjs';
const urls = process.argv.slice(2);
const b = await launch(); const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage();
for (const u of urls) {
  try {
    const res = await goto(p, u);
    const info = await p.evaluate(() => {
      const c = {}; for (const el of document.querySelectorAll('[class*="block-"]')) for (const k of el.classList) if (/^block-[a-z-]+$/.test(k)) c[k] = (c[k] || 0) + 1;
      const cc = document.querySelector('.comments-counter, [class*="comments__title"], [class*="comments-header"]');
      return { h: document.documentElement.scrollHeight, blocks: c, comments: cc ? cc.innerText.trim().slice(0, 40) : null, title: document.title.slice(0, 70), commentItems: document.querySelectorAll('.comment, [class*="comment-item"]').length };
    });
    console.log(res?.status(), u, JSON.stringify(info));
  } catch (e) { console.log('ERR', u, e.message.split('\n')[0]); }
}
await b.close();
