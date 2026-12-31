<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the skill lines, 2026-12-31

- Skill: /implementa
- Commit: read at `aeaff519`, then moved onto `3d376592`, which changes the same row of `.ai-docs/README.md`, "A decision changed": it holds what both ask, joined after the critique. The commit that holds this report is the change.
- The run was started by the session `manager-sessioni-claude`.

## Agreed

Seventy lines or so, proposed for the skills by the reports of 2026-12-24 to 2026-12-30 and kept in one list by the manager session. The user decided, 2026-12-31, in person:

- in are the lines whose fault came back at least twice; doubles are joined; the others are thrown away;
- for each line kept, this report names two cases, read at their source. With no second case the line falls;
- a line that exists is changed rather than a new one added;
- one commit, in `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.codex/` and `.ai-docs/` alone.

"Twice" is read here as two works or two runs. Two findings of one review are one case. Where the second case is the review, or the next round, of the same subject, the table says "same subject". The numbers 7 and 41 fell after the critique; the others keep theirs.

- Level: normal, because the change touches skills, whose failure is silent (`.ai-docs/critique.md`).
- Door: two-way, each line. A revert takes them back.

## Points

Paths are under `.ai-docs/reports/`. "New" is a line of its own; "changed" is more words in a line that stood.

### `.claude/skills/implementa/SKILL.md`

| # | What it asks now | | The two cases |
| --- | --- | --- | --- |
| 1 | What was agreed, and its lists, are compared with the docs and with each ADR of the user | new, from two | `reviews/2026-12-30-design-line-colours.md` 3, and `reviews/2026-12-30-implementation-line-colours.md` A1, B1: ADR 0006 loosened twice (same subject). For the lists: `reviews/2026-12-30-implementation-usage-rules-motion.md` 2, 3, 5, and `reviews/2026-12-30-implementation-usage-rules-space.md` 2, 3, 5, 6 |
| 2 | Near faults: a pattern with no ends, a name with nothing to pick, a name in any case | changed | ends: `reviews/2026-12-24-implementation-canvas-tokens.md` M1, M2, and `reviews/2026-12-25-implementation-full-palette-2.md` 2. Names: `reviews/2026-12-24-implementation-change-mark-role.md` f4, and `…-full-palette-2.md` 1. Case: `reviews/2026-12-25-result-trend.md` 6, and `reviews/2026-12-25-implementation-general-test.md`, "+12 mw" for MW |
| 3 | Near faults: a loop cut short | the same line | `reviews/2026-12-23-implementation-contrast-2.md` R5, and `reviews/2026-12-25-result-trend.md` 6 |
| 4 | A trial runs under a cap | new | every program of the machine closed twice: `reviews/2026-12-25-implementation-space-tokens.md`, the notes on its trials, and the briefs in `reviews/2026-12-25-result-verdict/critique.md`, "has stopped twice" |
| 5 | What a new check cleans away is a fault of the list | changed | `plans/2026-12-30-structure-of-the-code/critique.md` 2, second table, `path.Clean`; `reviews/2026-12-30-implementation-structure-of-the-code-2b.md` 1, `path.Join` (same subject) |
| 6 | A refusal of the code is never taken as true | new | `reviews/2026-12-25-implementation-random-results.md`, "believed the name of the refusal"; `reviews/2026-12-25-general-test.md` 2, the decimals (same subject) |
| 8 | A text written by the code is read beside its data | new | `reviews/2026-12-25-implementation-result-sentence.md`, rows 1 and 3 of its corrected texts, and `reviews/2026-12-25-result-sentence.md` 3 (same subject) |
| 9 | What a refusal tells is obeyed on the refused text | the same line | `reviews/2026-12-25-result-contract.md` 4, and `reviews/2026-12-25-result-words-and-kinds.md` 2, 3 |
| 10 | A rule is written in one place | changed | `reviews/2026-12-30-implementation-usage-rules-motion.md` 1, four places, and `reviews/2026-12-30-implementation-usage-rules-space.md` 1, "the class came back". Both had the old words, "whole in both" |
| 11 | A rule that moves has a row for each clause | new, from three | `reviews/2026-12-25-implementation-usage-rules-colour.md` 3, `reviews/2026-12-30-implementation-usage-rules-web-page.md` 3, and the two of the lists in 1 |
| 12 | An example kept as right, and what a page says to write, are given to what judges them, when there is one | new, from two | `reviews/2026-12-25-result-trend.md` 1, and `reviews/2026-12-30-implementation-docs-cover-and-sheet-fixes.md` A1 |
| 13 | A file to copy is filled with two more results | new, from two | `crits/2026-12-30-docs-slide.md` 3, 4, and `crits/2026-12-30-docs-cover-and-sheet.md` 1 |
| 14 | Comments that a tool prints are docs too | changed | `reviews/2026-12-25-implementation-full-palette.md` 1, and `reviews/2026-12-25-implementation-narrow-window.md` B5 |
| 15 | Each accepted limit has its line outside | the same line | `reviews/2026-12-25-implementation-styles-of-the-text.md` A3, A4, B1, and `reviews/2026-12-25-implementation-data-tokens.md` A1; nine more reports have it |

