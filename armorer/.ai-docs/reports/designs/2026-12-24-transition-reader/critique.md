<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the design of the reader of a transition, 2026-12-24

The brief and the reply of the critic, word for word. The verdicts are in
`.ai-docs/reports/designs/2026-12-24-transition-reader.md`. The draft and the scratch copies
they name were of this run and are not kept.

## Brief

You are the independent critic of a design, before any code is written in the repository. Find what is wrong. Each finding with evidence anyone can rerun. The question of a design: does it do what was asked, no less and no more?

The request, as it was given: `/progetta .ai-docs/reports/systems/2026-12-24-motion-foundations-2.md 2`, increment 2 of the "Plan" of that report: "The reader takes the four new types. No token changes. Files: `internal/dtcg/`, `.ai-docs/code/internal/dtcg.md`. Its tests: the fixtures first." Its "Tests" say: "The reader takes `duration`, `cubicBezier`, `transition` and `dimension`, and refuses each invalid fixture of DTCG". Said with it: the default branch already reads the types of the text and `dimension` (#262) and `strokeStyle` (#264); a new type takes a Go type in `value.go`, its reading in `read.go` and its line in `readTypes` of `tokens.go`, as those two works did; `permutations.go`, its test and `error.go` are being changed by another work and are not to be touched; no token changes. The names, the values and the types of the motion tokens are signed by the user and are not in question.

The work, whole:
- the draft of the design: /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/draft.md
- its prototype, the difference to build: /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/transition.diff

The bar. Read these first, from the root of the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/motion-token-reader/armorer:
- `CLAUDE.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`, with its "Scale of gravity";
- ADRs 0023, 0059 and 0060 in `.ai-docs/decisions/`, and the doc `.ai-docs/code/internal/dtcg.md`;
- the report of the request, and the signed files beside it, `.ai-docs/reports/systems/2026-12-24-motion-foundations-2/source/tokens/`; the curves are in `.ai-docs/reports/systems/2026-12-24-motion-foundations/source/tokens/primitive.tokens.json`;
- the two works before this one: `.ai-docs/reports/designs/2026-12-24-type-token-reader.md`, `.ai-docs/reports/designs/2026-12-24-stroke-style-reader.md`, and their reviews, `.ai-docs/reports/reviews/2026-12-24-implementation-type-token-reader.md` and `.ai-docs/reports/reviews/2026-12-24-implementation-stroke-style-reader.md`.

Scratch copies where you can look and run things (Go 1.27.5). Copy one to a folder of your own before you change it:
- /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/scratch/today : the default branch at 9d786ccc;
- /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/scratch/draft : the same with the prototype;
- /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/scratch/second-function-dtcg : `internal/dtcg` of the option the draft calls "a second function beside the first".
Run the tests from the folder `armorer` of a copy with `mise exec -- go test ./internal/... ./tokens/... ./cmd/...` (seconds; `fonts` asks git and does not run in a copy; `mise trust -q mise.toml` first in a new copy), and the lint with `sh /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/lint.sh <your copy>/armorer run`.

The text of the format, at the commit the project pins: /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/spec/ (`types.md`, `composite-types.md`, `design-token.md`, `aliases.md`, `groups.md`); the official schema is `tokens/testdata/dtcg-2025.10/format.json` of a copy, the official suite `internal/dtcg/testdata/dtcg-2025.10/`.

Your limits: no `WebFetch`; no long test; nothing written in the working tree or in the scratch copies named above, only in a copy of your own under /home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/own/; never open the code, the tests or the data of `apca-w3` or `SAPC-APCA`; no commit, no push, no git command in another worktree.

Return your findings numbered, the gravest first, each with its gravity by the "Scale of gravity" of the checklist, how sure it is (verified, reproduced, inferred), its evidence as a command and what it printed or a path and line, and its fix. Say also which claims of the draft you reran and held. Then the strongest case for a runner-up the draft rejected. If you find nothing of a gravity, say so.

## Reply

- **Given:** the draft, its prototype diff, three scratch copies, the format text and the bar. **Not given:** the trial scripts ("not kept"), so the counts of 256 and 40 faults, the 20,000 random tokens, the 7,950 values and the joins with the three worktrees could not be rerun. No verdict of the author was in the brief.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. My trials ran in `/home/andreaaazo/.claude/jobs/a21abbe2/tmp/critic/own/`.

**Blocking:** none found. Every door is two-way, no signed choice is broken, and tests and lint pass.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Choice 1 rejects "both units read, kept in milliseconds" on a false fact.** The draft says "a number of the file changes: 1.005 s becomes 1004.9999999999999 ms". That comes from one careless way to convert (`x * 1000` in floats), not from the option. Converting the written decimal gives exactly 1005. This is the option that comes closest to the request ("The reader takes `duration`"): one Go type, no unit left for callers to compare, and the two valid official fixtures in seconds accepted. The seconds question is still "(open: seconds)" under "To decide", so the user would answer it on wrong evidence. The draft's "strongest case" also argues for another option, the value with its unit. | important (an option not verified) | `draft.md:60`, `:65`, `:199`. Go trial: `1.005*1000`, then `big.Rat("1.005")*1000`, then `ParseFloat("1.005"+"e3")` printed `1004.9999999999999 1005 1005`. The float product is wrong for 175 of the 9,999 times from 0.001 to 9.999 s. Refused valid fixtures: `format/positive/durations/seconds.json` and `fractional-seconds.json`. **Fix:** correct the cell. Reject the option on what still holds: ADR 0023 refuses each unused feature by name, and the reader gives the numbers of the file unchanged. Make it the runner-up. Then ask the user, with a recommendation, and write the answer. | reproduced | an exact conversion that still changes a decimal of the file |
| 2 | **The plan misses a doc that this change makes more wrong.** `.ai-docs/topics/design.md` says the resolver "takes colours and the four types of the text, and refuses by name what it does not support". It already omits the line of #264, and after this work it would omit three more types. The plan lists only `dtcg.md` and `motion.md`. | minor (a fact of `.ai-docs/` out of line) | `/home/andreaaazo/Dev/monad/.claude/worktrees/motion-token-reader/armorer/.ai-docs/topics/design.md:213-217`, against `draft.md:184-186`. **Fix:** add the file to the plan. Better, make the sentence point to `.ai-docs/code/internal/dtcg.md` instead of listing types. | verified | the file already in the plan |
| 3 | **The line counts of Choice 3 mix two measures, and "30 lines less to keep" is really 20 lines of code.** "193 more, 61 less" and "209 more, 97 less" leave out blank lines and cover four files, `tokens.go` included. "738" and "708" include blank lines and cover three files. The draft says neither, and the figures do not add up: 576 + 193 - 61 is 708, not 738. | minor | `diff` of `read`, `resolve`, `value` and `tokens.go` against `today`: second function +232 -66, or +193 -61 without blanks; chosen +249 -113, or +209 -97 without blanks. Three files: 738 and 708 with blanks, 587 and 567 without. **Fix:** use one measure and name it. "One place where a part is judged" carries the choice; the size does not. | reproduced | a single rule that gives all the printed numbers |
| 4 | **A fifth branch can break with every test green.** In `setTypographyPart`, the "taken" result of `lineHeight` can never be true: it is read only for a named part, and no `number` token is ever read. The draft says that only four changes pass unseen, and does not name this one. | minor | In `value.go` I replaced `style.LineHeight, taken = float64(height), isNumber` with `style.LineHeight = float64(height)` and `taken = isNumber && false`. `go test ./internal/... ./tokens/... ./cmd/...` stayed all `ok`. **Fix:** add it to "Open points" of `dtcg.md` beside the redundant check already planned. The first reader of `number` tests it. | reproduced | a test that fails with that change |
| 5 | **The table of tests claims more than the tests hold.** "50 cases: each member left out, `null`, of another type, one more": in a transition only `delay` is tried as `null`. `duration` and `timingFunction` as `null` have no case, nor do `value` and `unit` of a time. The code is right today. | minor | `transition.diff:812-912`, where "wait as null" is the only such case of a whole member. In my trial both `"duration":null` and `"timingFunction":null` gave `MemberType in base.json at one`, and the official schema refuses both. **Fix:** add the cases, or correct the sentence. | verified, the behaviour reproduced | the missing cases in the file |

**Claims I reran, and they held**

- The diff applies with `patch -p1` on `today` and gives `draft` byte for byte. It does not touch `permutations.go`, its test, `error.go` or any token.
- The tests of `internal`, `tokens` and `cmd` pass, and the shared lint gives "0 issues". The new tests have 50, 14 and 8 cases, as written.
- G1: I laid the signed motion files over the draft, kept `medium`, and wrote my own table. Result: 24 views, 384 values. My first table differed in 12 values, and the fault was mine: I had given the signature a time in Product, while the signed files and `motion.md` keep it for Brand alone. With that corrected there is no difference.
- With those files in place exactly the ten tests the draft names fail, `TestGeneratedFilesAreInLine` among them.
- The suite: 20 rows change. Each new kind fits the name of its fixture and the text of the format. Accepted fixtures go from 19 to 25, and those ending on their own fault from 60 to 72.
- The format gives a duration no lower limit, limits only the two x of a curve to 0 to 1, and gives a transition exactly these three members. The official schema also takes -80 ms.

**Right as it is**

- A named part, a whole alias and a context that changes a time all resolve after the merge. Values are copied, so no view changes another.
- `Declared` still gives no value to a transition that names a token in a part.
- I changed ten other places, one at a time: the `$ref` check, the skip of a missing part, the type of the curve in the table, the refusal of `s`, the start value of a transition, the edge of x1, the unit `rem`, the unit that is no text, and the setters of the delay and of the line height. The tests failed on each. I did not separate a failed build from a failed assertion.
- `number`, not exported, is needed for the single path, and no token can hold it.
- Three types instead of four is correct: `dimension` came with #262.
- One increment, two-way, is correct, and so is having no changelog line.
- Leaving a time under 0 to the tests of the data is consistent with sizes, and it is handed on by name.

**Runner-ups**

- **Choice 1, read both units and keep milliseconds.** It is the only option that takes the whole `duration` of the format and still gives callers one number to compare. It accepts all the valid duration fixtures and removes the refusal that the draft adds. Its cost is one exact conversion where the refusal stands today. The precedent of #264 favours it: the eight names of a line entered whole, though the files use only `dashed`. Against it stand ADR 0023, "each unused feature as unsupported, by its name", and the fact that no signed file uses seconds. I find the chosen option defensible, but on those grounds, not on the number that changes.
- **Choice 3, a second function.** It leaves the reading of the styles of text, which works, untouched, and a revert would touch only motion. It costs 20 lines of code more, not 30. The chosen path still wins: a rule on a part is judged once, and the tests of the styles pass, unchanged but for one list now written as words.

**Verdict from these findings:** ready with fixes, once finding 1 is corrected and the question on seconds has its answer. Until that answer is written, the scale of the checklist reads "not ready", because a "To decide" is open.
