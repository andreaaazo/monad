<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the usage rules of the type, 2026-12-30

- Skill: /progetta
- Commit: `6ea91517`, main. The patch applies on `df30854c` too, main at the end of the run, where the slide changed: `docs/`, `tokens/`, `internal/` and `cmd/` green there too.
- Designs increment 3 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, by the structure of `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md` (ADR 0141).

## Summary

- **One new page, `docs/type.md`,** holds what joins several styles, for a page, a slide, a sheet, a cover and a program: which style a name takes by its place, when a value is a claim and which one, how a text is set, which inks a style may take. `docs/web.md` keeps what only the web does, each description what one style is for, and `README.md` leads there.
- **35 of the 37 rules, and X17, are then whole outside `.ai-docs/`.** One stays inside, the 12 px (T24), and one waits for the user, the one paragraph of `type.voice` (T6).
- Level: **normal**, by "The level of a run" of `.ai-docs/critique.md`: words that change a meaning, a two-way door. No name, value, class or generated file changes.
- The public part of the change is written and tried: `2026-12-30-usage-rules-type/source/draft.patch`. The docs of `.ai-docs/` wait for `/implementa`.

A *style* is a text style of `tokens/type.tokens.json`. A *claim* is a result in large type, its *proof* the lines that say what it rests on. A *home* is the one place where a rule stands.

## Goals

The problem, in the words of the plan: who makes a page with the package alone cannot read the rules. Of the 37 ready on text, 20 are not whole outside `.ai-docs/`.

| Goal | How it is told | On the draft |
| --- | --- | --- |
| Each of the 37 rules, and X17, has a home outside, or a reason not to | `source/homes.psv`, read rule by rule against `rules.md` of the plan | 35 and X17 whole, T24 inside, T6 open |
| No rule stands twice | `TestARuleStandsInOnePlace`, `TestADescriptionSpeaksOfItsOwnToken` with two exceptions fewer, `TestAPageOnASubjectJoinsTokens` with one page more | green |
| Who makes any of the five things reaches it | `TestTheReadmeLeadsToEachPage`, which now asks for the link in the table and no longer anywhere in `README.md` | green |
| What the page takes from the tokens is what they hold | the six tests of `tokens/type_page_test.go` | green; 29 faults seeded, each red |
| Nothing else changes | the six generated files, byte for byte; `TestTokensAreTheSignedOnes` | the same |

**The request, held up to the facts:**

| Part | Holds? |
| --- | --- |
| The two prerequisites: increment 1, and the styles in the style sheet | yes: `docs/` has five pages, and `armorer.css` the thirteen classes since `6b87d8a6` |
| 37 rules, 20 not whole outside | yes, counted again on `6ea91517`: 11 are nowhere, 9 stand in part. T16, T17 and T19 came out with the page of the web, for the web alone |
| The rules as the plan wrote them on 2026-12-25 | **four no longer hold as written.** T38 says "as wide as the text is high": on a slide the margin is 84 px and a claim 277, so it is the running text. T31 says "no scroll to the side": ADR 0147 lets a table of figures to compare be cut, if the cut is said. T17 says "a narrow window": it is one under 56 rem (ADR 0159). T22 says "never from weight", and `type.strong` is one: the page says where |
| Each rule in the home that `homes.psv` of the structure gives it | but for three (choice 1) |
| T18, "in a view one thing at most takes the largest size" | the page cannot say "view": in `README.md` a view is a theme, a context and a medium. And two results on a sheet have claims of one size (ADR 0066, the user): the page says both |

**Two rules that contradicted each other in public.** `docs/results.md` says that the claim is the difference and neither of the two values; the page to copy of `docs/web.md` has two values as claims. `.ai-docs/topics/design/type.md` settles it: with a drawing the claim is the difference, with none the two values are two claims. No page said so. Now `docs/type.md` does, and `docs/results.md` says when its sentence holds and links there.

The questions and their answers: "To decide".

## Non-goals

