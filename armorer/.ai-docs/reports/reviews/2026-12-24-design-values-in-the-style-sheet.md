<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of values in the style sheet, 2026-12-24

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-24-values-in-the-style-sheet.md`
- Commit: the design at `7d3082d9`, over `6e7612f1`; then `a31228ae`, with the default branch at `8ddaa9cf` merged in, where the resolved views (#270) are.
- **The author of the design and the writer of this review are the same session.** So the judgment rests on two critics that started with an empty context. Each of their findings is here, with its answer.

Words used here. *The common way*: the rule by which a group of tokens enters a generated file, ADR 0120 and "The lines of each work" of `.ai-docs/code/tokens.md`. *A view*: one choice of theme, context and medium. *The writer*: the code of increment 1, `source/values.diff` of the design. *Stops*, of a test: it fails until the work changes it.

## Verdict

- **Ready with fixes.** One finding was blocking, the motion against ADR 0117 (finding 1). It is answered and written, and critic A, who found it, read the correction again and calls it gone.
- The mechanism is sound: no wrong value, no byte changed. What was weak is the text that four other works build on, and the tests of the writer. **The type, 2, and the motion, 3, can start from the corrected text; the space, 3, and the data, 2, after increment 1.**
- Level: full, as the design: "a one-way door". This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist; where the two critics differ, both are given. Drafts are in `source/` of the folder beside this report.

| Where it is fixed | Findings |
| --- | --- |
| Done in this run, in ADRs 0120 and 0121 and the docs | 1, 2, 4, 5, 7, 11 to 17 |
| Increment 1, by `/implementa` | 3, 10 |
| Increment 2 of the design, the tokens of the space | 5 (its line of `README.md`), 6, 9 |
| The measures of the data | 6, 7, 8 |
| The tokens of the motion | 1 (its code) |

1. **The motion broke a decision without saying so, and could lose a colour in silence.** Blocking for critic A, important for critic B; found by both and by the author.
   - `.ai-docs/code/tokens.md` at `7d3082d9`, row "The motion, 3", dropped the views of `motion: reduced` from both files. ADR 0117 wants "one view for each choice of the resolver document", and its own proof fails: `views_test.go:46: the file has 24 views, the document 48 choices`.
   - A colour that only `reduced` changes, planted, left both files with the same bytes and no error. Reproduced.
   - **To decide, answered.** Keep `motion` out of the JSON by name, or write 48 views, 317 kB for 158, with each colour twice? Recommended: out. Decided by the session `manager-sessioni-claude` on the user's delegation: **out, until a value of the file changes with it; the generator stops when a dropped view differs from the kept one; before 1.0.0. The user confirms it before 1.0.0.**
   - Fix, done: ADR 0120 names the two lines of ADR 0117 it wins on. `source/motion.diff` and `source/motion-before-values.diff` hold the code, `leaveOutChoice`, its tests, and the three tests of the views in their new form. Tried with the signed motion: both files keep today's bytes. With the planted colour: both stop, and name the view. Four faults seeded in it, all caught, before and after the writer.
2. **"Each adds the text of its types to `text`" was false for the type and for the motion.** Important; both critics.
   - `text` gives one string for one token. A style of the type is several declarations, and its ink, trim and figures are in `$extensions`, which `text` never sees (`internal/css/values.go` of the draft, `readValues`).
   - The motion would have lost its reduced form in silence: with the word taken out and a transition written, the sheet has 1820 ms and no `prefers-reduced-motion`, and the command exits 0. Reproduced.
   - The styles of the type also wait for `window.wide`, a token of the space. Reproduced: "not one window.wide for narrow".
   - Fix, done: `tokens.md`, ADR 0120, and the open points of `type.md` and `motion.md` say what each later increment brings and waits for.
3. **The tests of the writer let wrong values pass.** Important; critic B. "37 caught of 38" counted the author's own faults, and says less than it seemed.
   - 12 faults of B survive in `internal/css`: a value that a medium changes in one context alone is lost, a value that follows the theme on paper is taken, every line is written `dashed`, a width that one context changes passes, and others. Rerun: `source/seed.py`. The first is not seen in the browser either: with the signed space it gives the same bytes.
   - Fix, for increment 1: `source/writer-tests.diff`, two tests: `TestWriteGivesAValueThatOneContextChangesInOneMedium` and `TestWriteRefusesAFaultOfOneContextInOneMedium`. Proof: `source/seed.py` again; the 12 are caught. Three survive, none a hole of increment 1: the two lists swapped, which the design declares, and two paths with one property, which no document can hold before the dash of the data.
4. **"Tried" meant that the files were generated, not that the work was green.** Important; critic A, critic B in part, and the author.
   - The design named the tests that stop for the space alone. A session that reads only `tokens.md` could delete a guard to get green.
   - Fix, done: "The tests that stop" of `tokens.md`, tried on `8ddaa9cf` with the signed tokens, each test alone: 17 for the type, 19 for the space, 21 for the data, 12 for the motion, with who changes each and how. The first count of the motion was 7: a panic hid the rest.
5. **The advice planned for `README.md` broke narrow windows and paper.** Important; critic A.
   - A product was to set its value on `:root, [data-context]`. A rule with no layer beats every layer, so it also beats the narrow window and paper: 512 wrong values of 3328, as 25 rem for the 290 px of a sheet. Reproduced in the pinned browser.
   - Fix, done in `space.md` for the line of increment 2: the value goes on the context, inside `@media screen and (width >= 75rem)`. Tried: 20 readings change, all of Product in a wide window. No test holds a sentence of `README.md` to what a browser does: the browser test of increment 2 takes this rule as a case.
6. **The space's test of the media lists refuses the tokens of the data.** Important; both critics.
   - It wants no list outside `page.`, and four signed tokens of the data have one (ADR 0113). "The four together" was tried before that test was written.
   - Fix: `source/space.diff`, `TestListsOfMediaAreTheSignedOnes`: the signed list of each token, and that the document has each medium it names. Tried: it passes with the space, and with the four works together once the data adds its rows; it fails without them, and with a medium spelt wrong.
7. **The data was silent on `narrow`.** Important; both critics.
   - Its signed document declares it and its lists name it. Shipped first, by the row alone, the style sheet stops: "medium narrow: none of wide, sheet".
   - Fix, done: `narrow` comes with the first of the type, the space and the data; `source/data.diff` has the line. Tried with the data alone.
8. **The dash of the data has no test of its refusal, and the message lies.** Minor; critic B. `ErrName` says "other than a to z, 0 to 9 and dots" once a dash is taken. Fix: the row of the data in "The tests that stop": the message, another sign in the three cases, and a new case with `a.b-c` beside `a.b.c`.
9. **`source/read_values.py` cannot see a property that should not be there.** Minor; critic B. With `--window-seam` published it still says "0 wrong". Fix: the browser test of increment 2 compares the set of the properties too, both ways. Until then `TestSheetHoldsTheRolesAlone` sees it. Its 3328 readings are 1248 distinct ones, not 832 as B counts: two windows and paper, 416 each.
10. **A value that follows the theme is refused with no name.** Minor; critic B. "on glass: home: the mode changes a value with no form in the sheet". Fix, in increment 1: the message holds the property, and its two cases say it.
11. **`tokens.md` said two things of who brings `narrow`.** Minor; critic B. Done.
12. **The draft of the writer does not apply once the type has shipped.** Minor; critic A. One hunk of five, on `isLeftOut`. Done: `tokens.md` says to copy the list by hand.
13. **ADR 0120 said that the style sheet writes a length "today".** Minor; the author. Done.
14. **Two tests stop for the motion only once the first is fixed.** Important; critic A, on reading the corrected text.
   - With `motion` in the views that the tests read, `TestViewsHoldTheSignedColorsOfTheRolesAlone` and `TestCanvasesKeepTheColorsOfTheScreen` turn red. A session could shrink `TestEveryViewOfTheDocumentIsRead` instead, and nothing would read the reduced values. Reproduced.
   - Fix, done: the two drafts of the motion carry the change of all three, and the table names them. Tried: the three pass and no other test falls. The same second step was tried for `narrow` on the type, the space and the data: nothing new falls.
15. **The register gave ADR 0117 whole.** Minor; critic A, on the same reading. Done: the row of 0120 says what it wins on.
16. **The text said that every draft stands on the default branch.** Minor; critic A, on the same reading. Four stand on it with the writer. Done.
17. **The draft of the type did not pass the linter, and only the design said so.** Minor; critic A, on the same reading. Done: `source/type-before-values.diff` and `source/type.diff`, which pass it.

Right as it is, tried by the critics and not broken: the three choices of the cascade (no third layer, the values written again on a section, `@media screen`); 3328 readings of the space and 6144 of the four works, none wrong; increment 1, which changes no byte of the two files; the count of the tests of the space; no surface, no dependency.

## Doors

| Change | Door | Its plan |
| --- | --- | --- |
| Increment 1, the writer | two-way | a revert; no published name, no byte changed |
| `motion` out of `input` | two-way until 1.0.0, then a major version | on the list of `.ai-docs/topics/design.md`, "Open points"; the user confirms it |
| `narrow`, the names of the properties, the measures out of the JSON | as the design says | not opened by increment 1 |

## Since the last review

None of this design: this is the first.

## Checks

Not applicable: no code of the project changed. The fast checks and the unit tests pass on the commit of this review.

The seven drafts of `source/` were built over `8ddaa9cf`, in copies, and each was applied afresh. Their Go passes the linter of the repository. Those of a work are its lines and not its tokens: its signed tables are still to write, so its tests stop until then, as `tokens.md` says.

## Independent critique

- Level: full, as the design: "a one-way door".
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second. Both were asked to attack the common way first, and told not to open the author's list of faults.
- Count A: 7 findings: 6 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 208,141 tokens, 3.4 minutes. It read the corrected text once more, since the author could not close a blocking finding alone: 6 findings gone, 1 in part, 4 new ones, all accepted. Cost of that: 264,311 tokens, 2.6 minutes.
- Count B: 10 findings: 9 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 174,739 tokens, 4.3 minutes.
- Author: findings 1, 4 and 13 were written before either reply arrived.
- The briefs, the replies and the reread, word for word: `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet/critique.md`. The first brief gave a wrong path for the tokens of the data, corrected while both read.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | To decide, answered: finding 1 | own trial, before the reply; the decision is written, and A read it again | `held:` `.claude/skills/progetta/SKILL.md`: "searched in the docs and the ADRs of the base it builds on" |
| A2 | Accepted: finding 2 | rerun: `a/t3` stops; the signed CSS of a claim, read | `bar:` the line below |
| A3 | Accepted: finding 6 | rerun: four tokens refused | `bar:` the line below |
| A4 | Accepted: finding 7 | the signed document of the data, read; then the new test alone with the data | `bar:` the line below |
| A5 | Accepted: finding 5 | rerun: 512 wrong of 3328 | `held:` `.claude/skills/revisiona/checklist.md`: "A rule that a doc gives to copy is tried as its reader copies it" |
| A6 | Accepted: finding 4 | rerun, then every test alone for the four works | `held:` `.claude/skills/progetta/SKILL.md`: "each test that fails named, with what that work changes" |
| A7 | Accepted: finding 12 | rerun: one hunk of five | |
| A, reread A | Accepted: finding 14 | rerun: one test green, two red; then the three green | `work:` a fault that shows only behind another one |
| A, reread B | Accepted: finding 15 | the register, read | |
| A, reread C | Accepted: finding 16 | rerun: only the two `-before-values` drafts apply | |
| A, reread D | Accepted: finding 17 | rerun: two lines over 100 characters | |
| B1 | Accepted: finding 2 | rerun: 1820 ms, no reduced form, exit 0 | `bar:` the line below |
| B2 | Accepted: finding 2 | the code and the signed style, read | `bar:` the line below |
| B3 | To decide, answered: finding 1 | as A1 | as A1 |
| B4 | Accepted: finding 3 | rerun: 15 survive, 12 of them holes; with the two tests, 3 | `held:` `.claude/skills/progetta/SKILL.md`: "For each value and condition the design writes, name the test that fails" |
| B5 | Accepted: finding 6 | as A3 | as A3 |
| B6 | Accepted: finding 7 | rerun: the sheet stops on `narrow` | as A4 |
| B7 | Accepted: finding 8 | rerun: the three cases, and the message | |
| B8 | Accepted: finding 9 | rerun: "0 wrong" with the leak; its count of 832 is 1248 | |
| B9 | Accepted: finding 10 | the messages, read in the tests | |
| B10 | Accepted: finding 11 | the two lines, read | |

**One proposal, waiting for the yes of the user.** The delegation does not cover the skills. For `.claude/skills/progetta/SKILL.md`, Phase 4, after "What the design says another work can leave as it is was tried":

> - What a design tells a later work to do is tried with the signed form of that work, its tests too, and again after the last change of any draft; what was not tried is not promised.

It would have caught findings 2, 4, 6 and 7. No case of `.ai-docs/evals/` goes with it: it is a line of `/progetta`, which has none.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-24:

- The design, its folder, ADRs 0120 and 0121, and the docs it changed, at `7d3082d9`; the default branch at `8ddaa9cf`.
- ADRs 0053, 0054, 0060, 0088, 0113 and 0117; the checklist, the principles.
- The signed plans and tokens of the four works: the space, third round; the type; the data, third round, in `source/src/tokens/`; the motion, second round, without its signature, which is its sixth increment.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Chrome headless shell 159.0.8154.112.

Could not be verified:

- The new text of the tests that each work changes, but for six of the motion, two cases of the data and one of the type: the rest was seen to stop, not rewritten.
- The styles of the type and the times of the motion in the style sheet: no draft of them exists.
- Paper, and a second browser.
