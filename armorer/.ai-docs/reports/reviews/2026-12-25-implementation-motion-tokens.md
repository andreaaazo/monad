<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of motion tokens, 2026-12-25

- Skill: /implementa
- Commit: `dab4f744` in the worktree `.claude/worktrees/motion-tokens`, which the critics read; `f7ec5ce2`, the fixes of their findings; `11042939`, the merge with the default branch at `9f8b84ed`.
- Answers: the one increment of `.ai-docs/reports/designs/2026-12-24-motion-tokens.md`, as "The plan, corrected" of its review, `.ai-docs/reports/reviews/2026-12-24-design-motion-tokens.md`, has it.

Words used here: a *dose* is how much a view moves, *still* or *moving*. A *view* is one choice of `theme`, `context`, `medium` and `motion`. A *fault* is a small change made on purpose, to see whether a test fails. The *guard* is `leaveOutChoice` of `cmd/generate`: it takes the choice `motion` out of a generated file, and stops when a view it drops differs from the ones it keeps.

## Agreed

- `feat(armorer): add the motion tokens`, whole: the draft `source/motion-tokens.diff` of the design, then `source/fixes.diff` of the review. Both applied with no fuzz over the default branch at `e673e84e`.
- Level: full. The names of tokens are published, and a run that makes the fixes of a review has at least the level of that review.
- Started by the manager session, `manager-sessioni-claude`, on the user's delegation. Its four answers on the design stand: `motion` last, `moving` alone in Product and Brand, no `motion` in `contrast.schema.json`, the names as signed.
- **`narrow`, of the type, entered first** (#283), as the manager session chose. This work merged it: seven files stopped, as "The plan, corrected" and the session of the type had said, and both sides stay in each. The views that the tests read are 60. The document keeps the order `theme`, `context`, `medium`, `motion`.
- **The test of the 28 px is not here.** It reads `type.body`, which `narrow` does not bring. It goes to the styles of the type (the manager session decided): `.ai-docs/code/tokens.md`, "The lines of each work".
- **After the critics, the manager session changed one rule:** a test that copies a text word for word turns red at each harmless rewording, four of four in the trial of the session on the tests, whose report this run did not read. A test holds what a sentence takes from the data or the code, both ways, and the review reads the words. It decided so on the user's delegation. This undoes a part of finding 1 of the review, which wanted the paragraph held whole.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The motion as data: what no dose changes, the two doses, the curve | `tokens/motion/*.tokens.json`, `tokens/primitive.tokens.json` | without them 26 tests of `tokens/` fail. The signed files differ in what was agreed alone: no signature, and the words of the group of `moving` (critic B, compared) |
| 2 | Done. The choice `motion`, last: `full`, the default, and `reduced` | `tokens/armorer.resolver.json` | `TestModifiersAreTheSignedOnes`, `TestLessMotionHoldsOnAMediumThatMoves`: both red with `motion` before `medium` |
| 3 | Done. Both generated files leave out `motion.` and the choice, with the guard | `cmd/generate/main.go` | with the new data and the old command, `TestGeneratedFilesAreInLine`, `TestRunLeavesOutTheMotionAndItsChoice` and each case of the guard fail. The three generated files keep their bytes |
| 4 | Done. What the words promise: no wait, no time under 0 nor over 300 ms, 200 with less motion; the cuts; the lines; the curve | `tokens/motion_test.go` | each limit gutted alone, `source/faults.txt`: red |
| 5 | Done. The words for who builds | `README.md`, `CHANGELOG.md` | `TestReadmeNamesEachMotion`, `TestReadmeListsWhoMoves`, `TestDocumentNamesTheDoseOfLessMotion`, `TestChangelogNamesTheDefaultOfEachChoice`: nine faults in the names, the choices and the lists are red, and a harmless rewording is green |
| 6 | Done. The docs of each path, `CLAUDE.md` with `AGENTS.md`, ADR 0125 | `.ai-docs/` | read against the code by both critics |

What differs from the draft:

- **`README.md` gives each rule whole,** as the descriptions of the tokens do: what fades holds no words, and may be a fill; the clearance is kept from an icon and a focus ring too; where a distance is measured from; what `motion.leave` is for (finding A1).
- **The cases of the guard are a test of their own,** `TestRunRefusesLessMotionThatChangesMore`: seven faults on both files, each with the whole message. In the table of the draft a message was read by its start, and its last letter could change unseen.
- **No test copies the words any more.** The draft held the paragraph of `README.md` and the description of the choice whole. Now a test reads in them each name, the choice `reduced`, who moves, and the dose of less motion.
- Three more tests: each motion stands in its own file (B1), the changelog names the default of each choice (M5), and a name of each group is read in a description.

Doors: the names, the choice and its place are one-way from 1.0.0, with their alias and their version in the design. **The yes of the user on them is due before 1.0.0**, by "Open points" of `.ai-docs/topics/design/motion.md`. Nothing is released, so today each is two-way.

## Mutation trial

A subagent in its own copy, with the faults of the author unread. Six faults, five survived. Each was planted again here.

| # | Fault | Now |
| --- | --- | --- |
| M1 | the guard compares the theme of two views, and not the context nor the medium | caught by two new cases of `TestRunRefusesLessMotionThatChangesMore`, "the colors of another medium" and "of another context" |
| M2 | the style sheet reads the list of the views | survives: the two lists are equal until a group enters one file alone, and then one file is wrong. `.ai-docs/code/cmd.md` names it |
| M3 | the description of the starts says "the near side of each line" | survives, as words: `README.md` gives the rule too now, and the review reads both. `.ai-docs/code/tokens/tests.md` names them among what no test holds |
| M4 | the set `constant` after the modifiers | caught at once by 38 tests |
| M5 | the changelog gives `reduced` as the default | caught by `TestChangelogNamesTheDefaultOfEachChoice` |
| M6 | the description of the short fade says "holds words" | as M3 |

Its copy had no git and no `REUSE.toml` above it, so two tests of `fonts/` fail there with no fault too. They read neither the tokens nor the command, and pass in the worktree.

### The faults, seeded by script

| Faults, each alone | Seen | Not seen | Does not build |
| --- | --- | --- | --- |
| Data: a value, a name or a reference changed, 242 | 242 | 0 | |
| The command: `cmd/generate/main.go`, 45 | 26 | 0 | 19 |
| Form: the guard, the lists, the files, the order, the words, the tests, 80, by `source/faults.py` | 75 | 5 | |
| The type of a group taken away or changed, 55 | those that the old test refused | none of those | |

- `list.py` of the review lists the first two from the diff. They ran on the code of `dab4f744`; the data and the command have not changed since, but for the constant `narrowName` that the merge brings.
- `source/faults.py` ran on the merge, over the default branch: `source/faults.txt`. The five that no test sees:
  - the guard called after the views that the style sheet does not draw: it loses nothing that the sheet holds, and the views still check a slide and a cover;
  - the sheet reads the list of the views (M2);
  - Product names `still` before `moving`, as signed: the reason why the line is not there;
  - the set `constant` before the primitives: the two share no name;
  - the limit on a time moved from 0 to a tenth of a millisecond under it: the example past the edge stands just there.
- The two lines of that list that are no fault, the change as it is and a harmless rewording of `README.md`, are green, as they should be.
- **Words**: 129 clauses can go with every test green, for 107 in the review: the new rule. With all of them out at once, a test fails.
- **Tests**: their numbers and their lines were changed one by one too. That run showed one test that passed with the document unread, `TestDocumentNamesTheDoseOfLessMotion`: fixed, and red now in that case. Every session on the machine stopped halfway, and the run went on from where it was. What is left unseen is a line that reports a fault, an example that stays on its side of a limit, or a count.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, for who writes tokens. Nothing is deployed, and no generated file changes: nothing moves yet.
- After it, from `armorer/`: `task test:unit` and `task generate:check`, both green here.
- The signal to go back: `task generate:check` red on the default branch with no token changed.
- **The styles of the type come after it**, and bring `source/line-of-the-text.diff` of the review, which ties the 28 px to one line of the text. It applies over the merge (tried, with fuzz on the imports).

## Checks

- The fast checks on the merge: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: nine packages green, the browser test included. `./tokens` takes 4 to 6 s here, on a machine that other sessions load: nobody timed it on a quiet one.
- The title `feat(armorer): add the motion tokens`: accepted by `task lint:title`.
- Only CI shows: the tests of every module of the repository together.

## Verified

- Figma, read again on 2026-12-25 for the review: no difference from the signed motion.
- The drafts of the works that follow, laid over the merge: `space.diff` stops on two pieces, `data.diff` on two, `pairs.diff` of the type on none, `styles.diff` on 14. `.ai-docs/code/tokens.md` says each. With the width of a window in the sample folder, the case of the motion that the space stops is mended (tried).
- The half step in the generator: with the call of the guard alone taken out, the style sheet stops, and the views are written, one for each choice of `motion` too. `.ai-docs/code/cmd.md` says it now (B2).
- Tools: Go 1.27.5, golangci-lint 2.16.0, `chrome-headless-shell` 159.0.8154.112 and Python 3, all from the machine, by the Taskfile of the project.

Not verified:

- How many tests each later work stops with the motion there: the counts in `.ai-docs/code/tokens.md` are from before it entered, and say so.
- The measure behind the new rule, four of four: it is of the session on the tests.
- What a line looks like: nothing is drawn before the increment of the style sheet.

## Way back

`git revert` of the one commit. No product reads the tokens, and no generated file changes. Once the style sheet of the motion reads them, fix forward.

## Independent critique

- Level: full, because the names of tokens are published, and the review it answers was full.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 147,300 tokens, 3 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 143,917 tokens, 6.8 minutes.
- Trials: M1 to M6, above. Count M: 6 faults, 5 survived; 2 now caught, 3 named among what no test holds. Cost: 132,702 tokens, 4.2 minutes.

### Brief

Each is whole in `2026-12-25-implementation-motion-tokens/critique.md`.

### Reply

Each is whole in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important, fixed. `README.md` said that the lines "come and go"; by the signed words they come in both cases, and `motion.leave` closes the gap of what is gone | the descriptions of the tokens, `motion.md`, "The route". No test holds these words, by the rule above: the review reads them | `held:` `.claude/skills/implementa/SKILL.md`, "Write and prove": "A rule written in two places is whole in both". The author compared the fade and the clearance, and not the two events |
| A2 | Accepted, minor, fixed. ADR 0120 names a test that no longer holds the cases of the guard | read: only the case of the group `motions` is there. That ADR is on the default branch, so `.ai-docs/code/cmd.md` names the new test | |
| B1 | Accepted, important, fixed. A token of `constant` copied in a dose passed every test, and would take back what a medium gives; ADR 0125 said that a test saw it | planted again, five forms: green before, red now with `TestEachMotionStandsInItsOwnFile`. The ADR names it | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "a test that compares results cannot tell them apart, so it asks who set the value". The next rung, a test, is here |
| B2 | Accepted, minor, fixed in the docs | planted again on the merge: exit 0 and 60 views, each with `motion`; the tests of the views stop it | |
| B3 | Accepted, minor, fixed: `isDosed` and `isOnTheEdge`, with a literal on each side, and the test of less motion sets the choice itself | each gutted alone: green before, red now | |
| B4 | Accepted, minor, fixed: the same case for the views | the prefix with no dot in the list of the views alone: red now | |
| B5 | Accepted, minor. First fixed, by a test that read on into the next item; then the copy itself went, by the rule above, and the doc no longer says that the paragraph is held whole | a sentence added after the last: green, as `.ai-docs/code/tokens/tests.md` now says of all the words | |
| B6 | Accepted, minor, fixed: `encoding/json/v2` | the only import of the first version in the module; the tests pass | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The design, its review and their `source/`; the two reports of the foundations and their token files; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`; ADRs 0025, 0053, 0055 to 0061, 0065, 0117, 0120, 0121 and 0125.
- `cmd/generate`, `internal/dtcg`, `internal/views`, the tests of `tokens/` and the doc of each path, at `e673e84e`, at `dab4f744` and at `9f8b84ed`.
- The format and its limits on a time and on a curve: the sources of the design, not read again.