- **No new token, name, value or class.** The names stay those of the user.
- **`docs/slide.md`, `docs/slide.html` and `tokens/space.tokens.json`,** which two other works are changing.
- **How a table is drawn.** The page says when one may be cut. Its component writes the rest, and the indent of a command that wraps (`.ai-docs/reports/crits/2026-12-29-type-classes.md`, finding 3).
- **A check of who follows the rules:** the page says that nothing checks them, as the others do.
- **A style for 16 or 12 px:** the user left them out (ADR 0096).

## Choices

The weights, from "Design characteristics" of `README.md` and the principles: the reader finds the rule from what they make (3); one home (3, ADR 0141); a test holds what the data say (2, principle 4); little to keep (1, principle 10).

### 1. One page for every medium

| Option | Found | One home | Held | Little to keep |
| --- | --- | --- | --- | --- |
| Status quo | no: 20 rules nowhere, or for the web alone | no: T13 and T14 stand in two places | in part | yes |
| **`docs/type.md`, for what joins styles (chosen)** | yes: a row of the table, and a link from the web, the program and the result | yes | yes | a page of 100 lines |
| All in `docs/web.md`, "Text" | no: who makes a slide or a program is sent to a page of CSS | yes | yes | yes |
| A generated list of the styles, as `roles.md` is for the colours, with the rules under it | yes | no: a rule that joins styles has no one description to come from | yes | no: a writer, its tests, a file |

- **Why it wins:** four media of five have no page of the web. It loses on one page more to open; accepted, since the page of the web links to it where a class is chosen.
- **The runner-up, all in the page of the web,** is the strongest where most readers are: they would open one page. And there an exception stands beside its rule: the critic found four rules of the first draft that had lost theirs on the way to a page for every medium. It would be right if no one used a slide, a sheet or a program: `docs/slide.md` and `docs/program.md` say otherwise. The price is paid once: each rule of the page was read again against the five media, and names those where it does not hold.
- **Three rules leave the home that the structure gave them** (the manager session agreed). T34, a slide seen at two thirds and a cover at a third, holds for two media, and not for `docs/slide.md` alone. T36, the other inks of a style, joins two styles and seven inks: in `type.label` it named three other tokens. T35, what a face says is in the markup too, holds in a program and in a PDF: the page of the web keeps the elements of HTML.
- **Confirmation:** the tests of "Goals".

### 2. The claim: the rule in the page, the CSS where it was

| Option | Found | One home | Held |
| --- | --- | --- | --- |
| Status quo, all in `docs/web.md` | no: a program had its own two lines | no | yes |
| **The rules in `docs/type.md`, the box, the classes and the widths in `docs/web.md` (chosen)** | yes | yes | yes: the 28 rem of the words is held to the CSS of the page to copy, as before |
| The whole section moved | no: the CSS stands away from the page to copy that it explains | yes | the tests read another file |

- **Why it wins:** what a claim is does not change with the medium; what makes it shrink does. The runner-up, the status quo, keeps for who copies the page one section to read; it now opens with a link. What would prove the choice wrong: a page made with the guide whose claim has one line of proof.
- **The page says no width of a window where a claim changes place,** but "over its proof" and "beside it". So the new grid of a page (ADR 0160, `9389b786`) changes no line of it: tried ("With the other works").

### 3. The style of a name, by its place, and the inks: two tables

| Option | Found | One home | Held |
| --- | --- | --- | --- |
| Status quo: in `type.name`, `type.label`, `type.strong` | in part: who opens `type.heading` does not learn it | no: a description there names up to three others | the inks |
| **Two tables in the page (chosen)** | yes | yes | both tables |
| The names in the page, the inks in the descriptions | yes | no: `type.label` stays an exception of the test | both |
| The first draft: a table that says of each style what it names | yes | no: it said again five descriptions in other words (finding 7) | both |

- **Why it wins:** the same name takes another style at the top of a page, over a text, in a table, once chosen and in a sentence, and no description can say that alone. It loses who reads the data alone, with no page: accepted; each description still says what its style is for, and the changelog says where the rest went.

### 4. A size that no style has is not offered

Decided by the manager session on the user's delegation ("To decide", 1).

| Option | True | Can be followed |
| --- | --- | --- |
| **18 px and 12 pt, with their reason; 16 px only for a control that the system draws (chosen)** | yes | yes |
| All three floors, with "no style has them" | yes | no: 12 px can only be had by breaking "no product has a size of its own" |

