<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of usage-rules-motion, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): give the motion a page of its own`, on the branch `worktree-usage-rules-motion`, over `7b450f42`. Written over `c25daa8b`: nothing of Armorer changed between the two.
- Answers: increment 5 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, with no design of its own: the manager session said so.
- The critique: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-motion/critique.md`. The scripts: `source/` beside it.

A *fault* is a small change made on purpose, to see whether a test fails: *red* says that one does, *green* that none does. M1 to M25 are the names of the rules in `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md`.

## Agreed

- The rules on the motion go to a new page, `docs/motion.md`, in the form of `docs/colour.md` and `docs/type.md`. `README.md` loses its paragraph on the motion and leads there. No name, value, class or generated file changes.
- Level: normal, because words change a meaning and each door is two-way. One critic.
- The session `manager-sessioni-claude` started the run and answered, on the user's delegation, on 2026-12-30:

| # | Question | Answer |
| --- | --- | --- |
| 1 | M6 waits for the user. What of it goes out now? | "What arrives is whole from its first instant, and no word moves." What may fade stays inside, with the veil |
| 2 | M21 and ADR 0143 differ on the first line round a dialog. Which one goes out? | ADR 0143: the first line is the edge of the dialog |
| 3 | The signature, its 5 s and the field of lines: out or in? | the signature and its 5 s stay inside until there is a calmer picture; the field of lines goes out |
| 4 | No generated file holds the motion. Who gives the values to who reads no token file? | a table in the page, still and moving, held by a test on the token files, and a line that says when it leaves |

Four questions more, after the critique, answered the same way on the same day:

| # | Question | Options | Answer |
| --- | --- | --- | --- |
| 5 | Does the first line round a dialog, its edge, travel or fade? | it is there whole from the first instant, in every context; it travels too, from 8 px | the first, as recommended |
| 6 | ADR 0143 puts the ground of the page between the three lines. Does it go out? | one line, `color.surface.page`; it waits with the veil | the first, as recommended, and more: a rule in `docs/web.md` takes away the black that a browser puts behind a `<dialog>`. Nothing is said of a veil on the page behind |
| 7 | What does an answer that closes show? | the lines of a thing removed, in Product as in Brand; no line; silence | the first, as recommended |
| 8 | Two signed rules that the plan did not count: the page settles before the lines are measured, and a text that comes a bit at a time has no line until it ends | both; the first; none | both, as recommended |

**Answer 7 has no drawing behind it for Product.** The signed one, "A gap that shuts" of `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`, is a note of Brand. Product follows by the rule of the dose, Brand "as Product, and the signature" (ADR 0056), and nobody has seen it there.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The page: what moves, when the lines come, how they close, who sees them move, the words, the values. A cover, a slide and a sheet are said once, at the top: nothing moves there | `docs/motion.md` | two-way until 1.0.0 | nine tests of `tokens/motion_page_test.go`, all red on the old `README.md` with no page. `TestTheReadmeLeadsToEachPage`, `TestPagesLinkToWhatIsThere`, `TestARuleStandsInOnePlace` and `TestAPageOnASubjectJoinsTokens` see it too, by the faults |
| 2 | Done. `README.md`: its 13 lines on the motion are 3, and a row leads to the page. The 26 lines that the plan counts hold the styles of the text too, which left with increment 3 | `README.md`, `docs/web.md`, `docs/program.md`, `CHANGELOG.md` | two-way | the row and the links, by the faults |
| 3 | Done. The rule `dialog::backdrop`, answer 6 | `docs/web.md`, `tokens/sheet_test.go`, `tokens/browser_test.go`, `tokens/testdata/browser/` | two-way | with the rule taken away the browser gives `rgba(0, 0, 0, 0.1)` on the screen and on paper, in the 12 choices of a section: red. **The first form of this test proved nothing:** its dialog was closed, and passed without the rule. The page now opens it with `showModal()` |
| 4 | Done. What left the tests: `TestReadmeNamesEachMotion` and `TestReadmeListsWhoMoves`, with their two helpers | `tokens/motion_test.go` | two-way | what they saw, a name that is no token and a context in the wrong list, is seen on the page: "the row left out", "Evidence moves in the words" |
| 5 | Done. The docs of the paths, and the Map | `.ai-docs/code/docs.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/{tests,unheld}.md`, `.ai-docs/topics/design/motion.md`, `CLAUDE.md`, `AGENTS.md` | two-way | read; the two files of the Map are the same bytes |

