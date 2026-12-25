<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of motion tokens, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-motion-tokens.md`: the briefs and the
replies, word for word. Its verdicts are there.

## Critic A, the first half of the checklist

### Brief A

````text
You are critic A of a code change in the project Armorer, the design system in the folder `armorer/` of the repository at /home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens (a git worktree, branch `worktree-motion-tokens`). Work from /home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens/armorer. Paths below are relative to it.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK. The commit `dab4f744` ("add the motion tokens"): read it with `git show dab4f744 -- .` and read each new file whole (`tokens/motion/*.tokens.json`, `tokens/motion_test.go`). It adds the tokens of the motion as data, a choice `motion` in the resolver document, a guard in `cmd/generate/main.go` that leaves them out of the two generated files, tests, and the docs. The commits before it on the branch (`git log e673e84e..dab4f744`) are the design and its review, not the work to judge.

WHAT WAS AGREED. The design `.ai-docs/reports/designs/2026-12-24-motion-tokens.md`, as corrected by "The plan, corrected" and the findings of `.ai-docs/reports/reviews/2026-12-24-design-motion-tokens.md`. The values, names and descriptions were signed by the user: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md` and `2026-12-24-motion-foundations-2.md`, with the token files beside them. Four choices are taken and not reopened without new evidence: `motion` stands last in the resolver document; Product and Brand name `moving` alone; `contrast.schema.json` has no `motion`; the names are as signed. Does the change do what was agreed, no less and no more?

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.claude/skills/revisiona/checklist.md`, `README.md` ("Design characteristics").

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for the gravity of each finding; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0025, 0053, 0055 to 0061, 0065, 0117, 0120, 0121, 0125, the last one new on this branch and open to attack); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half; do not spend time there.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/internal/views.md`, `.ai-docs/code/internal/dtcg.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `.ai-docs/topics/design/motion.md`, `README.md`, `CHANGELOG.md`), write what it says the change does, then find where the code or the data does otherwise, and which doc of the project the change made false and left alone.

RULES, by words: no `WebFetch`; no long test; nothing written in the working tree, no commit, no git command that changes state. Never read `../assets/`, never open Figma. Try things in your own scratch copy: `/home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/critA` is empty and yours; copy `cmd internal scripts tokens fonts go.mod go.sum mise.toml CHANGELOG.md README.md` there. In a scratch copy run `. /home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/env` first: it puts the pinned Go and browser on the PATH; then `go test ./cmd/generate ./tokens` (seconds). The computer is shared with other sessions: one test run at a time. Do not read the other files of that tmp folder.

REPLY, in English, as your final message: each finding numbered A1, A2, …, the most serious first, with its gravity, its `file:line`, what breaks and for whom, the evidence with the exact command and output, how sure you are (verified, reproduced, inferred), and the smallest fix. No finding for its own sake: where the work holds, say so in one line. End with what you tried that found nothing, and what you could not verify.
````

### Reply A

````text
- Given: the commit `dab4f744`, the design and its review, the signed foundations, the bar and the docs to check. Not given: any verdict of the author on this commit. The brief says four choices are not reopened without new evidence. I found none, and did not reopen them.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

No blocking finding. One important, one minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The published text gives `motion.leave` a meaning it does not have.** `README.md:48-49` says "`motion.arrive` and `motion.leave` say how the three lines that mark a change come and go". By the signed tokens, the lines come in both cases. `arrive` is "Something new is here: how its lines come". `leave` is "Something is gone: how the lines close its gap". What leaves is the thing removed, never the lines. Whoever builds from the README alone would run `motion.leave` to take the lines away after an arrival, and would not learn that a removal has lines of its own. The motion paragraph never says "something new" or "something removed". The meaning of a published name is a one-way door from 1.0.0. The new test `TestReadersAreToldWhoMoves` (`tokens/motion_test.go:220-221`) holds the wrong sentence word for word, so the suite defends it. | important (a doc outside `.ai-docs/` out of line) | See "Evidence for A1" | verified | A signed text where `motion.leave` is the time of the lines going away |
| A2 | **ADR 0120 now names the wrong test as proof of the guard.** Its Risks row "A colour that only less motion changes is dropped with its view" cites "Two cases of `TestRunRefusesFaultsAndWritesNothing`, with the motion tokens". This commit put those cases in a new test, `TestRunRefusesLessMotionThatChangesMore`. No doc of the generator names it: it appears only in `.ai-docs/code/tokens.md:231`, in a row about the space. Whoever follows the ADR finds only the case of the group `motions`, which is not the guard. | minor | See "Evidence for A2" | verified | A case of less motion inside `TestRunRefusesFaultsAndWritesNothing` |

**Evidence for A1**
- `grep -n 'how the lines close its gap' tokens/motion/*.json` finds `moving.tokens.json:21` and `still.tokens.json:21`. Both signed files in `.ai-docs/reports/systems/2026-12-24-motion-foundations-2/source/tokens/motion/` have the same words.
- `.ai-docs/topics/design/motion.md:74`: "What leaves is gone at once. Three level lines, as wide as the list, close into the seam". The same file says that on a list "the lines reach the edge and are gone".
- The contradiction is unseen by the tests. In my scratch copy I replaced "how the lines close its gap" in the token files with "how the lines that marked a change go". `go test -count=1 ./tokens` still gave `ok`.

**Smallest fix for A1**: in `README.md`, and in the same words in `TestReadersAreToldWhoMoves`, for example: "`motion.arrive` says how the three lines close on something new, `motion.leave` how they close the gap of something removed, and `motion.fade` how a veil, an edge, a mark or a fill fades".

**Evidence for A2**
- `awk '/^func TestRunRefusesFaultsAndWritesNothing/,/^}/' cmd/generate/main_test.go | grep -n -i motion` gives only lines 42 to 44, "a group with almost the name of motion".
- `grep -rn 'LessMotionThatChangesMore' .ai-docs --include='*.md' --exclude-dir=reports` gives only `tokens.md:231`.

**Smallest fix for A2**: the text of an ADR on the default branch is not edited (`.ai-docs/README.md`, "Order"). So name the test in the `leaveOutChoice` paragraph of `.ai-docs/code/cmd.md`.

**Runner-up** (`still` then `moving` for Product and Brand, as signed): the document would equal the signed list, and increment 6 would touch one list less. The design weighs this fairly. I have no new evidence for it.

**Right as it is**
- **Agreed scope.** I applied `motion-tokens.diff`, then `fixes.diff`, to the parent commit and compared. The three `tokens/motion/*.tokens.json`, `armorer.resolver.json`, `CHANGELOG.md` and `cmd/generate/main.go` are identical. The commit differs only in tests and in a more exact `README.md` paragraph (it adds "a fill" and the full list of the clearance).
- **Signed values.** `constant.tokens.json` equals the signed file. `moving` differs only in the agreed group description, and `still` only by the signature. In the primitives only `gather` is absent, which is increment 6.
- **Generated files.** Regenerating all three gives the same bytes (`go run ./cmd/generate tokens generated/<file> | cmp - tokens/generated/<file>`), and the commit does not touch them.
- **Suite.** `go test ./cmd/generate ./tokens ./internal/...` passes.
- **The guard, for the style sheet.** Each half step stops, as the docs say:
  - with the word `motion.` alone taken out: "leave out motion: no view that is kept holds the same";
  - with the call alone taken out, and with both out: "not one theme, one context and one medium: uneven views".
- **Order.** With `motion` before `medium`, `TestLessMotionHoldsOnAMediumThatMoves` and `TestModifiersAreTheSignedOnes` fail, as ADR 0125 says. The other failures of that run were tests that read `README.md` or `CHANGELOG.md`, which that sub-copy did not have.
- **ADR 0125.** It is not on `main` yet (`git ls-tree -r --name-only main armorer/.ai-docs/decisions | grep -c 0125` gives 0), so editing its Confirmation breaks no rule. It names the line of 0053 it wins on, and its register line is there.
- **One-way doors.** The names, the choice and its place are two-way until 1.0.0. The yes still due from the user is written in `motion.md`, "Open points".
- **State, start, deployment.** Nothing is kept, started or deployed. A revert loses nothing.
- **Limits a user can meet.** `README.md` says that slides, covers and printed pages never move though the data give them the values, and that no generated file holds the motion yet.
- **Other docs.** I searched outside the reports for "24 views", "2232", "three modifiers", "comes last" and `TestEachFileTypesItsGroups`. I found no other fact this commit made false. "The three modifiers" in `css.md` is still true, since the writer receives three. `AGENTS.md` equals `CLAUDE.md`, and the docs I counted hold their limits (`design.md` is at 300 of 300).

**Not verified**
- The time of the tests. `./tokens` took 7.1 to 7.3 s here against 2.9 to 3.8 s at the parent commit, with a machine load near 50, and 3.5 s in a later run. The doubling fits the design; its absolute 0.86 s was not reproduced.
- The count in `tokens.md:231` ("eight other cases", and `TestRunLeavesOutTheMotionAndItsChoice` stopping) once the space work adds `narrow`. My trial put only `narrow` in the sample folder, not `window.wide`, so it does not compare.
- The merges with the drafts of the type, the space and the data, the linter, Biome, REUSE and the full CI check: not run.
- Figma: not opened, as told.

Scratch work is only in `/home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/critA`, but for one backup file in `/tmp`, already removed. The working tree is unchanged.
````

## Critic B, the second half

### Brief B

````text
You are critic B of a code change in the project Armorer, the design system in the folder `armorer/` of the repository at /home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens (a git worktree, branch `worktree-motion-tokens`). Work from /home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens/armorer. Paths below are relative to it.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK. The commit `dab4f744` ("add the motion tokens"): read it with `git show dab4f744 -- .` and read each new file whole (`tokens/motion/*.tokens.json`, `tokens/motion_test.go`). It adds the tokens of the motion as data, a choice `motion` in the resolver document, a guard in `cmd/generate/main.go` that leaves them out of the two generated files, tests, and the docs. The commits before it on the branch (`git log e673e84e..dab4f744`) are the design and its review, not the work to judge.

WHAT WAS AGREED. The design `.ai-docs/reports/designs/2026-12-24-motion-tokens.md`, as corrected by "The plan, corrected" and the findings of `.ai-docs/reports/reviews/2026-12-24-design-motion-tokens.md`. The values, names and descriptions were signed by the user: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md` and `2026-12-24-motion-foundations-2.md`, with the token files beside them. Four choices are taken and not reopened without new evidence: `motion` stands last in the resolver document; Product and Brand name `moving` alone; `contrast.schema.json` has no `motion`; the names are as signed. Does the change do what was agreed, no less and no more?

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.claude/skills/revisiona/checklist.md`, `README.md` ("Design characteristics").

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for the gravity of each finding; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0025, 0053, 0055 to 0061, 0065, 0117, 0120, 0121, 0125, the last one new on this branch and open to attack); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half; do not spend time there. The weight is on "Tests": what each new or changed test sees, what it says it sees and does not, what an earlier test refused and nothing refuses now (compare with `git show dab4f744^:armorer/tokens/tokens_test.go` and the other test files at that commit), and which value, condition, message or sentence can change with every test green and is not named in "What no test sees" of `.ai-docs/code/tokens/tests.md`.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/tokens/tests.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/cmd.md`, `README.md`, `CHANGELOG.md`), write what it says the tests and the generator do, then find where the code does otherwise.

RULES, by words: no `WebFetch`; no long test; nothing written in the working tree, no commit, no git command that changes state. Never read `../assets/`, never open Figma. Try things in your own scratch copy: `/home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/critB` is empty and yours; copy `cmd internal scripts tokens fonts go.mod go.sum mise.toml CHANGELOG.md README.md` there. In a scratch copy run `. /home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/env` first: it puts the pinned Go and browser on the PATH; then `go test ./cmd/generate ./tokens` (seconds). The computer is shared with other sessions: one test run at a time. Do not read the other files of that tmp folder.

REPLY, in English, as your final message: each finding numbered B1, B2, …, the most serious first, with its gravity, its `file:line`, what breaks and for whom, the evidence with the exact command and output, how sure you are (verified, reproduced, inferred), and the smallest fix. No finding for its own sake: where the work holds, say so in one line. End with what you tried that found nothing, and what you could not verify.
````

### Reply B

````text
- Given: commit `dab4f744`, its agreed design and review, the bar, and a scratch folder. Not given: the author's verdict, or the output of the fast checks and the linter. The brief lists four closed choices. I looked for evidence against them and found none.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.

**Result: no blocking finding, one important, five minor.** The signed values, names and descriptions are in place, and the generated files keep their bytes. All paths are under `/home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens/armorer/`. Every trial ran in `/home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/critB` with `go test ./cmd/generate ./tokens`. The unmodified copy passes.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | No test keeps the constant tokens out of the two doses, and ADR 0125 says one does | important | `.ai-docs/decisions/0125-…md:53`, `.ai-docs/code/tokens.md:129`, `tokens/tokens_test.go:588` | reproduced | a test that goes red when `motion.line.width` is repeated in `still` |
| B2 | "Either one alone stops the command (tried)" is false for the JSON of the views | minor | `.ai-docs/code/cmd.md:53`, `.ai-docs/code/tokens.md:210` | reproduced | a non-zero exit for the views with the call removed |
| B3 | "Each limit is a function of its own, tried on both sides" is false for three checks, one of them the still dose | minor | `.ai-docs/code/tokens/tests.md:75`, `tokens/motion_test.go:97`, `:125` and the condition of `TestLessMotionIsTheDoseOfEvidence` | reproduced | a red test with one of these conditions gutted |
| B4 | The guard against a too-wide motion prefix is tried on the style sheet only | minor | `cmd/generate/main_test.go:138`, `cmd/generate/main.go:180` | reproduced | a red test with the views' prefix set to `"motion"` |
| B5 | The README paragraph is not "held whole": a contrary sentence after it passes | minor | `.ai-docs/code/tokens/tests.md:211`, `tokens/motion_test.go:231`, `README.md:58` | reproduced | a red test with that sentence added |
| B6 | The one Go file of the module that imports `encoding/json` v1 | minor | `tokens/motion_test.go:9` | verified | a reason recorded for v1 there |

**B1. Constant tokens can be repeated in a dose, unseen (important).**
- **What the docs say:** ADR 0125 names this risk: a medium needs a motion value that less motion must not touch, "as a width". Its proof is "`motion/still.tokens.json` holds the times and the starts alone, and the signed table reads it". The table compares resolved views, so it cannot see which file gave a value.
- **Trials, each alone, all GREEN:**
  - `motion.line.width` copied from `constant` into `still.tokens.json`;
  - `motion.fade` copied into `still`;
  - the whole `line.rest` group copied into `still`;
  - `motion.fade` copied into `moving`;
  - `motion.fade` removed from `constant` and written in both doses. The set's description, "What no choice changes: the short fade", is then false.
- **What breaks:** I gave a trial slide a width of 2 px and resolved it with `dtcg.Load`:
  ```
  as shipped:                  full {px 2}   reduced {px 2}
  width repeated in still:     full {px 2}   reduced {px 1}
  ```
  The duplicate enters today with every test green. It overrides a medium later, for the reader who asks for less motion. It also breaks "written once" (principle 9). `tests.md` does not name it under "What no test holds".
- **Why important:** it is silent, it bites later, and the recorded proof of an accepted decision is false.
- **Smallest fix:** a test with the literal list of paths each file of `motion/` holds. `constant`: `fade`, `line.clearance`, `line.rest.1` to `.3`, `line.width`. `still` and `moving`: `arrive`, `leave`, `line.start.1` to `.3`. Then name that test in ADR 0125's proof.

**B2. A half step does not stop the views' command (minor).**
- I removed only the call of `leaveOutChoice` and kept the word `motion.`:
  ```
  generated/armorer.css         exit=1  ... not one theme, one context and one medium: uneven views
  generated/armorer.views.json  exit=0  bytes=316615   (48 views, each with "motion")
  ```
  The shipped file is 157,723 bytes. With the word removed and the call kept, both files do stop, as written.
- **Who it misleads:** whoever later gives the views their motion, trusting the command to stop. The tests do catch it. With the file regenerated, eight fail, among them `TestViewsAreEveryChoiceOfTheDocument` and `TestViewsSchemaTakesTheFile`.
- `.ai-docs/topics/design/motion.md:184` speaks of the style sheet alone, and is right.
- **Smallest fix:** in both docs, say that for the views the missing call is stopped by the tests and the closed schema, not by the command.

**B3. Three promises are still inline conditions with no literal past their edge (minor).**
- **Trials, each alone, all GREEN:**
  - `(lasts == 0) != isCut` changed to `lasts == 0 && !isCut`, which drops "what comes and leaves is a cut";
  - the same line changed to `lasts != 0 && isCut`, which drops "the short fade stays";
  - `near != pixelsOf(…, "width")` changed to `near > 99`;
  - `shown.motion == "reduced"` changed to `== "never"`.
- **Why it matters:** with the first one gutted, `arrive` and `leave` at 200 ms in the still dose, changed with their rows, pass everything. That is the fault finding 2 of the design review was meant to close.
- **What holds:** with the test intact, 200 ms and 1 ms both turn `TestStillMotionsAreCutsAndAShortFadeStays` red. The shipped check works. Only the claim about it is false.
- **Smallest fix:** `isDosed(lasts, isCut)` and `isAtTheEdge(near, width)`, with rows in `TestPromisesOfTheMotionAreBrokenJustPastTheirEdge` (0 and 0.1 ms; equal and unequal width). Or narrow the sentence and name these three.

**B4. The prefix of the views can widen unseen (minor).**
- With `viewsName: {primitivePrefix, "motion"}` all is GREEN. The same change on the `sheetName` line turns `TestRunRefusesFaultsAndWritesNothing` red.
- A later group whose name starts with `motion` would vanish from the JSON in silence. The design (Choice 3) gives this case as the mitigation, and each file has its own list by ADR 0120. `cmd.md` names only the swap of the two lists as unseen.
- **Smallest fix:** the same case once more with `file: viewsFile` and `views.ErrColor`.

**B5. The end of the README paragraph is open (minor).**
- I added "With less motion take `full`." right after "…do not hold them yet." in the same bullet. All GREEN: `checkReadmeSays` is a `strings.Contains`.
- `.ai-docs/code/internal/views.md` already records this lesson: "what stood between two of them, or after the last, was free".
- **Smallest fix:** extend the literal to the start of the next bullet, `… do not hold them yet. - Barlow sets titles`. Or say "held to its last sentence".

**B6. `encoding/json` v1 (minor).**
- `grep -rn 'encoding/json"' --include=*.go .` finds `tokens/motion_test.go:9` and two old report sources, nothing else in the module. `tokens/tokens_test.go`, in the same package, uses `encoding/json/v2`.
- Changing the import alone keeps every test green (principle 13).

**Runner-up: `still` then `moving` in Product and Brand, as first signed.** At its best, the signature increment would touch only Brand's list, and the document would match the signed one. B1 weakens that case: naming `still` in more lists widens the reach of a stray constant in it. I found no reason to reopen the choice.

**Right as it is**
- **Signed data:** diffed against `2026-12-24-motion-foundations-2/source/tokens`. `constant` is identical. `still` differs only by the signature that was left out. `moving` differs only by the agreed group description. The resolver document differs only as the corrected plan says.
- **Generated files:** a fresh run of the style sheet and of the views gives the committed bytes. The commit touches nothing in `tokens/generated/`.
- **The guard:** taking out its comparison of inputs turns `TestRunRefusesLessMotionThatChangesMore` red. Moving it after `isUndrawn` in `deriveSheet` stays green, but loses nothing the sheet draws, and the views still check slides and covers.
- **The replaced type test:** I tried to find what `TestEachFileTypesItsGroups` refused and nothing refuses now. A wrong `$type` on the colour group of Brand or of light, and on the line group of `still` (as duration, then as color), is refused by the reader, and many tests fail.
- **Count in `tests.md`:** 48 views by 93 rows is 4464.
- **Words with no test:** swapped or reversed text passes in the token and group descriptions, the curve, the set `constant`, the document's own order, and the changelog (even "reduced takes the moving motion"). `tests.md` names each of these classes as not held, so they are no finding.
- **Services, security, dependencies:** no process, port, permission, secret or module added; `maps` and `reflect` are standard library.
- **What is seen:** nothing drawn changes, so no render is owed.
- `AGENTS.md` and `CLAUDE.md` are byte-identical, and the working tree is clean after my work.

**Could not verify**
- **Time of the tests.** With `-count=1`, `./tokens` took 4.2, 2.9 and 3.7 s before the commit, and 6.9, 8.4 and 11.1 s after. The load average was about 48, so these are not a measure. `CLAUDE.md` says "about a second" for the unit tests: time it again on a quiet machine.
- The linter, Biome, REUSE, the font tests and the full fast checks: not run.
- The claims about merging with the drafts of the type, the space and the data: not rerun.
- Figma: not opened, as told.
````

## The mutation trial

### Brief M

````text
Run a mutation trial: does the test suite notice small faults in a change it is meant to hold?

The change is commit `dab4f744` of the repository at /home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens, folder `armorer/` (Go; the design tokens of a design system). Read first `armorer/CLAUDE.md`, then the change with `git -C` avoided: `cd /home/andreaaazo/Dev/monad/.claude/worktrees/motion-tokens/armorer && git show dab4f744 -- .`. It adds the tokens of the motion (`tokens/motion/*.tokens.json`, a curve in `tokens/primitive.tokens.json`), a choice `motion` in `tokens/armorer.resolver.json`, a guard `leaveOutChoice` in `cmd/generate/main.go` that leaves both out of the two generated files, and tests.

Your scratch copy is ready and yours alone: /home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/mut (Go module root, the project at that commit). Make every change there. Write nothing anywhere else, and nothing in the repository: no edit, no commit, no git command that changes state. Do not read the other files of that tmp folder. No web, no Figma, never read `assets/`.

Do this: choose six small faults, each of the kind a tired person makes in a review (a value changed, a condition inverted, an element left out, two lines swapped, a wrong file named), that a reader could miss and that would matter to whoever uses the tokens or runs the generator. Spread them: at least two in `cmd/generate/main.go`, two in the data (the token files or the resolver document), and one in `README.md`, `CHANGELOG.md` or a description. Choose those you believe the tests may NOT see, after reading the tests. For each, alone: apply it, run the unit tests, note the result, restore the file (keep a clean backup copy inside your folder's parent is not allowed: copy the originals to `mut/.orig/`).

To run the unit tests: `. /home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/env && cd /home/andreaaazo/.claude/jobs/3f3ad0ec/tmp/mut && go test ./...` (seconds; it puts the pinned Go and browser on the PATH). One run at a time: the computer is shared. First run it with no fault, and say that it is green.

Reply, as your final message, with one row per fault: M1 to M6, the file and line, the exact change (old text, new text), and "killed by <test names>" or "survived", with the first line of the failure. Then one line for each survivor on what a reader or a user would get wrong. Nothing else.
````

### Reply M

````text
**With no fault, the scratch copy is not green.** `go test -count=1 ./...` fails 2 tests, both in `fonts`:
- `TestEachFamilyHasItsLicense`: `fonts_test.go:98: open ../../REUSE.toml: no such file or directory`
- `TestTheRepositoryHoldsNoOtherFont`: `fonts_test.go:190: git [rev-parse --show-toplevel --show-prefix]: exit status 128`

The cause is where the copy sits: no `REUSE.toml` above it, and no git. `go test ./fonts`, run read-only in the worktree at `dab4f744`, passes. These two fail in every run below, so "survived" means that nothing else failed.

**Result: 5 survived, 1 killed.** M3, M5 and M6 are faults in prose. From reading the tests, I found no single motion value, alias or default I could change unseen.

| # | File and line | Old → new | Result |
| --- | --- | --- | --- |
| M1 | `cmd/generate/main.go:213` | `maps.Equal(other.Input, input) &&` → `other.Input[themeName] == input[themeName] &&` | survived |
| M2 | `cmd/generate/main.go:125` (`deriveSheet`) | `resolveRoles(dir, sheetName)` → `resolveRoles(dir, viewsName)` | survived |
| M3 | `tokens/motion/moving.tokens.json:38` (description of `motion.line.start`) | "to the far side of each line" → "to the near side of each line" | survived |
| M4 | `tokens/armorer.resolver.json:88-90` (`resolutionOrder`) | `#/sets/constant` moved from second place to last, after `#/modifiers/motion` | killed by 38 tests, among them `TestGeneratedFilesAreInLine`, `TestTokensAreTheSignedOnes`, `TestModifiersAreTheSignedOnes` and `TestLessMotionHoldsOnAMediumThatMoves`. The reader refuses the document. First line: `main_test.go:464: read the tokens: dtcg: Unsupported in armorer.resolver.json at /resolutionOrder/5: set after a modifier` |
| M5 | `CHANGELOG.md:42` (the choice `motion`) | "With none made, full." → "With none made, reduced." | survived |
| M6 | `tokens/motion/constant.tokens.json:6` (description of `motion.fade`) | "What may fade and holds no words:" → "What may fade and holds words:" | survived |

**What each survivor would get wrong**
- **M1:** the guard accepts a less-motion view that matches any kept view of the same theme, even one of another context or medium. I tried it with `reduced` alone also taking the state colours of the sheet. The original refuses both files; with M1 both are written, identical to the committed ones, so the changed colours are dropped with no error. The fixtures of `TestRunRefusesLessMotionThatChangesMore` never give a less-motion view the tokens of another context or medium. In the real token files, `TestTokensAreTheSignedOnes` should still catch such a colour (not run).
- **M2:** nothing is wrong today, because both files leave out the same groups. The day one of them starts to hold the motion, editing the sheet's line in `isLeftOut` would do nothing, and editing the views' line would change the sheet too.
- **M3:** a reader would draw each line one line-width (1 px) too far out at its start. It would also contradict `constant.tokens.json`, which says "far side" for the same distances.
- **M5:** a product that never passes the choice would believe it gets the still motion. It would get the full one, also for readers who asked their system for less.
- **M6:** a reader would fade text, which is what the rule forbids. The README lists what fades but never says "no words", so nothing there corrects it.

All files are restored and compared equal to their originals, which stay in `mut/.orig/`. The repository is unchanged.
````
