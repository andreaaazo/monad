<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the skill lines, 2026-12-24: the critic's brief and reply

A part of `.ai-docs/reports/reviews/2026-12-24-skill-lines.md`. The words are as they were sent; their headings are one level lower. The verdicts are in the report.

## Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The project is Armorer, in `/home/andreaaazo/Dev/monad/.claude/worktrees/skill-lines/armorer`. Every path below starts there, unless it is absolute. Read only: change no file there or in any other worktree, no long test, no `WebFetch`, no git command outside that worktree (read files of other worktrees as files). A short trial runs in a scratch copy outside every worktree.

### Read first, whole

`CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/skills/learning.md`, `.ai-docs/critique.md`, and the bar, `.claude/skills/revisiona/checklist.md`, with its "Scale of gravity". `.ai-docs/README.md`, "Writing", "Limits" and "When to write what".

### The work

One commit, `61656ee8`: `git show 61656ee8`. It adds eight lines to the bars of four skills, and one entry to `.ai-docs/skills.md`. Read each line in its file, with the section around it. A skill is read whole by an agent that starts a run with no knowledge of the case a line came from, so a line must work by its words alone.

The user, asked for these lines, delegated the choice of them to another session, which chose them; that they enter is settled. Their words are not: a line may be changed, joined with another, or taken out.

### The eight lines, and the real fault each comes from

Read each fault in its report, with the code or the text it speaks of, before you judge its line.

1. `.claude/skills/implementa/SKILL.md`, "Write and prove": "List the faults by program, from each line of the diff that holds a value, a condition or a message, and change one thing in each: a list by hand leaves out the lines its author does not think of." From finding 2 of the critique in `.ai-docs/reports/reviews/2026-12-24-implementation-type-token-reader.md`. That report names earlier ones of the class: M5 of `2026-12-23-implementation-open-fonts-2.md`, B2 of `2026-12-23-open-fonts.md`, M6 of `2026-12-24-implementation-open-fonts.md`, M1 of `2026-12-24-implementation-change-mark-role-2.md`, all in `.ai-docs/reports/reviews/`.
2. The same file and section: "Its test compares the whole section, never pieces of it, and the sentences it sends to: a word between two pieces, or a line after the last, changes unseen." From findings 1, 2 and 6 of `.ai-docs/reports/reviews/2026-12-24-resolved-views-list.md`, and M1 to M4 of `.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views-list-2.md`.
3. `.claude/skills/revisiona/SKILL.md`, "Phase 3: judge": "Before the verdict, fetch the default branch again and read what it gained since the run began: a decision there can end the work." From `.ai-docs/reports/reviews/2026-12-24-resolved-views.md`, as the end of "To decide" of `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md` tells it, and ADR 0053.
4. `.claude/skills/revisiona/checklist.md`, "Tests": "A test that compares a text with the data goes both ways, and reads where each name stands: the entry that speaks of it, and its heading, as "Removed"." From finding 2 and B1 of `.ai-docs/reports/reviews/2026-12-24-canvas-tokens.md`, and M4 of `.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens.md`.
5. The same section: "A test that looks an entry up by its name says that name when it is missing: a panic stops the program, and hides the tests that had not ended." From "Proposal" and the seeded fault of `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role.md`, and finding 3 of `.ai-docs/reports/reviews/2026-12-24-design-change-mark-role.md`.
6. `.claude/skills/progetta/SKILL.md`, "Phase 4: decide", at the end of "Then argue against it": "A fault that rejects an option is tried on the best form of that option, never on the first one written." From finding 1 of the critic in `.ai-docs/reports/designs/2026-12-24-transition-reader.md`, and finding 1 of the critic in `.ai-docs/reports/designs/2026-12-24-stroke-style-reader.md`.
7. The same Phase 4, its last point: "What a design tells a later work to do is tried with the signed form of that work, its tests too, and again after the last change of any draft; what was not tried is not promised." From findings 2, 4, 6 and 7 of `/home/andreaaazo/Dev/monad/.claude/worktrees/sheet-measures/armorer/.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`.
8. `.claude/skills/sistema-progetta/SKILL.md`, "Role and bar": "The rule that judges a result is read where its study uses it, for that comparison alone: a limit between two dates never judges two things." From question 1 of "To decide" of `/home/andreaaazo/Dev/monad/.claude/worktrees/result-contract/armorer/.ai-docs/reports/designs/2026-12-24-result-contract.md`, and ADR 0119 in `.ai-docs/decisions/` of that same worktree.

### The questions

For each of the eight, answer all three, with the evidence:

