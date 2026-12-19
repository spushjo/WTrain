# Dropdown menus

Measured on / (feed date selector) and comments sort, 1440 px. Contact sheet: [_sheets/dropdown.png](_sheets/dropdown.png). Cropped states: [dropdown/](dropdown/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/dropdown*.json.

Dropdowns use the popover surface above with a context list: option rows 34 px tall, radius 18, padding-left 10, 15/22 text; the current option is marked with the #F2F2F2 row background (`context-list-option--selected`), the same colour as hover. Opening and closing animate as in tooltip-popover.md. Escape did not close the date dropdown in our runs (clicking outside did); arrow keys did not move a highlight (the `date-option-keyboard` record shows no change).

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | date and comments-sort dropdowns |
| hover | done | option row #F2F2F2 |
| focus-visible | done | Chromium default focus ring (outline auto 1px, #101010 light / #EEEEEE dark); dtf defines no focus style on the trigger; options are not keyboard-navigable |
| pressed | done |  |
| selected | done | current option: #F2F2F2 row background |
| disabled | blocked | no disabled variant exists for this component in the logged-out UI |
| loading | blocked | this component has no loading state of its own |

## Measurements (generated)


### Measurements: `dropdown` (/ at 1440 px, light; dark colours alongside)


Other recorded states (raw values in the JSON): `date-open`, `date-options`, `date-option-hover`, `date-option-keyboard`, `date-closed`

### Measurements: `dropdown@comments` (/games/5475500-igry-s-zimney-atmosferoy at 1440 px, light; dark colours alongside)


Other recorded states (raw values in the JSON): `comments-sort-open`, `comments-sort-options`

Crops: [comments-sort-open--dark--comments-1.webp](dropdown/comments-sort-open--dark--comments-1.webp), [comments-sort-open--light--comments-1.webp](dropdown/comments-sort-open--light--comments-1.webp), [date-open--dark--1.webp](dropdown/date-open--dark--1.webp), [date-open--light--1.webp](dropdown/date-open--light--1.webp), [date-option-hover--dark--1.webp](dropdown/date-option-hover--dark--1.webp), [date-option-hover--light--1.webp](dropdown/date-option-hover--light--1.webp), [date-option-keyboard--dark--1.webp](dropdown/date-option-keyboard--dark--1.webp), [date-option-keyboard--light--1.webp](dropdown/date-option-keyboard--light--1.webp)