### `.claude/skills/revisiona/checklist.md`

| # | What it asks now | | The two cases |
| --- | --- | --- | --- |
| 16 | A limit is guarded on both its sides | changed | `reviews/2026-12-25-result-verdict.md` 1, and `reviews/2026-12-25-result-sentence.md` 1, 2 |
| 17 | Two texts of one value are compared with each other | changed | `reviews/2026-12-26-implementation-result-piece.md`, row 12 of its corrected texts, and `reviews/2026-12-26-result-piece.md` 2 (same subject) |
| 18 | A random test proves what its generator types | new | `designs/2026-12-24-result-contract-2.md`, verdicts 2, 4, 6, 20, and `reviews/2026-12-25-random-sentences.md` 3, 4, 5 |
| 19 | The bad moment is set by hand | new | `incidents/2026-12-30-end-of-a-browser.md`: the test that was red in CI, and verdict 1, the test written to mend it (same subject) |
| 20 | A published name is read by who has the package alone | new | `reviews/2026-12-30-published-names.md` 4, 5, 6, 7, 9, and `crits/2026-12-26-design-systems-space-and-shape-rules/critique.md`, second table, 8, 9 |
| 21 | A rule for every medium is read against each | changed | `designs/2026-12-30-usage-rules-type.md` 1 to 5, and `reviews/2026-12-30-implementation-usage-rules-motion.md` 4 |
| 22 | Two sentences never say opposite things | new, from two | `reviews/2026-12-29-implementation-space-lines-and-distances.md` 1, 2, and `reviews/2026-12-30-design-line-colours.md` 1, 4 |
| 23 | A rule to copy: each value from its words | changed, from two | `reviews/2026-12-25-design-type-in-the-resolved-views.md` A1, and `designs/2026-12-30-cover-and-sheet-to-copy.md` 1: the script wrote what the page did not say. On a page with no attribute, and in a section: `reviews/2026-12-25-implementation-space-tokens.md` A3, and `reviews/2026-12-30-design-page-grid-and-margin.md` 2 |
| 24 | The same: in another place than ours | changed | `reviews/2026-12-25-type-faces.md` 4, another origin, and `reviews/2026-12-30-implementation-usage-rules-results-page.md` 3, another folder |
| 25 | The same: its number is worked out by a test | changed | `reviews/2026-12-25-type-in-the-resolved-views.md` 4, and `…-usage-rules-results-page.md` 5 |
| 26 | A class is tried on each element, beside a reset | new | `crits/2026-12-24-design-systems-icon-foundations.md` 2 · E, and `crits/2026-12-29-type-classes.md` 1, 3, 5, 8, 9 |
| 27 | A schema is compiled in another language | new | `reviews/2026-12-25-result-contract.md` 2, and `reviews/2026-12-25-result-words-and-kinds.md` 1 |
| 28 | A part that takes its size from around it | new, from three | `crits/2026-12-30-type-claims.md` 3 to 5, and `crits/2026-12-30-page-grid-and-margin.md` 3 |
| 29 | What opens over a page, at the largest text in the smallest window | changed, from four | `crits/2026-12-26-design-systems-space-and-shape-rules.md` B1, B2, and `…-rules-2.md` B1, B2 (same subject) |

