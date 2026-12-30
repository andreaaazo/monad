<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Independent critique of docs-slide-fixes, 2026-12-30

`<repo>` is the worktree of the work, `<scratch>` a folder outside it. The words are those written and received, but for the paths.

## Independent critique

- Level: normal, because each door is two-way until 1.0.0, and nothing reaches a deployment.
- Critic: `.claude/agents/critic.md`
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 156,435 tokens, 3 minutes.

### Brief

You are the independent critic of an implementation, at the normal level. Work in the worktree <repo>/armorer (the change is not committed yet: `git diff`, and `git status` for the new files). Write nothing there. Make every trial in a scratch folder of your own, <scratch>/critic2/ (copy `armorer/` there, and `monados/docs/` beside it, because a test reads `../../monados/docs/benchmarks/`). `. <scratch>/copy/env.sh` gives the pinned Go and browser in PATH and a `run` that puts a command under a ceiling of two minutes. No long test, no push, no `git stash`, no WebFetch, never raise privileges.

Read first, in this order:
1. `CLAUDE.md`, then the bar, file by file: `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, and the ADRs in force of what the change touches (0063, 0103, 0104, 0106, 0115, 0116, 0141, 0155 in `.ai-docs/decisions/`).
2. The doc of each path before its code: `.ai-docs/code/docs.md`, `.ai-docs/topics/design/data.md`, `.ai-docs/topics/design/composition.md`. Write down what they say the change does, then find where the code does otherwise.
3. What was agreed: the crit `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, its findings 2, 3, 4, 6, 7, 8 and 9, and nothing else. Findings 1 and 5 and proposal C wait for the user: their words had to stay as they were. For 8 both ranges, "monados, 297 to 301" and "NixOS default, 90 to 154", only if they still fit beside the longest words of the other results, otherwise neither. For 6 the public address of the page that the source already names in the repo, nothing new. Asked too: fill the page with two more real results, one where less is better and the one with the longest words, and look at each copy.
4. The diff: `docs/slide.html`, `docs/slide.md`, `docs/results.md`, `docs/slide_test.go`, `docs/slide.png`, and the three docs above.
5. The renders, in `.ai-docs/reports/reviews/2026-12-30-implementation-docs-slide-fixes/` (a slide is 1920 × 1080, shown whole on a wall or on a screen; `before-after.png` and `dark-and-pdf.png` hold two each): look at each one with Read, before you read `source/` beside them. `source/filled.txt` is the list of 71 real results put in the page by its own rules, `source/fill.js.txt` with the two Go files is what filled it. The signed composition is `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md` with its folder (`every-slide.png`, `real-slide-pieces.png`, `source/shape.py`).

The question: find what is wrong. Each finding with evidence anyone can rerun. Among what to try: does each fix do what its finding asked, no less and no more; is each rule of `docs/slide.md` true, whole, and usable by somebody who has only the package and one result of their own; do the rules agree between `docs/slide.md`, `docs/results.md`, `docs/slide.html` and the docs of `.ai-docs/`; which fault in what was written does no test see, and is it named where the doc lists what no test holds; does a test pass for the wrong reason, or hold the wrong thing; do the words follow the rules of the repo (English, no comment in code but the licence header and directives, nothing outside `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` naming `.ai-docs/`, an ADR or a report).

Answer in English, as your definition asks: each finding numbered, with its gravity (blocking, important, minor), its place, its evidence as a command and its output or a file and its line, and the fix you would make. Say too what you tried and found sound, and what you could not check.

### Reply

- **Given:** the uncommitted diff of `docs/` and of three docs of `.ai-docs/`, the crit with the findings agreed (2, 3, 4, 6, 7, 8, 9), the renders and their sources, and the bar. **Not given:** the report `.ai-docs/reports/reviews/2026-12-30-implementation-docs-slide-fixes.md`. `.ai-docs/code/docs.md` already names it, and it does not exist yet. The brief held no verdict of the author.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Verdict by the scale:** ready with fixes. Nothing blocks. The slide itself is right. What fails is `docs/slide.md` as the only guide for another result: the script that filled the 71 results applies rules the page does not say.

