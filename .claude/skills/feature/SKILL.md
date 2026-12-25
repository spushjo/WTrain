---
name: feature
description: Start a WTrain session. Picks the next feature of the backlog (or the one named), builds it and opens its pull request, and keeps working until that is done or blocked.
argument-hint: "[F-NNN or a request, empty for the next feature]"
disable-model-invocation: true
hooks:
  Stop:
    - hooks:
        - type: command
          command: node
          args: ["${CLAUDE_PROJECT_DIR}/.claude/skills/feature/stop-check.mjs"]
---

You are implementing WTrain, a self-hosted training log, one feature per session.
The repository is the source of truth. Follow this routine exactly.

The owner's request for this session, empty for the next feature: $ARGUMENTS

1. Start-up (always, in this order)
   a. Claude Code loads .claude/CLAUDE.md by itself; read it if it is not in your context. Read .claude/rules/frontend.md if the feature touches frontend/.
   b. Run `git log --oneline -15` and `gh pr list --state all --limit 10`. Read the Handover
      section of the newest pull request, and of your feature's newest one if it has any.
   c. Update and check the baseline:
        git fetch origin && git switch main && git pull --ff-only
        make deps        # once per clone; skip if make does not exist yet (before F-001)
        make verify      # before F-001 exists: python3 tools/speccheck/speccheck.py
      If the baseline is red, your feature is "make main green again": fix only that,
      as a `fix(...)` pull request with a failing test first where one can reach it,
      and say so in its Handover. Do not start a feature on a red main.
   d. Pick the feature: the FIRST entry of .claude/feature_list.json whose "passes" is false
      and whose every depends_on entry has "passes": true. Skip a feature only if
      an open pull request finishes it. If its open pull request is a draft, or its Handover says
      PARTIAL or BLOCKED, the feature is still yours: continue from there. A feature or fix named
      in the owner's request comes first.
      F-056 and F-057 have their own instructions, which add to this routine and win where they
      differ: docs/redesign/dtf/1-design-spec.md and docs/redesign/dtf/2-frontend.md.
   e. Read every spec_refs section of that feature, the ADRs they cite, and the
      tests_first entries. Read code before assuming where things are.
   f. Create the branch: git switch -c feat/F-NNN-<short-kebab-title>
      (fix/<topic> for a fix, chore/<topic> for tooling).

