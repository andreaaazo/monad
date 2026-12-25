<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the general test, 2026-12-25: the brief and the reply of the mutation trial

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-general-test.md`, word for word, with the home folder written `~`.

## Brief

`````text
You run a mutation trial on a test, in your own scratch copy. Answer in English.

The work to read, in place and without changing it: ~/Dev/monad/.claude/worktrees/result-general-test/armorer
- `internal/result/` is a Go package that reads a result of a benchmark (`Read`) and judges it (`Judge`): `judge.go`, `digits.go`, `claim.go`, `ends.go`, `number.go`, `read.go`, `words.go`, `trend.go`. Its doc is `.ai-docs/code/internal/result.md`; the contract in words is the section "A result as data" of `README.md`, and ADRs 0111, 0112, 0118 in `.ai-docs/decisions/`.
- The test under trial is new and not committed: `results/random_test.go`, `truth_test.go`, `scan_test.go`, `levels_test.go`, and the hunk of `agree_test.go`. It makes 8,000 random results at each run, and claims to stop a false verdict.

The question: which small fault in `internal/result/` makes `Judge()` or `Read()` say something false of the numbers, or refuse what is right, and is NOT seen by this test? Make six faults, one at a time, each a plausible slip of a programmer (a value changed, a condition inverted, one element left out, a wrong operand), and each such that a reader of the page would be told something false or would be refused wrongly. Prefer faults that you expect the test to miss, after reading how it checks. Do not make faults that only change the wording of a message, or that change nothing. For each, first show with one concrete result (a small JSON given to `Read` and `Judge`) that the faulty code says something false, then run the test.

Then, if you have room, look at the test itself: one thing that it would accept and that is false (try it), and one thing that it would refuse and that is right.

How to run, from your copy:
- Make the copy under ~/.claude/jobs/4c8f8c6a/tmp/trial6 (create it; copy go.mod, go.sum, internal/, results/, README.md of armorer with plain `cp -r`). Write nothing anywhere else, and nothing in the worktree. No git command.
- Go is ~/.local/share/mise/installs/go/1.27.5/bin/go. Set `GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache`, `GOMAXPROCS=3`, `GOFLAGS=-mod=mod` only if needed.
- EVERY command that runs or builds a test starts with this ceiling, one at a time, never two together: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`. Exit 137 or 124 means the fault was seen, not a trial to repeat.
- The test alone: `go test -count=1 -timeout 60s -run 'Fuzz|Found' ./results` (about 3 s). Its results change at each run: `RESULTS_START=<n>` fixes them. Try a fault that survives on three starts before you call it survived. Then say whether the listed cases see it: `go test -count=1 -timeout 60s ./internal/result ./results`.
- Never start a longer fuzz run (no `-fuzz`). No web access is needed: use none.

Return, in at most 600 words: a table with, for each fault, the file and line, the change (before and after), the false thing it says with the concrete result, and "seen by <test>, on n results" or "survived on three starts", and whether the listed cases see it. Then what you found in the test itself, each with the result that shows it. Say what you did not try. Say plainly when you found nothing.
`````

## Reply

