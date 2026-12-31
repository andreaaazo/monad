<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the last choices before 1.0.0, 2026-12-31

- Skill: /implementa
- Commit: `docs(armorer): settle what 1.0.0 promises and what a result says`, on the branch `worktree-armorer-last-choices`.
- Agreed in the message that started the run, sent by the session `manager-sessioni-claude` on the user's delegation, with seven points. It answers what `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`, "To decide", and finding 5 of `.ai-docs/reports/crits/2026-12-30-docs-cover-and-sheet.md` left open.

A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- The seven points of the table below, and what the session answered in this run, under "Decided on the user's delegation". ADR 0172 records both.
- Level: full, because the list of what a version promises is a one-way door from 1.0.0 (`.ai-docs/critique.md`). The critics are those of `/revisiona`; since the session that started this run delivers from its commit, one critic read the whole diff here too.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done, with one sentence corrected: "a new name […] comes with a minor version" was false of a choice, of its values and of a member of the views (ADRs 0117, 0135). The other two are word for word | `README.md`, `docs/promise_test.go` | **one-way with 1.0.0** | `TestAVersionNamesOnEachSideWhatIsDecided`, `TestAVersionNamesAClassThatIsThere` |
| 2 | Done: `README.md`, "Foundations", sends to the schema twice, so its address enters the list, and so do the names of the members. None of the six is provisional | `README.md` | **one-way with 1.0.0** | the first of the two, and `TestAVersionSpeaksOfWhatIsThere` |
| 3 | Done: ADR 0164 is accepted, and `docs/colour.md` gives it as a rule. **No drawing changes for it:** no token, no pair and no generated file of `tokens/` is in the diff | `docs/colour.md`, `docs/docs_test.go`, a description of `tokens/contrast.schema.json` | two-way | `TestThePageOfColorGivesWhatMissesTheLeastContrast`, `TestThePageOfColorGivesItsLimits`, `TestPairsHold` |
| 4 | Done: the exception of ADR 0135 is accepted, and the list says it, or "the old one works" would be false of five names | `README.md` | **one-way with 1.0.0** | `TestAVersionNamesEachMemberThatTheFormatMayTake`, which works the five out from the two schemas |
| 5 | Done: the names of ADR 0161 are confirmed | its status | **one-way with 1.0.0** | read |
| 6 | Done: "100 ms line" and "20 ms line", on each cover, title, slide, sheet and page of those three measures | `results/monados.json`, `results/generated/texts.md`, `docs/cover.html`, `docs/slide.html`, `docs/sheet.html`, their pictures, `docs/results.md` | two-way | `TestPublishedResultsSayWhatIsListed`, `TestACanvasSaysWhatTheReaderOfItsResultSays`; the widths are below |
| 7 | Done: 23 phrases, 26 conditions and 7 names read beside the documents of monados. Three were false or read two ways, and two measures of the Wi-Fi did not say their simulated line | the same register | two-way | the same tests |

**The rule of ADR 0164, clause by clause, in `docs/colour.md`:**

| In the ADR | On the page |
| --- | --- |
| a line or an edge has Lc 45 against the ground it is drawn on | "It has the whole 45 against the ground it is drawn on" |
| may have less where something that stands on it, or that it crosses, touches its other side | "may have less on one side alone, where something that stands on it, or that it crosses, touches it" |
| a line and an edge alone, never the ring of focus | "the ring of focus has it on each side"; an icon and a part of a drawing keep the sentence before |
| the pairs of `tokens/contrast.json` do not change | not on the page: it is of our data |

## What is seen

- **The covers:** each of the 126 filled again by `docs/cover.md`, in the pinned browser, before and after. 91 are whole, as before, and the same 35 are not. Every row of the 10 that changed is within 614 px: the widest is "less taken by programs:", 575.
- **The slides and the sheets:** filled again too, the same two and the same fourteen miss, for the same reasons.
- **The three pictures are drawn again,** and looked at beside the old ones. On the sheet the conditions of the second result take one line more, which ended 9.6 px under its drawing: it takes 10 px from the first, as `docs/sheet.md` says, and both scales are worked out again.

## The faults

`source/faults.py`, in the folder of this report, plants 68 faults, each alone, in a copy. 63 are red. The five left are words that no test holds:

