<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the lines and the small distances, 2026-12-29

A part of `.ai-docs/reports/reviews/2026-12-29-implementation-space-lines-and-distances.md`: its
brief and its reply, word for word, but for the paths of the machine, which are `<repo>` and
`<scratch>`. The commits it names were provisional.

## Brief

> You judge a change before it is handed over. Work in this checkout, in `armorer/`, and change nothing in it.
>
> **The work:** `git diff 4c226706 HEAD -- . ':!.ai-docs/reports'`, whole, run in `armorer/`: the tokens, their tests, the README, the changelog, the generated files and the docs of `.ai-docs/`. It stands on `4c226706`, the classes of the text, another work that enters main just before it. The commits on this branch are provisional: judge the files.
>
> **What was agreed:** `.ai-docs/reports/designs/2026-12-29-space-lines-and-distances.md`, its one increment. Its critique, in the folder beside it, gave six findings; the fixes went into the draft, and **nobody has read them since**: read each finding, then find in the diff whether its fix is whole and right.
>
> **Two things were decided after the design,** by the session that decides for the user:
> 1. `type.name` said, in the work on the classes, "A name in a list, in a table or in a text takes type.strong", while `type.strong` here marks the name of what is chosen. The sentence is now "A name in a text takes type.strong. In a table or a list it takes type.label, and type.strong once it is chosen." It follows the approved pages of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, where the name of a row, in a table that is only read too, has weight 500 and a chosen one 600. Read `type.name`, `type.label` and `type.strong` side by side, with ADR 0142: do they still contradict each other, the README, the changelog or the approved design anywhere? No test can see two sentences that cancel each other: look for other pairs among what this change publishes.
> 2. The words of three colours came from the next piece of the plan into this one.
>
> **Read first:** `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/critique.md`. **The bar:** those, the "Design characteristics" of `README.md`, and the ADRs in force 0011, 0088, 0132, 0142, 0144 and 0150. Read the doc of each path first (`.ai-docs/code/tokens.md` and its parts, one of them new: `.ai-docs/code/tokens/lengths.md`), write what it says the change does, then find where the code does otherwise. The part that moved from `tests.md` to `lengths.md` must have lost nothing.
>
> **The question:** find what is wrong. Each finding with evidence anyone can rerun. Is it all that was agreed, and nothing else? Which value, name, word or test differs from the design or from an ADR? Which published sentence is false, or two of them opposite? Which fault passes every test, and does a doc say so?
>
> **To try something,** copy `armorer/` outside this checkout, into a new folder under `<scratch>/critic2`, with the sibling files that a test reads as links, and run `go` with `GOFLAGS=-buildvcs=false` and `TMPDIR` in that folder. The computer is busy with other work: run one thing at a time, start each as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 110 <command>`, choose the tests with `-run`, and run nothing longer than two minutes. No `WebFetch`. Never open `apca-w3` nor `SAPC-APCA`, nor `../assets/`, nor `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, nor `.ai-docs/reports/ux/2026-12-25-space-and-shape-cases`.
>
> Answer with your findings alone, numbered, the most serious first, each with its gravity by the scale of the checklist, how sure it is, its evidence and what you would change. Then say of each of the six old findings whether its fix holds. Then the count.

## Reply

