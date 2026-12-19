# Specification plan

Summary: the outline of every document in the specification package, the order it was written in, which parts were written in parallel, and how the package is verified.
Read this when: you want to know where a topic lives, or you are changing the spec and need to know which documents depend on the one you touch.

## Status

| Phase | State |
| --- | --- |
| 1. Orient: workbook read with code, 3x-ui cloned and read, versions checked | done |
| 2. Questions and assumptions | done (unattended: defaults adopted in `assumptions.md`) |
| 3. Plan | done (this file) |
| 4. Write: domain model and API first, then the rest | done |
| 5. Verify: scripted checks, screenshots, fresh-context reviewer | done (record below) |
| 6. Report | done |
| 7. Revision: spreadsheet import removed at the owner's request; analytics re-based on the per-set fixture `tests/testdata/history/history.json` | done |
| 8. Revision: frontend laid out with Feature-Sliced Design (ADR-0019) and component styles moved into each component's `<style scoped>` block (ADR-0020, superseding ADR-0006), at the owner's request | done |

## Dependency order

```mermaid
flowchart TD
  A[assumptions.md / open-questions.md] --> DM[01-domain-model.md]
  FIX[tools/reference/make_history.py] --> REF[tools/reference/reference.py]
  REF --> AN[03-analytics.md]
  DM --> EX[02-export.md]
  DM --> AN
  DM --> API[04-api.md]
  EX --> API
  AN --> API
  API --> UX[05-ux-and-design.md]
  API --> ARCH[06-architecture.md]
  ARCH --> TEST[07-testing-strategy.md]
  ARCH --> GIT[08-git-and-ci.md]
  UX --> MOCK[docs/mockups/]
  TEST --> IMPL[09-implementation-plan.md]
  GIT --> IMPL
  UX --> IMPL
  IMPL --> FL[.github/claude/feature_list.json]
  FL --> AG[.github/claude/CLAUDE.md, .github/claude/frontend.md, .github/claude/REVIEW.md, SESSION_PROMPT.md]
```

The domain model and the API contract were written first and by the main author, because every other document refers to their names. The reference script came before both, because it fixes the numbers. After the API was stable, four independent tracks could proceed in parallel, each given only the domain model, the API document and the conventions in this file: UX and design with the mockups; testing strategy; git and CI; ADRs. The implementation plan, the feature list and the agent files were integrated last, in the main context, because they cross-reference everything.

## Document outlines

`00-product.md`: problem; users and jobs to be done; goals; non-goals; MVP scope versus later versions; success metrics with targets and how each is measured.

`01-domain-model.md`: conventions (IDs, time, units); entity overview; Mermaid ERD; data dictionary table per entity; enumerations; invariants; derived values that are never stored; migration and versioning policy; field usage justification.

`02-export.md`: the CSV and JSON export formats, column by column; backup is referenced, not repeated. There is no import (assumption A-01).

`03-analytics.md`: principles; the series every metric reads; thresholds; metrics M-01 to M-10 and rules NS-1, NS-2, each with definition, formula, inputs, edge cases, minimum data and a worked example generated from the history fixture; insight cards and their copy rules; golden-test contract.

`04-api.md`: conventions (base path, versioning, JSON, time, IDs); authentication and scopes; error envelope; pagination; idempotency; one table per resource group; per-endpoint request and response shapes; codegen and the route registry contract.

`05-ux-and-design.md`: design direction; information architecture; user flows (Mermaid); screen-by-screen specs with every state and copy; design tokens; component inventory with BEM blocks; responsive rules; themes; accessibility.

`06-architecture.md`: repo layout; request lifecycle; layering rules; configuration; authentication and security; data access; backup and restore; packaging and installation; CLI; observability.

`07-testing-strategy.md`: TDD rules; forbidden tests; the test layers with what each runs against, its time budget and when it runs; fixtures, including the history fixture and its generated summary; golden data contract.

`08-git-and-ci.md`: branching; commits; pull requests and template; merge strategy; hooks; Makefile target list; CI workflow outline; nightly; release process; definition of done.

`09-implementation-plan.md`: milestones M0 to M6, vertical slices, critical path, and how the feature list encodes it.

ADRs in `docs/adr/`: one per non-obvious decision, numbered in the order the decisions were made.

## Generated content and checks

Numbers derived from the data appear only inside `<!-- BEGIN GENERATED: name -->` blocks, written by `tools/reference/reference.py`. `python3 tools/speccheck/speccheck.py` runs every scripted check listed in the prompt's verification section; `make spec-check` wraps both and is part of `make verify`.

## Verification record

| Check | Result |
| --- | --- |
| `.github/claude/feature_list.json` validates against `.github/claude/feature_list.schema.json` | pass (speccheck's validator and `jsonschema` 4.26 Draft 2020-12) |
| Every feature has acceptance criteria and at least one `tests_first` entry | pass (36 features) |
| Every `spec_refs` anchor resolves | pass, plus every relative Markdown link and every ADR citation |
| Every endpoint in `04-api.md` is used by at least one feature | pass (each `METHOD /path` appears in some feature's acceptance criteria) |
| Every data dictionary field is used by a feature or justified | pass (every "Used by" ID exists in the feature list) |
| `depends_on` targets exist, graph is acyclic | pass, and every dependency is earlier in the array and in the same or an earlier milestone |
| Reference script output matches every generated block | pass (`reference.py --check`, Python 3.12 and 3.13) |
| Mermaid blocks parse (mermaid-cli) | pass (7 blocks rendered with mermaid-cli 12.2.0) |
| Mockups render; screenshots at 390 px and 1280 px in both themes reviewed and corrected | pass (16 screenshots in `docs/mockups/screenshots/`; fixed: side-stripe hero card, unclear reason copy, clipped gap label, scaled-down chart text, wrapping table dates, nested sunken trend box, over-wide log screen, boxed action bar, en-GB date) |
| Fresh-context reviewer: no blocking questions on four features | done, beyond scope: five implementer rounds over 22 features (5, 4, 4, 4 and 4 blocking items, each round confirming the previous fixes) and two sweeps of all 44 features of that version for dependency gaps and contradictions (14, then 6). Every blocking item was fixed; non-blocking defaults are in open-questions.md, "Non-blocking leftovers". Two sweep findings became speccheck rules (endpoint ownership, duplicate Go test names). |
| Revision without import (phase 7) | `make_history.py --check`, `reference.py --check` and `speccheck.py --mermaid` pass; mockups rebuilt from the new reference and the 16 screenshots retaken and reviewed (fixed: an overlapping first date tick on the progress chart). The fresh-context reviewer loop was not rerun for this revision. |
| Frontend revision (phase 8) | A scratch Vite and Vue project with the pinned versions proved the ADR-0020 setup and the Steiger rules of ADR-0019. Details are in those ADRs: `@reference` through the alias, the namespace-reset build error, Stylelint on `.vue`, and Steiger catching upward imports, cross-imports and public-API sidesteps. `speccheck.py --mermaid` passes, and the mockups' `lint:css` passes. The dashboard screenshots were retaken after the since-list "next" tag became the `badge--neutral` that 05 specifies. The fresh-context reviewer loop was not rerun. |
