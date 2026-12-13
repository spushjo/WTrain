# 02 Import and export

Summary: how the training spreadsheet (and CSV files of the same shape) become workouts, rule by rule, with every original row preserved verbatim and re-import made idempotent; how the meaning of "Result" is applied in the mapping rather than the schema; and how the owner exports everything as CSV or JSON.
Read this when: you work on `internal/importer`, the import or export endpoints, the import screens, or anything that reads `import_batch` or `import_row`.

All numbers in the generated blocks below come from `tools/reference/reference.py` run against `testdata/import/training_data.xlsx`. Never edit a generated block by hand; run `make reference`.

## The workbook as found

<!-- BEGIN GENERATED: import-summary -->
| Fact | Value |
| --- | --- |
| File SHA-256 | `3de159b823acaf3fab9eb8c57546c269ea4b0b0e93badc68ba2569bd18ce9ae2` |
| Sheets | Logs (visible) |
| Header row | Date, Exercise, Sets, Result |
| Data rows | 24 |
| First / last local timestamp | 2026-10-07 18:26:47.000 / 2026-12-10 13:51:18.380 |
| Distinct values in column C (Sets) | 5 |
| Ignored cells | G2 =NOW(); G1 Current Date |
| Cached value of G2 (=NOW()) as local time | 2026-12-10 14:25:18 |
| Duplicate fingerprints | 0 |
<!-- END GENERATED -->

Cell G1 holds the label "Current Date" and G2 the volatile formula `=NOW()`. They are not training data: the "days since last trained" metric (03-analytics.md, M-04) replaces them. The importer reports them as ignored cells and keeps G2 inside the `raw_cells` of row 2, because it is part of that row as found.

Exercise names as found, with the alias resolution the importer suggests on an empty catalog:

<!-- BEGIN GENERATED: import-aliases -->
| Raw name (column B) | Normalized alias key | Exercise | Rows |
| --- | --- | --- | --- |
| Standart Pull Ups | standart pull ups | pull-up | 9 |
| Standart Bar dips | standart bar dips | bar-dip | 7 |
| Pistol Squads | pistol squads | pistol-squat | 8 |
<!-- END GENERATED -->

## Pipeline

```mermaid
flowchart LR
  U[Upload file] --> P[Parse: R-01 to R-03]
  P --> M[Map rows: R-04 to R-10]
  M --> F[Fingerprint: R-11]
  F --> D{dry_run?}
  D -- yes --> PR[Preview report, nothing written]
  D -- no --> C[Commit in one transaction: R-12 to R-14]
  C --> RP[Batch report stored]
```

`internal/importer` is pure: it turns bytes plus `ImportOptions` plus a snapshot of the owner's catalog into a `Plan` (rows to create, aliases to create, exercises to create, the report). `internal/service/importsvc` applies a plan inside one transaction. Preview and commit run the same code; commit fails with `409 import_plan_changed` if the catalog changed between preview and commit in a way that changes the plan (the client sends the `plan_sha256` it previewed).

## Options

`ImportOptions` is sent with every preview and commit and stored in `import_batch.options`.

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `time_zone` | IANA name | the owner's profile `time_zone` | Zone the timestamps were typed in (A-05). |
| `result_basis` | `total`, `per_set`, `best_set` | `total` | Meaning of the Result column (A-01, rule R-08). |
| `unilateral_counting` | `per_side`, `both_sides_total` | `per_side` | How Result counts one-sided exercises (A-02, rule R-09). |
| `alias_map` | object | `{}` | For each normalized raw exercise name, either `{"exercise_id": "..."}` or `{"create": {"name", "laterality", "measure", "load_mode"}}`. Required for every unresolved name at commit (E-07). |
| `exclude_rows` | array of row numbers | `[]` | Rows the owner unticked in the preview (for example a W-06 possible duplicate). Excluded rows are reported, not imported. |

## Mapping rules

