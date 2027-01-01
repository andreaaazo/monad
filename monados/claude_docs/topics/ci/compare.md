<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Two commits measured side by side

monadOS Compare, `../.github/workflows/monados-compare.yml`: a benchmark of two commits, before and
after a change, on one runner. Started by hand, it gives proof before a merge; monadOS measures `main`
alone, and of the merges during a run only the last. A part of `claude_docs/topics/ci.md`.

## What a commit must hold

- A package `benchmark-<name>` in the flake, `benchmarks/results/<name>.jsonl`, an empty one too, and a
  test that ends with `history.record`. No task, page or row: a benchmark is tried before it enters.
- It runs `scripts/measure` of that commit, from a clone, so each commit brings its own machines, limits
  and pinned Nix. A change of the shape of `run.json` is read by the code of its own branch: start the
  workflow there, with `--ref`.
- Both are on a branch of the repository: the checkout takes every branch, and no commit of a fork.
- Another kind of measure, as the size of the ISO, is one more such package: the workflow does not change.

## The pairs

- A pair is one job: `compare:run` builds both commits, waits until the disk has them, then runs them one
  after the other, `base` first in an odd pair, `head` first in an even one. What the first leaves warm
  falls on each in turn; the page warns when lost pairs undo the turns.
- One runner for a pair, not for all: two runs of `disks-server` can take 170 of the 180 minutes
  (`tests/limits.nix`), and a job ends at 360. So processors differ between pairs, never inside one, and
  only the differences inside a pair are read.
- At most 12, of the 40 jobs that GitHub gives the whole repository at once.
- One comparison of a benchmark at a time, up to 100 more wait in line; never with `main`. Two
  benchmarks are compared at once.
- It is red when a commit measured nothing: no `run.json`, or an empty one. A run out of a limit is
  measured: its `.red` counts, and a line above the table says how many, since some limits judge no row.
  Each pair asked that did not measure both is named, and each speed that a green `disks-server` did not
  judge: a red one does not say.
- "Re-run failed jobs" adds a pair: each attempt has its own artifact, and the table reads all.

## The table

- `compare:table`, by `benchmarks/compare.py`: for each measure the median of the runs of each commit with
  the least and the most, and the median of the differences inside the pairs.
- The range is the one of the sign test, on the order of the differences: it assumes no shape of the
  noise. It holds the true median at least 95% of the times, so under six pairs there is none.
- `better` and `worse`: the range leaves out zero. `inconclusive`: it does not, and it excludes only what is
  out of it, so equality is read from the range and never from the word. `same`: no sample differs, in
  six pairs or more.
- A yes or no counts as its share of yes. A measure whose unit or direction differs between the commits
  is named, not compared.
- With many measures some look clear by chance, often together, since a slower run moves many: with one
  commit twice, 72% of the tables of `disks` and `disks-server` have one or more (simulated on kept runs).
  So trust the row chosen before the run; another is a lead for a second run.
- The column of the plain NixOS, or of disko, is the noise of that very comparison, unless the change reaches
  it, as a new nixpkgs does: a clear row there is chance, and its range says how far chance goes.
- Choose the number of pairs before: six more because nothing was clear bring the false ones from 3 to 6%.
- It says when both commits build the same driver, so the change did not reach that benchmark, and when
  their ruler differs (ADR 0256), so a result can come from the measure: it compares them all the same,
  since a cure of a measure is proved this way.

## Without a key

- It runs code that nobody reviewed: only `contents: read`, no secret, no cache, and each input in an `env`,
  quoted, checked by `compare:run --list` before any runner starts. `task` quotes again what it hands on
  (trial).
- `tools/maps` compares its trigger, its line, its permissions and its three jobs, whole.
- No alert: who started it reads it. It proposes nothing to the histories.

## Open points

- Not yet seen on GitHub: a pair at its limit of time, and the table after "Re-run failed jobs".
