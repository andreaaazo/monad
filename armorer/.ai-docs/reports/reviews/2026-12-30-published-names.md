<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of every published name, 2026-12-30

- Skill: /revisiona
- Commit: `3ab4a6fa`, in the worktree `.claude/worktrees/names-before-one`; before the verdict the default branch was read at `60c5b815`, which adds two lines to `docs/type.md` and no name.
- Reviews: every name the package publishes: tokens, custom properties, classes, attributes, cascade layers, the members and the values of the JSON files, the values of each choice, the addresses. No code changes here.
- Asked by the session `manager-sessioni-claude`, on the user's delegation, as the last reading before the user signs 1.0.0. From then a rename is a major version (ADRs 0011 and 0012). Today it is a line of the changelog.

## Verdict

- **Not ready to be signed as 1.0.0. The names themselves hold.** One finding is blocking: the way back from a wrong name, which ADR 0011 promises, does not work (1). Five are important: what a version promises (2), the break of a paragraph (3), and three names that lead to a wrong drawing, all of them the user's (4, 5, 6).
- Of 95 names seven are worth a change, and three members of a result. All the rest says its use, and one rule leads from each token to its property, its class and the JSON.
- Level: full, because from 1.0.0 every name is a one-way door. It is the first review of the names together.

## Findings

The words used here: a *token* is a named value of the system; a *custom property* is its name in CSS; an *alias* is a token that only points to another; a *view* is the values of one theme, context and medium, in `tokens/generated/armorer.views.json`. "The user's" marks a name that the user signed: it stands, the reason is given, and the change is theirs.

### For the signature

1. **The way back that 1.0.0 promises does not work yet.** (`internal/dtcg/tokens.go:288`)
   - ADR 0011 keeps an old name for one major version, as an alias marked `$deprecated`. So a wrong name costs one release, and not a break. Today the generator refuses the mark for every kind, and refuses the alias of a style even without it.
   - Tried in a scratch copy. `edge.old`, an alias of `edge.rest` with the mark: `dtcg: Unsupported in space.tokens.json at edge.old: $deprecated`. With no mark it gives `--edge-old: 1px`, and nothing says that it is old. `type.old`, an alias of `type.body`: `the ink "" is a value with no form in the sheet`, and the views stop too.
   - Nor is it written how an old name is marked in the CSS and in the views, whose schema is closed, nor what an old attribute does. A medium has its way: two names over one file (`.ai-docs/topics/design/composition.md:122`).
   - What breaks: the first rename after 1.0.0 cannot ship without breaking each page and program that has the name.
   - Fix: a design of its own, then its code: read `$deprecated`, resolve the alias of a style, say how each file marks an old name, and hold it with a test for each kind: a colour, a length, a style, a member of a view. Not a rule in words alone, since the generator would still stop.
   - Blocking, for 1.0.0 and not for any name: a one-way door with no plan that works. Reproduced. Found by critic A; `.ai-docs/topics/design/type.md` already said it of a style.

2. **Nothing says which names a version promises.** (`CHANGELOG.md:9`, `README.md:26`)
   - ADR 0011 excepts nothing. So 168 `primitive.*` would be frozen beside the 95 names that a product takes, though `docs/colour.md` says never to read one, and the roles use 30 of the 155 steps. So would the two inner layers of the style sheet, which the changelog names, and files made for us or for one product.
   - What breaks: to correct one step of the palette is a major version, or a broken promise.
   - Fix: one short list in `README.md`, with its line in the changelog. No rename.

   | Promised | Left out, by name |
   | --- | --- |
   | the names in `tokens/` but `primitive.*`; the values of `theme`, `context`, `medium` and `motion` | `primitive.*`; the names of the sets of `tokens/armorer.resolver.json`; how its files are cut |
   | the properties and the classes of `tokens/generated/armorer.css`; `data-theme` and `data-context`; the layers `armorer` and `armorer.paper` | the layers `armorer.theme` and `armorer.context`. The second holds all that is no colour, and the classes: its name is false, and with no promise it may stay |
   | the shape of `tokens/generated/armorer.views.json` and of a result, each with its schema | `tokens/contrast.json`, `tokens/constraints.json`, `tokens/rules/`, `results/monados.json` with its schema, `results/generated/`, `tokens/generated/roles.md`: to read, or ours |
   | `fonts/fonts.css` and the names of its families | the names of the font files, as `README.md` already says; `cmd/`, `internal/`, the pages of `docs/` and their headings, the class names of what is given to copy |

   - Important. Verified, by a count with `jq` and by the text of each file. Found by critic A, critic B and the author.

3. **The break of a paragraph is a rule that each page copies, and the format closes on it.** (`tokens/extensions.schema.json:47`, `tokens/armorer.views.schema.json:158`, `docs/web.md:325`)
   - `.ai-docs/topics/design/type.md` asked this review to answer. The signed pages leave no word alone on a last line. The styles say nothing of it: `wrap` takes `balance` and nothing else, and a page gets it from a line to copy. Who takes `.type-body` alone loses it, and nothing says so.
   - The schema of the views is closed: `pretty` added after 1.0.0 is a major version (ADR 0135).
   - Fix: `wrap: pretty` for `type.body`, `type.proof` and `type.voice`, before 1.0.0, by a design of its own. It touches the two schemas, `tokens/type.tokens.json`, the media that write those styles again, `internal/css`, `docs/program.md` and the line of `docs/web.md`, which then goes.
   - Its proof: the browser tests of a claim and its proof, on every width. The break can move a line of a proof, and so the number of its claim.
   - Important. Verified on the schemas; that it moves no line of the signed page is inferred, since that page already has the rule. Found by the crit of the classes (`.ai-docs/reports/crits/2026-12-29-type-classes.md`, finding 4); answered by the author.

### Names that lead to a wrong drawing

4. **`type.name`, `.type-name`: almost no name takes it.** (`tokens/type.tokens.json`, `docs/type.md:41`)
   - It draws 138 px and is only for the name that opens a page of Brand or a CV. Everywhere else a "name" is a small text: `page.names` is a column in `type.label`, `name` is a thing of a result, `.name` on the slide is `type.data`. `docs/type.md` needs a table to send seven other cases elsewhere.
   - ADR 0133 calls it the weakest, leaves it to the user, and offers `opening`. That word is taken too: `docs/slide.md:24` calls a slide of artwork "an opening", and `type.voice` is for "an opening".
   - Three words were weighed, and none is free of another reading. None stands in the package as a name:

     | Word | For it | Against it |
     | --- | --- | --- |
     | `opening`, of ADR 0133 and critic B | it repeats the description, "the name that opens a page" | an opening is a signed piece, a slide with artwork and a title (`docs/slide.md:24`), and that title takes another style |
     | `masthead`, of critic A | the word of newspapers for the name at the top | in PatternFly it is the bar at the top of an application, and Armorer has that bar too (`docs/space.md:101`) |
     | `nameplate`, of the author | the name of a newspaper on its front page, and the plate with the name of a person: the two uses of the style | on the card of a person. It came after the critics, and neither read it |

   - Recommended: `type.nameplate`, `.type-nameplate`. Each wrong use draws 138 px, so it is seen at once.
   - Important. Verified. Found by both critics and the author. The user's.

5. **`data.row.height` is not the height of a row.** (`tokens/data.tokens.json`, `docs/web.md`, "The measures of a result")
   - It is 42 px, the height of the drawing inside a row, "from zero to the highest run". A row that is read is 36 px high and one that is pressed 44, so `tr { height: var(--data-row-height) }` looks almost right, and misses the target of a touch by 2 px with no error. `docs/web.md` says "a row of a table".
   - Recommended: `data.plot-small.height`. It is to `data.plot` as `data.run-small` is to `data.run`, which stands in the same row.
   - Important. Verified; the wrong use is inferred. Found by critic A and the author. The user's (ADR 0105). Whatever they choose, the words of `docs/web.md` change.

6. **`color.action.destructive.pressed` is also the fill at rest.** (`tokens/generated/roles.md:15`)
   - ADR 0013 keeps a state in a name only for "a role that exists in one state only". Since then the role is, inside a confirmation, "the same at rest, under the pointer and pressed". Who follows the pattern of `primary` writes `--color-action-destructive`: it does not exist, and the button has no fill.
   - Recommended: `color.action.destructive`. Its risk: it invites that fill at rest everywhere, where the rule wants ink and an error edge. So its description starts with "Only inside a confirmation, or while pressed".
   - Important. Verified. Found by both critics and the author. The user's (ADR 0013).

### Names that say less than they could

7. **`space.within-small` says a size in a family that says a use.** (`tokens/space.tokens.json`)
   - It is for the parts of one control. Beside `space.within` it reads as the tight one, and `docs/space.md` forbids to tighten.
   - Recommended: `space.within-control`, with one sentence more in its description: "From the edge of a control to its words, take `space.within`." Not `space.control`, the first of critic B, who withdrew it: in this family the word is what stands on the other side, `next`, `group`, `part`, so it reads as the gap between two controls, and two buttons would stand 7 px apart.
   - Minor. Verified. Found by critic B and the author. Not signed by the user (ADR 0150). A crit questioned it before, and it was kept with no other name beside it.

