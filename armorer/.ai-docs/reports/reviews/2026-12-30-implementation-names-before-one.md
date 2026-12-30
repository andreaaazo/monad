<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of names-before-one, 2026-12-30

- Skill: /implementa
- Commits, over `d772c9ad`: `f6a2d952` (the distance, the parts to copy and the words), `fc10f7ba` (the members of a result), and `test(armorer): hold the renamed distances and members`, which holds this report.
- Answers: `.ai-docs/reports/reviews/2026-12-30-published-names.md`, findings 7, 11, 12, 13 and 14.

## Agreed

By the session `manager-sessioni-claude`, on the user's delegation, on 2026-12-30: findings 7, 11, 12, 13 and 14, each name changed everywhere at once, with no alias and one line in `CHANGELOG.md`, and nothing changed in what is seen.

**Finding 8 stays out, with the words of the group `edge` that go with it.** `edge.gap` came with ADR 0092, which the user decided; ADR 0142, which supersedes it, says only what the name is for. The review lists it among what the manager session decided ("To decide" 4, and its table), and is closed, so the correction is here: the name is the user's. It goes in their table, with the advice of the review: change it to `edge.focus-gap`, since the name does not say "focus".

Out too: 4, 5, 6, 9 and 10, names that the user signed; 15, which goes with the increment of the measures; 1, 2 and 3, each a design first.

Level: full, that of the review whose findings it fixes. A published name is renamed.

## Points

All are two-way doors until 1.0.0: nothing is released, and the way back is a revert.

| # | Point | Where | Held by |
| --- | --- | --- | --- |
| 7 | Done. `space.within-small` is `space.within-control`, and says "From the edge of a control to its words, take space.within." | `tokens/space.tokens.json`, the three media, the style sheet, `docs/space.md`, `docs/web.md` | `TestRoleNamesFollowTheGrammar`, `TestDistancesAreCountedInLines`, `TestTokensAreTheSignedOnes`, `TestTheDistanceOfAControlSendsToTheOneOfItsEdge` |
| 11 | Done. `words.direction`; `long` and `short` in each of the `marks` | `results/result.schema.json`, `results/monados.json`, `internal/result/`, `internal/register/`, `docs/results.md` | the tests of the schema and of the reader; three refused cases, one for each old name |
| 12 | Done. `--white-before` in the three pages to copy | `docs/slide.html`, `docs/cover.html`, `docs/slide.md` | `TestTheSlideTakesItsMeasuresFromTheTokens`, `TestACanvasTakesItsMeasuresFromTheTokens`, `TestThePageOfASlideNamesWhatACopySets`, `TestThePageOfASlideSaysWhichWhiteMovesItsClaim` |
| 13 | Done. `.highlighted`, and which classes are the reader's own; `.claim` | `docs/web.md`, the page of the browser tests | `TestTheWebPageSaysWhichClassesOfForcedColorsAreYours`, `TestThePageToCopyRulesTheClassesItWears`, `TestTheWebPageSaysWhichBoxIsAsTallAsItsRow` |
| 14 | Done, all five: `$root`, the seam, "four lines or more", the groups `mark` and `target`, a build that writes a face | `docs/colour.md`, `docs/program.md`, `docs/space.md`, five files of tokens, `README.md`, `docs/web.md` | `TestThePageOfColorSaysWhichNamesEndInRoot`, `TestThePageOfSpaceSaysWhatTheSeamIs`, `TestThePageOfTypeChoosesAClaimByTheLinesOfItsProof`, `TestTheGroupOfTheMarksNamesEachOfThem`, `TestReadmeNamesTheMarksOfACanvas`. The words of `target` and of the build are named in `.ai-docs/code/tokens/unheld.md` |

ADR 0161 records 7 and 11, decided by the manager session on the user's delegation; the user confirms the names before 1.0.0.

**Two faults of this work, that its tests found.** With `full` renamed `long`, the reader took a mark for the end of a sentence and refused "Dec."; and the conditions at the top of the schema still asked for `words`. Both are fixed in `fc10f7ba`.

### The proof of the tests

- **The new tests over the old sources fail,** each for the reason it names: 23 in `tokens/` and `docs/` for the first commit, 17 in `internal/` and `cmd/` for the second. In `results/` they do not build there, since the old type has no `Long`: each one was seen to fail on a change made alone.
- One of mine passed on the old sources, with nothing to read: `TestTheDistanceOfAControlSendsToTheOneOfItsEdge`. It now asks for the token first, and fails there.
- `TestThePageOfSpaceCountsEachDistanceInLines` passes on both: it was only taught the words "the half".
- **The other way round,** a script listed each change from the diff, and made it alone: back to the old, and to a near name.

| Changes | Made | A test fails | None does |
| --- | --- | --- | --- |
| of the first commit | 158 | 106 | 52 |
| of the second, without the schema | 40 | 32 | 8 |
| of the schema of a result | 35 | 33 | 2 |
| near ones that still build, written by hand: `Direction` for `Ways`, `long` for `short`, the parts of the pattern of what ends a sentence | 24 | 23 | 1 |

The third commit closes ten of the first row, counted there as failing. What no test sees:

