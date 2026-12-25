<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the reader of a result, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-reader.md`: the brief and the
reply of the mutation trial, word for word, with the home folder written `~`.

## Brief

````text
You run a mutation trial on a small piece of work of the project Armorer: you plant small faults, one at a time, and see whether the unit tests notice. You fix nothing.

The worktree is `~/Dev/monad/.claude/worktrees/result-contract`, the project is its folder `armorer/`, the work is the commit `638edb37` (`git show 638edb37`), which adds a reader in Go beside the schema of the commit before it. Change nothing in the worktree: no write, no commit, no checkout there. Read first, in `armorer/`: `CLAUDE.md`, "Subagents" of `.ai-docs/critique.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md`; then `internal/result/*.go`, `results/*_test.go`, `results/result.schema.json` and the lists in `results/testdata/`.

Make one scratch copy with `git archive 638edb37 armorer | tar -x -C ~/.claude/jobs/4c8f8c6a/tmp/impl/mutants2` (the folder exists, empty). There make six small faults, one at a time, each undone before the next: a value changed, a condition inverted, an element left out, two steps swapped, a check moved to the wrong member. Choose them as a person could make them by mistake while editing this piece in a year, and where you think the tests are weakest after reading them. At least four in `internal/result/`, and at least one in the tests or the lists of cases, where a check stops checking. Each fault must change what is refused, under which name or at which place, what the refusal tells the person, or what a test proves: a change with no effect at all is no fault. `.ai-docs/code/internal/result.md`, "What no test holds", names what is already known: do not spend a fault there.

On each run the unit tests, from `armorer/` of the copy: `GOMAXPROCS=4 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache nice -n 15 ~/.local/share/mise/installs/go/1.27.5/bin/go test -p 2 -timeout 60s -count=1 ./internal/result ./results`, and once at the start with nothing changed, to see it pass. Those two packages hold every test of this work; never a long or a fuzz test. The machine is shared and loaded: one command at a time, never anything in parallel. In the copy use `/usr/bin/python3 -I`, since the python of mise refuses to start there, and check after each edit, with `diff` against the worktree, that the fault is really in the file. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`.

Reply with a table: the fault as a before and after, with `file:line`; what now goes wrong for a person who writes a result, or what is no longer proved; the test that failed with the first line of its message, or "survived". For each survivor add the smallest case or check that would see it, tried in the copy: show that it fails with the fault and passes without. Then say what you did not try.
````

## Reply

````text
**Mutation trial on `638edb37`: six faults planted, one caught, five survived.** Each survivor has a small case that catches it.

- With nothing changed, the two packages pass, before and after the trial.
- `faults.txt` (448 faults) changes one token at a time, so I chose faults it cannot make.
- I checked each fault with `diff` against the worktree, then undid it. I wrote nothing in the worktree.
- `git status` there shows `.ai-docs/code/internal/result.md` modified and the report `2026-12-25-implementation-result-reader.md` untracked. Both were there before I made the copy, and neither is mine.

| # | Fault, before → after | What goes wrong | Result |
| --- | --- | --- | --- |
| 1 | `internal/result/read.go:78`: `_, read := number.SetString(string(content))` → `read := number.SetFloat64(size) != nil` | 0.1 is read as 3602879701896397/36028797018963968, not 1/10. `"digits": 2.00000000000000000001` is taken; it was refused with "write a whole number". | **survived** |
| 2 | `internal/result/read.go:69`: `bytes.ContainsAny(content, "eE")` → `bytes.ContainsRune(content, 'e')` | A run of `1E-400000` is taken, and becomes a number of 400,003 characters. `0.000000E+00` is taken too. Both were refused as `number`. | **survived** |
| 3 | `internal/result/read.go:286`: `taken && owner != thing` → `taken && owner == 0 && thing != 0` | Names are compared with the first thing only. A third thing named "B" beside a second named "b" is taken, so two things share a name. | **survived** |
| 4 | `internal/result/read.go:253-263`: the loop on absent members and the loop on unknown members, swapped | Someone who writes `mesure` for `measure` reads "/mesure: leave it out" instead of "/measure: add it". The advice makes them delete their own text. | **survived** |
| 5 | `internal/result/read.go:125`: `refuse(ErrChoice, memberBetter, result.Better, …)` → `… result.Statistic, …` | For `"better": "higher"`, the refusal says `/better has "median": write less or more`, a value nobody wrote there. | **survived** |
| 6 | `results/text_test.go:31-33`: `example(t, "memory")` read once before the loop, not at each place. `edited` changes it in place, so after `/better` becomes "zz" the schema refuses every later place and the loop skips it. | The test would stop trying words in any text. | **Caught**: `TestEachTextRefusesTheWordsThatTheDataSays`, `text_test.go:34: no place "0" in zz` |

Fault 6 was caught only by luck. `edited` could not walk into `/conditions/0` once the list had become "zz"; no check asks whether a word was tried.

**What would catch each survivor**

I tried each one alone in the copy: it passes without the fault and fails with it. Survivors 1 to 4 each take one line in `results/testdata/refused.jsonl`:

```
1 {"name": "digits that are whole only once rounded", "of": "read", "at": "/digits", "want": "number", "to": 2.00000000000000000001, "alone": true}
2 {"name": "a zero with a capital exponent", "of": "read", "at": "/things/0/runs/0", "want": "number", "to": 0E5, "alone": true}
3 {"name": "the name of the second on the third", "of": "card", "at": "/things/2/name", "want": "names", "to": "Fast", "alone": true}
4 {"name": "a member with its name misspelled", "of": "read", "at": "/measure", "want": "absent", "with": {"/mesure": "Large file, read"}}
```

- **Failures for 1 to 3:** `TestReaderRefusesByName`, `agree_test.go:82: <name of the case>: <nil>`. `TestRefusalSaysWhatWhereAndWhatToWrite` fails too.
- **Failure for 4:** `TestReaderRefusesByName`, `… /mesure: leave it out, want it refused as "absent" alone`. This case would be the first to use `with`. `.ai-docs/code/results.md` says `with` has no case before the words, so that line would change.

Survivor 5 takes a check in `refused` of `results/agree_test.go`, before `if one.Want == "typed"`:

```go
if one.Want == "choice" && !strings.Contains(string(one.To), said.Found) {
	t.Errorf("%s: %q is not what was written, %s", one.Name, said.Found, one.To)
}
```

It fails with `a direction of the better that is not there: "median" is not what was written, "higher"`.

**Two gaps behind these, which "What no test holds" does not name**

- **No test looks at the `Result` that `Read` returns.** Every call is `_, err := result.Read(…)`. Case 1 catches the rounding only through `digits`; that 0.1 is one tenth still has no test of its own.
- **What was found (`Found`) is held to the input only for `typed`.** For the other names, `TestRefusalSaysWhatWhereAndWhatToWrite` compares the refusal with itself.

**Not tried; the first five come from reading alone**

- **The measure before a refusal** (`read.go:57`, `named`). That test uses `HasSuffix`, so dropping the measure should pass.
- **The skip at `text_test.go:33`.** If every place were skipped for another reason, such as a probe that is no valid text, the test should pass having tried nothing. `breaks` and `edits` guard against that; this test does not.
- **The order of the other steps:** `refuseEmpty` before `refuseMembers` (`read.go:38`) and the four checks of `read.go:52`. No case has two faults at once.
- **The limits on numbers,** which are compared on the rounded `float64`. As committed, `999999999999999.99999` should be refused although it is under 1e15. The doc says no rounding moves a value over a limit.
- **A unit that starts with a digit of another alphabet.** The reader uses `unicode.IsDigit`, the schema `^\d`, which I expect to be ASCII only. They may disagree, and no case says so.
- **Not covered at all:** faults in `results/result.schema.json`, cases taken out of the lists, two faults together, the linters, and any long or fuzz test.

The scratch copy is `~/.claude/jobs/4c8f8c6a/tmp/impl/mutants2/armorer`, back to the committed state.
````
