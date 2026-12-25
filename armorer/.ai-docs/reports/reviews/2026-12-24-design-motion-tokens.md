<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of motion tokens, 2026-12-24

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-24-motion-tokens.md`
- Commit: the design at `dbf3f7bb`, then `781bd913`, with the default branch at `dc3158de` merged in, where the writer of lengths and lines (#274) is.
- **The author of the design and the writer of this review are the same session.** So the judgment rests on two critics that started with an empty context. The findings of the author were written and committed before their replies (`effb4abb`).

Words used here. *The draft*: `source/motion-tokens.diff` of the design. *The fixes*: `source/fixes.diff` of the folder beside this report, laid over the draft. *A view*: one choice of theme, context, medium and motion. *The guard*: `leaveOutChoice`, which stops the generator when a view it leaves out differs from the one it keeps. *Seen*, of a fault: a test fails.

## Verdict

- **Ready with fixes.** No finding is blocking, and no critic brought evidence against the four decisions of the design. Six findings are important; the fix of each is written and tried.
- The values, the order and the guard hold. What was weak is the tests of the promises, the words that tell a reader what to do, and the text on how this work meets the type.
- Figma, read again on 2026-12-25 for what concerns the motion: no difference from the docs ("Sources"). The verdict stands.
- Level: full, as the design: published token names. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist; where the readers differ, each is given.

| Where it is fixed | Findings |
| --- | --- |
| `source/fixes.diff`, for `/implementa` to lay over the draft | 1, 2, 3, 4, 7, 8, 10, 11 |
| "The plan, corrected", below | 5, 6, 12, 13 |
| Done in this run, in the docs | 9, 10 |

1. **The words that tell a reader what to do could be turned round with every test green.** Important; the author and both critics.
   - `README.md` could say that less motion takes `full`, that a slide moves, or that Evidence moves; `tokens/armorer.resolver.json` that `reduced` takes the moving dose. Choice 8 says "Confirmation: none: they are words", while `tokens/views_test.go` already holds the same words for `theme` and `medium`.
   - Fix: the whole paragraph of `README.md` stands in `TestReadersAreToldWhoMoves`; `TestReadmeNamesEachMotion` compares its names with the tokens both ways; the description of `motion` joins `TestReadersOfTheTokensAreToldTheThemeOfASheet`.
   - Not held, and named here: the words of `CHANGELOG.md` but for the names and the choices, the descriptions of the tokens, of the sets and of the resolver document, and the half line on motion where `README.md` says what `tokens/` holds. No test holds those of the other groups either.
2. **The main promise of the dose had no test, and the report says that it had.** Important; critic B.
   - Choice 5 says that a value changed together with its row is "caught, but for one". Evidence, and who asks for less motion, could take 200 ms to arrive and to leave: the user signed a cut (ADR 0060). Reproduced.
   - Fix: `TestStillMotionsAreCutsAndAShortFadeStays`; and no line starts farther than 28 px (ADR 0056).
   - Not held: a value moved with its row inside its limits, as 240 to 241 ms, another curve, or `clearance`. That is a decision written in two places, and the review of that change reads it.
3. **The limits of the tests never met a value past their edge.** Important; critic B.
   - With `motion.Duration < 0` taken out of the test, everything stayed green: the one test that the request asks for by name could be emptied unseen. The same for the wait, 300 and 200 ms, a leave slower than its arrival, the narrowing of the lines, the name of the curve and `untyped`. Seven faults, reproduced.
   - Fix: each limit is a small function, and `TestPromisesOfTheMotionAreBrokenJustPastTheirEdge` gives it literals on both sides, as `isChromaticName` has them.
4. **The test of the times read a transition alone.** Important for critic A, minor for critic B.
   - A token of type `duration`, at -50 or 5000 ms with its row and its name, passed every test. The request says "no duration". Reproduced.
   - Fix: `timeOf` reads both types. No such token exists today.
5. **What the design says of the type is wrong, and the type ships first.** Important for both critics; the author had it as minor.
   - It says that the works meet "all in `cmd/generate/main.go`", in `isLeftOut`. That came from drafts of the type that are superseded. With those of today (`f4de36d8`, after their own critics), `narrow` meets this work in six places of three files, none of them `isLeftOut`, and the styles in fifteen more of five files. The design of the type counts the same.
   - Fix: "The plan, corrected". Tried: with the places solved as written there, `narrow` and then the styles pass every test, and the generated files keep the bytes that `narrow` alone gives. The places are the same whichever work merges first.
6. **28 px promise "one line of the text", and no work owned the test.** Important; the author.
   - The design leaves the relation out, since "the tokens of the type are not there yet". They come next: `type.body` is 1.125 rem by 1.5556, 28.0008 px.
   - Fix: the second of the two works to merge adds `source/line-of-the-text.diff`. Tried over both: green, and red with 27 px.
7. **The reason why the guard compares whole tokens had no proof.** Minor; critic B. A guard blind to the alias or to the words passed every test. Fix: a case for each.
8. **With no default for `motion`, the message spoke of colours.** Minor; both critics. Fix: "leave out motion: the choice has no default". The message for a value that differs still names the view and not the token: what the reader does is the same for any token, to give the reduced views back.
9. **The first reason of the pre-mortem cannot happen.** Minor; both critics. Increment 4 cannot take the word out and move the page for everyone in silence: the guard stops it, and with the guard's call out too the writer refuses the choice. Reproduced. `motion.md` said the same false thing, "with no error (tried)", which was true of an older draft. Corrected in this run.
10. **A test argued against ADR 0125.** Minor; critic A. On the day a slide moves, `TestLessMotionIsTheDoseOfEvidence` turned red on the behaviour that the ADR wants, since it took Evidence on that slide as still. Fix: it compares with Evidence in a window. Four other tests hold that no medium moves today, and stop as they should; ADR 0125 now says so.
11. **`README.md` did not give the one rule of the code.** Minor; critic A. "Where the start is the rest, a line that passes is not drawn, and one that stays fades in" stood in `motion.md` alone (ADR 0060). A product that read only the published text would draw three lines for a cut. Fix: one sentence.
12. **The list of the docs that become false was not whole.** Minor; critic A. The lines are in "The plan, corrected".
13. **The design describes a base that is gone.** Minor; the author and critic A. The writer is on the default branch since #274. The draft applies there with no fuzz.

### The plan, corrected

It wins over the design where they differ. One increment, as there.

- **The base**: the default branch, at `dc3158de` or after. `source/motion-tokens.diff`, then `source/fixes.diff` of this review, each with `patch -p1` from `armorer/`. Tried from nothing, with no fuzz.
- **If `narrow` is there first**, as it is expected, six places need a hand:
  - `cmd/generate/main.go`, the constants and the errors: those of both stay;
  - the same file, `deriveSheet`: both guards stay, `leaveOutChoice` and then `checkNarrow`, each with its own `if err != nil`;
  - `tokens/tokens_test.go`, `TestModifiersAreTheSignedOnes`: the row of `medium` with `narrow`, then the row of `motion`;
  - the same file, `views()`: the five media inside the two choices of `motion`, 60 views;
  - `CHANGELOG.md`: the entry of `medium` as `narrow` has it, then the entry of `motion`.
- **If the styles of the type are there too**, fifteen more, all of one kind: both sides stay, in the order of the names. Four are not:
  - `TestEachFileTypesItsGroups` goes, with the row that the type gave it: `TestEachFileTypesItsTokens` takes the files of both;
  - `context/product.tokens.json` and `motion/moving.tokens.json` share the list of Product, in either order;
  - the two descriptions in `armorer.resolver.json` name what both bring;
  - `TestEachFileHoldsItsOwnKind` then passes the limit of the linter, 11 for 10: its `switch` becomes a map from the folder to its kinds.
- **The second to merge** adds `source/line-of-the-text.diff`.
- **The docs**, beside those that step 5 lists:
  - `.ai-docs/code/tokens.md`: the rows of the motion go, and in their place one line for the works that follow. `view` has a fourth member; `medium` is no longer last; a new medium goes in `views()` under both choices of `motion`; a group is typed on itself or on its tokens.
  - The same file, the row of the space: with `narrow` in the sample folder, eleven cases and not seven, and `TestRunLeavesOutTheMotionAndItsChoice` (tried).
  - `.ai-docs/topics/design.md`, "Outputs": "a list of every choice". `.ai-docs/code/tokens/tests.md`: no name holds "a theme, a context or a medium", and "each file types its own groups".
- **Increment 4** takes the word and the guard's call out together. Either one alone stops the command.

### The faults, listed by a script

The design says "78 seeded, 76 caught". Its author wrote that list by hand, and it holds what its author thought of. `source/list.py` makes the list from the diff instead, over the draft with the fixes: this is the number that counts.

| Faults, each alone | Seen | Not seen | Does not build |
| --- | --- | --- | --- |
| Words: a clause left out, 150 | 43 | 107 | |
| Words: one word left out, in a clause that is seen, 223 | 212 | 11 | |
| Data: a value, a name or a reference changed, 242 | 242 | 0 | |
| Code: `cmd/generate/main.go`, 45 | 23 | 3 | 19 |
| Tests: their limits, numbers and lines, 431 | 181 | 110 | 140 |
| **All, 1091** | **701** | **231** | **159** |

What no test sees is listed whole in `source/faults.txt`.

- **Data**: each value, name and reference of the token files and of the resolver document stops a test when it changes alone.
- **Code**: the three that no test sees are the last letter of a message.
- **Words**: as finding 1 says.
- **Tests**: of the 110, 30 take out a line that reports a fault or serves one, which a clean run never reaches; 49 move an example that stays on its side of the limit; 4 are in the licence; 27 are a count, a sample, or the condition that calls a limit. Each limit that judges a token is seen.
- `source/seed.py` seeds 23 faults, most of them the critics', before and after the fixes: none was seen, now 20 are. The three left are words, named in finding 1 (`source/seed.txt`).

## Doors

- **One-way from 1.0.0**: the names `motion.*`, the choice `motion` with `full` and `reduced`, and its place, last. Each has its alias and its version in the design. The yes of the user is still due before 1.0.0.
- Everything else is two-way: no version is out, and a revert loses nothing.

## Since the last review

This work had none. The review of the values in the style sheet, of the same day, gave it two duties: a guard that stops when a view left out differs (its finding 1), and the tests that stop with the motion (its finding 4). Both are met: critic A ran the twelve tests of `tokens/` alone, and they are the twelve named there.

## Checks

Not applicable: no code changed. In a scratch copy, the draft with the fixes passes the tests of `cmd/generate` and `tokens`, golangci-lint and its formatter.

## Independent critique

- Level: full, because the work publishes token names, a one-way door.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 171,900 tokens, 5 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 230,427 tokens, 7 minutes.

### Brief

Both are whole in `2026-12-24-design-motion-tokens/critique.md`.

### Reply

Both are whole in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 4 | rerun: -50 and 5000 ms pass; with the fix both are red, and 200 ms is green | `held:` `.claude/skills/progetta/SKILL.md`: "each claim of what a check sees … was tried with one case outside it" |
| A2 | Accepted: finding 1 | the author's own 14 faults, before the reply; then the three of the critic | `held:` `.claude/skills/progetta/SKILL.md`: "one that no test holds is said in the report". The class came back: the proposal below |
| A3 | Accepted: finding 5 | rerun with the newest drafts of the type: 6 places, then 15 | `held:` `.claude/skills/progetta/SKILL.md`: "all of it again after the last change of any draft", a line of #273, written after the design |
| A4 | Accepted: finding 12 | rerun: `narrow` in the sample folder stops eleven other cases | |
| A5 | Accepted: finding 9 | rerun: both messages | |
| A6 | Accepted: finding 8, the default; the name of the token is left out there, with its reason | the case, read; then green with its own message | |
| A7 | Accepted: finding 10 | rerun: five tests, the first of them inferred by the critic and now reproduced; with the fix, four | |
| A8 | Accepted: finding 11 | the search of the critic, rerun | |
| A9 | Accepted: finding 13 | `git log` | |
| A10 | Accepted: finding 12 | the three lines, read | |
| B1 | Accepted: finding 2 | rerun: 200 ms in the still dose passes; with the fix, red | `held:` `.claude/skills/progetta/SKILL.md`: "each claim … that something is the only one, was tried with one case outside it" |
| B2 | Accepted: finding 3 | rerun: seven faults of seven survive; with the fix, none | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "a value just past its edge". The class came back: the proposal below |
| B3 | Accepted: finding 1 | as A2 | as A2 |
| B4 | Accepted: finding 5 | as A3 | as A3 |
| B5 | Accepted: finding 9 | as A5 | |
| B6 | Accepted: finding 4 | as A1 | |
| B7 | Accepted: finding 7 | rerun: both survive; with the fix, none | |
| B8 | Accepted: finding 8 | as A6 | |

### Rebuttal

None: no finding was rejected.

## To decide

Asked together of the session `manager-sessioni-claude`, which answers on the user's delegation.

1. **A line of a skill, waiting for the yes of the user.** The delegation does not cover it. For `.claude/skills/progetta/SKILL.md`, Phase 4, "Give its tests", where it says "Try it in a scratch copy; one that no test holds is said in the report.":

   > Try it in a scratch copy, with faults that a script lists from the draft, as `/implementa` says, in its words and in the limits its own tests compare too; one that no test holds is said in the report.

   Three faults that the list by hand let through: `reduced` told as `full` in `README.md`; the still dose moved from 0 to 200 ms with its row; the limit under zero taken out of its own test. #273 gave this rule to `/implementa` alone. No case of `.ai-docs/evals/` goes with it: it is a line of `/progetta`, which has none. This review already follows it.
2. **Figma.** `CLAUDE.md` asks to stop when its MCP does not answer, and this session lost it. Decided by the session `manager-sessioni-claude`: the review is written, then the session starts again with the server connected, and reads again what concerns the motion. A difference there comes before the verdict. Done on 2026-12-25: no difference.

## Sources

Read on 2026-12-24:

- The design, its folder and ADR 0125, at `781bd913`; the default branch at `dc3158de`, then at `e673e84e`: it gained #275 to #278, of MonadOS and of its maps, and no decision that touches this work.
- `CLAUDE.md`, the principles, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`; ADRs 0053, 0055 to 0061, 0117, 0120 and 0121; `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/topics/design/motion.md`.
- The drafts of the type, `narrow.diff` and `type.diff`, on the branch `worktree-type-tokens` at `f4de36d8`; those of the space and of the data, in the review of the values in the style sheet.
- CSS Transitions Level 1, `https://www.w3.org/TR/css-transitions-1/`, as of 8 January 2026, section 2.2, read with `curl`: "A negative value for transition-duration renders the declaration invalid." The design had left it unread.
- Tools, as pinned: Go, golangci-lint and Ruff, by `mise`.