- The reasons are read at their source today: ARC, 7.1.3, Gold: "The minimum font size for content text is 18px"; the UK government, "Use a minimum size of 12 points".

### 5. Six tests, in a file of their own

- **Chosen: `tokens/type_page_test.go`,** beside the tests of the page of a program, since both need the styles as resolved. In `docs/` the readers of the styles would be written twice.
- `TestDescriptionsNameEachInkOfTheirStyle` leaves with the words it read, and `TestThePageOfTypeNamesEachOtherInkOfAStyle` holds the same list on the page. The fault it caught, an ink left out, was seeded: red.
- **The limits are held with their direction,** as "80 characters at most", and the names and the claims by which they are and not by how many (findings 8 and 15).
- The third and the two thirds were held by nothing until now (`.ai-docs/code/tokens/unheld.md`): `TestThePageOfTypeSaysHowSmallACanvasIsSeen`.

## Conflicts

- **One home against one page to read.** One home wins, by ADR 0141: each page links where its reader needs the rule.
- **The whole rule against a rule that can be followed,** for the 12 px: the second wins (choice 4).

## Pre-mortem

- **The page says something false after a later work changed a style.** The numbers, the faces, the inks, the names and the claims are held; a claim stands "over its proof", at no width.
- **Nobody opens it:** a page is made from the one of the web alone, with a claim beside one line. So the section on the claim opens with the link, and says no longer how to choose; `docs/results.md`, which a slide reads first, links there too.
- **Two sessions write the same lines.** `docs/slide.md` and the tokens of the space are left alone, and each work was laid over the draft ("With the other works").

## Doors and blast radius

All two-way: words and tests. A wrong rule misleads who reads the page, and stops nothing. The name of the page and its headings may change until 1.0.0 (`.ai-docs/code/docs.md`). A one-way door: none.

## Surface

None: nothing listens, runs or keeps data.

## Data and code

One deployment. The rules are words; what they take from the data is read from the tokens by the tests.

## Tests

All run on the machine of the user, with `task test:unit`. No long test.

| Test | Level | It confirms |
| --- | --- | --- |
| `TestThePageOfTypeGivesEachStyleToItsFace` | unit | 1: the thirteen styles and the one of a cover, each under the face of its token |
| `TestThePageOfTypeGivesANameTheStyleOfItsPlace` | unit | 3: seven places, each with its style and a word of its description |
| `TestThePageOfTypeChoosesAClaimByTheLinesOfItsProof` | unit | 2 |
| `TestThePageOfTypeNamesEachOtherInkOfAStyle` | unit | 3 |
| `TestThePageOfTypeGivesTheLimitsThatTheStylesKeep` | unit | 4: 1280, 390 and 36; 18, 12, 16 and 500; 80, 45 and 75; 1.5; 28 |
| `TestThePageOfTypeSaysHowSmallACanvasIsSeen` | unit | 1, T34 |
| `TestTheReadmeLeadsToEachPage` | unit | 1: the link stands in the table |
| `TestThePageToCopyIsAsWideAsAPhone` | unit, in the pinned browser | X17: the 320 px and the 200% of the words are those it is drawn at |
| `TestARuleStandsInOnePlace`, `TestADescriptionSpeaksOfItsOwnToken`, `TestAPageOnASubjectJoinsTokens` | unit | one home |
| `TestTheWebPageSaysHowMuchRoomAPairWants` | unit | 2: the web page speaks no more of 28 rem |

`source/faults.py` seeds 32 faults, one at a time, on a copy: 29 are red, each in the test meant for it, and with no fault all is green. **Three are green, and no test holds them:** a rule turned round, as "always justify", "and by how large it should look", "one line of proof is a claim". So a review reads the page rule by rule, as for the other pages. The 80, 45 and 75 are held to a literal: no token has them.

### With the other works