R-01 File acceptance. Accept Office Open XML workbooks (`.xlsx`, detected by the ZIP signature and `xl/workbook.xml`, not by extension) and UTF-8 CSV (`.csv`, optional BOM). The upload limit is 5 MiB, enforced before parsing with 413 `payload_too_large` (04-api.md), and 50 000 data rows, enforced by the parser with E-02. Any other unreadable file fails with E-01 or E-09. Legacy `.xls` and `.ods` are rejected with E-01, whose message tells the owner to save as `.xlsx` or CSV.

R-02 Sheet selection and raw preservation. The importer reads sheets in workbook order and picks the first visible sheet whose row 1 contains, after normalization (rule R-03), the four headers `date`, `exercise`, `sets` and `result` in any columns. Hidden and very hidden sheets are never imported and each produces W-01. No match fails with E-03 listing the missing headers. For each data row, every non-empty cell of that row (including cells outside the four mapped columns, such as G2 in row 2) is stored in `import_row.raw_cells`, serialized as compact JSON (no spaces) with column keys in sheet order and each cell's keys in the order `t`, `v`, `f`, as `{"<column letter>": {"t": <cell type attribute: n, s, b, e, str, inlineStr or d; `n` when the attribute is absent>, "v": <the value text exactly as stored in the XML, or the shared string text>, "f": <formula text, only if present>}}`. Numbers keep their full XML text: row 2's date is stored as `"46302.768599537034"`, never as a float. The parser is `github.com/xuri/excelize/v2` with `Options{RawCellValue: true}`; formula text comes from `GetCellFormula` and has no leading `=` (`"f":"NOW()"`). The exact string for every row of the snapshot is `import.rows[*].raw_cells` in `reference.json`, and F-022's golden test compares byte for byte.

R-03 Text normalization. Header names and exercise names are normalized with `textkey.Normalize` (01-domain-model.md, "Conventions"). Normalization is used for matching only; the original text stays in `raw_cells` and in `exercise_alias.display`.

R-04 Exercise resolution. Each distinct normalized exercise name resolves, in this order, to: an exercise whose `name_key` equals it; an exercise that has an `exercise_alias` with that `alias_key`; the owner's choice in `alias_map`. If none applies, the preview reports it with resolution `suggested` (04-api.md, `ImportPreview`) and exactly one suggestion: the built-in suggestion table in `internal/importer/suggestions.go`, which maps the spellings in the generated table above (and the obvious correct spellings) to "Pull-up", "Bar dip" and "Pistol squat" with their laterality; otherwise the existing exercise whose `name_key` or `alias_key` is within Levenshtein distance 2; otherwise "create a new exercise named as written". `create` entries whose names normalize to the same `name_key` create one exercise, and every raw name that differs from that key becomes an alias; if those entries disagree on laterality, measure or load mode, the commit fails with E-07 for the later raw name. Suggestions are never applied without the owner's confirmation in `alias_map`: a name still `suggested` at commit is E-07, and a confirmed suggestion is sent as `alias_map.exercise_id` (an existing exercise, resolution `existing`) or `alias_map.create` (resolution `create`). When a resolved raw name differs from the exercise's `name_key`, the commit creates an `exercise_alias` with `source = import`, so the next import resolves it automatically.

R-05 Date cell. A numeric cell is an Excel serial date (R-06). A string cell must match `YYYY-MM-DD HH:MM`, `YYYY-MM-DD HH:MM:SS`, `YYYY-MM-DDTHH:MM` or `YYYY-MM-DDTHH:MM:SS`, optionally with `.fff`; a date without a time (`YYYY-MM-DD`) is accepted as 12:00 local with W-02. Anything else fails the row with E-04. A string that carries a UTC offset or `Z` fails with E-04 too, because the sheet's convention is local time.

