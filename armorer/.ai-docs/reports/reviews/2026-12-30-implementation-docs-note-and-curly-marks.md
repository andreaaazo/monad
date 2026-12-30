<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of docs-note-and-curly-marks, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): tell who sets a text to use curly quotation marks`, on the branch `worktree-split-docs-note`, over `d3f26e47`.
- Answers: open points of two runs, `.ai-docs/reports/reviews/2026-12-30-implementation-check-of-the-pages.md` (the note over its limit, and the curly marks) and `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-space.md` (the note, 399 lines).

## Agreed

By the session `manager-sessioni-claude`, on the user's delegation, on 2026-12-30:

1. `.ai-docs/code/docs.md` is over its limit of 300 lines: split it by page or by subject, with no fact lost and none said twice, and the references in line.
2. `docs/type.md` says that prose takes curly quotation marks, in one sentence, where who writes a text looks for it. First the decision is found in the repo.

One commit, and nothing else in it.

Level: normal. The split alone is light. The sentence gives who reads the page a rule that it did not give, so in doubt the higher level. One critic.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. One part for each page, by its name, so that `docs/slide.md` leads to `.ai-docs/code/docs/slide.md` by the rule of `CLAUDE.md`. The cover and the sheet share one, since the same tests hold them. `.ai-docs/code/docs.md` keeps what holds for every page: 83 lines, and the longest part has 118 | `.ai-docs/code/docs.md`, the nine files of `.ai-docs/code/docs/`, `.ai-docs/code/internal/{browser,views}.md`, `.ai-docs/code/tokens/{tests,unheld}.md`, `.ai-docs/topics/design/{composition,type}.md` | two-way | `source/kept.py`, run from `armorer/`: of 353 pieces of the old note 344 are there word for word, once each. The other nine changed "there", "here", "below" or "Of the slide:" for what they point at |
| 2 | Done. An item of "Set a text": curly in prose, straight in code, as in a command | `docs/type.md`; its reason in `.ai-docs/topics/design/type.md`, its words in `.ai-docs/code/tokens/unheld.md` | two-way | the decision: row 18 of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, "curly marks in prose, straight in code", in a report that the user signed on 2026-12-24 |

**No new test.** The sentence takes no name, value or link from the data, and words have no test of their own. `tokens/texts_test.go` already refuses a straight mark outside code in the page to copy of `docs/web.md`, the apostrophe too.

**No line in `CHANGELOG.md`.** Its first paragraph lists what goes there: the tokens, the shape of the files, the names of the fonts, the code to copy. No ADR: the decision is the user's and is written, and a split is cheap to undo.

## Surface

None.

## Rollout

- It reaches its readers with the push to the default branch: no version is published.
- After it, the owner opens `docs/type.md` on the forge and reads "Set a text".
- The signal to go back: a text of a product that needs a straight mark in prose.

## Checks

- On the final tree: `task check` of Armorer, with Go and the generated files; Python and the licences; the commit messages of the whole history; the parity of `CLAUDE.md` and `AGENTS.md`; the whitespace. The unit tests of `docs/` and of `tokens/`, whole. All pass.
- Not run here: the check of the whole repository and the unit tests of the other packages, which the manager session runs on what it pushes, and CI after it. No code changed.

## Verified

- That the curly marks are in the files of Barlow, Inter and Literata, the three faces of prose, by `fc-query`: U+2018, U+2019, U+201C and U+201D.
- That no text of `docs/slide.html`, `docs/cover.html` and `docs/sheet.html` has a straight mark, and that no other page of `docs/` speaks of these marks.
- **Not verified:** the open point of `.ai-docs/code/docs/slide.md` on the runner of CI, "not tried yet", which was moved as it was. CI may have drawn the picture since.

## Way back

Revert the commit.

## Independent critique

- Level: normal, because words that tell a reader what to do change, by a two-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide. Cost: 122,402 tokens, 1.9 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-docs-note-and-curly-marks/critique.md`. Nothing was rejected, so there is no rebuttal. The critic did not read the fixes.

### Verdicts

All are minor, and all are fixed.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the note says that how the pictures are drawn again is in `slide.md`. The row of `CLAUDE.md` stays as it is | `CLAUDE.md`, "the renders" | |
| 2 | Accepted: the parts of the slide, of the cover and of the sheet lead to the list of their rules, which stays whole in `results.md` | `.ai-docs/code/docs/results.md`, "What it holds" | |
| 3 | Accepted: a part says what its page holds "where there is something to say" | `program.md`, `slide.md`, `cover-and-sheet.md` | |
| 4 | Accepted: the open points of `space.md` lead to the veil, in `motion.md` | `.ai-docs/code/docs/motion.md`, "Open points" | |
| 5 | Accepted: the reason "where a machine reads them" is gone, since nobody decided it | row 18 | |
| 6 | Accepted: the reason leads to `docs/type.md`, and names the report and its row | ADR 0141, "Decision" | |
| 7 | Accepted: `browser.md` names the three canvases and both parts | `docs/canvas_test.go`, which opens the same browser | |

## Sources

- `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, row 18 and "Summary"; `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, finding 18, and A9 of its critique, for the reason; read on 2026-12-30 at `d3f26e47`.
- `.ai-docs/README.md`, "Limits", for the form of a split; ADR 0141, for where a rule and its reason stand.
- `tokens/texts_test.go`, `fonts/`, at the same commit.