- **The slide** (`df30854c`, in main): the draft over it, with no conflict: green. `docs/slide.md` does not say how small a slide is seen, so T34 stands in one place. It says that a window smaller than the canvas cuts the page, and to show the PDF: the two thirds are of a slide shown whole.
- **The grid** (`9389b786`, designed and not built): its two patches merged with the draft: `./docs`, `./tokens`, `./internal/css` and `./cmd/generate` green, and the six generated files in line. `docs/type.md` is as here. Five files have a conflict, and the second to arrive mends it:
  - `docs/program.md`: the line of the grid on `page.margin`, then the one link to the page of the type;
  - `docs/web.md`: the lines of the grid, less what the page of the type says: the 28 rem, the proof of one line, the one size of two claims;
  - `tokens/claim_test.go`: the numbers of the grid, less `stackedProof`; `tokens/program_test.go`: the names of the grid, less `tokens/type.tokens.json`; `tokens/example_test.go`: the margins of the grid, with the words on 320 px and 200%.
- **The three together:** `./docs` green.

## Plan

One increment, reverted alone. The patch is the draft: `git apply --unidiff-zero <path of draft.patch>` from the root of the repository.

| File | What it gets |
| --- | --- |
| `docs/type.md` | new |
| `README.md` | the row "any of them, with text"; in "Foundations" the items of the faces and of the styles lose their rules and link |
| `docs/web.md` | the link at its top; T35, T30, T31 and X17 in "Text"; the section on the claim loses what the page says |
| `docs/program.md` | its two lines on a claim and on the inks become one link |
| `docs/results.md` | the claim is the difference where a drawing measures it; the link for where none does |
| `tokens/type.tokens.json`, `tokens/medium/{cover,narrow,sheet,slide}.tokens.json` | the words of `type.name`, `type.label`, `type.strong` |
| `tokens/type_page_test.go` | new, six tests |
| `tokens/{type,claim,example,program}_test.go`, `docs/{docs,home}_test.go` | what moved |
| `CHANGELOG.md` | the page, in "Added"; the three descriptions, in place of the line on `type.name`, which was never released |
| `.ai-docs/code/docs.md` | six pages; the three rules whose home changed; the points of increment 3 closed; T6 and T24 open; two descriptions left that name two tokens |
| `.ai-docs/code/tokens/{tests,unheld}.md` | the new tests; what moved from `README.md`; a third and two thirds are held now |
| `.ai-docs/topics/design/type.md` | a pointer to the page, where it says the same |
| `CLAUDE.md` and `AGENTS.md`, "Map" | `docs/` holds the type too |

No ADR: ADR 0141 decided the structure, and no choice here is dear to undo.

## Rollout

One commit in main. Nothing is published, so it takes effect for who reads the repository from then. Old and new never coexist. To check: `task test:unit` and `task generate:check`, green. The signal to go back: a rule of the page that a signed decision contradicts; then `git revert`.

## To decide

Asked on 2026-12-30 of the manager session, which answers on the user's delegation. All two-way.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The floors of 16 and 12 px, which no style has: outside? | 18 px and 12 pt; 16 only where the system draws the control; 12 stays inside | as recommended, with the reason of the 18 px and of the 12 pt in a line. So the public page is stricter than T24, which the user signed: the 12 px of a byline is told inside alone |
| 2 | T6, `type.voice` "in one paragraph": the words of `space.group` and `space.part` speak of two paragraphs in Literata | say it, but for a quotation, which ADR 0081 names | yes, if ADR 0081 says so in these words; else leave it open. **It does not:** the quotation stands in its consequences, as the sum of a distance. Left open, for the user: may a quotation have more than one paragraph (`.ai-docs/topics/design/type.md`, "Open points")? If so `type.voice` changes; if not, the words of the two distances, in increment 7 |
| 3 | T34, T35 and T36 in the page, and not where the structure put them | yes | yes; the change goes in `.ai-docs/code/docs.md`, not in the old report |

A proposal for a skill, which only the user can take: "Proposal".

## Independent critique

- Level: normal, because the words change a meaning, by a two-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 16 findings: 16 accepted, 0 rejected, 0 to decide. Cost: 149,397 tokens, 2.7 minutes.
- The brief and the reply, word for word: `2026-12-30-usage-rules-type/critique.md`. Nothing was rejected, so there is no rebuttal.

### Verdicts

