<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the verdict of a trend, 2026-12-25: the brief and the reply of the mutation trial

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend-verdict.md`, word for word, with the home folder written `~`.

## Brief

`````text
You run a mutation trial: you plant small faults in new code, one at a time, and report which unit test sees each. You change nothing in the working tree, and you judge nothing else.

The work: in the git worktree ~/Dev/monad/.claude/worktrees/result-contract, branch `feat/add-the-verdict-of-a-trend`, project `armorer/`, the last commit (`git show HEAD`) gives the Go package `armorer/internal/result/` the verdict of a trend: the file `ends.go` and the lines it changes in `judge.go`, `digits.go`, `number.go`, with the test `says_test.go` and its data `testdata/verdicts.jsonl`, `testdata/bases.json`. It takes a series of values over time, compares the median (or mean) of the first `ends` values of each claimed series with that of its last ones, and refuses a claim that the first series changes most where another changes as much.

Read first, in this order: `armorer/CLAUDE.md` (its rules bind you: principles, commands), `armorer/.ai-docs/code/internal/result.md` (sections "How a difference is judged" and "How the verdict is held"), then the diff of the last commit, `ends.go`, `judge.go`, `trend.go` (what the reader has checked before) and the test.

What to do:
1. Copy the project to a new scratch folder: `mkdir -p ~/.claude/jobs/4c8f8c6a/tmp/p8/trial5b && git -C ~/Dev/monad/.claude/worktrees/result-contract archive HEAD armorer | tar -x -C ~/.claude/jobs/4c8f8c6a/tmp/p8/trial5b`. Work there only. Never write in the worktree, never use `git stash`, never push.
2. Before any change, see the tests pass there.
3. Make six small faults, one at a time, in the code of the last commit and never in the tests. A script has already changed every single token alone (each comparison, sign, number, message, name, loop bound, condition forced true or false, line deleted), so do not repeat those; the faults already planted by hand are the list `PLANTED` in `armorer/.ai-docs/reports/reviews/2026-12-25-implementation-result-trend-verdict/source/faults.py`: do not repeat them either. Think of what a tired engineer would really get wrong in this domain: a value read from the wrong place, a state shared between two series, a rule applied to a series, a kind or a unit it does not concern, a step in the wrong order, a refusal that names the wrong one. Each must be a fault whose result differs for some valid input: name that input, and what a right and a wrong reading say of it.
4. For each, run the unit tests of the package, put the file back, and note the test and the row that failed, or "survived".

How to run, always with this ceiling, one process at a time (the machine is shared):
`export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache GOMAXPROCS=3; cd <scratch>/armorer && nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -timeout 60s ./internal/result`
An exit of 137 or 124 is a fault that was seen, not a trial to run again. No long or fuzz test. No network, no WebFetch. Leave the scratch folder where it is.

Report, short: for each of the six, the file and line, the change in one line (old → new code), the input it breaks with what the right code and the faulty code say, and the test and row that failed, or "survived". For each survivor, the exact row of `verdicts.jsonl` that would kill it, tried: green on the right code, red on the fault. If on the way you find an input where the code as it is says something wrong, or stops, name it first.
`````

## Reply

`````text
All six faults survived: the package tests stayed green on each. Each one is killed by one new row, which I tried green on the right code and red on its fault. I picked the faults after reading the rows, aiming at gaps, so 6 of 6 is not a survival rate.

**The code as it is:** I found no input where it says something wrong or stops. I tried 16 more inputs by hand:
- the mean of thirds, a fall to zero, and both series starting from zero;
- values of 1e-12, and a change of 0.1 on 9e14;
- a series too short to compare, with and without `most`;
- digits that hide the change while `most` is also false.

Before any change, and again after the files were put back, the tests pass in scratch. The scratch package is identical to the worktree's, and the worktree is clean. I ran only `./internal/result`.

All rows below lie on the base `trend` (`ends` 3, median, km²).

**1. `ends.go:68-72`: a gap inside an end counts as one of its values. Survived.**
- **Change:** `runs := exact(series[place].Runs)` cut by `ends` → trim the nulls at the two outer edges, cut `ends` marks, then `exact()` each end.
- **Input:** `1,null,2,3,6,7,null,8`. Right: levels 2 and 7, "+5 km²". Faulty: 1.5 and 7.5, "+6.0 km²".
- **Why it passes:** the planted "counts the marks" is a near relative. The existing gap row has its nulls only at the edges and between the ends.
```
{"name": "one series, with a value missing within each end", "of": "trend", "runs": "1,null,2,3,6,7,null,8", "says": {"levels": ["2", "7"]}}
```

