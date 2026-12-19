// Usage: node capture-components.mjs [ids comma-separated] [--themes light,dark]
import { launch, sleep } from './lib.mjs';
import { COMPONENTS } from './components.config.mjs';
const only = process.argv[2] && !process.argv[2].startsWith('--') ? process.argv[2].split(',') : null;
const ti = process.argv.indexOf('--themes'); const themes = ti > 0 ? process.argv[ti + 1].split(',') : ['light', 'dark'];
const { runComponent } = await import('./components.engine.mjs');
const b = await launch();
for (const spec of COMPONENTS) { const id = spec.id || spec.name; if (only && !only.includes(id) && !only.includes(spec.name)) continue; for (const t of themes) await runComponent(b, spec, t); }
await b.close();
