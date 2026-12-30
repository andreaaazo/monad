<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of docs-slide-fixes, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): fix what broke the slide with another result`, on the branch `worktree-usage-rules-results-page`. The crit read is in `169cc347`; the work stands on `f56cd09d`.
- Answers: `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, findings 2, 3, 4, 6, 7, 8 and 9.
- Beside it, in `2026-12-30-implementation-docs-slide-fixes/`: the renders, `critique.md`, and `source/`, with what filled the page and the list of what came out.

Words used here: a *fault* is a small change made on purpose, to see whether a test fails. The *foot* of the label is its last lines, over "Monad". A *group* is the runs of one thing.

## Agreed

- What the crit put under "Now". Findings 1 and 5, and the proposal C, wait for the user: their words are as they were.
- The session `manager-sessioni-claude` started the run and answers on the user's delegation. What it decided, on 2026-12-30:

| # | Point | Answer |
| --- | --- | --- |
| 1 | 8, the ranges | both, "if with the longest words of the other results they still fit; if not, neither" |
| 2 | 6, the address | "the public address of the page that the source already names in the repo, nothing new" |
| 3 | The trial of the crit | "do it now, even without the line of the skill: fill the page with two more real results, one where less is better and the one with the longest words, and look at each copy" |

- Level: normal, because each door is two-way until 1.0.0: no token and no contract changes, and nothing reaches a deployment. One critic.
- No ADR: each rule is a signed one brought back, or a choice of the manager session that is cheap to undo. `.ai-docs/topics/design/` says which.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 2 | Done. A name stands at its level | `docs/slide.html`, `docs/slide.md`, `docs/results.md` | two-way until 1.0.0 | `TestANameStandsWhereItsPageSays`, `TestThePageOfASlideKeepsANameNearItsLevel`, `TestANameCanFollowItsValue`; "NixOS default" was 5.4 capitals away, now 0.5 |
| 3 | Done. The step no longer needs its levels in order | `docs/slide.html`, `docs/slide.md` | the same | `TestTheStepJoinsTheTwoLevelsInEitherOrder`; `less-is-better.png` |
| 4 | Done. What a claim too wide does | `docs/slide.md` | the same | `TestTheClaimIsOneLineOfItsColumn`, with both ways to part it; `number-alone.png` |
| 6 | Done. The source has its address | `docs/slide.html`, `docs/slide.md` | the same | `TestTheSlideGivesTheAddressOfItsStudy`; the address answered 200, and the PDF opens it |
| 7 | Done. The source at the foot | `docs/slide.html`, `docs/slide.md` | the same | `TestTheSourceStandsAtTheFootOfTheLabel` |
| 8 | Done, both | `docs/slide.html`, `docs/slide.md` | the same | `TestTheSlideShowsTheResultOfItsPage` works them out from the runs |
| 9 | Done. Show the PDF | `docs/slide.md` | the same | read: no test holds the sentence |

`docs/slide.png` is drawn again and looked at: `before-after.png`, and in dark and as a PDF `dark-and-pdf.png`.

## The page filled with real results

Not two results but all: the 71 differences that hold among those of `results/testdata/monados/`, put in the page by its own rules, `source/filled.txt`. Six were looked at whole: `less-is-better.png` (the boot, the first asked), `longest-words.png` (the second), `near-zero.png`, `near-levels.png`, `number-alone.png`, `no-place-at-zero.png`.

| | Before | After |
| --- | --- | --- |
| the step is drawn | 30 of 71 | 71 |
| a claim passes its column, by the words of the page | nothing said so | none: 52 whole, 16 without the word, 3 the number alone |
| a word covers a run, a level or another word, away from zero | | none |
| the words at zero are crossed by a level | | 2 |
| the label passes the bottom margin | 7, by 10 px or by 66 | the same 7 |

What it showed that the two would not, and what changed for it:

- **A name near zero has no room under its level,** in 11 results. The signed composition has the answer, drawn in `real-slide-pieces.png` of its folder: the name follows its value, "2 monados", and the words at zero go to the free end. `docs/slide.md` says it now, and a test does it on the page.
- **A name can be nearer to the level of the other,** in 3 results whose levels are near. The same answer.
- **In those 14 there is no room for the ranges,** so neither name has one there: both or neither, as decided. In the other 57 both fit, the longest words among them.
- **The address takes a third line,** which 25 of 71 labels have no room for. There the study leaves first, and the date and the address stay. Seven stay too long, the same as before.

## Surface

None. The page has one link more, to the public page of the study.

## Rollout

Nothing is deployed. Who copies the slide after this has the new page; a copy made before stays as it is, and its step still vanishes where less is better: take the page again. The signal to go back is a red `TestTheSlideIsDrawnAsItsPicture` on the machine of CI alone.

## Checks

- Run here on the final files: the tests of `docs/` in the pinned browser, the comparison of each pixel included; the format and the lint of Go, JavaScript, JSON, Python and Bash; the licences; the commit messages of the whole history and the title; `AGENTS.md` and `CLAUDE.md` byte for byte; the numbers of the ADRs, each one alone.
- `task check` on the whole repository was green before the critique. After it, `docs/slide.md`, `docs/results.md`, `docs/slide_test.go`, the docs of `.ai-docs/` and this report changed, and it was not run again: the manager session took it out of the queue and runs it, with `task test:unit`, on the commit it pushes.
- `task test:unit` was not run whole here: of the tests of Armorer, only those of `docs/`.
- The check of TOML did not run here after the rebase: `f56cd09d` asks for tombi 1.12.3, which this machine does not have yet. No TOML file changes.
- What only CI shows: that its machine draws `docs/slide.png` with the same pixels.

## Verified, and not

- Each new test was seen red without its change, and each value written was changed alone: 57 faults in a copy. A test that says what is wrong stops 47. Four are seen by the picture alone: the ink and the line of the link, the name of the study, the trim of the last line. Six change words that no test reads, and `.ai-docs/code/docs.md` names them. After the critique the list grew from 48 to 57, run again whole.
- Old tests and new, on the same 11 faults, the old on the page of before: both stop the same 10. The one that passes in both is a name cut short, `--white-before` for `--white-before-9`: the check looks for the text of the name, and finds it in the longer one. It was so before, and is not changed here.
- `white-space: nowrap` on the words of the drawing was written, held by nothing and needed by none of the 71: taken away.
- Not verified: the picture on the machine of CI. The slide on a wall. That the address stays alive: no test opens the web.

## Way back

Revert the commit: page, picture and tests go back together.

## Independent critique

`.ai-docs/reports/reviews/2026-12-30-implementation-docs-slide-fixes/critique.md`.

8 findings, 8 accepted, 0 rejected, 0 to decide. The drawing was right; the page that explains it was not whole. The script that filled the 71 results applied two rules that the page did not say: a row stands over the higher run it meets, and the other level counts only where its line passes. They are written now, with the 76 px, one order for what leaves, and the unit before the word. The 71 were filled again with the same outcome.

## Sources

- The repository at `f56cd09d`, 2026-12-30.
- `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md` and its folder: `shape.py`, `both`, `free` and `zero`; `every-slide.png`; `real-slide-pieces.png`.
- The brand file in Figma, read through its connector on 2026-12-30, but for its page of type.
- `https://github.com/andreaaazo/monad/blob/main/monados/docs/benchmarks/network.md`, opened on 2026-12-30.
- The browser of `mise.toml`, chrome-headless-shell 159.0.8154.112, and Go 1.27.5.
