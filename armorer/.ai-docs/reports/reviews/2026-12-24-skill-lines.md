<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the skill lines, 2026-12-24

- Skill: /revisiona
- Commit: `61656ee8`, in the worktree `.claude/worktrees/skill-lines`, on `8ddaa9cf`. The default branch was read at `8fc753fb`, one commit ahead, which touches nothing of Armorer.
- Reviews: the whole change of that worktree, eight lines in the bars of `/implementa`, `/revisiona`, `/progetta` and `/sistema-progetta`, and one entry of `.ai-docs/skills.md`.
- **The author and the reviewer are the same session.** So the judgment rests on a critic with an empty context. It got the lines, the faults they come from and the bar, and not the findings of the author, which were written down before its reply.
- The run was started by the session `manager-sessioni-claude`, on the user's delegation. It left to this run the words of the eight lines, where the proof is clear.

## Verdict

- **Ready.** `61656ee8` alone was "ready with fixes": the words of five lines of eight could let through a fault they were written for, or the one next to it. All eight now have other words, and no important finding stands.
- Level: normal, because the change touches a skill, whose failure is silent (`.ai-docs/critique.md`). It is the first review of this work.
- The new words were followed on each fault again by the author ("After the fixes"). No critic read them: fixes ask for no new review.

## Findings

All are fixed in this run, but for 10. "Line N" counts as in "After the fixes".

1. **Line 1 could pass the very fault it was written for** (`.claude/skills/implementa/SKILL.md`, "Write and prove").
   - "Change one thing in each" line allows one change where a line holds three values. The six lines of the origin case, `reader.faults.add(kind, spot.path(), text)`, are such lines. It also narrowed the sentence before it, "change or delete alone each value, condition and message", and said it twice.
   - Reproduced on `123ed705`, with the seven cases added after that critique taken out of `styleCases`. In `internal/dtcg/read.go`, lines 50, 52, 98, 109, 113 and 249, one change at a time: `spot.path()` to `spot.owner` is green six times of six, the kind to `Range` is red six times of six, the control is green. So a line looks held while its place is free.
   - Fix: joined to that sentence, each value on its own.
   - Important. Found by the critic, who reproduced it; the author had seen the repeat.
2. **Line 2 did not reach half of its cases** (the same section).
   - M3 and M4 of its report are descriptions, in a schema and in the resolver document, which have no "section". The title of a section that a sentence sends to was not asked. "Its test" followed "A rule written in two places", and read as the test of that rule. "Never pieces of it" went against what the same bullet allows, to name what no test holds.
   - Fix: "a section or a description", the title, and what is left out named; before the sentence on two places.
   - Important; verified. Found by both.
3. **Line 3 read the wrong stretch of time** (`.claude/skills/revisiona/SKILL.md`, "Phase 3: judge").
   - It read what the default branch gained "since the run began". What landed after the work left that branch, and before the run, was read by nobody: the skill has no other fetch. ADR 0053 landed at 04:28:56 and the verdict came at 04:30, so a review started at 04:29 would have missed it. Nor did it say which verdict follows.
   - Fix: "since the work left it", and such a decision is a blocking finding.
   - Important; the times verified, the later review inferred. Found by both; the author had it as minor.
4. **Line 5 missed one of its two faults** (`.claude/skills/revisiona/checklist.md`, "Tests").
   - `TestRolesMeanTheSameInBothThemes` read a role by its place in another list, not by its name. A third case of that day, `inkOn`, looked a row up by a value it holds.
   - Fix: by its name, its place or a value it holds.
   - Important; verified. Found by both.
5. **Line 7 forbade what the same skill asks for, and left "tried" open** (`.claude/skills/progetta/SKILL.md`, "Phase 4: decide").
   - "What was not tried is not promised" fits badly with item 11 of its "Report", which wants each later increment with its files and tests, and with its bar, where a claim may be "inferred". In its own source "tried" had meant that the files were generated: the motion lost its reduced form with exit 0, so something must be compared. It said in part what the bullet above it says.
   - Fix: the two bullets are one, with what comes out compared with what was signed. "Alone and with the other works" is of this review: finding 7 of the source shows only when the data ships first, finding 6 only with the works together.
   - Important; verified. Found by the critic alone: the author had judged the line right.
