// Component specs. Selectors were found with tree.mjs / explore-*.mjs on 2026-12-19. Hashed CSS-module classes
// (e.g. MaoZbL6q) are only used where no BEM class exists; they identify the element in this snapshot only.
import { sleep } from './lib.mjs';
import { LONGREAD, NEWS, COMMENTS, PROFILE } from './pages.config.mjs';
const S3 = ['focus-visible', 'hover', 'pressed'];

// Reveal helper: hover or click a trigger, then return handles of newly visible overlay elements.
async function reveal(page, trigger, how = 'hover', overlaySel = '.popover, [class*="tooltip"], [class*="popover"], [role=tooltip], [role=menu], [role=dialog]') {
  const before = await page.$$eval(overlaySel, (els) => els.filter((e) => e.getBoundingClientRect().width > 0).length).catch(() => 0);
  const h = await page.$(trigger); if (!h) return { found: false };
  await h.scrollIntoViewIfNeeded().catch(() => {});
  if (how === 'hover') { const b = await h.boundingBox(); await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2); } else await h.click();
  await sleep(900);
  const els = (await page.$$(overlaySel)); const vis = [];
  for (const e of els) if (await e.isVisible().catch(() => false)) vis.push(e);
  return { found: true, before, after: vis.length, handles: vis };
}
export { reveal };

