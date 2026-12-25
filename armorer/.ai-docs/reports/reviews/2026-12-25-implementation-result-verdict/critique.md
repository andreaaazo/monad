<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the verdict of a result, 2026-12-25: the brief and the reply of the mutation trial

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md`, word for word, with the home folder written `~`.

## Brief

`````text
You run a mutation trial: you plant small faults in new code, one at a time, and report which unit test sees each. You change nothing in the working tree, and you judge nothing else.

The work: in the git worktree ~/Dev/monad/.claude/worktrees/result-contract, project `armorer/`, the Go package `armorer/internal/result/` gained a verdict: the files `judge.go`, `digits.go`, `claim.go`, `number.go`, with the test `says_test.go` and the data `testdata/verdicts.jsonl`, `testdata/bases.json`. It takes a measured result and says whether each thing differs from the first by the rule of its study, how the difference is written, and with how many decimals.

Read first, in this order: `armorer/CLAUDE.md` (its rules bind you: principles, commands), `armorer/.ai-docs/code/internal/result.md` (sections "How a difference is judged" and "How the verdict is held"), then the four files and the test.

What to do:
1. Copy the project to a new scratch folder: `mkdir -p ~/.claude/jobs/4c8f8c6a/tmp/p8/trial5 && git -C ~/Dev/monad/.claude/worktrees/result-contract archive HEAD armorer | tar -x -C ~/.claude/jobs/4c8f8c6a/tmp/p8/trial5`. Work there only. Never write in the worktree, never use `git stash`, never push.
2. Before any change, see the tests pass there.
3. Make six small faults, one at a time, in the four files and never in the tests. A script has already changed every single token alone (each comparison, sign, number, message, name, loop bound, condition forced true or false, line deleted), so do not repeat those. Think of what a tired engineer would really get wrong in this domain and no token swap gives: a step done in the wrong order, a value read from the rounded number and not the exact one or the other way round, a rule applied to the wrong unit or kind, a case merged with its neighbour, a limit taken from the wrong thing, a state kept from an earlier turn of a loop. Each must be a fault whose result differs for some valid input: name that input, and what a right and a wrong reading say of it.
4. For each, run the unit tests of the package, put the file back, and note the test and the row that failed, or "survived".

How to run, always with this ceiling, one process at a time (the machine is shared):
`export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache GOMAXPROCS=3; cd <scratch>/armorer && nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -timeout 60s ./internal/result`
An exit of 137 or 124 is a fault that was seen, not a trial to run again. No long or fuzz test. No network, no WebFetch. Leave the scratch folder where it is.

Report, short: for each of the six, the file and line, the change in one line (old → new code), the input it breaks with what the right code and the faulty code say, and the test and row that failed, or "survived". For each survivor, the exact row of `verdicts.jsonl` that would kill it, tried: green on the right code, red on the fault.
`````

## Reply

`````text
**All six faults survived the unit tests.** For each I wrote one row for `verdicts.jsonl` and tried it: green on the right code, red on the fault. All the rows together also pass on the right code.

I tried them on a copy of HEAD `5e5c0c75`, which was green before and after. I read the rows first and aimed at rules I saw no row for, so 6 of 6 shows six gaps and does not measure how strong the test is.

In every case the row fails in `TestReadingSaysWhatIsListed/verdicts`.

**1. A pair's level taken as the difference of the medians, not the median of the differences** (`judge.go:171`)
- Change: `[]Group{result.group(&result.Things[1], result.differences())}` → the same group, with `Level = between(level(stat, exact(Things[0].Runs)), level(stat, exact(Things[1].Runs)))`
- Input: pair `1,5,6|4,6,16`. Right: level `3`. Fault: level `1`.
- Why it survived: in every pair row the two numbers are equal.
```
{"name": "a pair whose things have middles nearer than its differences", "of": "outcomes", "runs": "1,5,6|4,6,16", "more": {"kind": "pairs", "statistic": "median"}, "says": {"levels": ["3"]}}
```

**2. "Mixed" asked before "one run"** (`judge.go:132-135`)
- Change: the two `case`s swapped.
- Input: `1,3|2`. Right: `one run |  | one run`. Fault: `mixed | Not clear | not clear`.
- Why it survived: in every one-run row the single run lies apart from the others.
```
{"name": "one run, among those of the first", "of": "wait", "runs": "1,3|2", "says": {"verdicts": ["one run |  | one run"]}}
```

