<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of usage-rules-web-page, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): give the rules of a web page a page of their own`, over `5fa58570`, on the branch `worktree-usage-rules-web-page`.
- Answers: increment 1b of `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`.
- The critique: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-web-page/critique.md`. The scripts: `source/` beside it.

Words used here: a *fault* is a small change made on purpose, to see whether a test fails. *Seen* says that one fails. C6 or X3 is the name of a rule in the inventory, `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md`. The *homes* are `source/homes.psv` of the design, which gives each rule its place.

## Agreed

- Increment 1b: what `README.md` says of a web page goes to `docs/web.md`. A rule of use has one home, outside `.ai-docs/`; inside stay the reasons, the rejected options and the pointer.
- The session `manager-sessioni-claude` started the run and answered, on the user's delegation, on 2026-12-30:

| # | Question | Answer |
| --- | --- | --- |
| 1 | `README.md` has five parts on a web page today: the colours, the fonts, the text, the space, the measures of a result. The design moves some of them now, and the space with increment 7. What moves? | All five, word for word. `docs/space.md` stays with increment 7. Pieces 3 to 6 of the space, still to build, write in `docs/web.md` |
| 2 | Is there a limit of lines? | None in `armorer/`. The report gives both numbers, and a trial that the moved lines are the same: the rules before and after, compared as text |
| 3 | X3, "the choice of the reader is kept from one visit to the next", was public nowhere. Where? | In the row of `data-theme`. The user had decided it, ADR 0006 |

- Level: normal, because each door is two-way until 1.0.0, no token is added, renamed or changed, and nothing changes what a page draws. One critic.
- **The design is not edited,** though answer 1 changes one line of its plan: a report is closed once its run has ended. `.ai-docs/code/docs.md` and `.ai-docs/topics/design/space.md` say the change.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The page of a web page, with the five parts | `docs/web.md`, `README.md` | two-way until 1.0.0 | "The words before and after", below; the 38 tests that read it, each red without the page |
| 2 | Done. The links to it: from "Use it", the fonts and the text of `README.md`, from the other two pages, and from the list of the roles, with its writer | `README.md`, `docs/colour.md`, `docs/program.md`, `cmd/generate/`, `tokens/generated/roles.md` | the same | `TestTheReadmeLeadsToEachPage`, `TestPagesLinkToWhatIsThere`, `TestReadmeLinksToWhatIsThere`: a wrong address in each is seen |
| 3 | Done. The tests follow the text | `tokens/*_test.go`, `fonts/faces_test.go` | two-way | the same faults on the old text and on the new, below |
| 4 | Done. A class that a page names is a class of the sheet, or of a rule of that page | `docs/docs_test.go`, `TestPagesNameClassesThatAreThere` | two-way | nine faults that nothing saw before |
| 5 | Done. The changelog, the docs of the paths, the Map | `CHANGELOG.md`, `.ai-docs/`, `CLAUDE.md`, `AGENTS.md` | two-way | read |

**The size.** `README.md` loses 488 lines and gains 4. `docs/web.md` has 503 lines: 462 stood in `README.md` byte for byte, and 41 are new or changed, many for the address of a link alone. Outside `.ai-docs/` the rest is 247 lines added and 184 removed, nearly all of them tests.

No ADR: ADR 0141 already holds the structure, and answer 1 moves a line of the plan and no rule. The number 0157, kept for this work, is free.

## The words before and after

`python3 -I source/moved.py <commit before> <commit after>` compares the text of the five parts, with the marks of a link taken out.

- The 8 blocks of code are the same bytes.
- Of the 4,034 words outside them, 3,998 stand in the same order. The other 36 are "in a web page", in five headings and three links to them, and four words whose sign changed with them: "[Text", "[Fonts", "shape" and "is."
- 51 words are new or have a new sign beside them. All of them, but for the three shorter links:

