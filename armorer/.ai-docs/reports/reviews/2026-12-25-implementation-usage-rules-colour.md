<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of usage-rules-colour, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): publish the rules of colour and the list of the roles`, over `3277eebc`, on the branch `worktree-usage-rules-colour`.
- Answers: increments 0 and 1a of `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`.

Words used here: a *fault* is a small change made on purpose, to see whether a test fails. The *inventory* is the list of the 271 rules, in `.ai-docs/reports/plans/2026-12-25-usage-rules/source/rules.psv`, and C2 or X16 is the name of a rule there. The *homes* are `source/homes.psv` of the design, which gives each rule its place. The *list* is `tokens/generated/roles.md`. *Seen* says that a test fails.

## Agreed

- Increment 0: the internal notes stay out of the Go package. Increment 1a: the rules of colour, the page of a program, the list of the roles, the ADR of the structure.
- The session `manager-sessioni-claude` started the run and answered, on the user's delegation, on 2026-12-25:

| # | Question | Answer |
| --- | --- | --- |
| 1 | One pull request for 0 and 1a, or two? The design ships each alone | One, with the design in it, after pull request 372. The limit of 1,000 lines is of `monados/`. The code and the pages stay small all the same |
| 2 | C14, "a state has no ground of its own", has a home in 1a, and ADR 0080 may change | It stays out until the user has chosen on space and shape |
| 3 | C38, "equal series take a hue only beside their marker and their name", speaks of roles that do not exist yet | It stays out, and ships with its roles (ADR 0131) |
| 4 | K21, the space between the groups of a label (told by the session that wrote the design) | It is left out of increment 1c, whose page then gives 19 values and not 20 |
| 5 | The number of the ADR | 0141 |
| 6 | Does `.claude/` leave the package too? | It stays, as an open point with its weight, and marked as inferred |
| 7 | A line for `/implementa`, below | It goes to the user with the two lines of the design. Until then each increment compares the old words of a rule with the new, this one too |

- Level: normal, because both doors are two-way and the change adds no token, renames none and changes no value of one. One critic.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The notes stay out of the package | `.ai-docs/go.mod` | two-way until the first tag | the trial as a consumer, below. No test holds it |
| 2 | Done. The list: what each role of colour is for, with its HEX in light, in dark and in Brand | `internal/roles/`, `cmd/generate/`, `scripts/generate`, `tokens/generated/roles.md` | two-way | `TestWriteGivesTheWholePage`, `TestRunListsTheRolesInTheirThreeLooks`, `TestTheListOfTheRolesHoldsEachLookOfAScreen`, `TestGeneratedFilesAreInLine` |
| 3 | Done. The page of colour | `docs/colour.md` | two-way until 1.0.0 | the six tests of `docs/docs_test.go` |
| 4 | Done. The page of a program, moved from `README.md` | `docs/program.md` | the same | the same, and `TestThePageOfAProgramTellsWhatTheFileCannot` |
| 5 | Done. "Use it": which view to take, which page to open | `README.md` | the same | `TestReadersOfTheViewsAreToldEachChoice`, `TestTheReadmeLeadsToEachPage` |
| 6 | Done. The structure of the rules | ADR 0141, `.ai-docs/code/docs.md`, `.ai-docs/code/internal/roles.md`, the Map | two-way | read |

**The size:** 1,187 lines added and 95 removed outside `.ai-docs/`, where the design foresaw about 785. Of these, 732 are tests, 81 are the generated list, 236 the code and its script, 93 the two pages, 45 the rest. The tests are what grew: the design counted three for the pages, and here there are six, with the cases that its trial and the critic asked for.

**What differs from the drafts of the design, and why.**

- **The list keeps the words that Brand has of its own.** The draft took the words of the first column alone. So it lost those of `color.surface.page` and of `color.mark.ring` in Brand, and nothing said so.
- **The writer refuses more:** a name or a description that would break the table.
- **Three tests more:** the table of the brand against the roles, the 45 of the contrast against `tokens/contrast.json`, the list against every view of a screen.
- **"A slide in a web page takes those of a window"** stood twice in `README.md`. It read as an order, against the rule that a slide stays a slide (X10). Now it stands once, in "Choose the view", as what the style sheet gives, and it says where to take the right ones.

## The words before and after

For each rule that moved: the words of its earlier place, those of today, and each word that changes who or what it binds. Where a rule was public in part or not at all, the earlier words are those of the inventory. Five rules had changed on the way. The critic found C3 and X16 (findings 7 and 3), and this comparison C7, C8 and C9. All five have their reach back.

| Rule | Before | Today | What it binds |
| --- | --- | --- | --- |
| C2 | "Violet is only ever the node: never a text, a fill, a button or a link" | "the node alone, `color.mark.node`, inside `color.mark.ring`"; never "a text, a fill, a button, a link" | the same |
| C3 | "No brand colour means error, warning, success or information" | "No colour of the brand means error, warning, success or information." | the same. The draft said "a state", which took in a selection, and my first fix said "None of them", the three of the table |
| C4 | "Flux Blue draws structure alone: section rules, grids and axes, the frame of a cover, the lines that stay" | "the lines of structure alone, `color.border.structure`"; never "a text, a link, the edge of a control" | the same. The four kinds of line are in the description of that role; the three things under "Never" are cases of "alone" |
| C5 | "Words are in ink; only the word that names a state takes the colour of the state" | "Words are in ink. Only the word that names a state takes the colour of the state." | the same |
| C7 | "Copper and violet families are for artwork: no text, control or chart takes them" | "Resonance Ember, and every step of copper and of violet": "the artwork"; never "a text, a control, a chart" | the same, and Ember beside its own family, as its card says. The draft said "the artwork of a brand moment", which is less than any artwork |
| C8 | "A page or a program reads roles, never a primitive or a step" | "A page or a program names the role, …, never a value nor a token whose name starts with `primitive.`" | the same: each step is a `primitive.`. The draft said "Name the role", to anyone, an artwork too, which has no role to name |
| C9 | "No product gets a colour, a hue or a face of its own: it varies content and name" | "No product has a colour, a hue or a typeface of its own. It differs by its name and by what it holds." | the same. The draft lost the hue and the typeface |
| C11 | "The state is told by its icon and its word, never by colour alone" | "A state is told by its icon and its word.", under X16 | the same |
| C20 | "Never take a ring away: it shows a reader who uses the keyboard where they are." | "Never take away the ring of focus: it shows a reader who uses the keyboard where they are." | the same: the earlier line was in the item on that ring |
| C29 | "A text has the contrast that ARC Gold asks for its size and weight, by APCA" | "A text has what the level Gold of ARC asks for its size and its weight." | the same |
| C30 | "A focus mark, an icon and each part of a drawing have Lc 45 or more against what is next to them" | "The ring of focus, an icon and each part of a drawing have Lc 45 or more against what is next to them." | the same: the ring is the one mark of focus |
| C31 | "A role stands only on the grounds where its pair was measured" | "Put a role only on the grounds it was measured on." | the same |
| C39 | "Glow and gradients stay in the artwork; logo, text, icons, controls, states and charts are flat" | "A glow and a gradient stay in the artwork. … Logos, text, icons, controls, states and charts are flat." | the same |
| C40 | "An artwork starts from Void Black, keeps the violet for the crests and each halo near its line" | "It starts from Void Black, keeps the violet for its crests, and each halo close to its line." | the same |
| X16 | "Colour, motion and sound never carry a meaning alone" | "Colour, motion and sound never carry a meaning alone." | the same. The draft said it of a state alone |
| X11 | "Find a view by its whole `input`, never by its place in the list." | word for word | the same |
| X13 | "On a screen, where the reader forces the colours of the system, take those, and none of the views: …" | word for word | the same |
| X1, X2, X10, X12 | the three rows of the choices | word for word, in "Choose the view" | the same |
| X4 | "Brand is dark in both themes" | word for word, in "Choose the view"; `docs/program.md` keeps "In Brand a toolkit draws its own controls in their dark form." | the same |
| X10, for a web page | "A slide in a web page takes those of a window, and its PDF those of A4." | "A slide or a cover drawn in a web page is still a slide or a cover. The style sheet cannot know it: it gives the distances and the measures of a window, and to a PDF those of A4. Take their own from `tokens/medium/`." | **changed on purpose:** "takes" bound the reader, and against the rule. Now it is what the sheet gives, and a cover is named too |

The rest of `docs/program.md` is word for word, but for its opening, for two links, to "Choose the view" and to `docs/colour.md`, for the line that nothing checks what a program does, and for where the use of a role is read: "in its description" before, "in the list of the roles" now.

## Rule by rule

Read against the homes, one at a time:

- **18 rules of one role** stand in the descriptions, whole, and none is changed: C1, C12, C13, C16 to C19, C21 to C28, C35 to C37. No page says one again.
- **15 rules** stand in `docs/colour.md`, those of the table above. **C14 and C38 do not,** by answers 2 and 3.
- **X11 and X13** stand in `docs/program.md`; **X1, X2, X4, X10 and X12** in "Choose the view".
- **Said twice today, and left:**
  - C11, in "On paper" of `README.md`, which moves with increment 1b;
  - "Light effects stay in the artwork" (C39), in the design characteristics of `README.md`, which the design keeps;
  - "never violet" (C2), in the description of `color.focus.ring`, and that no product reads a primitive (C8), in the description of `primitive`: each says it of its own token.

**Colours that the revision of space and shape may still change.** Each was public before, in the description of its role. The list copies it, and no page adds to it:

- the pointer over a thing: `color.action.primary.hover`, `color.border.control.hover`, and the hovered rows of `color.surface.raised`;
- a thing pressed: `color.action.primary.pressed`, `color.border.control.pressed`, `color.surface.pressed`, `color.action.destructive.pressed`;
- the lines round a dialog, of `color.border.structure`; the ring of a row or a cell, of `color.focus.ring`; `color.text.disabled`;
- in the examples of `README.md`, not touched: `.filled:hover` and `.button:active`.

X11 and X12 are provisional (ADR 0117), and moved as they were. C32, provisional too, is for increment 1b.

## The trial as a consumer

A module of its own, with a program and a test, that fetches Armorer from a clone.

| | Before | With increment 0 | With 0 and 1a |
| --- | --- | --- | --- |
| The zip | 174.3 MB, 5,736 files | 3.38 MB, 522 files | 3.40 MB, 528 files |
| Files of `.ai-docs/` | 5,214 | 0 | 0 |
| Its program and its test | pass | pass | pass |
| `go tool generate`, from the module | the same style sheet | the same | the same |

- Three tests of Armorer fail when run from inside the package, before and after alike: `TestEachFamilyHasItsLicense`, `TestTheRepositoryHoldsNoOtherFont`, `TestReadmeLinksToWhatIsThere`. They read the rest of the repository.
- 13 folders of reports hold Go programs that import `internal/`. They run once the module file is deleted in a scratch copy; three still build today.
- In the first trial `go mod tidy` asked the public proxy for the latest public commit of the module. Nothing of this branch left the machine. The later trials had no network.

## Faults

`source/faults.py` seeds each value, condition and message that this change added to the two Go files, then the faults of `source/faults.json` in the pages, in `README.md` and in the data. Two copies at once, each run with a ceiling of 4 GB and 120 s. The results: `source/faults.txt`.

**223 faults: 173 seen, 35 that do not build, 15 not seen.** Of the 170 in the code, 127 seen and 8 not. Of the 53 in the texts and the data, 46 seen and 7 not. The 15:

- 7 change nothing that anyone can read: a text returned beside an error (3), the size a list starts with (2), the group before the first (1), and which of two equal lists of roles is walked (1);
- the end of the message "write the roles", whose start the tests read: in `.ai-docs/code/cmd.md`;
- 7 are words alone, which a review reads: "words are in ink" turned round, the ring of focus taken away, the notice taken off a page, a cut in "Never" of the violet, and three beside the choices of `README.md`. In `.ai-docs/code/docs.md` and `.ai-docs/code/tokens/unheld.md`.

By hand, in a copy: each of the eight signs that the writer refuses, taken out alone, and the two checks of the empty description. All ten seen.

- **Before the change, red:** each new or changed test was seen to fail on the code of before.
- **The check that moved:** the section on the views was read whole, sentence by sentence. `docs/program.md` still is. The free sentences of "Choose the view" are not, but for the one on Brand: `.ai-docs/code/tokens/unheld.md` says so.

## Surface

None on a system. For who reads the package: two pages, one generated file, a section of `README.md`. The heading "Colours outside a web page" is gone, and a link to it from outside breaks: the changelog says where it went.

## Rollout

- It reaches its readers with the merge: nothing is published yet, and no tag exists.
- After the merge the owner opens `README.md` on the forge and follows the links of "Use it".
- Pull request 372 goes first: it carries the plan that the design starts from.
- **The branch is squashed.** Two earlier commits of it, `4eef26f0` and `fa82141e`, hold local paths of this computer in three files. The final tree does not.

## Checks

- The fast checks of the whole repository: pass, on the final tree. The second module file disturbs none of them.
- The unit tests of Armorer: pass, on the final tree.
- The generated files are in line, in 0.75 s for the five.

Only CI can show the same checks on a clean machine.

## Verified

- The words of the three brand colours, in the Figma file, read only: they agree with `docs/colour.md`.
- The contrast that the page gives, against `tokens/contrast.json`, and that each pair of it holds in every view: `TestPairsHold`.
- Renovate's reader of Go modules gives nothing for a module file with no dependency: read in its source.

Not verified:

- How the forge shows the pages.
- That an agent finds the right page: the trial of the design is not repeated, by the answer to its question 3.
- That a tool never reads the `AGENTS.md` of a package it uses: inferred.

## Way back

`git revert` of the one commit. It takes back both increments, so the zip is 174 MB again: to keep increment 0, put back `.ai-docs/go.mod` alone. Nothing outside reads the pages or the list yet.

## Independent critique

- Level: normal, by the rule above.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 178,637 tokens, 5.8 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-usage-rules-colour/critique.md`.
- It read the change before the comparison of the words, which found C7, C8 and C9.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, fixed: the rows of the choices are held both ways, and `unheld.md` names what is given up | the row more: seen now, by `TestReadersOfTheViewsAreToldEachChoice` | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a check that is moved keeps what it proved before. The next rung, a test, is here |
| 2 | Accepted, fixed: the page says that each pair holds, and where what misses is written | `TestPairsHold` passes with no exception | `held:` `.ai-docs/principles.md`, principle 15. The author wrote it from the section on paper, and not from the file |
| 3 | Accepted, fixed: the words of the inventory are back | principle 21, last line | `held:` `.claude/skills/implementa/SKILL.md`: "A rule written in two places is whole in both". The class came back, so it asks more: "Proposal" |
| 4 | Accepted, fixed: every code is read, a link has one form, and the table of the brand compares every role it names | the four faults, and one in the words of a link: all seen now | `held:` `.claude/skills/implementa/SKILL.md`: "Replace each with a near one too, narrower and wider". The next rung is a test: the five faults are in `source/faults.json` |
| 5 | Accepted, fixed: `ErrWords` refuses the name and the description that break the table | eight cases, in `TestWriteRefusesTheSignsThatBreakItsTable` | |
| 6 | Accepted, fixed in ADR 0141: 104 of 271, word for word, and the question written out | the column `out` of the inventory, counted: 122, 45 and 104 | |
| 7 | Accepted, fixed: "error, warning, success or information" | the words of C3 | |
| 8 | Accepted, for increment 1b: an open point of `.ai-docs/code/docs.md` | "On paper" of `README.md` | |
| 9 | Accepted, for increment 1b: the same open point | the same | |
| 10 | Accepted: the limit is in "The module file" of `.ai-docs/README.md`; answer 6 | the zip, listed: `AGENTS.md`, `CLAUDE.md`, and 326 KB of `.claude/` | |
| 11 | Accepted: the line is wrapped, and "Way back" says what a revert takes back | answer 1 | |

### Rebuttal

None: no finding was rejected.

## Proposal

For `/implementa`, "Write and prove", after "A rule written in two places is whole in both.":

> A rule that moves to another file: the report puts its old words beside the new ones, and names each word that changes who or what it binds.

The fault it would have caught: finding 3. It would have caught C3, finding 7, and C7, C8 and C9, which the critic did not see. Answer 7: it waits for the yes of the user.

**Seen beside the work:** the row "the docs" of "Commands" in `CLAUDE.md` lists the generated files, and not the list of the roles. Only the Map could change here, so the words wait too: "the neutral and chromatic tokens, the style sheet, the resolved views and the list of the roles".

## Sources

Read on 2026-12-25:

- The design and its `source/`, the plan and its `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0005, 0006, 0007, 0018, 0030, 0061, 0117, 0130 and 0131.
- `.ai-docs/topics/colour.md` and `design.md`, `README.md` and the tokens, at `3277eebc`.
- Go 1.27.5: what a second module file leaves out of the zip, by the trial.
