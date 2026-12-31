<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the dim edge and of the veil, 2026-12-31

- Skill: `/revisiona`
- Commits: the dim edge of what does not answer and the veil behind a dialog, two commits over `aeaff519`, read as `5bd2f1ab` and `140b9e9a`. Their fixes were folded into each afterwards, so those two names are in no branch.
- The fixes of the findings below ship in the same two commits, by order of the session `manager-sessioni-claude`, for the user.

Words used here. The *veil*: the translucent colour over the page behind a dialog. *Lc*: the contrast of a colour on its ground, by APCA. The *dim* edge: the one of a control that does not answer, from Lc 30 to 40.

## Verdict

- **Ready with fixes, and the fixes are made here.** The colours, the limits and the rules hold. What failed was what the pages said, or left out, around them, and four sentences that no test held.
- Four findings are important, twelve are minor. None is blocking. One question stays with the user and holds nothing back: ADR 0164.
- Level: full, because two published tokens are added. First review of the two together; the veil had the critics of its first report.

## Findings

1. **`docs/space.md` did not say that the page fades behind a dialog.** (`docs/space.md`, "What is in front")
   - Who builds a dialog from that page, or a program that `docs/program.md` sends there, drew no veil, and did not learn that a menu, a pane and a popover have none. `.ai-docs/code/docs/motion.md` had named that section as its place, once the user answered.
   - Fix: one sentence in the item on the dialog, with its two tokens, held by `TestThePageOfSpaceTakesEachNameByItsUse`.
   - Important, verified. Critics A and B. The author missed it.
2. **`docs/colour.md` counted two places where a line has less than 45 on one side, and gave one of them the number of the other.** (`docs/colour.md`, "Contrast")
   - 38.3 and 42.9 are of the line of a progress bar. The line that a run of a chart stands on has 24 in light and **0 in dark**, and the page did not say it. The count was short too: the grey edge of a filled button has 33.9 in light and 41.9 in dark against its own ink, and the outer lines of a dialog 30.2, 27.2 and 26.2 over a filled button behind the veil.
   - Fix: examples with no count, each with its own number. `TestThePageOfColorGivesWhatMissesTheLeastContrast` measures the run too. **It found a number of ours wrong:** 24.0, where the question to the user and ADR 0164 said 24.2.
   - Important, reproduced from the HEX. Critics A and B, and the author, who had seen the count alone.
3. **The page could name the wrong edge for what does not answer, with every test green.** (`docs/colour.md`, "Lines and edges")
   - With `color.border.control.pressed`, or the live `color.border.control`, in that sentence, a reader draws what is off as loud as what is on.
   - Fix: `TestThePageOfColorTakesEachEdgeByItsUse`, seen to fail on the first of the two.
   - Important, reproduced. Critic B, and the mutation trial (M1).
4. **A most over the least of every other shape was refused by a line that no test held.** (`internal/contrast/pairs.go`, `ReadPairs`) With `==` for `>=` a file with a dim edge up to 60 was read. One case more. Minor: today's 30 and 40 are signed in `tokens/`. The mutation trial (M3).
5. **Five docs of `.ai-docs/` still said that one of the two pieces waits for the user, or is not built:** those of the pages of space, of motion and of the web, and `topics/design/motion.md`. Rewritten. Minor, verified: the next session would have asked again. Critics A and B.
6. **ADR 0164 asked a line for something "of its own strength" on its other side,** which its own case of the progress bar does not have, 38.3. Now: "something that stands on it, or that it crosses". Minor. Critic A.
7. **The schema still asked the contrast "against each color beside it".** Changed, then put back with 16: those are the words of ADR 0006, and they hold. Minor. Critic A.
8. **The test of the words behind a dialog counted the dim edge as a word.** It takes the pairs with a size now, as its neighbour does. No result changes. Minor. Critics A and B.
9. **A sentence on browsers with no `:modal` could help nobody:** they have no `light-dark()` either, so none of our colours. Taken away. Minor; the versions are of the data of MDN, as critic A read them, and no old browser was run. Critics A and B.
10. **"In forced colours the browser takes away every ground of yours" was false for the veil,** which stays, in the ground of the system. The page says it. Minor, drawn. Critic B.
11. **A test on what is no text now held a limit of words too.** It is `TestThePageOfColorGivesItsLimits`, and its doc names the four. Minor. Critic B.
12. **The changelog did not say that the words behind a dialog may have Lc 30 at the most.** Added. Minor. Critic B.
13. **Four texts could be turned round unseen:** what `dim` is, in the schema; that the main text fades too; that another dialog has no veil; the selector that the changelog names. A test holds each now. Minor. The mutation trial (M2, M4, M5, M6).
14. **The first report of the veil says that it is not in main.** It stays as it is, since a report is not rewritten; the one of today beside it says what changed. Minor. Critic A.
15. **A line of 137 characters in `docs/space.md`.** Wrapped. Minor. The author.
16. **The work gave as decided by the user that a line needs its contrast on one side alone, and it is not.** (`docs/colour.md`, ADRs 0006 and 0164, the changelog, the schema)
    - The list that the user answered on 2026-12-31 has two exceptions, the edge of what does not answer and the words behind a dialog. The start of this work named a third. A public page would have let every line fall short, against words of the user.
    - Fix: ADR 0164 is proposed and waits for the user; ADR 0006 names two exceptions; the page says which lines fall short today, and that it is no rule; the question is again in the open points. No value and no drawing changes.
    - Important, verified. The session `manager-sessioni-claude`, after the review. Critic A's eighth finding had said that the first commit held a second decision; the author had answered no.

