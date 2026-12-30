<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the strength of a colour, 2026-12-30

Word for word, but for the paths of the computer: `<repo>` and `<scratch>`. A part of `.ai-docs/reports/reviews/2026-12-30-implementation-strength-of-a-color.md`.

## Brief

You read a change of Armorer, the design system in `armorer/` of this repository, before it is committed. Work from `<repo>/armorer`. Read its `CLAUDE.md` first, then the bar.

**The work, whole**
- The change stands in the working tree, not committed: `git diff` there, or `<scratch>/final/change.patch`. It is code, tests, the schema of the views, `CHANGELOG.md`, `docs/program.md` and the docs in `.ai-docs/code/`. No generated file changes.
- What was agreed: the design `.ai-docs/reports/designs/2026-12-30-strength-of-a-color.md`, its "Plan", increment 1, which is the only one. Its patch, `source/alpha.patch` beside it, is what the change started from; `diff` of the two shows what is new since.

**What was asked of the change**
The strength of a colour (`alpha`) in every output (ADR 0151): the reader takes it, the style sheet writes it in the colour, a view in a member of its own, the list of the roles in its cell; who has no form for it refuses such a colour by name. "The plan as it is." It is internal work: `README.md` and the web page belong to another open work and must not be touched. The veil itself, `color.surface.veil`, is the next piece, and is not here.

**The bar**
- `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`; `README.md`, "Design characteristics";
- the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0151 first, then 0023, 0038, 0135, 0141, 0143, 0006;
- the docs of the paths it changes, in `.ai-docs/code/`: `internal/{dtcg,css,views,contrast,roles,ramp}.md`, `docs.md`, `tokens/tests.md`, `tokens/unheld.md`. Read the doc of each path first, write what it says the change does, then find where the code does otherwise.

**The question**
Find what is wrong. Each finding with evidence anyone can rerun. Does it do what was agreed, no less and no more? Read every new line of the docs against the code; look for a line of the docs, of the changelog or of a schema that the change makes false and does not touch; and for a value, a condition or a message of the code that no test holds.

**Rules, by words**
- No `WebFetch`. No test or command longer than two minutes. Nothing written in the working tree, and no git command that changes anything.
- Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, never read `../assets/`.
- To try something, make a new folder under `<scratch>/critic2/` and work there alone; do not write in the other folders of that `tmp`, which belong to the author. Copy the module, without its `.ai-docs/reports`, to have the change in it.
- Run Go tests capped, two at once at the most: `<scratch>/tt.sh <absolute folder of the copy> ./internal/dtcg` (any `go test` arguments after the folder). In a copy, `TestTheRepositoryHoldsNoOtherFont` and `TestReadmeLinksToWhatIsThere` may fail only because the copy has no git repository or no `monados/` beside it.
- In what you write, no path of this computer: say `<repo>` and `<scratch>`.

Answer with your findings, the worst first: for each, blocking, important or minor; what is wrong; the evidence and how to rerun it; what would settle it. Then what you checked and found right, in a few lines, and what you could not check.

## Reply

