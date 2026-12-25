<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the cleanup of the test suite, word for word

The brief and the reply of the critic. The verdicts are in the report beside this folder.

## Brief

> You are an independent critic of one change of Armorer, the design system in `armorer/` of this repository. You did not write it.
>
> Read first, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/test-suite-cleanup/armorer` (all paths below start there):
>
> 1. `CLAUDE.md`; then the bar, whole: `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, and the ADRs in force of the paths touched, by `.ai-docs/decisions/README.md` (0117 for the resolved views, 0039 for the browser test, 0001 for the skills).
> 2. The docs of the paths, before their code: `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/fonts.md`, `.ai-docs/skills.md`.
> 3. The change, whole: `git diff HEAD`, and the new folder `.ai-docs/reports/reviews/2026-12-25-implementation-test-suite-cleanup/`, which holds only the script of the seeded faults. The report of the implementation is not written yet.
> 4. What was agreed: proposals 1 to 4 of the audit, in another branch: `git show docs/audit-the-armorer-tests:armorer/.ai-docs/reports/quality/2026-12-25-armorer.md`, sections "Proposals" and "To decide". The audit counted 24 views; the default branch has 60 since, with the choice `motion`.
>
> The change removes seven tests, moves what they held into others, holds the selectors and the links of `README.md`, gives a message in place of a panic, and changes one line of the skill `/implementa`. The new text of that line was given word for word and decided by the session `manager-sessioni-claude`, delegated by the user: judge whether it was carried over exactly, whether the rest of the docs and skills agree with it, and what it leaves uncovered; do not reopen the decision.
>
> The question: find what is wrong. Each finding with evidence anyone can rerun. Look for a fault that a removed test would have caught and that nothing catches now; an input that makes a new check pass when it should fail, or fail when it should pass; a name, a message or a comment that says something else than the code does; something agreed and not done, or done and not agreed. Judge the fidelity of the docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise.
>
> Limits: no WebFetch, no long test, nothing written in the working tree. For a trial use one scratch copy, in `/home/andreaaazo/.claude/jobs/4ecc6d14/tmp/critic`, made with `git clone` of the worktree and `git diff HEAD` applied to it, with `GOCACHE=/home/andreaaazo/.claude/jobs/4ecc6d14/tmp/critic/gocache`, `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/4ecc6d14/tmp/critic` and `nice`, one run at a time: the machine is shared. The unit tests: `mise exec -- go test ./tokens ./fonts` in `armorer/` of the copy. Never open `../assets/`, nor the repositories `Myndex/SAPC-APCA` and `apca-w3`, copies on the machine included. Stop only programs you started.
>
> Return each finding with its number, its gravity (blocking, important, minor), its file and line, the evidence with the command and its output, and the fix you propose. Say also what you tried and found right, in one line each.

## Reply

