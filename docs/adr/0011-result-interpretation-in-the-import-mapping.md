# ADR-0011: Interpret the spreadsheet's Result column in the import mapping, and keep the raw cells

Status: Accepted. Date: 2026-12-13.

Summary: How Result and one-sided counts are read is an option of each import batch, the original cells are stored verbatim, and a batch can be reinterpreted later; tables never encode the interpretation.
Read this when: you touch the importer, the import options, reinterpretation, or anything that reads imported sets.

## Context

The meaning of "Result" is not certain (open question 1): total reps over the sets, reps per set, or the best set. Pistol squats may count per leg or both legs. A wrong guess must not corrupt history or require re-uploading.

## Decision

`import_batch.options` stores `result_basis` (`total` default, `per_set`, `best_set`), `unilateral_counting` (`per_side` default, `both_sides_total`) and the time zone; `import_row.raw_cells` stores every cell of the row verbatim with its type. The importer derives `set_entry` rows from these (02-import-export.md, rule R-08). `POST /api/v1/imports/{id}/reinterpret` deletes every set of that batch's workouts, including sets edited or added by hand, and regenerates them from `raw_cells` in one transaction (I-12); the confirmation dialog says so. Analytics read `set_entry` and know nothing of the options.

## Alternatives considered

Choosing one meaning and converting at import, discarding the cells, was rejected because a wrong guess would be permanent. Storing the raw value in a special column of `set_entry` was rejected because it leaks the spreadsheet's shape into the core model.

## Consequences

A wrong default costs one API call. The import screen explains each option with the file's own numbers (05-ux-and-design.md, "Import").