**2. `digits.go:144`: decimals are read from the two ends of each series, not from the values between. Survived.**
- **Change:** `runs = append(runs, exact(series.Runs)...)` → `first, last := reading.Result.ended(series.Name); runs = slices.Concat(runs, first.Runs, last.Runs)`, skipped when there are no claims.
- **Input:** `2,2,2,3.25,4,4,4`. Right: 2.00 and 4.00, "+2.00 km²". Faulty: 2 and 4, "+2 km²".
```
{"name": "one series, and the decimals of a value between its ends", "of": "trend", "runs": "2,2,2,3.25,4,4,4", "says": {"levels": ["2.00", "4.00"]}}
```

**3. `digits.go:144`: the least level is looked for among the values of every series, not among the claimed levels. Survived.**
- **Change:** the same line, followed by `levels = append(levels, exact(series.Runs)...)`.
- **Input:** `20,20,20,40,40,40|2.25` six times. Right: 20 and 40. Faulty: 20.00 and 40.00, "+20.00 km²".
```
{"name": "two series, and the least level is of the one that is not claimed", "of": "trend", "runs": "20,20,20,40,40,40|2.25,2.25,2.25,2.25,2.25,2.25", "says": {"levels": ["20", "40"]}}
```

**4. `ends.go:53`: a series with no percent is not compared at all, not even in the unit. Survived.**
- **Change:** before the `if`, add `if most.part == nil || other.part == nil { continue }`.
- **Input:** `0,0,0,9,9,9|2,2,2,20,20,20`, `most` of one. Right: refused, "two changes as much as one". Faulty: "holds, +9 km²".
- **Why it passes:** the two rows that start from none only hold cases where the claim is true.
```
{"name": "most, from a level that is none, and another changes more", "of": "trend", "runs": "0,0,0,9,9,9|2,2,2,20,20,20", "more": {"claims": {"ends": 3, "series": ["one"], "most": true}}, "says": {"refused": "refused: a first series that does not change most: /claims/most: leave it out, or claim first the series that changes most, in the unit and in percent: two changes as much as one"}}
```

**5. `ends.go:56`: the refusal names the first series of the data, not the first one claimed. Survived.**
- **Change:** `result.Claims.Series[0]` → `result.Series[0].Name`, in the message only.
- **Input:** `10,10,10,40,40,40|10,10,10,20,20,20`, `most` of two. Right: "one changes as much as two". Faulty: "one changes as much as one".
- **Why it passes:** in every refused row the first series claimed is also the first of the data.
```
{"name": "most, of the second, and the first changes more", "of": "trend", "runs": "10,10,10,40,40,40|10,10,10,20,20,20", "more": {"claims": {"ends": 3, "series": ["two"], "most": true}}, "says": {"refused": "refused: a first series that does not change most: /claims/most: leave it out, or claim first the series that changes most, in the unit and in percent: one changes as much as two"}}
```

**6. `ends.go:53`: with a measure in %, `most` is asked in points alone. Survived.** The fault copies the `Unit != percent` exception of `figure()` to a place it does not belong.
- **Change:** `|| reaches(other.part, most.part)` → `|| result.Unit != percent && reaches(other.part, most.part)`.
- **Input:** unit `%`, `50,50,50,60,60,60|2,2,2,5,5,5`, `most` of one. Right: refused, "two changes as much as one". Faulty: "holds, +10 points".
- **Which reading is right:** I took the README and the schema, "in the unit and in percent", which make no exception for a measure in %.
```
{"name": "most, of shares, and another changes more in percent alone", "of": "trend", "runs": "50,50,50,60,60,60|2,2,2,5,5,5", "more": {"claims": {"ends": 3, "series": ["one"], "most": true}, "unit": "%"}, "says": {"refused": "refused: a first series that does not change most: /claims/most: leave it out, or claim first the series that changes most, in the unit and in percent: two changes as much as one"}}
```

With its row added, each fault fails `TestReadingSaysWhatIsListed/verdicts` at that row, and no other row fails. The six rows together are green on the right code.

None of the six is in `judge.go` or `number.go`. None is a state shared between two series or a step in the wrong order, so this trial says nothing about those.

The scripts are in `~/.claude/jobs/4c8f8c6a/tmp/p8/trial5b/`: `trial.py` (the six faults), `more.py` (what each input says, and the extra inputs) and `run.sh`. In `trial.py`, row 1 also asks for a `verdicts` text typed with a plain space where the code writes a no-break one, so that version fails on the right code. The row above, with levels alone, is the corrected one, tried in `more.py`.
`````
