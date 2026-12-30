<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the incident of 2026-12-30, decimals of pairs

The brief and the reply, word for word. Only the paths of the machine are changed: `<repo>` is the worktree
of the work, and `<scratch>` a folder outside it. The verdicts are in the report,
`.ai-docs/reports/incidents/2026-12-30-decimals-of-pairs.md`.

## Brief

You are given the draft of a postmortem of a fault in Armorer, a Go module. Find what is wrong. Each finding with evidence anyone can rerun. The main question: is the cause it names the root, or a symptom? Then: is each number and each claim in it true, is an option missing, does the fix do all that is needed and nothing more, and do the tests it proposes hold the fix?

The work, whole:
- The report: <repo>/armorer/.ai-docs/reports/incidents/2026-12-30-decimals-of-pairs.md ("Independent critique" and "Sources" are still PENDING: that is no finding).
- Its folder, with the tried fix and the counting trial: the same path without `.md`, `source/fix.diff` and `source/count_test.go`.

Read first, in that worktree (<repo>/armorer): `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/code/internal/result/verdict.md`, `.ai-docs/code/results/random.md`, `.ai-docs/decisions/0153-*.md`. Then the code: `internal/result/digits.go`, `internal/result/judge.go`, `internal/result/read.go`, `results/levels_test.go`, `results/page_test.go`, `results/random_test.go`, `results/given_test.go`.

The bar: `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`; the ADRs in force of the area; and the bar of an incident: evidence before hypothesis, the root cause and not the trigger, why the tests did not catch it, blameless, each claim with its source and how sure it is.

Scratch copies, where you may write and run: <scratch>/critic/today/armorer (the code of today) and <scratch>/critic/with-fix/armorer (with the fix and its rows). Change nothing in the worktree or anywhere else.

Limits, all strict:
- Run Go only through <scratch>/critic/go.sh, from inside a scratch copy, as `<scratch>/critic/go.sh test -count=1 -timeout 60s -run '<name>' ./results`. It caps memory and time. One at a time, never two. No run longer than a minute: name one test with -run, never `./...`. Errors that start with "mise" come from the shell and mean nothing.
- To count with the trial: copy `source/count_test.go` into `results/` of a scratch copy; its header says how to run it. At most 2,000,000 results with LOST=1, or 100,000 without.
- No `WebFetch`, no push, no commit, no `gh` call that writes, never raise your privileges.
- Do not read files in any `rossi/` folder or in other worktrees.

Return your findings in the shape your definition asks for, in English.

## Reply

- **Given:** the draft report, `source/fix.diff`, `source/count_test.go`, two scratch copies, the docs and code you named. **Not given:** the two logs of the session that went red, the ranges behind the totals, and the trial behind "6 of 160,000". I followed no author's verdict.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Verdict on the main question:** the named cause is real, and it explains the red. It is one level short of the root. The reader takes the decimals of a run from its value, not from its text. With the fix in, the sentence of the incident is still written, word for word (finding 1).

