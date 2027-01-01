<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The slices and the hosts that CI tests

How CI runs the tests in virtual machines of the slices (the user decided, ADR 0054) and of
the hosts (ADR 0127) that a pull request changes, and after a merge those changed since the
last commit whose CI ended (ADR 0128), or not green there (ADR 0166); its `Gate` needs them. A
part of `claude_docs/topics/ci.md`; all of them, after a merge: `claude_docs/topics/release.md`.

- List the hosts and the slices runs `task test:changed -- <commit> <green>`: every host and
  every test of a slice of the flake with `changed`, true when that commit gives its name
  another derivation, or none, or when green does not name it. The rule is
  `tests/changed.nix`, held by `changed-test.nix` and `scripts/test/test_changed.py`.
- Both sides are folders read through `path:`, that of the commit by `git archive`: read as a
  commit, a host holds its hash, and would change at each pull request.
- Both sides are evaluated at once, 3 groups of at most 5 names at a time: whole, they
  take 18 GB of a runner's 16. `GC_INITIAL_HEAP_SIZE` frees no memory before 4 GB.
- `--read-only` writes nothing to the store, so no test reads back what `builtins.toFile`
  wrote: `flake:check` refuses it, in a build of `flake-modules/tests.nix` too, so the usual report of a test
  machine is `tests/facter.json`. Rejected: a store in memory, 0.8 GB more, and slower.
- A time of the PC does not hold for a runner: this list takes 62 s there, and 70 on
  runners (median).
- ADR 0158 costs a runner 23 to 27 s (median).
- Rejected: keeping the evaluation of `main` for the next pull requests, late for 7 of the last
  10 that tested something.
- `../scripts/ci/last-tested` gives both. On a pull request they are `HEAD^`, the first
  parent of the merge commit that GitHub checks out, and `null`: a red it does not change is
  not its own. Rejected: `pull_request.base.sha`, which can be older.
- On a push the commit is the nearest before it whose CI ended, green or red, after a push to
  `main`: not a run cancelled, not over, or whose list failed, nor a commit without the
  script, whose CI tested no host.
- The job of a test there says one of three things. `VM (slices) (true, boot)` green: it
  passed (runner's source, `MatrixBuilder.cs`). `(false, boot)` green: left out, with the
  derivation of its last pass. Any other end, or no job: not known to pass, so tested until
  it passes (`ChainTest` of `../scripts/ci/test_last_tested.py`).
- A red of a run that ended after that one began counts too, for a test left out there.
- The summary names the merges since then, which a red covers, and each job of a test not green
  there; the log of the list, each test run again on the same derivation.
- With no such commit, no answer of GitHub in a minute, or a commit whose tests do not
  evaluate, all count as changed: a red list on `main` would never end.
- 31 runs of `main` take 5,949 machine minutes, from 9,035 (replayed).
- VM (slices) and VM (hosts) are a matrix on every test and every host, never empty, whose
  steps have `if: matrix.changed`: a job skipped, or a matrix with no entry, would turn
  `Gate` red. So one not changed is green, and ran nothing.
- VM (hosts) has a job for each host, by `task test:host -- <host>`, so a pull request waits
  for the slowest; after the merge one job installs them all: 12.8 minutes on
  a runner, 3.4 of build and 4.5 a host, so one alone at most 8.3.
- `changed` is a JSON boolean: in an `if`, the string `"false"` is true.
- These jobs read no cache and install no module's tool, as monadOS's (ADR 0057).
- Rejected: a sparse checkout: 4 s less (estimated), by a fetch never retried (trial).
- A pull request that changes a slice waits 29 minutes at the median (11 runs, 2026-12-31), for `installer-repair`
  in each.
- `tools/maps` compares the three jobs whole, names included, but for their timeout, the steps
  of VM (slices) with those of monadOS, and VM (hosts) of monadOS, which must name no host.

## Open points

- Three groups can hold 13 GB (10 seen); status 137 in the list's log, memory over,
  asks for a smaller `GROUP_SIZE`.
- A change of `scripts/test/slice` or `scripts/test/host` alone starts no machine before the merge:
  `scripts/test_calls.py` runs both, and that a red machine is a red job, with a false one.
- Should an edit cancel long tests often, by the runs of CI cancelled on the same commit, the
  title gets a workflow of its own.
