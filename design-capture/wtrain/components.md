# Components (BEM blocks)

Every block in the two block tables of `docs/spec/05-ux-and-design.md`, "Components and BEM blocks" (the first table: blocks proven in the mockups; the second: blocks the app needs that the mockups do not show). For each: its Vue component, its Storybook stories (images in `storybook/`, `<story-id>--light.webp` and `--dark.webp`), its contact sheet, and the captured screens on which the block is present in the DOM (from `coverage.json` → `blocks`; each screen exists as `screens/<id>--{1280x800,pixel7}--{light,dark}.webp`).

## `app-shell`

Component `AppShell.vue` in `widgets/app-shell` (F-011). 05 table 1: `__skip`, `__main`, `__main--focused`, `__columns`, `__column--wide`, `__column--narrow`. 05 says it is used on: Every signed-in route.

Contact sheet: [widgets--app-shell--AppShell.webp](storybook/_sheets/widgets--app-shell--AppShell.webp).

Stories: `widgets-app-shell-appshell--default`.

Screens (117): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`, `setup--step1-password`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--before-prefill`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `exercises--default`, `exercises--show-archived`, `exercises--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--no-sessions`, `exercise--loading-title`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `data--default`, `not-found--default`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `log--loading`, `log--error`, `log--offline-cached`, `log--offline-uncached`, `workout--loading`, `workout--error`, `workout--offline-cached`, `workout--offline-uncached`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `exercises--loading`, `exercises--error`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--loading`, `exercise--error`, `exercise--offline-cached`, `exercise--offline-uncached`, `exercise-edit--loading`, `exercise-edit--error`, `exercise-edit--offline-cached`, `exercise-edit--offline-uncached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `nav-bar`

Component `NavBar.vue` in `widgets/app-shell` (F-011). 05 table 1: `__brand`, `__item`, `__item--active`, `__icon`. 05 says it is used on: Bottom bar under `lg`, side bar from `lg`.

Contact sheet: [widgets--app-shell--NavBar.webp](storybook/_sheets/widgets--app-shell--NavBar.webp).

Stories: `widgets-app-shell-navbar--desktop`, `widgets-app-shell-navbar--exercises`, `widgets-app-shell-navbar--history`, `widgets-app-shell-navbar--phone`, `widgets-app-shell-navbar--settings`, `widgets-app-shell-navbar--today`.

Screens (86): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `exercises--default`, `exercises--show-archived`, `exercises--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--no-sessions`, `exercise--loading-title`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `data--default`, `not-found--default`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `workout--loading`, `workout--error`, `workout--offline-cached`, `workout--offline-uncached`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `exercises--loading`, `exercises--error`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--loading`, `exercise--error`, `exercise--offline-cached`, `exercise--offline-uncached`, `exercise-edit--loading`, `exercise-edit--error`, `exercise-edit--offline-cached`, `exercise-edit--offline-uncached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `page-header`

Component `PageHeader.vue` in `shared/ui` (F-005). 05 table 1: `__eyebrow`, `__title`, `__meta`, `__actions`, `--compact`. 05 says it is used on: Every screen.

Contact sheet: [shared--ui--PageHeader.webp](storybook/_sheets/shared--ui--PageHeader.webp).

Stories: `shared-ui-pageheader--compact`, `shared-ui-pageheader--default`, `shared-ui-pageheader--with-meta-and-actions`.

