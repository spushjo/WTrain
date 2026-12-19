# Icons: style description

This page describes dtf's icon style so WTrain can choose or draw a set that feels like it. It deliberately contains no path data and no copied SVG; dtf's icon artwork is not ours to ship. Evidence is in raw/icons.json (368 rendered icons, sizes, hosts and colours on four pages at 1440 and 390 px), raw/icon-symbols.json (attribute statistics of the 207 symbols in the sprite, without geometry) and a pixel measurement of 18 icons rendered at 4x (scratch only, not kept).

## Delivery and canvases

Nearly every icon is a `<svg class="icon icon--NAME"><use href="/assets/spritemap.<hash>.svg#sprite-NAME">` reference into one external sprite of 207 symbols. Symbols are drawn on square canvases: 24×24 for 91 of them, 20×20 for 49, 16×16 for 42, 28×28 for 9 (the mobile tab bar's "thin" family), and a handful at 12, 22 and 8. The logo and a few brand marks are inline SVG; Lottie is used for a few animated stickers (the gift icon wiggle and reaction animations).

## Construction: outline look, built from fills

The icons look like stroked outline icons, but they are shipped as filled shapes: 200 of 207 symbols use only fills (78 of them with `fill-rule: evenodd`), and only 7 use real strokes (2 px or 1.5 px with round caps and joins). In other words the designers drew strokes with round caps and joins and then outlined them. Monochrome symbols inherit `currentColor`, so an icon always takes the text colour of its host and changes colour with it on hover or when active. Multi-colour fills appear only in third-party brand marks (store badges, social login) and in a few emoji-like stickers.

Measured optical stroke weight (distance-transform median across the shape, at 4x): 2.0 px on 24 px icons (feed, clock, discovery, pen, search), 1.9 px on 20 px icons (eye, bookmark, reply, repost) and on the 28 px "thin" tab-bar icons, and about 1.4 px on the 16 px compact comment counter and on the reaction "plus". So the weight stays near 2 px across 20–28 px and steps down slightly at 16 px; the "thin" tab-bar set is not thinner in absolute terms, it just sits on a larger canvas. Corners are rounded throughout, terminals are round, and shapes are geometric with generous counters (a circle-based clock and compass, a rounded-square house and chat bubble). Active navigation items swap to the accent colour rather than to a filled variant; the only solid glyphs are small 12 px markers (`pen_solid` for "edited", the store badges) and the 22 px editorial tick.

## Sizes by context

| Context | Rendered size | Colour (light) | Notes |
|---|---|---|---|
| Left navigation items (desktop) | 24 px, 12 px gap to label | #595959, active item #0B5DD7 | Icon box 24×24 inside a 48 px tall pill |
| Header buttons (search, write) | 24 px | #000 | Search button is icon-only (no visible text) |
| Mobile tab bar | 28 px (one 24 px exception) | #000, active #19A3FF (a lighter blue than the link accent) | Five items in a 358×50 floating bar |
| Post footer counters (comments, views, bookmark, repost, reply) | 20 px; 16 px in compact counters (headline list) | #000 | Count text next to the icon |
| Reaction pills | 20 px emoji/sticker, plus icon 20 px | #595959 for the plus | |
| Small buttons (`button--size-s`, e.g. summary) | 16 px | #000 | |
| Nav group heading chevron | 16 px, hidden until hover | #595959 | Fades in over 150 ms |
| Inline meta markers (edited, app source) | 12 px | #595959 | |
| Editorial tick after titles | 22 px | brand #1793E6 | |

At 390 px the same sizes are used (16/20/24) except the tab bar's 28 px set, so dtf does not scale icons up for touch; the larger hit area comes from the button around the icon.

## What WTrain should take from this

Use one outline icon family with round caps and joins and a 2 px optical stroke at 20–24 px (about 1.5 px at 16 px), monochrome and coloured with `currentColor`, on 16/20/24 px canvases, with a 28 px variant for a bottom tab bar if WTrain has one. Indicate the active state with colour (accent) and, to beat dtf on accessibility, also with a non-colour cue such as a filled pill behind the item or a weight change. Icon-only buttons need an accessible name (dtf's search button and several icon buttons lack visible text; see accessibility.md). Open-source sets with this character include Tabler Icons (2 px stroke, round joins) and Lucide; either one matches the weight and corner style measured here.
