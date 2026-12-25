<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the full palette, increment 2, word for word

The brief and the reply of the critic. The verdicts are in the report beside this folder. `<worktree>` is the worktree of the work, `<scratch>` the scratch folder of this increment, `<mise>` where the pinned tools are.

## Brief

> You are the independent critic of one change of Armorer, the design system in `armorer/` of the monad repository. Find what is wrong. Each finding with evidence anyone can rerun.
>
> ## The work
> A scratch clone with the change as its last commit: `<scratch>/critic`. Read it with `git show --stat HEAD` and `git diff HEAD~1 HEAD` there; the project is its folder `armorer/`. The change without the generated file and the reports is also in `<scratch>/change.diff`. A licence file for the image `palette.png` was added after the clone was made: do not report it as missing.
>
> What was asked: the second increment ("the ten families") of the design `armorer/.ai-docs/reports/designs/2026-12-25-full-palette.md` (its sections Goals, Choices, Tests, Plan), under ADR 0130. Its diff as designed is in `source/increments/2-families.diff` beside that report. The change was laid over a newer main, so `CHANGELOG.md` was written again by hand. Two things were asked beside the design: the corrected words of the filled Delete in the two themes, and one image for the user with the ten families in light and in dark beside the eight colours of before (`armorer/.ai-docs/reports/reviews/2026-12-25-implementation-full-palette-2/palette.png`, drawn by `source/plate.py` beside it), with no new page in the product. The report of the implementation is not written yet: its absence is no finding.
>
> ## What to check first
> `armorer/CHANGELOG.md`: the entry on the primitives as it was before ("The primitives under the roles, which no product reads: the brand colours, the chromatic steps, and the neutral steps …") must be gone, exactly one entry on the primitives must stay, and every entry of other works (compare with HEAD~1) must still be there, word for word. Then whether each sentence of the new entries is true of the data.
>
> ## Then
> - The fidelity of the docs: read the doc of each path first (`armorer/.ai-docs/code/tokens.md`, `code/tokens/rules.md`, `code/tokens/tests.md`, `code/cmd.md`, `code/scripts.md`, `code/internal/dtcg.md`, `code/internal/ramp.md`, `overview.md`, `topics/design.md`, `topics/colour.md`, `CLAUDE.md` with `AGENTS.md`), write what it says the change does, then find where the code does otherwise. Search the whole of `armorer/` (outside `.ai-docs/reports/`) for a sentence that this change makes false and that nobody touched, ADRs and code comments included.
> - The code: `cmd/generate/main.go`, `internal/dtcg/`, `scripts/generate`, `tokens/rules/chromatic.json` and its schema, `tokens/armorer.resolver.json`.
> - The tests: which value, condition, message or list of the change could be altered alone with every test green? Which test cannot fail? Is there a fault that a test removed by this change caught and that nothing catches now?
> - Whether the ten families, 133 steps and the eight steps of before are what ADR 0130 and the design say, with the same names and values as before the change.
> - The image: look at it, and check what it says against the data.
>
> ## The bar
> `armorer/.ai-docs/principles.md`, `armorer/.claude/skills/revisiona/checklist.md`, `armorer/CLAUDE.md`, the ADRs in force under `armorer/.ai-docs/decisions/` (0130 first, then 0024, 0009, 0080, 0092, 0120). The gravity of each finding by "Scale of gravity" of the checklist.
>
> ## Rules
> - No `WebFetch`, nothing from the web, no long test, nothing written in any working tree but your own copies: make copies only under `<scratch>/critic-work/`. Never read `armorer/../assets/`. Never `mise trust`, never raise privileges, never stop a process you did not start, no bare `git stash`.
> - The machine is shared and loaded. Go is `<mise>/installs/go/1.27.5/bin/go`: put that folder first in PATH and set `GOFLAGS= GOENV=off GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=2`. Every run of the tests, every fault and every trial that might not end starts with this cage, command by command: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, for `go test` also `-timeout 60s`; exit 137 or 124 means a fault that was seen, never a trial to repeat. At most two processes at once. The whole of `./tokens` is slow (over 10 s): use `-run` with the names you need, and `-skip Browser`.
> - `python3` in the copies is `/usr/bin/python3`.
>
> ## Your answer
> Numbered findings, gravest first: gravity, how sure (verified, reproduced, inferred), path and line, what is wrong, the command that shows it with its output, and the fix you propose. Then what you checked and found right, in a few lines, and what you did not check. Do not pad: a finding needs a consequence.

