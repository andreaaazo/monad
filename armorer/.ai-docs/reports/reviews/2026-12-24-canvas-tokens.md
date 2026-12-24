<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of canvas tokens, 2026-12-24

- Skill: /revisiona
- Commit: `fe93b72e`, in the worktree `.claude/worktrees/canvas-tokens`, on `49c40ff4`. The default branch is at `9d786ccc`, one commit ahead.
- Reviews: the whole change of that worktree, `feat(armorer): add the measures of a slide, a cover and a sheet`, the one increment of `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`.
- **The author and the reviewer are the same session.** So the judgment comes from two critics with an empty context. They got the code, the design and the bar. They did not get the report of the author, the faults it had tried, or the earlier review of the design. Every finding of theirs is here, with the answer of the author beside it, also where the two disagree.

## Verdict

- **Ready with fixes.** Nothing is blocking. Two important findings stand: a wrong sentence in the README, and a test of the changelog that checks one way only. Each has a fix that was tried.
- The 21 values, the names, the choices and the style sheet are what was signed.
- Level: full, since the change publishes token names. This is the first review of the code; the design had its own.

## Findings

Gravity by the "Scale of gravity" of the checklist. `source/fixes.diff` fixes findings 1 to 8 together. It applies on `fe93b72e` and on its merge with `9d786ccc`; on both, the seven packages of `cmd/`, `internal/` and `tokens/` pass, and golangci-lint finds nothing on the first. From the root of the repository:

```sh
git apply armorer/.ai-docs/reports/reviews/2026-12-24-canvas-tokens/source/fixes.diff
```

### 1. The README calls empty the space where the node and the line stand

- **Where:** `README.md:43`, "beside the column stand three nodes of empty space".
- **What breaks:** people outside read this to draw a canvas. In the three signed drawings the node and the line stand in the middle of that space. Whoever follows the README leaves it blank, and has no place for them.
- **Fix:** say that the proof starts three nodes after the column of the claim, and that the node, and the line down from it, stand in the middle of that space.
- **Check:** the new words, read against `slide-water.png`, `cover-result.png` and `sheet-garden.png` of the third composition. They hold on all three. No test reads them (finding 6).
- Important; verified. Found by critic A.

### 2. The test of the choices checks one way only

- **Where:** `tokens/tokens_test.go:403`, `TestChangelogNamesTheChoices`.
- **What breaks:** the test asks that each choice of the document is in the changelog, and never the opposite, nor under which heading. Five faults pass: a value that does not exist; a value of another choice; a choice that does not exist; the entry of `medium` under "Removed"; a later line that removes `slide`. A product would write a choice that selects nothing. Nothing is wrong in the changelog today, but `slide` and `cover` are one-way names from 1.0.0.
- **Fix:** read the choices as the names of the tokens are read: both ways, by heading and by release. The helper that does it for the names is there already, `namesThatStand`.
- **Check:** `source/faults.py`, whose output is `source/faults.txt`. Of its seven faults of the changelog, two are refused on `fe93b72e`, and all seven with the fix.

  ```sh
  mise exec -- /usr/bin/python3 -I .ai-docs/reports/reviews/2026-12-24-canvas-tokens/source/faults.py .
  ```

- Important; reproduced. Found by critic B, and in part by critic A, who called it minor.

### 3. The README does not say that the node includes its ring

- **Where:** `README.md:42`, "the violet node, its ring and the line".
- **What breaks:** read as sizes to add, a node of a slide becomes 30 px instead of 24.
- **Fix:** "the violet node with its ring, the ring alone, and the line".
- Minor; the text is verified, the wrong reading is inferred. Found by both critics.

### 4. No doc says that a renamed medium is an exception to "one file"

- **Where:** `.ai-docs/code/tokens.md:42`; `tokens/tokens_test.go:556`, `TestEachMediumIsOneFile`.
- **What breaks:** after 1.0.0 a renamed medium keeps two names over one file (ADR 0078). The test refuses that, and its message sends to a second file.
- **Fix:** the doc names the exception, and says that the test learns the pair with the rename. The test does not change now: code for a rename that nobody asked for would be speculative (principle 10), and it fails loudly on the day it matters.
- Minor; reproduced. Found by both critics.