8. **`edge.gap` does not say that it is for the focus alone,** and the group `edge` says "The thickness of a line" of a style and of a gap too. (`tokens/space.tokens.json`)
   - `border: var(--edge-disabled) solid` is no valid value, and the edge is gone with no error.
   - Recommended: `edge.focus-gap`, and for the group: "How a line at an edge is drawn: its thickness, which says what happens, its dashes, and the gap before the ring of the focus." Not `focus.gap`, of critic B: tried, a new family stops the generators of the views and of the roles until each names it.
   - Minor. Reproduced for the generators, inferred for the lost edge. Found by both critics and the author. The name came with ADR 0092, the user's, which ADR 0142 supersedes: the manager session decided there what it is for.

9. **`layout.thing` says nothing, and a "thing" is already what a result compares.** (`tokens/medium/slide.tokens.json`)
   - It is "the column of the claim" on every page of `docs/`. Recommended: `layout.claim`.
   - Minor: nobody can guess it, so nobody takes it for something else. Verified. Found by both critics and the author. The user's (ADR 0065).

10. **One measure of a line has two words:** `data.run.thickness`, `motion.line.width`. (`tokens/motion/constant.tokens.json`)
    - A "width" is elsewhere that of a column, so for a line it reads as its length. Recommended: `motion.line.thickness`.
    - Minor. Verified. Found by critic B and the author. The user's (ADR 0059).

11. **Two members of a result repeat their parent, and one pair leaves the pattern of the others.** (`results/result.schema.json`, definitions `words` and `mark`)
    - `words.words` is the two words of the direction. A mark is `marks[].mark`, and its pair is `full` and `mark`, where a condition and `when` have `long` and `short`.
    - Recommended: `words.direction`, `marks[].long`, `marks[].short`. The schema is closed, and each result is written by hand: after 1.0.0 the change makes every result kept anywhere invalid.
    - Not taken, of critic A: `positions` for `marks`, since a value stands there and is no position; `split` for `outcomes`, since who has a yes and a no is sent to `answers` by the first line of its description.
    - Minor. Verified. Found by both critics and the author. The contract waits for the user (ADR 0118).

### Words to correct, with no name signed

12. **`--white-before-9` is tied to "97%".** (`docs/slide.html:28`, `docs/cover.html:28`)
    - `docs/slide.md:117` tells the reader to set it for their own first figure: with "208" the name is false. `docs/sheet.html` has `--white-before` for the same thing. Fix: that name in all three. `docs/slide_test.go:143` and `docs/canvas_test.go:441` hold the old one.
    - Minor. Verified. Found by both critics and the author. It is the only name of the package tied to a value of today.

13. **Two class names to copy meet something else.** (`docs/web.md:164`, `docs/web.md:342`)
    - `.highlight` is the default class of a block of code of Pygments. In forced colours a page with both gives the whole block the ground of a selection. Fix: `.highlighted`, and a line that says that it, `.bar` and `.node` are the reader's own.
    - `.value` is the box of a claim there, and the number over a level in the slide and the sheet. Fix: `.claim`, as those call that box.
    - Minor. Verified on the sources; the effect is inferred. Found by critic B, and by critic A and the author.

14. **Five words of the docs and of the descriptions.** Minor. Verified.
    - `$root`: `docs/colour.md` sends to `tokens/contrast.json`, where `color.action.primary`, `color.border.control` and `color.data.series` end in `.$root`. No page says why. Fix: a sentence there and in `docs/program.md`. It is the only name that is not the same everywhere. Critic B and the author.
    - "seam": it stands in the name of `window.seam` and in the descriptions of four other tokens, and nothing says what it is. Fix: `docs/space.md` defines it, "the seam, the half line between a claim and its proof". Critic A.
    - `type.claim.4` says "four lines", and `docs/type.md` "four or more". Fix: "four lines or more". Critic A.
    - The groups `mark` and `target` have no description. Fix: for `mark`, "A sign drawn beside words: the node of a claim, its ring, its tie, and the box of a choice". So `mark.choice` is one of its family, and `README.md` no longer calls it an exception. The author, from A12.
    - `docs/web.md`, "Fonts", says never to write an `@font-face` beside `fonts/fonts.css`. Fix: "nor let a build write one, as `next/font` and fontaine do: code can lose its columns". Critic B, B5.

15. **A name with a hyphen cannot enter the views.** (`tokens/armorer.views.schema.json:232`)
    - The schema takes `color` and `type` with letters, figures and dots alone, while the space and the data have `read-row` and `run-small`. When the measures enter, before 1.0.0 (`.ai-docs/topics/design.md`, "Open points"), the pattern of every family takes the same hyphen. After 1.0.0 it would be a major version.
    - Minor. Verified. Found by the author. It goes with that increment.

### The questions of the user

| Question | Answer |
| --- | --- |
| Does each name say what it is for? | 95 names: yes for all but nine. Three lead to a wrong drawing: findings 4, 5, 6. Six say too little: 7, 8, 9, 10, `window.seam` (14), and `space.read-row`, which is hard to read and stays, because "read" keeps it off a row that is pressed |
| Two names for one thing, or one name for two? | Two for one: `width` and `thickness` (10), `--white-before` (12). One for two: "name" (4), "thing" (9), "row" (5), `words.words` and `marks[].mark` (11), `.value` (13). `type.body` and `type.proof` are equal everywhere and are two uses: right |
| Does each family follow the same rules? | Dots part a family, a part and a state; the CSS turns them into hyphens. Three exceptions: a size is written with a hyphen in the space and the data (right, 15); a number is an order in `series.1` and `line.start.1`, and a count in `claim.3`; "at rest" is written in `edge.rest` and in `motion.line.rest`, and understood in the colours. They stay |
| Is a name the same in the tokens, the CSS, the JSON and `docs/`? | Yes: 63 properties, 13 classes and the names of 30 views come from a token each, and every token that `docs/` names exists. One exception, `$root` (14). Not in the CSS, and `docs/` says so: `layout.*`, `mark.tie`, `motion.*`, `window.*` |
| Which name is tied to the value of today? | `--white-before-9` alone (12). No token names a size in figures, a colour or a face: `tokens/tokens_test.go:318` refuses `space.14`, `target.44`, `color.text.violet`, `type.claim.barlow` |
| Which is published and should not be? | Finding 2 |

### The names that wait for the signature of the user

One table. "Keep" is the advice of the author after both critics.

| Name | What it says | Advice | Why |
| --- | --- | --- | --- |
| `.type-title`, `-heading`, `-body`, `-strong`, `-label`, `-data`, `-code` (ADR 0133) | the text that every system has | keep | known words, one with their token |
| `.type-voice`, `.type-proof` (0133) | the author in person; what a claim rests on | keep | they say who speaks and what for, never the face |
| `.type-claim-2`, `-3`, `-4` (0133) | a claim, by the lines of its proof | keep the three | one `.type-claim` can join later; three cannot leave. It would also give two sizes to two claims compared |
| `.type-name` (0133) | the name that opens a page | **change: `.type-nameplate`** | "name" is a small text everywhere else (finding 4) |
| `fonts/fonts.css`, `Inter fallback` and its three (0133) | the address of the faces; the substitute of each | keep | a build that writes the same four beside it is refused in words (finding 14) |
| `ink`, `figures`, `ligatures`, `trim`, `wrap`; one flat object; `Inter Variable` (0123, 0135) | what the format lacks; the name inside the font file | keep, and `wrap` takes `pretty` too | the same in tokens and views (finding 3) |
| `input`, `tokens`, `narrow` (0117, 0122); `motion.*`, `full`, `reduced` (0125) | the choice and its values | keep | the words of the format; a window under 75 rem; what happens, never how long |
| `edge.attention`, `edge.pressed`, `edge.current`, `edge.disabled` (0142, 0146) | where to look; held down; the current one; no answer | keep | each says a state, and holds with any thickness |
| `edge.gap` (0092, narrowed by 0142) | the gap before the ring of the focus | **change: `edge.focus-gap`** | it does not say "focus" (finding 8) |
| `mark.choice` (0142) | the box of a choice | keep | with a description of its group (finding 14) |
| `color.border.layer.front` (0143) | the edge of what is in front | keep | follows the grammar |
| `space.read-row` (0144) | the air of a row that is only read | keep | without "read" it would go on a row to press, 36 px for 44 |
| `space.within-small` (0150) | between the parts of one control | **change: `space.within-control`** | it says the use, not the size (finding 7) |
| `alpha` (0151) | how much a colour covers | keep | the word of the format |
| `page.claims`, `page.names` (0160) | the most of the column of claims; the column of names, and the least of the claims | keep | a pair in `docs/web.md`, and each description says it |
| `words.words`, `marks[].full`, `marks[].mark` (0118) | the two words of a direction; the two forms of a mark | **change: `words.direction`, `marks[].long`, `marks[].short`** | finding 11; the rest of the contract stays |
| ADRs 0145, 0147, 0148, 0149; the hues of equal series (0131) | rules, and values | no name to sign | the two names of 0145 are in the row above; its `window.least` was never built (ADR 0160) |

