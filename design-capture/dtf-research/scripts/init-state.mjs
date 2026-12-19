// Builds research-state.json: every page x viewport x theme, component x state, motion item.
// Never overwrites an existing entry's status, so it is safe to re-run.
import fs from 'node:fs';
import path from 'node:path';
const dir = path.resolve(path.dirname(new URL(import.meta.url).pathname), '..');
const file = path.join(dir, 'research-state.json');
const prev = fs.existsSync(file) ? JSON.parse(fs.readFileSync(file, 'utf8')) : null;
const old = new Map();
if (prev) for (const g of ['pages', 'components', 'motion', 'other']) for (const e of prev[g] || []) old.set(e.id, e);

const pages = ['home-popular', 'new', 'longread', 'news', 'comments-expanded', 'topic-games', 'profile', 'discovery', 'settings-appearance', 'search', 'signin-modal', '404'];
const viewports = [1920, 1440, 1280, 1024, 768, 390, 360];
const themes = ['light', 'dark'];
const components = ['header', 'nav-item', 'feed-tabs', 'headline-card', 'post-card', 'right-rail-widget', 'article-typography', 'action-pill', 'comments', 'avatar-badge', 'tooltip-popover', 'dropdown', 'modal', 'toast', 'cookie-banner', 'settings-radio', 'theme-tiles', 'search', 'mobile-tabbar', 'mobile-tabs', 'skeleton-loader'];
const states = ['default', 'hover', 'focus-visible', 'pressed', 'selected', 'disabled', 'loading'];
const motion = ['hover-nav', 'hover-button', 'hover-card', 'show-more-post', 'show-more-headlines', 'nav-group-collapse', 'dropdown-open-close', 'signin-modal-open-close', 'search-open', 'image-lightbox', 'header-scroll', 'bottombar-scroll', 'infinite-scroll', 'action-pill-appear', 'theme-switch', 'stylesheet-transitions', 'stylesheet-keyframes'];
const other = ['tokens-raw', 'design-tokens', 'scales', 'layout', 'icons', 'accessibility', 'contact-sheets', 'readme', 'gaps', 'index', 'verification'];

const keep = (e) => ({ ...e, ...(old.has(e.id) ? { status: old.get(e.id).status, note: old.get(e.id).note } : {}) });
const state = {
  updated: new Date().toISOString(),
  legend: 'status: todo | done | blocked (blocked needs a note with the reason)',
  pages: pages.flatMap((p) => viewports.flatMap((v) => themes.map((t) => keep({ id: `page:${p}:${v}:${t}`, page: p, viewport: v, theme: t, status: 'todo', note: '' })))),
  components: components.flatMap((c) => states.map((s) => keep({ id: `comp:${c}:${s}`, component: c, state: s, status: 'todo', note: '' }))),
  motion: motion.map((m) => keep({ id: `motion:${m}`, item: m, status: 'todo', note: '' })),
  other: other.map((o) => keep({ id: `doc:${o}`, item: o, status: 'todo', note: '' })),
};
fs.writeFileSync(file, JSON.stringify(state, null, 1));
const all = [...state.pages, ...state.components, ...state.motion, ...state.other];
const c = all.reduce((a, e) => ((a[e.status] = (a[e.status] || 0) + 1), a), {});
console.log(all.length, 'items', c);
