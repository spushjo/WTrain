// Smoke test: load one page, report status, title, hosts contacted.
import { launch, newContext, goto, hostLog } from './lib.mjs';
const b = await launch(); const ctx = await newContext(b, { width: 1440 }); const p = await ctx.newPage();
const log = hostLog(); log.attach(p);
const url = process.argv[2] || '/';
const res = await goto(p, url).catch((e) => ({ status: () => 'ERR ' + e.message.split('\n')[0] }));
console.log('status', res?.status?.(), 'title', await p.title().catch(() => ''));
console.log(JSON.stringify(log.dump(), null, 1));
await b.close();