Screens (111): `setup--step1-password`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--before-prefill`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `exercises--default`, `exercises--show-archived`, `exercises--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--no-sessions`, `exercise--loading-title`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `data--default`, `not-found--default`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `log--loading`, `log--error`, `log--offline-cached`, `log--offline-uncached`, `workout--loading`, `workout--error`, `workout--offline-cached`, `workout--offline-uncached`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `exercises--loading`, `exercises--error`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--loading`, `exercise--error`, `exercise--offline-cached`, `exercise--offline-uncached`, `exercise-edit--loading`, `exercise-edit--error`, `exercise-edit--offline-cached`, `exercise-edit--offline-uncached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `panel`

Component `AppPanel.vue` in `shared/ui` (F-005). 05 table 1: `__header`, `__title`, `__meta`, `__link`, `__body`, `__footer`, `--hero`, `--flush`. 05 says it is used on: Every grouped section.

Contact sheet: [shared--ui--AppPanel.webp](storybook/_sheets/shared--ui--AppPanel.webp).

Stories: `shared-ui-apppanel--default`, `shared-ui-apppanel--flush`, `shared-ui-apppanel--hero`, `shared-ui-apppanel--untitled`, `shared-ui-apppanel--with-link`, `shared-ui-apppanel--with-meta`.

Screens (69): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`, `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `exercises--default`, `exercises--show-archived`, `exercises--empty`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--no-sessions`, `exercise--loading-title`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `data--default`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `workout--offline-cached`, `exercises--loading`, `exercises--error`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--loading`, `exercise--error`, `exercise--offline-cached`, `exercise--offline-uncached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `button`

Component `AppButton.vue` in `shared/ui` (F-005). 05 table 1: `--primary`, `--secondary`, `--ghost`, `--large`, `--block`, `--busy`. 05 says it is used on: Everywhere.

Contact sheet: [shared--ui--AppButton.webp](storybook/_sheets/shared--ui--AppButton.webp).

Stories: `shared-ui-appbutton--block`, `shared-ui-appbutton--busy`, `shared-ui-appbutton--disabled`, `shared-ui-appbutton--download`, `shared-ui-appbutton--ghost`, `shared-ui-appbutton--large`, `shared-ui-appbutton--link`, `shared-ui-appbutton--primary`, `shared-ui-appbutton--secondary`.

Screens (104): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`, `setup--step1-password`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--no-insights`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--before-prefill`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `history--load-more`, `history--next-page-error`, `history--empty`, `exercises--default`, `exercises--show-archived`, `exercises--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--no-sessions`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `data--default`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `log--loading`, `log--error`, `log--offline-cached`, `log--offline-uncached`, `workout--error`, `workout--offline-cached`, `workout--offline-uncached`, `history--error`, `history--offline-uncached`, `exercises--loading`, `exercises--error`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--error`, `exercise--offline-cached`, `exercise--offline-uncached`, `exercise-edit--error`, `exercise-edit--offline-cached`, `exercise-edit--offline-uncached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `badge`

Component `AppBadge.vue` in `shared/ui` (F-005). 05 table 1: `--neutral`, `--pr`, `--tentative`, `--established`. 05 says it is used on: "next", "New best", trend reliability.

Contact sheet: [shared--ui--AppBadge.webp](storybook/_sheets/shared--ui--AppBadge.webp).

Stories: `shared-ui-appbadge--established`, `shared-ui-appbadge--neutral`, `shared-ui-appbadge--personal-record`, `shared-ui-appbadge--tentative`.

Screens (28): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--hero-timed`, `today--no-insights`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--editing`, `workout--delete-dialog`, `exercises--show-archived`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `today--offline-cached`, `workout--offline-cached`, `exercise--offline-cached`, `security--offline-cached`.

## `stat`

Component `StatValue.vue` in `shared/ui` (F-005). 05 table 1: `__label`, `__value`, `__unit`, `__delta`, `__delta--positive`, `__delta--negative`, `--hero`. 05 says it is used on: Hero target, exercise stats.

Contact sheet: [shared--ui--StatValue.webp](storybook/_sheets/shared--ui--StatValue.webp).

Stories: `shared-ui-statvalue--default`, `shared-ui-statvalue--hero`, `shared-ui-statvalue--negative`, `shared-ui-statvalue--positive`, `shared-ui-statvalue--without-unit`.

Screens (13): `today--default`, `today--weekly-table`, `today--picker-open`, `today--hero-timed`, `today--no-insights`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `today--offline-cached`, `exercise--offline-cached`.

## `stat-grid`

Component `StatGrid.vue` in `shared/ui` (F-005). 05 table 1: none. 05 says it is used on: Exercise progress header.

Contact sheet: [shared--ui--StatGrid.webp](storybook/_sheets/shared--ui--StatGrid.webp).

Stories: `shared-ui-statgrid--four-stats`.

Screens (7): `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--offline-cached`.

## `target-sets`

Component `TargetSets.vue` in `entities/analytics` (F-042). 05 table 1: `__set`, `__index`, `__reps`. 05 says it is used on: Hero, Next time.

Contact sheet: [entities--analytics--TargetSets.webp](storybook/_sheets/entities--analytics--TargetSets.webp).

Stories: `entities-analytics-targetsets--reps`, `entities-analytics-targetsets--timed`.

Screens (13): `today--default`, `today--weekly-table`, `today--picker-open`, `today--hero-timed`, `today--no-insights`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `today--offline-cached`, `exercise--offline-cached`.

## `since-list`

Component `SinceList.vue` in `pages/today` (F-042). 05 table 1: `__item`, `__name`, `__last`, `__days`, `__days-unit`. 05 says it is used on: Today.

Contact sheet: [pages--today--SinceList.webp](storybook/_sheets/pages--today--SinceList.webp).

Stories: `pages-today-sincelist--fixture`, `pages-today-sincelist--today-and-not-trained`.

Screens (8): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--hero-timed`, `today--no-insights`, `today--offline-cached`.