6. **Line 6 fitted one of its two cases** (the same Phase). In the stroke style the option fell on two statements that were false, not on a fault seen in a trial; and a "fault" is a seeded one elsewhere in the skills. Fix: "each reason", "proved". Minor; verified. Found by both.
7. **Line 8 could be read against itself** (`.claude/skills/sistema-progetta/SKILL.md`, "Role and bar"). Two dates are two things as well. Fix: "which of two systems wins", joined to the line on conditions. Minor; verified. Found by both.
8. **Line 4 did not say which place counts when a name stands in two** (the checklist, "Tests"). "A later line that removes a value" is one of the five faults of its source: a test that stops at the first heading stays green. "Goes both ways" was clear only to who knew the case. Fix: both are said. Minor; the fault verified, the weak test inferred. Found by both, the order by the critic alone.
9. **The entry of `.ai-docs/skills.md` did not say which lines, nor that their words differ from the proposals.** Fix: it names this report. Minor; verified. Found by the critic.
10. **Two lines of the checklist have no case in `.ai-docs/evals/`,** which `.ai-docs/skills/learning.md` asks for beside a line of `/revisiona`. The folder has no case yet, and what the first one seeds is a choice of the user. The faults are named in "Open points" of `.ai-docs/skills.md`. For line 3 none can be seeded: a seeded diff has no default branch that moves. Minor. Found by the author; it stays open.

## After the fixes

The eight lines as they stand, each followed to the letter on its faults.

| # | Where | The words | On its faults |
| --- | --- | --- | --- |
| 1 | `/implementa`, "Write and prove" | "A script lists them from the diff, each on its own even where one line holds several: a list by hand leaves out what its author does not think of." | the six lines: reproduced. M5, B2 and M6 of the fonts, which its report calls of the same class, are inputs nobody tried: they are held by "one input of the size, place and kind it meets in real use" |
| 2 | the same | "The test compares the whole text the sentence stands in, a section or a description, with the title and the sentences it sends to, and what it leaves out is named there too: a word between two pieces, or a line after the last, changes unseen." | findings 1, 2 and 6, and M1 to M4: each named by the words |
| 3 | `/revisiona`, "Phase 3: judge" | "Before the verdict, fetch the default branch and read what it gained since the work left it: a decision there that ends the work is a blocking finding." | `213b7f16..0179696e` holds ADR 0053, whenever the run starts |
| 4 | the checklist, "Tests" | "A test that compares a text with the data goes both ways, from the data to the text and back, and reads where each name stands: the entry that speaks of it, its heading, as "Removed", and the newest one when there are two." | the five faults of finding 2, and M4 |
| 5 | the same | "A test that looks an entry up, by its name, its place or a value it holds, says which one is missing: a panic stops the program, and hides the tests that had not ended." | the lookup of the step, the roles by place, `inkOn` |
| 6 | `/progetta`, "Phase 4: decide" | "Each reason that rejects an option is proved, on the best form of that option and never on the first one tried." | the seconds, 1005 by the exact way; the two false statements on the constants |
| 7 | the same, one bullet with the one it was next to | "What the design says of another work, what it can leave as it is and what it must do, is tried: the signed data of that work laid over the draft, alone and with the other works, what comes out compared with what that work signed, and each test that fails named, with what that work changes; all of it again after the last change of any draft. What was not tried is marked inferred." | findings 2, 4, 6 and 7 |
| 8 | `/sistema-progetta`, "Role and bar", one bullet with the one it was next to | "The condition a piece states, and the limit that judges its result, are read in the doc that says how it was measured, never made from the name of a column. A limit judges only what that doc judges with it: one that says whether a result moved between two dates never says which of two systems wins." | `least`, which the history of monados reads between two runs of its own |

