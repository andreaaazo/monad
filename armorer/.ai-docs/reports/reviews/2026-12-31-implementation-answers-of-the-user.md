<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of answers-of-the-user, 2026-12-31

- Skill: /implementa
- Commit: three, on the branch `worktree-armorer-quote-and-network`, one for each point, written over `aeaff519` and realigned on `ecbe020d`: nothing of Armorer changed between the two. Their titles are in "Points"; this report ships in the last one.
- The critique: `.ai-docs/reports/reviews/2026-12-31-implementation-answers-of-the-user/critique.md`. The faults: `source/faults.py` beside it.

A *fault* is a small change made on purpose, to see whether a test fails: *red* says that one does.

## Agreed

Three answers of the user, who said yes on 2026-12-31 to a list with its advice. The session `manager-sessioni-claude` started the run for them.

1. A quote in the voice of the author, `type.voice`, may have more than one paragraph, and nothing else in that voice. It changes a line of ADR 0096.
2. The result of the network no longer says "to upload a file": the test pushes traffic with `iperf3` on a simulated line. Proposal A of `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, finding 1, "ready with fixes".
3. Two confirmations: no word fades and a trend starts from zero; two items of a list stay one line apart.

- Level: normal, because words change a meaning and each door is two-way before 1.0.0. One critic.
- The manager session decided, on the user's delegation, that the short form of the condition stays "far server", since the yes names the long one alone, with the gap among the open points; and the numbers of the ADRs.
- A fourth answer, on the code of `internal/result`, is a piece of its own and waits for the user. Nothing of it is here.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done, `feat(armorer): let a quote have more than one paragraph`. The descriptions of `type.voice`, `space.group` and `space.part`, in every medium; the two rules of `docs/space.md`; ADR 0166, which wins on a line of ADR 0096 | `tokens/`, `docs/space.md`, `CHANGELOG.md` | two-way | `TestOnlyAQuoteInLiterataHasMoreThanOneParagraph` is new, and three words of `space_page_test.go` changed: each red before the change. 9 faults, 9 red |
| 2 | Done, `fix(armorer): say that no file is uploaded and that its line is simulated`. "to upload with monados than with NixOS", "To a far server on a simulated line, in a virtual machine." The words come from the register; the pages, the example and the list follow | `results/monados.json`, `results/generated/texts.md`, `results/testdata/monados/says.json`, `docs/{results.md,slide.html,sheet.html,cover.html}`, `docs/{slide,sheet}.png` | two-way | the listed words changed first: `TestPublishedResultsSayWhatIsListed` red, then green. 12 faults, 12 red |
| 3 | Done, `docs(armorer): settle that no word fades and that a trend starts from zero`. ADR 0168, the open points that waited for it, and the rule of "To decide" | `.ai-docs/` alone: the public texts said the stricter rule already | two-way | none by a test: the three rules are words of `motion.fade`, of `space.next` and of the schema |

**The three pages were looked at, before and after.** The slide and the sheet have the new sentence and a condition on two rows, which fit, cover nothing and move nothing else. The cover is the same to the pixel: it says "faster to upload" already, and only the title of its tab changed. The pictures of today are `docs/slide.png`, `docs/sheet.png` and `docs/cover.png`; those before are at `aeaff519`.

**What still says "a file", on purpose:** `internal/result/testdata/signed.jsonl` and `drawn.jsonl`, the words as they were signed.

## Surface

None: no name, no value, no class and no public file changes shape. Three descriptions of tokens change their words, and with them what a product reads in the token files.

## Rollout

Nothing is released yet. The next release carries the words; there is no signal to watch.

## Checks

- Green on these commits: every Go test of `armorer/`, 15 packages with tests; the generated files, in line; the shared linters of Go, Python, JSON, JavaScript and licences; `lint:commits` on the whole history; the parity of `CLAUDE.md` and `AGENTS.md`.
- The first run of the Go linter took its default settings and passed. With those of the repository it refused the new test of point 1, too deep, as the session of another work saw first. It is simpler now, and its 9 faults are red again.
- Not run here: the fast checks and the unit tests of the whole repository. The manager session runs them on each commit before the push.
- Left to CI, after the push: the two pictures on its own machine. If one differs there alone, the page is right and the picture is drawn again there, as its message says.

## Verified, and not

- Verified: the three descriptions in every view; `iperf3` for 8 s, and the lines of 500 Mbit/s and 100 ms, and of 20 ms, in `../monados/modules/network/benchmark/cable.py`.
- Not verified: a quote of several paragraphs on a real page, since none exists; the pictures on the machine of CI.

## Way back

Revert the commit of the point: each stands alone.

## Open points

- A cover and a title say "far server", and not that the line is simulated: `.ai-docs/code/docs/cover-and-sheet.md`.
- The search of a name crosses a simulated line of 20 ms, most of the 22 ms compared, and no word says it: the same place.

## To decide

**A new ADR leaves out ADRs in force that it changes: a line that would have caught it.** The rule was there, "a new ADR whose Context names that line", and the class came back a third time:

1. `.ai-docs/reports/briefs/2026-12-23-type-language.md`, finding 10: the type of the brand file refused, and ADR 0028 not listed among what changes;
2. `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, finding 1: ADR 0145 gives a wide table the whole width, and the new ADR that took it away did not name it;
3. this run: an ADR written for the fourth answer, not in this change, named two ADRs in force and left out three that ask for the same thing. The critic found them.

- Proposed, in `.ai-docs/README.md`, "When to write what", row "A decision changed", at its end: "; first search `.ai-docs/decisions/` for the words of what goes, and name each ADR in force that asks for it".
- Options: add it now; leave it out, as a proposal of this report; put it in the list of the user for another day.
- **Answered: add it now**, as advised (the manager session, on the user's delegation, 2026-12-31).

## Independent critique

`.ai-docs/reports/reviews/2026-12-31-implementation-answers-of-the-user/critique.md`.

6 findings, 6 accepted, 0 rejected, 0 to decide; 1 and 2 are on the fourth answer, and stay with it. Of the other four the important one is on ADR 0168: it gave every two items of a list one line, where a cover asks two for long ones. The words of the upload, the pictures and the descriptions of the tokens held.

## Sources

- The repository at `aeaff519`, 2026-12-31, and the study of the network in it.
- `.ai-docs/reports/crits/2026-12-30-docs-slide.md` and `2026-12-30-docs-cover-and-sheet.md`.
- `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, "To decide" 4 and 5.
- The brand file in Figma, read through its connector on 2026-12-31, but for its page of type.
- Go 1.27.5, golangci-lint 2.16.0 and chrome-headless-shell 159, of `mise.toml`.