R-06 Serial conversion. local time = base + serial × 86 400 000 ms, computed in decimal on the raw text and rounded half-up to the millisecond. The base is 1899-12-30T00:00 for the 1900 date system and 1904-01-01T00:00 when `workbookPr date1904="1"`. The local time is then placed in `options.time_zone`: a time that does not exist (spring-forward gap) moves forward by the length of the gap and gets W-04; an ambiguous time (fall-back overlap) takes the earlier instant and gets W-04. A resulting instant before 1990-01-01 or more than 24 hours after the server's now fails with E-08.

R-07 Sets cell. A numeric cell holding an integer 1–20. Otherwise E-05.

R-08 Result cell and `result_basis`. A numeric cell holding an integer 0–1000, otherwise E-06. For an exercise with `measure = reps` the importer creates `set_entry` rows with `kind = work`, `completed_at_ms = NULL`, `rir = NULL`, `load_g = NULL`:

| `result_basis` | Rows created for Sets = S, Result = R | Example, row 25 (pull-up, S = 5, R = 30) |
| --- | --- | --- |
| `total` | one row: `position 0`, `set_count = S`, `reps = R` | one row, `set_count 5`, `reps 30` |
| `per_set` | S rows: `position 0..S-1`, `set_count = 1`, `reps = R` | five rows of 30 |
| `best_set` | S rows: `position 0` has `reps = R`, positions `1..S-1` have `reps = NULL` (performed, count unknown) | 30, then four unknown |

For an exercise with `measure = time`, R is seconds: the same shapes with `duration_ms = R × 1000` and `reps = NULL`.

R-09 One-sided exercises. For a unilateral exercise and `unilateral_counting = per_side`, every created row gets `side = each`. For `both_sides_total`, every row of R-08 is replaced by two rows with the same `set_count`: `side = left` with ceil(R / 2) and `side = right` with floor(R / 2), and the row gets W-03. Bilateral exercises get `side = none`.

R-10 Workout. Each data row creates one `workout` (`source = import`, `started_at_ms` from R-06, `time_zone = options.time_zone`, `ended_at_ms = NULL`, `notes = ""`, `bodyweight_g = NULL`, `import_row_id` set) with one `workout_exercise` at `position 0`. Rows whose four mapped cells are all empty are skipped silently. Rows that have other non-empty cells but empty mapped cells are not imported; their cells are listed in the report as ignored cells (W-05).

R-11 Fingerprint. fingerprint = lowercase hex SHA-256 of the UTF-8 string `vDate U+001F vExercise U+001F vSets U+001F vResult U+001F k`, where each `v` is the raw `v` text of the mapped cell (R-02; empty string for an empty cell) and `k` is the 1-based count of earlier rows in the same file with the same four values, plus one. Only the mapped columns count, never the sheet name, the row number or other cells, so re-saving the workbook (which recomputes G2) or inserting rows does not change the fingerprint of an existing row. Row 2 of the snapshot has fingerprint `2d511d3a737d…` (full values in the generated table below).

R-12 Idempotent re-import. A row whose fingerprint already exists in the owner's `import_row` table is counted as a duplicate and creates nothing. Importing the same file twice therefore creates nothing the second time. If a commit would import zero new rows, no batch is created and the response is `200` with `batch_id: null` and the report. A row that matches no fingerprint but whose local date and exercise equal those of an existing workout produces W-06 "possible duplicate"; it is still imported unless the owner unticks it in the preview (`options.exclude_rows`, a list of row numbers).

R-13 Errors. A row with any E-code is not imported and not stored in `import_row`; the batch report keeps its row number, code, field and raw cells, so nothing from the file is lost. A preview lists errors first. A commit imports the valid rows; the owner can fix the sheet and import again, and only the fixed rows are new (their raw values, and so their fingerprints, changed).

R-14 Transaction. A commit runs in one transaction: exercises, aliases, import rows, workouts, workout exercises, sets and the batch are all written or none are. A commit of the 24-row snapshot must finish within 2 seconds on the CI runner (F-022).

## Reinterpretation

