<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The slices and the hosts that CI tests

How CI runs the tests in virtual machines of the slices (the user decided, ADR 0054) and of
the hosts (ADR 0127) that a pull request changes, and after a merge those changed since the
last green commit (ADR 0128); its `Gate` needs them. A part of `claude_docs/topics/ci.md`; all
of them, after a merge: `claude_docs/topics/release.md`, "monadOS".

- List the hosts and the slices runs `task test:changed -- <commit>`: every host and every
  test of a slice of the flake with `changed`, true when that commit gives its name another
  derivation, or none: its slice, its steps or nixpkgs change it, a doc does not (trial).
  The rule is `tests/changed.nix`, with its unit test; `scripts/test/test_changed.py` holds
  what the script compares, on commits of its own.
- Both sides are folders read through `path:`, that of the commit by `git archive`: read as a
  commit, a host holds its hash, and would change at each pull request (evaluated).
- The hosts, compared beside the slices, cost no time. The slices take 7 GB of the 16 of a
  runner, hence one side at a time.
- `../scripts/ci/last-tested` gives the commit. On a pull request it is `HEAD^`, the first
  parent of the merge commit that GitHub checks out. Rejected: `pull_request.base.sha`, which
  can be older (seen on GitHub), so the merges of others would count.
- On a push it is the nearest commit before it whose CI passed after a push to `main`. A run
  red, cancelled or not over does not count: a broken slice stays red until its cure, and
  what a cancelled run left is tested (`../scripts/ci/test_last_tested.py`). Nor does a
  commit without it: its CI tested no host.
- The summary of that run names the merges since then, which a red covers.
- With no such commit, no answer of GitHub in a minute, or a commit whose tests do not
  evaluate, all count as changed: a red list on `main` would never end.
- Of 121 merges of 24 to 26 December, 34 would test something: 5 jobs, 42 machine minutes and
  a `Gate` at 13.7 at the median, from 7.2; the hosts are not counted (replayed).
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
- Not yet seen: a push that tests something.
- Should an edit cancel long tests often, by the runs of CI cancelled on the same commit, the
  title gets a workflow of its own.
