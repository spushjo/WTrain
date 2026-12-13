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

## 2026-12-13 Specification package: DONE

Branch / PR: claude/admiring-cray-ae565v (spec only, no application code)
Done: the specification package, feature list, mockups and agent files exist; no feature passes yet.
Tests: `python3 tools/speccheck/speccheck.py --mermaid` and `python3 tools/reference/reference.py --check` pass.
Spec changes: all documents created.
Review: five fresh-context implementer rounds and two dependency sweeps; every blocking finding fixed, defaults recorded in docs/spec/open-questions.md.
Notes for the next session: merge this branch into `main` first (the routine starts from `main`), then start with F-001. There is no Makefile yet; the session prompt says what to run instead of `make verify`.
