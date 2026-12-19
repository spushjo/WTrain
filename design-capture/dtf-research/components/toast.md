# Toasts

Measured on / at 1440 px (share → copy link). Contact sheet: [_sheets/toast.png](_sheets/toast.png). Cropped states: [toast/](toast/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/toast*.json.

Copying a post link from the share popover shows a toast: 320×44, radius 22, padding-left 10, the same white popover surface and floating shadow (`0 4px 20px rgba(0,0,0,.08), 0 0 1px rgba(0,0,0,.16)`) with black text, entering through a `list-enter` transition, stacking in `.alerts-container`. It disappears after a few seconds (still visible at 4 s in our run, gone later). Copying a link is a local clipboard action, so it was the one toast we could trigger without writing anything.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | copy-link toast |
| hover | blocked | toast has no hover style |
| focus-visible | blocked | toast is not focusable |
| pressed | blocked | not interactive |
| selected | blocked | not applicable |
| disabled | blocked | not applicable |
| loading | blocked | not applicable |

## Measurements (generated)


### Measurements: `toast` (/ at 1440 px, light; dark colours alongside)


Other recorded states (raw values in the JSON): `sharePopover`, `toast`, `toastAfter4s`

Crops: [share-popover--dark--1.webp](toast/share-popover--dark--1.webp), [share-popover--light--1.webp](toast/share-popover--light--1.webp), [toast--dark--1.webp](toast/toast--dark--1.webp), [toast--light--1.webp](toast/toast--light--1.webp)

