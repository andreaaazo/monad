<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# benchmarks

- Budget: 1200 words (the user decided, 2026-12-19)

What the benchmarks share: the rules, the shape of a test, the history and its Python
package. What each one measures is in the doc of its slice
(`claude_docs/code/modules/<slice>.md`); how CI runs them and proposes their results is
in `claude_docs/topics/release.md`.

## Files

| File | What it holds |
| --- | --- |
| `history.py` | when a run opens an entry, and the page with its history |
| `default.nix` | `history.py` as a Python package of the driver |
| `test_history.py` | the tests of `history.py`, run by `test:unit` |
| `tests.nix` | the unit tests that hold every list of the benchmarks to `scripts/bench/` |
| `results/<name>.jsonl` | the history of one benchmark, generated |

## What a benchmark is

- It measures what the settings of a slice gain over the default of NixOS or disko, and
  fails only when one has lost its effect (principle 18). Its numbers move, so it is in
  neither `task check` nor `task test`.
- A measure has a reason: a value of ours changes it, or it is one of the basic measures
  of that hardware (the user decided).
- A slice has one benchmark at most, named after it: the Wi-Fi is a part of `network` (the
  user decided).
- Each is apart from the others: its NixOS test in `modules/<slice>/benchmark/`, its
  script `scripts/bench/<name>`, its task `bench:<name>`, its page
  `docs/benchmarks/<name>.md`, its history, its job and its pull request
  (the user decided).
- No benchmark needs a real computer, since CI cannot run it, so power and graphics have
  none (the user decided): a virtual machine would give their profiles the same numbers.
- Bluetooth has none either: the emulator of BlueZ cannot tell its two modes apart
  (`claude_docs/code/modules/bluetooth.md`).
- `docs/benchmarks/` holds only the pages; the code and the histories are here, as
  `tests/` holds what the tests share (the user decided). The generated `results/` carry
  no header: `../REUSE.toml` gives their license.

## Adding one

- A new benchmark adds its folder `benchmark/` to the slice, its script, its line in
  `flake-modules/benchmarks.nix`, its task and its line in `bench`, and an empty history;
  its page comes from its first run in CI.
- `scripts/bench/` is the list the others are checked against, by `tests.nix` and
  `../tools/maps/templates/benchmarks.tmpl`: a miss fails `task check`, also in the
  matrix of `../.github/workflows/monados.yml` and the table of `../CONTRIBUTING.md`.
- Rejected: the matrix derived from the flake by a first job, to weigh again when
  benchmarks come and go often.

## The test

- Two files (the user decided): `machines.nix` has the machines, `measures.py` what is
  measured and the table. Nix reads the second as it is and adds one line that calls its
  `main(driver, machines)`.
- What the Python needs, the versions and the settings, is in `/etc/benchmark.json` of
  each machine, from the evaluated configuration.
- A rule of a `measures.py` that needs no machine has its unit tests beside it, in
  `test_measures.py`, with its own line in `test:unit` (principle 4); the test adds
  `benchmarks/` to its path, since `python -I` reads no `PYTHONPATH`.
- The driver checks the script with ty and Ruff only when it is built, after the merge
  (pinned source, `driver.nix`): `task check` misses a method that does not exist.
- The machines take the slices (`nixosModules.slices`), not a host, and the default
  kernel of NixOS, as the hosts today: when a kernel is chosen, the benchmarks must get
  it too.
- A NixOS test leaves the Internet reachable: the machines of the audio, of the boot and
  of the cable have `restrictNetwork`, or the network slice would ask the real Quad9 and
  the real clocks.

## The script

- It builds the driver and runs it without a window, outside the Nix build, where a
  second run would only return the stored result; it stops when `/dev/kvm` is missing.
- `XDG_RUNTIME_DIR` is a folder of that run: the driver keeps its state there, and two
  runs would share it (pinned source, `test_driver/driver.py`).
- It copies the history into the folder of the run, where the test adds the new entry and
  writes the page, then installs both back whole; out of a limit it exits 1 and writes
  nothing. `--run FILE` leaves the run too, for `history:add`.
- It gives the commit in `BENCHMARK_COMMIT`, from `git describe`, since through `path:`
  the flake has none. Do not commit the entry of a `-dirty` run: CI writes its own.

## The history

- JSON Lines, one line for each entry, only ever added at the end (the user decided):
  biome, which formats `*.json`, does not become a second owner. Rejected:
  `github-action-benchmark`, whose numbers live on a branch without their settings.
- An entry is added only when something happened (the user decided): a setting changed,
  read by Nix from the evaluated machines; the list of the measures changed; or a `fixed`
  result moved.
- A `fixed` result does not depend on speed, as space, fragments, the timers of iwd, yes
  and no; it moved when the samples of two runs do not overlap and the medians differ by
  10%, or by `least`.
- The other results never open an entry: they are compared with the default of the same
  run, and only with a run on the same processor (trial).
- The limits of `lost_effects` in each `measures.py` are another thing: they fail the run.
- When the settings and the kernel changed together, the entry shows both: the benchmark
  cannot tell which one moved a result.
- `history:add` adds a run that opens an entry against the last one, and draws the page.
- `history:check`, in Commits, is red when an entry goes, changes or moves, not when one is
  put back between two (ADR 0073).
- Of the eleven lost ones, put back on 2026-12-24, six say "No result moved clearly".
- The first entry of the disks and of the network was made once from the results of CI
  on `383c6d5`: medians only, no processor, and for the network the Wi-Fi only.

## In CI

- The five run after every merge, all at once, never by hand, and are part of the green
  that `stable` needs (the user decided): a result depends on the kernel and the packages
  as much as on the slice.
- Rejected: only those of the slices that changed, which misses an update of a dependency
  (the user decided).
- Measure adds its run to the history of the latest `main`, not of the commit it measured.
  An entry gets a pull request of its own, which merges by itself: a worse result is seen
  after its merge (`claude_docs/topics/release.md`).
- So the page on `main` shows the run that added the last entry, which can be weeks old;
  the table of every run is in the summary of its run.
- When, within four weeks, entries come at almost every run, a branch of data written
  without pull requests is worth weighing again.

## Open points

- `network` proposed 45 results in 82 runs, and no bad move fails it: proposals 3, 4
  of `claude_docs/reports/performance/2026-12-25-network.md`.
