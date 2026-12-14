# Progress

One entry per implementation session, newest first, written by the agent at the end of the session (docs/agent/SESSION_PROMPT.md, steps 4c and 5). Keep each entry short and factual; the pull request holds the detail.

Template (copy it below the line and fill it in):

```text
## YYYY-MM-DD F-NNN <feature title>: DONE | PARTIAL | BLOCKED
Branch / PR: feat/F-NNN-... / <PR link>
Done: <what now works, in the owner's terms; one or two sentences>
Tests: <new test names, layer by layer>; red seen: yes; e2e: <spec and result>
Spec changes: <documents and why, or "none">
Remaining: <only for PARTIAL: exactly what is left>
Blocker: <only for BLOCKED: see the format in the session prompt>
Notes for the next session: <anything surprising: a flaky test, a gotcha, a tool quirk>
```

---

## 2026-12-14 Fix: speccheck baseline red on main: DONE

Branch / PR: fix/speccheck-baseline / https://github.com/spushjo/WTrain/compare/main...fix/speccheck-baseline
Done: `python3 tools/speccheck/speccheck.py` passes on `main` again, so F-001 can start from a green baseline. F-001 was not started this session, because the routine forbids starting a feature on a red main.
Tests: speccheck is the failing check: red seen on `main` (feature-mentions and adr-refs: this file named four removed feature ids and the withdrawn import ADR; `reference.py` crashing on `strftime('%-d')` on Windows), green after the fix; e2e: not applicable (no application code).
Spec changes: none. The previous entry no longer names the removed feature ids or the withdrawn ADR number, and `tools/reference/reference.py` formats PR dates portably (its generated blocks are unchanged).
Notes for the next session: on Windows, Python's `zoneinfo` has no zone database, so `reference.py` and `make_history.py` fail with "No time zone found with key Europe/Istanbul" unless the `tzdata` package is installed in the interpreter that runs them (`python -m pip install tzdata`); Linux and macOS need nothing. `docs/mockups/build_mockups.py` still uses `%-d` and only runs on glibc/BSD libc. Next feature: F-001.

## 2026-12-13 Specification revision, import removed: DONE

Branch / PR: claude/admiring-cray-ae565v (spec only, no application code)
Done: the spreadsheet import is gone from the spec, the feature list and the repository (owner's request: one-number-per-workout rows weakened per-set logging and analytics). Every number now comes from `testdata/history/history.json`, a per-set training-history fixture written by `tools/reference/make_history.py`.
Tests: `python3 tools/reference/make_history.py --check`, `python3 tools/reference/reference.py --check` and `python3 tools/speccheck/speccheck.py --mermaid` pass.
Spec changes: the eight import features removed (ids not reused); F-040 and F-044 are pure and proven against the fixture in M2; the suggestion endpoint moved to F-041; F-017 adds the `set_entry` table and the seed helpers; invariants and assumptions renumbered; the import ADR withdrawn (number not reused); 02 is now export only; the gap-effect aggregate is in percent.
Notes for the next session: merge this branch into `main` first, then start with F-001.

## 2026-12-13 Specification package: DONE

Branch / PR: claude/admiring-cray-ae565v (spec only, no application code)
Done: the specification package, feature list, mockups and agent files exist; no feature passes yet.
Tests: `python3 tools/speccheck/speccheck.py --mermaid` and `python3 tools/reference/reference.py --check` pass.
Spec changes: all documents created.
Review: five fresh-context implementer rounds and two dependency sweeps; every blocking finding fixed, defaults recorded in docs/spec/open-questions.md.
Notes for the next session: merge this branch into `main` first (the routine starts from `main`), then start with F-001. There is no Makefile yet; the session prompt says what to run instead of `make verify`.
