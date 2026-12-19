# 02 Export

Summary: how the owner downloads all their data as CSV or JSON at any time, column by column. WTrain has no import: training is logged in the app set by set (assumption A-01).
Read this when: you work on the export endpoints, `internal/service/exportsvc`, or the Data section of Settings.

## Export

The owner is never locked in. Two exports are available from Settings → Data and through the API, both scoped to the owner, both requiring the `read` scope, both downloaded as an attachment whose file name carries today's date in the owner's time zone. The CSV is streamed from one query, which is a consistent snapshot by itself; the JSON is read in one transaction and then written, as every transaction takes SQLite's write lock (`_txlock=immediate`) and must not wait on the client (I26-1).

`GET /api/v1/export/sets.csv` writes one line per `set_entry`, in workout order (`started_at_ms`, then `id`), then workout-exercise position, then set position, UTF-8 without BOM, with this header:

| Column | Content | Example |
| --- | --- | --- |
| `workout_id` | UUID | |
| `started_at_utc` | RFC 3339 UTC, ms | `2026-09-28T15:30:00.000Z` |
| `time_zone` | IANA | `Europe/Istanbul` |
| `local_date` | `YYYY-MM-DD` | `2026-09-28` |
| `local_time` | `HH:MM:SS` | `18:30:00` |
| `exercise` | exercise name | `Pull-up` |
| `exercise_id` | UUID | |
| `position` | set position within the workout exercise | `0` |
| `kind` | `work` or `warmup` | `work` |
| `reps` | integer or empty | `6` |
| `duration_s` | decimal seconds, up to 3 decimals, or empty | |
| `load_kg` | decimal kg, up to 3 decimals, or empty | |
| `side` | `none`, `each`, `left`, `right` | `none` |
| `rir` | integer or empty | |
| `completed_at_utc` | RFC 3339 UTC, ms, or empty | `2026-09-28T15:32:30.000Z` |
| `workout_notes` | text | |

Text fields are quoted as RFC 4180 says. A cell whose text starts with `=`, `+`, `-` or `@` is prefixed with a single quote so a spreadsheet program does not run it as a formula.

`GET /api/v1/export/full.json` writes the complete owner data set as stored, in its integer units, with no derived value: `{"format": "wtrain.export.v1", "exported_at": "...", "profile": Profile, "exercises": ExportExercise[] (archived ones included, by name), "workouts": ExportWorkout[] (by start), each with its exercises and their sets in position order}` (04-api.md, "Shapes"; I26-2). Its JSON Schema is generated with the other API schemas (04-api.md). The JSON export is for portability and inspection; restoring a whole installation uses the database backup (06-architecture.md, "Backup and restore"), so there is no JSON import in v1.
