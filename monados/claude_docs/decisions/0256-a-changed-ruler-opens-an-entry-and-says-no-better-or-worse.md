<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0256. A changed ruler opens an entry, and says no better or worse

- Status: Accepted
- Date: 2027-01-01
- Area: `benchmarks`
- Decided by: Claude, approved by the manager session, for the user

## Context

An entry of a history called a result `better` or `worse` also when what moved was the code that
measures or a program written: a memory 12% `better` for a new formula, a space 33% `worse` for a new
Firefox. Of 76 entries, 9 had another ruler than the one before, and none said it. The user had set three
causes of an entry: a setting, the list of the measures, a `fixed` result. This adds a fourth.

## Drivers

1. True: a page never gives monados the merit or the fault of the ruler (principle 18).
2. Undone by a revert, with the histories still read (principle 17).
3. Few entries: a page that grows each week is not read.

## Options

| Option | True | Undone | Few entries |
| --- | --- | --- | --- |
| Status quo | no: 9 of 76 | yes | yes |
| A. The ruler among `versions` | yes | yes: the old code reads any version | when a file or a program of its own changes |
| B. A field of its own | as A | no: the old code refuses it, and every Measure is red | as A |
| C. The hash of each evaluated machine | yes, and of nixpkgs too | yes | no: each update of nixpkgs |

## Decision

- Chosen: A. `benchmarks/ruler.nix` follows the paths that the test names, file by file, and hashes the
  machines, the plain NixOS among them, apart from the code that measures. Each program written gives its
  version. A change of one opens an entry that names it, and calls no result better or worse.
- Why it wins: as true as B, and undone by a revert; C ends the comparison at each update.
- The old rulers are in `history.py`: samples stay, false verdicts go.
- Out of it: `limits.py` and `losses.py`, which judge, and the steps that only install or start a machine,
  which one commit in nine changes.
- Details: `claude_docs/code/benchmarks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | true | `d3f26e47`, `9bd17320`, `4557a01f` | never |
| B | undone | `Run(**fields)` raises on a field it does not know | the schema changed anyway |
| C | few entries | 4 updates in 18 days | the hash could leave nixpkgs out |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real loss comes with a new ruler | the limits still fail it | `lost_effects` of each benchmark |
| A benchmark does not give its ruler | `record` refuses the run | `test_history.py` |
| A file is missed | they come from the paths of the test, never a list | `tests.nix` |

## Confirmation

- `test_history.py`: a changed ruler opens an entry with no verdict. `tests.nix`: what the ruler holds.

## Critique

- Strongest objection: a list by hand had already missed files of `server`. Accepted: it is derived.

## Consequences

- The first run after this opens an entry in each history.
- A file only formatted is a new ruler.
