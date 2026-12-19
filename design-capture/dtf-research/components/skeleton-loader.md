# Skeletons and loaders

Measured on / at 1440 px. Contact sheet: [_sheets/skeleton-loader.png](_sheets/skeleton-loader.png). Cropped states: [skeleton-loader/](skeleton-loader/) (file names are `<state>--<theme>--<target>.webp`, captured at device scale 2). Raw records: raw/components/skeleton-loader*.json.

Skeleton cards mirror the post card: a 640×248 white island (padding 18 20) with a 40 px circle and 10 px bars (radius 100, #E5E5E5 light, #353436 dark, 12 px apart), pulsing opacity 1 → .5 every second (linear, alternate, infinite) once the app is loaded (`.app-loaded .skeleton`). Unloaded images pulse the same way. The dot loader is three 4 px dots (4 px apart, secondary colour) pulsing .2 → .8. Spinners are a rotating ring (500 ms linear). The infinite-scroll list loader (`.content-list__loader`) was not visible in our runs because the next page arrived before it rendered.

## State coverage

| State | Status | Note |
|---|---|---|
| default | done | skeleton card, dot loader |
| hover | blocked | not interactive |
| focus-visible | blocked | not focusable |
| pressed | blocked | not interactive |
| selected | blocked | not applicable |
| disabled | blocked | not applicable |
| loading | done | pulse timing measured with getAnimations |

## Measurements (generated)


### Measurements: `skeleton-loader` (/ at 1440 px, light; dark colours alongside)

| Part | n | Size (px) | Padding | Margin | Gap | Border | Radius | Background (light / dark) | Text colour (light / dark) | Font size/line weight | Shadow | Other |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| skeletonBar | 3 | 123×10, 27×10, 99×10 |  | 0px 0px 12px 0px |  |  | 100px | #E5E5E5 / #353436 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| skeletonContent | 3 | 640×248 | 18px 20px |  |  |  |  | #FFFFFF / #232324 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| skeletonCircle | 3 | 40×40 |  |  |  |  | 50% | #E5E5E5 / #353436 | #000000 / #C9CCCF | 17px/26px 400 |  | transition all |
| dotLoader | 1 | 20×4 |  |  |  |  |  | transparent / transparent | #000000 / #C9CCCF | 17px/26px 400 |  | position absolute; transition all |
| dotItem | 3 | 4×4 |  | 0px 4px 0px 0px |  |  | 50% | #595959 / #969C9D | #000000 / #C9CCCF | 17px/26px 400 |  | opacity 0.786559; transition all |
| listLoader | 0 | not visible (`.content-list__loader`) | | | | | | | | | | |

Other recorded states (raw values in the JSON): `skeletonAnimation`, `infiniteLoading`

Crops: [default--dark--1.webp](skeleton-loader/default--dark--1.webp), [default--dark--2.webp](skeleton-loader/default--dark--2.webp), [default--light--1.webp](skeleton-loader/default--light--1.webp), [default--light--2.webp](skeleton-loader/default--light--2.webp), [loading--dark--1.webp](skeleton-loader/loading--dark--1.webp), [loading--light--1.webp](skeleton-loader/loading--light--1.webp)