`POST /api/v1/imports/{id}/reinterpret` takes a new `result_basis`, `unilateral_counting` and `time_zone`. In one transaction it recomputes, from the stored `raw_cells`, each workout's `started_at_ms` and `time_zone` and replaces every `set_entry` of that batch's workouts, then updates `import_batch.options` and `reinterpreted_at_ms`. Workout notes, bodyweight and `ended_at_ms` edited by the owner are kept; edits to imported sets are replaced, which the confirmation dialog says. Exercise resolution is not reinterpreted: to map a name to a different exercise, merge exercises (F-014). This is how a wrong answer to open question 1 is corrected without code changes.

## Deleting a batch

`DELETE /api/v1/imports/{id}` removes the batch, its import rows and every workout they produced (cascading to workout exercises and sets). Exercises and aliases created by the batch stay. After deletion the same rows can be imported again.

## Errors and warnings

Every code has an English message key under `import.error.<code>` or `import.warning.<code>` in the shared translation file.

| Code | Level | Trigger | Message (en-US) |
| --- | --- | --- | --- |
| E-01 | file | Not an xlsx or CSV file | This file type can't be imported. Save it as .xlsx or .csv and try again. |
| E-02 | file | More than 50 000 data rows (an upload over 5 MiB never reaches the importer: the server answers 413 `payload_too_large`, 04-api.md) | This file is too large to import (limit: 5 MB or 50,000 rows). |
| E-03 | file | No visible sheet with the four headers | No sheet has the columns Date, Exercise, Sets and Result. Missing: {missing}. |
| E-04 | row | Date cell unreadable | Row {row}: the date "{value}" isn't a date and time. |
| E-05 | row | Sets not an integer 1–20 | Row {row}: Sets must be a whole number from 1 to 20. |
| E-06 | row | Result not an integer 0–1000 | Row {row}: Result must be a whole number from 0 to 1000. |
| E-07 | commit | An exercise name has no resolution in `alias_map` | Choose what "{name}" should be recorded as before importing. |
| E-08 | row | Date before 1990 or in the future | Row {row}: the date {value} is outside the accepted range. |
| E-09 | file | Corrupt ZIP, XML or CSV, or not UTF-8 | This file couldn't be read. It may be damaged or not saved as UTF-8. |
| E-10 | file | `time_zone` not a valid IANA name | Choose a valid time zone. |
| W-01 | file | A hidden sheet was skipped | Hidden sheet "{sheet}" was not imported. |
| W-02 | row | Date without time | Row {row} has no time; 12:00 was used. |
| W-03 | row | Both-sides total split into left and right | Row {row}: {total} was split into {left} left and {right} right. |
| W-04 | row | Local time in a DST gap or overlap | Row {row}: {local} doesn't exist or is ambiguous in {zone}; {used} was used. |
| W-05 | file | Cells outside the four columns, or rows with only such cells | {count} cells outside Date, Exercise, Sets and Result were not imported (for example {cell}). |
| W-06 | row | Same local date and exercise as an existing workout | Row {row} may already be in your history ({date}, {exercise}). |

## The 24 rows, mapped

With `time_zone = Europe/Istanbul`, `result_basis = total`, `unilateral_counting = per_side` and the suggested aliases accepted:

