## What and why
<!-- One paragraph. Link the feature (F-NNN) or issue. -->

## Test evidence
<!-- Required. The guard test: its failing run from before the change and its passing run after. -->
Before (red):
```
<command and its failing output, trimmed to the relevant test lines>
```
After (green):
```
<the same command, passing>
```
Tests kept, and what each guards:
<!-- One line per new or extended test. Then the criteria no test guards, and why that is acceptable. -->

End-to-end check, as a user would do it:
<!-- Playwright spec name and result, or the manual steps and a screenshot for UI changes. -->

## Checklist
- [ ] `make verify` passes locally
- [ ] Spec documents updated if behaviour or contract changed (the Handover names any scope change)
- [ ] Migration + upgrade test included if the schema changed
- [ ] `make gen` output committed if API structs or routes changed
- [ ] No existing test was weakened, skipped or deleted to get green; the scratch tests of this change are gone

## Handover
<!-- The next session starts from this section. -->
- Status: DONE | PARTIAL | BLOCKED
- Remaining: <PARTIAL only: exactly what is left>
- Blocker: <BLOCKED only: the format in .claude/skills/feature/SKILL.md, step 5>
- Notes: <what the next session cannot learn from the diff, or "none">