`````text
All six faults survived the test on the three starts (1000003, 77000000, 123456789). One of them (6) was seen by one of five more starts. The listed cases see all six. Unchanged code: all green.

| # | File:line, before → after | False thing said, with the concrete result | Random test | Listed cases |
| --- | --- | --- | --- | --- |
| 1 | `ends.go:72` `ends := int(result.Claims.Ends…)` → `ends := leastAtEnds` | Trend 10,10,10,20,20,30,30,30, `ends` 4, apart, 10%: says **holds, "+20 ms"**; truth is mixed, "Not clear" | survived | seen, `TestReadingSaysWhatIsListed` |
| 2 | `words.go:491` `case words.unitFilled()` → `!words.unitFilled()` | 10 against 12 ms, `difference` "{word} {unit} to read files": **refused** as having no unit; truth "+20%" | survived; "a phrase with no unit" goes from 265 to 776 of 8,000 | seen, 11 or more tests of `results` |
| 3 | `trend.go:153` `values()/bothEnds` → `len(….Runs)/bothEnds` | 10,10,null,null,30,30, `ends` 3: "Not clear" from 3+3 runs where 4 were measured; truth is a refusal. With two values `Judge()` **panics** | survived | seen, `TestReaderRefusesByName`, `TestRefusalSays…` |
| 4 | `digits.go:159` `(hides() \|\| strays())` → `strays()` | 100.4 against 105.3 ms, `least` 5, no `digits`: **refused**, "write 1"; truth "+4.9 ms" | survived; digits refused 63 → 75 | seen, `TestReadingSaysWhatIsListed` |
| 5 | `judge.go:196` `group(&result.Things[1], differences())` → `Things[0]` | Pair ext4 10,10,10, monados 12,12,13: the +2 ms is **given to ext4** | survived | seen, `TestReadingSaysWhatIsListed` |
| 6 | `claim.go:83` `if !hidden && …` → `if digits == mostDigits \|\| !hidden && …` | 10,000,000 against 10,999,999, 10%: unclear, yet **"+10.0000%"**; truth "+9.99999%" | survived the three; of five more, start 5 saw it, on 1 result | seen, `TestReadingSaysWhatIsListed` |

**Why they pass.** I put each concrete result in `found.jsonl` of my copy, to part the two causes.
- **The generator never makes it (1, 3; 6 rarely).** `ends` is always 3, marks always 8, and a series has one null at most. The checks do catch the results of 1 and 6 once they are there.
- **The checks do not look (2, 4, 5).** These pass even with the result in the file:
  - `agrees()` takes any reader refusal named `ErrNames` or "the unit in it as a word", without asking whether it is true.
  - `obeys()` takes any `ErrDigits` that has a way out, even where `digits` was left out and could be computed.
  - Nothing reads `Group.Thing`.

**The test itself**

*Accepts, and false.* `starts()` in `scan_test.go` compares with `EqualFold`, so a unit in other letters passes. With `strings.ToLower(result.Unit)` in `apart()` (`claim.go:67`), 10 against 22 MW reads **"+12 mw"**. It survived three starts, and the result passes from `found.jsonl` too. The README says "in its own letters". The listed cases see it (`drawn`, `published`).

Two more passed three starts, and the listed cases see both:
- **`byShare` always true** (`judge.go:258`): 20 against 23 ms, 10% and `least` 5, reads "Not clear, +15%" instead of "+3 ms". The number is right, but it shows the limit that was reached.
- **`owner != thing` left out** (`read.go:344`): a thing whose `said` equals its own `name` is refused.

*Refuses, and right.* Each was tried on the unchanged code through `found.jsonl`:
- **Runs of five decimals:** 0.00010 ×3 against 0.00012 ×3 s. `Judge()` rightly says "+20%"; the test fails with "none say it so". `levels()` tries 0 to 4 decimals, and the reading computed 5. Random runs have three at most, so it never shows.
- **A right refusal of the reader:** a trend with 5 values and `ends` 3. `agrees()` fails with "only one refuses", since it knows two reader-only rules, while `apartRules()` lists six. From reading, the other rules there would do the same (unequal pairs, runs against marks, an unnamed claim, an unmeasured figure); I tried only this one.
- **An Arabic name with a vowel mark,** U+064E: reader and schema take it, `named()` calls it "an accent apart". I know of no single-character form of it.

The first two will bite whoever widens the generator or adds such a result to `found.jsonl`.

**Not tried:** faults in the schema, in the word lists or in the units never generated (ns, min, h, d, months); numbers with an exponent; pairs with unequal runs; `Group.Thing` or `Group.Runs` elsewhere than in pairs; the levels as written, which are not exported; any `-fuzz` run.

I also copied `CHANGELOG.md` into the copy, since `TestDocsNameEachKindOfAResult` reads it. I changed nothing in the worktree. The copy is back to the original code, in `~/.claude/jobs/4c8f8c6a/tmp/trial6`; `_mut.sh` and `_cases.jsonl` there redo the faults.
`````