export const COMPONENTS = [
  { name: 'header', url: '/', root: '.bar--top', rootCrops: 1,
    parts: { bar: '.bar--top', header: '.header', layout: '.header__layout', logo: '.header__logo', distribution: '.distribution__link', distributionText: '.distribution__text', searchButton: '.quick-search-button', writeButton: '.header__right .button--type-secondary', loginButton: '.header__right .button--type-primary', buttonIcon: '.header__right .button svg, .quick-search-button svg', buttons: '.header__right button' },
    targets: [{ label: 'search-button', sel: '.quick-search-button', states: S3 }, { label: 'write-button', sel: '.header__right .button--type-secondary', states: S3 }, { label: 'login-button', sel: '.header__right .button--type-primary', states: S3 }, { label: 'distribution-link', sel: '.distribution__link', states: S3 }] },
  { name: 'header', id: 'header@390', variant: 'm390', url: '/', width: 390, root: '.bar--top', rootCrops: 1,
    parts: { bar: '.bar--top', distributionStrip: '.header__distribution', layout: '.header__layout', logo: '.header__logo', buttons: '.header button' },
    targets: [{ label: 'm390-logo', sel: '.header__logo', states: ['focus-visible', 'pressed'] }] },

  { name: 'nav-item', url: '/', root: '.aside--left .scrollable__viewport > div > div', rootCrops: 3, n: 6,
    parts: { aside: '.aside--left', item: '.aside--left a[href^="/"]', itemIcon: '.aside--left a[href^="/"] svg', itemLabel: '.aside--left a[href^="/"] span', groupHeading: '.aside--left button.MaoZbL6q', groupHeadingChevron: '.aside--left button.MaoZbL6q span + span', group: '.aside--left .hb8GwPwf', appsPromo: '.sidebar-apps-promo', scrollNext: '.scroll-next-button' },
    targets: [{ label: 'item-new', sel: '.aside--left a[href="/new"]', states: S3 }, { label: 'item-topic', sel: '.aside--left a[href="/games"]', states: S3 }, { label: 'item-discovery', sel: '.aside--left a[href="/discovery"]', states: ['hover'] }, { label: 'group-heading', sel: '.aside--left button.MaoZbL6q', states: S3 }, { label: 'show-all', sel: '.aside--left button._1jPJHnAB', states: S3 }],
    special: { selected: '.aside--left a.e2dEwfuq' } },

  { name: 'feed-tabs', url: '/', root: '.feed-sorting', rootCrops: 1,
    parts: { sorting: '.feed-sorting', dateLabel: '.feed-sorting .dropdown__label', chevron: '.feed-sorting .dropdown__chevron' },
    targets: [{ label: 'date-selector', sel: '.feed-sorting .dropdown__label', states: S3 }] },
  { name: 'feed-tabs', id: 'feed-tabs@topic', variant: 'topic', url: '/games', root: '.navbar, .subsite-header, .tabs', rootCrops: 2,
    parts: { navbar: '.navbar', tab: '.tabs__tab', activeTab: '.tabs__tab--active', iconButton: '.navbar__right .icon-button' },
    targets: [{ label: 'topic-tab', sel: '.tabs__tab:not(.tabs__tab--active)', states: S3 }, { label: 'topic-sort', sel: '.navbar__right .icon-button', states: S3 }],
    special: { selected: '.tabs__tab--active' } },
  { name: 'feed-tabs', id: 'feed-tabs@profile', variant: 'profile', url: PROFILE, root: '.tabs', rootCrops: 2,
    parts: { tab: '.tabs__tab', activeTab: '.tabs__tab--active' },
    targets: [{ label: 'profile-tab', sel: '.tabs__tab:not(.tabs__tab--active)', states: S3 }],
    special: { selected: '.tabs__tab--active' } },

  { name: 'headline-card', url: '/', root: '.news-widget', rootCrops: 1,
    parts: { widget: '.news-widget', item: '.news-widget__item', title: '.news-widget__title', counter: '.news-widget__comments-counter .content-footer-button', counterIcon: '.news-widget__comments-counter svg', counterLabel: '.news-widget__comments-counter .content-footer-button__label', showMore: '.news-widget__show-more' },
    targets: [{ label: 'title', sel: '.news-widget__title', states: S3 }, { label: 'counter', sel: '.news-widget__comments-counter', states: S3 }, { label: 'show-more', sel: '.news-widget__show-more', states: S3 }],
    extra: async (page, rec, { shot }) => { // loading: click "show more", catch the in-between frame
      const b = await page.$('.news-widget__show-more'); if (!b) return; await b.click(); await sleep(60);
      const w = await page.$('.news-widget'); await shot(w, 'loading', 1); await sleep(1500); await shot(w, 'expanded', 1);
      rec.states.loading = { note: 'frame 60 ms after clicking "Показать ещё", then 1.5 s later as expanded', items: await page.$$eval('.news-widget__item', (e) => e.length), loaders: await page.$$eval('.news-widget .dot-loader, .news-widget [class*=skeleton]', (e) => e.length) };
    } },

  { name: 'post-card', url: '/', root: '.content--short', rootCrops: 3,
    parts: { card: '.content--short', header: '.content--short .content-header', author: '.content--short .author', avatar: '.content--short .author__avatar', avatarSticker: '.author__avatar-sticker', authorName: '.content--short .author__name', authorDetails: '.content--short .author__details', topic: '.content-header__topic', time: '.content--short .content-header time', chips: '.content-header__actions .button', body: '.content--short .content__body', title: '.content--short .content-title', titleLink: '.content--short .content-title a', lead: '.content--short .block-text p', leadLink: '.content--short .block-text a', blockWrapper: '.content--short .block-wrapper', media: '.content--short .block-media .andropov-media', readMore: '.content__read-more .link-button', reactionsRow: '.content--short .reactions-row', reaction: '.content--short .reaction-item:not(.reaction-item--icon-only)', reactionAdd: '.content--short .reaction-item--icon-only', footer: '.content--short .content-footer', footerButton: '.content--short .content-footer-button', footerLabel: '.content--short .content-footer-button__label', stats: '.content--short .content-stats-item', pinnedComment: '.content-comment', pinnedCommentText: '.content-comment__text', repostLabel: '.content-repost-label', editorialIcon: '.content-title__editorial-icon' },
    targets: [{ label: 'card', sel: '.content--short', states: ['hover'] }, { label: 'title', sel: '.content--short .content-title a', states: S3 }, { label: 'chip', sel: '.content-header__actions .button', states: S3 }, { label: 'author-name', sel: '.content--short .author__name', states: ['hover', 'focus-visible'] }, { label: 'read-more', sel: '.content__read-more .link-button', states: S3 }, { label: 'reaction', sel: '.content--short .reaction-item:not(.reaction-item--icon-only)', states: S3 }, { label: 'reaction-add', sel: '.content--short .reaction-item--icon-only', states: S3 }, { label: 'footer-button', sel: '.content--short .content-footer .content-footer-button', states: S3 }, { label: 'media', sel: '.content--short .andropov-image--zoom', states: ['hover'] }, { label: 'pinned-comment', sel: '.content-comment', states: ['hover', 'focus-visible'] }] },

  { name: 'right-rail-widget', url: '/', root: '.sticky-stack-sidebar-section', rootCrops: 2,
    parts: { rail: '.aside--right', section: '.sticky-stack-sidebar-section', widget: '.widget-item', title: '.widget-item__title', comment: '.widget-item .comment-item', commentAuthor: '.widget-item .author__name', commentPost: '.widget-item .comment-header__post-title', commentText: '.widget-item .comment-text', reactionsPreview: '.comment-reactions-preview', adSkeleton: '.aside--right .skeleton-bar' },
    targets: [{ label: 'widget-title', sel: '.widget-item__title', states: S3 }, { label: 'comment', sel: '.widget-item .comment-item', states: ['hover'] }, { label: 'comment-text', sel: '.widget-item .comment-text', states: S3 }, { label: 'comment-post', sel: '.widget-item .comment-header__post-title', states: ['hover'] }] },

  { name: 'article-typography', url: LONGREAD, root: '.content-header, .content__body .content-title', rootCrops: 1, n: 4,
    prep: async (page) => { await page.evaluate(() => scrollTo(0, 0)); },
    parts: { header: '.content-header', h1: 'h1, .content-title', h2: '.block-header', body: '.block-text p', link: '.block-text a', blockWrapper: '.block-wrapper', mediaFigure: '.block-wrapper--media', media: '.block-media .andropov-media', caption: '.block-media figcaption, [class*="caption"]', delimiter: '.block-delimiter', quote: '.block-quote', quoteText: '.block-quote > *', embed: '.block-osnova-embed', embedInner: '.block-osnova-embed > *', footer: '.content-footer', tags: '.content-tags, [class*="tag"]' },
    targets: [{ label: 'link', sel: '.block-text a', states: S3 }, { label: 'embed', sel: '.block-osnova-embed a', states: ['hover', 'focus-visible'] }],
    extra: async (page, rec, { shot }) => {
      for (const [state, sel] of [['h2', '.block-header'], ['paragraph', '.block-text'], ['delimiter', '.block-delimiter'], ['quote', '.block-quote'], ['media', '.block-wrapper--media'], ['embed', '.block-osnova-embed']]) { const e = await page.$(sel); if (e) await shot(e, 'sample-' + state, 1); }
    } },
  { name: 'article-typography', id: 'article-typography@news', variant: 'news', url: NEWS, root: '.block-list', rootCrops: 1,
    parts: { h1: 'h1, .content-title', body: '.block-text p', list: '.block-list ul, .block-list ol', listItem: '.block-list li', link: '.block-text a', caption: '[class*="caption"]', footer: '.content-footer', commentsTitle: '.comments-header' } },

  { name: 'action-pill', url: LONGREAD, root: '.content-footer--floating', rootCrops: 1, waitFor: '.content-footer--floating',
    prep: async (page) => { await page.evaluate(() => scrollTo(0, 3000)); await sleep(1500); },
    parts: { pill: '.content-footer--floating', button: '.content-footer--floating .content-footer-button', icon: '.content-footer--floating .content-footer-button__icon', label: '.content-footer--floating .content-footer-button__label', svg: '.content-footer--floating svg', scrollToTop: '.scroll-to-top', scrollNext: '.scroll-next-button' },
    targets: [{ label: 'pill-button', sel: '.content-footer--floating .content-footer-button', states: S3 }, { label: 'pill-bookmark', sel: '.content-footer--floating .bookmark-button', states: S3 }, { label: 'scroll-to-top', sel: '.scroll-to-top', states: ['hover'] }] },
  { name: 'action-pill', id: 'action-pill@390', variant: 'm390', url: LONGREAD, width: 390, root: '.content-footer--floating', rootCrops: 1, waitFor: '.content-footer--floating',
    prep: async (page) => { await page.evaluate(() => scrollTo(0, 3000)); await sleep(1500); },
    parts: { pill: '.content-footer--floating', button: '.content-footer--floating .content-footer-button', tabbar: '.tabbar' },
    targets: [{ label: 'm390-pill-button', sel: '.content-footer--floating .content-footer-button', states: ['focus-visible', 'pressed'] }] },
];

