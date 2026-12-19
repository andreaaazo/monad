<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# benchmarks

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

- It measures what the settings of a slice gain over the default of NixOS or of disko,
  and fails only when a setting has lost its effect: it is the measure of principle 18.
  It is no level of the pyramid, and in neither `task check` nor `task test`: it takes
  minutes, and its numbers move.
- A measure has a reason: a value of ours changes it, or it is one of the basic measures
  of that hardware (the user decided).
- A slice has one benchmark at most, named after the slice, so the Wi-Fi is a part of
  `network` (the user decided). Each is apart from the others: its NixOS test in
  `modules/<slice>/benchmark/`, its script `scripts/bench/<name>`, its task
  `bench:<name>`, its page `docs/benchmarks/<name>.md`, its history, its job and its pull
  request (the user decided). One page for all was rejected: each has its own pull
  request, and they would conflict on the same file.
- Five exist: audio, boot, disks, memory and network; `task bench` runs them all, in
  more than an hour. In CI, monadOS run 50012205562 of 2026-12-17 measured them in 4
  (boot) to 42 minutes (disks), read with `gh`.
- No benchmark needs a real computer, since CI cannot run it, so power and graphics have
  none (the user decided): a virtual machine has no turbo, no preference of the CPU, no
  measure of the consumption and no real graphics card, so their profiles would give the
  same numbers. Bluetooth has none either: the emulator of BlueZ cannot tell its two
  modes apart (`claude_docs/code/modules/bluetooth.md`).
- `docs/benchmarks/` holds only the pages, so who opens it sees what there is to read; the
  code and the histories are here, as `tests/` holds what the tests share, and as disko
  keeps its `docs/` (the user decided). `results/` holds only generated files, which
  carry no header (`../REUSE.toml` gives their license); they are not in the folder of a
  slice, which a person writes.

## Adding one

- A new benchmark adds its folder `benchmark/` to the slice, its script, its line in
  `flake-modules/benchmarks.nix`, its task and its line in `bench`, its line in the matrix
  of `../.github/workflows/monados.yml` and in the table of failures of
  `../CONTRIBUTING.md`, and an empty history. Its page comes from its first run in CI.
- `scripts/bench/` is the list the others are checked against, so a miss fails
  `task check` instead of a benchmark never measured without a sound:
  - `tests.nix`, a unit test, for what Nix reads: the packages `benchmark-<name>` of the
    flake, the slices with a `benchmark/` folder, the scripts and the histories have the
    same names, and every page has its benchmark. Each of its four tests was seen to fail
    on its own rule, in a copy;
  - `../tools/maps/templates/benchmarks.tmpl`, for the YAML and the Markdown that
    `../tools/maps` already reads: the tasks `bench:<name>`, the task `bench`, the matrix
    and the table. Its `docs:check` fails and names the place.
- Rejected: the places listed in a doc only, where a miss is silent; the matrix derived
  from the flake by a first job, a job and an evaluation at every run for a list that
  changes rarely; all of it in `../tools/maps`, reading the Nix file with a regular
  expression, string munging (principle 8). When benchmarks come and go often, derive the
  matrix from the flake.

## The test

- Two files (the user decided): `machines.nix` has the machines, `measures.py` what is
  measured and the table. Nix reads the second as it is, with `builtins.readFile`, and
  adds one line that calls its `main(driver, machines)`, so no Nix is written in the
  Python: what it needs, the versions and the settings, is in `/etc/benchmark.json` of
  each machine, from the evaluated configuration.
- A rule of a `measures.py` that needs no machine, as the one that reads the kernel log
  of the memory benchmark, has its unit tests beside it, in `test_measures.py`, run by
  `test:unit` with its own line there (principle 4). The driver gives `history` through
  `extraPythonPackages`; the test adds `benchmarks/` to its path, since `python -I` reads
  no `PYTHONPATH`. Ruff takes the asserts of `unittest` there, as in `benchmarks/`.
- `main` receives the driver and the machines, in two groups for the network: the driver
  of NixOS defines them as global names, which no linter can check in the file alone. A
  failure is a `raise AssertionError`, not an `assert`, which Ruff refuses.
- The driver checks the types of the script with ty, and lints it with Ruff, only when it
  is built (lines 68 to 94 of `nixos/lib/testing/driver.nix` of the pinned nixpkgs), so in
  CI after the merge. `task check` finds a syntax error, an unknown name or a missing
  type, not a method that does not exist.
