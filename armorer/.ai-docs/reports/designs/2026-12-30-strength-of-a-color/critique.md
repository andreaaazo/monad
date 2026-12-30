<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the design of the strength of a colour, 2026-12-30

Word for word, but for the paths of the computer: `<repo>` and `<scratch>`. A part of `.ai-docs/reports/designs/2026-12-30-strength-of-a-color.md`.

## Brief

You read the draft of a design for Armorer, the design system in `armorer/` of this repository. Work from `<repo>/armorer`. Read its `CLAUDE.md` first, then the bar.

**The work, whole**
- The design: `<scratch>/draft.md`
- The patch it proposes, for the module `armorer/`: `<scratch>/alpha.patch` (it applies with `patch -p1` inside a copy of `armorer/`)

**The request, as it was given**
"Il pezzo 4 di spazio e forma: la forza di un colore (alpha) in ogni uscita (ADR 0151)", which is piece 4 of the "Plan" of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`: "The strength of a colour, in every output (finding 13, ADR 0151): the reader takes `alpha`, the style sheet writes it in the colour, a view in a member of its own." Its files there: `internal/dtcg/`, `internal/css/`, `internal/views/views.go`, `tokens/armorer.views.schema.json`, `internal/contrast/`, which has to refuse such a colour, and `CHANGELOG.md`, with the line on who reads `hex` alone. Its new tests there: a view is refused when a colour that is not whole has no `alpha`, and when a whole one has it; an `alpha` of 0, 1 or 1.2 is refused. It is internal work: `README.md` and the web page belong to another open work and must not be touched. The veil itself, `color.surface.veil`, is piece 5 of the same plan, and comes later.

**The bar**
- `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`; `README.md`, "Design characteristics";
- the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0151 first, then 0023, 0038, 0135, 0141, 0143, 0006;
- the docs of the paths it changes: `.ai-docs/code/internal/{dtcg,css,views,contrast,roles,ramp}.md`, `.ai-docs/code/docs.md`, `.ai-docs/code/tokens/tests.md`; "An argued choice" of `.ai-docs/README.md` for the form of a choice.

**The question**
Find what is wrong. Each finding with evidence anyone can rerun. Does it do what was asked, no less and no more? Check the claims it makes, the code and the tests of the patch, the lines of docs its plan names and those it leaves out, and what it says of piece 5.

**Rules, by words**
- No `WebFetch`. No test or command longer than two minutes. Nothing written in the working tree, and no git command that changes anything.
- Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, never read `../assets/`.
- To try something, make a new folder under `<scratch>/critic/` and work there alone; do not write in the other folders of that `tmp`, which belong to the author. A clean copy of the module, without its `.ai-docs/reports`, is `<scratch>/base/armorer`: copy it, then apply the patch.
- Run Go tests capped, two at once at the most: `<scratch>/tt.sh <absolute folder of the copy> ./internal/dtcg` (any `go test` arguments after the folder). The Go linters of a copy need the folder `tools/` of the repo beside `armorer/`; `<scratch>/scratch` has one. In a copy, `TestTheRepositoryHoldsNoOtherFont` and `TestReadmeLinksToWhatIsThere` may fail only because the copy has no git repository or no `monados/` beside it.
- In what you write, no path of this computer: say `<repo>` and `<scratch>`.

Answer with your findings, the worst first: for each, blocking, important or minor; what is wrong; the evidence and how to rerun it; what would settle it. Then what you checked and found right, in a few lines, and what you could not check.

## Reply

- **What I was given:** the draft, the patch, the request and the bar. I was not given the output of the 45 planted faults, the renders, or any result the draft calls "tried". The patch file changed while I read it (03:13:54; the draft is from 03:10:03). Finding 2 says what that means.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Conventions:** paths under `armorer/` are of `<repo>`. "Copy" is the clean module with the patch applied, under `<scratch>/critic/`. Tests ran as `tt.sh <copy> <package>`.
- **Verdict by the scale:** no blocking finding, four important, seven minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The patch adds a test that copies a sentence, which a standing decision forbids, and the draft does not say so.** `TestThePageAndTheChangelogNameEachMemberOfAColor` holds the literal "A program that reads `hex` alone draws such a color whole, and hides what is behind it." The rule is "Words get no test of their own", decided on 2026-12-25 by the manager session, delegated by the user. It names six older tests that stay, all by name, and this is a seventh. `views.md` adds: "a new sentence gets none". ADR 0151 asks that the changelog says the line, not that a test holds it. In practice a correct rewording turns the suite red. | important | `.ai-docs/code/tokens/unheld.md`, "Why"; `.ai-docs/code/internal/views.md:83`; the const `alone` in `tokens/views_test.go`. In a copy I reworded the line to "Drawn from `hex` alone, such a colour is whole and hides what is behind it.", which means the same. `./tokens -run 'Page\|Changelog'` then fails on that test alone. **To settle:** drop the sentence and keep the half that compares member names with the schema, which the rule allows. Let a review read the line, and list it in `unheld.md`. Otherwise take the exception to the user. | reproduced | a later decision that allows a new sentence test |
| 2 | **The patch I was first given had three tests that proved nothing, and the draft calls that goal green.** The three new cases of `TestMeasureRefusesEachFaultOfAConstraintByName` name `veil`, but the fixture of `orders_test.go` had no such token. They passed because the path did not exist. The patch on disk now adds the token and they work. The draft is older than that fix, so its figures ("45, and 44 were caught", "five cases" for the contrast) describe another patch. | important | I made `colorsOf` in `internal/contrast/pairs.go` take a colour through `dtcg.WithAlpha` and ran `./internal/contrast`. **First patch:** only the two pair cases fail. **Current patch:** all five fail. The only difference between the two is one line in the fixture of `orders_test.go`. **To settle:** run the planted faults again on the final patch and rewrite the count. Say in the draft that these three passed for the wrong reason at first. | reproduced | a fault run dated after the last change of the patch |
| 3 | **What the draft says of piece 5 leaves out a test that stays green and never reads the veil.** It says the six tests of `tokens/` that skip such a colour now follow, and that piece 5 changes the eight that fail. But `computed()` in `tokens/browser_test.go` also asks for a whole `dtcg.Color`, and `checkRoles` walks `signedRoles()` alone. That table is made of aliases, and the veil has none. So the test that "gives the signed colours in every combination" passes with the veil unread. | important | In a copy with the patch, the veil and its signed value added to `signed()`, I set both alphas of the `:root` line of `tokens/generated/armorer.css` to 0.1. `./tokens -run Browser -count=1` is green. The check of the generated files would catch this hand edit. What stays unproved is that the browser resolves the veil in each theme, section and medium. **To settle:** name `computed` and `checkRoles` in the note on piece 5, or make `computed` write the alpha here. | reproduced | a test that reads `--color-surface-veil` in the browser |
| 4 | **The words of `alpha` in the schema can be read wrongly, and the schema is the contract.** It says: "neither its components nor its hex say it. The two are mixed in sRGB, as a browser does." The nearest "two" are the components and the hex, not the colour and what is behind it. A program may have only this file, and `TestViewsSchemaSaysWhatAColorHolds` fixes the wording. | important | `tokens/armorer.views.schema.json`, `definitions.color.properties.alpha.description`; `views.md`, "The schema": "a reader may have nothing else". **To settle:** for example "The color and what is behind it are mixed in sRGB, as a browser does.", in the schema and in its test. | verified (the text); inferred (the misreading) | a reader who has only the schema and mixes it right |
| 5 | **The plan of the docs misses a line.** `dtcg.md:37` says "Nobody switches on the nine types yet". The number becomes ten, and the claim was already false: `internal/css/values.go` switches on them, and the patch edits that switch and its `nolint`. The plan lists `:11`, `:26`, `:29` and `:90`. The working tree now has an uncommitted fix of this line, which the draft does not mention. | minor | `git show HEAD:armorer/.ai-docs/code/internal/dtcg.md`, line 37; `internal/css/values.go:107`; `git diff` | verified | the line in the plan |
| 6 | **The changelog is left half in line.** The item on the list of the roles still says "what each is for, and its HEX in light, in dark and in Brand". The patch changes what that list can show, and the draft counts the list as one of the three outputs. The opening of `roles.md` does not explain "alpha 0.75" either. | minor | `CHANGELOG.md`, "The list of the roles of colour"; the opening text in `cmd/generate/main.go`. **To settle:** a few words now, or name both as work of piece 5. | verified | - |
| 7 | **"The new test wants a row for each member of a colour" is false.** The test skips `colorSpace` by name, and `docs/program.md` has no row for it. | minor | `if member != "colorSpace" && …` in the new test; draft, choice 3, "Confirmation" | verified | - |
| 8 | **The choices do not have the form the bar asks.** Choices 2 and 3 have no "Why it wins", "Rejected" or "Risks". No matrix says how sure each cell is. The small choices have no options, though one of them, the page and the ink of the sheet being allowed an alpha, accepts a gap. | minor | `.ai-docs/README.md`, "An argued choice" | verified | - |
| 9 | **The draft points to a section that is not there.** Goals says: Questions: "To decide". There is no such heading, though the report must have one. An answer of "none" has to be written. | minor | `/progetta`, "Report", item 13; the headings of the draft | verified | - |
| 10 | **The level is argued on one half of the rule.** "Full" also covers "a published token or component interface added", and "In doubt, the higher". ADR 0151 calls the views a published interface, and this adds a member to it. The draft answers only on the door. That may be enough, since nothing is released and the ADR took the choice, but it should answer this clause. | minor | `.ai-docs/critique.md`, "The level of a run"; ADR 0151, "Context" | inferred | a line that says why a member of the views is not such an interface |
| 11 | **The type does not hold its own promise.** `Translucent` is "a color that lets what is behind it through", yet `WithAlpha` returns one with alpha 1 for a whole colour. The writers take any alpha: `colored` in `internal/views` writes 0 and 1.2, which the schema refuses, and drops 1 without a word. Only the reader protects them today. | minor | A trial test in a copy calls `colored` with 0, 1 and 1.2: it gives 0, no member, and 1.2, with no error. **To settle:** return the colour and its alpha apart, or one line in the doc that says the reader alone guards the range. | reproduced | a writer that refuses it |

**Runner-up: a field `Alpha` on `Color`, where 0 means whole.**
- It needs no second type, no function whose result contradicts its type (finding 11), and no change to the tests that skip what is not a `Color`: they would see the veil by themselves. The chosen type moves the silence from the code to the tests, and finding 3 is one more case of it.
- It still loses on the first driver. A contrast would be measured on the veil and pass, and an output that forgets the field paints it whole. I agree with the choice, but its cost is a little larger than "six tests".

**Right as it is**
- **Scope:** the five places of the request are covered. `roles` and `ramp` are justified additions, and `README.md` is untouched. Nothing of the veil is in the patch.
- **The request's refusals:** an `alpha` of 0, 1 and 1.2 is refused by the schema, and in the reader 0, 1 and values just past both edges, each with a test. The literal file of `internal/views` holds the member present on the translucent colour and absent on the whole ones.
- **No generated file changes:** I derived the five files of `tokens/generated/` from the patched copy, and each is the same byte for byte. I did not derive `results/generated/texts.md`.
- **The type stops who does not know it:** the contrast refuses it by name, in pairs and in gaps, on the current patch.
- **The veil laid over the patch:** the style sheet has the form of ADR 0151. There are 30 `alpha` in the views, with the HEX of the page, and the row of the list is as described. Exactly the eight tests the draft names fail, beside `TestReadmeLinksToWhatIsThere`, which the copy explains.
- **The six tests:** with their old text and the veil in, none of the six turns red, as the draft says.
- **The numbers:** 143 lines in 23 files, 25 files in the patch, and six rows of the official suite are right. The sRGB mix of the light veil over ink and the linear one, `#D6D4D7`, agree with my own calculation, within the rounding of a byte.
- **The other doc lines** named in the plan are at the numbers it gives.
- **The tests of the module on the current patch:** green, but for three that need the repository around the copy: `TestTheRepositoryHoldsNoOtherFont`, `TestEachFamilyHasItsLicense` (no `REUSE.toml` there) and `TestReadmeLinksToWhatIsThere`.

**Not checked**
- The Go linters, and the claim of 0 issues.
- The 45 planted faults, beyond the one of finding 2.
- The drawings in Qt and in the pinned browser (`#BCBABE`, `#BBBABD`).
- The texts of CSS Color 4 and of the DTCG Color module, at their origin.
- The Figma file.
- The trial over the open work on the web page.
- The rejected options of choice 1 (Lc 58.9, 18 failing tests), which I did not build.