Read on 2026-12-25, through the MCP server of Figma, and nothing written there: the file *Personal Brand → Main*, known by the IDs of its pages. Each place that speaks of motion says what `.ai-docs/topics/design/motion.md`, the brief and the research of the motion say:

- "Motion With Meaning" (`596:859`), word for word: "Use motion to show a change, guide attention or explain how parts connect. The meaning should stay clear when motion stops."
- The selected direction (`707:68`): "If the lines move, each fold should remain clear when paused." Its application rules (`707:79`) and the notes of its two wallpapers (`707:39`) say nothing of motion.
- The scales of Visual Alignment (`596:3077`): Static to Kinetic, 5 of 7 for the brand; Quiet to Energetic, Brand 5, Evidence 2, Product 3.
- The cards of Color Specification (`579:1150`): Flux Blue for "controlled motion", Signal Violet for "forward motion".
- The reference "Motion behavior" (`618:1356`): the still poster whose arrows close up toward one edge.
- No layer of Brand Foundations, of Visual Exploration or of those cards is marked as animated, and none of them gives a duration, a distance or a curve of motion: the numbers of the tokens rest on the signed foundations alone.

Could not be verified:

- The space and the data, whole: their drafts meet this one in one place each, in `cmd/generate/main.go` (tried); their tests were not run over it.
- Increment 6, the signature, over the fixes: the design tried it over the draft alone.