- in `README.md`, "only with a major version" and "comes with a minor version" turned into another version (`.ai-docs/code/tokens/unheld.md`);
- in `docs/colour.md`, that a line may miss its contrast on one side alone (the same doc);
- in the register, the two phrases of a cover that say an amount, "less s to passphrase" and "less MiB of programs", which no published result shows first (`.ai-docs/code/internal/register.md`).

Each new or changed test was seen red without its change: the tests of the promise on the old `README.md`, those of the canvases on the old pages and pictures, those of the texts on the old register.

## Mutation trial

By a subagent, six faults, on what the script would not think of. With no fault its copy was green.

| # | Fault | Then | Now |
| --- | --- | --- | --- |
| M1 | the delay of one search of a name is 200 ms, in the register and in the listed pieces | survived | accepted: words, written twice by one hand; `.ai-docs/code/results/unheld.md` names them, and a person reads them beside the study |
| M2 | a condition of the Wi-Fi given to the measure beside it | `TestPublishedResultsSayWhatIsListed` | the same |
| M3 | the conditions in another order, in the tests and on the sheet | `TestACanvasIsDrawnAsItsPicture/sheet` alone | rejected: that test sees it, until somebody puts the wrong picture in its place. Each condition stays true |
| M4 | the heights of the two results of the sheet exchanged, each with its scale | `TestACanvasIsDrawnAsItsPicture/sheet`, `TestACanvasKeepsItsTextInItsColumns/sheet` | the same |
| M5 | the new test of a class reads no name, and the promise names a class that is not there | survived | `TestAVersionNamesAClassThatIsThere`, which refuses an empty list |
| M6 | "So do `ink`…" moved under "the old one works" | survived | `TestAVersionNamesEachMemberThatTheFormatMayTake`, which reads the sentence before it |

M5 and M6 were planted again on the tests of now, and are red.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

Nothing is deployed, and no version is published. After the merge: the checks of main, green. The signal to go back: a row of a cover out of its column, or a text that its study does not say.

## Checks

- `task check` of the whole repository, and `task test:unit` of `armorer/`: green, on the text of the commit.
- Left to CI: the unit tests of the rest of the repository, the locks, and the three pictures on its own machine.

## Verified

- Each point, by the tests, the faults and the pictures above; the two delays, 20 and 100 ms, in `monados/modules/network/benchmark/cable.py`; the simulated disks and the line of the Wi-Fi in the documents of their studies.
- The Figma file, read only, by the IDs of its pages: nothing in Brand Foundations or in Color Specification bears on this.
- **Not verified:** that a reader outside takes "no idle" as "right after another name"; nobody was asked.

## Way back

Revert the commit. No version is published, so no name of the list binds yet.

## Decided on the user's delegation

By the session `manager-sessioni-claude`, 2026-12-31, on seven questions with their options. Each answer is the one advised:

1. The sentence on versions, corrected as in point 1.
2. The address of the schema, with the names of its members, once none was found provisional.
3. The exception of ADR 0135, written in the list.
4. "no idle" on a cover, in place of "after another name": with the line beside it the row was 848 px of 614.
5. "of 100 ms" in the long form of the upload too, since on the sheet it stands beside a line of 20 ms.
6. The three texts corrected. "Apps" on a cover only where no form with "programs" fits: "less taken by programs" does, so it was taken. "Less s to the passphrase", as answered, did not fit with "more", and lost its article (finding 1).
7. "On a simulated line" for the two measures of the Wi-Fi.

## Open, and not of this work

- The file of the views and `tokens/extensions.schema.json` have no version of their own yet, and ADR 0135 holds 1.0.0 back until they do.
- A cover still says "apps" of the two speeds of the programs: "if faster to write programs" is 632 px of 614.

## Independent critique

- Level: full, because the promise of `README.md` is a one-way door from 1.0.0.
- Critic: `.claude/agents/critic.md`. The two of `/revisiona`, and the visual one of `/direzione-critica`, did not run.
- Count: 12 findings: 11 accepted, one of them in part, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 183,313 tokens, 3 minutes. The mutation trial: 162,123 tokens, 6 minutes.
- The brief, the reply and the verdicts: `.ai-docs/reports/reviews/2026-12-31-implementation-last-choices/critique.md`.

## Sources

- The ADRs and the reports named above; `monados/docs/benchmarks/` and `monados/modules/*/benchmark/` at `b5adc9a5`.
- Go 1.27.5; `chrome-headless-shell` 159.0.8154.112; the linters that the repository pins.