const expandSome = async (page) => {
  await page.locator('.comments').scrollIntoViewIfNeeded().catch(() => {}); await sleep(1200);
  for (let i = 0; i < 6; i++) {
    const c = await page.evaluate(() => { const b = [...document.querySelectorAll('.comments-limit__expand, .comment-tree-item__expand')].find((e) => !e.dataset.wtClicked && /^\d+\s+(ответ|комментари)/.test(e.innerText.trim())); if (!b) return false; b.dataset.wtClicked = '1'; b.click(); return true; });
    if (!c) break; await sleep(1300);
  }
  await page.locator('.comments').scrollIntoViewIfNeeded().catch(() => {}); await sleep(800);
};

COMPONENTS.push(
  { name: 'comments', url: COMMENTS, root: '.comment-tree-item--root', rootCrops: 3, prep: expandSome,
    parts: { comments: '.comments', header: '.comments-header', sort: '.comments-header .dropdown__label', form: '.comments-form', formInput: '.comments-form .contenteditable__input', formActions: '.comments-form__actions', formSubmit: '.comments-form .button--type-primary', tree: '.comments-tree', item: '.comment-tree-item', rootItem: '.comment-tree-item--root', shell: '.comment-tree-item-shell', branches: '.comment-tree-item-shell__branches', branchLine: '.comment-branches', branchChild: '.comment-branches > *', author: '.comment-author', avatar: '.comment-author .author__avatar', name: '.comment-author .author__name', detail: '.comment-author__detail', text: '.comment-text', media: '.comment-media', reactions: '.comment-reactions', footer: '.comment-footer', action: '.comment-action', expand: '.comment-tree-item__expand', limitExpand: '.comments-limit__expand' },
    targets: [{ label: 'reply-action', sel: '.comment-action', states: S3 }, { label: 'expand', sel: '.comment-tree-item__expand', states: S3 }, { label: 'dots', sel: '.comment-footer .etc, .comment-footer [class*="dots"]', states: ['hover'] }, { label: 'author-name', sel: '.comment-author .author__name', states: ['hover'] }],
    extra: async (page, rec, { shot, deep }) => {
      const form = await page.$('.comments-form'); if (!form) return;
      rec.states.replyUnfocused = { box: await deep(form) }; await shot(form, 'reply-unfocused', 1);
      const inp = await page.$('.comments-form .contenteditable__input');
      if (inp) { await inp.click(); await sleep(900);
        const modal = await page.$('.modal, [class*="modal"]:not(.modal-overlay)');
        const f2 = await page.$('.comments-form');
        rec.states.replyFocused = { opensSignIn: !!(modal && await modal.isVisible().catch(() => false)), formClass: await f2.getAttribute('class'), box: await deep(f2) };
        await shot(f2, 'reply-focused', 1);
        if (rec.states.replyFocused.opensSignIn) { const vp = page.viewportSize(); await page.screenshot({ path: (await import('node:path')).join((await import('./lib.mjs')).SCRATCH, 'crops/comments/reply-focused-signin--' + rec.theme + '.png'), clip: { x: 0, y: 0, width: vp.width, height: vp.height } }); }
      }
    } },

  { name: 'avatar-badge', url: '/', root: '.content--short .author', rootCrops: 3,
    parts: { avatar40: '.content--short .author__avatar', avatarMedia: '.content--short .author__avatar .andropov-media', sticker: '.author__avatar-sticker', stickerMedia: '.author__avatar-sticker .andropov-media', showcase: '.user-showcase__item', showcaseImg: '.user-showcase__item img', editorial: '.content-title__editorial-icon', widgetAvatar: '.widget-item .author__avatar', navTopicAvatar: '.aside--left a[href="/games"] img, .aside--left a[href="/games"] .andropov-media' },
    targets: [{ label: 'avatar', sel: '.content--short .author__avatar', states: S3 }, { label: 'showcase', sel: '.user-showcase__item', states: ['hover'] }] },
  { name: 'avatar-badge', id: 'avatar-badge@profile', variant: 'profile', url: PROFILE, root: '.subsite-card, [class*="subsite-header"], [class*="profile"]', rootCrops: 1,
    parts: { profileAvatar: '[class*="avatar"]', badges: '[class*="badge"], [class*="sticker"]', counters: '[class*="counter"]', buttons: '.view button' } },

  { name: 'tooltip-popover', url: '/', root: null,
    extra: async (page, rec, { shot, deep }) => {
      const tries = [['showcase', '.user-showcase__item', 'hover'], ['modified', '.content-modified', 'hover'], ['reaction', '.content--short .reaction-item:not(.reaction-item--icon-only)', 'hover'], ['reaction-add', '.content--short .reaction-item--icon-only', 'click'], ['share', '.content--short .content-share, .content--short .content-footer__share', 'click'], ['topic', '.content-header__topic', 'hover'], ['author', '.content--short .author__name', 'hover']];
      for (const [label, sel, how] of tries) {
        await page.mouse.move(2, 2); await page.keyboard.press('Escape'); await sleep(500);
        const r = await reveal(page, sel, how);
        rec.states[label] = { trigger: sel, how, found: r.found, overlaysBefore: r.before, overlaysAfter: r.after, overlays: [] };
        let i = 0; for (const h of r.handles || []) { if (i >= 2) break; i++; rec.states[label].overlays.push(await deep(h)); await shot(h, `${label}-${how}`, i); }
        if (r.handles?.length) { const first = r.handles[0]; const items = await first.$$('button, a, [class*="option"]'); if (items[0]) { const b = await items[0].boundingBox(); if (b) { await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await sleep(400); rec.states[label].firstItemHover = await deep(items[0]); await shot(first, `${label}-item-hover`, 1); } } }
      }
      await page.keyboard.press('Escape');
    } },

  { name: 'dropdown', url: '/', root: null,
    extra: async (page, rec, { shot, deep }) => {
      for (const [label, trig] of [['date', '.feed-sorting .dropdown__label']]) {
        const t = await page.$(trig); await t.click(); await sleep(900);
        const pop = await page.$('.popover:visible, .dropdown__popover, [class*="popover"]:visible');
        rec.states[label + '-open'] = { trigger: trig, popover: pop ? await deep(pop) : null };
        if (pop) {
          await shot(pop, label + '-open', 1);
          const opts = await pop.$$('.context-list-option, button, a, [role=option]');
          rec.states[label + '-options'] = []; for (const o of opts.slice(0, 4)) rec.states[label + '-options'].push(await deep(o));
          if (opts[1]) { const b = await opts[1].boundingBox(); await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await sleep(400); rec.states[label + '-option-hover'] = await deep(opts[1]); await shot(pop, label + '-option-hover', 1);
            await page.mouse.move(2, 2); await page.keyboard.press('ArrowDown'); await sleep(300); await page.keyboard.press('ArrowDown'); await sleep(300);
            const fv = await page.evaluate(() => { const a = document.activeElement; return a ? a.tagName + '.' + a.className + ' fv=' + a.matches(':focus-visible') : null; }); rec.states[label + '-option-keyboard'] = { active: fv }; await shot(pop, label + '-option-keyboard', 1); }
        }
        await page.keyboard.press('Escape'); await sleep(500);
        rec.states[label + '-closed'] = { popoverVisible: await page.$('.popover:visible').then((x) => !!x) };
      }
    } },
  { name: 'dropdown', id: 'dropdown@comments', variant: 'comments', url: COMMENTS, root: null,
    prep: async (page) => { await page.locator('.comments').scrollIntoViewIfNeeded().catch(() => {}); await sleep(1000); },
    extra: async (page, rec, { shot, deep }) => {
      const t = await page.$('.comments-header .dropdown__label'); if (!t) return; await t.click(); await sleep(900);
      const pop = await page.$('.popover:visible');
      rec.states['comments-sort-open'] = { popover: pop ? await deep(pop) : null };
      if (pop) { await shot(pop, 'comments-sort-open', 1); const opts = await pop.$$('.context-list-option, button'); rec.states['comments-sort-options'] = []; for (const o of opts.slice(0, 4)) rec.states['comments-sort-options'].push(await deep(o)); }
      await page.keyboard.press('Escape');
    } },

  { name: 'modal', url: '/', root: null,
    extra: async (page, rec, { shot, deep }) => {
      await page.click('.header__right .button--type-primary'); await sleep(1500);
      const modal = await page.$('.modal-window, [class*="modal"][class*="window"], [role=dialog], .modal');
      const all = await page.$$eval('[class*="modal"]', (els) => els.filter((e) => e.getBoundingClientRect().width).map((e) => { const r = e.getBoundingClientRect(); const cs = getComputedStyle(e); return { cls: e.className, w: r.width, h: r.height, x: r.x, y: r.y, bg: cs.backgroundColor, backdrop: cs.backdropFilter, radius: cs.borderTopLeftRadius, shadow: cs.boxShadow, padding: cs.padding, z: cs.zIndex, transition: cs.transition }; }));
      rec.states.open = { modalElements: all };
      const vp = page.viewportSize(); const p = (await import('node:path')).join((await import('./lib.mjs')).SCRATCH, 'crops/modal/open--' + rec.theme + '--viewport.png'); await page.screenshot({ path: p, clip: { x: 0, y: 0, width: vp.width, height: vp.height } });
      const parts = { close: '[class*="modal"] [class*="close"], [aria-label*="акры"]', logo: '[class*="modal"] img, [class*="modal"] [class*="logo"]', title: '[class*="modal"] h1, [class*="modal"] h2, [class*="modal"] [class*="title"]', field: '[class*="modal"] .field', input: '[class*="modal"] input', primary: '[class*="modal"] .button--type-primary', socials: '[class*="modal"] .button:not(.button--type-primary)' };
      for (const [k, s] of Object.entries(parts)) { const els = await page.$$(s); rec.parts[k] = { selector: s, samples: [] }; for (const e of els.slice(0, 3)) if (await e.isVisible().catch(() => false)) rec.parts[k].samples.push(await deep(e)); }
      const win = await page.$('[class*="modal"] .field'); const box = win ? await page.evaluateHandle((e) => { let x = e; while (x && x.getBoundingClientRect().width < 400) x = x.parentElement; return x; }, win) : null;
      if (box) await shot(box.asElement(), 'open-window', 1);
      const prim = await page.$('[class*="modal"] .button--type-primary'); if (prim) { rec.states.primaryDisabled = { disabled: await prim.isDisabled(), styles: await deep(prim) }; await shot(prim, 'disabled', 1); }
      const inp = await page.$('[class*="modal"] input'); if (inp) { rec.states.inputFocused = { focused: await inp.evaluate((e) => document.activeElement === e), styles: await deep(await page.$('[class*="modal"] .field')) }; await shot(await page.$('[class*="modal"] .field'), 'input-focus', 1);
        await page.evaluate(() => document.activeElement.blur()); await sleep(300); rec.states.inputBlurred = { styles: await deep(await page.$('[class*="modal"] .field')) }; await shot(await page.$('[class*="modal"] .field'), 'input-default', 1);
        const f = await page.$('[class*="modal"] .field'); const fb = await f.boundingBox(); await page.mouse.move(fb.x + fb.width / 2, fb.y + fb.height / 2); await sleep(400); rec.states.inputHover = { styles: await deep(f) }; await shot(f, 'input-hover', 1); }
      const soc = await page.$('[class*="modal"] .button:not(.button--type-primary)'); if (soc) { const b = await soc.boundingBox(); await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await sleep(400); rec.states.socialHover = await deep(soc); await shot(soc, 'social-hover', 1); }
      const close = await page.$('[class*="modal"] [class*="close"]'); if (close) { const b = await close.boundingBox(); await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await sleep(400); rec.states.closeHover = await deep(close); await shot(close, 'close-hover', 1); }
      await page.keyboard.press('Escape'); await sleep(900); rec.states.escapeCloses = { stillOpen: await page.$('[class*="modal"] .field').then((x) => x ? x.isVisible() : false) };
    } },

  { name: 'toast', url: '/', root: null, permissions: ['clipboard-read', 'clipboard-write'],
    extra: async (page, rec, { shot, deep }) => {
      const share = await page.$('.content--short .content-share, .content--short .content-footer__share'); if (!share) { rec.notes.push('no share button'); return; }
      await share.scrollIntoViewIfNeeded(); await share.click(); await sleep(900);
      const pop = await page.$('.popover:visible'); rec.states.sharePopover = pop ? await deep(pop) : null; if (pop) await shot(pop, 'share-popover', 1);
      const copy = pop ? await pop.$('text=/Скопировать|Копировать/') : null;
      if (copy) { await copy.click(); await sleep(400); const t = await page.$('.alerts-container__list > *'); rec.states.toast = t ? await deep(t) : null; if (t) await shot(t, 'toast', 1); await sleep(4000); rec.states.toastAfter4s = { visible: t ? await t.isVisible().catch(() => false) : null }; }
      else rec.notes.push('copy item not found in share popover');
    } },

  { name: 'cookie-banner', url: '/', root: '.cookie-consent-banner', rootCrops: 1,
    parts: { banner: '.cookie-consent-banner', text: '.cookie-consent-banner__text', link: '.cookie-consent-banner__text a', button: '.cookie-consent-banner__button' },
    targets: [{ label: 'ok-button', sel: '.cookie-consent-banner__button', states: S3 }, { label: 'link', sel: '.cookie-consent-banner__text a', states: ['hover', 'focus-visible'] }] },
  { name: 'cookie-banner', id: 'cookie-banner@390', variant: 'm390', url: '/', width: 390, root: '.cookie-consent-banner', rootCrops: 1,
    parts: { banner: '.cookie-consent-banner', button: '.cookie-consent-banner__button' } },

  { name: 'settings-radio', url: '/settings/appearance', root: '.form-section', rootCrops: 1,
    parts: { navbarTitle: '.navbar__title', wrapper: '.settings-wrapper', section: '.form-section', label: '.form-section__label', radio: '.radio', control: '.radio__control', caption: '.radio__caption', checked: '.radio--checked .radio__control' },
    targets: [{ label: 'radio-unchecked', sel: '.radio:not(.radio--checked)', states: ['hover', 'pressed'] }, { label: 'radio-input', sel: '.radio:not(.radio--checked) .radio__input', states: ['focus-visible'] }],
    special: { selected: '.radio--checked' } },
  { name: 'theme-tiles', url: '/settings/appearance', root: 'button:has([data-theme-preview])', rootCrops: 5, n: 5,
    parts: { tile: 'button:has([data-theme-preview])', preview: '[data-theme-preview]', previewInner: '[data-theme-preview] > *', label: 'button:has([data-theme-preview]) > div:last-child' },
    targets: [{ label: 'tile', sel: 'button:has([data-theme-preview="contrast"])', states: S3 }],
    special: { selected: 'button.zvEjzVpg' } },

  { name: 'search', url: '/', root: '.quick-search-button', rootCrops: 1,
    extra: async (page, rec, { shot, deep }) => {
      await page.click('.quick-search-button'); await sleep(1200);
      const q = await page.$('.quick-search'); rec.states.openEmpty = { field: await deep(await page.$('.quick-search .field')) }; await shot(q, 'open-empty', 1);
      const und = await page.$('.quick-search__underlay'); if (und) rec.states.underlay = await deep(und);
      await page.keyboard.type('Elden', { delay: 40 }); await sleep(150);
      const dd0 = await page.$('.quick-search__dropdown'); if (dd0) { await shot(dd0, 'loading', 1); rec.states.loading = await deep(dd0); }
      await page.keyboard.type(' Ring', { delay: 40 }); await sleep(2500);
      const dd = await page.$('.quick-search__dropdown'); if (dd) { rec.states.results = await deep(dd); await shot(dd, 'results', 1); }
      for (const [k, s] of Object.entries({ section: '.quick-search-dropdown__section', heading: '.quick-search-dropdown__heading', title: '.quick-search-dropdown__title', list: '.quick-search-dropdown__list', item: '.quick-search-dropdown__list > *', field: '.quick-search .field', input: '.quick-search input', popover: '.quick-search__dropdown' })) { const els = await page.$$(s); rec.parts[k] = { selector: s, samples: [] }; for (const e of els.slice(0, 3)) rec.parts[k].samples.push(await deep(e)); }
      const items = await page.$$('.quick-search-dropdown__list > *');
      if (items[1]) { const b = await items[1].boundingBox(); await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2); await sleep(400); rec.states.itemHover = await deep(items[1]); await shot(items[1], 'item-hover', 1); }
      await page.mouse.move(2, 2); await page.keyboard.press('ArrowDown'); await sleep(300); await page.keyboard.press('ArrowDown'); await sleep(300);
      rec.states.keyboard = { active: await page.evaluate(() => document.activeElement?.className), selected: await page.$$eval('.quick-search-dropdown [class*="selected"], .quick-search-dropdown [class*="active"]', (e) => e.map((x) => x.className)) };
      if (dd) await shot(dd, 'item-keyboard', 1);
      await page.keyboard.press('Escape'); await sleep(700); rec.states.closed = { open: await page.$('.quick-search__dropdown').then((x) => x ? x.isVisible() : false) };
    } },

  { name: 'mobile-tabbar', url: '/', width: 390, root: '.bar--bottom', rootCrops: 1, n: 6,
    parts: { bar: '.bar--bottom', tabbar: '.tabbar', item: '.tabbar__item', icon: '.tabbar__icon', active: '.tabbar__item--active' },
    targets: [{ label: 'item', sel: '.tabbar__item:not(.tabbar__item--active)', states: ['focus-visible', 'pressed', 'hover'] }],
    special: { selected: '.tabbar__item--active' } },
  { name: 'mobile-tabs', url: '/', width: 390, root: '.feed-sorting', rootCrops: 1,
    parts: { navbar: '.navbar', tabs: '.tabs', tab: '.tabs__tab', active: '.tabs__tab--active', iconButton: '.navbar__right .icon-button' },
    targets: [{ label: 'tab', sel: '.tabs__tab:not(.tabs__tab--active)', states: ['focus-visible', 'pressed'] }, { label: 'sort', sel: '.navbar__right .icon-button', states: ['focus-visible', 'pressed'] }],
    special: { selected: '.tabs__tab--active' } },
  { name: 'mobile-tabs', id: 'mobile-tabs@360', variant: 'm360', url: '/games', width: 360, root: '.navbar', rootCrops: 1,
    parts: { navbar: '.navbar', tab: '.tabs__tab', active: '.tabs__tab--active' } },

  { name: 'skeleton-loader', url: '/', root: '.aside--right .skeleton-bar', rootCrops: 2,
    parts: { skeletonBar: '.skeleton-bar', skeletonContent: '.skeleton-content', skeletonCircle: '.skeleton-circle', dotLoader: '.dot-loader', dotItem: '.dot-loader__item', listLoader: '.content-list__loader' },
    extra: async (page, rec, { shot, deep }) => {
      const sb = await page.$('.skeleton-bar'); if (sb) rec.states.skeletonAnimation = await sb.evaluate((e) => { const c = getComputedStyle(e), b = getComputedStyle(e, '::before'), a = getComputedStyle(e, '::after'); return { animation: c.animation, bg: c.backgroundColor, bgImage: c.backgroundImage, before: { animation: b.animation, bgImage: b.backgroundImage, content: b.content }, after: { animation: a.animation, bgImage: a.backgroundImage, content: a.content } }; });
      for (let i = 0; i < 12; i++) { await page.evaluate(() => scrollTo(0, document.documentElement.scrollHeight)); await sleep(250);
        const l = await page.$('.content-list__loader .dot-loader, .skeleton-content'); if (l && await l.isVisible().catch(() => false)) { rec.states.infiniteLoading = await deep(l); await shot(l, 'loading', i + 1); const dots = await page.$$('.dot-loader__item'); rec.states.dotAnimation = dots[0] ? await dots[0].evaluate((e) => getComputedStyle(e).animation) : null; break; } await sleep(1200); }
    } },
);