### The others

| # | Where, and what it asks now | | The two cases |
| --- | --- | --- | --- |
| 30 | `/progetta`: a claim is tried with one case of each kind outside it | changed | `designs/2026-12-24-type-tokens.md` A1, and `reviews/2026-12-25-design-type-tokens.md` A1 (same subject) |
| 31 | `/progetta`: false lines by file and line, and those left | changed | `reviews/2026-12-24-design-resolved-views-list.md` A3, and `designs/2026-12-25-full-palette.md` 4 |
| 32 | `/progetta`: a group that could stand alone is tried alone | changed | `reviews/2026-12-23-design-token-source.md` A5, and `reviews/2026-12-25-design-type-tokens.md` A4 |
| 33 | `/progetta`: faults listed by a script | changed | `reviews/2026-12-24-design-motion-tokens.md` A2, B2, and `reviews/2026-12-25-design-type-tokens.md` B4 |
| 34 | `/progetta`: what one of a unit is worth | changed | `reviews/2026-12-25-implementation-narrow-window.md` B1, and `reviews/2026-12-25-type-in-the-resolved-views.md` 1 |
| 35 | `/sistema-progetta`: the runner-up has its best values | changed | `systems/2026-12-24-chromatic-steps.md` 1, and `systems/2026-12-25-full-palette.md` A2 |
| 36 | `/sistema-progetta`: the side called today is drawn as signed | changed, from two | `systems/2026-12-24-chromatic-steps.md` 5, and `systems/2026-12-25-space-and-shape-alternatives.md` 2 |
| 37 | `/sistema-progetta`: a plate says by itself what it shows | new | `systems/2026-12-25-full-palette.md` 4, 5, and `crits/2026-12-25-design-systems-full-palette.md` V1, V2, S7, on the round after the fix (same subject) |
| 38 | `/sistema-progetta`: a rule is proved by its effect | changed | `crits/2026-12-25-design-systems-space-and-shape-foundations-3/critique.md` B1, B2, B9, and `crits/2026-12-26-design-systems-space-and-shape-rules/critique.md` 7, "0 faults does not cover this" |
| 39 | `/ricerca-analizza`: what the project has, and the rule under test, are quoted | new, from two | `research/2026-12-25-landscape-design-systems-completeness.md` 5, 7, 8, and `research/2026-12-25-landscape-space-and-shape.md` 5, 7 |
| 40 | `/ricerca-analizza`: one test for every row | changed | `research/2026-12-23-landscape-open-source-typefaces.md` 6, and `research/2026-12-25-landscape-space-and-shape.md` 4 |
| 42 | `.ai-docs/critique.md`: faults that take two places, and a new kind | changed, from two | two places: `reviews/2026-12-25-implementation-result-words.md` M1 to M6, and `reviews/2026-12-25-implementation-result-kinds.md` M1 to M6. A rule lost for one kind: the same M1, M3, M5, and `incidents/2026-12-30-decimals-of-pairs.md`, a check asked "of `things` alone" and not of pairs |
| 43 | `.ai-docs/critique.md`: no path of the machine in what is kept | changed | `reviews/2026-12-24-design-one-ink-in-print/critique.md` and `reviews/2026-12-25-implementation-narrow-window/critique.md`; more than twenty files have one |
| 44 | `.ai-docs/craft.md`: the smallest window with the largest text, a layer open | changed | the two of 29 (same subject) |
| 45 | `.ai-docs/README.md`: an ADR that wins on a line quotes it and answers it | changed | `designs/2026-12-24-type-tokens.md` A5, and `crits/2026-12-25-design-systems-full-palette.md` S4 |
| 46 | `CLAUDE.md`, `AGENTS.md`: a rule of use has one home, outside | new | `plans/2026-12-25-usage-rules.md`, 13 of 22 mistakes break a rule written nowhere outside, and `reviews/2026-12-30-implementation-usage-rules-web-page.md`, row 3 of its questions |
| 47 | `/sistema-progetta`: a distance holds for each kind of sight, or says for which | changed | `systems/2026-12-24-chromatic-steps.md` 1, the case against an option in one deficiency alone, and `systems/2026-12-25-full-palette.md` A3 |