Trials are in `<scratch>/critic2/`. To rerun one: put `source/fill_test.go.txt` in `docs/fill_test.go` of the copy, then `JS=<script> DATA=<json> OUT=<out> SHOT=<png> go test ./docs/ -run TestFill`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A name that follows its value is struck through by the next run when the page is followed.** `docs/slide.md` says to put the name's span inside the value's span, and that `--value` "is what it measures". It never says to lift that row over a higher run beside it. The filling script does lift it, so `near-levels.png` shows a result the page does not give. | important | `source/fill.js.txt`, the `rowed.has(i)` branch: `v.style.setProperty("--value", Math.max(...))`. SATA SSD, 4 KiB random writes, filled as the page says (`lit2.js`, `lit2.out`): row at x 847 to 1104, y 321 to 347; third run at x 999 to 1148, y 327 to 339; `"covers":true`. `row.png` shows "monados" struck through. Three real results have a row that was lifted: 3,256, 4,720 and 198 (`"smaller": true` in `out.json`). `TestANameCanFollowItsValue` sets all three runs to 2, so it cannot see this. **Fix:** say in `docs/slide.md` that the row stands over the highest run it reaches, that its span takes that run's `--value`, and that the scale is then worked out again. In the test, give the third run a higher value and require that no run is covered. | reproduced | a sentence of `docs/slide.md` or `docs/results.md` that tells the reader to change that `--value` |
| 2 | **"Nearer to the line of the other level" is not the rule that was tried.** The script counts the other line only where it passes over or under the word. The page has no such condition. Read as written, it sends to the value's row a name that the author's list leaves under its run with its range. So `filled.txt` ("by the rules of docs/slide.md") and the same claim in `.ai-docs/code/docs.md` are not exact. | important | `source/fill.js.txt`: `lv[1 - i].left < w.right && ...`. SATA SSD, CPU to write 1 GiB (`lit.out`, `nearLowest`): the name is 44.7 px under its own level, while the height of the other level falls inside the name's band (`other` -9.5, `otherTop` -18.7). That line starts at x 694 and the name ends at x 511. `filled.txt` lists it as "disko default, 3.04 to 3.31", not in a row. **Fix:** "nearer to the line of the other level, where that line passes under or over the name", and the same condition in `TestANameStandsWhereItsPageSays`. | reproduced | a reading of the sentence that leaves out a line that does not reach the name |
| 3 | **The 2.9 capitals of finding 2 are in a test of our slide and not in the page.** With five runs a group, the page's rule walks the name down run by run past the signed limit, which is the fault the crit wanted gone. The test holds only our own two names. | important | Invented runs 68, 84, 100, 101, 102 against a level of 200, placed by the page's rule (`lit2.out`, `five`): free only under 68, at **4.37 capitals**. In `five.png` the name hangs under a far run. `grep "2.9\|capitals" docs/slide.md` finds nothing. The script does check it (`FAR`) and no recorded result trips it, but only one of the 71 has five runs. **Fix:** add the limit to the sentence in px (76 px from the level at most), and send the name to the value's row past it. | reproduced, on invented runs | a line of the page that bounds the distance |
| 4 | **The page gives two orders for what leaves.** "What it holds" says the artwork, then the drawing, then how it was measured. Point 5.4 says that where the source has no room, "the study leaves". A reader whose label is one line too long cannot tell whether to drop the drawing or the study's name first. The author dropped the study first, in 25 of 71 results. | important | `docs/slide.md`, "What it holds", second bullet, against "Where each part stands", 5.4. `grep -c "date and address" source/filled.txt` gives 25, and all 25 keep their drawing. **Fix:** one list: the artwork, the name of the study, the drawing, how it was measured; the date and the address stay. Point 5.4 then refers to it. | verified | a sentence that says which of the two comes first |
| 5 | **`docs/results.md` contradicts `docs/slide.md` on the name.** It now says that on a slide the name stands "under the level itself". The slide page also puts it under a run, as "monados" does in the picture shown on that same page, or in the row over the level. A cover and a sheet, which the old sentence covered, now have no rule. | minor | `docs/results.md`, "Draw it", fourth bullet; `docs/slide.md`, point 3; `docs/slide.html`, the name of monados at `--value: 297.3` with its level at 298.2. **Fix:** "on a page under the lowest run; on a slide as near under its level as its runs allow", with a link to `slide.md#where-each-part-stands`. | verified | none seen |
| 6 | **The line from the node has its own value, and "Put your result in" never says so.** It is the `--value` of `.fall`, in the block of the claim, far from the drawing. Point 4 says where the line ends, not what to set. A copy that misses it keeps 298.2 and draws a wrong line with no warning. | minor | `docs/slide.html`, `<i class="fall" style="--value: 298.2">`; `docs/slide.md`, "Give each part its place", names only the step. **Fix:** add "and the line from the node, in the claim, takes the higher of the two". | verified in the text; the wrong copy is inferred | a line of that list naming it |
| 7 | **The third form of a claim is ambiguous.** "First the word and then the unit too" can be read as the order in the label, "faster MiB/s to". The right order is the reverse. The only example shows the first step. | minor | `internal/result/spoken.go`, `told`: `unit + " " + whole`. `number-alone.png`: "875", then "MiB/s faster to read". **Fix:** add that example, held by the same test. | verified | none seen |
| 8 | **`number-alone.png` shows a slide that the page forbids,** with its label 10 px past the bottom margin. A reader of the report will take it for a good copy. | minor | The render: "Andrea Zorzi" stands lower than the zero line. `filled.txt`: "875 ... over 10 px". `.ai-docs/code/docs.md` does name the seven overflows. **Fix:** say it in the caption, or use one that fits, such as "588" (Laptop). | verified | a caption in the report still to come |