- The machines take the slices (`nixosModules.slices`), not a host. `lib.version` names
  the revision of nixpkgs. The kernel is the default of NixOS, as on the hosts today: when
  a kernel is chosen, the benchmarks must get it too.
- A NixOS test leaves the Internet reachable from its machines. Those of the audio, of the
  boot and of the cable have `restrictNetwork`, or the network slice would ask the real
  Quad9 and the real clocks.

## The script

- It builds the driver and runs it without a window, outside the Nix build: as a
  derivation, a second run would only return the stored result. Nothing is measured
  without KVM, so it stops when `/dev/kvm` is missing. `XDG_RUNTIME_DIR` is a folder of
  that run, because the driver keeps its state there (line 76 of
  `nixos/lib/test-driver/src/test_driver/driver.py` of the pinned nixpkgs), and two runs
  would share it.
- It copies the history of the working tree into the folder of the run; the test adds the
  new entry at the end of that copy, leaving the others as they are, and writes the page;
  the script then installs both back whole. Out of a limit it exits 1, prints the result
  and writes nothing.
- It gives the commit in `BENCHMARK_COMMIT`, from `git describe --abbrev=12 --always
  --dirty`: through `path:` the flake has none. A `-dirty` one is a run on changes not
  committed: do not commit its entry, CI writes its own after the merge.

## The history

- JSON Lines, one line for each entry, only ever added at the end (the user decided):
  adding an entry adds a line, and biome, which formats `*.json`, does not become a second
  owner. Rejected: `github-action-benchmark`, which keeps the numbers on a branch of its
  own by default, without the settings that gave them.
- An entry is added only when something happened (the user decided); one for every run
  would be more than 50 a year, almost all the same:
  - a setting changed. Nix reads the settings from the evaluated machines, so nobody
    writes them by hand;
  - the list of the measures changed, or the next result would have nothing to be
    compared with;
  - a result that does not depend on the speed of the machine (`fixed`: space,
    fragments, the timers of iwd, yes and no) moved: the samples of the two runs do not
    overlap, and the medians differ by at least 10%, or by `least`, in its unit.
- The other results never open an entry. They are compared through their difference
  from the default of the same run, and only with a run on the same processor: the disks
  measured in CI and then on a PC, with `@root` as the only change, differed by 10% or
  more in 20 results even against the default, and in none of the `fixed` ones.
- The limits of `lost_effects` in each `measures.py` are another thing: they fail the run.
- When the settings and the kernel changed together, the entry shows both: the benchmark
  cannot tell which one moved a result.
- The page shows the result of the run that added the last entry, then each entry, the
  newest first: its settings, its versions, the measures added or removed, and the
  results that moved.
- `default.nix` gives `history.py` to the driver with `extraPythonPackages`, so ty checks
  its use too. Its 20 tests (`test_history.py`) run first in `test:unit`, with the Python
  of the pinned nixpkgs, 3.14.10 on 2026-12-18.
- The first entry of the disks and of the network was made once from the results of CI
  on `383c6d5`, the only ones kept before the history, with the settings of that commit.
  It has the medians only, no processor, and for the network the Wi-Fi only.

## In CI

- The five run after every merge, all at once, never by hand, and are part of the green
  that `stable` needs (the user decided): a result depends on the kernel and the packages
  as much as on the slice. Running only the benchmarks of the slices that changed was
  rejected: it misses what an update of a dependency changes (the user decided).
- A run proposes its page and history, in a pull request that merges by itself, only
  when the history got an entry: from 14 to 16 December 2026, 9 of 10 pull requests that
  proposed every result changed only numbers that depend on the runner. The price: a
  worse result is seen after its merge, and a benchmark red by chance holds its commit
  back. How, and what fails when: `claude_docs/topics/release.md`.
- So the page on `main` shows the run that added the last entry, which can be weeks old;
  the table of every run is in the summary of its run.
- When, within four weeks, entries come at almost every run, as a `fixed` measure that
  hovers around 10% would make them, a branch of data written without pull requests is
  worth weighing again.

## Open points

- A run can drop an entry that reached `main` after the commit it measured: its script
  copies the history of that commit, and its pull request replaces the history of
  `main` whole. Inferred from the code, not observed; the signal is a pull request of
  the bot whose diff removes a line of a history. The fix, that the job that proposes
  appends the new entry to the history of `main` and draws the page again, is a design
  for `/progetta` (`claude_docs/topics/release.md`).