### Out

| Line | Why |
| --- | --- |
| "The test compares the whole text the sentence stands in" | already mended in the skill |
| What a design tells a later work to do | `/progetta` has it: "What the design says of another work" |
| A limit between two dates | `/sistema-progetta` has it |
| The list of the roles in "Commands" | `CLAUDE.md` has it |
| A sentence tried with no attribute, in a section, and printed | in 23; "printed" stood already |
| A flag of a tool looked at in its picture | in 38; alone it has one case |
| A rewrite held by a file of answers | one case, the contract of a result |
| The faults run on the older lines too | one case, `reviews/2026-12-25-result-verdict.md` 8 |
| How to do a random result again, before it starts | one case, `reviews/2026-12-25-general-test.md` 4 |
| How to tell a fault from the machine, and what it made kept | one case, `reviews/2026-12-30-implementation-usage-rules-results-page.md` 2 |
| A test of a loop is given an end | part of 4; no case of its own |
| A file served behind a policy, by a strict server, late or missing | part of 24; one case each, `reviews/2026-12-25-type-faces.md` 1 to 4 |
| An audit names the views it did not open | `/sistema-progetta` has it: "a state no check reaches is named" |
| What a route only carries along is asked alone | one crit, the third of the foundations of space and shape |
| What a design refuses, tried on a list of the ways | one case, the design of `render` |
| A planted fault prints what it changed | one case, the chromatic steps |
| A limit first run on what is signed | one case accepted, the role of a chromatic step |
| What an increment ships is true with it alone | one case, the full palette |
| A measure reads both its sides from the source | one run, the landscape of colour |
| Edges and marks at 100, 150 and 200% | one case, the audit of the controls |
| A wrong value put in the data of another work | one case, the strength of a colour |
| A text that moves keeps a way in | one case, the page for the web |
| A limit with no source | one case, the colours of the lines |
| A limit taken from a value the code worked out | one case, the decimals of pairs |
| A length that changes moves what stood on it | one case, the grid of a page |
| A page opened on an emulated phone | one case, the claims |

A fault of these that comes back is the second case.

## Surface

None: no code, no published file.

## Rollout

A skill reads its new words at its next start. The signal to go back: a skill that stops on a line it cannot follow.

## Checks

- `task check` of the whole repository: green on the text that the critic read. On the text after its fixes it was stopped in the checks of monados, at the word of the manager session, which runs it on each commit before main; what comes before them there had passed, the licences and the files of Armorer among them.
- The unit tests of Armorer, on the text after the fixes: green, 15 packages. No Go file of a test names `.ai-docs/` or `CLAUDE.md`, so they hold nothing of this change.
- `cmp AGENTS.md CLAUDE.md`: the same bytes. `git diff --check`: nothing. The numbers of the ADRs: none twice, and no ADR is new. Each report that the tables cite is a file that exists.
- `.codex/` and `.agents/` hold links and pointers to `.claude/` (`.ai-docs/codex.md`), so nothing changes there.
- The mutation trial is of the full level.
- Left to main: `task check` and the unit tests, whole.

## Verified

- Each case above was opened at its report. The searches for a second case ran over all of `.ai-docs/reports/`.
- Not verified: that the lines change what a run finds. No evaluation exists for `/implementa`, and `/revisiona eval` has no case yet.

## Way back

`git revert` of the commit. Nothing else reads these lines.

## Independent critique