> - Given: the diff `4c226706..HEAD` in `armorer/`, the agreed design with its first critique, the two later decisions, and the bar. Not given: any verdict of the author. The brief does say decision 1 "follows the approved pages"; I checked that myself, and it is true for the weights.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
> - Trials: a copy in `<scratch>/critic2/t/w/armorer`, one run at a time under the limits given.
> - **Not run:**
>   - The browser tests of `tokens/`. In the copy `mise` refuses the copied `mise.toml` as not trusted, and I did not get around that, so I confirm nothing they hold.
>   - The linter, `task check` and `same.py`.
>
> Paths are relative to `<repo>/armorer/`.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **The new sentence of `type.name` contradicts `type.heading`.** `type.name` now says of a name: "In a table or a list it takes type.label". `type.heading` still says "The name of a part of a page, of a group **or of a row**." So the name of a row is Inter 500 at 18 px by one text and Barlow 500 at 24 px by the other. The approved pages take the first: `th` is weight 500 in the 18 px Inter of the body, and `.go`, the name of a row that is pressed, is 500. `type.label` does not claim the case either: it lists "a control, a column, a state, a byline". Part of the clash is older, since `type.name` used to send that name to `type.strong`. This change rewrote the sentence to end such clashes and left this one. The new advice in `unheld.md`, to search "name" or "row" in every `$description`, finds it at once. **Change:** drop "or of a row" from `type.heading` and add the name of a row to `type.label`. Do it in the wide file and in each medium or context that repeats them, with their changelog lines and the rows `heading` and `label` of `type.md`. | important | `tokens/type.tokens.json:142`, `:163`, `:184`. `.ai-docs/topics/design/type.md:90` ("a part, a group, a row") and `:95`. `source/base.css:16,19,21` and `source/layout.css:89` of the approved design. `.ai-docs/code/tokens/unheld.md:128-131`. | verified | an approved page that draws the name of a table row in Barlow 24, or a text that says which rows take `type.heading` |
> | 2 | **A fourth colour still says the old rule: `color.surface.pressed`, "A control or a row while it is pressed."** ADR 0142: "A row keeps its ground when it is pressed, since the raised one says that it is chosen". This change publishes `color.surface.raised` as the ground of "what is chosen". By the two texts a chosen row that is pressed has two grounds, and by the older one it stops looking chosen: a state that passes erases one that lasts, the fault ADR 0142 was written against. Choice 3 of the design brought three colours forward for this reason and says "The search found no fourth". The approved table "The words" has this row: "A control while it is pressed. A row keeps its ground, which says whether it is chosen." **Change:** bring that sentence here, in light and dark, with `roles.md` and a changelog line. Or name it as left to piece 2, as the design does for `color.border.control`. | important | `tokens/theme/light.tokens.json:123` and `:127`, the same lines in `dark.tokens.json`, `tokens/generated/roles.md:69-70`. ADR 0142, "Decision", the pointer. `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "The words". The design, choice 3 and "Non-goals". | verified | an ADR in force that changes the ground of a pressed row, or a line of the design that defers this role by name |
> | 3 | **`tokens/contrast.json` still puts the node on a selected row.** The pair of `color.mark.node` says: "On dark the ground is the ring: the core against the page **and a selected row**." The node now "marks no choice". `docs/colour.md` sends the reader to this file for the grounds of a role, "each pair with its use", so it is a published use. The pair itself may stay, since `color.surface.raised` is also the plate of a figure. **Change:** "the core against the page and a figure plate", if that is the use meant. | minor | `tokens/contrast.json:343`, untouched by the diff. `docs/colour.md`, "Take a role, never a colour". `tokens/theme/dark.tokens.json:87`. | verified | a signed drawing with the node on a selected row after ADR 0142 |
> | 4 | **`TestTheTokensOfAPageAloneAreNamed` still lets a measure of a canvas into the sentence, and the new doc says it cannot.** `lengths.md`: "a measure of a canvas in that sentence is refused". Two forms pass. A group that matches no length of a window is dropped with no error: "`page.*`, `layout.*` and `mark.choice` are for…" is green. A name with a digit is never read: `motion.line.rest.1` and `type.claim.2` added to the changelog list are green. **Change:** in `keptToAPage`, keep a group that matches nothing as its own name, so the comparison fails, and let the pattern read digits. Plant both faults. | minor | `tokens/data_test.go`, `keptToAPage`: the pattern ``[a-z]+\.[a-z.*-]+`` and the loop on `isGroup`. Each edit alone, then `go test ./tokens/ -run 'TestReadme\|TestChangelog\|TestThe'`: `ok` (1.9 and 2.2 s). `layout.margin` in the same list fails, as it should. `.ai-docs/code/tokens/lengths.md`, last bullet of "The space and the shape". | reproduced, on the tests that read these texts | either edit turning a test red |
> | 5 | **The published description of the set `data` is false.** The resolver document says: "What draws a result in a window: its runs, its scale, its step, and the node with its ring." That set loads `mark.tokens.json`, which now also holds `mark.choice`, the box of a control. The change corrected this same fact in `.ai-docs/code/tokens.md` ("which is of no result") and not in the file a product reads. **Change:** add "and the box of a choice" to the description. | minor | `tokens/armorer.resolver.json:131`, not in the diff. `.ai-docs/code/tokens.md`, "The result", first bullet. | verified | `mark.choice` loaded by another set |
>
> **Decision 1, read side by side.** `type.name`, `type.strong`, ADR 0142 and the changelog now agree: 500 for the name of a row, 600 once it is chosen. The README says nothing against it. What is left is `type.heading`, and the silence of `type.label` (finding 1).
>
> **Decision 2.** The words of the three colours are those of the approved table, the same in light, dark and `roles.md`, each with its changelog line.
>
> **Runner-up:** leave every colour word to piece 2. That keeps one idea in each pull request and avoids a half-moved set, which is what findings 2 and 3 show. It still loses: `edge.pressed` and `edge.current` would ship beside "two while pressed" and "the node for the one current choice". The better form of the chosen option is to move every sentence that contradicts, or to name those left.
>
> **The six old findings**
>
> | Old | Does its fix hold? |
> | --- | --- |
> | 1, two rules for what is current | **In part.** Both descriptions, both themes, `roles.md` and the changelog are right. The search it asked for missed `contrast.json:343` (finding 3) and `color.surface.pressed` (finding 2). |
> | 2, `mark.choice` as a measure of a canvas | **Yes.** Both canvas sentences name `mark.node` and `mark.ring` alone. The README calls `mark.choice` "the one `mark.*` that is no measure of a canvas". |
> | 3, the wrong edge or a thickness by hand | **Yes.** I planted its four faults again; `TestReadmeRulesDrawTheseLinesAlone` fails on each. |
> | 4, names compared both ways | **In part.** `layout.margin` in the changelog list is caught. `layout.*` and names with a digit pass (finding 4). |
> | 5, two meanings missing from the changelog | **Yes.** "for the line of a round mark, at rest too" and "It also parts a name from its value" are there. |
> | 6, two docs missing from the plan | **Yes.** Both "The result" in `tokens.md` and the row `strong` in `type.md` are changed. |
>
> **Right as it is**
> - **Values:** every new value and name matches the approved table and ADRs 0142, 0144 and 0150 in each medium, 3.571 px on A4 included. `mark.choice` lists `wide`, `narrow` and `sheet`.
> - **Scope:** outside `.ai-docs/` and the generated files, the change differs from `draft.patch` in only two things: the sentence of `type.name` with its changelog line, and a stricter `TestDistancesAreCountedInLines`, which now compares the unit too.
> - **The move to `lengths.md`:** compared sentence by sentence and by a list of words, nothing of the old part of `tests.md` is lost. The new name of the test that ADR 0132 cites is explained there.
> - **Old names:** outside the reports and the ADRs, `edge.active` and `edge.off` stand only in the changelog and in the names a test refuses.
> - **Tests that ran:** the tests of `tokens/` that I chose by name, none of them in the browser, and all of `docs/`, `cmd/generate` and `internal/css/`, are green in the copy.
> - **Faults that pass and are written down:** `mark.choice`, `edge.gap` and an `edge.current` over 4 px changed with their row, two descriptions that cancel each other, and a wrong existing token in a "Changed" sentence. All are in `unheld.md`. I tried the last one: it passes, as the doc says.
> - **No alias for the two old names:** right under ADR 0011.
>
> **Count: 5 findings: 0 blocking, 2 important, 3 minor. Of the six old fixes, 4 hold and 2 hold in part.**