The names that the user signed, and that someone questioned here. They stay as they are until the user says otherwise.

| Name today | Proposed | Why | Advice |
| --- | --- | --- | --- |
| `data.row.height` | `data.plot-small.height` | it is the drawing in a row, 42 px, and not the row, 36 or 44 (finding 5) | change |
| `color.action.destructive.pressed` | `color.action.destructive` | inside a confirmation it is the fill at rest too (finding 6) | change |
| `layout.thing` | `layout.claim` | "thing" is what a result compares; every page says "the column of the claim" (finding 9) | change |
| `motion.line.width` | `motion.line.thickness` | the other lines have a thickness, and a width is that of a column (finding 10) | change |
| `color.data.series` | `color.data.run`, of critic A | a series is the group of the runs, and the line of a trend takes it too | keep |
| `window.seam` | `window.columns`, of critic A | four descriptions say "seam": a definition explains them all, a new name explains none | keep |

### To decide

Answered on 2026-12-30 by the session `manager-sessioni-claude`, on the user's delegation. Each answer is the option that was recommended.

| # | Question | Answer |
| --- | --- | --- |
| 1 | The way back (finding 1): a work of its own before 1.0.0, or sign without it? | a work of its own, by `/progetta`, one with the next |
| 2 | What a version promises (finding 2): a short list in `README.md`, or none? | the list. **It still waits for the user,** since it touches their ADR 0011 |
| 3 | `wrap: pretty` (finding 3): before 1.0.0, or a rule that each page copies? | before, by `/progetta`, after the work of 1 and 2, since it changes what is seen |
| 4 | The names of findings 7, 8 and 11 | all changed. The user confirms them in the table above |
| 5 | The corrections of findings 12, 13 and 14, and the names of the four substitutes | all made. `Inter fallback` and its three stay. Critic B did not agree: a new name also protects who does not read the sentence, and is free only until 1.0.0. The sentence is needed all the same, because `Inter` would still meet the one of a build |

For the user, and not answered here:

| # | Question | Advice |
| --- | --- | --- |
| 6 | The four signed names of the second table | change the four, and keep the two that a critic questioned |
| 7 | `.type-name`, and one class or three for a claim (ADR 0133) | `.type-nameplate`; keep the three |
| 8 | A line for the bar of `/revisiona`, in `checklist.md`, "Design system", after "A token has a name by the grammar of the system". **It waits for the yes of the user** | "- A published name is read by who has the package alone: it says its use, never its size or its value; it means one thing in the whole package; and it is true in every state and medium that its description lists." It would have caught findings 4, 5, 6, 7 and 9, which no line covers. No case beside it: `.ai-docs/evals/` has none yet |

## Doors

| Change | Door | Its plan |
| --- | --- | --- |
| 1.0.0 itself: every name of the left column of finding 2 | one-way | lacks its way back (finding 1), its limits (2) and the yes of the user on the table above |
| The two closed schemas, of the views and of a result | one-way from 1.0.0 | what must enter first: `pretty` (3), the marks of an old name (1), the hyphen (15), and what was already waiting: the measures, the motion, the version of the file |
| Each rename of findings 4 to 12 | two-way until 1.0.0 | a revert. Seven were tried together in a scratch copy: the style sheet, the views and the list of the roles are generated, and the sheet differs by the names alone |

## Since the last review

- `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`: finding 6, the names of the classes, weighed one by one: its two questions are still the user's, and are in the table above. Finding 7, the way back: not fixed, now finding 1. Finding 8, three more doors: in finding 2.
- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`, finding 19, names that stretch the grammar: ADR 0013 answered it with "one state only", and finding 6 says why that no longer holds.
- `.ai-docs/reports/crits/2026-12-29-type-classes.md`, finding 4: answered by finding 3.
- `.ai-docs/reports/reviews/2026-12-24-resolved-views.md` and its list: what must enter the closed schema first is still open, in `.ai-docs/topics/design.md`.

## Checks

- Not applicable to the code: none changed, so no unit test ran on it.
- The documents of this change, on the final tree: the fast checks of the whole repository pass, with the parity of `CLAUDE.md` and `AGENTS.md` and the whitespace; the numbers of the ADRs are unique.
- In scratch copies: the alias of an edge and of a style, with the mark and without, on the style sheet and on the views; the seven renames together, on the style sheet, the views and the list of the roles; the substitutes of the fonts beside those of the tools, in the pinned browser. The tests of the project were not run with the renames: they hold the old names, and the change that makes them says so.

## Independent critique

- Level: full, because every name is a one-way door from 1.0.0, and because the request says so.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist, B with the second and the eyes of a reader who has only the package.
- Count A: 17 findings: 13 accepted, 3 rejected, 1 to decide; 0 withdrawn after the rebuttal, since no rejected one was important. Cost: 249,083 tokens, 4.1 minutes.
- Count B: 14 findings, 15 rows: 13 accepted, 1 rejected, 1 to decide; 0 withdrawn after the rebuttal, and one lowered to minor. Cost: 248,638 tokens, 7.2 minutes, the rebuttal included.
- The findings of the author were written as a list of names with their fault before either reply was read; the draft was written after reply A had arrived.

### Brief

To critic A:

You are critic A of a review at the full level. Work in the worktree `<repo>/armorer` (paths below start there). Change nothing in it.

**The work.** Every name that Armorer publishes, as it stands on `main` at commit 3ab4a6fa: the names of the tokens, of the classes, of the custom properties, of the attributes and of the cascade layers, of the members and values of the JSON files, of the values of each choice (`theme`, `context`, `medium`, `motion`), of the files and folders a consumer writes in an address, and of whatever else the package exports. No code changes: this is the last reading before the owner signs 1.0.0. From 1.0.0 a rename or a removal is a major version, with an alias kept for one major version (ADRs 0011, 0012); today it costs a line of the changelog.

**The request of the user, in their words, translated:** "Does each name say what it is for, to who has not read our notes? Do two names say the same thing, or the same name two things? Does one family (colour, text, space, edge, motion, data) follow the same rules as the others? Is a name the same in the tokens, in the CSS, in the JSON and in the pages of `docs/`? Which name is tied to the value of today and would become false if the value changed? Which one is published and should not be? The names that the user has already signed ('Decided by: user') stand: if one is wrong say so, with the reason, and it stays the user's. Where the signature is missing (the thirteen styles of text as classes, the ADRs 0133, 0135, 0142 to 0151, 0160 and the table of the signatures, 'Engagement', in `.ai-docs/topics/design.md`) the review prepares one short table: name, what it says, keep or change, and why in one line. Start from what the package really publishes."

**Where the names are.** Read these first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`. Then `README.md`; `CHANGELOG.md`; `tokens/*.json`, `tokens/context/`, `tokens/medium/`, `tokens/motion/`, `tokens/theme/`, `tokens/rules/`; `tokens/generated/armorer.css`, `tokens/generated/roles.md`, and of `tokens/generated/armorer.views.json` (373 kB) only what `jq` picks; `tokens/armorer.views.schema.json`, `tokens/extensions.schema.json`; `results/result.schema.json`, `results/monados.schema.json`; `fonts/fonts.css`, `fonts/fonts.json`, `fonts/fonts.schema.json`; `cmd/generate/main.go`; `docs/*.md` and `docs/*.html`. The grammar of names and what is signed: `.ai-docs/topics/design.md`, "System" and "Engagement"; the ADRs in `.ai-docs/decisions/`, above all 0009, 0011, 0013, 0059, 0060, 0065, 0076, 0078, 0083, 0088, 0093, 0096, 0097, 0105, 0110, 0116, 0117, 0118, 0120, 0123, 0130, 0133, 0135, 0142 to 0151, 0156, 0159, 0160.

**The bar.** `.ai-docs/principles.md`; the "Design characteristics" of `README.md`; of the checklist, the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update" and "Design system", with the "Scale of gravity". Another critic has the other half. ADRs that say "Decided by: user" stand: name a better practice, never count it as a defect of the work.

**The question.** Find what is wrong. Each finding with evidence anyone can rerun. For each name you would change, give the name you would put in its place, and check that the new one collides with nothing, in the tokens, the CSS and the docs. Say too what breaks for a consumer built on the name after 1.0.0.