**Each rule read against each medium.** A slide, a sheet and a cover: none applies but M24, the field of lines, which says so by itself. A program: M10 names the setting of a web page alone in the plan, so the page names the one of a desktop on Linux too. Evidence, and who asks for less motion: each line of "When the lines come" is said of Product and Brand, and "Who sees them move" says what is left.

**What did not go out:** M6, what may fade, and the veil behind a dialog, which wait for the user; M23, the signature, and its 5 s of M8, which wait for a calmer picture. `.ai-docs/code/docs.md`, "Open points", says where each one enters.

**What the page takes from outside the 25 rules:** the side and the form of the lines, upright at the left edge and level under the seam (ADR 0058); and answers 6 to 8.

No ADR: ADR 0141 holds the structure, and no choice here is dear to undo.

## The faults

- **`source/faults.py`, 52 faults, one at a time: 42 red, 10 green.** With no fault all is green. The green ones are rules turned round in words: a slide moves, words travel, a menu has lines, the edge of a dialog fades, the context wins over the setting, the lines are measured first, grounds in place of borders, a switch of our own, a line drawn at its rest, 0 for less motion. No test holds them: `.ai-docs/code/tokens/unheld.md` says so, and a review reads them.
- **`source/mutants.py` lists from the diff each number, each name, each context and each link of the lines that a page gained, and changes one at a time into a near one:** 87 changes, 82 red. Five are green: the year of the licence, the two numbers of the example "38 of 120 files", the 1 of the portal, and Brand as the home of the field of lines.
- **It swaps each two names that stand one after the other, too:** 22 changes, 20 red. The two green ones change the order of a list, "`motion.arrive`, `motion.leave` or `motion.fade`", where it says nothing. This is the class of finding 6, made by a script and no longer by hand.
- Two holes were found so before the critic: the two heads of the table swapped, and the contexts of "When the lines come". Both are held now.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

- It reaches its readers with the push to the default branch: no version is published.
- After it, the owner opens `README.md` on the forge, follows "a web page or a program, where something changes", and from there one link of each kind: `tokens/motion/`, a part of `docs/web.md`, a part of `docs/program.md`.
- Who has copied the rules of `docs/web.md` and opens a `<dialog>` sees the page behind it lose a faint black: `CHANGELOG.md` says it.
- The signal to go back: a rule of the page that a signed decision or an example of the package contradicts.

## With the other works

- **The grid of ADR 0160** comes after this. It shares `CHANGELOG.md`, `docs/home_test.go`, `docs/program.md`, `docs/web.md`, `.ai-docs/code/tokens.md` and `.ai-docs/code/tokens/{tests,unheld}.md`. In `docs/program.md` both add an item at the end of one list: both stay.
- **The veil, ADR 0158,** when the user says yes: its rule, `dialog:modal::backdrop`, takes the place of `dialog::backdrop`, with the item under the rules, the row of `tokens/browser_test.go` and the selector of `tokens/sheet_test.go`. `tokens/testdata/browser/page.js` opens the dialog in the same way in both. Its line on the lines of a dialog that cross a filled button answers "nothing darkens it" of `docs/motion.md`, which must be read again then.
- **The style sheet and the JSON file:** when both hold the motion, the table of the page goes, with `TestThePageOfMotionGivesTheValuesOfEachDose`.

## Checks

- Of the fast checks: Go on `docs/` and `tokens/` with golangci-lint 2.16.0, Python, JavaScript, JSON, TOML, Bash, the licences, the commit messages of the whole history, the parity of `CLAUDE.md` and `AGENTS.md`, the whitespace. All pass.
- The unit tests of every package of Armorer, in parts, each under two minutes: all pass on the final tree. The six generated files are in line, byte for byte.
- Not run here: YAML, whose tool is not built in this worktree, and no YAML changed; `task check` whole and the unit tests of the whole repository, which the manager session runs on what it pushes, and CI after it.

## Verified

