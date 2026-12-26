<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of the slices before the merge

How CI runs on a pull request the tests in virtual machines of the slices it changes, which
its `Gate` needs (the user decided, ADR 0054). A part of `claude_docs/topics/ci.md`; the
same tests after the merge: `claude_docs/topics/release.md`, "monadOS".

- List the slices runs `task test:slice -- --list --since <commit>`: every test of the
  flake with `changed`, true when that commit gives its name another derivation, or none.
  So its slice, its steps or nixpkgs change it, and a doc does not (trial). The rule is
  `tests/changed.nix`, with its unit test; `scripts/test/test_slice.py` holds which commit
  the script compares, on commits of its own.
- On a pull request the commit is `HEAD^`, the first parent of the merge commit that GitHub
  checks out, hence `fetch-depth: 2`. Rejected: `pull_request.base.sha`, which can be older
  than that parent (seen on GitHub), so the merges of others would count.
- On a push it is `HEAD`, so none changed: monadOS runs them all.
- VM (slices) is a matrix on every test, never empty, whose steps have `if:
  matrix.changed`: a job skipped, or a matrix with no entry, would turn `Gate` red. So a
  test not changed is a green job of a few seconds that ran nothing.
- The name of the job tells them apart: `VM (slices) (true, boot)` ran, `(false, boot)` did
  not (runner's source, `MatrixBuilder.cs`).
- `changed` is a JSON boolean: in an `if`, the string `"false"` is true.
- Both jobs read no cache and install no tool of a module, as those of monadOS (ADR 0057):
  they use only `task` and Nix.
- A pull request that changes a slice waits 13.4 minutes at the median, 15.3 at p90 (47 runs of
  24 and 25 December 2026).
- A commit whose tests do not evaluate fails the list with 65, and is never read as
  "nothing changed". The Nix of the pull request evaluates it: when a newer Nix refuses the
  old code, a pull request that repairs the code goes first.
- An edit of the title or of the body starts CI again, those tests too, since the new `Gate`
  replaces the old one. It is rare, and mostly Renovate's, seconds after its push (runs of
  December 2026).
- `tools/maps` compares the two jobs whole, and the steps of VM (slices) with those of
  monadOS.

## Open points

- VM (hosts) comes before the merge too, for a host a pull request changes (ADR 0127), not built
  yet.
- A change of `scripts/test/slice` alone runs no test of a slice before the merge.
- No test breaks the last loop of `scripts/test/slice` and `scripts/test/host`, which makes
  a red machine a red job: it needs KVM, which the job Test does not open.
- A pull request that renames the output `test-slice` fails the list, since `main` lacks the
  new name: one that adds it beside the old goes first.
- If the tests of `main` itself stopped evaluating, no pull request could pass, the repair
  included: the owner would set the ruleset to Disabled for that merge. Checks evaluates
  them before each merge, so none should get there.
- Should an edit cancel long tests often, by the runs of CI cancelled on the same commit, the
  title gets a workflow of its own.
