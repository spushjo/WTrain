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

## Dependency order

```mermaid
flowchart TD
  A[assumptions.md / open-questions.md] --> DM[01-domain-model.md]
  REF[tools/reference/reference.py] --> IE[02-import-export.md]
  REF --> AN[03-analytics.md]
  DM --> IE
  DM --> AN
  DM --> API[04-api.md]
  IE --> API
  AN --> API
  API --> UX[05-ux-and-design.md]
  API --> ARCH[06-architecture.md]
  ARCH --> TEST[07-testing-strategy.md]
  ARCH --> GIT[08-git-and-ci.md]
  UX --> MOCK[docs/mockups/]
  TEST --> IMPL[09-implementation-plan.md]
  GIT --> IMPL
  UX --> IMPL
  IMPL --> FL[feature_list.json]
  FL --> AG[CLAUDE.md, frontend/CLAUDE.md, REVIEW.md, SESSION_PROMPT.md]
```

The domain model and the API contract were written first and by the main author, because every other document refers to their names. The reference script came before both, because it fixes the numbers. After the API was stable, four independent tracks could proceed in parallel, each given only the domain model, the API document and the conventions in this file: UX and design with the mockups; testing strategy; git and CI; ADRs. The implementation plan, the feature list and the agent files were integrated last, in the main context, because they cross-reference everything.

## Document outlines

`00-product.md`: problem; users and jobs to be done; goals; non-goals; MVP scope versus later versions; success metrics with targets and how each is measured.

`01-domain-model.md`: conventions (IDs, time, units); entity overview; Mermaid ERD; data dictionary table per entity; enumerations; invariants; derived values that are never stored; migration and versioning policy; field usage justification.

`02-import-export.md`: the workbook as found (generated facts); mapping rules R-01 to R-14; alias resolution; Result interpretation; preservation of original rows; idempotent re-import; reinterpretation; error and warning catalogue; the worked mapping of all 24 rows (generated); CSV import format; export formats (CSV and JSON); backup is referenced, not repeated.

`03-analytics.md`: principles; the series every metric reads; thresholds; metrics M-01 to M-10 and rules NS-1, NS-2, each with definition, formula, inputs, edge cases, minimum data and a worked example generated from the real history; insight cards and their copy rules; golden-test contract.

`04-api.md`: conventions (base path, versioning, JSON, time, IDs); authentication and scopes; error envelope; pagination; idempotency; one table per resource group; per-endpoint request and response shapes; codegen and the route registry contract.

`05-ux-and-design.md`: design direction; information architecture; user flows (Mermaid); screen-by-screen specs with every state and copy; design tokens; component inventory with BEM blocks; responsive rules; themes; accessibility.

`06-architecture.md`: repo layout; request lifecycle; layering rules; configuration; authentication and security; data access; backup and restore; packaging and installation; CLI; observability.

`07-testing-strategy.md`: TDD rules; forbidden tests; the test layers with what each runs against, its time budget and when it runs; fixtures; golden data contract.

`08-git-and-ci.md`: branching; commits; pull requests and template; merge strategy; hooks; Makefile target list; CI workflow outline; nightly; release process; definition of done.

`09-implementation-plan.md`: milestones M0 to M6, vertical slices, critical path, and how the feature list encodes it.

ADRs in `docs/adr/`: one per non-obvious decision, numbered in the order the decisions were made.

## Generated content and checks

Numbers derived from the data appear only inside `<!-- BEGIN GENERATED: name -->` blocks, written by `tools/reference/reference.py`. `python3 tools/speccheck/speccheck.py` runs every scripted check listed in the prompt's verification section; `make spec-check` wraps both and is part of `make verify`.

## Verification record

| Check | Result |
| --- | --- |
| `feature_list.json` validates against `feature_list.schema.json` | pass (speccheck's validator and `jsonschema` 4.26 Draft 2020-12) |
| Every feature has acceptance criteria and at least one `tests_first` entry | pass (44 features) |
| Every `spec_refs` anchor resolves | pass, plus every relative Markdown link and every ADR citation |
| Every endpoint in `04-api.md` is used by at least one feature | pass (each `METHOD /path` appears in some feature's acceptance criteria) |
| Every data dictionary field is used by a feature or justified | pass (every "Used by" ID exists in the feature list) |
| `depends_on` targets exist, graph is acyclic | pass, and every dependency is earlier in the array and in the same or an earlier milestone |
| Reference script output matches every generated block | pass (`reference.py --check`, Python 3.12 and 3.13) |
| Mermaid blocks parse (mermaid-cli) | pass (9 blocks rendered with mermaid-cli 12.2.0) |
| Mockups render; screenshots at 390 px and 1280 px in both themes reviewed and corrected | pass (16 screenshots in `docs/mockups/screenshots/`; fixed: side-stripe hero card, unclear reason copy, clipped gap label, scaled-down chart text, wrapping table dates, nested sunken trend box, over-wide log screen, boxed action bar, en-GB date) |
| Fresh-context reviewer: no blocking questions on four features | done, beyond scope: five implementer rounds over 22 features (5, 4, 4, 4 and 4 blocking items, each round confirming the previous fixes) and two sweeps of all 44 features for dependency gaps and contradictions (14, then 6). Every blocking item was fixed; non-blocking defaults are in open-questions.md, "Non-blocking leftovers". Two sweep findings became speccheck rules (endpoint ownership, duplicate Go test names). |