**Limits.** Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives*` nor its seven cases, nor other prototypes. Never the network but to read a pinned source as `.ai-docs/sources.md` says; no `WebFetch`. No long test, no `task check`, no `task test:unit`. Any trial that may not end starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, one at a time, in a scratch copy outside the repo. In your text write `<repo>` and `<scratch>`, never a path of this machine.

Return the shape your definition gives, in English, findings numbered A1, A2, …, the most serious first.

To critic B:

You are critic B of a review at the full level. Work in the worktree `<repo>/armorer` (paths below start there). Change nothing in it.

**The work.** Every name that Armorer publishes, as it stands on `main` at commit 3ab4a6fa: the names of the tokens, of the classes and of the custom properties, of the attributes and of the cascade layers, of the members and values of the JSON files, of the values of each choice (`theme`, `context`, `medium`, `motion`), of the files and folders a consumer writes in an address, and of whatever else the package exports. No code changes: this is the last reading before the owner signs 1.0.0. From 1.0.0 a rename or a removal is a major version, with an alias kept for one major version (ADRs 0011, 0012); today it costs a line of the changelog.

**The request of the user, in their words, translated:** "Does each name say what it is for, to who has not read our notes? Do two names say the same thing, or the same name two things? Does one family (colour, text, space, edge, motion, data) follow the same rules as the others? Is a name the same in the tokens, in the CSS, in the JSON and in the pages of `docs/`? Which name is tied to the value of today and would become false if the value changed? Which one is published and should not be? The names that the user has already signed ('Decided by: user') stand: if one is wrong say so, with the reason, and it stays the user's. Where the signature is missing (the thirteen styles of text as classes, the ADRs 0133, 0135, 0142 to 0151, 0160 and the table of the signatures, 'Engagement', in `.ai-docs/topics/design.md`) the review prepares one short table: name, what it says, keep or change, and why in one line. Start from what the package really publishes."

**Where the names are.** Read these first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`. Then act as the reader the names are for: someone who builds a web page, a program that reads no CSS, or a slide, and has only the package. For that, read `README.md`, `docs/*.md`, `docs/*.html`, `tokens/generated/armorer.css`, `tokens/generated/roles.md`, `tokens/armorer.views.schema.json`, `tokens/extensions.schema.json`, `results/result.schema.json`, `fonts/fonts.css`, `fonts/fonts.json`, and the token files in `tokens/`, with `CHANGELOG.md`; of `tokens/generated/armorer.views.json` (373 kB) only what `jq` picks. Only then what the project says of them: `.ai-docs/topics/design.md`, "System" and "Engagement", and the ADRs of `.ai-docs/decisions/`, above all 0009, 0011, 0013, 0059, 0060, 0065, 0083, 0093, 0097, 0105, 0110, 0116, 0117, 0118, 0123, 0133, 0135, 0142 to 0151, 0160. Then the tests that hold a name (`tokens/*_test.go`, `docs/*_test.go`, `results/*_test.go`, `internal/*/`): which one fails if a name changes in one place and not in another, and which name no test holds.

**The bar.** `.ai-docs/principles.md`; the "Design characteristics" of `README.md`; of the checklist, the sections "Services", "Security", "Dependencies and cost", "Tests" and "What is seen", with the "Scale of gravity". Another critic has the other half. ADRs that say "Decided by: user" stand: name a better practice, never count it as a defect of the work.

**The question.** Find what is wrong. Each finding with evidence anyone can rerun. For each name you would change, give the name you would put in its place, and check that the new one collides with nothing, in the tokens, the CSS and the docs. Look too for a name that could meet one of the page or of the program that takes it (a class, a custom property, a layer, an attribute, a font family), with the source that shows it.