| Where | Before | Today | What it binds |
| --- | --- | --- | --- |
| "Colours", the row of `data-theme` (X3) | nothing public | "Keep that choice from one visit to the next." | new, by answer 3 |
| "Colours", a new item (C9) | nothing | "What this page says of a colour of yours, or of a role that you set, is how the file behaves with one, and no leave to have one: the rule is in [Colour]." | nothing new: it closes an open point of increment 1a, that the page read as leave |
| "On paper" (C11) | "Their sign and their words say which state it is." | "Their sign and their words say which state it is, as [Colour] asks." | the same, with the link to the rule |
| five headings | "Colours in a web page", "Fonts in a web page", "Text in a web page", "Space and shape in a web page", "The measures of a result in a web page" | the same, with no "in a web page" | the page says it once |

- The opening of the page is new too: what is in it, and where the rest is. It ends with "Nothing checks these rules on your work", as each page does.
- 22 links before, 24 now: the two to `docs/colour.md`. Each of the others opens the same file or the same part.

**Rule by rule, against the homes.** Every rule that they give to `docs/web.md` for increment 1 is there: C6, C10, C32, C33, C34, C41 to C46, X3, X5 to X9, X14, X15, S31, S33, S34 and D22. Of those for increment 3, T33 is there already; X17, T30, T31 and T35 are not public yet, and `.ai-docs/code/docs.md` says so.

**Said twice today, and left,** since the answer was word for word. `.ai-docs/code/docs.md` names each with the increment that takes it away: words of 15 descriptions in the two tables, four phrases of "Foundations", the role of each part of a result, C11, and the proof of one line.

## Faults

`source/faults.py` takes the text of the five parts and makes one fault at a time: a word or a number between backticks changed, a number of the prose, the address of a link, an item or a row taken out, a block taken out, a heading changed. It runs the tests of `docs/` and those of `tokens/` that read the page, but for the ones that open a browser and the one below. The same faults went on `README.md` before the move and on `docs/web.md` after it.

| | Faults | Seen |
| --- | --- | --- |
| `README.md`, before | 391 | 238 |
| `docs/web.md`, today | 394 | 251 |

- **None that was seen before passes now.** 11 more are seen: nine classes, by the new test, and two names with a dot, by the test of the names, which the text did not have before it moved.
- What is not seen is words, and the rules that only a browser shows. `.ai-docs/code/tokens/unheld.md` lists them, by the new name of the page.
- `TestReadersAreToldWhereATitleIsLarger`, too slow for each fault, got three of its own: all seen.
- **In the browser,** 12 faults by hand in the rules, in the page to copy and in the code of the faces: all seen.
- **In `README.md`,** a name that is not there, of a property, an attribute, a class, a size: six faults, all seen, so what is written there again is still read.
- **In the code of `docs/docs_test.go`,** each value and condition, taken out or replaced by a near one. What held nothing in the first draft is gone. Two near ones still pass: the classes read from the whole page and not from its blocks, and a class with no space before it. Each makes the test see less, and no text of today shows it. By hand `.field .foo` and `.css`, in the prose, are both seen.

**Before the change, red.** With the text moved and the tests as they were, more than 30 tests failed.

## Surface

None on a system. For who reads the package: one page more, and `README.md` shorter by 484 lines. An old address of one of the five parts opens `README.md` at its top. The changelog says so, and gives the new headings.

## Rollout

- It reaches its readers with the push to the default branch: no version is published, and no tag exists.
- After it, the owner opens `README.md` on the forge, follows "A web page", and from there one link of each kind: a part of the page, `docs/colour.md`, a file of `tokens/`.
- The signal to go back: a link that opens nothing.

## Checks

- Of the fast checks: Go on Armorer, Python and the licences on the whole repository, the generated files, the parity of `CLAUDE.md` and `AGENTS.md`, the whitespace. All pass.
- The unit tests of Armorer, `docs/`, `cmd/`, `fonts/`, `tokens/` and `results/`: all pass on the final tree.
- Not run here, by the word of the manager session: the check of the whole repository, which that session runs on what it pushes. CI runs it again, with the unit tests of every package on a clean machine.