### 5. Two docs promise a refusal that does not always come

- **Where:** `.ai-docs/code/cmd.md:25`, `internal/css` "refuses by name … a new group"; `.ai-docs/code/tokens.md`, "A group or a medium more".
- **What breaks:** a new group of colours is written in the style sheet. A new group that only a slide or a cover has is dropped with no word, since the whole view is left out. Only `TestEachFileHoldsItsOwnKind` refuses the two, and the next author has to extend its list.
- **Fix:** both docs say what happens, and `cmd.md` names that test.
- Minor; reproduced. Found by both critics.

### 6. The sums of the README are held by no test, and the list does not say so

- **Where:** `README.md:43-44`; `.ai-docs/code/tokens/tests.md`, "What no test holds".
- **What breaks:** "three nodes" changed to five, or "four times" to nine, passes. So do the sizes of the canvases.
- **Fix:** the list names it. The README no longer repeats the sizes, which the tokens hold. A test of the two sums would ask for one wording.
- Minor; reproduced. Found by the author, before any reply, and by critic B. The author had also counted the changelog; the list already covers it.

### 7. The grammar takes any second word in the name of a measure

- **Where:** `tokens/tokens_test.go:739`, `isRoleName`.
- **What breaks:** `mark.node.width`, `layout.brand`, `layout.dark` and `layout.canvas.depth` pass the grammar. The signed table still refuses them, so only a name signed by mistake would enter.
- **Fix:** only `height` and `width` may follow a part of `layout`, nothing may follow one of `mark`, and no name holds a theme or a context, as it holds no medium. The doc says that the parts are open.
- **Check:** four more names in `TestRoleNamesFollowTheGrammar`, all taken on `fe93b72e`.
- Minor; reproduced. Found by critic B.

### 8. The doc does not say what a group of two types needs

- **Where:** `.ai-docs/code/tokens.md`, "A group or a medium more".
- **What breaks:** the edges of the space hold lengths and a line. `TestEachFileTypesItsGroups` wants one type for a group, and #264 now lets the reader load that file.
- **Fix:** the doc says that the test learns to read the types on the tokens.
- Minor; reproduced on the merge with `9d786ccc`. Found by the author.

### 9. One text conflicts with the default branch

- **Where:** `.ai-docs/topics/design/space.md`, with #264. Nothing else conflicts, and the merged code passes its tests.
- **What breaks:** the text of the default branch says that `medium` is built with `wide` and `sheet`, which this change makes false.
- **Fix, for `/consegna`,** which merges and resolves the conflicts. The joined text says three things: the reader reads a `strokeStyle`; `medium` is built but for `narrow`; what a new group must bring is in `.ai-docs/code/tokens.md`.
- If `7fdce713`, the colour of the step, enters first, the changelog and four more docs conflict too, and the measures of contrast are 2232, not 2184: 93 pairs on 24 views.
- Minor; reproduced. Found by the author.

### Rejected

- **A6, minor: "the commit carries facts of another work"**, the "VM" of the covers and the open point on "86,776". The author does not agree: both answer the request that started this work, which said that a cover of the disks says "VM", and to report "86,776" without forcing it. `CLAUDE.md` asks to write a decision in the turn it is taken. The critic is right on one thing: a revert of the tokens would take the two facts away too.

## After the fixes

- `/implementa` makes the fixes, then `/consegna`: the rules ask for no new review after a "ready with fixes" (ADR 0016; "The next step" of `.ai-docs/skills.md`).
- That run keeps the level of this review, full. So it launches a mutation trial on the new diff, and no other critic is owed.

## Doors

- **The seven names of the measures:** one-way from 1.0.0. The plan is there: the user's yes (ADR 0065), a changelog line until then, then an alias marked `$deprecated`, which the reader must learn first.
- **The choices `slide` and `cover`:** one-way from 1.0.0. The plan is there (ADR 0078): two names over one file for one major version. Finding 4 writes down what it asks of the test.
- All the rest is two-way: a revert of one commit gives the tree of `49c40ff4`.

## Since the last review

`.ai-docs/reports/reviews/2026-12-24-design-canvas-tokens.md`, of the design, "ready with fixes", 17 findings:

- The report of the author gives each as done, or as nothing to build. This review found one that was done in part: the test of the choices, finding 2 here.
- The critics, who had not read that review, confirmed on the code the fixes they met: the generator names a refused view, the measures are left out on the sheet alone, each canvas has one file with its seven measures, and the list of the views is compared with the document.

## Checks

- The fast checks on `fe93b72e`: exit 0.
- The unit tests, `task test:unit`, on `fe93b72e`: exit 0, 8 packages.
- The merge with `9d786ccc`, in a scratch copy: `go vet`, and the tests of the seven packages of `cmd/`, `internal/` and `tokens/`, pass.
- Left to CI: the whole `task --dir .. verify`, on the pull request.

## Independent critique

- Level: full, because the change publishes token names.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 6 findings: 5 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 150,614 tokens, 2.3 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 116,847 tokens, 2.8 minutes.
- Author: findings 6, 8 and 9, written down before a reply arrived. Findings 1 to 5 and 7 come from the critics alone: the author had missed both important ones.
- What the critics did not get: the two reports named above. Critic A saw their file names, and that ADR 0078 quotes a finding of the review of the design. Both say that they opened neither.
- The briefs and the replies, word for word but for the paths of the machine: `.ai-docs/reports/reviews/2026-12-24-canvas-tokens/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | `source/system.css:28` and `source/shape.py:41` of the third composition put the node and the line at half the gutter; the three drawings, looked at, show it | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": "A rule that a doc gives to copy is tried as its reader copies it". The author had checked the sum, and not the drawing |
| A2 | Accepted: finding 3 | the README, and the description of `mark.node` | |
| A3 | Accepted: finding 4 | run again: `deck is in medium/slide.tokens.json, want medium/deck.tokens.json` | |
| A4 | Accepted: finding 2 | run again: the tests pass with the entry under "Removed" | |
| A5 | Accepted: finding 5 | run again: `--chart-line` is written in the style sheet; a group of a slide changes nothing, exit 0 | |
| A6 | Rejected | the request that started the work, and `CLAUDE.md`, "`.ai-docs/` is Claude's": a decision is written "in the same turn". Above, "Rejected" | |
| B1 | Accepted: finding 2 | run again: (a), (b) and (c) pass; with the fix, each is refused | `bar:` the line under "To decide". No case can hold it: `.ai-docs/evals/` has no seeded change yet. `source/faults.py` proves it |
| B2 | Accepted: finding 4 | as A3 | |
| B3 | Accepted: finding 5 | as A5, with a group of a slide | |
| B4 | Accepted: finding 6 | run again: "five nodes" passes | |
| B5 | Accepted: finding 3 | as A2 | |
| B6 | Accepted: finding 7 | run again: the four names are taken; with the fix, refused | |

### To decide

- **Does "Tests" of `.claude/skills/revisiona/checklist.md` gain a line on a text compared with the data?** The fault is B1, and M4 of `.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens.md`, of the same family. Recommended: yes, one line in the place of the one that report left waiting. **Waiting for the yes of the user,** and not refused: the manager session, on the user's delegation, chose to keep it out of the bar until then, and takes it to the user. It holds nothing of this change back. The line, word for word:

  ```markdown
  - A test that compares a text with the data goes both ways, and reads where each name
    stands: the entry that speaks of it, and its heading, as "Removed".
  ```

### Rebuttal

None: the one rejected finding is minor.

### The runner-up of both critics

Both name the same other way: `internal/css` learns what a canvas is, gets every view, and refuses by name what it cannot draw. Finding 5 could then not exist. Both say that the way chosen is still defensible, since no canvas has a style sheet yet. It is for the increment that draws the pieces.

## Sources

Read on 2026-12-24:

- The commit, whole; the design, its review and the report of the author; ADRs 0053, 0054, 0065, 0067, 0076 and 0078; the docs of the paths it touches.
- The signed files, sources and drawings of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/`.
- The default branch at `9d786ccc`, and `7fdce713`, not merged yet, for the conflicts alone.
- Tools: Go 1.27.5 and golangci-lint 2.16.0, as pinned; git; Python of the machine for the faults.

Not verified:

- That a reader outside understands the new words of the README: nobody outside has read them.
- The merge with `7fdce713` beyond its list of conflicts: its tests were not run with this change.
- The browser on the runner of CI.