<!-- BEGIN GENERATED: import-rows -->
| Row | A (raw serial) | B (raw text) | C | D | Local time (Europe/Istanbul) | started_at (UTC) | Exercise | Fingerprint (first 12) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2 | 46302.768599537034 | Standart Pull Ups | 5 | 18 | 2026-10-07 18:26:47.000 | 2026-10-07T15:26:47.000Z | pull-up | 2d511d3a737d |
| 3 | 46304.769063657404 | Standart Bar dips | 5 | 30 | 2026-10-09 18:27:27.100 | 2026-10-09T15:27:27.100Z | bar-dip | 56c7d5d59329 |
| 4 | 46308.680041087966 | Standart Pull Ups | 5 | 20 | 2026-10-13 16:19:15.550 | 2026-10-13T13:19:15.550Z | pull-up | 1bdcc961ea12 |
| 5 | 46310.757049768516 | Pistol Squads | 5 | 10 | 2026-10-15 18:10:09.100 | 2026-10-15T15:10:09.100Z | pistol-squat | c9b6743a7888 |
| 6 | 46313.631030439814 | Standart Bar dips | 5 | 33 | 2026-10-18 15:08:41.030 | 2026-10-18T12:08:41.030Z | bar-dip | 1859a1e3f910 |
| 7 | 46315.443621412036 | Standart Pull Ups | 5 | 22 | 2026-10-20 10:38:48.890 | 2026-10-20T07:38:48.890Z | pull-up | 9dbbf86ca770 |
| 8 | 46317.834706828704 | Pistol Squads | 5 | 10 | 2026-10-22 20:01:58.670 | 2026-10-22T17:01:58.670Z | pistol-squat | de0d47bcea18 |
| 9 | 46320.762794907409 | Standart Pull Ups | 5 | 25 | 2026-10-25 18:18:25.480 | 2026-10-25T15:18:25.480Z | pull-up | e3651d1d52a0 |
| 10 | 46322.710276736114 | Pistol Squads | 5 | 10 | 2026-10-27 17:02:47.910 | 2026-10-27T14:02:47.910Z | pistol-squat | 18320e131375 |
| 11 | 46324.694095833336 | Standart Bar dips | 5 | 35 | 2026-10-29 16:39:29.880 | 2026-10-29T13:39:29.880Z | bar-dip | b7d70715f46c |
| 12 | 46326.727650347224 | Standart Pull Ups | 5 | 26 | 2026-10-31 17:27:48.990 | 2026-10-31T14:27:48.990Z | pull-up | a0bbd20c119d |
| 13 | 46329.731453472225 | Pistol Squads | 5 | 10 | 2026-11-03 17:33:17.580 | 2026-11-03T14:33:17.580Z | pistol-squat | 3ab94ad6387b |
| 14 | 46332.734706712959 | Standart Bar dips | 5 | 36 | 2026-11-06 17:37:58.660 | 2026-11-06T14:37:58.660Z | bar-dip | bfb11c76a482 |
| 15 | 46334.589225578704 | Standart Pull Ups | 5 | 27 | 2026-11-08 14:08:29.090 | 2026-11-08T11:08:29.090Z | pull-up | a38f06a1dfd4 |
| 16 | 46336.717374768516 | Pistol Squads | 5 | 12 | 2026-11-10 17:13:01.180 | 2026-11-10T14:13:01.180Z | pistol-squat | 929f85700f7e |
| 17 | 46338.795492824072 | Standart Bar dips | 5 | 40 | 2026-11-12 19:05:30.580 | 2026-11-12T16:05:30.580Z | bar-dip | 10366edf2506 |
| 18 | 46340.652040393521 | Standart Pull Ups | 5 | 29 | 2026-11-14 15:38:56.290 | 2026-11-14T12:38:56.290Z | pull-up | d248f2d4ba13 |
| 19 | 46347.765709375002 | Pistol Squads | 5 | 12 | 2026-11-21 18:22:37.290 | 2026-11-21T15:22:37.290Z | pistol-squat | 092fc1b50099 |
| 20 | 46353.756582291666 | Standart Bar dips | 5 | 40 | 2026-11-27 18:09:28.710 | 2026-11-27T15:09:28.710Z | bar-dip | ce8b74c12d44 |
| 21 | 46355.820190740742 | Pistol Squads | 5 | 12 | 2026-11-29 19:41:04.480 | 2026-11-29T16:41:04.480Z | pistol-squat | c6734e1c61ac |
| 22 | 46357.815611226855 | Standart Pull Ups | 5 | 29 | 2026-12-01 19:34:28.810 | 2026-12-01T16:34:28.810Z | pull-up | d523ac62cf89 |
| 23 | 46362.805620023151 | Standart Bar dips | 5 | 43 | 2026-12-06 19:20:05.570 | 2026-12-06T16:20:05.570Z | bar-dip | 425ad297589a |
| 24 | 46364.75614085648 | Pistol Squads | 5 | 13 | 2026-12-08 18:08:50.570 | 2026-12-08T15:08:50.570Z | pistol-squat | 8e40b07409ae |
| 25 | 46366.577296064817 | Standart Pull Ups | 5 | 30 | 2026-12-10 13:51:18.380 | 2026-12-10T10:51:18.380Z | pull-up | 9bd4617de9c7 |
<!-- END GENERATED -->