- 42 are words of `CHANGELOG.md`: a path, a class, a member, or a name that exists in the place of another. `.ai-docs/code/tokens/unheld.md` names them.
- 6 are the use of `--white-before` in the `h1` of the slide and of the cover: only the pictures show it, `TestTheSlideIsDrawnAsItsPicture` and `TestACanvasIsDrawnAsItsPicture`, which were not run on these.
- 2 are a property of the generated style sheet: `task generate:check` compares the file.
- 6 are words of `README.md`, `docs/space.md`, `docs/web.md` and of the group `target`; 1 is which of two lists a refusal quotes first. The notes name them.
- 5 change nothing: a constant that nobody uses, a reason written twice in a pattern, a line end, and the old block put back beside the new in two conditions of the schema.
- 1 is a field with the old name beside the new in the reader. The third commit holds it: the three refused cases were seen to fail on it.

Not made: the changes of `results/monados.json` but one, since its 23 measures repeat the same lines; 17 more words of `CHANGELOG.md`; and a name of the code changed to one that does not exist, which does not build.

## Mutation trial

One subagent, in its own copy at `fc10f7ba`, with the tests that open no browser: 6 faults, of which 1 failed a test and 5 did not. The third commit holds 4 of the 5.

| # | Fault | Result |
| --- | --- | --- |
| M1 | `docs/slide.md:117` says to set `--above-a-line` for the white before the first letter | Survived. Held now by `TestThePageOfASlideSaysWhichWhiteMovesItsClaim`: the property is the one that the `h1` takes |
| M2 | `docs/web.md:456` gives `container-type: size` to `.result` | Survived. Held now by `TestTheWebPageSaysWhichBoxIsAsTallAsItsRow` |
| M3 | `docs/cover.html:28`: `--white-before: 9px`, for 7 | **Stays.** The value is not of this change. `TestACanvasIsDrawnAsItsPicture` compares each point of the cover, in the job of the unit tests; that it fails on this one was read, and not run |
| M4 | the pattern of what ends a sentence takes one figure, `conditions/\d` | Survived. Held now by a refused case with eleven conditions, the last with a full stop |
| M5 | a refusal quotes `direction` twice, and never the `ways` that are wrong | Survived, and older than this change. Held now by `TestReaderRefusesByName`: each word that the case wrote is quoted |
| M6 | the `ways` of a measure of `results/monados.json`, "short" and "long" for a rate | Failed six tests of `results/` |

M1, M2, M4 and M5 were made again and seen to fail. After that the lint asked to split two of these checks: those of M2 and M5 moved into functions of their own, and the pattern of M1 lost its last word. In that last form they pass, and their failure was not seen again.

## Surface

None: no program, port or right changes.

## Rollout

- It reaches its users with the push to the default branch: no version is published. A page that already copied `--space-within-small` loses that gap with no error, and a result with an old member is refused at its place. `CHANGELOG.md` gives each new name.
- After it, the owner looks at the job of the unit tests of Armorer, which draws the pages in the pinned browser.
- The signal to go back: a picture that differs, or a result of the repository that is refused.

## Checks

- On the final tree: `task lint` of Armorer, no issue; the tests that open no browser of `tokens/`, `docs/`, `results/`, `internal/result/`, `internal/register/` and `cmd/`, all green; the generated files in line; the titles and the history of the commits; the numbers of the ADRs; `CLAUDE.md` equal to `AGENTS.md`.
- Each of the first two commits alone, before their last fixup, which touched two tests: every test of Armorer green, those in the browser too.
- **Left to the manager session, on what it pushes, and to CI:** `task check` and `task test:unit` whole, so the tests in the browser on the third commit.

## Verified

- **The generated text is the same, but for the names.** With those alone replaced in the old files, the style sheet, the page to copy of `docs/web.md`, `docs/slide.html` and `docs/cover.html` are equal to the new ones byte for byte. `tokens/generated/armorer.views.json`, `tokens/generated/roles.md`, `results/generated/texts.md` and the three pictures did not change. The values of the tokens did not either.
- **The old and the new reader agree** on the same 17,521 results, with their names mapped back: 0 differ in the verdict, the refusal, the sentences or the pieces of the five media.
- The file of the brand in Figma was looked at in this run, read-only: nothing seen there concerns these names.
- **Not done: the comparison of the pixels of the pages before and after.** It was stopped at a permission. A first run is not counted: its forced colours did not hold, and four PDFs differed in their bytes, for a reason not looked for.
- **Not verified:** the newest releases of `next/font` and of fontaine. Their code was read at the versions under "Sources".

## Way back

Revert the three commits, the newest first. After 1.0.0 there is none without an alias (finding 1 of the review).

## Independent critique

- Level: full, so no critic was launched here: those of `/revisiona` judge. ADR 0161 says `PENDING`.
- Subagents: 1, the mutation trial: 246,439 tokens, 10.1 minutes.

## Sources

- `.ai-docs/reports/reviews/2026-12-30-published-names.md`, at `689661c6`; ADRs 0011, 0092, 0116, 0118, 0142, 0143 and 0150.
- `next/font`, Next.js v16.0.0, `postcss-next-font.ts` and `font-utils.ts`; fontaine v0.6.0, `src/css.ts`: both write an `@font-face` for a substitute. Read on 2026-12-30.