2. Build it test first, then keep few tests (07-testing-strategy.md, "Two kinds of tests")
   a. Guard test first. Write one test that walks the feature's main path where the owner or a
      client meets it: an API call, a CLI run, a browser journey, an upgraded database. Start
      from the tests_first entries, and extend an existing test when one already walks that
      path. Run it. It must FAIL for the reason the criterion describes, not because of a typo
      or a missing import. Save the output for the pull request. This test stays; it goes green
      when the feature works. If it has to change on the way, the pull request says why.
      For a bug, the guard test is the reproduction.
   b. List the behaviours and edge cases the criteria demand and the guard test does not show.
      Leave out what has no logic of its own: styles, wiring, copy. Those are proven in step 3.
   c. Take the list one item at a time, and add to it what you discover:
      - write a scratch test at the lowest level that shows the behaviour fast; see it fail for
        the right reason;
      - write the least code that makes it pass;
      - refactor the code while everything is green.
      In this loop run only the test at hand, and the package's tests after a refactor.
      Scratch tests may sit beside the code and test internals. Name them *_scratch_test.go,
      *.scratch.test.ts (npx vitest run --config vite.config.ts <file>) or
      e2e/*.scratch.spec.ts. Git ignores these names, so they never reach the repository.
   d. Expected values come from the spec or from tools/reference/expected/reference.json, never
      from running your own code. The forbidden tests of 07-testing-strategy.md are forbidden
      as scratch tests too: they cannot fail for a useful reason.

3. Prune, then prove it like a user would
   a. When the feature works, decide what to keep. Go through the criteria and your list, and
      ask what the owner loses if this breaks later without anyone noticing. Keep a test only
      if that loss is real and no kept test would already fail. Prefer another assertion or
      table row in an existing test to a new test. One to three new tests are usual for a
      feature; more need a reason in the pull request.
      Always guarded: stored data and migrations, numbers the owner sees, login and access
      (scopes, another user's rows), the invariants of 07, and a bug that was fixed.
   b. Prove the guard: for each criterion, break the code that delivers it, see a kept test
      fail, restore the code. Where nothing fails, keep a test after all, or name the gap and
      why it is acceptable in the pull request.
   c. Delete the scratch tests by name. `find internal tests frontend/src frontend/e2e -name
      '*scratch*'` must print nothing. Never use `git clean`: it also deletes the ignored
      data/ with the local database.
   d. Any user-visible feature: run `make build`, then its journey against bin/wtrain:
        make e2e   (or: cd frontend && npx playwright test e2e/<spec>.ts)
      For layout work, also take screenshots at 390 and 1280 px in light and dark, look at
      them, and fix what is wrong before going on.
   e. Run `make verify`. It must pass. Never use --no-verify, never skip a hook.

4. Commit and open the pull request
   a. Conventional Commit: `feat(scope): imperative summary` (≤ 72 chars), blank
      line, a body that says why and what changes for the owner, then the footer
      `Refs: F-NNN`. Squash-merge titles use the same form.
   b. In the same pull request, and only if steps 2 and 3 are fully done:
      set "passes": true for THIS feature in .claude/feature_list.json. This is the only
      edit you may make to that file. Never change ids, order, criteria, tests,
      spec_refs or another feature's flag.
   c. End the pull request description with the Handover section of the template. Under Notes,
      write only what the next session cannot learn from the diff. A fact that every later
      session needs goes into .claude/CLAUDE.md or the spec instead.
   d. Push the branch and open the pull request with .github/pull_request_template.md
      filled in: what and why, the red output, the green output, the e2e proof.
      Do not merge it yourself.

5. Stopping
   End every turn with a line `Status: DONE | PARTIAL | BLOCKED | WAITING`; a hook sends you back
   to work without it. With DONE and PARTIAL give the pull request link, the result of
   make verify, the design-reviewer verdicts if the look changed, and what remains. The first
   three words are also the Handover's Status. Stop only for these reasons:
   - DONE: the feature's pull request is open with passes set and verify green.
   - BLOCKED: a decision the spec cannot answer and two sound designs with a real
     trade-off, a contradiction between spec documents, a missing credential or
     host, or a dependency whose pull request is not merged yet. Record it (below)
     and stop; do not guess on a decision that changes stored data, the API
     contract or what the owner sees.
   - PARTIAL: the feature needs more than one pull request (about 600 changed lines
     each, generated files excluded). Open the coherent, green part with passes
     still false and list exactly what remains.
   - WAITING: a background command will wake you up, you have answered a question of the
     owner, or the next step needs their approval. Never use it to ask whether to go on.

   Do NOT stop early because:
   - the feature is large or touches many files (size is never a reason);
   - a test is hard to write (find the seam; ask only if the spec is silent);
   - make verify is slow (run it anyway);
   - an unrelated test is flaky (record it in the Handover as a blocker
     and fix it in its own fix/ pull request first if it blocks verify);
   - you finished the code but not the e2e proof (the proof is part of the feature).

   Recording a blocker: fill in the Handover's Blocker as
     Blocker: <one sentence>
     Evidence: <file:line, command output or spec quote>
     Options: <A, with consequence> / <B, with consequence>; recommended: <A or B>
     Needed from: owner | reviewer | infrastructure
   and append the same question to docs/spec/open-questions.md under
   "Non-blocking leftovers" if it does not block, or as a new ranked row if it does.
   Leave passes false. Push the branch and open the pull request as a draft, so the
   Handover is on record even when the code is not ready.