Line 1 is reproduced; the others are read against their faults, not tried by an agent that does not know them.

## Doors

- None: every change is a two-way door. A revert of the commit takes the lines back.

## Since the last review

- None of this work. The reports the lines come from had left them as proposals. Those of lines 7 and 8 are not in the default branch yet: the review of the values in the style sheet, in `.claude/worktrees/sheet-measures`, and the design of the contract of a result, in `.claude/worktrees/result-contract`.

## Checks

- The fast checks, on the mended text: exit 0. Their five parts were run apart, at the same time, with the tasks that `task --dir .. check` calls; `AGENTS.md` and `CLAUDE.md` are the same bytes.
- The unit tests, `task test:unit`: exit 0, nine packages. No code changed.
- Nothing is left to CI but the same checks after the merge of the default branch, whose `8fc753fb` moves the versions of the linters.

## Independent critique

- Level: normal, because the change touches a skill, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 199,296 tokens, 3.7 minutes.
- Author: findings 2, 4, 6, 7 and 10, and part of 1, 3 and 8, were written down before the reply.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-skill-lines/critique.md`.

### Verdicts

The numbers are those of the reply.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | run again in a copy of its own: six green, six red, control green | `held:` `.ai-docs/skills/learning.md`, "the shortest that would have caught the fault": the words were never followed on the fault |
| 2 | Accepted: finding 2 | M3 and M4, `tokens/views_test.go` and `.ai-docs/code/tokens/tests.md`, read | as 1 |
| 3 | Accepted: finding 3 | `git log 213b7f16..0179696e`: three commits, the last with ADR 0053; one `fetch` in the skill | as 1 |
| 4 | Accepted: finding 4, with a third way to look up | the finding of the change mark and `inkOn`, read | as 1 |
| 5 | Accepted: finding 5, in other words | the bar and the "Report" of `/progetta`, and the four findings of the source, read | as 1 |
| 6 | Accepted: finding 6 | the critique of the stroke style, read | |
| 7 | Accepted: finding 7 | the title of ADR 0119, and "The history" of `../monados/claude_docs/code/benchmarks.md`, read | |
| 8 | Accepted: finding 8 | `source/faults.txt` of the review of the canvas tokens, read | |
| 9 | Accepted: finding 9; the entry keeps who decided | `.ai-docs/README.md`, "Writing", read | |

### To decide

- **Do the eight lines enter, and in which words?** They enter, decided by the session `manager-sessioni-claude`: the user, asked for these lines, delegated the choice in person. The same session left the words to this run where the proof is clear. It was, for each; nothing was sent back.
- **No proposal** for a skill comes from this review.

### Rebuttal

None: no finding was rejected.

### The runner-up of the critic

Fewer lines: 7 and 8 joined to the bullets next to them, 6 inside "argue against it". Taken. Line 1 is joined too.

## Sources

Read on 2026-12-24:

- `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.ai-docs/skills.md`, `.ai-docs/skills/learning.md`, `.ai-docs/sources.md`, `.ai-docs/README.md`, `.ai-docs/evals/README.md`, the checklist and the four skills, at `61656ee8`; ADRs 0001 and 0053.
- The reports each line comes from, as the brief of the critic names them, with their `source/`.
- `internal/dtcg/read.go` and its test at `123ed705`, run with Go 1.27.5; `tokens/views_test.go`, `tokens/tokens_test.go` and `tokens/contrast_test.go` at `61656ee8`.
- In `.claude/worktrees/result-contract`: ADR 0119. Its "Critique" is `PENDING`; line 8 rests on the doc of the history, not on it.
- The Figma file, the same day: Brand Foundations, its texts, and Color Specification. Nothing in it bears on these lines.

Not verified:

- That an agent that follows the new words finds the faults: only `/revisiona eval` would measure it, and it has no case yet.
