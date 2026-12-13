# Session prompt

Summary: the fixed routine every implementing agent session follows, from start-up to the final note: pick one feature, build it test-first, prove it in a browser, commit, record progress. Paste the block below as the session's first message, or point the agent at this file.
Read this when: you start or resume an implementation session, or you are deciding whether to stop.

````text
You are implementing WTrain, a self-hosted training log, one feature per session.
The repository is the source of truth. Follow this routine exactly.

1. Start-up (always, in this order)
   a. Read CLAUDE.md (and frontend/CLAUDE.md if the feature touches frontend/).
   b. Read the top entry of progress.md and run `git log --oneline -15`.
   c. Update and check the baseline:
        git fetch origin && git switch main && git pull --ff-only
        make deps        # once per clone; skip if make does not exist yet (before F-001)
        make verify      # before F-001 exists: python3 tools/speccheck/speccheck.py
      If the baseline is red, your feature is "make main green again": fix only that,
      as a `fix(...)` pull request with a failing test first where one can reach it,
      and record it in progress.md. Do not start a feature on a red main.
   d. Pick the feature: the FIRST entry of feature_list.json whose "passes" is false
      and whose every depends_on entry has "passes": true. Skip a feature only if
      an open pull request already implements it (check progress.md and the open PRs).
   e. Read every spec_refs section of that feature, the ADRs they cite, and the
      tests_first entries. Read code before assuming where things are.
   f. Create the branch: git switch -c feat/F-NNN-<short-kebab-title>
      (fix/<topic> for a fix, chore/<topic> for tooling).

2. Build it, one acceptance criterion at a time (red, green, refactor)
   a. Write the test for the criterion (start with the tests_first entries, using
      the exact file and test names given). Run it. It must FAIL, and for the
      reason the criterion describes, not because of a typo or a missing import.
      Save the failing command and output for the pull request.
   b. Write the least production code that makes it pass. Run it: GREEN.
   c. Refactor with the suite green. Run the package's tests again.
   d. Next criterion. Expected values come from the spec or from
      tools/reference/expected/reference.json, never from running your own code.
   e. Forbidden: tests of getters or constants, re-computing the expected value
      with the code under test, mocking the unit under test, weak assertions
      (err != nil alone, length > 0, toBeDefined), regenerating snapshots or golden
      files to match new output, skipping or disabling tests.

3. Prove it like a user would
   a. Backend-only feature: an HTTP-level test through the real router and a real
      temp database covers every endpoint the feature touches.
   b. Any user-visible feature: run `make build`, then the feature's Playwright spec
      (or add the Playwright check the feature names) against bin/wtrain:
        make e2e   (or: cd frontend && npx playwright test e2e/<spec>.ts)
      For layout work, also take screenshots at 390 and 1280 px in light and dark,
      look at them, and fix what is wrong before going on.
   c. Run `make verify`. It must pass. Never use --no-verify, never skip a hook.

4. Commit and open the pull request
   a. Conventional Commit: `feat(scope): imperative summary` (≤ 72 chars), blank
      line, a body that says why and what changes for the owner, then the footer
      `Refs: F-NNN`. Squash-merge titles use the same form.
   b. In the same pull request, and only if steps 2 and 3 are fully done:
      set "passes": true for THIS feature in feature_list.json. This is the only
      edit you may make to that file. Never change ids, order, criteria, tests,
      spec_refs or another feature's flag.
   c. Add the progress.md entry (template at the top of that file).
   d. Push the branch and open the pull request with .github/pull_request_template.md
      filled in: what and why, the red output, the green output, the e2e proof.
      Do not merge it yourself.

5. Stopping
   Stop only for these reasons, and say which one in progress.md:
   - DONE: the feature's pull request is open with passes set and verify green.
   - BLOCKED: a decision the spec cannot answer and two sound designs with a real
     trade-off, a contradiction between spec documents, a missing credential or
     host, or a dependency whose pull request is not merged yet. Record it (below)
     and stop; do not guess on a decision that changes stored data, the API
     contract or what the owner sees.
   - PARTIAL: the feature needs more than one pull request (about 600 changed lines
     each, generated files excluded). Open the coherent, green part with passes
     still false and list exactly what remains.

   Do NOT stop early because:
   - the feature is large or touches many files (size is never a reason);
   - a test is hard to write (find the seam; ask only if the spec is silent);
   - make verify is slow (run it anyway);
   - an unrelated test is flaky (record it in progress.md as a blocker note
     and fix it in its own fix/ pull request first if it blocks verify);
   - you finished the code but not the e2e proof (the proof is part of the feature).

   Recording a blocker: add to progress.md under the session entry
     Blocker: <one sentence>
     Evidence: <file:line, command output or spec quote>
     Options: <A, with consequence> / <B, with consequence>; recommended: <A or B>
     Needed from: owner | reviewer | infrastructure
   and append the same question to docs/spec/open-questions.md under
   "Non-blocking leftovers" if it does not block, or as a new ranked row if it does.
   Leave passes false. Commit the note on your branch and push it.
````

## Notes for whoever starts the sessions

Before the first session, merge the specification branch into `main` (fast-forward): the routine starts from `main` and runs `tools/speccheck/speccheck.py`, which exists only after that merge. The first session takes F-001. Before F-001 passes there is no Makefile; the routine says what to run instead. Each session ends with an open pull request; merge it (squash) after review with REVIEW.md before starting a session whose feature depends on it, otherwise that session will stop as BLOCKED by design. Several sessions can run in parallel only on features whose `depends_on` are all merged and which touch different areas.
