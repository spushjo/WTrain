# Contributing to WTrain

Most of WTrain is built in Claude Code sessions, and people decide what gets built and what gets merged. This page explains how to work with those sessions. If you write code by hand, the same rules apply: read "Rules that always hold" and use the pull request template.

## The idea in one minute

- One session delivers one feature or one fix, as one pull request. A large feature takes several, one after the other.
- Git is the memory. A new session knows nothing about the last one except what is in the code, the git log and the pull requests.
- Agents never merge. The owner does, and merging means "approved".

## Set up once

1. Install Go 1.27, Node 26, Python 3.12 or later, GNU make, the [GitHub CLI](https://cli.github.com/) and [Claude Code](https://code.claude.com/docs).
2. Sign in with `gh auth login`.
3. In the repository, run `make deps`, then `(cd frontend && npx playwright install chromium)`, then `make verify`. It should pass before you change anything.
4. Open Claude Code in the root of the repository and accept the question whether you trust the folder. The guide, permissions and checks in `.claude/` only work fully in a trusted folder.

On Windows, use Git Bash and read the Windows notes in [CLAUDE.md](../.claude/CLAUDE.md).

## Run a session

Start fresh, with a new session or `/clear`, and type one of these:

| Type | To |
| --- | --- |
| `/feature` | take the next feature of the backlog, or continue an unfinished one |
| `/feature F-057` | work on that feature |
| `/feature fix: the rest timer restarts after a reload` | fix a bug with the same routine |

For a bug, say what you did, what you saw and what you expected. A screenshot helps.

The session then works on its own: it checks that `main` is healthy, writes a failing test, builds the feature, prunes its tests, runs `make verify` and opens a pull request. You can interrupt it with Esc at any time and tell it what to change.

Every turn ends with a status line:

| Status | Meaning | What you do |
| --- | --- | --- |
| `DONE` | the pull request is ready | review it |
| `PARTIAL` | this part is ready, more parts follow | review it; after the merge, run `/feature` again |
| `BLOCKED` | it needs a decision or access it does not have | answer the question under "Needed from" |
| `WAITING` | a command is still running, or it needs your answer | wait, or answer |

A check stops the session from ending without that line, and from claiming `DONE` without a pull request link and the result of `make verify`. It stays active until you leave the session or type `/clear`, so use a separate session for unrelated questions.

### Good habits

- Say what you want and why, and let the session find the files.
- Correct early. If it goes the wrong way twice, use `/clear` and start again with a better request: a long, confused session gets worse, not better.
- Do not run two sessions in the same folder. They overwrite each other's files and branches.
- Do not ask for a second feature in the same session.
- Read a permission question before you accept it. `git clean`, for example, also deletes `data/` with your local database.
- Put a lasting correction into the guide or the spec in a pull request. What you only say in a session is gone afterwards.

## The agents and tools

| Name | What it does | When |
| --- | --- | --- |
| [`/feature`](../.claude/skills/feature/SKILL.md) | the routine of a session, from picking the work to opening the pull request | you start it |
| [`design-reviewer`](../.claude/agents/design-reviewer.md) | compares screenshots with the design and scores them; it cannot change files | the session calls it when the look of a screen changed; you can ask for it by name |
| `/code-review` | looks for bugs and broken rules in the changes; ask it to follow [REVIEW.md](../.claude/REVIEW.md), which it does not find by itself | before you merge, or when a session's instructions say so |

A reviewer should not know why the author made a choice, so give it files and screenshots, not explanations.

## Tests

Sessions work test first and write two kinds of tests:

- **Guard tests** stay in the repository. They are few and check what a user notices: a browser journey, an API answer, a number, an upgraded database.
- **Scratch tests** help while the code is written and are deleted before the pull request. Git ignores their names (`*_scratch_test.go`, `*.scratch.test.ts`, `*.scratch.spec.ts`).

One to three new guard tests per feature are usual. The full rules are in [07-testing-strategy.md](../docs/spec/07-testing-strategy.md#two-kinds-of-tests).

## Review a pull request

1. Read "What and why" and the Handover at the end of the description.
2. Check that `verify` is green.
3. Look at "Tests kept", and at any requirement it names as not guarded.
4. Try the change yourself. For a screen, use a real phone.
5. For anything about data, login or the numbers shown, run `/code-review` in a fresh session.

To ask for changes, comment on the pull request, then tell a session: `Address the comments on PR #48`. Everyone can then see what was asked, and the fix lands on the same branch.

## Merge (owner)

1. `verify` is green and the branch is up to date. If it is not, use "Update branch" and wait for the checks.
2. Choose "Squash and merge". Keep the title and the description: they become the commit, and the next session reads them.
3. Delete the branch.
4. Merge before you start the next session, because it builds on `main`.

If a merged change turns out bad, use "Revert" on its pull request, then start a fix.

## Rules that always hold

- Never push to `main`, and never skip a hook with `--no-verify`.
- Never edit generated files by hand. Change the source and run `make gen` or `make reference`.
- In [the backlog](../.claude/feature_list.json), a session changes only `passes`. New features and changed requirements are the owner's decision.
- Where code and [spec](../docs/spec/PLAN.md) disagree, the spec wins. If the spec is wrong, fix it in the same pull request.
- Keep a pull request to about 600 changed lines, without generated files.
- Pull request titles follow `type(scope): summary`, at most 72 characters. The allowed types and scopes are in [08-git-and-ci.md](../docs/spec/08-git-and-ci.md#commits).
- Never put passwords, tokens or a real training database in a commit, a pull request or a screenshot. The repository is public.

## Where things are

| Path | Holds |
| --- | --- |
| [`.claude/CLAUDE.md`](../.claude/CLAUDE.md) | the guide every session loads |
| [`.claude/rules/frontend.md`](../.claude/rules/frontend.md) | the rules for the Vue app |
| [`.claude/settings.json`](../.claude/settings.json) | what agents may not do, or must ask about |
| `.claude/settings.local.json` | your own settings; git ignores it |
| [`docs/spec/`](../docs/spec/PLAN.md) and [`docs/adr/`](../docs/adr/README.md) | what WTrain does, and why it is built this way |
| [`docs/redesign/dtf/`](../docs/redesign/dtf/1-design-spec.md) | the instructions for the redesign, F-056 and F-057 |

## When something goes wrong

- **The session stopped halfway:** type `/feature` in a new session. If its work is on a branch without a pull request, name the branch.
- **It says `main` is red:** let it fix that first. No feature starts on a broken `main`.
- **`/feature` is unknown:** open Claude Code in the root of the repository, and check that your branch contains `.claude/skills/`.
- **It keeps going although you want to stop:** press Esc. To end it for good, type `/clear`.