In "Evidence", `S` is `<scratch>/critic`. The fixed code sits at `S/with-fix`, not at `S/with-fix/armorer` as the brief says.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The fix leaves the same false sentence, and the option that would reach it is missing.** Runs 10.0, 10.0, 10.0, 10.0 against 8.0, 9.0, 9.0, 9.0, all to one decimal, still give "−1.3 ms, the mean of 4 pairs, from −2.0 to −1.0" for −1.25. `digits` 1 is still accepted, and the general test finds no fault. Why 3 names the mechanism ("an exact fraction keeps no final zero"), but Why 5 calls the root a confusion over the word "runs". The report does disclose the loss of zeros under "Seen beside it", but as another matter, with no criterion, no owner and no doc to record it. The missing option is to keep the decimals of each run as typed when `Number` is read, and take the limit from those. It would cover both faults and would need the same change in the test's `places()`. It may lose on size, but the table must say so. The Summary also overstates the rule: "The rule allows less than a tenth" is not so where the runs count as whole, because the limit of one decimal past them stops it first. | important | In `S/with-fix`, `go.sh test -count=1 -v -run '^TestSay$' ./results` (my `results/zz_test.go`): the sentence above, with and without `digits` 1, and an empty fault from `textsOf()`. The incident's own runs give −1.25 there, and `digits` 1 gets "write 2". `internal/result/read.go:80` keeps only the value | reproduced | a run of the fixed code on those numbers that says −1.25, or a rule that says a typed final zero does not count |
| 2 | **The check that would have caught this is named and then dropped.** "Why the tests did not see it" and "Went badly" both blame `decimals()` for asking `things` alone. No action extends it, and nothing says why. So the common form of the fault, too few decimals, stays out of sight of the general test, held by two rows alone. The extension works. Asked of pairs by the level alone, as the reader does, it finds 12 red of 100,000 today, all with the cause, and 0 with the fix. | important | I patched `results/page_test.go` in both copies with `S/ask.py`, then ran `START=0 MANY=100000 go.sh test -count=1 -v -run '^TestCountPairs$' ./results`. Today: `red, with the cause: true:12`. With the fix: no red | reproduced | an extended check that goes red on the fixed code for a right sentence |
| 3 | **"6 of 160,000 results: one run in about 4" does not hold when rerun.** I find 12 in 100,000, about one for each run of 8,000, so more than half of the runs would be red. The report does not say how the check was asked, and that matters. Dropping the `things` condition alone also gives 101 reds without the cause, today and with the fix, because `fewest()` reads each difference and the reader reads the level. A reader who follows the report's words gets 113 reds, not 4 or 5. | important | Same command, with `text.Kind == "things"` widened to take `"pairs"`. Today: `false:101, true:12`. With the fix: `false:101` | reproduced | the patch and the range that gave 6 of 160,000 |
| 4 | **The proposal for the skill is missing.** The report says what the bar of `/implementa` lacks, and gives no line, no place for it and no answer of the user. The new row of "Escapes" in `.ai-docs/skills.md` says the line "waits for the yes of the user" and points to this report, which does not have it. | important | `.claude/skills/sre-indaga/SKILL.md`, "Report", item 5: "with its proposal and the answer of the user". `.ai-docs/skills/learning.md`, "The proposal": "the text, word for word". Report, line 78 | verified | the line, word for word, in the report |
| 5 | **The evidence for "all of the cause" is weak outside pairs.** "16,000 of every kind: none red" cannot exclude another chance red. No event in 16,000 still allows, at 95%, about 3 in 16,000, which is 1.5 for each run. The fault itself, at 9 in 11.8 million, would not show there either. So "Red only for a fault: yes" for option A is shown for pairs, not for the general test. The report should say so, or count the green runs since 2026-12-29. | minor | Arithmetic on the report's own numbers. `source/count_test.go` skips every kind but pairs (`isPairs`) | verified | a count over all kinds large enough to bound the rate well under one run in 160 |
| 6 | **The main counts cannot be rerun as written.** 11,806,417 has no start and no range, and the header of the trial gives `MANY=6000000`. The ten red seeds are not listed. The report does not say whether that total used `LOST`, which sees only results that have the cause. The kept trial does not print "65,889 pairs that the reader took" either: its "read" also counts the pairs that the reader refuses. | minor | On `START=0 MANY=100000` the trial prints 8,810 + 162 = 8,972 "read", while `Read()` takes 5,484 of them, 99 with the cause. Scaled to 1.2 million, those agree with 65,889 and 1,256, so the numbers look right and their label in the trial is wrong | reproduced | the ranges and seeds in the report, and a trial that counts what `Read()` takes |
| 7 | **"No earlier red was found" leaves out part of its own window.** The check came in at 17:56 UTC on 2026-12-29, and the report looks from 21:41 UTC. The CI workflow also failed on the default branch at 18:22, 18:41, 19:00 and 19:59 UTC. I read those four logs, and none names the test, so the conclusion stands on the default branch. Failed runs of pull requests, which "Impact" says can be hit, are not mentioned. | minor | `gh run view <id> --log-failed` for 52584841671, 52588294202, 52591600433 and 52602052076: no match for `FuzzEveryWordIsTrue` or `others tell more` | verified | the ids of the runs read, from 17:56 UTC on |
| 8 | **"Way back" tells people to dismiss a red by its message alone.** Any later fault in the decimals of pairs gives the same two messages. The advice needs the sign of the cause: the runs have more decimals than each of the differences. | minor | Report, line 31. `results/levels_test.go` and `results/page_test.go` give those messages for any wrong decimals of pairs | inferred | a message that only this cause gives |
| 9 | **The first red has no source that others can open.** The timeline cites "the two logs of the session `manager-sessioni-claude`", with no path, commit or line. The start and seed are given, and they are enough to rerun it. | minor | Report, line 42 | verified | the lines of the logs kept in the report's folder |

- **Runner-up:** I see two.
  - **B, the test counts as the reader does:** pairs are published nowhere, no program calls the reader, and the reader already says −1.3 for −1.25 when the runs are whole, or are typed with a final zero. So B would extend a limit that the project accepts there, and remove the red with no change to the words. It still loses, because it hides a sentence that the runs can correct.
  - **The unlisted option, decimals kept as typed:** it is the stronger rival. It removes the inference itself, for every kind, and 83 published results lose a zero today. Its cost is a wider change, to the reader and to the test, and possibly to the words of published results. That is a fair reason to choose A now, if the report says it.

- **Right as it is:**
  - The red repeats: `RESULTS_START=6893268372970952666` fails at `seed#6417` on today's code, and passes with the fix.
  - The reader is wrong and the test is right on the incident's result. The arithmetic of both tables is correct.
  - The code lines cited hold: `digits.go:202`, `:298`, `:452` and `judge.go:165`.
  - The example with 9.4 gives "−1.23, from −2.00 to −0.90", as written.
  - On 2,000,000 results from `START=30000000` with `LOST=1`, today's code has 4 reds and the fix has none, on the same 3,606 results.
  - The rate follows from its count: 9 in 11,806,417 is one run in 164, between 87 and 359. My 4 in 2 million is higher, but its interval overlaps.
  - Each of the three rows is the only one that fails when its use is put back. I ran the two table tests that read them, with each use undone in turn.
  - All of `internal/result` passes with the fix. I did not rerun `internal/register`, `cmd/generate` or the whole of `results/`.
  - `fix.diff` matches the fixed copy, and changes nothing outside `digits.go` and the rows. For the other kinds `all()` gives the same runs as before.
  - `published.jsonl`, `drawn.jsonl` and `monados.json` hold no pairs, and `signed.jsonl` holds one. Of the 856 published results, 83 lose a final zero. I did not check that none of those breaks the rule of the tenth.
  - The commit times, the 56 files of `2481a2a8` and the quote from the schema are correct.
  - No ADR and no line of the changelog is needed for A: both already say "the runs".

**Limits of my runs:** the machine was under heavy load, about 90. Two of my runs hit the 60 s limit and I draw nothing from them: 40,000 results of every kind, and the general test four times in a row. I did not rerun the 11.8 million, the 5 million or the 1.2 million. I changed only the scratch copies: `count_test.go` and `zz_test.go` are still in `results/` of both, and `ask.py`, `mut.py`, `digits.keep` and `page.keep` are in `S`. `digits.go` and `page_test.go` are back as they were.
