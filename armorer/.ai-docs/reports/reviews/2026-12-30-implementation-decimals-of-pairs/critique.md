<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of decimals of pairs, 2026-12-30

The brief and the reply, word for word. Only the paths of the machine are changed: `<repo>` is the worktree
of the work, and `<scratch>` a folder outside it. The verdicts are in the report,
`.ai-docs/reports/reviews/2026-12-30-implementation-decimals-of-pairs.md`.

## Brief

You are given a change to Armorer, a Go module: a fix of its reader of results, with its test rows and its docs. Find what is wrong. Each finding with evidence anyone can rerun. The fidelity of its docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise. And: does the change do what was agreed, no less and no more?

What was agreed: actions 1, 2 and 3 of "Fix" of <repo>/armorer/.ai-docs/reports/incidents/2026-12-30-decimals-of-pairs.md. That report is committed and is not under review: it is never rewritten. Its table at the top says what was asked and answered.

The work, whole, not committed yet, in <repo>/armorer:
- <scratch>/critic2/work.diff, the whole diff: `internal/result/digits.go`, `internal/result/testdata/sentences.jsonl`, `results/testdata/found.jsonl`, `.ai-docs/code/internal/result/verdict.md`, `.ai-docs/code/results/unheld.md`, and a new script, `.ai-docs/reports/reviews/2026-12-30-implementation-decimals-of-pairs/source/faults.py`, which makes one small fault at a time in the lines that the change adds.
- The report of the implementation is not written yet: that is no finding.