- a. Would the line, by its words as they stand in the file, have stopped each fault it comes from? Take the text or the code of that day, follow the line to the letter, as an agent that does not know the case would, and say what it would have done. Name each fault of the list that it would not have stopped.
- b. Does it repeat, or contradict, a line that is already there: in the same skill, in the checklist, in `.ai-docs/principles.md`, or in another file the same run reads? Quote that line.
- c. Is it understood without knowing that case? Name each word that can be read in two ways, and each reading.

Then, for the commit as a whole: does the entry of `.ai-docs/skills.md` say what is true, and does any doc of `.ai-docs/` now say something false? Does the commit do what the section "The proposal" of `.ai-docs/skills/learning.md` asks of a line, and no more?

For each finding, propose the shortest words that would mend it, exact and ready to write.

### What you return

The shape your definition gives: the first line, the tools, the table of findings, the runner-up, and what is right as it is. Before the table, one table of eight rows with your answers a, b and c, each in one or two sentences.

## Reply

- Given: commit `61656ee8`, the bar, the eight source faults with their reports, and three questions. Not given: any verdict of the author, or a report of this commit. The brief says that the entry of these lines is settled, so I judge their words only.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. One trial ran in a scratch copy, `/tmp/crit.o8mW`. No file of a worktree was changed.

Paths start at `/home/andreaaazo/Dev/monad/.claude/worktrees/skill-lines/armorer`. "Reviews" is `.ai-docs/reports/reviews/`.

### The eight lines

| Line | a. Would it have stopped its faults? | b. Repeats or contradicts? | c. Clear without the case? |
| --- | --- | --- | --- |
| 1 | **Finding 2: not surely.** I tried it: one legal reading leaves all six lines green (finding 1). M5, B2 and M6 of the fonts: no, they are inputs nobody tried, not lines of the diff. M1 of the change mark: perhaps, since it swaps one condition for a near one. | It weakens the sentence before it, "change or delete alone **each** value, condition and message". | No. "By program" can mean "with a script" or "program by program". "One thing in each" can mean each line or each value. "Faults" has no introduction in this section. |
| 2 | Findings 1 and 6, M1 and M2: yes. Finding 2: in part, since the title "On paper" is no sentence. M3 and M4: not by its words, since a schema and a resolver document have no section. | It pulls against "or name it among what no test holds", in the same bullet. | No. "Its test" follows "A rule written in two places", so it reads as the test of that rule only. |
| 3 | Yes for that run, by luck of the clock. A review started two minutes later would have missed the same ADR (finding 3). | No repeat. "Again" has no first fetch in the skill. | "Since the run began" is clear but wrong. "Can end the work" does not say which verdict follows. |
| 4 | Four of the five faults of finding 2, and M4: yes. "A later line that removes a value": not surely, since nothing says which place wins. | No. It sits well beside the line on a changelog. | Mostly. "Goes both ways" and `as "Removed"` need a second reading. |
| 5 | The lookup of the data step: yes. Finding 3 of the change mark: no, that lookup was by place, not by name. | No. It is a sharper case of principle 5, "every message says what failed and where". | Yes. |
| 6 | Transition: yes. Stroke style: not surely, since its two reasons were false statements, not a fault seen in a form. | It extends the sentence before it, which covers the runner-up only. | "Fault" also means a seeded fault here. "The first one written" can be the first option or the first form. |
| 7 | Findings 4, 6 and 7: yes. Finding 2: not surely, since the motion's loss exits 0 and the line does not say what to compare. | It overlaps the bullet above it, and contradicts how the skill treats untried claims (finding 5). | No. "Later work", "signed form", "tried" and "any draft" each have two readings. |
| 8 | Yes: `least` is defined in the history of monados, between two dates. | It is close to the line above it, and could join it. | No. Two dates are also "two things", and "a limit between two dates" reads as a deadline. |

### Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Line 1, followed to the letter, can pass the fault it was written for.** "Change one thing in each" allows one change per line, and each of the six lines of finding 2 holds two or three values. Change the kind of the fault and a test goes red, so the line looks held while its place is still free. The report says this is what happened: "it moved the place of one, with another change beside it that a test saw". The line also narrows "each value" of the sentence before it. **Write:** "List these changes with a script, one for each value, condition and message of each line of the diff, never one for each line: a list by hand leaves out what its author does not think of." | important | A copy of `123ed705`, with the seven cases added after the critique taken out of `styleCases`. At `internal/dtcg/read.go` 50, 52, 98, 109, 113 and 249, one change at a time: `spot.path()` to `spot.owner` is **green six times of six**; the kind to `Range` is **red six times of six**; the control is green. Rerun on a fresh copy: `/usr/bin/python3 -I /tmp/crit.o8mW-t.py <go 1.27.5>`, from the root of the copy. | reproduced | words of the line that ask for more than one change on a line with three values |
| 2 | **Line 2 does not reach half of its own cases, and its subject is wrong.** (a) "Its test" follows "A rule written in two places is whole in both", so a new reader ties it to that rule. (b) M3 is the description of `input` in a schema, and M4 is in the resolver document: neither has a "section". (c) Finding 2 says "The title can change, and the link breaks", and the line asks for "the sentences" only. (d) "Never pieces of it" is not what the project does. The test it comes from leaves three rows to another test. `TestReadmeOfPaperSaysWhatTheViewsSendTo` looks for three pieces with `strings.Contains`, and `tests.md` names the rest as held by no test, which the bullet allows. **Write:** "The test of such a sentence compares the whole text it stands in, a section or a description, and the title and the whole sentences it sends to; what it leaves out is named there too: a word between two pieces, or a line after the last, changes unseen." | important | `.claude/skills/implementa/SKILL.md`, the bullet "The same for each sentence"; `tokens/views_test.go:435` and `:453-468`; `.ai-docs/code/tokens/tests.md:198-202`; Reviews `2026-12-24-implementation-resolved-views-list-2.md`, M3 and M4, and `2026-12-24-resolved-views-list.md`, finding 2 | verified; the wrong reading of "Its" is inferred | a "section" in the schema or in the resolver document |
| 3 | **Line 3 looks at the wrong stretch of time.** It reads what the default branch gained "since the run began". What landed after the work left that branch and before the run is read by nobody: Phase 1 reads the ADRs of the worktree, which lacks them, and the skill never fetches before this line. The work left at `213b7f16`. ADR 0053 landed at 04:28:56 and the verdict came at 04:30. A review started at 04:29 would find nothing gained, and say "ready with fixes" on an ended design. The line also gives no verdict for that case. **Write:** "Before the verdict, fetch the default branch and read what it gained since the work left it: a decision there that ends the work is a blocking finding." | important | `git log --format='%h %ci %s' 213b7f16..0179696e` gives three commits, the last with ADR 0053. `git show 482665ac:armorer/.ai-docs/decisions/README.md \| grep -c 0053` gives 0. `grep -n fetch .claude/skills/revisiona/SKILL.md` gives only this line. By the "Scale of gravity", breaking "a decision of the user" is blocking. | verified; the later review is inferred from the times | a step of `/revisiona` that reads the default branch of today before Phase 3 |
| 4 | **Line 5 misses one of its two source faults.** `TestRolesMeanTheSameInBothThemes` read "the light roles **by their place** in the dark list" and stopped with "index out of range [65] with length 65". An agent that checks lookups "by its name" passes over it. **Write:** "A test that looks an entry up, by its name or by its place in another list, names it when it is missing: a panic stops the program, and hides the tests that had not ended." | important | Reviews `2026-12-24-design-change-mark-role.md`, "### 3. A role missing in light makes a test panic"; `2026-12-24-implementation-data-step-role.md`, "Proposal", which calls it the first of the class | verified | that test looking up by name on that day |
| 5 | **Line 7 forbids what the same skill asks for, and leaves "tried" open.** (a) `CLAUDE.md` says "A work is what one pull request ships: an increment", so each later increment of a design is "a later work". A code design has no signed form for them, so the line says they are "not promised", while "Report", item 11, wants each one with its files and tests. (b) The bar of `/progetta` lets a claim be "inferred", and `/sistema-progetta`, Phase 7, says "what was not tried is marked inferred". (c) Finding 4 of its source is that "tried" meant only "the files were generated". The line uses the same word and asks for no comparison. The motion of finding 2 lost its reduced form with exit 0. (d) The bullet above already asks for "the signed data of that work" and "each test that fails named", and the source report marks A6 `held:` by it. **Join the two bullets:** "What the design says of another work, that it can stay as it is or what it must do, is tried: the signed data of that work laid over the draft, what comes out compared with what that work signed, each test that fails named with what that work changes, and all of it again after the last change of any draft. What was not tried, or has nothing signed yet, is marked inferred." | important | `.claude/skills/progetta/SKILL.md:202-206` and "Report", item 11; `.claude/skills/sistema-progetta/SKILL.md`, Phase 7, last bullet; `CLAUDE.md`, "How to work here"; `/home/andreaaazo/Dev/monad/.claude/worktrees/sheet-measures/armorer/.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`, findings 2 and 4 and the row of A6 | verified; that an agent would drop its increments is inferred | a definition of "later work" that leaves out the increments of the same design |
| 6 | **Line 6 fits only one of its two cases.** In the stroke style the option was rejected on two false statements: "eight names, of which the code uses none", and a likeness to the 18 words of the weight. Neither is a fault seen in a form that was tried, so the line does not clearly ask to check them. "Fault" also means a seeded fault elsewhere in these skills. **Write:** "Each reason that rejects an option is proved on the best form of that option, never on the first form tried." | minor | `.ai-docs/reports/designs/2026-12-24-stroke-style-reader/critique.md`, finding 1. The transition case holds: `1.005*1000` against the exact decimal. | verified | a wording of that draft that rejects the constants for a fault of their form |
| 7 | **Line 8 can be read against itself, and its source is not settled.** Two dates are "two things", so "never judges two things" can forbid the limit altogether. ADR 0119 says "two systems", which is clear. That ADR lives only in another worktree, and its "Critique" is `PENDING`. **Write, joined to the line above it:** "The condition a piece states, and the limit that judges its result, are read in the doc that says how it was measured, never made from the name of a column. A limit judges only what that doc judges with it: one that says whether a result moved between two dates never says which of two systems wins." | minor | `.claude/skills/sistema-progetta/SKILL.md:82-85`; `/home/andreaaazo/Dev/monad/.claude/worktrees/result-contract/armorer/.ai-docs/decisions/`, ADR 0119, title and "Critique"; no `0119` in the register of this worktree | verified | none for the two readings; a finished critique for the ADR |
| 8 | **Line 4 does not say which place counts when a name stands in two.** One of its five faults is "a later line that removes `slide`": the name is under "Added" and, later, under "Removed". A test that finds the first heading obeys the line and stays green. **Write:** "A test that compares a text with the data goes both ways, from the data to the text and back, and reads where each name stands: the entry that speaks of it, its heading, as "Removed", and the newest place when there are two." | minor | Reviews `2026-12-24-canvas-tokens/source/faults.txt`: "green a later line that removes a value" on `fe93b72e`. The mended helper reads by release: `TestNewestReleaseSaysWhichNamesStand` in `tokens/tokens_test.go`. | the fault verified, the weak test inferred | words of the line that give the order |
| 9 | **The entry of `.ai-docs/skills.md` is true, but it is history and cannot be used.** It does not say which eight lines. It names a session that no reader can open. `.ai-docs/README.md`, "Writing", asks for "Only the facts of today". Its one useful fact is that an older report may still call a line waiting. If the words above are taken, it should also say that some differ from the proposals. **Write:** "- A report of 2026-12-24 or earlier may call a line of a skill waiting for the user's yes: the user delegated that choice, and eight are in the skills since that day, some in other words. What a skill says today wins." | minor | `.ai-docs/skills.md`, "How a skill changes"; `.ai-docs/README.md`, "Writing" | verified | a rule that asks for the history of a skill there |