> - **Given:** the uncommitted change on `a1f75564`, the script `faults.py`, the audit in branch `docs/audit-the-armorer-tests`, and the bar. **Not given:** the implementation report. A file `2026-12-25-implementation-test-suite-cleanup.md` appeared in the worktree while I worked; I did not read it. I skimmed ADRs 0039 and 0117 (long lines cut at 600 characters), and read 0001 only by its row in the register.
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. Every trial ran in the scratch folder `.../tmp/critic`, which I have since emptied. I wrote nothing in the working tree.
>
> **Verdict of the critic:** no blocking finding. I found no fault that a removed test caught and nothing catches now. Two important findings concern the docs; the rest are minor. All paths are from `/home/andreaaazo/Dev/monad/.claude/worktrees/test-suite-cleanup/armorer/`.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **"Four tests that copy a text are from before" is false: there are at least six.** The two missing are `TestReadersOfTheViewsAreToldEachChoice`, which this change edits, and `TestViewsSchemaSaysWhatAColorHolds`. Both compare whole sentences word for word. The next audit is meant to count these tests against "four", and a reader will take the list as closed. | important | `.ai-docs/code/tokens/tests.md:243-246`; `tokens/views_test.go:266` and `:354`. Trial 1: "Take evidence, unless the work is a product or carries the brand" became "Take evidence, but for a product or a work that carries the brand", in both `README.md` and the schema. Result: `FAIL: TestReadersOfTheViewsAreToldEachChoice`, alone. Trial 2: "The space of the components." became "The space that the components are in." Result: `FAIL: TestViewsSchemaSaysWhatAColorHolds`, alone. | reproduced | a harmless rewording that leaves those two green |
> | 2 | **`.ai-docs/code/internal/views.md` still argues for the rule just retired, and the change does not touch it.** It says "What a reader is told is held too, word for word", and gives as reason "Held in pieces, what stood between two of them, or after the last, was free". `tests.md:240` now says "Words get no test of their own". Whoever adds a medium or a type to the views reads `views.md` first and is told to copy the text again. | important | `.ai-docs/code/internal/views.md`, "The tests", last item. `git diff HEAD --stat` does not list the file. | verified | a line there that says these copies are from before and are no pattern |
> | 3 | **The mutation trial still pushes towards the test that copies a text.** `/implementa` tells the author to rerun each survivor of that trial. `critique.md` gives a survivor two outcomes only: "accepted with the test that kills it, or rejected with the job that sees it". A changed sentence has neither under the new line. The audit names this loop as the cause ("the mutation trial seeds a fault in a sentence, no test sees it, and a test is written"). | minor: it is outside the text that was decided, and needs a yes | `.ai-docs/critique.md:110-114`; the audit, proposal 4, "Why they grow without end" | verified on the texts; the effect is inferred | a line that gives a survivor made of words a third outcome |
> | 4 | **The new line sends words to "what no test holds", and that list omits many instructions of `README.md`.** I turned three round at once: "Never take a ring away" to "Take a ring away"; "Nothing goes inside a Brand section" to "Anything goes"; "never with `color-scheme`" to "or with". All tests stay green, and the list names none of the three. The gap is older than this change, but the list is now the only net the rule leaves for words. | minor | `go test ./tokens` on the three edits: `ok`. `tests.md:207-239` has no entry for "Colours in a web page" or for the bullets of "Links and native controls". | reproduced | an entry of the list that covers them |
> | 5 | **`TestReadmeLinksToWhatIsThere` does not hold "every link", and refuses good ones.** It passes a broken reference link (`[more][x]` with `[x]: docs/none.md`), and a link to a "heading" that is only a comment in a code block. It refuses any web address, a link with a title, and a heading with a hyphen or a colon. The doc admits one limit only, a heading of another file. The first `https://` link will fail with a message that misleads. No link of `README.md` is in these forms today. | minor | `tokens/views_test.go:510-535`, `tests.md:134-135`. Reference link: `ok`. Comment in a code block: `ok`. Web address: `stat ../https:/www.designtokens.org: no such file or directory`. Title: `stat ../CHANGELOG.md "Changes": no such file`. `## First-run: its goal`: `README.md has no heading "first run its goal"`. | reproduced | the same inputs with the opposite results |
> | 6 | **The message of `TestTheViewsOfTheTestsAreEveryChoice` does not say what is wrong.** "the document less the tests gives -1, want 0" makes the reader work out a sign. The removed test said "is read by no test". Principle 5 asks each message to say what failed. With one choice more, both signs come out mixed, a line for each view. | minor | `tokens/tokens_test.go:120-124`. A choice `density` added gives `map[context:brand medium:cover ...]: the document less the tests gives -1, want 0`, and others with `gives 1`. | reproduced | — |
> | 7 | **A panic of the same kind stands in the next test.** `TestViewsSchemaTakesTheChoicesOfTheDocumentAlone` reads `choice.Enum` with no check, so a choice written as `null` in the schema stops the whole program. Fault N42 of the author's own script shows it. The input is unlikely, and `tokens.md:229` speaks of the other test, so its words are true. | minor | `tokens/views_test.go:394-402`. N42 on the changed tests: `panics: ['tokens.TestViewsSchemaTakesTheChoicesOfTheDocumentAlone']`. | reproduced | N42 with no panic |
> | 8 | **The name `TestReadmeRulesHoldUnderTheseConditionsAlone` no longer says all it holds.** It now also closes the list of the selectors, and its constant `states` holds `::placeholder` and `::selection`, which are no states. | minor | `tokens/sheet_test.go:132-166` | verified | — |
> | 9 | **`faults.py` cannot run from this branch alone.** It imports `written.py` and `run_written.py`, which exist only in the audit branch. Its header names the audit by its date and does not say that. | minor | `source/faults.py`, the header and the imports. `git ls-files .ai-docs/reports/quality` lists nothing here. With the folder taken from the other branch it runs. | reproduced | the audit being merged first |
>
> **Fixes proposed**
>
> 1. Name all six tests in `tests.md`, or state the criterion that makes them four. Check whether "each is the only one to see its sentences turned round" is true of the two added.
> 2. Add to `views.md` that these copies are from before the decision, and that a new sentence gets no copy.
> 3. Propose to the user one more outcome in `critique.md`: a survivor that changes only words is accepted when the doc of its path names it among what no test holds. Do not add it without a yes.
> 4. Add one entry to the list: the advice in "Colours in a web page" and in "Links and native controls", beside what the tests read.
> 5. Narrow the sentence to "each inline link of `README.md`", and name the forms that the test refuses or does not see. More code is not needed today.
> 6. Use two messages: "%s is read by no test" when the count is above 0, and "%s is read by the tests, and the document has it not, or they read it twice" when it is below.
> 7. Use the same guard as in the test above it, or leave it and say so in the report.
> 8. Move the selectors into a test of their own, or rename the test and the constant.
> 9. Say in the header which branch or report holds the folder, or ship after the audit.
>
> **Runner-up: keep the seven tests.** Its best case is the five "takes the file" tests. They cost nothing, and with the file broken the old suite still tried each edge, where `takes` now stops at the first error. It does not win: the edges start from that same file, the message of the schema is the same, and the doc states the stop.
>
> **Right as it is**
>
> - The unit tests of `tokens` and `fonts` pass on the changed tree. The Go linter gives `0 issues`, so the `nolint` lines left in `neutral_test.go` are still used.
> - The line of `/implementa` is the decided text word for word (compared by script, with spaces and quote marks normalised). Its entry in `.ai-docs/skills.md` is true.
> - `TestNeutralRuleGivesTheSignedSteps`: with the peak of chroma raised by 10% and nothing generated again, `TestGeneratedFilesAreInLine` fails. With Paper White changed by hand (D17), that test and `TestTokensAreTheSignedOnes` fail.
> - `TestContrastSchemaTakesTheRules`: with an unknown member in the pairs (E01), `TestContrastSchemaTakesItsEdges` and three more fail.
> - The other four "takes the file" tests, fonts included: read, not seeded. Each merged test validates the same file against the same schema.
> - `TestEveryViewOfTheDocumentIsRead`: the merged test catches a view read twice (V08), which the old suite let pass, and also V09, V12 and a choice more.
> - The panic of `TestReadersOfTheViewsAreToldEachChoice` is gone: two runs with a fourth choice gave no panic and "the schema does not name the choice density".
> - The selectors: S01 to S16 are all caught, and S20 by the browser. S01, S02 and S10 to S16 are seen by the new list alone. The harmless H01 to H05 stay green. S17, S18 and S19 survive, and the doc names each.
> - Rules I broke by hand were caught by the browser test: a wrong ground of the selection, two selectors swapped, a ring of 0 px, and `.button[disabled]`.
> - The links: L90 to L94 are all caught.
> - No doc in force and no ADR names a removed test; only old reports do.
>
> **Not run:** the faults of the audit after E01, V01 to V07, V10 and V11, N12 to N41, and the single links L01 onward on the changed tests, for the limit on time; the whole fast checks and the verify.