**What no test sees.** Seeded in the copy, each left `go test ./docs/` green: "stands under its level" turned to "over ... at the end"; "ends at the higher one" turned to "lower"; "all 151" turned to "all 999". `.ai-docs/code/docs.md` names this gap ("the words of `docs/slide.md` on where each part stands"), so it is not a finding. That list should also say that the row over a higher run (1) and the 2.9 capitals on another result (3) are held by nothing.

- **Runner-up:** keep the bare names and put the range nowhere. The page would lose "all 151" and the clause "no name has its lowest and its highest", and names would be shorter. It loses because the lowest run then says no value, which is finding 8 of the crit, and both ranges do fit on the real results that keep their names under the level.

**Right as it is:**
- Finding 2 on our slide: "NixOS default" reads with "151", under its level.
- Finding 3: the step is whole in both orders. Putting `var(--value)` back in place of `min()` turns `TestTheStepJoinsTheTwoLevelsInEitherOrder` red. `less-is-better.png` is right.
- Finding 4: "208 Mbit/s", then "faster to" is a form of the reader, and a test holds it.
- Finding 6: the link opens the study's page, which is in the repo. The short address is one line, and nothing new was invented.
- Finding 7: the source stands at the foot. Taking away `margin-top: auto` turns two tests red.
- Finding 8: both ranges are there, on both groups or on none, in `slide.png` and `longest-words.png`.
- Finding 9: the page says to show the PDF, and that a small window cuts the page.
- Findings 1 and 5 and proposal C: the words waiting for the user are unchanged.
- The two extra results asked for, less is better and the longest words, are there, and both renders hold.
- The author's script, run again on the 126 results, gives the same names in a row and the same two crossings at zero.
- `go test ./docs/` is green in the copy, the comparison of pixels included.
- The changed files outside `.ai-docs/` do not name it, an ADR or a report. The new Go comments are doc comments in the pattern already used there.

**Not checked:** the address on the web; the PDF made again (I only looked at its render); a real room, paper or screen reader; the fast checks and the lint; the runner of CI; the other packages' tests.

Files: `<scratch>/critic2/` holds `lit.js`, `lit2.js`, `lit3.js` (which draws `row.png`), `lit.json`, `lit.out`, `lit2.out`, `out.json`, `row.png` and `five.png`. In `lit.*` and `lit2.*` the claim and the label keep the words of the upload: only the drawing is judged.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | Looked at `row.png` of the critic: "monados" is struck through by the third run. `docs/slide.md` says now that the row stands over the highest run it meets, and which `--value` that is. `TestANameCanFollowItsValue` gives the last run a higher value and wants white under the row | held: `.claude/skills/revisiona/checklist.md`, "tried as its reader copies it". The script that filled the page knew more than the page. The next rung is the line C of the crit, "by its own instructions alone", which waits for the user already |
| 2 | Accepted | `lit2.out`: the name ends at x 511, the other line starts at 694. The page says now "the line of the other level that passes there", and `TestANameStandsWhereItsPageSays` counts no other line | held: the same line |
| 3 | Accepted | `lit2.out`: 4.37 capitals, on invented runs. The page gives the limit, 76 px, and what the name does past it; `TestThePageOfASlideKeepsANameNearItsLevel` works it out from 2.9 capitals, and 75 and 77 are red | work: a limit of the signed composition stood in a test and not in the page that others read |
| 4 | Accepted | 25 of 71 in `source/filled.txt` have the date and the address alone, and all keep their drawing. One list now, with the study before the drawing | held: `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| 5 | Accepted | "monados" stands under a run at 297.3, with its level at 298.2. `docs/results.md` says "as near to the level as the runs allow", with a link. A cover and a sheet have no page until increment 2 of the rules of use, as `.ai-docs/code/docs.md` says | |
| 6 | Accepted | `docs/slide.md`, "Give each part its place", names the line from the node | |
| 7 | Accepted | `internal/result/spoken.go`, line 376. "The unit before it", with the example "208", and then "Mbit/s faster to"; the test holds both ways | |
| 8 | Accepted | The label was 10 px too long. The picture shows another real result, 588 MiB/s, whose label fits | |

### Rebuttal

None: no finding was rejected.
