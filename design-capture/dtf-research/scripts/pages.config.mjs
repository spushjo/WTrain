// The pages in scope, with any interaction needed to reach the captured state. Read-only actions only.
import { sleep } from './lib.mjs';
export const LONGREAD = '/id573499/5480257-obzor-igr-luchshie-i-hudshie-iz-projdennyh-igr';
export const NEWS = '/gameindustry/5483169-valve-izmenila-pravila-festivaley-demoversiy-v-steam';
export const COMMENTS = '/games/5475500-igry-s-zimney-atmosferoy';
export const PROFILE = '/ravensd';
async function expandComments(page) {
  // Each expander is a toggle ("1 ответ" <-> "Свернуть"); click every collapsed one exactly once.
  await page.locator('.comments').scrollIntoViewIfNeeded().catch(() => {}); await sleep(1200);
  for (let i = 0; i < 40; i++) {
    const clicked = await page.evaluate(() => {
      const b = [...document.querySelectorAll('.comments-limit__expand, .comment-tree-item__expand')].find((e) => !e.dataset.wtClicked && /^\d+\s+(ответ|комментари)/.test(e.innerText.trim()));
      if (!b) return false; b.dataset.wtClicked = '1'; b.scrollIntoView({ block: 'center' }); b.click(); return true;
    });
    if (!clicked) break; await sleep(1300);
  }
}
export const PAGES = {
  'home-popular': { url: '/' },
  new: { url: '/new' },
  longread: { url: LONGREAD },
  news: { url: NEWS },
  'comments-expanded': { url: COMMENTS, clipFrom: '.comments', tallViewport: true, action: expandComments },
  'topic-games': { url: '/games' },
  profile: { url: PROFILE },
  discovery: { url: '/discovery' },
  'settings-appearance': { url: '/settings/appearance' },
  search: { url: '/', viewportOnly: true, action: async (page) => {
    const btn = page.locator('.quick-search-button, .tabbar__item:has(.icon--search_thin)').first();
    await btn.click(); await sleep(1200);
    const input = page.locator('input[type=search], input[placeholder*="оиск"], .search input').first();
    if (await input.isVisible().catch(() => false)) { await input.type('Elden Ring', { delay: 60 }); await sleep(2500); }
  } },
  'signin-modal': { url: '/', viewportOnly: true, action: async (page) => {
    const btn = page.locator('button:has-text("Войти"), .tabbar__item:has(.icon--login_thin)').first();
    await btn.click(); await sleep(1500);
  } },
  '404': { url: '/wtrain-research-check-404-page' },
};
