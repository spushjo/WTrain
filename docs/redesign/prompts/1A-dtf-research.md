# Prompt 1A — dtf.ru design research (Claude Code, fresh session, /effort high)

<context>
We are redesigning WTrain, a self-hosted workout log in this repository, so that its whole visual system follows the design language of https://dtf.ru. A designer (Claude Design) will build the new design system and every screen from the reference pack you produce. The designer cannot open dtf.ru, inspect its CSS or watch its animations, so this pack is everything it will know about the reference. Impressions from screenshots drift toward generic defaults; measured values do not. That is why every number in the pack must come from computed styles, stylesheets or recordings, with its source noted.
</context>

<deliverable>
A folder design-capture/dtf-research/ containing:

- README.md: one page on dtf's design principles as the measurements show them (density, hierarchy, use of color, shape language, motion character), the 15 most important tokens, the file map, and a "read these first" list of at most 10 files for the designer.
- design-tokens.json: the inferred system in W3C Design Tokens (DTCG) format, with light and dark values, plus a `$extensions.source` note on each token saying where it was measured.
- tokens-raw.json: every CSS custom property per theme scope, every @font-face family/weight (names only), every @media breakpoint.
- scales.md: frequency-sorted inventories of colors (with where each is used, per theme), type combinations, spacing values, radii and shadows. Give the inferred scale for each, the outliers, and contrast ratios for the main text/background pairs. Where two scales fit the data (say a 4 px grid and an 8 px grid), note both with a confidence level and the evidence for each.
- layout.md: a measured table per viewport (columns, gutters, max widths, side padding, sticky/fixed elements, header and bottom-bar scroll behaviour), with a simple ASCII diagram.
- components/<name>.md for each component: anatomy, measurements and every reachable state, with cropped screenshots per state in components/<name>/, and one contact sheet per component group (components/_sheets/*.png).
- icons.md: icon style (canvas sizes, stroke width, caps/joins, fill vs stroke, sizes in nav vs buttons), described, not copied.
- motion/motion.md: a catalogue table (element, trigger, properties, duration, easing, delay, clip file), plus .webm clips (10 s or less) and key-frame strips.
- accessibility.md: focus indicator style, mobile target sizes, and contrast or target-size shortfalls, because WTrain has to exceed dtf here.
- pages/: full-page screenshots, named <page>--<viewport>--<theme>.webp.
- gaps.md: everything you couldn't capture, and why.
- INDEX.md: every file.

The research is done when every item in research-state.json (below) is either done or blocked with a stated reason, the verification pass has run, and the whole folder is at most about 150 MB (WebP or JPEG at quality 85, longest side 1920 px).
</deliverable>

<scope>
Pages: home feed (Popular), /new, a long-read article (images, captions, blockquote, table of contents, separators, embeds), a short news post, an article with its comments fully expanded, a topic page such as /games, a user profile, /discovery, /settings/appearance, the search UI, the sign-in modal (open and close only), and a 404. Discover the article, profile and topic URLs from the home page.

Viewports: 1920, 1440, 1280, 1024, 768, 390 and 360 px wide.

Themes: light and dark through Playwright's colorScheme emulation (the site follows the system theme by default).

Components, each sampled at 3 or more instances, with these states where you can reach them while logged out: default, hover, focus-visible (keyboard Tab), pressed (mouse down), selected/active, disabled, loading:
- header and its buttons;
- left nav item and group heading;
- feed tabs and date selector;
- headline-list card;
- post card and its parts (author line, chips, title, lead, media, "show more", reaction pills, footer counters, pinned comment);
- right-rail widget;
- article typography (h1, h2, body, links, blockquote with caption, figure caption, lists, table of contents, separator);
- sticky floating action pill;
- comments (thread, nesting, reply box unfocused and focused);
- avatars and badges;
- tooltips and popovers;
- dropdown menus;
- modals;
- toasts;
- cookie banner;
- settings radio list;
- theme preview tiles;
- search;
- mobile bottom tab bar;
- mobile tabs;
- skeletons and loaders.

For each sample, record from getComputedStyle: box size, padding, margin, gap, border, radius, background, color, font family/size/weight/line-height/letter-spacing, box-shadow, opacity, backdrop-filter, transition and z-index.

Motion to record: hover on nav, buttons and cards; "show more" on a post and on the headline list; nav group collapse; dropdown open/close; sign-in modal open/close; search open; image lightbox; header and bottom bar on scroll down and up; infinite-scroll loading; the sticky action pill appearing on an article; theme switch, if possible without login. Also walk every stylesheet for transition declarations and @keyframes rules.
</scope>

<how_to_work>
- Tools. Write a small Playwright (Node, Chromium) toolkit in design-capture/dtf-research/scripts/. Use Python with Pillow/OpenCV for cropping, contact sheets, colour sampling and pixel measurement.
- Progress state. Before capturing anything, write design-capture/dtf-research/research-state.json listing every page × viewport × theme, every component × state, and every motion item, each with status todo / done / blocked and a note. Update it as you go. If your context is compacted or a session ends, resume from this file and the folder contents rather than starting over. Keep running notes, including open hypotheses and confidence levels, in research-notes.md.
- Subagents. Independent groups (pages, component groups, motion) can go to subagents. Each writes only to its own files and returns a five-line summary. Run at most two browser sessions against dtf.ru at the same time, with a 1–2 s pause between page loads, to keep the load on their site light.
- Measure, then cross-check. Treat computed styles as the primary source. Where a value looks surprising, confirm it by cropping and zooming the screenshot and measuring pixels.
- Ground rules, and why. Stay logged out on public pages, and don't submit forms, vote, react, follow or post: we only need to look, and writing actions would touch other people's content. Record font names, measurements and styles, but don't save DTF's font files, icon SVG paths, logos or images as reusable assets: we're adopting a design language, not their identity, and those assets aren't ours to ship. Screenshots are for internal reference only.
- Verification. When capture is complete, start a fresh subagent that hasn't seen your work. Have it re-measure 15 randomly chosen values from fresh page loads and compare them with the pack. Record its results in verification.md, and fix or flag every mismatch.
- Evidence. In your final message, give the commands you ran for the verification pass and their output summary, the counts from research-state.json (done / blocked), the folder size and the README's "read these first" list.
</how_to_work>

Start by reading this repository's docs/spec/05-ux-and-design.md for a few minutes, so you know which dtf patterns WTrain will need most (feed, cards, nav, chips, sticky action bar, settings, motion). Then build research-state.json and begin.