Each evidence was run or read again. All sixteen are fixed in the draft, and the tests were run again after the last one.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important: the line on tables says when one folds, and that one with an action is never cut | `docs/web.md`: the page to copy folds under 23 rem; ADR 0147 | `bar:` the proposal |
| 2 | Accepted, important: a highlight and an empty field have their line | `tokens/generated/roles.md`, `color.text.inverse` and `color.text.placeholder` | `bar:` the proposal |
| 3 | Accepted, important: the value over its level is named, at 600 | `docs/slide.md`, "Its measures" | `bar:` the proposal |
| 4 | Accepted, important: "the size of the running text" | 84 px of margin for a claim of 277 on a slide | `bar:` the proposal |
| 5 | Accepted, important: running text, the figures of a column, and a claim in a window | the page to copy: `text-align: end`. On a canvas a claim starts at the margin, so the line says "in a window" | `bar:` the proposal |
| 6 | Accepted, important: `docs/results.md` says when its sentence holds, and links | `docs/results.md`, "Say it" | `held:` `.claude/skills/progetta/SKILL.md`, "each line it makes false is in the plan" |
| 7 | Accepted, important: the table goes by the place of a name, which no description says | five rows beside five descriptions | `held:` `.ai-docs/code/docs.md`: a test does not see a rule said again in new words, so a review reads |
| 8 | Accepted, important: both tests compare which, not how many | the two faults: green before, red now | `held:` `.claude/skills/revisiona/checklist.md`, "A test that counts its cases compares which they are too" |
| 9 | Accepted, important: `type.claim.unclear` is in the table and in the section; the test reads every view | the row without it: red now | `bar:` the proposal |
| 10 | Accepted, minor: "two at least" | the old words of `docs/web.md` | |
| 11 | Accepted, minor: "in a window count them as a wide one draws them". No token of the page is named, since ADR 0160 may change them | `docs/type.md` | |
| 12 | Accepted, minor: "a small name" is with Inter; what a machine reads is a row of the places | `type.code` | |
| 13 | Accepted, minor: "a title, a heading or a label" | ADR 0095 | |
| 14 | Accepted, minor: "the operating system", and no "only" | T23 | |
| 15 | Accepted, minor: the limits are held with their direction | the four faults together: green before; three of them alone: red now, with the 28 rem | |
| 16 | Accepted, minor: "Summary" says that the patch is the public part | `grep '^diff' draft.patch` | |

## Proposal

For `.claude/skills/revisiona/checklist.md`, after "The description of a token is true in every medium that draws with it, or names those where it holds". Findings 1, 2, 3, 4, 5 and 9 are one fault: a short rule for every medium, false in one of them.

> - A rule that a page gives for every medium is read against each: the values of its tokens there,
>   and the examples of the other pages. Where one of them breaks it, the rule names that case.

It waits for the yes of the user in person; the manager session carries it.

## Sources

Read or run on 2026-12-30, unless a date is given:

- The plan, its `rules.md`, the design of the structure with its `homes.psv`; ADRs 0030 to 0032, 0066, 0069, 0081, 0093 to 0102, 0133, 0134, 0141, 0142, 0145, 0147, 0159; the brief of the language of the type of 2026-12-23; the crits `2026-12-29-type-classes` and `2026-12-30-type-claims`; the signed cover, sheet and slide of the third round of the composition, looked at.
- ARC, `https://readtech.org/ARC/`, 7.1.3, Gold: "The minimum font size for content text is 18px, based on an x-height ratio of 0.5 (minimum x-height of 9px)".
- The UK government, `https://www.gov.uk/guidance/publishing-accessible-documents`: "Use a minimum size of 12 points", "Avoid all caps text and italics", "left aligned, not justified", "Avoid underlining, except for links".
- The Figma file, read only: Strategic Foundations, Visual Alignment and Color Specification. Nothing there contradicts this design.
- On the draft: `go test` of every package, in parts, each under two minutes; golangci-lint 2.16.0 on `docs/` and `tokens/`; the six generated files made again. Go 1.27.5 and Chrome Headless Shell 159.0.8154.112, which the project pins.

Not verified: anything with people; `task check` of the whole repository on the draft.
