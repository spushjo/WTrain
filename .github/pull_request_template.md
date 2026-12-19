## What and why
<!-- One paragraph. Link the feature (F-NNN) or issue. -->

## Test evidence
<!-- Required. Paste the failing run from before the change and the passing run after. -->
Before (red):
```
<command and its failing output, trimmed to the relevant test lines>
```
After (green):
```
<the same command, passing>
```
End-to-end check, as a user would do it:
<!-- Playwright spec name and result, or the manual steps and a screenshot for UI changes. -->

## Checklist
- [ ] `make verify` passes locally
- [ ] Spec documents updated if behaviour or contract changed (and `.github/claude/progress.md` notes any scope change)
- [ ] Migration + upgrade test included if the schema changed
- [ ] `make gen` output committed if API structs or routes changed
- [ ] No test was weakened, skipped or deleted to get green
