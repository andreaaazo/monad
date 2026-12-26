<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of the slices and the hosts before the merge

How CI runs on a pull request the tests in virtual machines of the slices (the user decided,
ADR 0054) and of the hosts (ADR 0127) it changes, which its `Gate` needs. A part of
`claude_docs/topics/ci.md`; the same tests after the merge: `claude_docs/topics/release.md`,
"monadOS".

- List the hosts and the slices runs `task test:changed -- <commit>`: every host and every
  test of a slice of the flake with `changed`, true when that commit gives its name another
  derivation, or none. So its slice, its steps or nixpkgs change it, a new host is one, and
  a doc changes none (trial). The rule is `tests/changed.nix`, with its unit test;
  `scripts/test/test_changed.py` holds what the script compares, on commits of its own.
- Both sides are folders read through `path:`, that of the commit by `git archive`: read as a
  commit, a host holds its hash, and would change at each pull request (evaluated).
- The hosts are compared beside the slices, so the list lasts as before: on 4 cores, 74 and
  75 s with two hosts, 67 and 84 without. The slices alone take 7 GB of the 16 of a runner,
  hence one side at a time.
- On a pull request the commit is `HEAD^`, the first parent of the merge commit that GitHub
  checks out, hence `fetch-depth: 2`. Rejected: `pull_request.base.sha`, which can be older
  than that parent (seen on GitHub), so the merges of others would count.
- On a push it is `HEAD`, so none changed: monadOS runs them all.
- VM (slices) and VM (hosts) are a matrix on every test and every host, never empty, whose
  steps have `if: matrix.changed`: a job skipped, or a matrix with no entry, would turn
  `Gate` red. So one not changed is a green job of a few seconds that ran nothing.
- The name of the job tells them apart: `VM (slices) (true, boot)` ran, `(false, boot)` did
  not (runner's source, `MatrixBuilder.cs`).
- VM (hosts) has a job for each host, by `task test:host -- <host>`, so a pull request waits
  for the slowest, not for the sum; after the merge one job installs them all: 12 min 45 s on
  a runner, 3 min 23 s of build, then 4 min 35 s of `r2d2` and 4 min 26 s of `vader`.
- So such a job lasts at most 8.3 minutes, that build whole and one host. With the list,
  `Gate` ends within 10.7 minutes of the start, where Test makes it 5 to 8.6: 2 to 6 more,
  and none beside a changed slice, whose `Gate` ends at 13 to 28.
- `changed` is a JSON boolean: in an `if`, the string `"false"` is true.
- These jobs read no cache and install no tool of a module, as those of monadOS (ADR 0057).
- A pull request that changes a slice waits 13.4 minutes at the median, 15.3 at p90 (47 runs of
  24 and 25 December 2026).
- A commit whose tests do not evaluate fails the list with 65, and is never read as
  "nothing changed". The Nix of the pull request evaluates it: when a newer Nix refuses the
  old code, a pull request that repairs the code goes first.
- An edit of the title or of the body starts CI again, those tests too, since the new `Gate`
  replaces the old one. It is rare, and mostly Renovate's, seconds after its push (runs of
  December 2026).
- `tools/maps` compares the three jobs whole, but for the minutes of their timeout, the steps
  of VM (slices) with those of monadOS, and VM (hosts) of monadOS, which must name no host.

## Open points

- A change of `scripts/test/slice` or `scripts/test/host` alone runs no such test before the
  merge; a fault of `test:host -- <host>` shows only at the next changed host.
- ADR 0127 counted the pull requests that change a host before `r2d2`, which adds more.
- No test breaks the last loop of `scripts/test/slice` and `scripts/test/host`, which makes
  a red machine a red job: it needs KVM, which the job Test does not open.
- A pull request that renames the output `test-slice` or `test-host` fails the list, since
  `main` lacks the new name: one that adds it beside the old goes first.
- If the tests of `main` itself stopped evaluating, no pull request could pass, the repair
  included: the owner would set the ruleset to Disabled for that merge. Checks evaluates
  them before each merge, so none should get there.
- Should an edit cancel long tests often, by the runs of CI cancelled on the same commit, the
  title gets a workflow of its own.