## `insight-list`

Component `InsightList.vue` in `entities/analytics` (F-042). 05 table 1: `__item`, `__item--pr`, `__item--trend-down`, `__icon`, `__text`, `__headline` (the card's link), `__detail`. 05 says it is used on: Today, Breaks.

Contact sheet: [entities--analytics--InsightList.webp](storybook/_sheets/entities--analytics--InsightList.webp).

Stories: `entities-analytics-insightlist--fixture`, `entities-analytics-insightlist--long-break-and-up`.

Screens (8): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--offline-cached`.

## `week-bars`

Component `WeekBars.vue` in `pages/today` (F-042). 05 table 1: `__svg`, `__grid`, `__axis`, `__bar`, `__bar--incomplete`, `__value`, `__note`. 05 says it is used on: Today.

Contact sheet: [pages--today--WeekBars.webp](storybook/_sheets/pages--today--WeekBars.webp).

Stories: `pages-today-weekbars--all-complete`, `pages-today-weekbars--empty`, `pages-today-weekbars--fixture`, `pages-today-weekbars--table`.

Screens (9): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--no-insights`, `today--offline-cached`.

## `chart`

Component `ProgressChart.vue` in `pages/exercise-progress` (F-043). 05 table 1: `__legend`, `__key`, `__swatch`, `__swatch--pr`, `__swatch--gap`, `__plot`, `__plot--narrow`, `__plot--wide`, `__svg`, `__grid`, `__axis`, `__gap`, `__line`, `__dot`, `__dot--pr`, `__label`, `__tooltip`, `__tooltip--start`, `__tooltip--end`, `__note`. 05 says it is used on: Exercise progress.

Contact sheet: [pages--exercise-progress--ProgressChart.webp](storybook/_sheets/pages--exercise-progress--ProgressChart.webp).

Stories: `pages-exercise-progress-progresschart--focused`, `pages-exercise-progress-progresschart--one-session`, `pages-exercise-progress-progresschart--pull-up`, `pages-exercise-progress-progresschart--timed-with-skipped`.

Screens (6): `exercise--default`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--offline-cached`.

## `trend-note`

Component `TrendNote.vue` in `pages/exercise-progress` (F-043). 05 table 1: `__text`, `__meta`. 05 says it is used on: Exercise progress.

Contact sheet: [pages--exercise-progress--TrendNote.webp](storybook/_sheets/pages--exercise-progress--TrendNote.webp).

Stories: `pages-exercise-progress-trendnote--established`, `pages-exercise-progress-trendnote--flat`, `pages-exercise-progress-trendnote--not-enough-data`, `pages-exercise-progress-trendnote--tentative`, `pages-exercise-progress-trendnote--timed`.

Screens (7): `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--offline-cached`.

## `data-table`

Component `DataTable.vue` in `shared/ui` (F-005). 05 table 1: `__head`, `__head--numeric`, `__row`, `__row--gap`, `__cell`, `__cell--numeric`, `__cell--date`. 05 says it is used on: Sessions, chart table views.

Contact sheet: [shared--ui--DataTable.webp](storybook/_sheets/shared--ui--DataTable.webp).

Stories: `shared-ui-datatable--empty`, `shared-ui-datatable--with-gap-row`.

Screens (8): `today--weekly-table`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--offline-cached`.

## `set-list`

Component `SetList.vue` in `pages/log` (F-017). 05 table 1: `__item`, `__item--current`, `__item--pending`, `__item--upcoming`, `__item--failed` (F-031, status in `negative`), `__row` (a button for a logged set), `__index`, `__value`, `__unit`, `__detail`, `__status`, `__icon`, `__action` (F-031, the Retry `AppButton`). 05 says it is used on: Log session.

Contact sheet: [pages--log--SetList.webp](storybook/_sheets/pages--log--SetList.webp).

Stories: `pages-log-setlist--added-load-by-side`, `pages-log-setlist--all-logged`, `pages-log-setlist--external-load`, `pages-log-setlist--first-set`, `pages-log-setlist--logging`, `pages-log-setlist--not-saved`, `pages-log-setlist--prefilled`, `pages-log-setlist--timed`.

Screens (15): `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `log--offline-cached`.

## `stepper`

Component `NumberStepper.vue` in `shared/ui` (F-005). 05 table 1: `__label`, `__target`, `__control`, `__button`, `__value`, `__unit`, `--compact`. 05 says it is used on: Log session, workout edit, exercise form.

Contact sheet: [shared--ui--NumberStepper.webp](storybook/_sheets/shared--ui--NumberStepper.webp).

Stories: `shared-ui-numberstepper--at-minimum`, `shared-ui-numberstepper--compact`, `shared-ui-numberstepper--default`, `shared-ui-numberstepper--duration`.

Screens (20): `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `workout--editing`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `log--offline-cached`, `exercise-edit--offline-cached`.

## `segmented`

Component `SegmentedControl.vue` in `shared/ui` (F-005). 05 table 1: `__legend`, `__options`, `__option`, `__option--selected`. 05 says it is used on: RIR, side, the Log screen's exercise, units, theme, exercise form.

Contact sheet: [shared--ui--SegmentedControl.webp](storybook/_sheets/shared--ui--SegmentedControl.webp).

Stories: `shared-ui-segmentedcontrol--default`, `shared-ui-segmentedcontrol--two-options`.

Screens (28): `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `log--offline-cached`, `exercise-edit--offline-cached`, `settings--offline-cached`.

## `rest-timer`

Component `RestTimer.vue` in `pages/log` (F-018). 05 table 1: `__label`, `__time`, `__actions`, `__button`, `--done`. 05 says it is used on: Log session.

Contact sheet: [pages--log--RestTimer.webp](storybook/_sheets/pages--log--RestTimer.webp).

Stories: `pages-log-resttimer--done`, `pages-log-resttimer--running`.

Screens (2): `log--resting`, `log--rest-over`.

## `action-bar`

Component `ActionBar.vue` in `shared/ui` (F-005). 05 table 1: `__secondary`. 05 says it is used on: Log session.

Contact sheet: [shared--ui--ActionBar.webp](storybook/_sheets/shared--ui--ActionBar.webp).

Stories: `shared-ui-actionbar--primary-only`, `shared-ui-actionbar--with-secondary`.

Screens (15): `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `log--offline-cached`.

## `connection-banner`

Component `ConnectionBanner.vue` in `widgets/app-shell` (F-031). 05 table 1: `__icon`, `__link`, `--offline`, `--syncing`, `--signed-out`, `--failed`. 05 says it is used on: Every signed-in route.

Contact sheet: [widgets--app-shell--ConnectionBanner.webp](storybook/_sheets/widgets--app-shell--ConnectionBanner.webp).

Stories: `widgets-app-shell-connectionbanner--failed`, `widgets-app-shell-connectionbanner--offline`, `widgets-app-shell-connectionbanner--online`, `widgets-app-shell-connectionbanner--signed-out`, `widgets-app-shell-connectionbanner--syncing`.

Screens (22): `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `today--offline-cached`, `today--offline-uncached`, `log--offline-cached`, `log--offline-uncached`, `workout--offline-cached`, `workout--offline-uncached`, `history--offline-cached`, `history--offline-uncached`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--offline-cached`, `exercise--offline-uncached`, `exercise-edit--offline-cached`, `exercise-edit--offline-uncached`, `settings--offline-cached`, `settings--offline-uncached`, `security--offline-cached`, `security--offline-uncached`.

## `visually-hidden`

Component `VisuallyHidden.vue` in `shared/ui` (F-005). 05 table 1: none. 05 says it is used on: Text for screen readers only.

Contact sheet: [shared--ui--VisuallyHidden.webp](storybook/_sheets/shared--ui--VisuallyHidden.webp).

Stories: `shared-ui-visuallyhidden--default`.

Screens (117): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`, `setup--step1-password`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--before-prefill`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `exercises--default`, `exercises--show-archived`, `exercises--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `exercise--default`, `exercise--table-view`, `exercise--dot-tooltip`, `exercise--timed`, `exercise--unilateral`, `exercise--trend-not-shown`, `exercise--no-sessions`, `exercise--loading-title`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `data--default`, `not-found--default`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `log--loading`, `log--error`, `log--offline-cached`, `log--offline-uncached`, `workout--loading`, `workout--error`, `workout--offline-cached`, `workout--offline-uncached`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `exercises--loading`, `exercises--error`, `exercises--offline-cached`, `exercises--offline-uncached`, `exercise--loading`, `exercise--error`, `exercise--offline-cached`, `exercise--offline-uncached`, `exercise-edit--loading`, `exercise-edit--error`, `exercise-edit--offline-cached`, `exercise-edit--offline-uncached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `form-field`

Component `FormField.vue` in `shared/ui` (F-008). 05 table 2: Label, control slot, hint, error message; `--invalid`.

Contact sheet: [shared--ui--FormField.webp](storybook/_sheets/shared--ui--FormField.webp).

Stories: `shared-ui-formfield--default`, `shared-ui-formfield--invalid`, `shared-ui-formfield--with-hint`.

Screens (48): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`, `setup--step1-password`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `workout--editing`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `exercise-edit--offline-cached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `text-input`

Component `TextInput.vue` in `shared/ui` (F-008). 05 table 2: Text, password, search, `date` (F-046) and `datetime-local` inputs; `--invalid`; `--multiline`, a textarea (F-019).

Contact sheet: [shared--ui--TextInput.webp](storybook/_sheets/shared--ui--TextInput.webp).

Stories: `shared-ui-textinput--date-time`, `shared-ui-textinput--disabled`, `shared-ui-textinput--invalid`, `shared-ui-textinput--multiline`, `shared-ui-textinput--password`, `shared-ui-textinput--search`, `shared-ui-textinput--text`.

Screens (45): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`, `setup--step1-password`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `workout--editing`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `exercise-new--default`, `exercise-new--name-taken`, `exercise-edit--default`, `exercise-edit--has-sets`, `exercise-edit--archived`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `exercise-edit--offline-cached`, `settings--loading`, `settings--error`, `settings--offline-cached`, `settings--offline-uncached`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `select-input`

Component `SelectInput.vue`, `TimeZoneSelect.vue` in `shared/ui`; `TimeZoneSelect` in `features/edit-profile` (F-009 `TimeZoneSelect`, F-011 `SelectInput` (language)). 05 table 2: Native select styled to tokens, and the searchable time-zone combobox (Reka UI `Combobox`): `__input`, `__content`, `__empty`, `__option`.

Contact sheet: [features--edit-profile--TimeZoneSelect.webp](storybook/_sheets/features--edit-profile--TimeZoneSelect.webp), [shared--ui--SelectInput.webp](storybook/_sheets/shared--ui--SelectInput.webp).

Stories: `features-edit-profile-timezoneselect--closed`, `features-edit-profile-timezoneselect--filtered`, `features-edit-profile-timezoneselect--no-match`, `shared-ui-selectinput--one-option`, `shared-ui-selectinput--several-options`.

Screens (19): `setup--step2-profile`, `setup--step2-zone-search`, `setup--step2-no-zone-match`, `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--no-match`, `history--empty`, `settings--default`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`, `history--loading`, `history--error`, `history--offline-cached`, `history--offline-uncached`, `settings--offline-cached`.

## `form-message`

Component `FormMessage.vue` in `shared/ui` (F-008). 05 table 2: Inline form-level message; `--error`, `--success`.

Contact sheet: [shared--ui--FormMessage.webp](storybook/_sheets/shared--ui--FormMessage.webp).

Stories: `shared-ui-formmessage--error`, `shared-ui-formmessage--success`.

Screens (10): `login--invalid-credentials`, `login--throttled`, `login--offline`, `setup--step1-mismatch`, `setup--step1-wrong-current`, `log--banner-failed`, `settings--saved`, `settings--save-refused`, `settings--password-changed`, `settings--password-mismatch`.

## `login`

Component `LoginPage.vue` in `pages/login` (F-008). 05 table 2: The login screen: `__panel` (the centred panel, at most 24 rem), `__brand` (wordmark), `__title`, `__form`, `__password` (input and "Show" toggle).

Stories: none (no Storybook story renders this component on its own; see the screens).

Screens (6): `login--idle`, `login--password-shown`, `login--submitting`, `login--invalid-credentials`, `login--throttled`, `login--offline`.

## `skeleton`

Component `AppSkeleton.vue` in `shared/ui` (F-011). 05 table 2: Loading placeholder lines and blocks; `--line`, `--block`.

Contact sheet: [shared--ui--AppSkeleton.webp](storybook/_sheets/shared--ui--AppSkeleton.webp).

Stories: `shared-ui-appskeleton--block`, `shared-ui-appskeleton--line`.

Screens (12): `log--before-prefill`, `workout--summary-loading`, `exercise--loading-title`, `today--loading`, `log--loading`, `workout--loading`, `history--loading`, `exercises--loading`, `exercise--loading`, `exercise-edit--loading`, `settings--loading`, `security--loading`.

## `error-state`

Component `ErrorState.vue` in `shared/ui` (F-011). 05 table 2: Panel-body error with retry: `__message` (the envelope's message, or `common.offline_uncached` without an answer, F-032) and a "Try again" `AppButton`.

Contact sheet: [shared--ui--ErrorState.webp](storybook/_sheets/shared--ui--ErrorState.webp).

Stories: `shared-ui-errorstate--default`, `shared-ui-errorstate--offline`, `shared-ui-errorstate--retrying`.

Screens (20): `workout--summary-error`, `history--next-page-error`, `today--error`, `today--offline-uncached`, `log--error`, `log--offline-uncached`, `workout--error`, `workout--offline-uncached`, `history--error`, `history--offline-uncached`, `exercises--error`, `exercises--offline-uncached`, `exercise--error`, `exercise--offline-uncached`, `exercise-edit--error`, `exercise-edit--offline-uncached`, `settings--error`, `settings--offline-uncached`, `security--error`, `security--offline-uncached`.

## `empty-state`

Component `EmptyState.vue` in `shared/ui` (F-012). 05 table 2: Panel-body empty message with actions: `__message`, `__actions` (the default slot).

Contact sheet: [shared--ui--EmptyState.webp](storybook/_sheets/shared--ui--EmptyState.webp).

Stories: `shared-ui-emptystate--message-only`, `shared-ui-emptystate--with-action`.

Screens (5): `today--no-exercises`, `history--no-match`, `history--empty`, `exercises--empty`, `exercise--no-sessions`.

## `dialog`

Component `AppDialog.vue` in `shared/ui` (F-015, its first user (I12-1)). 05 table 2: Modal dialog (Reka UI `Dialog`): `__overlay`, `__content`, `__title`, `__body`, `__actions`.

Contact sheet: [shared--ui--AppDialog.webp](storybook/_sheets/shared--ui--AppDialog.webp).

Stories: `shared-ui-appdialog--body-only`, `shared-ui-appdialog--body-only-dark`, `shared-ui-appdialog--closed`, `shared-ui-appdialog--with-actions`, `shared-ui-appdialog--with-actions-dark`.

Screens (42): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `log--offline-cached`, `workout--loading`, `workout--error`, `workout--offline-cached`, `workout--offline-uncached`.

## `workout-sets`

Component `WorkoutSets.vue` in `pages/workout` (F-019). 05 table 2: One exercise's sets on the Workout screen: `__list`, `__item`, `__index`, `__value`, and in Edit compact steppers with `__add`.

Contact sheet: [pages--workout--WorkoutSets.webp](storybook/_sheets/pages--workout--WorkoutSets.webp).

Stories: `pages-workout-workoutsets--editing`, `pages-workout-workoutsets--editing-timed`, `pages-workout-workoutsets--timed`, `pages-workout-workoutsets--view`.

Screens (10): `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--summary-loading`, `workout--summary-error`, `workout--offline-cached`.

## `session-summary`

Component `SessionSummary.vue` in `pages/workout` (F-045). 05 table 2: The Workout screen's comparison with last time (M-10): `__item`, `__name`, `__change`, `__badge` (places the "New best" or "First session" `AppBadge`).

Contact sheet: [pages--workout--SessionSummary.webp](storybook/_sheets/pages--workout--SessionSummary.webp).

Stories: `pages-workout-sessionsummary--fall`, `pages-workout-sessionsummary--first-session`, `pages-workout-sessionsummary--new-best`, `pages-workout-sessionsummary--timed`.

Screens (8): `workout--default`, `workout--first-session`, `workout--timed`, `workout--zone-differs`, `workout--no-notes-bodyweight`, `workout--editing`, `workout--delete-dialog`, `workout--offline-cached`.

## `toast`

Component `AppToast.vue` in `shared/ui` (the first feature that shows one (I11-1)). 05 table 2: Short confirmation after an action, `role="status"`; `--error`.

Not in the codebase: `AppToast.vue` does not exist under frontend/src (05 lists it for a later feature), so there is nothing to capture.

Stories: none (no Storybook story renders this component on its own; see the screens).

Screens: not seen in the DOM of any captured screen.

## `checklist`

Component `FirstRunChecklist.vue` in `pages/today` (F-042). 05 table 2: First-run checklist rows with status words: `__item`, `__task` (the row's link or button), `__status`, `__status--done`.

Contact sheet: [pages--today--FirstRunChecklist.webp](storybook/_sheets/pages--today--FirstRunChecklist.webp).

Stories: `pages-today-firstrunchecklist--no-exercises`, `pages-today-firstrunchecklist--with-an-exercise`.

Screens (2): `today--first-run-empty`, `today--first-run-has-exercise`.

## `exercise-picker`

Component `ExercisePicker.vue` in `features/pick-exercise` (F-015). 05 table 2: Dialog list of exercises sorted by days since; on the Log screen, those not in the workout (F-020).

Contact sheet: [features--pick-exercise--ExercisePicker.webp](storybook/_sheets/features--pick-exercise--ExercisePicker.webp).

Stories: `features-pick-exercise-exercisepicker--one-exercise`, `features-pick-exercise-exercisepicker--one-exercise-dark`, `features-pick-exercise-exercisepicker--sorted-by-days-since`, `features-pick-exercise-exercisepicker--sorted-by-days-since-dark`.

Screens (29): `today--default`, `today--weekly-table`, `today--picker-open`, `today--active-workout`, `today--pick-exercise`, `today--no-exercises`, `today--hero-timed`, `today--first-run-empty`, `today--first-run-has-exercise`, `today--no-insights`, `log--first-set`, `log--resting`, `log--rest-over`, `log--correcting-set`, `log--last-set-done`, `log--add-exercise-picker`, `log--multi-exercise`, `log--timed`, `log--unilateral`, `log--external-load`, `log--banner-offline`, `log--banner-syncing`, `log--banner-failed`, `log--banner-signed-out`, `today--loading`, `today--error`, `today--offline-cached`, `today--offline-uncached`, `log--offline-cached`.

## `workout-list`

Component `WorkoutList.vue` in `pages/history` (F-046). 05 table 2: History rows grouped by month: `__month` (a month's section), `__heading` (its sticky `h2`), `__items`, `__item`, `__link` (the date), `__exercises`, `__exercise`.

Contact sheet: [pages--history--WorkoutList.webp](storybook/_sheets/pages--history--WorkoutList.webp).

Stories: `pages-history-workoutlist--fixture`, `pages-history-workoutlist--no-total`.

Screens (5): `history--default`, `history--filtered`, `history--load-more`, `history--next-page-error`, `history--offline-cached`.

## `checkbox-group`

Component `CheckboxGroup.vue` in `shared/ui` (F-010). 05 table 2: Native checkboxes in a `fieldset` with its legend and an error described on the group: `__legend`, `__options`, `__option`, `__input`, `__error`, `--invalid`.

Contact sheet: [shared--ui--CheckboxGroup.webp](storybook/_sheets/shared--ui--CheckboxGroup.webp).

Stories: `shared-ui-checkboxgroup--default`, `shared-ui-checkboxgroup--disabled`, `shared-ui-checkboxgroup--invalid`.

Screens (10): `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `security--loading`, `security--error`, `security--offline-cached`, `security--offline-uncached`.

## `token-list`

Component `TokenList.vue` in `pages/security` (F-010). 05 table 2: API tokens and sessions with revoke: `__item`, `__text`, `__title`, `__name`, `__detail`, `__action`, `__empty`; each row's action is described by its name.

Contact sheet: [pages--security--TokenList.webp](storybook/_sheets/pages--security--TokenList.webp).

Stories: `pages-security-tokenlist--busy`, `pages-security-tokenlist--empty`, `pages-security-tokenlist--sessions`, `pages-security-tokenlist--tokens`.

Screens (7): `security--default`, `security--token-created`, `security--token-copied`, `security--revoked-expired`, `security--no-tokens`, `security--unknown-browser`, `security--offline-cached`.

## Stories of components that are not a block in 05's tables

These components compose blocks above (their root class is another component's block or a page-local block).

- `entities/analytics/NextTarget`: 3 stories; sheet [entities--analytics--NextTarget.webp](storybook/_sheets/entities--analytics--NextTarget.webp).
- `features/change-password/ChangePasswordForm`: 2 stories; sheet [features--change-password--ChangePasswordForm.webp](storybook/_sheets/features--change-password--ChangePasswordForm.webp).
- `features/edit-profile/ProfileFields`: 2 stories; sheet [features--edit-profile--ProfileFields.webp](storybook/_sheets/features--edit-profile--ProfileFields.webp).
- `features/switch-theme/ThemeSwitch`: 3 stories; sheet [features--switch-theme--ThemeSwitch.webp](storybook/_sheets/features--switch-theme--ThemeSwitch.webp).