### The commit as a whole

- **The entry:** true on the count, the four skills, the date and the origin. The eight texts are the proposals of the reports, word for word. I take the delegation from the brief; no file I read proves it.
- **Docs made false:** I found none. `.ai-docs/evals/README.md`, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md` and the open point on `/revisiona eval` still hold. The reports that say "waiting" are photos of their date.
- **"The proposal" of `learning.md`:**
  - Place, text and fault: given, in the source reports.
  - Why no case of an evaluation goes with the three lines of `/revisiona`: also only in those reports, so the report of this work should repeat it in one line.
  - "The shortest that would have caught the fault" is not met by lines 1, 2, 3, 5 and 7, by findings 1 to 5.
- **No more than asked:** the rest of the diff only wraps lines again.

### Runner-up

The strongest other form is five new lines instead of eight. Line 7 joins the bullet above it, line 8 joins the line on conditions, and line 6 becomes part of "argue against it". Each run reads a skill whole, and `learning.md` puts words on the lowest rung of the ladder. Two bullets that say nearly the same thing with different outcomes ("not promised", "named") are followed worse than one. What the present form has for it: each line can be traced to its report, word for word. That stops mattering once the words change.

### Right as it is

- Line 3 stands in the right place: after the user's answers, which can take long, and just before the verdict.
- Line 4 catches M4, the swapped values of `theme` and `context`: "the entry that speaks of it" is exact.
- Line 5: its reason is right and general, and it repeats no line of the checklist.
- Line 6 would have caught the transition: the careful conversion gives 1005.
- Line 7: "again after the last change of any draft" is what catches finding 6, where the four works were tried before that test was written.
- Lines 4 and 5 hold no fact of this project, as the head of the checklist asks.
- Limits: the longest skill touched has 302 lines of 500, the checklist 272 and `skills.md` 170, both under 300.
- `CLAUDE.md` and `AGENTS.md` are still the same bytes, and `git diff --check 61656ee8^ 61656ee8` is clean.
- Codex needs no change: `.agents/skills/` holds links to the same files.

Not run: the fast checks, and any evaluation, since `.ai-docs/evals/` has no case.
