# Motion

How this was measured: scripts/motion.mjs opened each scenario in a fresh 1440 px (or 390 px touch) light context, recorded the screen with Chromium's screencast (JPEG frames with timestamps, assembled into the clips below by scripts/assemble_motion.py) and sampled `document.getAnimations()` every 40 ms, which reports the real duration, delay and easing of every CSS transition and animation that ran. Positions of the header, tab bar, floating action pill and feed sorting bar were sampled on the same clock (raw/motion/*.json, field `track`). The stylesheet walk (scripts/css_walk.py) adds every transition and @keyframes declaration in the CSS, so motion that the scenarios did not trigger is still listed. Clips are in motion/clips/*.webm (VP9, all under 10 s), and eight evenly spaced key frames per clip are in motion/strips/*.webp (frame times in the matching .times.json).

One caveat on easing: for @keyframes animations, `getAnimations()` reports the effect easing as `linear` because the timing function sits on the keyframes. For those rows the easing comes from the stylesheet declaration.

## Character in one paragraph

dtf moves very little, and when it does, the motion is short. Hover and pressed states on buttons, navigation items, links, counters and tiles have no transition: they switch instantly (the only hover transitions in the stylesheet are on form fields, at 100 ms linear, and on the reaction icon's transform, at 200 ms). Overlays get one short entrance. Modals fade their underlay in over 200 ms ease while the window scales from 0.9 to 1 over 150 ms ease; below 640 px the window slides up from 100% instead. Popovers and dropdowns scale from 0.96 and fade in over 180 ms with `cubic-bezier(.22,1,.36,1)`, a strong ease-out, and close in 150 ms. Nav groups collapse with max-height, opacity and transform over 180 ms on the same curve. The only playful motion is on mobile: the floating tab bar bounces (scale 0.98 → 1.034 → 1, 300 ms, slight overshoot) and its icon pops (0.86 → 1.18 → 1). A ripple (450 ms ease-out, currentColor at 7%) marks presses on nav items and tab bar items. Loading states pulse opacity 1 → 0.5 over 1 s, linear, alternating. Neither the header nor the bottom tab bar hides on scroll; both stay put. A theme change is an instant swap with no cross-fade.

Durations cluster at 100 ms (43 declarations) and 150 ms (36), then 200 ms (11), 180 ms (6) and 300 ms (7). Nothing in the interface proper runs longer than 333 ms (the photo lightbox library) apart from loaders.

## Catalogue (one row per scenario in the brief)

| Element | Trigger | Properties | Duration | Easing | Delay | Clip |
|---|---|---|---|---|---|---|
| Left nav item | Pointer enters | background transparent → surface (#FFF / #232324) | 0 (instant) | none | 0 | [hover-nav.webm](clips/hover-nav.webm) |
| Header buttons (write, sign in, search) | Pointer enters | primary: background → accent-strong; secondary: shadow lift; icon button: opacity 1 → .72 | 0 (instant) | none | 0 | [hover-button.webm](clips/hover-button.webm) |
| Post card | Pointer over card, title, reaction, footer, image | Title/links opacity .72 or colour change, all instant; a hover popover (reaction tooltip) enters with `modal-toggle-enter` (opacity 0 → 1, scale .96 → 1) | 180 ms open / 150 ms close | `cubic-bezier(.22,1,.36,1)` | roughly 0.5 s hover delay before the popover (estimated from the timeline, low confidence) | [hover-card.webm](clips/hover-card.webm) |
| "Показать полностью" (show more) on a post | Click | Card expands in place (no height animation), floating footer fades in (`revealContentFooter`, opacity 0 → 1), scroll-to-top pill fades in | 150 ms (footer), 180 ms (pill) | ease | 0 | [show-more-post.webm](clips/show-more-post.webm) |
| "Показать ещё" in the headline list | Click | Extra items appear without animation | 0 | none | 0 | [show-more-headlines.webm](clips/show-more-headlines.webm) |
| Nav group heading | Click (collapse, then expand) | group: max-height, opacity, transform; chevron: transform (rotate), opacity, filter | 180 ms (group), 250 ms (chevron) | `cubic-bezier(.22,1,.36,1)` (group), ease-in-out (chevron) | 0 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| Date dropdown (feed sorting) | Click; Escape; click outside | popover `modal-toggle-enter`: opacity 0 → 1, scale .96 → 1; close: opacity and transform | 180 ms open, 150 ms close | `cubic-bezier(.22,1,.36,1)` | 0 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| Sign-in modal | Click "Войти"; Escape; close button | underlay `underlay-in` opacity 0 → 1; window `modal-enter` opacity 0 → 1, scale .9 → 1 (below 640 px `modal-enter-slide`, translateY 100% → 0) | 200 ms underlay, 150 ms window; no closing animation was observed or declared (low-to-medium confidence: removal is fast and the sampler runs every 40 ms) | ease | 0 | [signin-modal-open-close.webm](clips/signin-modal-open-close.webm) |
| Search | Click search button, type, Escape | underlay `underlay-in` opacity; results spinner `spin` 500 ms linear while loading | 200 ms | ease | 0 | [search-open.webm](clips/search-open.webm) |
| Image lightbox (PhotoSwipe) | Click an image; Escape | background opacity, image zoom from its position in the feed (transform), toolbar and caption opacity | 333 ms | `cubic-bezier(.4,0,.22,1)` | 0 | [image-lightbox.webm](clips/image-lightbox.webm) |
| Header, 390 px | Scroll down 900 px, up 400 px, down 600 px | none: header stays fixed at top 0 throughout (tracked every 40 ms) | n/a | n/a | n/a | [header-scroll.webm](clips/header-scroll.webm) |
| Header, 1440 px | Scroll down 900 px, up 400 px | none: header sticky at top 0; scroll-to-top pill fades in after scrolling | 180 ms (pill) | ease | 0 | [header-scroll@1440.webm](clips/header-scroll@1440.webm) |
| Bottom tab bar, 390 px | Scroll down and up on an article | none: tab bar stays at y = 786 (bottom 8 px) throughout | n/a | n/a | n/a | [bottombar-scroll.webm](clips/bottombar-scroll.webm) |
| Infinite scroll | Wheel to the end of the feed | Next page of cards appears without an entrance animation; media thumbnails fade in as they load (opacity, 200 ms ease); skeleton cards pulse while loading | 200 ms (thumbnails), 1 s pulse | ease, linear | 0 | [infinite-scroll.webm](clips/infinite-scroll.webm) |
| Floating action pill on an article | Scroll down and back up | The pill (`content-footer--floating`) is present from load and does not move or fade with scroll at 1440 or 390 px; the scroll-to-top button beside it fades in and out | 180 ms | ease | 0 | [action-pill-appear.webm](clips/action-pill-appear.webm), [@390](clips/action-pill-appear@390.webm) |
| Theme switch (/settings/appearance, works logged out) | Click "Тёмная", "Светлая", "Системная" | Whole page swaps palette between two consecutive frames; only the radio control transitions (background, border, shadow) | 0 for the page, 100 ms for the radio | linear | 0 | [theme-switch.webm](clips/theme-switch.webm) |
| Mobile tab bar item, 390 px | Touch press | bar `tabbar-bounce` (scale .98 → 1.034 → 1), icon `tabbar-icon-bounce` (scale .86 → 1.18 → 1), `ripple-effect` (scale to 1, opacity → 0) | 300 ms, 300 ms, 450 ms | `cubic-bezier(.48,-.27,.43,1.15)`, `cubic-bezier(.72,-.22,.23,.78)`, ease-out | 0 | [tabbar-press@390.webm](clips/tabbar-press@390.webm) |
| Theme preview tile | Pointer enters | no computed-style change on hover (measured); the selected tile is marked statically | n/a | n/a | n/a | [theme-tile-select.webm](clips/theme-tile-select.webm) |

Escape behaviour, recorded during these runs: Escape did not close the sign-in modal (closed with its close button) and did not close the date dropdown (closed by clicking outside); Escape did close search and the image lightbox. See accessibility.md.

## Ambient motion present on most pages

Skeleton placeholders and unloaded animated images pulse with `skeleton-loading` (opacity 1 → .5, 1 s linear, alternate, infinite). The three-dot loader uses `loader-pulse` (opacity .2 → .8, 1 s). Spinners use `spin` (360°, 500 ms linear, infinite). The green "plus" promo text has a 3 s linear shine (`background-position`). Lazy images and video posters fade in over 100–200 ms. The overlay scrollbar (OverlayScrollbars) fades in over 150 ms ease while scrolling.

## Reduced motion

The stylesheet has 18 `prefers-reduced-motion: reduce` blocks plus a site-level `:root[data-effects=reduced]` switch for the tab bar bounce. With `reducedMotion: 'reduce'` emulated (raw/a11y-reduced-motion.json), opening the sign-in modal ran no `underlay-in` or `modal-enter` animation, while field colour transitions (100 ms) and image opacity fades still ran. The skeleton pulse kept running under reduce (45 skeleton animations observed in both modes on the home page). WTrain should also stop pulsing loaders under reduced motion, or replace the pulse with a static placeholder.

## Tokens to carry over

| Token | Value | Evidence |
|---|---|---|
| duration.instant | 0 ms for hover and pressed colour, opacity and shadow changes | no transition on `.button`, nav items, links, counters |
| duration.fast | 100 ms (field focus, radio, image fade) | 43 declarations |
| duration.base | 150 ms (modal window, popover close, reveal) | 36 declarations |
| duration.popover-open | 180 ms | measured `modal-toggle-enter` |
| duration.overlay | 200 ms (underlay fade, modal view transition) | `underlay-in`, `--modal-transition-duration: .2s` |
| duration.playful | 300 ms (tab bar bounce) | `--tabbar-bounce-animation` |
| easing.standard | ease | modal, underlay, reveal |
| easing.emphasized-out | `cubic-bezier(.22,1,.36,1)` | popovers, nav group collapse |
| easing.overshoot | `cubic-bezier(.34,1.56,.64,1)` | tab bar icon transform |
| easing.fade | linear | 40 declarations, mostly colour and opacity |
| scale.popover-from | 0.96 | `--modal-toggle-scale` |
| scale.modal-from | 0.9 | `modal-enter` |
| pulse | opacity 1 → .5, 1 s linear alternate | `skeleton-loading` |

## Full measured rows and the stylesheet inventory

The table below is generated by scripts/gen_motion.py from raw/motion/*.json (ambient animations filtered out) followed by the stylesheet inventory (durations, easings, properties, every @keyframes rule and every animation and transition declaration).

| Element | Trigger | Properties | Duration | Easing | Delay | Iterations | Clip |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `div.scroll-to-top.fade-enter-active.fade-enter-to` | wheel down 1600 px on article, back up | opacity | 180 ms | `ease` | 0 ms | 1 | [action-pill-appear.webm](clips/action-pill-appear.webm) |
| `div.scroll-to-top` | wheel down 1600 px on article, back up | opacity | 180 ms | `ease` | 0 ms | 1 | [action-pill-appear.webm](clips/action-pill-appear.webm) |
| `div.scroll-to-top.fade-leave-active.fade-leave-to` | wheel down 1600 px on article, back up | opacity | 180 ms | `ease` | 0 ms | 1 | [action-pill-appear.webm](clips/action-pill-appear.webm) |
| (no CSS animation or transition observed) | wheel down 1600 px on article, back up | - | - | - | - | - | [action-pill-appear@390.webm](clips/action-pill-appear@390.webm) |
| (no CSS animation or transition observed) | wheel down 1200 px, up 500 px (390 px) | scroll-linked or JS-driven | - | - | - | - | [bottombar-scroll.webm](clips/bottombar-scroll.webm) |
| `span.sPsHQ8tA` | click date selector, then Esc | filter | 250 ms | `ease-in-out` | 0 ms | 1 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| `span.sPsHQ8tA` | click date selector, then Esc | opacity | 250 ms | `ease-in-out` | 0 ms | 1 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| `span.sPsHQ8tA` | click date selector, then Esc | transform | 250 ms | `ease-in-out` | 0 ms | 1 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| `div.popover__surface.modal-toggle-surface` | click date selector, then Esc | @keyframes modal-toggle-enter: opacity,pointerEvents,transform | 180 ms | `linear` | 0 ms | 1 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| `div.popover__surface.modal-toggle-surface` | click date selector, then Esc | opacity | 150 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| `div.popover__surface.modal-toggle-surface` | click date selector, then Esc | transform | 150 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [dropdown-open-close.webm](clips/dropdown-open-close.webm) |
| (no CSS animation or transition observed) | wheel down 900 px, up 400 px | scroll-linked or JS-driven | - | - | - | - | [header-scroll.webm](clips/header-scroll.webm) |
| `div.scroll-to-top.fade-enter-active.fade-enter-to` | wheel down 900 px, up 400 px @1440 | opacity | 180 ms | `ease` | 0 ms | 1 | [header-scroll@1440.webm](clips/header-scroll@1440.webm) |
| `div.scroll-to-top` | wheel down 900 px, up 400 px @1440 | opacity | 180 ms | `ease` | 0 ms | 1 | [header-scroll@1440.webm](clips/header-scroll@1440.webm) |
| (no CSS animation or transition observed) | pointer enters header button | - | - | - | - | - | [hover-button.webm](clips/hover-button.webm) |
| `div.popover__surface.modal-toggle-surface` | pointer over post card parts | @keyframes modal-toggle-enter: opacity,pointerEvents,transform | 180 ms | `linear` | 0 ms | 1 | [hover-card.webm](clips/hover-card.webm) |
| `div.popover__surface.modal-toggle-surface` | pointer over post card parts | opacity | 150 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [hover-card.webm](clips/hover-card.webm) |
| `div.popover__surface.modal-toggle-surface` | pointer over post card parts | transform | 150 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [hover-card.webm](clips/hover-card.webm) |
| (no CSS animation or transition observed) | pointer enters nav item | - | - | - | - | - | [hover-nav.webm](clips/hover-nav.webm) |
| `div.pswp__top-bar.pswp__hide-on-close` | click feed image, then Esc | opacity | 333 ms | `cubic-bezier(0.4, 0, 0.22, 1)` | 0 ms | 1 | [image-lightbox.webm](clips/image-lightbox.webm) |
| `div.pswp__caption.pswp__hide-on-close` | click feed image, then Esc | opacity | 333 ms | `cubic-bezier(0.4, 0, 0.22, 1)` | 0 ms | 1 | [image-lightbox.webm](clips/image-lightbox.webm) |
| `svg.pswp__icn` | click feed image, then Esc | @keyframes pswp-clockwise: transform | 600 ms | `linear` | 0 ms | None | [image-lightbox.webm](clips/image-lightbox.webm) |
| `div.pswp__bg` | click feed image, then Esc | opacity | 333 ms | `cubic-bezier(0.4, 0, 0.22, 1)` | 0 ms | 1 | [image-lightbox.webm](clips/image-lightbox.webm) |
| `div.pswp__zoom-wrap` | click feed image, then Esc | transform | 333 ms | `cubic-bezier(0.4, 0, 0.22, 1)` | 0 ms | 1 | [image-lightbox.webm](clips/image-lightbox.webm) |
| `div.andropov-media__thumbnail` | wheel to feed end | opacity | 200 ms | `ease` | 0 ms | 1 | [infinite-scroll.webm](clips/infinite-scroll.webm) |
| `span.h6EBfzHf.mclkVNjC` | click group heading | opacity | 150 ms | `ease` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `span.sPsHQ8tA` | click group heading | filter | 250 ms | `ease-in-out` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `span.sPsHQ8tA` | click group heading | opacity | 250 ms | `ease-in-out` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `span.sPsHQ8tA` | click group heading | transform | 250 ms | `ease-in-out` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div._9anicfAq.KXwyZ5NN.Kfzgic-m` | click group heading | max-height | 180 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div._9anicfAq.KXwyZ5NN.Kfzgic-m` | click group heading | opacity | 180 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div._9anicfAq.KXwyZ5NN.Kfzgic-m` | click group heading | transform | 180 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div._9anicfAq.KXwyZ5NN.zbx8b6rl` | click group heading | max-height | 180 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div._9anicfAq.KXwyZ5NN.zbx8b6rl` | click group heading | opacity | 180 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div._9anicfAq.KXwyZ5NN.zbx8b6rl` | click group heading | transform | 180 ms | `cubic-bezier(0.22, 1, 0.36, 1)` | 0 ms | 1 | [nav-group-collapse.webm](clips/nav-group-collapse.webm) |
| `div.quick-search__underlay` | click search, type, Esc | @keyframes underlay-in: opacity | 200 ms | `linear` | 0 ms | 1 | [search-open.webm](clips/search-open.webm) |
| (no CSS animation or transition observed) | click "Показать ещё" | - | - | - | - | - | [show-more-headlines.webm](clips/show-more-headlines.webm) |
| `div.scroll-to-top.fade-enter-active.fade-enter-to` | click "Показать полностью" | opacity | 180 ms | `ease` | 0 ms | 1 | [show-more-post.webm](clips/show-more-post.webm) |
| `div.content__floating.reveal-enter-active.reveal-enter-to` | click "Показать полностью" | @keyframes revealContentFooter: opacity | 150 ms | `linear` | 0 ms | 1 | [show-more-post.webm](clips/show-more-post.webm) |
| `div.andropov-media__thumbnail` | click "Показать полностью" | opacity | 200 ms | `ease` | 0 ms | 1 | [show-more-post.webm](clips/show-more-post.webm) |
| `div.modal-overlay.modal-overlay--fit-cover` | click "Войти", then Esc | @keyframes underlay-in: opacity | 200 ms | `linear` | 0 ms | 1 | [signin-modal-open-close.webm](clips/signin-modal-open-close.webm) |
| `div.modal-window.modal-window--auth` | click "Войти", then Esc | @keyframes modal-enter: opacity,transform | 150 ms | `linear` | 0 ms | 1 | [signin-modal-open-close.webm](clips/signin-modal-open-close.webm) |
| `div.tabbar.tabbar--animating` | touch-press a tab bar item @390 | @keyframes tabbar-bounce: transform | 300 ms | `linear` | 0 ms | 1 | [tabbar-press@390.webm](clips/tabbar-press@390.webm) |
| `svg.icon.icon--search_thin.tabbar__icon` | touch-press a tab bar item @390 | @keyframes tabbar-icon-bounce: transform | 300 ms | `linear` | 0 ms | 1 | [tabbar-press@390.webm](clips/tabbar-press@390.webm) |
| `span.ripple-effect` | touch-press a tab bar item @390 | @keyframes ripple-effect: opacity,transform | 450 ms | `linear` | 0 ms | 1 | [tabbar-press@390.webm](clips/tabbar-press@390.webm) |
| `div.radio__control` | click colour-scheme radios | background-color | 100 ms | `linear` | 0 ms | 1 | [theme-switch.webm](clips/theme-switch.webm) |
| `div.radio__control` | click colour-scheme radios | box-shadow | 100 ms | `linear` | 0 ms | 1 | [theme-switch.webm](clips/theme-switch.webm) |
| `div.radio__control` | click colour-scheme radios | border-bottom-color | 100 ms | `linear` | 0 ms | 1 | [theme-switch.webm](clips/theme-switch.webm) |
| `div.radio__control` | click colour-scheme radios | border-left-color | 100 ms | `linear` | 0 ms | 1 | [theme-switch.webm](clips/theme-switch.webm) |
| `div.radio__control` | click colour-scheme radios | border-right-color | 100 ms | `linear` | 0 ms | 1 | [theme-switch.webm](clips/theme-switch.webm) |
| `div.radio__control` | click colour-scheme radios | border-top-color | 100 ms | `linear` | 0 ms | 1 | [theme-switch.webm](clips/theme-switch.webm) |
| (no CSS animation or transition observed) | pointer enters theme tile | - | - | - | - | - | [theme-tile-select.webm](clips/theme-tile-select.webm) |

### Stylesheet inventory

110 transition declarations, 69 animation declarations and 39 @keyframes rules in the captured CSS.

| Transition duration | Declarations |
| --- | --- |
| .1s | 43 |
| .15s | 36 |
| .2s | 11 |
| .3s | 7 |
| .18s | 6 |
| 0s | 5 |
| .5s | 2 |
| .25s | 2 |
| .35s | 1 |
| 1s | 1 |
| .12s | 1 |
| .14s | 1 |
| .22s | 1 |
| .16s | 1 |
| .08s | 1 |
| .05s | 1 |
| .55s | 1 |

| Easing | Declarations |
| --- | --- |
| `ease (default)` | 53 |
| `linear` | 40 |
| `ease` | 35 |
| `ease-out` | 9 |
| `ease-in` | 7 |
| `ease-in-out` | 6 |
| `cubic-bezier(.22,1,.36,1)` | 3 |
| `cubic-bezier(.34,1.56,.64,1)` | 2 |
| `cubic-bezier(.4,0,.22,1)` | 1 |
| `cubic-bezier(.45,1.12,.8,1)` | 1 |
| `cubic-bezier(.2,.8,.2,1)` | 1 |
| `cubic-bezier(.27,1.01,.53,1.01)` | 1 |

| Transitioned property | Declarations |
| --- | --- |
| opacity | 36 |
| transform | 27 |
| none | 17 |
| background-color | 15 |
| border-color | 14 |
| box-shadow | 9 |
| -webkit-transform | 6 |
| none!important | 5 |
| all | 5 |
| -webkit-box-shadow | 4 |
| height | 3 |
| width | 3 |
| visibility | 2 |
| max-height | 2 |
| stroke-dashoffset | 1 |
| top | 1 |
| right | 1 |
| bottom | 1 |
| left | 1 |
| filter | 1 |

| @keyframes | Keyframes (abridged) |
| --- | --- |
| `pswp-clockwise` | `0%{transform:rotate(0)}to{transform:rotate(360deg)}` |
| `loader-pulse` | `0%{opacity:.2}24%{opacity:.8}48%{opacity:.8}` |
| `string-loader` | `0%{content:""}25%{content:"."}50%{content:".."}75%{content:"..."}` |
| `circular-progress-spin` | `0%{transform:rotate(-90deg)}to{transform:rotate(270deg)}` |
| `os-size-observer-appear-animation` | `0%{cursor:auto}to{cursor:none}` |
| `ripple-effect` | `to{transform:translate(-50%,-50%) scale(1);opacity:0}` |
| `scaleOption` | `0%,to{transform:scale(1)}30%{transform:scale(.98)}` |
| `scaleCell` | `0%,to{transform:scale(1)}30%{transform:scale(.9)}` |
| `modal-content-leave` | `to{transform:translate(-150px);transform:translate(calc(var(--modal-slide-distance) * -1));opacity:0}` |
| `modal-content-enter` | `0%{transform:translate(150px);transform:translate(var(--modal-slide-distance));opacity:0}` |
| `spin` | `to{transform:rotate(360deg)}` |
| `update-in` | `0%{transform:scale(0)}70%{transform:scale(1.4)}` |
| `_0qEj0pw2` | `0%{background-position:var(--effect-shine-start-x)}60%{background-position:var(--effect-shine-end-x)}to{background-position:var(--effect-shine-end-x)}` |
| `modal-toggle-enter` | `0%{opacity:0;transform:scale(.96);pointer-events:none}to{opacity:1;transform:scale(1);pointer-events:auto}` |
| `bounce-in` | `0%{transform:scale(.9);opacity:0}50%{transform:scale(1.15);opacity:1}to{transform:scale(1)}` |
| `player-in-471ab22c` | `0%{opacity:0;transform:translateY(5px)}to{opacity:1;transform:translateY(0)}` |
| `marquee-471ab22c` | `0%{transform:translate(0)}40%{transform:translate(calc(var(--title-width) - 100%))}60%{transform:translate(calc(var(--title-width) - 100%))}60.01%{transform:tra` |
| `bell-shake` | `10%,90%{transform:rotate(-2deg)}20%,80%{transform:rotate(5deg)}30%,50%,70%{transform:rotate(-10deg)}40%,60%{transform:rotate(10deg)}` |
| `zj5jdE6a-7ff33dac` | `0%{opacity:1}to{opacity:.5}` |
| `splash` | `0%{transform:scale(1);opacity:1}to{transform:scale(2);opacity:0}` |
| `pulse-38ae4504` | `0%{transform:scale(1);opacity:.7}50%{transform:scale(2.5);opacity:0}to{transform:scale(1);opacity:0}` |
| `quiz-option-spin` | `to{transform:rotate(360deg)}` |
| `game-preloader-fill` | `0%{transform:scaleX(0)}to{transform:scaleX(.95)}` |
| `gr6iDX1U` | `0%{opacity:0;transform:scale(.9)}to{opacity:1;transform:scale(1)}` |
| `_8hKWmbcV` | `0%{transform:scale(1.02)}to{transform:translateY(0)}` |
| `revealContentFooter` | `0%{opacity:0}to{opacity:1}` |
| `skeleton-loading` | `0%{opacity:1}to{opacity:.5}` |
| `-ByFj-Eq` | `0%{opacity:1}to{opacity:.5}` |
| `dICush3-` | `0%{opacity:1}to{opacity:.5}` |
| `tabbar-bounce` | `0%{transform:scale(.98)}50%{transform:scale(1.034)}to{transform:scale(1)}` |
| `tabbar-icon-bounce` | `0%{transform:scale(.86)}50%{transform:scale(1.18)}to{transform:scale(1)}` |
| `underlay-in` | `0%{opacity:0}to{opacity:1}` |
| `modal-enter` | `0%{opacity:0;transform:scale(.9)}to{opacity:1;transform:none}` |
| `modal-enter-slide` | `0%{opacity:0;transform:translate3d(0,100%,0)}to{opacity:1;transform:translateZ(0)}` |
| `popover-in` | `0%{-webkit-transform:translateY(10px);transform:translateY(10px);opacity:0}70%{-webkit-transform:translateY(-3px);transform:translateY(-3px);opacity:1}to{-webki` |
| `loading-bar` | `to{background-position:-56% 0}` |
| `notification` | `0%{-webkit-transform:translateY(20px);transform:translateY(20px)}to{-webkit-transform:translateY(0px);transform:translateY(0)}` |

| Selector | Animation declaration |
| --- | --- |
| `.pswp__preloader .pswp__icn` | `animation: pswp-clockwise .6s linear infinite` |
| `.app-loaded .dot-loader__item` | `animation-name: loader-pulse` |
| `.app-loaded .dot-loader__item` | `animation-duration: 1s` |
| `.spinner` | `animation: spin .5s linear infinite` |
| `.string-loader--loading>span:last-child:after` | `animation: string-loader 1.2s linear infinite` |
| `.circular-progress__svg--spinning` | `animation: circular-progress-spin 1s linear infinite` |
| `.os-size-observer-appear` | `animation: os-size-observer-appear-animation 1ms forwards` |
| `.ripple-effect` | `animation: ripple-effect .45s ease-out` |
| `.context-list-option--pressed` | `animation: scaleOption var(--press-duration) ease-out` |
| `.context-grid-option--pressed` | `animation: scaleCell var(--press-duration) ease-out` |
| `.modal-overlay` | `animation: underlay-in .2s ease` |
| `@media(prefers-reduced-motion:reduce) :: .modal-overlay` | `animation: none` |
| `.modal-window` | `animation: modal-enter-slide .15s ease` |
| `@media all and (min-width:640px) :: .modal-window` | `animation-name: modal-enter` |
| `@media(prefers-reduced-motion:reduce) :: .modal-window` | `animation: none` |
| `.modal-fullpage` | `animation: underlay-in .2s ease` |
| `@media(prefers-reduced-motion:reduce) :: .modal-fullpage` | `animation: none` |
| `.modal-fullpage__inner` | `animation: modal-enter-slide .15s ease` |
| `@media all and (min-width:640px) :: .modal-fullpage__inner` | `animation-name: modal-enter` |
| `@media(prefers-reduced-motion:reduce) :: .modal-fullpage__inner` | `animation: none` |
| `::view-transition-group(modal-window),::view-transition-group(modal-window-header),::view-` | `animation-duration: .2s` |
| `::view-transition-group(modal-window),::view-transition-group(modal-window-header),::view-` | `animation-duration: var(--modal-transition-duration)` |
| `::view-transition-old(modal-window-content)` | `animation-name: modal-content-leave` |
| `::view-transition-new(modal-window-content)` | `animation-name: modal-content-enter` |
| `.button--loading:after` | `animation: spin .5s linear infinite` |
| `.dot` | `animation: update-in .25s ease-in` |
| `.boC1UoOg,._7ltdPM6U` | `animation: _0qEj0pw2 3s infinite linear` |
| `.app-loaded .skeleton` | `animation: skeleton-loading 1s linear alternate infinite` |
| `.app-loaded .animated-image:not(:has(img[data-loaded=true]))` | `animation: skeleton-loading 1s linear alternate infinite` |
| `.modal-toggle-leave-active.modal-toggle-surface,.modal-toggle-leave-active .modal-toggle-s` | `animation: none` |
| `.modal-toggle-appear.modal-toggle-surface,.modal-toggle-appear .modal-toggle-surface` | `animation: modal-toggle-enter var(--modal-toggle-open-dur) var(--modal-toggle-ease)` |
| `@media(prefers-reduced-motion:reduce) :: .modal-toggle-enter-active,.modal-toggle-leave-ac` | `animation: none!important` |
| `.bounce-enter-active` | `animation: bounce-in .3s` |
| `.player[data-v-471ab22c]` | `animation: player-in-471ab22c .2s cubic-bezier(.64,2,.73,.81)` |
| `.player__header-title-inner[data-v-471ab22c]` | `animation: marquee-471ab22c var(--animation-speed) linear 3s infinite` |
| `.app-loaded .skeleton-navbar` | `animation: skeleton-loading 1s linear alternate infinite` |
| `.app-loaded .skeleton-content__wrapper` | `animation: skeleton-loading 1s linear alternate infinite` |
| `.subscribe-bell--animated .icon--bell` | `animation: bell-shake .75s cubic-bezier(.36,.07,.19,.97)` |
| `.SpcJD8oR .P342uUl5[data-v-7ff33dac]` | `animation: zj5jdE6a-7ff33dac 1s linear alternate infinite` |
| `.content-footer-button__icon .icon:nth-child(2)` | `animation-duration: .4s` |
| `.content-footer-button__icon .icon:nth-child(2)` | `animation-name: splash` |
| `.online-counter__indicator[data-v-38ae4504]:after` | `animation: pulse-38ae4504 2s ease-in-out infinite` |
| `.block-quiz-option__control--loading` | `animation: quiz-option-spin .5s linear infinite` |
| `.game-preloader__progress-fill` | `animation: game-preloader-fill 10s cubic-bezier(.25,.8,.25,1) forwards` |
| `._8LVswybN` | `animation: _8hKWmbcV .2s ease` |
| `@media(prefers-reduced-motion:reduce) :: ._8LVswybN` | `animation: none` |
| `.IDUzsMDd` | `animation: gr6iDX1U .15s ease` |
| `@media(prefers-reduced-motion:reduce) :: .IDUzsMDd` | `animation: none` |
| `.zUs1hU1n` | `animation: gr6iDX1U .15s ease` |
| `@media(prefers-reduced-motion:reduce) :: .zUs1hU1n` | `animation: none` |
| `.post-branding-top` | `animation: cinema-branding-top-second-frame-mobile` |
| `.post-branding-top` | `animation-duration: 8s` |
| `.post-branding-top` | `animation-timing-function: steps(1,jump-end)` |
| `@media(min-width:360px) :: .post-branding-top` | `animation-name: cinema-branding-top-second-frame-tablet` |
| `@media(min-width:600px) :: .post-branding-top` | `animation-name: none` |
| `.content .reveal-enter-active` | `animation: revealContentFooter .15s ease` |
| `.content .reveal-leave-active` | `animation: revealContentFooter .15s ease reverse` |
| `.app-loaded .news-rates-skeleton` | `animation: skeleton-loading 1s linear alternate infinite` |
| `.app-loaded .skeleton-subsite` | `animation: skeleton-loading 1s linear alternate infinite` |
| `._7Q-tOfLE .ZNrgT1VL` | `animation: -ByFj-Eq 1s linear alternate infinite` |
| `._2EXB2np2 .zLnCKt0P` | `animation: dICush3- 1s linear alternate infinite` |
| `.tabbar--animating` | `animation: var(--tabbar-bounce-animation)` |
| `.tabbar__item--animating .tabbar__icon` | `animation: var(--tabbar-icon-bounce-animation)` |
| `.ce-redactor__loader` | `animation: loading-bar .6s infinite linear` |
| `@media all and (max-width: 1024px) :: .ce-toolbar__content` | `animation: popover-in .25s ease-in` |
| `.ce-toolbox` | `animation: popover-in .25s ease-in` |
| `.cdx-notification__notification-appending div` | `animation: notification .1s infinite ease-in` |
| `.cdx-inline-toolbar` | `animation: popover-in .25s ease-in` |
| `.ce-popover` | `animation: popover-in .25s ease-in` |

| Selector | Transition declaration |
| --- | --- |
| `.widget-popular-comments .comment-item--enter-active` | `transition: opacity .5s ease` |
| `.pswp .pswp__hide-on-close` | `transition: opacity var(--pswp-transition-duration) cubic-bezier(.4,0,.22,1)` |
| `.pswp__button:active,.pswp__button:focus` | `transition: none` |
| `@media(hover:hover) :: .pswp__button:hover` | `transition: none` |
| `.pswp__preloader .pswp__icn` | `transition: opacity .2s linear` |
| `.pswp--zoomed-in .pswp__button--arrow,.pswp--zoomed-in .pswp__counter,.pswp--zoomed-in .ps` | `transition-property: opacity,visibility` |
| `.circular-progress__bar` | `transition: stroke-dashoffset .35s` |
| `.os-size-observer-listener-item-final` | `transition: none` |
| `.os-scrollbar` | `transition: opacity .15s,visibility .15s,top .15s,right .15s,bottom .15s,left .15s` |
| `.os-scrollbar-transitionless` | `transition: none!important` |
| `.os-scrollbar-unusable .os-scrollbar-handle` | `transition: none!important` |
| `.os-scrollbar-track` | `transition: opacity .15s,background-color .15s,border-color .15s` |
| `.os-scrollbar-horizontal .os-scrollbar-handle` | `transition: opacity .15s,background-color .15s,border-color .15s,height .15s` |
| `.os-scrollbar-vertical .os-scrollbar-handle` | `transition: opacity .15s,background-color .15s,border-color .15s,width .15s` |
| `.list-move,.list-enter-active` | `transition: all .5s ease` |
| `.checkbox__control` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear` |
| `.checkbox--checked .checkbox__control` | `transition: background-color 0s linear,border-color 0s linear,box-shadow .1s linear` |
| `.radio__control` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear` |
| `.radio--checked .radio__control` | `transition: background-color 0s linear,border-color 0s linear,box-shadow .1s linear` |
| `.qVPXqM4Z,._3gsu7YJY` | `transition: transform var(--speed) ease-in,opacity var(--speed) ease-out` |
| `.sPsHQ8tA` | `transition-property: var(--swap-properties)` |
| `.sPsHQ8tA` | `transition-duration: var(--swap-dur)` |
| `.sPsHQ8tA` | `transition-timing-function: var(--swap-ease)` |
| `@media(prefers-reduced-motion:reduce) :: .sPsHQ8tA` | `transition: none` |
| `.string-switch__inner--enter-active,.string-switch__inner--leave-active` | `transition: transform .3s 4s ease-out` |
| `.list-item__image[data-v-e311afe3]` | `transition: filter .1s ease-in-out` |
| `.spoiler-layer__overlay[data-v-7c0a970d]` | `transition: opacity .3s ease,backdrop-filter .3s` |
| `.spoiler-layer[data-v-7c0a970d] canvas` | `transition: opacity 1s ease` |
| `@media(hover:hover) @ @media all and (min-width:640px) :: .mclkVNjC` | `transition: opacity .15s` |
| `.KXwyZ5NN` | `transition: opacity .18s cubic-bezier(.22,1,.36,1),transform .18s cubic-bezier(.22,1,.36,1),max-height .18s cubic-bezier(.` |
| `@media(prefers-reduced-motion:reduce) :: .KXwyZ5NN` | `transition: none` |
| `@media(hover:hover) @ @media all and (min-width:640px) :: .NWVvpKY-` | `transition: opacity .15s` |
| `.field__wrapper` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear` |
| `.field__message--enter-active,.field__message--leave-active` | `transition: max-height .2s linear,opacity .2s linear` |
| `.tabs__tab` | `transition: color .15s` |
| `.tabs:after` | `transition: transform var(--v012bc056)` |
| `.andropov-media img,.andropov-media video` | `transition: opacity .2s ease` |
| `.andropov-media__thumbnail` | `transition: opacity .2s ease` |
| `.andropov-external-video--vk .andropov-external-video__play-button:before` | `transition: background .2s,transform .2s` |
| `.animated-image img[data-loaded=true]` | `transition: opacity .1s ease-in-out` |
| `.andropov-video-player-slider__thumb:after` | `transition: all .18s cubic-bezier(.34,1.56,.64,1)` |
| `.andropov-video-player__overlay` | `transition: opacity .1s ease-in-out` |
| `.modal-toggle-enter-active.modal-toggle-surface,.modal-toggle-enter-active .modal-toggle-s` | `transition: transform var(--modal-toggle-open-dur) var(--modal-toggle-ease),opacity var(--modal-toggle-open-dur) var(--mod` |
| `.modal-toggle-leave-active.modal-toggle-surface,.modal-toggle-leave-active .modal-toggle-s` | `transition: transform var(--modal-toggle-close-dur) var(--modal-toggle-ease),opacity var(--modal-toggle-close-dur) var(--m` |
| `@media(prefers-reduced-motion:reduce) :: .modal-toggle-enter-active,.modal-toggle-leave-ac` | `transition: none!important` |
| `.feature-media-move,.feature-media-enter-active,.feature-media-leave-active` | `transition: all .3s ease-in-out` |
| `.p3a3C2tC` | `transition: transform .12s ease-out` |
| `@media(prefers-reduced-motion:reduce) :: .p3a3C2tC` | `transition: none` |
| `@media(prefers-reduced-motion:no-preference) :: .sU8Av-ek` | `transition: height .14s ease-out` |
| `.SNLh35ls` | `transition: background-color var(--volume-slide-duration) ease-out` |
| `@media(hover:hover) :: .SNLh35ls:hover>.-jMeojBW` | `transition-delay: 0s` |
| `@media(prefers-reduced-motion:reduce) :: .SNLh35ls` | `transition: none` |
| `.-jMeojBW` | `transition: width var(--volume-slide-duration) var(--volume-slide-easing),margin var(--volume-slide-duration) var(--volume` |
| `@media(prefers-reduced-motion:reduce) :: .-jMeojBW` | `transition: none` |
| `.reaction-item__icon` | `transition: transform .2s` |
| `@media(prefers-reduced-motion:no-preference) :: .jKptT150` | `transition: height .2s ease-out` |
| `.slide-down-enter-active,.slide-down-leave-active` | `transition: all .15s ease-in-out` |
| `.switch__control` | `transition: transform .1s ease-in-out` |
| `.scroll-to-top__icon` | `transition: transform .18s ease` |
| `.scroll-to-top.fade-enter-active,.scroll-to-top.fade-leave-active` | `transition: opacity .18s ease` |
| `.ZGS7VH52 .andropov-media,.ZGS7VH52 .andropov-media img,.ZGS7VH52 .andropov-media video` | `transition: none!important` |
| `@media(hover:hover)and (pointer:fine) :: .fgbWKMIL .andropov-media` | `transition: transform .15s ease` |
| `@media(hover:hover)and (pointer:fine) @ @media(prefers-reduced-motion:reduce) :: .fgbWKMIL` | `transition: none` |
| `.dQySk398` | `transition: opacity .15s ease` |
| `@media(prefers-reduced-motion:reduce) :: .dQySk398` | `transition: none` |
| `.online-reel-enter-active[data-v-ca27e205],.online-reel-leave-active[data-v-ca27e205]` | `transition: transform var(--speed) ease-in,opacity var(--speed) ease-out` |
| `.block-quiz-option__progress` | `transition: width .2s linear` |
| `.ZmvTvUDc` | `transition: none` |
| `.B5gF1m1s` | `transition: none` |
| `.IDUzsMDd` | `transition: none` |
| `.bUzaQ8yf` | `transition: none` |
| `.HbDE6jXe` | `transition: transform .3s cubic-bezier(.45,1.12,.8,1)` |
| `.U1rfdlTR` | `transition: transform .15s ease-in` |
| `._7N89v0-T` | `transition: transform .22s cubic-bezier(.2,.8,.2,1),opacity .16s` |
| `@media(prefers-reduced-motion:reduce) :: ._7N89v0-T` | `transition: none` |
| `._9NEqifdS,.V-14EdRG` | `transition: opacity .3s ease` |
| `.editor-media-tool__gallery-item` | `transition: opacity .15s ease` |
| `.editor-media-tool__gallery .media-gallery-move` | `transition: transform .25s ease` |
| `@media(hover:hover)and (pointer:fine) :: .S3CvS-ZR>*` | `transition: opacity .15s ease` |
| `@media(hover:hover)and (pointer:fine) @ @media(prefers-reduced-motion:reduce) :: .S3CvS-ZR` | `transition: none` |
| `.gif-pop-enter-active` | `transition: opacity,transform .08s ease` |
| `.gif-pop-leave-active` | `transition: opacity .05s ease` |
| `.distribution--enter-active,.distribution--leave-active` | `transition: opacity .2s` |
| `.bell__button-icon` | `transition: transform .15s ease-out` |
| `.tabbar__icon` | `transition: transform .3s cubic-bezier(.34,1.56,.64,1)` |
| `.bar--bottom` | `transition: transform .25s cubic-bezier(.27,1.01,.53,1.01)` |
| `:root[data-effects=reduced] .bar--bottom` | `transition: none` |
| `.blocker-in-enter-active,.blocker-in-leave-active` | `transition: all .55s ease` |
| `input:-webkit-autofill,input:-webkit-autofill:focus,input:-webkit-autofill:active` | `transition-delay: 9999s` |
| `input:-webkit-autofill,input:-webkit-autofill:focus,input:-webkit-autofill:active` | `transition-property: background-color,color` |
| `@media(hover:hover) :: input:-webkit-autofill:hover` | `transition-delay: 9999s` |
| `@media(hover:hover) :: input:-webkit-autofill:hover` | `transition-property: background-color,color` |
| `.ce-toolbar__plus i` | `transition: -webkit-transform .1s ease-in` |
| `.ce-toolbar__plus i` | `transition: transform .1s ease-in` |
| `.ce-toolbar__plus i` | `transition: transform .1s ease-in,-webkit-transform .1s ease-in` |
| `.ce-toolbar__tools--expanded .ce-toolbar__toolbox-button[data-type=__show-more]` | `transition: none!important` |
| `.ce-toolbox-search` | `transition: background-color .1s linear,border-color .1s linear,-webkit-box-shadow .1s linear` |
| `.ce-toolbox-search` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear` |
| `.ce-toolbox-search` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear,-webkit-box-shadow .1s linear` |
| `.ce-block__actions` | `transition: opacity .15s ease` |
| `.remove-tool .cdx-icon--remove-block` | `transition: -webkit-transform .15s ease` |
| `.remove-tool .cdx-icon--remove-block` | `transition: transform .15s ease` |
| `.remove-tool .cdx-icon--remove-block` | `transition: transform .15s ease,-webkit-transform .15s ease` |
| `.cdx-helper` | `transition: opacity .15s ease` |
| `.cdx-inline-toolbar` | `transition: opacity .15s ease,-webkit-transform .1s ease` |
| `.cdx-inline-toolbar` | `transition: opacity .15s ease,transform .1s ease` |
| `.cdx-inline-toolbar` | `transition: opacity .15s ease,transform .1s ease,-webkit-transform .1s ease` |
| `.cdx-inline-toolbar__input` | `transition: background-color .1s linear,border-color .1s linear,-webkit-box-shadow .1s linear` |
| `.cdx-inline-toolbar__input` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear` |
| `.cdx-inline-toolbar__input` | `transition: background-color .1s linear,border-color .1s linear,box-shadow .1s linear,-webkit-box-shadow .1s linear` |
