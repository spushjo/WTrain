// Print the subtree of each root selector: tag.classes box text, depth-limited. Usage: node tree.mjs <url> <width> <depth> sel1 sel2 ...
import { launch, newContext, goto, sleep } from './lib.mjs';
const [url, w, depth, ...sels] = process.argv.slice(2);
const b = await launch(); const ctx = await newContext(b, { width: +w }); const p = await ctx.newPage();
await goto(p, url);
if (process.env.SCROLL) { await p.evaluate((y) => scrollTo(0, y), +process.env.SCROLL); await sleep(1500); }
for (const s of sels) {
  const out = await p.evaluate(({ s, depth }) => {
    const root = document.querySelector(s); if (!root) return s + ': NOT FOUND';
    const lines = [];
    const walk = (el, d) => { const r = el.getBoundingClientRect(); const t = [...el.childNodes].filter((n) => n.nodeType === 3).map((n) => n.textContent.trim()).join(' ').slice(0, 30);
      lines.push(`${'  '.repeat(d)}${el.tagName.toLowerCase()}.${[...el.classList].join('.')}${el.getAttribute('role') ? '[role=' + el.getAttribute('role') + ']' : ''}${el.getAttribute('aria-label') ? '[aria-label=' + el.getAttribute('aria-label') + ']' : ''} ${Math.round(r.x)},${Math.round(r.y + scrollY)} ${Math.round(r.width)}x${Math.round(r.height)}${t ? ' "' + t + '"' : ''}`);
      if (d < depth) for (const c of el.children) if (c.tagName !== 'svg' && c.tagName !== 'path') walk(c, d + 1); };
    walk(root, 0); return lines.slice(0, 120).join('\n');
  }, { s, depth: +depth });
  console.log('#### ' + s + '\n' + out);
}
await b.close();