- Level: normal, one critic: a skill fails in silence.
- Critic: `.claude/agents/critic.md`. It reran the cases of the tables at their source.
- Count: 18 rows, from 15 findings, one of them split in three, and one of the rebuttal: 16 accepted, 2 rejected, 0 to decide; 2 withdrawn after the rebuttal. Cost: 187 thousand tokens, 5 minutes.
- The brief, the reply and the rebuttal: `2026-12-31-implementation-skill-lines/critique.md`. The fixes came after it, and no critic read them.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1a | Accepted, for the rows 7 and 42. 7 is out, in two rows of "Out". The second half of 42 keeps a second case, found now | `incidents/2026-12-30-decimals-of-pairs.md`, "Root cause": the check asked it "of `things` alone", and pairs passed | `work:` a pair of singles counted as one class in this list |
| 1b | Rejected: the two cases of 12 are one class | both were refused by the judge of the project, which nobody had asked | |
| 1c | Rejected: the two cases of 24 are one class | both work where they are kept and lose their parts elsewhere, with no word | |
| 2 | Accepted: 41 is out. The blue lines of ADR 0148 were read as another case, and are none: no route carried them | `crits/2026-12-26-design-systems-space-and-shape-rules.md`, finding 5 | `work:` as 1a |
| 3 | Accepted: the line names the page with no attribute and the section, with their two cases; "none added by hand" has another second case | `designs/2026-12-30-cover-and-sheet-to-copy.md`, finding 1 | `work:` as 1a |
| 4 | Accepted: in, as 47 | "Add protanopia and tritanopia", in the critique of the chromatic steps | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "An absolute word": "one case" is one, and the set was searched by too few words |
| 5 | Accepted: in, in 2 | "+12 mw" for MW passed three starts | `held:` the same line |
| 6 | Accepted: an ADR of the user that quotes the line it wins on is no reason to stop | `.ai-docs/README.md`, "A decision changed" | `work:` two lines of this change, read apart |
| 7 | Accepted: 4 alone is cited, and what was left out has its row | `reviews/2026-12-25-type-faces.md` | `held:` `.claude/skills/implementa/SKILL.md`, "it names each word that changes who or what the rule binds", new here |
| 8 | Accepted: 5, 6, 8, 29, 30 and 44 say "same subject" | the headers of those reports | `work:` a rule of this report |
| 9 | Accepted: "when there is one" is back | most of `docs/` has no check | `held:` as 7 |
| 10 | Accepted: "Open points" of `.ai-docs/skills.md` says that the new lines have no case | read | `held:` `.ai-docs/skills/learning.md`, "or why none can be seeded" |
| 11 | Accepted: three rows in "Out" | the list | |
| 12 | Accepted: "unless a decision names the exception" | `data.run-small`, `type.claim.2` | |
| 13 | Accepted: neither name stands in the skill | `.ai-docs/skills.md`, "No tool of the project in its text" | |
| 14 | Accepted: the sizes are below, and the lines are wrapped | `wc -w` | |
| 15 | Accepted: nine more | the search, run again: eleven | |
| R1 | Accepted, from the rebuttal: the words of 12 hold the example of a test too | `results/testdata/examples.json` is not published | |

**What it says of the whole change,** and stands: 2, 10, 15, 23 and 30 to 33 are classes where a line stood and was not followed. `.ai-docs/skills/learning.md` asks the next rung for them, a script or a test, and words are not it. The user chose words here. The rung is still owed: a script that lists the near faults of a diff would hold 2, 3 and 33.

### The size

| File | Words before | Words now |
| --- | --- | --- |
| `.claude/skills/implementa/SKILL.md` | 1,480 | 1,956 |
| `.claude/skills/revisiona/checklist.md` | 2,919 | 3,343 |
| `.claude/skills/progetta/SKILL.md` | 2,931 | 3,020 |
| `.claude/skills/sistema-progetta/SKILL.md` | 3,252 | 3,416 |
| `.claude/skills/ricerca-analizza/SKILL.md` | 1,822 | 1,876 |

`/implementa` is a third longer, and each of its runs reads the checklist too. That is the cost.

### Rebuttal

1b and 1c went back once, and the critic withdrew both. It added R1.

## Sources

- The repository at `aeaff519`, read on 2026-12-31.
- The list of the manager session, read on 2026-12-31. It is not kept in the repository; each of its lines is above, by its subject.
