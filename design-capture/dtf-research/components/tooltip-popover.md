# Tooltips and popovers

Measured on / at 1440 px. Contact sheet: [_sheets/tooltip-popover.png](_sheets/tooltip-popover.png). Cropped states: [tooltip-popover/](tooltip-popover/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/tooltip-popover*.json.

dtf has no small dark tooltips; hover and click both open the same white popover surface: radius 28.656 px (24 px smoothed), the floating shadow `0 4px 20px rgba(0,0,0,.08), 0 0 1px rgba(0,0,0,.16)`, entering with `modal-toggle-enter` (opacity 0 → 1, scale .96 → 1, 180 ms, `cubic-bezier(.22,1,.36,1)`) and leaving in 150 ms. Captured instances: showcase list, "edited" marker, reaction list, the add-reaction picker, share menu, topic card and author card. Menu rows are context-list options: 34 px tall, radius 18, hover #F2F2F2, pressed scale .98.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | seven popovers |
| hover | done | opening on hover (showcase, reactions, author) and row hover |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style |
| pressed | done | row press: scaleOption keyframes .98 |
| selected | blocked | no selected rows in these popovers |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `tooltip-popover` (/ at 1440 px, light; dark colours alongside)


Other recorded states (raw values in the JSON): `showcase`, `modified`, `reaction`, `reaction-add`, `share`, `topic`, `author`

Crops: [author-hover--dark--1.webp](tooltip-popover/author-hover--dark--1.webp), [author-hover--dark--2.webp](tooltip-popover/author-hover--dark--2.webp), [author-hover--light--1.webp](tooltip-popover/author-hover--light--1.webp), [author-hover--light--2.webp](tooltip-popover/author-hover--light--2.webp), [author-item-hover--dark--1.webp](tooltip-popover/author-item-hover--dark--1.webp), [author-item-hover--light--1.webp](tooltip-popover/author-item-hover--light--1.webp), [modified-hover--dark--1.webp](tooltip-popover/modified-hover--dark--1.webp), [modified-hover--dark--2.webp](tooltip-popover/modified-hover--dark--2.webp), [modified-hover--light--1.webp](tooltip-popover/modified-hover--light--1.webp), [modified-hover--light--2.webp](tooltip-popover/modified-hover--light--2.webp), [reaction-add-click--dark--1.webp](tooltip-popover/reaction-add-click--dark--1.webp), [reaction-add-click--dark--2.webp](tooltip-popover/reaction-add-click--dark--2.webp), [reaction-add-click--light--1.webp](tooltip-popover/reaction-add-click--light--1.webp), [reaction-add-click--light--2.webp](tooltip-popover/reaction-add-click--light--2.webp), [reaction-add-item-hover--dark--1.webp](tooltip-popover/reaction-add-item-hover--dark--1.webp), [reaction-add-item-hover--light--1.webp](tooltip-popover/reaction-add-item-hover--light--1.webp), [reaction-hover--dark--1.webp](tooltip-popover/reaction-hover--dark--1.webp), [reaction-hover--dark--2.webp](tooltip-popover/reaction-hover--dark--2.webp), [reaction-hover--light--1.webp](tooltip-popover/reaction-hover--light--1.webp), [reaction-hover--light--2.webp](tooltip-popover/reaction-hover--light--2.webp), [reaction-item-hover--dark--1.webp](tooltip-popover/reaction-item-hover--dark--1.webp), [reaction-item-hover--light--1.webp](tooltip-popover/reaction-item-hover--light--1.webp), [share-click--dark--1.webp](tooltip-popover/share-click--dark--1.webp), [share-click--dark--2.webp](tooltip-popover/share-click--dark--2.webp), [share-click--light--1.webp](tooltip-popover/share-click--light--1.webp), [share-click--light--2.webp](tooltip-popover/share-click--light--2.webp), [share-item-hover--dark--1.webp](tooltip-popover/share-item-hover--dark--1.webp), [share-item-hover--light--1.webp](tooltip-popover/share-item-hover--light--1.webp), [topic-hover--dark--1.webp](tooltip-popover/topic-hover--dark--1.webp), [topic-hover--dark--2.webp](tooltip-popover/topic-hover--dark--2.webp), [topic-hover--light--1.webp](tooltip-popover/topic-hover--light--1.webp), [topic-hover--light--2.webp](tooltip-popover/topic-hover--light--2.webp)