- Each of the 25 rules is on the page or in the description of a token that it sends to, but for those of "What did not go out". Read again on the final text, by hand.
- `prefers-reduced-motion`, once in the pinned browser, with the preference and without. `reduced-motion` of `org.freedesktop.appearance` in the interface of the portal at its tag, and asked once on this desktop. The black of the browser, `rgba(0, 0, 0, 0.1)`, in the pinned browser; that it takes `color.border.structure` from Lc 56.5 to 42.6 in light, measured by the critic, and the same in the topic.
- The Figma file, read only, on 2026-12-30, before the first line of this work: "Motion With Meaning" `596:861` and Visual Alignment `596:3077`. Nothing there contradicts the page. The connector did not answer later that day, and nothing more was needed.
- **Not seen:** the page as the forge draws it; an answer that closes in Product; the lines of a dialog with an edge that does not move, since no component is built. Not tried: a program, a screen reader, anything with people.

## Way back

Revert the commit. The rules on the motion stand again in `README.md`, and its two tests read them there.

## Independent critique

- Level: normal, because words change a meaning, by a two-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide. Cost: 137,828 tokens, 4.1 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-motion/critique.md`. Nothing was rejected, so there is no rebuttal. The critic did not read the fixes.

### Verdicts

Each evidence was read or run again.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed by answer 5: the edge is there from the first instant, and neither travels nor fades; two lines close round it. The row, the colour and "less motion" say the same | the four places of the page, read; ADR 0143, "Decision" | `held:` `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| 2 | Accepted, important, fixed on the page and in the topic, which said less than its ADR: by the state, by the name, or as a status message, and once | ADR 0057, "Decision" | `bar:` the proposal below |
| 3 | Accepted, important, fixed by answer 6 | `getComputedStyle(d, "::backdrop")` in the pinned browser: `rgba(0, 0, 0, 0.1)` | `bar:` the same |
| 4 | Accepted, important, fixed: the setting of a desktop on Linux, and one item that chooses the column by the setting and the context, and from there on asks only where a line starts. Of other systems nothing was read, and `.ai-docs/code/docs.md` says so | the interface of the portal, 1.21.1: 1 is reduced motion, and an unknown value is no preference | `bar:` the proposal of `.ai-docs/reports/designs/2026-12-30-usage-rules-type.md`, a rule is read against each medium, which waits for the user |
| 5 | Accepted, important, fixed by answer 8 | the topic, the end of "The tokens"; "Patterns and guidelines" of the foundations | `bar:` the proposal below |
| 6 | Accepted, important, fixed: the four tests compare the names in the order of the sentence, and `docs.md` says so | the four faults, planted again: red | `held:` `.claude/skills/revisiona/checklist.md`, "reads where each name stands". The class came back, so the next rung is here: `source/mutants.py` swaps each two names |
| 7 | Accepted, minor, fixed: "the artwork of the brand", and its many lines | `README.md`, the artwork | |
| 8 | Accepted, minor, fixed by answer 7 | `note-brand-close.png`, looked at | |
| 9 | Accepted, minor, fixed: "before Disks" and "after Memory" | "Patterns and guidelines", third row | |

### The proposal

For `.claude/skills/implementa/SKILL.md`, "Before writing". It waits for the yes of the user, and the manager session carries it:

> - A list that a plan or a design drew from the docs, as its rules or its cases, is read again against
>   those docs and their ADRs: what they sign and the list leaves out, or says in less, is asked or
>   named in the report.

It would have caught findings 2, 3 and 5: the list of 25 rules did not hold them, and the topic or an ADR did. No case of an evaluation is seeded: the skill is not run by one.

## Sources

Read or run on 2026-12-30:

- The plan and its `rules.md`; ADRs 0055 to 0061, 0120, 0125, 0141, 0143; `.ai-docs/topics/design/motion.md`; the two reports of the foundations of the motion; `docs/`, `tokens/`, and their docs.
- `data/org.freedesktop.portal.Settings.xml` of `flatpak/xdg-desktop-portal` at the tag 1.21.1, read with curl; the schemas of `gsettings-desktop-schemas` 50.0 on this machine.
- Go 1.27.5, golangci-lint 2.16.0 and Chrome Headless Shell 159.0.8154.112, which the project pins.

Not verified: `task check` of the whole repository on the final tree.