A lost login stopped the critic before its reply. It went on from where it was, with this message:

> A lost login stopped your run before its reply; it works again. Go on from where you were, on the same brief and the same copies, without repeating the trials you had finished, and give the whole reply. The work to read is still the clone you have. One edit came after it: the description of the task `generate` in `armorer/Taskfile.yml` ends "the style sheet and the views", since the line passed 80 characters. The same cage and the same limit of two processes hold.

## Reply

> - Given: the clone with the change as its last commit (`6f4d13b3` over `703e910d`), the design, ADR 0130, the bar and the image. Not given: the report of the implementation. The later edit of `armorer/Taskfile.yml` (its last words are now "the style sheet and the views") is known only from the message, not read.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
>
> No blocking finding. Two important, both in the tests and both reproduced; two minor.
>
> All paths are under `<scratch>/critic/armorer/`. The trials ran in `<scratch>/critic-work/c1`, now restored.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **`TestThreeFamiliesHaveTheHueOfABrandColor` cannot fail when a family is gone or renamed. The version in the design could.** The loop skips every path that does not start with `59.`, `274.` or `299.`, so with no such step it compares nothing and passes. | important | `tokens/chromatic_test.go:77-99`; trials A, C and D below | reproduced | a test that goes red on trial A |
> | 2 | **The `^` and the `$` of all four patterns of the new schema can go, one at a time, with every schema test green.** | important | `tokens/rules/chromatic.schema.json` (`from`, `group`, `to`, `description`); `tokens/chromatic_test.go:182-248`; trial below | reproduced | a schema test that fails on one of the eight edits |
> | 3 | The new changelog entry says each family is "in the same thirteen steps". Red has 15 and slate has 14. Three of the eight steps that "keep their names" (`27.42`, `27.47`, `274.72`) are not among those thirteen. A reader counts 130 steps where the file and the image have 133. | minor | `CHANGELOG.md:78-81`; `tokens/generated/chromatic.tokens.json`: 10 families, 133 steps | verified | — |
> | 4 | Lines rewrapped badly by this change: `topics/design.md` has "resolver that" alone on a line, and a line much longer than its neighbours ("decisions, generation, … every pair on"). `code/tokens/tests.md` has "the file passes, each" cut short. | minor | `.ai-docs/topics/design.md`, "Engine" and "The source"; `.ai-docs/code/tokens/tests.md`, the item on `schema_test.go` | verified | — |
>
> ## 1. The test of the three hues passes on nothing
>
> The design read `tokens["primitive.chromatic."+family+".45"]` through `colorOf`, which needs that token to exist. The implementation widened the check to every step and lost that guarantee. To see it, compare the `chromatic_test.go` part of `.ai-docs/reports/designs/2026-12-25-full-palette/source/increments/2-families.diff` with the committed file.
>
> - **Trial A.** Copper moves with its signed row, then all four files are generated again:
>   - `sed -i 's/"hue": 58.81/"hue": 61.2/' tokens/rules/chromatic.json`
>   - `sed -i 's/"59": {hue: 58.81, chromas/"61": {hue: 61.2, chromas/' tokens/chromatic_test.go`
>   - `go test ./cmd/... ./internal/... ./tokens -skip Browser`: nothing fails.
>   - Every step still says "Copper, the hue of Resonance Ember", which is now false.
> - **Trial C.** The same with violet, 298.81 to 301.2 and `299` to `301`: nothing fails.
> - **Trial D.** Trial C, and `color.state.info` in dark takes `{primitive.chromatic.301.94}`.
>   - `TestThreeFamiliesHaveTheHueOfABrandColor` passes, and so does `TestNoRoleTakesAHueOfTheArtwork`: its ban by name looks for `299`, and the step has too little chroma for its ban by hue.
>   - Only the list in `TestRolesTakeTheListedStepsOfTheFamilies` fails, and the docs tell the author of a new role to extend that list in the same change.
>   - Control: on the untouched rule, the same role on `299.94` does fail `TestNoRoleTakesAHueOfTheArtwork`.
>
> **What breaks:** ADR 0130 lists both tests under "Confirmation", and says a test refuses copper and violet by name. After a move of over half a degree, both rules are lost in silence. `source/faults.py` misses it because its faults (58.9 and 273.9) keep the rounded name.
>
> **Fix:** count the steps found for each of the three families, and fail when there are fewer than thirteen. That one check also protects the names in `isOfTheArtwork`. Add trials A and C to `faults.py`.
>
> ## 2. The patterns of the schema are not held at their ends
>
> I removed one anchor at a time, then ran `go test ./tokens -run 'Schema|SignedOnes' -skip Browser`:
>
> ```
> chromatic from         without ^ : ok     without $ : ok
> chromatic group        without ^ : ok     without $ : ok
> chromatic to           without ^ : ok     without $ : ok
> chromatic description  without ^ : ok     without $ : ok
> neutral   group        without ^ : FAIL group_inside_a_role
> neutral   group        without $ : FAIL group_ends_in_a_dot
> ```
>
> - `tokens/neutral_test.go:53-66` has the cases "inside a role" and "ends in a dot" for each path. The new list left them out.
> - **What breaks:** without `$`, the description "Red. At 27 degrees, 5%." is accepted. That is a measure in the words, which the schema exists to refuse, and `code/tokens/tests.md` says "the schema holds the form". The design's "each keyword taken out: 91 planted, 91 caught" deletes whole keywords, so it cannot see this.
> - **Fix:** add eight cases.
>   - For each of `from`, `group` and `to`: `color.primitive.…` and a trailing dot.
>   - For `description`: "the Red." and "Red. At 27".
>
> ## 3. Proposed words for the changelog
>
> "…each in the same thirteen steps from dark to light, with three more that a role already took: two of red and one of slate."
>
> ## Runner-up
>
> The strongest case for the option not chosen is to make only the steps that a role takes. It serves every page of today with 8 steps, not 133 and 1,492 generated lines. The user's wish for a rich palette decides against it, and ADR 0130 says so openly. I do not reopen it.
>
> ## Right as it is
>
> - **Changelog:** the old entry on the primitives is gone and exactly one stays. The diff with `HEAD~1` touches only that entry, the new entry on the families and the new one on Delete, so every other entry is word for word. Apart from finding 3, I found no false sentence in the new entries.
> - **The eight steps:** same names and same values as before. The families, hues, peaks and thirteen lightnesses are those of ADR 0130.
> - **No page changes:** `armorer.css` and `armorer.views.json` have the same SHA-256 before and after, `b23bcc8b…` and `66e2d02d…`, as the design says. All four generated files match what the command prints.
> - **Claims of ADR 0130:** the most vivid step has 70.7% of the chroma of Signal Violet, under 75%. Copper and amber are under 0.04 at 13 of 13 steps, azure and slate at 11 of 13.
> - **Fidelity to the design:** code, rule, schema, resolver, themes, script and changelog are the same as the designed diff. Only three test files differ. Two of those edits are stronger than the design (`main_test.go`, `declared_test.go`); the third is finding 1.
> - **Removed test:** the two faults that `TestChromaticStepsKeepToTheBrand` caught are still covered: the strong step by `TestSignalVioletIsTheOnlyStrongColor`, the line of structure by the hue test. Finding 1 does not reopen the second, since a role names `274.72`.
> - **A sixth brand colour by hand,** with its signed row, is refused by `TestBrandColorsServeOnlyTheRolesTheirCardsName`.
> - **Docs:** I read the diffs of the docs of the paths, `ramp.md` and `cmd.md` whole, and searched for sentences made false. I found none beyond finding 4. The lines of ADR 0024 that no longer hold are named and overruled by ADR 0130. `AGENTS.md` and `CLAUDE.md` are the same.
> - **Delete:** its words are the same in both themes and agree with ADRs 0092 and 0130 and with `topics/colour.md`.
> - **Image:** the read-back of `plate.py`, run on the committed PNG without drawing it again, gives 282 colours and 0 wrong. The counts, the eight outlined colours, the three steps off the grid and the sentences agree with the data.
> - **Tests:** all pass with the browser left out.
>
> ## Not checked
>
> - The browser test, `task check`, the linter, the formatters and the licence check: mise does not trust the copy, and I did not trust it.
> - `scripts/generate` as a script, and the time of 0.6 to 1.0 s that `scripts.md` gives.
> - `faults.py`: read, not run. The image was not drawn again with the browser.
> - The Figma file, and the merges with other works.
