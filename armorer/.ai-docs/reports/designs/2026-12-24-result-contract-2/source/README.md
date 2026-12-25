<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Drafts of the contract of a result

Ten diffs, one for each increment. They apply in order on `f6351cdd`, which holds the default branch at `e673e84e`, and on that branch at `933f2e1e`. Each one builds, passes its tests and has no finding of the lint on the ones before it.

| Diff | Brings | Read | Code | Tests | Schema | Data, apart |
| --- | --- | --- | --- | --- | --- | --- |
| `1-shape.diff` | the shape of a result of things in the schema, 98 results it refuses and 30 it takes | 838 | 0 | 426 | 412 | 330 |
| `2-reader.diff` | the reader of that shape, which refuses by name | 842 | 652 | 190 | 0 | 0 |
| `3-words.diff` | the words of a canvas and the title, held to the unit, in the schema and in the reader | 985 | 428 | 122 | 435 | 201 |
| `4-kinds.diff` | the other four kinds, in the schema and in the reader | 872 | 319 | 32 | 521 | 281 |
| `5-verdicts.diff` | the verdicts, and the listed cases of each limit | 920 | 650 | 270 | 0 | 290 |
| `6-general-test.diff` | the random results, and the general test of their claims | 953 | 0 | 953 | 0 | 0 |
| `7-sentence.diff` | the sentence of a page | 943 | 396 | 547 | 0 | 28 |
| `8-image.diff` | the title, the foot and the image | 895 | 320 | 575 | 0 | 89 |
| `9-canvases.diff` | the canvases, the check of a piece, and the signed answers | 993 | 425 | 568 | 0 | 76 |
| `10-published.diff` | the results of monados | 435 | 0 | 309 | 126 | 575 |

Changed lines, the ones taken away included. "Read" is code, tests and the schema, which is written by hand; the data are cases, examples, expected answers and published results. A licence file adds three lines, counted in none. The briefs of `../critique.md` speak of the six diffs of the first cut, which are at `25477d48` and end in the same files.

- `faults.py` breaks the code of `faults.json` one value at a time and says which tests fail; `faults.txt` is what it said. With the first diffs alone, a fault whose code is not there yet is "ABSENT"; `faults.by-step.txt` gives each fault at the first diff that has its code. Each fault fills the cache of Go: give the run one of its own, `GOCACHE=<folder>`, and empty it after with `go clean -cache`.
- `rules_test.go` takes each rule out of the schema and says which of them no case notices. It is copied into `results/` to run, and is no part of an increment.
- `titles.py` finds each title of the signed data with a pair of words, and says which of them the tests lack.
- `covers.py` measures the rows of the covers of `covers.jsonl` with and without a colon after a name.
