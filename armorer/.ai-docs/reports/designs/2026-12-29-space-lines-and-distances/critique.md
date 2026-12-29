<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the design of the lines and the small distances, 2026-12-29

A part of `.ai-docs/reports/designs/2026-12-29-space-lines-and-distances.md`: its brief and
its reply, word for word, but for the paths of the machine, which are `<repo>` and `<scratch>`.

## Brief

> You judge a design, before any of its code is in the project. Work in this checkout, in `armorer/`, and change nothing in it.
>
> **The work:** `.ai-docs/reports/designs/2026-12-29-space-lines-and-distances.md`, whole, with its folder: `source/draft.patch`, the draft of the change, and `source/same.py`. The section "Independent critique" is still to be written.
>
> **The request, as it was given:** `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 1`. "Piece 1: the lines and the small distances, in the real tokens and with their tests. The design is already very detailed: keep /progetta short, only what is needed to write it with no doubt (names, values in each medium, what goes red). Do not open and do not use the prototypes in reports/systems/2026-12-25-space-and-shape-alternatives nor the seven cases. The approved design is rules-3 with its ADRs. The boards of the design stay the proof of how it must look: say how one checks that the real tokens give the same. The signatures of the user (the foundations, the label at 7 px) stay open and stop nothing: nothing is released before 1.0.0. A name that leaves with 1.0.0 is one-way: for each one write the sentence it will say to who uses it, and an example of a wrong use."
>
> **Read first:** `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/critique.md`. **The bar:** those, the "Design characteristics" of `README.md`, the ADRs 0011, 0088, 0142, 0144 and 0150 in `.ai-docs/decisions/`, and the approved design, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Tokens", "Tests" and "Plan".
>
> **The question:** find what is wrong. Each finding with evidence anyone can rerun. Does it do what was asked, no less and no more? Can somebody write the change from it with no doubt left? Which value, name, word or test of the draft differs from the approved design or from its ADRs? Which published sentence, in `tokens/`, `README.md`, `CHANGELOG.md` or `docs/`, is false once the draft is in? Which fault passes its tests, and does the report say so?
>
> **To try something,** copy `armorer/` outside this checkout, into a new folder under `<scratch>/critic`, apply the patch there with `patch -p2`, and run `go` with `GOFLAGS=-buildvcs=false`. The computer is busy with other work: run one thing at a time, start each as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 110 <command>`, choose the tests with `-run`, and run nothing longer than two minutes. No `WebFetch`. Never open `apca-w3` nor `SAPC-APCA`, nor `../assets/`, nor the folders named above.
>
> Answer with your findings alone, numbered, the most serious first, each with its gravity by the scale of the checklist, how sure it is, its evidence and what you would change. Then the count.

## Reply

> - Given: the design, `source/draft.patch`, `source/same.py`, the request, the bar, the five ADRs and the approved design. Not given: any verdict of the author. "Independent critique" is unwritten, as you said.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
> - Trial: copy in `<scratch>/critic`, patch applied, generated files made again. mise did not trust the copied `mise.toml`. After `cmp` showed both equal to the checkout's, I set `MISE_TRUSTED_CONFIG_PATHS` for my own commands only and changed no mise setting. By mistake, one test run overlapped a `same.py` run. Nothing in the checkout was changed.
>
> Paths are relative to `<repo>/armorer/`.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **The draft publishes two opposite rules for what is current.** The new `edge.current` says "The one that is current, on one side alone. What is only chosen has its tick." `color.surface.raised` still says selected rows have "the node for the one current choice", and `color.mark.node` still says "the selection". Someone who reads the generated list of roles draws the violet node; someone who reads the edges draws the bar. ADR 0142 takes the node off the controls. Choice 3 moves one colour sentence forward because "main would say two things at once", but its search covered only "a doubled line". So the goal "No published sentence is false once it ships" is not met, and the report does not say so. **Change:** bring forward the selection words of these two roles, in light and dark, with their changelog lines, by the reason of choice 3. Or list both as known contradictions left to piece 2, and correct the goal and choice 3. | important | `tokens/theme/light.tokens.json:87` and `:127`, the same lines in `dark.tokens.json`, and `tokens/generated/roles.md:51` and `:70`, all untouched by the patch. ADR 0142, "the node leaves the controls", and its Consequences: "The words of `color.surface.raised` and `color.action.destructive.pressed` follow". The approved design, "The words", rewrites both roles. | verified | an ADR in force that still gives the node to the current choice |
> | 2 | **The README and the changelog now call `mark.choice` a measure of a canvas.** The changelog entry opens "The measures of a canvas, in pixels, with one value on a slide, one on a cover and one on a sheet", then lists `mark.choice` among those a window has. That token is 1.5 rem, is for no slide or cover, and has no value of its own on A4. In the README, `mark.*` is still "the violet node with its ring, the ring alone, and the line from the claim", which no longer covers the group. Further down, both files say the token is not for a slide or a cover, so each contradicts itself. `TestTheMarksOfAWindowAreNamed` pushes the name into that sentence. **Change:** keep the canvas sentence to `mark.node` and `mark.ring`. Name `mark.choice` only under "The space and the shape", say in the README that it is the one `mark.*` that is no measure of a canvas, and let the test read the marks that a canvas has. | important | Patch lines 9-12 (changelog) and 90-92 (README), against patch lines 22-23 and 111-116. `README.md:69-81`. `mark.choice` is in no file of `tokens/medium/`. | verified | a slide, cover or A4 file that gives `mark.choice` a value in px |
> | 3 | **The README rules can name the wrong edge, or write the thickness by hand, with every test green.** Four faults pass all of `tokens/`, browser tests included: `outline-offset: var(--edge-attention)`; `outline: var(--edge-gap) solid`; `border: thin solid`; `border: 0.0625rem solid`. The first two pass because the gap and the attention line are both 2 px, so the browser cannot tell them apart. The last two pass because `TestReadmeRulesTakeTheirLinesFromTheSheet` looks only for px numbers and `dashed`. Its name promises more, and choice 2 is "confirmed by" it. The report says only three faults pass. Its note for `unheld.md`, "which use of a line is right", does not name this. **Change:** compare the `border`, `outline` and `outline-offset` declarations of the rules with a literal list that holds their `--edge-*` names. Add these four to the planted faults. | important | In a patched copy with generated files in line, change that one README declaration, then `go test ./tokens/`: `ok` each time (36.2, 18.7, 29.1 and 27.6 s). Checklist, "Tests": "A fixture never gives the value that the fault would give". | reproduced | the same edit turning any test of `tokens/` red |
> | 4 | **`TestTheTokensOfAPageAloneAreNamed` does not go "both ways", as the report says.** It loops over the lengths of a window, so a wrong name in the text that is not one of those is never seen. Adding `layout.thing` to the changelog list, or `layout.margin` to the README sentence, tells a reader that a canvas measure is for a window, and passes. The old test had the same hole outside `data.*`, but the new one claims every token. **Change:** also fail on each name of `keptToAPage` that matches no token of a page. | minor | Patch lines 215-227. Both edits, then `go test ./tokens/`: `ok` (21.8 and 15.5 s). | reproduced | either edit turning a test red |
> | 5 | **The changelog leaves out part of two changed meanings.** `edge.attention` is now also "the line of a round mark", at rest too: a use the old name did not have, and an exception to "1 px at rest". The entry lists only "in front, in focus, open or in error". `space.within` gains "a name and its value", and the entry says only what it loses. **Change:** add one clause to each. | minor | Patch lines 58-63 against 568 and 625. Checklist, "Design system": a change to a token's meaning has its line in the changelog. | verified | a line of the changelog that says either |
> | 6 | **The list of docs to bring in line misses two places.** `.ai-docs/code/tokens.md`, "The result", says the set `data` has two files, "the data and the node"; `mark.tokens.json` will also hold the box of a choice, which belongs to no result. `.ai-docs/topics/design/type.md`, row `strong`, says "words to be found inside text", while the token gains the name of what is chosen. **Change:** add both to "Plan". | minor | `.ai-docs/code/tokens.md`, "The result", first bullet; `.ai-docs/topics/design/type.md:94`. The report's "Plan" names only the file rows, "The measures" and "The space" of `tokens.md`, and never `type.md`. | verified | either place named in "Plan" |
>
> - **Runner-up:** the strongest rejected option is choice 2's, `edge.pressed` in `.button:active` now. The README is the only place where a product copies a button. The draft publishes "What is held down, all round" beside a rule that keeps 1 px, so the first person who copies it ships a button that breaks ADR 0142. The author's reason still holds: a submit input has no `::after`, and an outline would replace the focus ring. The README says what is missing, so I raise no finding.
>
> Right as it is:
> - **Values:** all seven names match the approved table and ADRs 0142, 0144 and 0150 in every medium, 3.571 px on A4 included. `mark.choice` lists `wide`, `narrow` and `sheet`.
> - **Descriptions:** the words of the edge, space, mark and strong tokens are those of "The words". The destructive sentence is too.
> - **Patch:** `git apply --check` passes from the root. The generated diff is only the renamed and new properties, the two distances on paper and one line of `roles.md`.
> - **Tests:** with the patch and the generated files, `tokens/` (browser tests included), `docs/` and `cmd/generate` are green. My copy first lacked `monados/docs/benchmarks/boot.md`, which failed one link test; an empty file in its place cured it.
> - **"Five go red on their own":** with the tokens and generated files alone changed, exactly the five named tests fail.
> - **Same drawing:** `same.py` gives "0 of 46 pictures differ" in 22 s. Planted faults are seen: `--edge-disabled=dotted` changes 25 pictures, `--space-read-row=0.2rem` changes 35. I tried `--mark-choice=1.45rem` but got no result, so I do not confirm that one.
> - **No alias for the old names:** right under ADR 0011, since nothing is released.
> - **Scope:** apart from the sentence of choice 3, which is declared, nothing of pieces 2 to 6 is in the draft. Each new or renamed name has its sentence and a wrong use, as asked.
>
> Not rerun: the author's 34 planted faults, the lint, and the two merges with the open branches.
>
> **Count: 6 findings: 0 blocking, 3 important, 3 minor.**
