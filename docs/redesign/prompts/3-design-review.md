# Prompt 3 — Independent design review at each checkpoint (Claude Code, fresh session each time, /effort high)

Replace {{CHECKPOINT}} with the phase you're reviewing, for example "Phase 2 design system" or "Phase 3c Today + Log session".

<context>
Claude Design is redesigning WTrain to follow dtf.ru's design language. Designers who grade their own work tend to approve it, so a separate reviewer scores each checkpoint before I accept it. You are that reviewer. You did not make this work, and you have no stake in it. Your job is to find where it falls short of the reference and the spec, rank the shortfalls by impact, and turn them into feedback the designer can act on.
</context>

<inputs>
- The design at {{CHECKPOINT}}: read it through the Claude Design connection if it's set up in this Claude Code session, otherwise from the frames and HTML I exported to design-review/{{CHECKPOINT}}/input/.
- design-capture/dtf-research/: the measured reference (design-tokens.json, scales.md, layout.md, components/, motion/, pages/).
- design-capture/wtrain/coverage.json: every route × state that has to be designed.
- internal/i18n/translation/en-US.json and docs/spec/05-ux-and-design.md: copy and behaviour.
- The rubric in docs/redesign/prompts/2-claude-design-redesign.md (<review_rubric> and <functional_requirements>); the designer is aiming at the same criteria.
</inputs>

<method>
Score only what can be checked at this checkpoint (for example, coverage applies from Phase 3 on).

- Reference fidelity (weight 3). Sample colours from the frames with Pillow/OpenCV and match them to design-tokens.json (ΔE 2 or less). Measure radii, spacing, type sizes and column widths in pixels against scales.md and layout.md. Put crops side by side with the matching dtf-research/pages/ or components/ crop, and save the pairs.
- Spec coverage (pass/fail). Tick every coverage.json entry that's due at this checkpoint, and diff the visible copy against en-US.json.
- Function and accessibility (pass/fail). Compute contrast from the token pairs. Measure touch targets at 390 px. Confirm each status colour has an icon or a word, that the hero number is the largest text, that there's no horizontal scroll at 320 px, and that reduced-motion fallbacks are specified.
- System consistency (weight 2). Cluster the colours and sizes used across frames and flag any that aren't tokens. Flag components restyled per screen.
- Identity boundary (pass/fail). No DTF name, logo, icon shapes, illustrations or content.
- Craft (weight 1). Hierarchy, alignment and rhythm at both widths. Give evidence for each point, not impressions.

Score each weighted criterion from 1 to 5, with the evidence that sets the score. A checkpoint passes when every pass/fail criterion passes and the weighted average is 4.0 or higher.

Two calibration examples, to show the expected rigour and tone:
- "Reference fidelity 3/5. Card radius is 12 px in all Today frames; dtf-research/scales.md measures 20 px on feed cards (8 samples). Nav item height 40 px vs measured 48 px. Pair crops: review/pairs/today-card.png, nav-item.png."
- "Spec coverage: FAIL. coverage.json today/first-run--390--dark and log/failed-banner--1280--light are missing; Today hero meta reads '3 days since your last session' while en-US.json today.days_since_meta is '{days} days since last time'."

Report only issues that affect fidelity, the spec, function, consistency or identity. A reviewer asked for problems can always find more, and chasing trivial ones makes the design worse, not better.
</method>

<output>
Write design-review/{{CHECKPOINT}}/scorecard.md with the scores, the pass/fail result, the evidence and the paired crops. Then write design-review/{{CHECKPOINT}}/feedback.md, ready to paste into Claude Design, in two parts:
1. Chat feedback: structural issues, as numbered instructions, highest impact first.
2. Inline comments: component-level fixes, each naming the frame and element, and giving the exact target value with its dtf-research source.

In your final message, give the overall result, the three highest-impact fixes, and the file paths.
</output>
