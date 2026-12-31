<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the last choices before 1.0.0

A part of `.ai-docs/reports/reviews/2026-12-31-implementation-last-choices.md`.

### Brief

You review a piece of work of Armorer, the design system in `armorer/` of a public repository. Work in <repo>. Change nothing there.

Read first: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`.

The work, whole: `git diff --cached` in <repo> (all of it is staged, with its docs, its three pictures `docs/cover.png`, `docs/sheet.png`, `docs/slide.png`, and the new ADR `.ai-docs/decisions/0172-*.md`). Its base is `HEAD`.

What was asked, in short:
1. In "What a version promises" of `README.md`, three sentences more, only if they are true today against ADRs 0011, 0099, 0133 and the generator; a false one is corrected. The rest of README.md holds lines written by the user and is not touched.
2. `tokens/extensions.schema.json`: if a published document or view sends to it, it enters the list of addresses, with the names of the members of `$extensions`; if only our tools read it, ADR 0123 is corrected instead.
3. ADR 0164 (a line may miss its least contrast on one side) is accepted; no drawing may change for it.
4. ADR 0135's exception to ADR 0011, for `ink`, `figures`, `ligatures`, `trim`, `wrap`, is accepted, and the promise says it.
5. The names of ADR 0161 are confirmed.
6. The covers, titles, slide and sheet say that the line of the network is simulated: "100 ms line" for the upload, "20 ms line" for the search of a name, in every generated text where it lacked, with no row past its width.
7. The texts of `results/generated/texts.md` are read against the documents of monados (`../monados/docs/benchmarks/`, `../monados/modules/network/benchmark/`, `../monados/modules/disks/benchmark/`): only what is false or ambiguous is corrected.
The decisions were taken by a manager session on the user's delegation, and the ADRs must say so, never "the user decided". Nothing outside `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` may name `.ai-docs/`, an ADR or a report.

The bar: `.ai-docs/principles.md`; the checklist; the ADRs in force that the work touches (0006, 0011, 0099, 0117, 0123, 0133, 0135, 0161, 0162, 0164, 0170 and 0172); `docs/results.md`, `docs/cover.md` and `docs/sheet.md` for what is said and drawn.

The question: find what is wrong. Each finding with evidence anyone can rerun. For the docs too: read the doc of each path first (`.ai-docs/code/results.md`, `.ai-docs/code/docs/cover-and-sheet.md`, `.ai-docs/code/docs/colour.md`, `.ai-docs/code/docs.md`, `.ai-docs/code/tokens/old-names.md`, `.ai-docs/code/tokens/unheld.md`), write what it says the change does, then find where the files do otherwise. Look for sentences elsewhere in the project that the change left false: search `.ai-docs/topics/`, `.ai-docs/code/`, `docs/` and `README.md`.

Limits: no WebFetch, nothing written in the working tree, no test over two minutes. A Go test runs as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -timeout 100s ./docs/ ./results/` from <repo>. Never open `../assets/`. Write temporary files only in <scratch>/critic.

Reply with a numbered table: gravity (blocking, important, minor), the finding, its evidence (file:line or a command with its output), and the fix you would make. At most 12 findings, the gravest first; then what you checked and found right, in a few lines.

### Reply

- Given: the staged diff on `HEAD`, its three pictures, new ADR 0172, the list of what was asked and the bar. Not given: the author's verdict. While searching the reports for the 126-cover recount I also met the author's untracked report, `.ai-docs/reports/reviews/2026-12-31-implementation-last-choices.md`, and read parts of it. No finding rests on it alone.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Nothing is blocking. All paths are under `<repo>/`.