What the first commit creates:

<!-- BEGIN GENERATED: import-counts -->
| Entity created by the first import | Count |
| --- | --- |
| import_rows | 24 |
| workouts | 24 |
| workout_exercises | 24 |
| set_entries (result_basis=total) | 24 |
| set_entries (result_basis=per_set) | 120 |
| set_entries (result_basis=best_set) | 120 |
| exercises | 3 |
| exercise_aliases | 3 |
| errors | 0 |
| warnings (W-05, file level) | 1 |
| ignored_cells | 2 |
<!-- END GENERATED -->

These counts are the assertions of the golden import test `TestImportService_Commit/snapshot_workbook` (F-022), which reads them from `tools/reference/expected/reference.json`, and the second commit of the same file must create zero rows of every kind.

## CSV import format

UTF-8, optional BOM, comma separator, RFC 4180 quoting, `\n` or `\r\n` line endings. Row 1 is the header, with the same four column names as the workbook in any order; other columns are ignored (W-05). Dates use the string formats of R-05. Every rule above applies, with `sheet_name = csv`, column letters assigned by position (A, B, C, …), cell type `t = "csv"` and `v` the unquoted field text. Example, equivalent to rows 2 and 3 of the workbook but with different fingerprints because the raw date text differs:

```csv
Date,Exercise,Sets,Result
2026-10-07 18:26:47,Standart Pull Ups,5,18
2026-10-09 18:27:27.100,Standart Bar dips,5,30
```

Importing the same history once from xlsx and once from CSV produces W-06 for every row, so the owner sees the overlap in the preview before committing.

## Export

The owner is never locked in. Two exports are available from Settings → Data and through the API, both streamed, both scoped to the owner, both requiring the `read` scope.

`GET /api/v1/export/sets.csv` writes one line per `set_entry`, in workout order then position order, UTF-8 without BOM, with this header:

| Column | Content | Example |
| --- | --- | --- |
| `workout_id` | UUID | |
| `started_at_utc` | RFC 3339 UTC, ms | `2026-10-07T15:26:47.000Z` |
| `time_zone` | IANA | `Europe/Istanbul` |
| `local_date` | `YYYY-MM-DD` | `2026-10-07` |
| `local_time` | `HH:MM:SS` | `18:26:47` |
| `exercise` | exercise name | `Pull-up` |
| `exercise_id` | UUID | |
| `position` | set position | `0` |
| `kind` | `work` or `warmup` | `work` |
| `set_count` | integer | `5` |
| `reps` | integer or empty | `18` |
| `duration_s` | decimal seconds, up to 3 decimals, or empty | |
| `load_kg` | decimal kg, up to 3 decimals, or empty | |
| `side` | `none`, `each`, `left`, `right` | `none` |
| `rir` | integer or empty | |
| `source` | `manual` or `import` | `import` |
| `workout_notes` | text | |

`GET /api/v1/export/full.json` writes the complete owner data set: `{"format": "wtrain.export.v1", "exported_at": "...", "profile": {...}, "exercises": [... with aliases], "workouts": [... with exercises and sets, in stored integer units], "import_batches": [... with options, report and every import_row including raw_cells]}`. Its JSON Schema is generated with the other API schemas (04-api.md). The JSON export is for portability and inspection; restoring a whole installation uses the database backup (06-architecture.md, "Backup and restore"), so there is no JSON import in v1.