## Verified

- On the final tree: the tests, the links, the names, the comparison of the words, the faults.
- The Figma file, read only, on 2026-12-30: it agrees with `docs/colour.md`.
- One run of the faults was thrown away: its ceiling of time stopped it halfway, and left a fault in the scratch copy. The numbers above are of a new run, in eight short pieces, with the page compared before and after each.
- **Not seen:** the page as the forge draws it.
- **Beside the work:** `.ai-docs/reports/crits/2026-12-30-type-claims.md` landed on the same day, with 15 findings on the claim and on the page to copy. They change rules, the style sheet and an ADR, so they are a work of their own. Their place is `docs/web.md`, and the words that they quote are there, unchanged.

## Way back

Revert the commit. `README.md` has its sections again, and the tests read them there. Nothing else reads `docs/web.md`.

## Independent critique

- Level: normal, because each door is two-way, no token changes, and nothing changes what is seen.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 158,726 tokens, 3.4 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-web-page/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed: the row "a slide, a cover, a sheet of A4" of `README.md` leads to "On paper" and to "Fonts" of the page, where a browser draws or prints it | `README.md`, read: only the row of a web page led there | `bar:` the first proposal below |
| 2 | Accepted, important, fixed: the two messages name `docs/web.md`. Every other message of the tests that names `README.md` was read again: each speaks of it | `tokens/claim_test.go`, `checkTable` | `work:` two messages kept the old name, and a message is read only when its test fails |
| 3 | Accepted, minor, fixed: the old sentence is back, with the link alone | `source/moved.py`: 3,984 words in order, now 3,998 | the second proposal below |
| 4 | Accepted, minor, fixed: the sentence is under "Choose the view" in `unheld.md` | `README.md`, "Choose the view" | |
| 5 | Accepted, minor, fixed: `docs.md` says "from the two style sheets", and the page opens with links to the motion and to the data of a result | read | |
| 6 | Accepted, minor, fixed: the four phrases and C11 are in the list | the four, read in both files | |
| 7 | Accepted, minor, fixed: the changelog says that the links break, and gives the new headings | read | |
| 8 | Accepted, minor, fixed: "and no leave to have one: the rule is in [Colour]" | `docs/colour.md`, "Take a role, never a colour" | |
| 9 | Accepted, minor, fixed in both docs | `isHeadingOf` of `tokens/views_test.go`, read | |

**The runner-up of the critic,** the text, the fonts and the space each in a page of its own now, with 4,556 words in this one. Not taken: answer 1 moves them word for word, once. Increments 3 and 7 write `docs/type.md` and `docs/space.md`, and take their part from here.

### Rebuttal

None: no finding was rejected.

## Proposal

Two lines wait for the yes of the user in person: the delegation of the manager session does not reach the skills.

1. For `.claude/skills/revisiona/checklist.md`, after "A check that is moved or removed keeps what it proved before, or the change says what":

   > A text that moves to another file still has a way in for each reader its old place served, from the page that reader opens first.

   The fault it would have caught: finding 1. The case can be seeded: the row of a slide with no link to "On paper". Recommended: yes.

2. For `/implementa`, "Write and prove", the line that `.ai-docs/reports/reviews/2026-12-25-implementation-usage-rules-colour.md` proposed and that still waits:

   > A rule that moves to another file: the report puts its old words beside the new ones, and names each word that changes who or what it binds.

   The class came back: finding 3. Recommended: yes.

## Sources

Read on 2026-12-30:

- The design, its `source/homes.psv` and the inventory; the report of increments 0 and 1a; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0006 and 0141.
- `README.md` at `edcc6140`, whose bytes are those at `5fa58570`; the docs of each path touched.
- Go 1.27.5 and the pinned Chrome headless shell 159, by the tests.