| # | Gravity | Finding | Evidence | Sure | Fix | Refuted by |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Important | **Three of the new cover phrases are wider than the 614 px of a cover once their word turns.** The register holds both directions of each phrase, and the two old phrases I measured (last column) fitted. ADR 0172 rejects "if faster to write programs" for this same fault, then accepts these. No published result shows them today. A robot adds results, so the first boot that is slower by 100% or more, or the first "Not clear" on space, loses its cover. | I measured in the pinned Chrome 159, Inter 400 at 56 px, with `fonts/`. **"more s to the passphrase:" 625**, **"if less taken by programs:" 618**, **"if more taken by programs:" 648**. Before: "more s to boot:" 366, "if less space for apps:" 524. Controls: "3 runs, 100 ms line, VM" 563 (the crit says 565) and "less taken by programs:" 574. Register: `results/monados.json`, `words`, "Passphrase asked after, median".`difference` and "Space of the programs".`percent`. Page: `<scratch>/critic/w.html` | reproduced | Find shorter forms, and measure each of the four (both words, with and without "if"). If none fits, ADR 0172 and `.ai-docs/code/results.md` name the directions that have no cover. | a render of those rows at 614 px or less, or a rule that they can never be said |
| 2 | Important | **The promise now covers the names inside `$extensions`, but nothing can keep an old one.** The list opens with "the old one works until the major version after it". `$deprecated` marks a token, never a member of ours. `tokens/extensions.schema.json` is closed. The exception in `README.md` is for `ink` and the other four "in the views" only, and only if the format takes the name. The doc of the ways does not list these members. | `README.md`: "and of the members in their `$extensions`", then "So do `ink`… **in the views**". `.ai-docs/code/tokens/old-names.md`, "What is no token", lists "a member of a result or of the views" and not this one. `grep -n -i extensions internal/dtcg/*.go cmd/generate/*.go` finds no code for a second name. | verified for the text and the docs; inferred that two members side by side is the only way | Add the member of `$extensions` to that bullet with its way (both members in the schema for one major version, not tried), and to the risks of ADR 0172. Or name the case among those that change only with a break. | a trial with `ink` and a second name side by side that a reader follows |
| 3 | Important | **`docs/colour.md` contradicts itself in two paragraphs in a row.** The first says in bold "**Only** `color.border.control.disabled` may have less". The next says in bold "**Another** line or edge may have less on one side alone". A reader who stops at the first rule breaks the second. | `docs/colour.md`, "Contrast", second and third sentences in bold. Checklist: "Two published sentences never claim opposite things of one thing". | verified | "Only `color.border.control.disabled` may have less **on both its sides**, from Lc 30 to Lc 40". Then drop the loose "on both its sides". | - |
| 4 | Important | **ADRs 0135, 0161 and 0123 do not say who gave the last yes, and two of them read as the user's.** 0135: "The user confirmed it, 2026-12-31, but for its exception to ADR 0011 (ADR 0170), accepted the same day (ADR 0172)". 0161: "Its names are confirmed", over "the user confirms the names before 1.0.0". The brief asks the ADRs to say it was the manager session. | Status lines of 0123, 0135, 0161 and 0164. `.ai-docs/topics/design/data.md:194-195`: "The user confirmed the contract… the names that ADR 0161 gave it later are confirmed". `.ai-docs/topics/design/type.md:173-174`, the same. ADR 0006, `design.md:121` and `type.md:192` do it right. | verified | Add "by the manager session, on the user's delegation" to each. | - |
| 5 | Important, to decide | **ADR 0172 overrides an explicit reserve of the user, and says that the user was told only for ADR 0006.** ADR 0170, of the user: "Not a word more enters without their yes". Principle 17 asks for the user's approval on that point of a one-way door. The delegation quoted is a general one. For the words of the promise and for the exception to ADR 0011, the ADR does not say that the user saw them. The change also deletes the open points that would have brought them up at 1.0.0. The door is still open today, since no version exists. | ADR 0172, "Decided by" and "Context"; the bullet removed from `.ai-docs/topics/design.md`, "Open points"; principle 17 | verified for the text; whether the user knew is not in the files | Say in ADR 0172 whether the user was told of these two as well. Or keep one line in `.ai-docs/topics/design.md`: who signs 1.0.0 reads the words that ADR 0172 added. | a message in which the user names the promise |
| 6 | Minor | **"less wait at boot" stays on the cover, and has the fault for which "less s to boot" was changed.** ADR 0172 says that the measure ends at the passphrase, before the desktop. The published cover takes the percent form, so the one a reader sees is the one not mended. | `results/monados.json`: `"percent": "{word} wait at boot"`. `results/testdata/monados/says.json`: "51% \| less wait at boot, s:". `../monados/docs/benchmarks/boot.md`: "from the power on to the passphrase of the disk on the screen". | verified | A form with "passphrase" that fits both ways, or the reason in the table of ADR 0172, as it does for "apps". | - |
| 7 | Minor | **ADR 0164 is accepted, but its `Details:` points to a place that is gone.** It sends to "Open points" of `.ai-docs/code/docs/colour.md`. The lines moved to "A line with its contrast on one side". Its "Decided by" still says "nobody yet", so the status must say who decided (finding 4). `.ai-docs/README.md`, "Order", lets the status and `Details:` change. | ADR 0164, `Details:`; `.ai-docs/code/docs/colour.md:31` and `:46` | verified | Point `Details:` to the new heading. | - |
| 8 | Minor | **The schema of the contrast still gives the rule with no exception.** `nontext`: "The least lightness contrast (Lc) of what is no text, against each color beside it." The accepted rule makes that false for a line. | `tokens/contrast.schema.json:34` | verified | "against the ground it is drawn on", or name the exception. | - |
| 9 | Minor | **`.ai-docs` says that each text says the simulated line, and the short ones do not say "simulated".** A cover and a title say "100 ms line". The form is the one asked for, but finding 5 of the crit was that the conditions do not say the line is simulated. The upload also loses "far server" there. | `.ai-docs/code/docs/cover-and-sheet.md`: "has nothing open: each text says the simulated line of its result"; `docs/cover.png`: "3 runs, 100 ms line, VM" | verified | "A cover and a title give its delay alone, and never say that it is simulated: 'simulated line' does not fit". | - |
| 10 | Minor | **The promise does not say which version a new choice, a new value of one or a new member of the views asks for.** ADR 0172 found the old sentence false for these, narrowed it to "a new token or class", and left the major version unsaid. A program with the closed schema is the one that breaks. | `README.md`, second paragraph of the section; ADR 0117 (a new modifier or a new value of one "is a major version after it"); ADR 0135, "Consequences" | verified | One clause: "a new choice, value of a choice or member of the views, with a major version". Or name the gap in ADR 0172. | - |
| 11 | Minor | **"no idle" says less than what it replaced.** The study measures a name asked right after another. "Not clear if there is more time to find a name…, no idle, 20 ms line, VM" does not say what was not idle, and a title has no 614 px to respect. It is clear only beside its pair, "after 20 s idle". | `results/testdata/monados/says.json`, the title of "Name looked up right after another"; ADR 0172, table | verified for the text, inferred for the reading | Try "names in a row" or "next name", measured on a cover. | a reader who gets it alone |
| 12 | Minor | **ADR 0172 miscounts its texts.** "three texts more that are false or can be read two ways", but its table has four besides the line of the upload and of the names: the two Wi-Fi measures, the space, the server with two disks, the boot. | ADR 0172, "Context" against the last table of "Decision" | verified | "four", or say that the Wi-Fi is counted with the line. | - |