- **What I was given:** the uncommitted change, its design and starting patch, the critique of that design, and the bar. I was not given the author's results or fault runs as evidence. I saw their file names in `tmp` and did not open them.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Conventions:** paths are under `<repo>/armorer`. "Copy" is a copy of it in `<scratch>/critic2/`. Tests ran as `<scratch>/tt.sh <copy> <package>`.
- **One slip of mine:** my first diff command wrote a scratch file, `/tmp/x.patch`, outside the folder you allow. I checked that my command had created it, then removed it. I wrote nothing in the working tree.
- **Verdict by the scale:** ready with fixes. No blocking finding, one important, five minor. The code does what was agreed; I found no wrong behaviour in it.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **No test holds the precision of the `alpha` that a view writes.** The only alpha in the fixture of `internal/views` is 0.75. A writer that cuts it to hundredths passes. The style sheet (`0.5500001`, `0.0000001`) and the list of the roles (`0.0000001`, changed since the starting patch) are both held to small digits. The views, the published contract, are not. An alpha of 0.755 would leave as 0.75 in silence. The code is right today, so this is important only by the letter of the scale ("a test missing at the level that would catch it"). | important | In a copy, in `colored` of `internal/views/views.go`, replace `form.Alpha = &exact.Alpha` with `rounded := float64(int(exact.Alpha*100)) / 100; form.Alpha = &rounded`. `./internal/views -count=1` is `ok`. **To settle:** give `a.veil` in `internal/views/views_test.go` an alpha with more digits, in the fixture and in the literal. | reproduced | a test of `internal/views` that fails on that edit |
| 2 | **A line of `dtcg.md` becomes false and is not touched.** "Of its 147 invalid fixtures 72 end on their own fault and 75 on a feature outside the subset." `color-curly-brace-in-subvalue.json` moves from `Unsupported` to `MemberType`, so the numbers are now 73 and 74. The 25 accepted valid ones do not change. | minor | `.ai-docs/code/internal/dtcg.md:215-216`. `/usr/bin/python3 -I <scratch>/critic2/count.py` counts the rows of `dtcg-2025.10.expected.json`: HEAD gives 72 and 75, the change gives 73 and 74. **To settle:** write the two new numbers. | reproduced | another count of the same file |
| 3 | **The new test of the changelog misses a member that leaves the list, and two docs describe the test wrongly.** The item now says `hex` twice: once as a member, once in "A program that reads `hex` alone". The test removes duplicates, so the first can go. This is the checklist's case "what is added can make it pass". Also, `views.md` says a test holds the names of the members "and nothing else of it", and `docs.md` says the changelog "names those members and no other". The test also requires two paths and `views`, `input` and `tokens`. | minor | In a copy, change "`components` in OKLCH and its `hex`; and, where" to "… and its code; and, where" in `CHANGELOG.md:107`. `./tokens -run 'Changelog\|Page\|Views'` is `ok`. The test is `TestThePageAndTheChangelogNameEachMemberOfAColor`; the docs are `.ai-docs/code/internal/views.md:97-98` and `.ai-docs/code/docs.md:46-48`. **To settle:** compare without `Compact`, with `hex` twice in the wanted list, as `TestChangelogNamesEachMemberOfAStyle` compares its own. Then correct the two sentences. | reproduced | the test red on that edit |
| 4 | **The new sentence of `tests.md` on the browser is half wrong.** It says a role "that is no alias, or whose colour has an `alpha`, is not read here". A role left out of `signedRoles()` is indeed not read. One that is in it and has an alpha is read, and fails: `computed` gives "…, which is no color", which never equals what the browser says. Whoever adds the veil would expect silence where there is a red test, and would look for the cause in the wrong place. | minor | `.ai-docs/code/tokens/tests.md:198-199`; `checkRoles` at `tokens/browser_test.go:192`, `computed` at `:593`. In a copy, `computed(dtcg.Translucent{…, Alpha: 0.5})` returns `{Color:{Lightness:0.5 Chroma:0 Hue:0} Alpha:0.5}, which is no color`. **To settle:** say that a role that is no alias is not read, and that one with an alpha is refused until `computed` can write it. | reproduced for `computed`; verified by reading for `checkRoles` | a run where such a role in `signedRoles()` stays green |
| 5 | **Two statements of `CHANGELOG.md` are held by no test and are not on the list of what no test holds.** They are "No colour has one yet" and the `alpha` in the item on the list of the roles. The first becomes false with the next piece, with nothing red to say so. The design does not name it among what that piece changes. | minor | In a copy, write "Every colour has one." and take out ", with the `alpha` of a colour that has one". `./tokens ./docs -run 'Changelog\|Page\|Views\|Roles\|List'` is `ok`. `.ai-docs/code/tokens/unheld.md:39-40` lists only what `alpha` means and the reader of `hex` alone. **To settle:** add both to that entry, or drop "No colour has one yet". | reproduced | a test that reads either |
| 6 | **For an alpha of 0 or 1 the refusal does not follow the contract of `Error`.** Its doc comment says of `Detail`: "for Unsupported, the name of the feature". `dtcg.md` says the same of the list where this case was added. Here `Detail` is the number as written, and the feature stands in `Path`. The message is still clear: `dtcg: Unsupported in base.json at red.alpha: 1`. Only the two texts are inexact. | minor | `internal/dtcg/error.go:43-46`; `readAlpha` in `internal/dtcg/color.go`; `.ai-docs/code/internal/dtcg.md:103-105`. **To settle:** one clause in each text, or `alpha 1` as the detail. | reproduced | a reading of "name of the feature" that covers `1` |

**Runner-up: a field `Alpha` on `Color`, where 0 means whole.** It needs no second type, and no test that skips what is not a `Color` would have had to change. Finding 4 is one more cost of the chosen type. It still loses on the first driver: a contrast measured on such a colour would pass in silence. The chosen type is right.

**Right as it is**
- **Scope:** the change is the agreed patch plus the planned docs. Since that patch, only two things changed outside `.ai-docs/`: the alpha in the roles fixture, and the changelog test, which now compares the whole list of names. `README.md` is untouched, and no veil is here.
- **Generated files:** I derived all six again from the copy, `results/generated/texts.md` too. Each is the same byte for byte.
- **Tests:** `internal/{dtcg,css,views,roles,contrast,ramp}` and `docs` are green. `tokens` fails only on `TestReadmeLinksToWhatIsThere`, for the missing `monados/`, as you said it may.
- **The reader:** it refuses 0, 1, `-0`, `1e-400` and `0.99999999999999999999`. The tests cover values just past both edges, `null`, texts, an alias and a `$ref`.
- **Faults I planted that a test caught:**
  - the style sheet comparing two colours without their alpha;
  - a translucent ink accepted, in `css` and in `views`;
  - each end of the schema made inclusive;
  - the row of `docs/program.md` reworded.
- **Contrast and ramp:** both ask for a whole `Color`, so they refuse a translucent one by name. The gaps fixture does hold a `veil`, so its three new cases are real.
- **ADR 0151:** the member is there only when the colour is not whole, `hex` keeps six figures, both ends are in the schema, and the changelog has the line on who reads `hex` alone.
- **Words of the schema:** turning "in sRGB" into "in linear light" passes every test, but `unheld.md` already lists what `alpha` means there. That is accepted, not a finding.
- **The other changed docs:** `contrast.md`, `css.md`, `ramp.md`, `roles.md` and the rest of `dtcg.md` agree with the code.

**Not checked**
- The Go linters, `task check` and `task test:unit` in the repository itself.
- The author's planted faults and `veil.py`, which I did not run again. So I did not verify which tests fail once the veil is laid over the change.
- The mix in sRGB as drawn by the browser and by Qt, and the texts of DTCG and CSS Color 4 at their origin.
- The Figma file, and how the change fits the open work on the web page.