**Limits.** Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives*` nor its seven cases, nor other prototypes. Never the network but to read a pinned source as `.ai-docs/sources.md` says; no `WebFetch`. No long test, no `task check`, no `task test:unit`; a single Go test, if you need one, in a scratch copy outside the repo with `-timeout 60s`. Any trial that may not end starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, one at a time. In your text write `<repo>` and `<scratch>`, never a path of this machine.

Return the shape your definition gives, in English, findings numbered B1, B2, …, the most serious first.

### Reply A

- **Given:** the published names at 3ab4a6fa, the bar, the user's request and the list of ADRs. No verdict of the author was in the brief. **Not given or not read:** the other critic's half; the space-and-shape alternatives (forbidden); Figma. I read the decision part of the ADRs cited below, not all of them whole. I read `internal/` only for the CSS and views writers and the token reader. `design/type.md`, `design/composition.md` and `design/data.md` were read by search only, and `tokens/contrast.json` in part.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Scratch:** two folders are left on the machine, `<scratch>` (`<scratch>` below). My removal command was denied and I did not retry it. The worktree is unchanged (`git status --short` is empty).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The way back that 1.0.0 promises does not work.** ADR 0011 keeps a renamed name as an alias marked `$deprecated` for one major version. The reader refuses `$deprecated`, and an alias of a text style stops both generators. An alias with no mark works for an edge, but nothing tells the consumer it is old. The views have no member for "deprecated", and their schema is closed. Attributes and layers have no written way back. A medium has one (`design/composition.md:122`). After signing, the first rename breaks every consumer or cannot ship. **Do before signing:** read `$deprecated`, resolve a style alias to the class and to the views, say how each output marks an old name, and test one alias of each kind. `design/type.md`, "Open points", already says this "holds 1.0.0 back". The list "Before 1.0.0" of `design.md` does not. | blocking for the signature, not for any name | In `<scratch>`: `edge.old` with `$deprecated` gives `dtcg: Unsupported in space.tokens.json at edge.old: $deprecated`. The same alias without it gives `--edge-old: 1px`. `type.old` = `{type.body}` gives `in type.old: the ink "" is a value with no form in the sheet`, and the views stop too. `internal/dtcg/tokens_test.go:307` | reproduced | an alias of a style and one of a colour, both marked, that generate the CSS and the JSON |
| A2 | **`layout.thing` says nothing, and "thing" already means something else.** In the contract a `thing` is a system that was measured (`things`: NixOS, monados). `layout.thing` is the column that holds the claim and the drawing of both. The docs never call it "the thing"; they say "the column of the claim". **Put `layout.claim`**, beside `page.claims`. After 1.0.0 a slide or cover program that reads the width by name fails. Decided by: user (ADR 0065), so it stays theirs. | important | `docs/slide.md`, "Its measures"; `docs/cover.md`; `docs/sheet.md`; `results/result.schema.json`, `definitions.things` | verified | a doc of the package that explains "thing" as a column |
| A3 | **`data.row.height` is not the height of a row.** It is the height of the drawing inside a row, "from zero to the highest run": 42 px. A read-only row is 36 px and a pressed one 44. `docs/web.md` glosses `--data-row-height` as "a row of a table". A consumer who sets `tr { height: var(--data-row-height) }` gets a wrong density with no error. **Put `data.plot-small.height`**: it pairs with `data.plot`, as `run-small` pairs with `run`. Decided by: user (ADR 0105). | important | `tokens/data.tokens.json`, `data.row.height`; `docs/web.md`, "The measures of a result"; `docs/space.md`, "Rows and tables" | verified; the misuse is inferred | a reader with only the CSS who takes it for the drawing |
| A4 | **`type.name` / `.type-name` is a trap.** Everywhere else a "name" is a small text: `page.names` is a column of labels, `name` in the contract is a system, `.name` on the slide is a label at 36 px. `docs/type.md` has a section "Which style a name takes", and eight of its nine cases are not this style. `.type-name` on a person in a table draws 138 px. ADR 0133 calls it the weakest and offers `opening`. **`opening` collides too:** `type.voice` is for "an opening", and `docs/slide.md` uses "an opening" for a slide. **Put `type.masthead` / `.type-masthead`.** | important | `tokens/type.tokens.json`, `name` and `voice`; `docs/type.md:41`; `docs/slide.md:24`; ADR 0133, "Decision" | verified | a trial where readers of the class list choose it only for the top of a page |
| A5 | **A run has two names.** Its size is `data.run.*`, its colour `color.data.series`. The step has one: `data.step`, `color.data.step`. In the contract a `series` is a line of a trend, and a result of `things` has no series, yet its runs take `color.data.series`. The role also sits beside its own ordinals and does not relate to them the same way: it equals `series.1` in light and `series.4` in dark. ADR 0105, driver 1, asks "one name for one thing". **Put `color.data.run`** and keep `color.data.series.1` to `.4`. A trend with one series takes it too: its values are runs in the contract. After 1.0.0 every chart breaks. Decided by: user (ADRs 0009, 0013). | important | `docs/results.md:90`; `tokens/generated/armorer.css:22-26`; `result.schema.json`, `definitions.series` and `runs` | verified | a drawing where the single series and a run must differ |
| A6 | **Nothing in the package says what 1.0.0 covers.** The changelog lists kinds of change; `README.md` says there is no published package. A consumer can address every file. These read as inside and should be outside: the 168 `primitive.*` tokens (against 95 others), `tokens/rules/`, `constraints.json`, `results/monados.json` and its schema (they name a product), `results/generated/texts.md`, `cmd/generate`, and the inner layers (A7). These must be inside: `tokens/generated/armorer.css`, `armorer.views.json`, `fonts/fonts.css`, `tokens/medium/`, `contrast.json`, the schemas. Without the list, a change to one step of the palette is a major version, or a broken promise. **Put one short list in `README.md`.** | important | names counted with `jq` over `tokens/**/*.tokens.json`; `CHANGELOG.md:9-13`; `docs/colour.md`, "Take a role"; `docs/slide.md`: "With a wrong address the drawing is gone … and nothing says so" | verified | a line of the package that says which paths and names the version covers |
| A7 | **The layer `armorer.context` is false.** It holds the distances, the edges, the thirteen classes, the narrow window and the paper; the values of a context are a small part. The changelog publishes it by name; `docs/web.md` asks only for `armorer` and `armorer.paper`. **Publish `armorer` and `armorer.paper` alone,** and say the other two may change. If it stays public, call it `armorer.base`. A consumer who orders a rule against `armorer.context` breaks when the file is split. | minor | `tokens/generated/armorer.css:67-547`; `CHANGELOG.md:104` | verified | a doc that needs a consumer to name the inner layer |
| A8 | **The number of a claim is true in two media of five.** It is the lines of the proof. In `narrow`, `sheet` and `cover` the three sizes are equal. A cover and a sheet take `type.claim.2` "whatever the lines", and a narrow part takes `.type-claim-2` whatever its proof. `type.claim.4` means "four or more" in `docs/type.md` and "four" in its description. In other names a number is an order (`series.1`, `line.start.1`); here it is a count. **Keep the names:** `.type-claim` can be added later as a minor version, while three classes cannot be taken away. Correct the description of `.4`. The user decides (ADRs 0097, 0133). | minor | `jq` on the views, sizes of 2, 3, 4: narrow 3.625 ×3 rem, sheet 52 ×3, cover 158 ×3, slide 117/197/277, wide 3.625/6.125/8.625 rem; `docs/cover.md`, "Its measures" | verified | a sheet or a cover that draws two of them differently |
| A9 | **`space.read-row` breaks its own group.** `space` is "a distance between two things"; this is the padding of one row. It reads as a verb, or as the row itself. The other compound, `within-small`, puts the known word first. **Put `space.within-row`.** Not signed by the user (ADR 0144). | minor | `tokens/space.tokens.json`, `space.$description` and `read-row` | verified | none needed: a judgement on words |
| A10 | **`edge.gap` hides that it is for the focus alone.** ADR 0142 narrowed its meaning to the ground before the ring of the focus; the name stayed general, in a group described as "the thickness of a line". `edge.disabled` is not a thickness either: it is `dashed`. So the group description is false for two of six. **Put `edge.focus-gap`,** keep `edge.disabled`, and correct the description. `edge.gap` comes from ADR 0092, decided by the user. | minor | `tokens/space.tokens.json`, `edge`; `CHANGELOG.md:185` | verified | a second use of `edge.gap` |
| A11 | **`window.seam` uses a word the package never explains.** "Seam" stands in four descriptions, and in `docs/` only inside this name. **Put `window.columns`:** from this width there are two. The CSS and the views do not hold it, so today the cost is the token, one constant and the docs. Decided by: user (ADR 0087). | minor | `git grep -nE "\bseam\b" -- README.md docs CHANGELOG.md`: only `window.seam` | verified | a definition in `docs/` |
| A12 | **`mark.choice` is no mark of the group.** `mark.*` and `color.mark.*` are the signs of a claim. `color.mark.node` "marks no choice", and `README.md` calls this one "the one `mark.*` that is no measure of a canvas". **Put `target.choice`:** the docs say the box and its word are "one target". Not signed (ADR 0142). | minor | `README.md`, "Foundations"; `docs/web.md`, "Space and shape" | verified | a `color.mark.*` that the box takes |
| A13 | **`--white-before-9` is tied to today's result.** The 9 is the first digit of "97%". `docs/slide.md` tells the reader to set it for their own letter, so with "208" the name is false. The sheet already calls the same thing `--white-before`. **Put `--white-before` in the slide and the cover.** Three tests name it. | minor | `docs/slide.html:28`, `docs/cover.html:28`, `docs/sheet.html:68`, `docs/slide.md:117`; `docs/canvas_test.go:441`, `docs/slide_test.go:143` | verified | none |
| A14 | **`.value` means two things in two files to copy.** In `docs/web.md` it is the box around a claim, with `container-type: size`. In `docs/slide.html` and `docs/sheet.html` it is the number over a level. A page that joins both breaks one. **Put `.claim` in the web page:** the slide already calls the block of the claim so. | minor | `docs/web.md:342`; `docs/slide.html:164-172` | verified; the clash is inferred | both rules in one page, drawn right |
| A15 | **The contract repeats and mixes words.** `words.words` is the pair of the direction, inside `words`. `marks[].mark` repeats itself, and uses `full`/`mark` for the pair that `conditions` calls `long`/`short`. `percent` is a number in `rule` and a phrase in `words`. `outcomes` is for runs that fall in two groups, while who has a pass and a fail will look there and needs `answers`. **Put `words.direction`, `positions[].long`/`.short`, and `split` for `outcomes`.** A result file is written by hand and the schema is closed, so after 1.0.0 each rename makes every stored result invalid. ADRs 0110 and 0116 are the user's; the closed list of ADR 0118 waits for them. | minor today, major after | `results/result.schema.json`, `definitions.words`, `mark`, `rule`, `outcomes` | verified; the wrong choice of `outcomes` is inferred | a new author who picks the right `kind` from the five words |
| A16 | **`roles.md` holds the roles of colour alone,** while the resolver and the views call the styles of the text roles too. The name goes false when a second list is generated. **Put `colour-roles.md`.** | minor | `tokens/armorer.resolver.json`, `sets.type.description`; `armorer.views.schema.json`, `description` | verified | a decision that no other list will exist |
| A17 | **`color.action.destructive.pressed` is also the fill at rest,** under the pointer and pressed, inside a confirmation. By the grammar the name is right only if the role exists in one state. **Put `color.action.destructive`.** The use at rest is in the description, so the harm is small. Decided by: user (ADR 0013). | minor | `tokens/generated/roles.md:15`; ADR 0013, "Decision" | verified | the confirmation taking a role of its own |

**Do the new names collide?** I looked for each in `README.md`, `CHANGELOG.md`, `tokens`, `docs`, `results`, `internal`, `cmd` and `fonts`.
- `masthead`, `layout.claim`, `color.data.run`, `plot-small`, `focus-gap`, `within-row`, `window.columns`, `target.choice`, `colour-roles`, `"direction"` and `"positions"`: no hit.
- `split` appears as a word in code, never as a `kind`. `armorer.base` was not searched.
- I renamed seven tokens together in `<scratch>` (A2, A3, A4, A5, A9, A10, A11). The CSS and the views generate with exit code 0, and the CSS keeps its 547 lines. Tests were not run.

**Table for the user: names whose signature is missing**

| Name | What it says | Advice | Why |
| --- | --- | --- | --- |
| `.type-title`, `.type-heading`, `.type-body`, `.type-label`, `.type-code` | the text every system has | keep | known words, same as the token |
| `.type-strong` | words one looks for; the name of what is chosen | keep | true if the weight changes |
| `.type-data` | figures to compare | keep | near `data.*`, but its prefix tells it apart |
| `.type-voice` | the author in person | keep | says who speaks, not the face |
| `.type-proof` | what a claim rests on | keep | equal to body today, another meaning |
| `.type-claim-2`, `-3`, `-4` | the most a claim takes, by the lines of its proof | keep | one `.type-claim` can come later (A8) |
| `.type-name` | the name that opens a page | **change: `.type-masthead`** | "name" is a small text everywhere else (A4) |
| `ink`, `figures`, `ligatures`, `trim`, `wrap` (ADR 0135) | what the format lacks | keep | same in tokens and views, closed list |
| `Inter Variable` in the views, `Inter` in the CSS (0135) | the name inside the file; the name in the page | keep | two real names, and `docs/program.md` says so |
| `edge.attention`, `edge.pressed`, `edge.current` (0142) | where to look, held down, the one in use | keep | say the state, not the pixels |
| `edge.disabled` (0142) | the dashes of what does not answer | keep | correct the group description (A10) |
| `edge.gap`, as narrowed by 0142 | the ground before the ring of the focus | **change: `edge.focus-gap`** | the name does not say focus (A10) |
| `mark.choice` (0142) | the box of a choice | **change: `target.choice`** | not a mark of a claim (A12) |
| `color.border.layer.front` (0143) | the edge of the layer that answers | keep | fits the grammar |
| `space.read-row` (0144) | the air in a row only read | **change: `space.within-row`** | not a distance between two things (A9) |
| `space.within-small` (0150) | between the parts of one control | keep | true if the value changes |
| `alpha` (0151) | how much the colour covers | keep | the word of the format |
| `page.claims`, `page.names` (0160) | the most and the least of the column of claims | keep | read as a pair in `docs/web.md` |
| `window.seam`, kept by 0160 | from here, two columns | **change: `window.columns`** | "seam" is never explained (A11) |
| ADRs 0145, 0146, 0147, 0148, 0149 | rules | nothing to sign as a name today | 0146 plans `color.border.control.disabled`, not built, and it fits |

- **Runner-up: change nothing and sign.** The strongest case: most names I would change are the user's, chosen against written alternatives. Each has a description that is true, and the docs use every one the same way. With no consumer yet, a wrong name costs a reader one look at the description. New words such as `masthead` and `plot-small` were tried on nobody either. This holds for A7 to A14, A16 and A17. It does not hold for A3 and A4, where the name leads to a wrong drawing with no error, nor for A1, which decides whether a mistake can be repaired later.
- **Right as it is:**
  - Every token name in `README.md` and `docs/*.md` exists in the tokens; `motion.line.start` and `motion.line.rest` are named as groups.
  - Every custom property of those families in `docs/` is in the CSS, but for `--layout-*` and `--mark-tie`, which the canvases declare themselves, as the docs say.
  - Dot to dash is one rule from token to property and class, and the generator has a named error for two paths that would be one property.
  - `theme`, `context` and `medium` have the same values in the resolver, the views and the docs, and `theme` and `context` in the attributes too.
  - `space.within`, `next`, `group`, `part`, `target.least`, `page.widest` and `page.measure` stay true if the value changes.
  - `motion.arrive`, `leave`, `fade` say what happens and hold no time.
  - `input`, `tokens`, `components`, `colorSpace` and `hex` follow the format.
  - `color` in names and "colour" in prose is consistent.
  - `io.github.andreaaazo.armorer` is tied to the account of the repository, and the user decided it (ADR 0088).

### Reply B

- Given: the package at 3ab4a6fa, the bar, the ADRs, the tests, the user's request. Not given: critic A's half, any verdict of the author. The brief stated none.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback only. Sources outside the repo were read raw with `curl` at a tag. Trials ran in a scratch copy, now partly removed; `git status` of the worktree is empty.
- Not checked: the names inside the Figma file, and names in the demo HTML beyond those listed. I ran a selection of the Go tests, not the suite, and read only part of ADRs 0142 to 0151 and 0160.

"User" in the table below means the name is signed by the user: it stands, and the change is theirs to make.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **`color.action.destructive.pressed` is false by its own description.** It is also the fill "inside its confirmation, where it is the same at rest, under the pointer and pressed". A page must write `--color-action-destructive-pressed` on a button nobody presses. Someone who guesses `--color-action-destructive`, by the pattern of `primary`, gets an undefined property and no fill, silently. ADR 0013 (user) keeps a state in the name only for "a role that exists in one state only"; this one now stands in three. **Put `color.action.destructive`.** It fits the grammar, no such token exists, and a `.pressed` can join later through `$root`, as `primary` does. | important, user | `tokens/generated/roles.md`, first row; ADR 0013, "Decision"; ADR 0126, "Context", which already meets the contradiction; `docs/space.md:65` | verified | a rule that a destructive fill never stands at rest |
| B2 | **Nothing says which names are the contract, so names no reader should take are frozen too.** ADR 0011 protects every name. `primitive.*` has 133 chromatic and 22 neutral steps; the theme, context and medium files alias 30 of those 155. The changelog says "no product reads" them, yet lists them under Added. Also in the package with no word on their status: `tokens/rules/`, the sets of the resolver, `results/monados.json` and `results/generated/texts.md` (one product's register). The font file names do have such a sentence. **Fix: no rename. One paragraph in `README.md` and the changelog: from 1.0.0 the promise covers roles, styles, properties, classes, attributes, choices, the two JSON shapes and the named addresses; it leaves out the rest by name.** | important | `CHANGELOG.md:158`; `docs/colour.md:19`; `jq '[paths(type=="object" and has("$value"))]\|length'` on the two generated token files; `README.md`, "Foundations", for the fonts | verified; that ADR 0011 binds them is inferred from its text, which excepts nothing | a published line that already excludes them |
| B3 | **`space.within-small` says a size, not a use.** Its use is "the parts of one control". ADR 0083 (user) chose names by role because they are "true once a value changes" and "say when to use it"; this name, from ADR 0150 and not signed, does neither. Beside `space.within` a reader takes it as the tight variant, which `docs/space.md` forbids ("never tighten a distance"). **Put `space.control`, `--space-control`.** No match in tokens, docs, code, results or fonts. | important | `tokens/space.tokens.json:173`; ADR 0083, "Options"; ADR 0150, "Decision" | verified | a use of it outside a control |
| B4 | **`type.name` / `.type-name` is the wrong class for nearly every name.** It draws 138 px and is for the opening of a Brand page or a CV. `docs/type.md` needs a table to send other names elsewhere. `page.names` is the column of names that do not take it, and `.name` in the slide takes `type.data`. ADR 0133 already calls it the weakest. **Put `type.opening`, `.type-opening`.** No match for either name. Two texts must change with it: `type.voice` says "an opening", and `docs/slide.md:24` uses "an opening" for a slide of artwork. | important, user (ADR 0096); left open to them by ADR 0133 | `tokens/type.tokens.json`, `name` and `voice`; `docs/type.md`, "Which style a name takes" | verified | a reader without our notes who picks it rightly |
| B5 | **The four substitute families meet the ones that common tools generate.** `next/font` writes `'<family> Fallback'` and fontaine writes `<family> fallback`. The browser joins them to ours, ignoring case. The page then reflows silently while a face loads or when it is missing. `docs/web.md` warns only of an `@font-face` the reader writes, not of one a build writes. **Put `Armorer Barlow fallback`, `Armorer Inter fallback` and so on.** They still end in `fallback`, so the rule for programs holds; no match today. A `next/font` family named `Inter` would still meet our `Inter`: add one sentence to "Fonts". | important | Next.js v16.0.0, `packages/next/src/build/webpack/loaders/next-font-loader/postcss-next-font.ts`, "Fallback`)"; fontaine v0.6.0, `src/css.ts:131-133`. Trial in the pinned browser 159.0.8154.112, "Hamburg" at 100 px with a foreign face at 200%: alone, Barlow 386 and Inter 417; foreign face after ours, Barlow 796; before ours, Inter 796; control with another name, unchanged | reproduced, with embedded font data in place of `local()` | the same trial with no change of width |
| B6 | **`--white-before-9` holds a glyph of today's value.** The 9 is the first figure of "97%". `docs/slide.md:117` tells the reader to change its value with the letter, so a copy that claims "208" keeps a false name. The sheet calls the same thing `--white-before`. **Put `--white-before` in the slide and the cover.** Two tests hold the old name and must change: `docs/slide_test.go:143`, `docs/canvas_test.go:441`. | minor | `docs/slide.html:28`, `docs/cover.html:28`, `docs/sheet.html:68` | verified | a reason the slide differs from the sheet |
| B7 | **Two members of a result repeat their parent, and one pair breaks the pattern of its siblings.** A mark is `{full, mark}` inside `marks`, while a condition and `when` are `{long, short}`. `words` holds a member `words`. **Put `marks[].long` and `marks[].short`; put `words.direction` for `words.words`**, which the schema describes as "the two words of the direction". Neither collides. The schema is closed, so after 1.0.0 each is a major version. | minor; the contract is signed (ADRs 0110, 0116), and ADR 0116's list names neither `full` nor `mark` | `results/result.schema.json:319-349`, and `definitions.words` | verified | a difference in meaning between `full`/`mark` and `long`/`short` |
| B8 | **`edge` is described as one thing and holds three.** The group says "The thickness of a line, which says what happens". `edge.disabled` is a dash style, and `edge.gap` is a space beside the ring of focus. `border: var(--edge-disabled) solid` is invalid, and the edge vanishes silently. **Put `focus.gap`, `--focus-gap`, beside `color.focus.ring`** (no match today). Keep `edge.disabled` and correct the group's description: "a thickness, but for `disabled`, a style". | minor | `tokens/space.tokens.json`, `edge`; `tokens/generated/armorer.css`, `--edge-disabled: dashed` | verified; the vanishing edge is inferred from CSS | another `$description` that covers both |
| B9 | **The layer `armorer.context` says one thing and holds nearly all:** the ground and ink of `:root`, every length, the thirteen classes, the narrow window and print. No page of `docs/` names it, and `css.md` warns that a product writing in it before the link turns the order. **Do not rename it; stop publishing it.** In the changelog promise `armorer`, for the order of layers, and `armorer.paper`, which readers write; call the other two internal. | minor, user (ADR 0038) | `tokens/generated/armorer.css:67` to the end; `CHANGELOG.md:104`; `.ai-docs/code/internal/css.md:249-253` | verified | a documented use of the layer by a reader |
| B10 | **Three roles have another name in the files a reader is sent to.** `docs/colour.md` sends them to `tokens/contrast.json`, which says `color.action.primary.$root`. The docs, the CSS and the views say `color.action.primary`. The same holds for `color.border.control` and `color.data.series`. No page explains `$root`. **Keep the names (user, ADR 0009); add one sentence to `docs/colour.md` and `docs/program.md`.** | minor | `tokens/contrast.json:94`, `:278`; `grep '\$root' README.md docs/*.md` gives nothing | verified | a sentence in the package that says it |
| B11 | **`layout.thing` says nothing, and "thing" already means what is compared** (`things`, `thing` of a result). It is the width of the column of the claim and its drawing; in a window the like is `page.claims`. **Put `layout.claim`;** no match today. | minor, user (ADR 0065) | `tokens/medium/slide.tokens.json:72`; `docs/cover.md`, "the column of the claim" | verified | — |
| B12 | **`.highlight`, in the rules to copy for forced colours, is the default class of a Pygments code block.** On a page with both, a whole block of code takes the selection colours of the system. `.field`, `.button` and `.filled` are introduced as the reader's; `.highlight`, `.bar` and `.node` are not. **Put `.highlighted`** (no match today), and say that the three are the reader's own. | minor | `docs/web.md:164-176`; Pygments 2.19.1, `pygments/formatters/html.py:425`, `'cssclass', 'highlight'` | verified; the effect is inferred | a page with both that draws right |
| B13 | **The set `constant` of the resolver says "What no choice changes" and holds motion alone.** The primitives and the edges do not change either. No test I ran holds the name: renamed to `fixed` in a scratch copy, the selected tests of `tokens/` stayed green. **Put `motion-constant`,** or leave it out of the promise by B2. | minor | `tokens/armorer.resolver.json:122` | reproduced, on a selection of tests | a test outside my selection that fails |
| B14 | **One measure has three forms of name:** `data.run.thickness`, `motion.line.width`, and `edge.rest` or `mark.ring` with no word. **For the user: `motion.line.thickness`.** The bare ones may stay, since each group has one measure. | minor, user (ADRs 0059, 0105) | `tokens/motion/constant.tokens.json`; `tokens/data.tokens.json` | verified | — |

**The names that wait for a signature**

| Name | What it says | Keep or change | Why |
| --- | --- | --- | --- |
| `.type-title`, `-heading`, `-body`, `-strong`, `-label`, `-data`, `-code`, `-voice`, `-proof` | the style of the same name | keep | one rule from token to class. WordPress writes `type-<post type>` on each post (6.8.0, `post-template.php:517`): a clash needs a post type with one of these names |
| `.type-claim-2`, `-3`, `-4` | a claim, by the lines of its proof | keep | see "Runner-up" |
| `.type-name` | a name | change: `.type-opening` | B4 |
| `Barlow fallback` and the other three; `fonts/fonts.css` | the substitute; the address | change the four; keep the address | B5 |
| `edge.attention`, `edge.pressed`, `edge.current` (0142) | where to look, held down, the current one | keep | each says a state and survives a new value |
| `edge.disabled` (0146) | what does not answer | keep | the group's description is what is wrong, B8 |
| `edge.gap` (words changed by 0142) | a gap of an edge | change: `focus.gap` | it is the gap of the ring, B8 |
| `mark.choice` (0142) | the box of a choice | keep | clear with its description, though alone in `mark.*` as a control |
| `color.border.layer.front` (0143) | the edge of the layer in front | keep | follows the grammar |
| `space.read-row` (0144) | the air in a row only read | keep | a row that is pressed takes another token, so "read" is needed |
| `space.within-small` (0150) | a smaller "within" | change: `space.control` | B3 |
| `page.claims`, `page.names` (0145, 0160) | the columns of claims and of names | keep | `page.names` is also the least of the claims: its description says so |
| `alpha` (0151) | how much a colour covers | keep | the word of the format |
| 0147, 0148, 0149 | no new name kept beyond those above | nothing to sign here | — |
| `input`, `tokens` (0117) | the choice, and its roles | keep | `input` is the word of the Resolver module |
| `ink`, `figures`, `ligatures`, `trim`, `wrap`, `media` (0123, 0135) | what the format lacks | keep | each is described, and the schema is closed |

- Runner-up: one class `.type-claim` in place of three. Its case is strong: the number is typed by hand, goes wrong after a translation ("nothing says so", `docs/web.md`), and is false on a cover, a sheet and a narrow window, where the three have one size (158 px, 52 px, 3.625 rem). ADR 0133 says it drew the same in 72 pairs of 72. It loses on one rule: two claims compared must have one size, that of the shorter proof, and a class that measures its own proof would give two. A `.type-claim` can be added later as a minor version; taking three away is a major one. So keep the three.
- Right as it is:
  - Tokens, CSS and views spell a name by one rule, dots to hyphens; the only exception I found is B10.
  - `theme`, `context`, `medium` and `motion` have the same values in the resolver, the docs and, but for `motion`, the views. The docs say that `motion` is not there yet.
  - `Inter` in a page and `Inter Variable` in a program is a real difference between two files, and both pages say it.
  - `type.body` and `type.proof` are equal in every view, but name two uses; the claim is counted on the second.
  - Many roles share the value of `color.text.primary`; each name says another use.
  - `armorer.paper` is held: renamed in `docs/web.md` alone, `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` and `TestPagesNameTokensThatAreThere` fail. (`TestPagesLinkToWhatIsThere` fails in my copy with no change, since the copy lacks `../monados`.)
  - `color`, `type`, `space`, `edge`, `page`, `data`, `layout`, `mark`, `motion`, `target` and `window` are held by a grammar test with names it must refuse (`tokens/tokens_test.go:318`).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | rerun in a scratch copy, four cases on two outputs: the same three messages | `held:` `.ai-docs/decisions/0135-a-style-in-the-resolved-views-is-one-whole-object-with-its-ink-by-name-and-its-face-by-the-name-in-its-file.md` and `.ai-docs/topics/design/type.md` said it of a style alone; the rung is the test of an alias for each kind, in the fix |
| A2 | Accepted: finding 9 | "the column of the claim" in `docs/slide.md:81`, `docs/cover.md:63`, `docs/sheet.md:43`; `things` in the contract | `bar:` the line of "To decide", 8 |
| A3 | Accepted: finding 5 | 2.625 rem in `tokens/data.tokens.json`, 36 and 44 px in `docs/space.md` | `bar:` the same line |
| A4 | Accepted for the fault, finding 4; `masthead` is to decide, with two others | `docs/type.md`, "Which style a name takes"; PatternFly calls the top bar "masthead" | `bar:` the same line |
| A5 | To decide, for the user. Advice: keep | a series is not a run: it is the group, and the role is "a single series". A trend draws the line of a series in it, and `data.run.*` measures one run of a drawing. That a series holds `runs` in the contract is true, and does not make its line one | |
| A6 | Accepted: finding 2 | 168 and 95 counted again; 30 steps of 155 have a role | `held:` `.ai-docs/decisions/0011-armorer-is-0-x-until-a-product-uses-it-then-names-change-only-through-a-deprecated-alias.md` protects names and excepts none; the rung is the list in `README.md` |
| A7 | Accepted: finding 2; no rename, since it is no longer promised | `tokens/generated/armorer.css:67`, `CHANGELOG.md:104` | |
| A8 | Accepted: keep, and finding 14 for the words of `type.claim.4` | the sizes read again from the views: equal in `cover`, `narrow` and `sheet` | |
| A9 | Rejected | `space.within-row` would go on every row: with `type.data` a row to press would be 36 px, under `target.least`. "Read" says which row, and critic B keeps it for that | |
| A10 | Accepted: finding 8 | `tokens/space.tokens.json`, `edge`; the name generates all three files | |
| A11 | Accepted for the fault, finding 14; the rename is not advised, the user's | the word is in the descriptions of four other tokens, which a new name would leave as they are. A definition explains all five | |
| A12 | Rejected for `target.choice`; the group gets its description, finding 14 | the box is 24 px and `target.least` 44: the name would say that a target of 24 is right | |
| A13 | Accepted: finding 12 | the three files and the two tests | |
| A14 | Accepted: finding 13 | `docs/web.md:342`, `docs/slide.html:164` | |
| A15 | Accepted for `words.words` and `marks[]`, finding 11; not `positions` nor `split` | the descriptions of `answers` and `outcomes` in the schema | |
| A16 | Rejected | the file is to read and is left out of the promise by finding 2, so its name can change at any time; `README.md` calls it "the list of the roles", in colour | |
| A17 | Accepted: finding 6 | `tokens/generated/roles.md:15` | |
| B1 | Accepted: finding 6 | the same row, and ADR 0013, "Decision" | `bar:` the line of "To decide", 8 |
| B2 | Accepted: finding 2 | as A6 | `held:` as A6 |
| B3 | Accepted for the fault, finding 7, with another name; `space.control` withdrawn | the family names what is across the gap. The new name generates all three files | `bar:` the same line |
| B4 | Accepted for the fault, finding 4; `opening` is to decide | an opening is a signed piece (`docs/slide.md:24`; `.ai-docs/decisions/0068-the-lines-of-an-opening-die-out-before-its-title.md`) | `bar:` the same line |
| B5a | Accepted, minor: a sentence in "Fonts", finding 14 | reproduced in Chrome headless shell 159.0.8154.112. With the values of the tools a line moves by 3% at most; with those of `next/font` for JetBrains Mono, which takes Arial, ten "i" go from 110 px to 50 and ten "M" to 200 | `work:` it needs a page that breaks a rule of `docs/web.md`, "never beside this style sheet" |
| B5b | To decide, after the rebuttal, answered: the four names stay ("To decide", 5) | `Inter`, `Barlow` and the others would still meet those of a build, so the sentence is needed all the same, and it is enough | |
| B6 | Accepted: finding 12 | as A13 | |
| B7 | Accepted: finding 11 | the definitions `words` and `mark` | |
| B8 | Accepted: finding 8, with the name of A10 | `focus.gap` tried: `write the views: focus.gap … a value with no form in the file`, and the list of the roles stops too | |
| B9 | Accepted: finding 2 | as A7 | |
| B10 | Accepted: finding 14 | `tokens/contrast.json` and `tokens/constraints.json` hold it eight times; `docs/*.md` and `README.md` never | |
| B11 | Accepted: finding 9 | as A2 | |
| B12 | Accepted: finding 13 | Pygments 2.19.1, `pygments/formatters/html.py:425` | |
| B13 | Rejected as a rename; left out of the promise by finding 2 | nobody writes the name of a set: a program reads the order of the resolver, and one test alone names its file (`tokens/motion_test.go:98`) | |
| B14 | Accepted: finding 10 | `tokens/motion/constant.tokens.json`, `tokens/data.tokens.json` | |

### Rebuttal

To critic B, once, on B5, B3 and B4. No rejected finding of critic A was blocking or important.

One rebuttal, the only one, on three of your findings. For each: withdraw it, or keep it with new evidence that anyone can rerun. Read only; the same limits as in your brief. Answer in at most 25 lines.

B5, the four substitute families. The clash is real and I reproduced it: in the pinned browser 159.0.8154.112 a face named 'Inter Fallback' before ours changes "Hamburg" at 100 px. I reject the rename and its gravity, because your trial gave the foreign face 200%, a value no tool writes. With the values that these tools compute (fontaine v0.6.0, `src/css.ts`, `generateFontFace`: xWidthAvg of the face over that of the substitute; metrics from `@capsizecss/metrics` 3.5.0, `entireMetricsCollection/<family>/regular/index.cjs`, Barlow at 500) the size-adjust is: Inter 107.1% for our 105, Barlow 97.8 for 97, Literata 118.2 for 117, JetBrains Mono 100.0 for 100. In the browser, before ours: Inter 442.0 px for 430.0; after ours: Barlow 406.0 for 399.0 (I gave it 98%). So the join moves a line by at most 3%, only while a face loads or where it is missing, and both are the same font of the machine, scaled for the same face. `docs/web.md`, "Fonts", already says never to write an @font-face beside this sheet, "a browser would mix the two". I accept one more sentence there: nor let a build write one, as `next/font` and fontaine do. Is there a case, with values that a tool really writes, where the rename prevents more than that?

B3, `space.within-small`. I accept that the name says a size. I reject `space.control`: in this family the word names what stands on the other side of the gap, or the whole it is inside (`next`: to the next one; `group`: to another group; `part`: to another part). So `--space-control` reads as the gap between two controls, which is `space.within` or `space.next`, and two buttons would stand 7 px apart. I propose `space.within-control`: `within` as its sibling, then the whole it is inside. No match in tokens, docs, code, results or fonts; the CSS, the views and the list of roles generate with it. Does it have a misreading that `within-small` has not?

B4, `type.opening`. I accept that `type.name` is the wrong class for nearly every name. I doubt `opening`: `docs/slide.md:24` calls a slide "an opening", and its title takes another style, and `type.voice` is for "an opening". The other critic proposes `type.masthead`, with no match anywhere: a word that is not known sends the reader to its description, and a known one that is wrong does not. Which of the two would you sign, and why?

The answer:

**B5: kept with new evidence, narrowed, and lowered to minor.** You are right about my 200%: no tool writes it, and I withdraw that magnitude. For Inter, Barlow and Literata I accept your 3%, which I did not rerun. JetBrains Mono through `next/font` is worse, because there the two are not "the same font of the machine".
- Next.js v16.0.0, `packages/next/src/server/font-utils.ts`: `category === 'serif' ? DEFAULT_SERIF_FONT : DEFAULT_SANS_SERIF_FONT`. A `monospace` face therefore gets Arial. Next pins `@capsizecss/metrics` 3.4.0, whose JetBrains Mono is `category: 'monospace'`, 600/1000, against Arial's 913/2048. That gives size-adjust 134.59%, ascent 75.79%, descent 22.29%, line gap 0.
- Pinned browser 159.0.8154.112, 18 px, our `@font-face` as in `fonts.css`, then `'JetBrains Mono Fallback'` with those values:

| Case | ten `i` | ten `M` |
| --- | --- | --- |
| ours alone, or the foreign face under another name | 110.0 px | 110.0 px |
| foreign face after ours | **50.0 px** | **200.0 px** |
| foreign face before ours | 110.0 px | 110.0 px |

- So code loses its columns while the face loads or where it is missing. Limits: only when Next's sheet comes after ours, and only where the machine has Arial. Here it has none, so I put Liberation Sans, of the same widths, behind `local("Arial")`; with `local("Arial")` alone the load fails and the widths stay 110.0.
- Your sentence in "Fonts" is needed either way, since `Inter` itself would still join. The rename also protects who does not read it, and it is free only until 1.0.0. If you keep the names, the sentence should say that code can lose its columns. That is a fair choice, not a defect.

**B3: `space.control` withdrawn; I accept `space.within-control`.** Your reading of the family is right: the word names what is across the gap, or the whole around it. My search too finds no match in tokens, docs, code, results or fonts.
- It has one misreading that `within-small` has less: the padding of a button is also "within a control", and would get 7 px. That distance is `space.within`, 14 px: "an edge and the text it holds" (`tokens/space.tokens.json:167`).
- Fix: add to its description "From the edge of a control to its words, take `space.within`." The allowed names in `TestRoleNamesFollowTheGrammar` change with it.

**B4: kept; of the two I would sign `type.opening`.**
- `masthead` is not an unknown word. In PatternFly it is the bar at the top of an application, with logotype, menu and user (`patternfly-org`, branch `main`, read today, `.../components/masthead/masthead.md`, "Elements"). Armorer has that part too, "the top bar of a site" (`docs/space.md:101`). So it is a known word with a wrong meaning, by your own test, and invites 138 px on the name of a site in its bar.
- `opening` repeats the description, "The name that opens a page". Its two clashes are in our own words, and I find no others in `docs/`, `README.md` or `type.tokens.json`: `docs/slide.md:24` can say "On a first slide", and `type.voice` can say "a first paragraph". The clash of `masthead` is in the words of others, and cannot be edited.
- If those two texts are not changed in the same change, I would not sign `opening` either. The name is the user's (ADRs 0096, 0133).

The worktree is unchanged (`git status --short` is empty).

## Sources

- The repository at `3ab4a6fa` and at `60c5b815`: `tokens/`, `docs/`, `results/`, `fonts/`, `internal/dtcg/`, `internal/css/`, `internal/views/`, `cmd/generate/main.go`, `README.md`, `CHANGELOG.md`, and the ADRs named above, read on 2026-12-30.
- The Figma file of the brand, read only, on 2026-12-30: Color Specification `579:1150` whole. The five names of its cards are those of `primitive.brand.*`.
- `next/font`: Next.js v16.0.0, `packages/next/src/build/webpack/loaders/next-font-loader/postcss-next-font.ts` and `packages/next/src/server/font-utils.ts:26`, raw files of the tag, 2026-12-30.
- fontaine v0.6.0, `src/css.ts:131-200`, raw file of the tag, 2026-12-30.
- `@capsizecss/metrics` 3.5.0, `entireMetricsCollection/`, from the npm registry through jsDelivr, 2026-12-30. Next.js pins 3.4.0, which critic B read.
- Pygments 2.19.1, `pygments/formatters/html.py:425`; WordPress 6.8, `wp-includes/post-template.php:517`, raw files of the tags, 2026-12-30.
- PatternFly, `patternfly-org`, branch `main`, `components/masthead/masthead.md`, "Elements", 2026-12-30: a branch and not a tag.
- Chrome headless shell 159.0.8154.112, the pinned one, for the two trials of the font names.

What could not be verified:

- That a reader takes the right name: no test with people was made. Each "wrong use" is inferred, but for the generators and the fonts.
- `nameplate`: its meaning is from memory, and no critic read it.
- That `wrap: pretty` moves no line of the signed pages: it needs the browser tests of the change itself.
- The names inside the frames of Brand Foundations, beyond a first look at its layers.