## Doors

- Two published tokens, `color.border.control.disabled` and `color.surface.veil`, and a use of a pair, `dim`: two-way until 1.0.0, one-way from then (ADR 0011).
- The rest is two-way: words, rules to copy, tests.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`, "not ready" for its second piece until the user answered: findings 5, 6, 7, 13, 14 and 15 are done, and critics A and B found each of them met.
- `.ai-docs/reports/reviews/2026-12-30-implementation-veil-behind-a-dialog.md`: its critics' findings stay closed over the main of today.

## Checks

- **`task check` and `task test:unit` of `armorer/`, on the last code:** green, 0 issues of Go, the generated files in line, its fifteen packages, those that open the browser among them.
- **`lint:commits` on the whole history and the title of each commit:** green. The numbers of the ADRs, each once; `CLAUDE.md` and `AGENTS.md` alike.
- **`task check` of the whole repository:** green, over the two commits with the fixes of the review. After it the rule of one side was taken back, in words, in one string of a test and in two descriptions of a schema, and main moved: the first two lines above ran again on that, and the whole was left to the push.
- **Left to the push and to CI:** `task check`, the unit tests and the verify of the whole repository.

## Independent critique

- Level: full, because two published tokens are added.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist and the system rubric of the crit, B with the second half.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 226,131 tokens, 3.5 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 289,227 tokens, 5.3 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil/critique.md`. No critic read the fixes. The author of the work wrote this review too, in one session.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B1 | Accepted, important: finding 1 | `docs/space.md`, read; `.ai-docs/code/docs/motion.md`, "Open points", named the place | `held:` `CLAUDE.md`, "Before you change a path, its doc": the doc of `docs/space.md` said that the veil goes there, and it was not opened when the branch was laid over main |
| A2, B2 | Accepted, important: finding 2 | measured again: 24.0, 0 and 0; 33.9, 41.9 and 41.9 | `work:` the sentence joined two cases under the number of one |
| B3 | Accepted, important: finding 3 | the wrong name planted: green before, red now | `held:` `.claude/skills/implementa/SKILL.md`, "a test holds what it takes from the data or from the code (a name …), both ways" |
| A3, B4 | Accepted: finding 5 | the five passages, read | |
| A4 | Accepted: finding 6 | 38.3 between the two, 56.5 and 96.8 on the page | |
| A5 | Accepted, then void: finding 7 | ADR 0164 relaxes nothing until the user answers | |
| A6, B7 | Accepted: finding 8 | the counts of six and two sections do not move | |
| A7, B5 | Accepted: finding 9 | `tokens/generated/armorer.css`: each themed role is a `light-dark()` | |
| A8 | Accepted, after a first no: finding 16. The first commit holds one decision now | the user's yes names two exceptions, and one side is not among them | `work:` the words that started the work were taken for the answer of the user, and the open question was closed on them |
| A9 | Accepted: finding 14 | the report of 2026-12-31 | |
| B6 | Accepted: finding 10 | the picture in forced colours: 29.0 and 23.0 behind the dialog | |
| B8, B9 | Accepted: findings 11 and 12 | read | |

### Rebuttal

None: no finding is rejected.

## Sources

Read or run on 2026-12-31:

- The two commits, their designs and reports; ADRs 0006, 0011, 0141, 0143, 0146, 0151, 0154, 0158 and 0164; the principles and the checklist; the docs of each path.
- `mdn/browser-compat-data`, for `light-dark()`, `:modal` and `::backdrop`: read by critic A.
- Tools, as pinned: Go 1.27.5, Chrome Headless Shell 159.0.8154.112. Python 3 with Pillow, from the machine.

Not verified: any browser but the pinned one; people; real paper; the quotations of WCAG 3 and of ARC, which ADRs 0154 and 0158 read at their origin on 2026-12-30.