- Runner-up: keep `extensions.schema.json` out of the promise and correct ADR 0123. That leaves six names free, avoids finding 2, and only the token files read by hand would lose a promise. It loses because "Foundations" of `README.md` sends readers there, and the brief made that the test. The choice stands, but it costs what finding 2 says.

Right as it is:
- **Tests:** `./docs/ ./results/ ./cmd/... ./internal/result/ ./internal/register/` are all green. I did not run the fast checks.
- **The three sentences:**
  - The minor and patch rules agree with ADRs 0011 and 0099.
  - What a claim asks of the box agrees with ADR 0133 and `docs/web.md`.
  - "An old name gives the value alone" agrees with ADR 0162.
- **The schema in the list:** `README.md` sends a reader to it, so the condition of the brief is met.
- **The exception of ADR 0135:** it names exactly the five members that a style of the views and the schema share, and a test holds it.
- **The simulated lines are true.** `cable.py` halves the delay each way, so 20 and 100 ms are the round trips. The two Wi-Fi uploads cross a simulated line by `radios.py`. The clock crosses the one of 20 ms too, as the doc says.
- **The counts of `.ai-docs/code/results.md`:** 23 phrases, 26 conditions, 7 names and 8 on no canvas match the generated file and the test.
- **The other corrected texts:** the space of the programs matches the study, and "NVMe and hard disk" matches a benchmark that simulates both.
- **The three pictures, looked at:** the new words are there, no row leaves its column, and the claim, the values and the order of the runs are as the data gives them.
- **ADR 0164:** the diff changes no token, no pair of `tokens/contrast.json` and no style sheet. The numbers of `docs/colour.md` are still measured by a green test.
- **Outside `.ai-docs/`:** a search of the changed files for `.ai-docs`, "ADR" and "report" found nothing. In `README.md` the diff touches only "What a version promises".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted in part | Measured again: "more s to the passphrase:" 625 px, and with "if" 637 and 668. "to passphrase" is 502 to 576 in its four forms: `results/monados.json`. Of the programs, "if more taken by programs:" is 648, but `proofs()` of `internal/result/spoken.go` writes "if more MiB of programs:" beside it, 597, so that result keeps its cover | work: a phrase was measured with the word of today alone |
| 2 | Accepted | `.ai-docs/code/tokens/old-names.md`, "What is no token", and a risk in ADR 0172: both members stand in the schema for one major version, not tried | held: `.ai-docs/code/tokens/old-names.md` |
| 3 | Accepted | "may have less on both its sides", then "Another line or edge […] on one side alone"; `TestThePageOfColorGivesItsLimits` holds the first, two faults red | held: `.claude/skills/revisiona/checklist.md` |
| 4 | Accepted | the status of 0123, 0135, 0161 and 0164, and the two topics, say "by the manager session, on the user's delegation" | held: `.ai-docs/decisions/0161-the-gap-inside-a-control-is-space-within-control-and-no-member-of-a-result-repeats-its-parent.md`, "Decided by" |
| 5 | Accepted | ADR 0172 says that the delegation answered a summary which named what waited for the user, as the session that gave it reports. This run did not see that message | work: the brief said it, and the ADR did not |
| 6 | Accepted | the reason stands in the table of ADR 0172: "wait at boot" names a wait and not the boot, and "more wait for passphrase:" is 624 px | |
| 7 | Accepted | `Details:` of ADR 0164 | |
| 8 | Accepted | `tokens/contrast.schema.json`, `nontext`: one sentence more, for a line and an edge | |
| 9 | Accepted | `.ai-docs/code/docs/cover-and-sheet.md` says what a cover and a title leave out | |
| 10 | Accepted | ADR 0172, "Consequences", names the gap; the list does not grow by a word that nobody decided | |
| 11 | Rejected | both forms proposed are too wide with the line beside them: "Names in a row, 20 ms line, VM" 759 px, "Next name, 20 ms line, VM" 654. A condition has one short form for a cover and a title. That nobody was asked how it reads is under "Not verified" | |
| 12 | Accepted | the count in "Context" of ADR 0172 | |

### Rebuttal

None: the one rejected finding is minor.