**3. An outcome cut in the order the runs were taken, not sorted** (`judge.go:189`)
- Change: `runs := sorted(exact(result.Thing.Runs))` → `runs := exact(result.Thing.Runs)`
- Input: runs `1,9,2,8,3,10`. Right: levels `2`, `9`. Fault: refused, "runs that do not fall in two groups".
- Why it survived: the outcome rows are in rising order, except one whose two groups are still contiguous.
```
{"name": "groups whose runs come in turns", "of": "outcomes", "more": {"thing": {"name": "a", "runs": [1, 9, 2, 8, 3, 10]}}, "says": {"levels": ["2", "9"]}}
```

**4. For a measure in %, a miss kept under the rule's percent (10), not under 10% of the level** (`digits.go:37-41`)
- Change: `shortest(verdict.change, verdict.needs)` → `shortest(verdict.change, under)`, where `under` is `&Rule.Percent.Rat` when `byShare`, set before the unit is looked at.
- Input: unit `%`, `38,38|41.7,41.7`, where the rule asks 3.8 points. Right: levels `38.0`, `41.7`, miss `+3.7 points`. Fault: levels `38`, `42`, miss `+4 points`. That is a "Not clear" that reads as more than the rule asks.
```
{"name": "a miss of a share, a hair under what the rule asks", "of": "wait", "runs": "38,38|41.7,41.7", "more": {"unit": "%"}, "says": {"levels": ["38.0", "41.7"], "verdicts": ["too little | Not clear | +3.7\u00a0points"]}}
```

**5. `apart` looks one way only** (`number.go:21-22`)
- Change: the two max/min comparisons → `!slices.ContainsFunc(second, run within [min(first), max(first)])`
- Input: `6,7,8|1,5,9`. Right: `mixed | Not clear | not clear`. Fault: `holds | −29% | −29%`, a false claim.
- Why it survived: the list has `1,5,9|6,7,8` but not its reverse.
```
{"name": "6,7,8|1,5,9", "of": "wait", "runs": "6,7,8|1,5,9", "says": {"verdicts": ["mixed | Not clear | not clear"]}}
```

**6. The six letters of a unit counted in bytes** (`claim.go:44`)
- Change: `utf8.RuneCountInString(unit) > longUnit` → `len(unit) > longUnit`, with its import removed.
- Input: unit `µs/req` (6 letters, 7 bytes), `1,1|5,5`. Right: claim `+4 µs/req`. Fault: claim `+4`, with no unit.
```
{"name": "a unit of six letters, one of them Greek", "of": "wait", "runs": "1,1|5,5", "more": {"unit": "µs/req"}, "says": {"verdicts": ["holds | +4 µs/req | +4\u00a0µs/req"]}}
```

**Two extra faults, beyond the six you asked for.** I tried them the same way, and both survived. Both need three things, each with its own verdict.
- **`digits.go:87`, `hides()` checks only the first verdict** (`reading.Verdicts` → its first element).
  - Input: `10,10|20,20|10.4,10.4`. Right: levels `10.0`, `20.0`, `10.4`. Fault: `10`, `20`, `10`.
```
{"name": "three, a miss of the last that its levels hide", "of": "wait", "runs": "10,10|20,20|10.4,10.4", "says": {"levels": ["10.0", "20.0", "10.4"]}}
```
- **`judge.go:110-112`, `Lead` is the last verdict of the strongest kind, not the first** (the `return` moved after the inner loop).
  - Input: `10,10|20,20|40,40`. Right: lead `0`. Fault: lead `1`.
```
{"name": "three, both hold", "of": "wait", "runs": "10,10|20,20|40,40", "says": {"lead": 0}}
```

**Notes**
- `\u00a0` in the rows for 4 and 6 is the no-break space that the table form uses.
- **The worktree is no longer clean, and not through me.** It has uncommitted trend work: a new `ends.go`, and changes to `judge.go`, `digits.go`, `number.go`, `says_test.go`, `bases.json` and `verdicts.jsonl`. I only read it. That work leaves the lines I faulted as they are, but I did not run these faults or rows against it, and its new rows may already catch some of them.
- The scratch folder is left in place with its four files and test data identical to HEAD. My script, which repeats the whole trial, is `~/.claude/jobs/4c8f8c6a/tmp/p8/trial5/driver/run.py`.
`````