Read first, in that worktree: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/code/internal/result/verdict.md`, `.ai-docs/code/results/random.md`, `.ai-docs/code/results/unheld.md`, `.ai-docs/decisions/0153-*.md`. Then the code: `internal/result/digits.go`, `internal/result/judge.go`, `internal/result/read.go`, `internal/result/says_test.go`, `results/levels_test.go`, `results/page_test.go`, `results/random_test.go`.

The bar: `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`; the ADRs in force of the area.

Scratch copies, where you may write and run: <scratch>/critic2/before/armorer (the code before the change) and <scratch>/critic2/after/armorer (with it). They hold no `.ai-docs/`. Change nothing in the worktree or anywhere else.

Limits, all strict:
- Run Go only through <scratch>/critic2/go.sh, from inside a scratch copy, as `<scratch>/critic2/go.sh test -count=1 -timeout 60s -run '<name>' ./internal/result`. It caps memory and time. One at a time, never two. No run longer than a minute: name one test with -run, never `./...`. The machine is shared and under load.
- Run Python as `/usr/bin/python3 -I <script>`. Errors that start with "mise" come from the shell and mean nothing.
- No `WebFetch`, no push, no commit, no `gh` call that writes, never raise your privileges.
- Do not read files in any `rossi/` folder or in other worktrees.

Return your findings in the shape your definition asks for, in English.

## Reply

- Given: the diff, the committed incident report (the agreement), the docs, code and bar that the brief names, and two scratch copies. Not given: the implementation report, or any output of the author's fault run. The brief stated no verdict to set aside.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback.

**No blocking finding. I found no fault in the Go change. The one important finding is in the evidence script.**

What the docs say the change does, written down before I read the code:
- `verdict.md`: the cap on the decimals comes from the runs that were measured, for pairs too, so 10.9 and 8.9 give "−2.0".
- `unheld.md`: the general test asks for enough decimals of `things` alone. A reader that counts the differences is red about once in 160 runs, and three listed rows hold it.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `faults.py` silently tests almost nothing when given an ordinary diff. `added()` advances its line counter only on `+` lines, never on context lines, so it is right only for a diff made with `-U0`. The usage says just `<diff>`, and nothing checks the input. On the diff of this very change it finds 3 faults of 39, all on line 452. It never touches `takes()`, `setDigits()` or `mostPlaces()`, and it exits as if all were well. Whoever reruns the evidence can conclude "all caught" from 3 faults. Fix: advance `at` on context lines too, or refuse a diff that has them. | important | `/usr/bin/python3 -I <faults.py> list <work.diff> internal/result/digits.go`, from `after/armorer`, prints 3 lines (0 to 2, all at 452). The same command on a `diff -U0` of the two `digits.go` prints 39 (lines 201 to 462). Cause: the last `elif` of `added()`. Principle 11: no silent fallback. | reproduced | A run of `list` on `work.diff` that prints the 39 |
| 2 | Two of the 39 faults prove nothing about what they are meant to test. `exact(thing.Runs)[:1]` and `[1:]` panic on a thing that has no runs, so they go red by a crash, not because a test saw too few runs read. If the report counts them as caught, the count is inflated by two. The property itself is held: my versions that do not crash are both red. | minor | Faults 32 and 33 of the `-U0` list: "slice bounds out of range" at `digits.go:461`, in both test packages. With `exact(thing.Runs[:min(1, len(thing.Runs))])` and its `[min(1, …):]` twin, `TestReadingSaysWhatIsListed` fails on listed rows, such as "more decimals in a run than in any level". | reproduced | A run where 32 and 33 fail on an assertion |
| 3 | The docstring promises faults of "each value, call, sign and statement". No pattern in `NEAR` removes or changes a whole statement. No fault touches `reading.digits = start` or `levels, _ := reading.numbers()`; the first is a context line, the second is an added one. | minor | The `NEAR` table, and the `-U0` list, which has no entry for line 289 | verified | An entry in the list that drops a statement |
| 4 | Two docs now disagree about the general test. The new bullet of `unheld.md` rightly says that it asks for enough decimals "of `things` alone". The table of `random.md`, in the row of the two sentences of a page, still says that all the numbers of a sentence, "the runs of pairs and of an outcome too", are "no fewer than the least level needs" where no difference is told. For pairs that is false, and it is the very blind spot of this incident. The sentence is older than the change, but the change documents the gap in one file and leaves the opposite in the other. Fix: add "of things" there. | minor | `.ai-docs/code/results/random.md:68`; `results/page_test.go:153`, `if text.Kind == "things" && …` | verified | A check of too few decimals that runs for pairs |

- Runner-up: option B, where the test counts as the reader did. Its case is that it changes no written word, no published result is of pairs, and the package may be removed. A also has a visible cost: pairs whose differences are simple now show zeros. "−2 ms" becomes "−2.00 ms" for 10.1234 and 8.1234, two decimals more, where the incident report speaks of "one decimal more". B still loses, because "−1.3" for −1.25 would stay, with a test that agrees with it.

**Does it do what was agreed?**
- Action 1: yes. The four functions and the three uses match the agreed `source/fix.diff`, by reading one beside the other.
- Action 2: yes, three rows in the two files named.
- Action 3: yes. The rest of that paragraph is only wrapped again.
- Beyond the three actions: the bullet of `unheld.md` and `faults.py`. Neither changes behaviour. The bullet records the gap that the agreement left open, and `CLAUDE.md` asks for docs kept in line. I do not count this as a fault, but the report should name both as additions.

**Right as it is:**
- Each of the three uses is held by its own row. Put back alone, `takes()` turns only the `found.jsonl` row red, the loop only "whose differences are whole", and the start only "whose differences are one whole number" (faults 6, 26 and 15, on the two list tests).
- Other faults: I ran 20 of the 39 against the two list tests, and every one was red in at least one of them. I did not run the other 19.
- Other kinds: `all()` gives the thing of an outcome, the things and every series, so the cap reads the same runs as before for all but pairs. By reading, and the listed rows pass.
- No new wrong refusal of pairs: I compared before and after on 20,004 results of pairs, 20,000 of them random with 0 to 5 decimals. No result without `digits` became refused. One with `digits` 1 did, rightly: "−3.7, from −4.0 to −3.0" for a mean of −3.67, now "write 2".
- The example of `verdict.md`: 10.9 and 8.9 give "−2.0 ms, one pair". Before the change they gave "−2 ms".
- The open point on final zeros is still true: 10.0 against 8.0, 9.0, 9.0, 9.0 still says "−1.3".
- `TestReadingSaysWhatIsListed` and `TestEveryWordIsTrueOfWhatWasFound` pass with the change.
- `README.md`, `CHANGELOG.md` and the schema already state the rule in terms of the runs, and need no change.

Not verified: the rate of "about 160 runs", which I take from the incident report; `FuzzEveryWordIsTrue`, the whole unit tests and the lint, which I did not run. I changed nothing in the worktree. The scratch code is back as it was, and my trial files are removed.

Files: `<repo>/armorer/.ai-docs/reports/reviews/2026-12-30-implementation-decimals-of-pairs/source/faults.py`, `<repo>/armorer/.ai-docs/code/results/random.md`, `<repo>/armorer/.ai-docs/code/results/unheld.md`, `<repo>/armorer/internal/result/digits.go`.
