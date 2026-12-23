<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0054. A pull request runs the slice tests it changes, and its gate needs them

- Status: Accepted
- Date: 2026-12-23
- Area: `ci`
- Decided by: user

## Context

- A test in a virtual machine runs only after the merge, so that no pull request waits for
  one (`claude_docs/topics/release.md`, "The three speeds", the user decided).
- What changed: on 2026-12-21 and 22 monadOS was red 14 runs in a row, six by
  `disks-server`, merged before it ever ran whole. And Nix tells which tests a change
  concerns: 7 of 25 merges gave a slice test another derivation.
- Analysis: `claude_docs/reports/devops/2026-12-23-the-slices-job-and-the-ci.md`,
  proposal 3. Not built yet: `/devops-implementa`, after the split of the job.

## Drivers

1. A new test runs whole before it reaches `main`, from principle 11.
2. A pull request that changes no slice waits for nothing more, from principle 14.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | no: six reds (verified) | yes | nothing new |
| A. The changed tests, needed by `Gate` | yes | yes: 18 of 25 merges changed none (verified) | a list and a matrix in `ci.yml` |
| B. The same, not needed by `Gate` | shown, not held | yes | A, and an exception in `tools/maps` |
| C. Every slice test, always | yes | no: about 14 minutes (inferred) | a matrix |

## Decision

- Chosen: A, for the slices alone. VM (hosts), ISO and the benchmarks stay after the merge,
  where monadOS still runs every test.
- Why it wins: driver 1 over the status quo and B, driver 2 over C. It loses driver 3 to the
  status quo, accepted for the reds it stops.
- How, a design of Claude: the list gives every test with `changed`, a JSON boolean, its
  `drvPath` against the base; the job of each always runs and its steps test it, so `Gate`
  sees none skipped, as `propose` in `monados-benchmarks.yml`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | runs 50937163004 to 51053342941 | the tests never changed |
| B | driver 1 | nothing waits for its red | the tests stayed red by chance |
| C | driver 2 | 18 of 25 merges | the tests took under 3 minutes |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A red by chance blocks a pull request, as `disks-server` would | it is repaired first | its green runs: a hope until then |
| A changed test passes unrun | one the base lacks counts as changed; a base that does not evaluate fails the list | monadOS after the merge |

## Confirmation

- A rule of `tools/maps`: each step of the job tests `matrix.changed`, and `Gate` needs it.

## Critique

- An empty matrix, or a job skipped, turned `Gate` red on every pull request that changes no
  slice. Accepted: the design above; the critic withdrew the finding, and asked that
  `disks-server` be repaired first, accepted too.

## Consequences

- A pull request that changes a slice, or nixpkgs, waits about 14 minutes.

## Revisit when

- The slice tests turn pull requests red by chance more than once a month.
