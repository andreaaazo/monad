<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# benchmarks

- Budget: 1200 words (the user decided, 2026-12-19)

What the benchmarks share: the rules, the shape of a test, the history and its Python
package. What each measures: its slice's doc
(`claude_docs/code/modules/<slice>.md`); what its green says, and not:
`claude_docs/code/benchmarks/green.md`; how CI runs them: `claude_docs/topics/release.md`.

## Files

| File | What it holds |
| --- | --- |
| `history.py` | when a run opens an entry, and its page |
| `ruler.nix` | the hashes of the ruler |
| `compare.py` | two commits side by side (`claude_docs/topics/ci/compare.md`) |
| `test_<file>.py` | their tests |
| `tests.nix` | holds every list of the benchmarks to `scripts/bench/` |
| `results/<name>.jsonl` | the history of one benchmark, generated |

## What a benchmark is

- It measures what the settings of a slice gain over NixOS or disko, and
  fails only when one has lost its effect (principle 18).
- A measure has a reason: a value of ours changes it, or it is one of the basic measures
  of that hardware (the user decided).
- A slice has one benchmark, named after it: the Wi-Fi is a part of `network` (the user
  decided); and a second, `<slice>-<part>`, only when the two together would pass the limit
  of their job: `disks-server` (ADR 0092; the user decided, 2026-12-31).
- A role has one only for what no slice shows alone: `server`, in `roles/benchmark/`, at
  rest (`claude_docs/code/roles/server.md`).
- Each is apart: its NixOS test in `modules/<slice>/benchmark/`, script
  `scripts/bench/<name>`, task `bench:<name>`, page `docs/benchmarks/<name>.md`,
  history, job and pull request (the user decided).
- Power and graphics have none (the user decided): a virtual machine gives their profiles
  the same numbers. Nor has Bluetooth: BlueZ's emulator cannot tell its modes apart.
- `docs/benchmarks/` holds only the pages; the code and the histories are here (the user
  decided). `../REUSE.toml` gives the generated `results/` their license.

## Adding one

- A new benchmark adds its folder `benchmark/`, with `ruler ./<file>.nix` in its versions,
  its script, its line in the help of `scripts/measure` and in
  `flake-modules/benchmarks.nix`, its task and its line in `bench`, and an empty history;
  its page comes from its first run in CI.
- `scripts/bench/` is the list the others are checked against, by `tests.nix` and
  `../tools/maps/templates/benchmarks.tmpl`: a miss fails `task check`, also in the
  matrix of `../.github/workflows/monados.yml` and the table of `../CONTRIBUTING.md`.
- Rejected: the matrix derived from the flake: benchmarks seldom come and go.

## The test

- Two files (the user decided): `machines.nix` has the machines, `measures.py` what is
  measured and the table; a long one keeps the table and imports a file a topic, as
  `network`; a second benchmark names its own after its part, as `server.nix`, and may
  import `measures.py`. Nix only adds the line that calls it.
- What the Python needs is in `/etc/benchmark.json` of each machine, from the evaluated
  configuration.
- A rule that needs no machine has its unit tests beside it, in `test_<file>.py`, which
  `test:unit` finds; the test adds `benchmarks/` to its path, since
  `python -I` reads no `PYTHONPATH`.
- The driver checks the script with ty and Ruff, and `tests/python.nix` the types of what it
  imports, with no package but the driver, only when it is built, after the merge
  (pinned source, `driver.nix`): `task check` misses a method that does not exist.
- The machines take the slices, or `module`, all of monados, and the default kernel of
  NixOS, as the hosts today: a kernel chosen for them must come here too.
- A NixOS test leaves the Internet reachable: the machines of the audio, the boot and
  the cable have `restrictNetwork`, or the network slice would ask the real Quad9 and
  the real clocks.

## The script

- `scripts/measure`, which `scripts/bench/<name>` calls, builds the driver and runs it
  without a window, outside the Nix build, where a second run would only return the stored
  result; it stops when `/dev/kvm` is missing.
- `XDG_RUNTIME_DIR` is a folder of that run: the driver keeps its state there, which
  two would share (pinned source, `test_driver/driver.py`).
- It copies the history into the folder of the run, where the test adds the new entry and
  writes the page, then installs both back whole; out of a limit it exits 1 and writes
  only the run, in `FILE.red` of `--run FILE`, which `history:add` refuses.
- It gives the commit in `BENCHMARK_COMMIT`, from `git describe`, since through `path:`
  the flake has none. Do not commit the entry of a `-dirty` run: CI writes its own.

## The history

- JSON Lines, one an entry, only added at the end (the user decided):
  biome formats `*.json`. Rejected: `github-action-benchmark`, its numbers on a branch
  without their settings.
- An entry is added only when something happened (the user decided): a setting changed,
  read by Nix from the evaluated machines; the list of the measures changed; a `fixed`
  result moved; or the ruler changed, and then none is better or worse (ADR 0256).
- The ruler: the hashes of what the test reads, by `ruler.nix`, and each version named `… written`.
- A `fixed` result does not depend on speed, as space, fragments, yes and no; it moved when
  the samples of two runs do not overlap and the medians differ by 10%, or by `least`. One
  that starts or stops being `fixed` follows its new rule. The others open no entry: they are
  compared with the default of their run, on one processor (trial).
- The limits of `lost_effects` in each `measures.py` fail the run, and in
  audio, memory and network a default that shows no loss: its probe may have read
  nothing; in `server.py`, a loss off `limits.py` too (ADRs 0113, 0153), twice in three (ADR 0121).
- `history:add` adds a run that opens an entry against the last one, and draws the page.
- `history:check`, in Commits, is red when an entry goes, changes or moves, not when one is
  put back between two (ADR 0073).

## In CI

- The seven run in each run of monadOS, at once, and are part of the green
  `stable` needs (the user decided): a result depends on the kernel and the packages
  too.
- One with no entry yet stays green when it fails (ADR 0092), except at its job's limit:
  `../scripts/ci/missed-measure` warns, with its log's end in the summary.
- Rejected: only those of the slices that changed, which misses an update of a dependency
  (the user decided).
- Measure adds its run to the history of the latest `main`, not of the commit it measured.
  An entry gets its own pull request, which merges or gives way to a person's
  (`claude_docs/topics/release.md`); if worse, its run warns.
- The samples of each run, red too, stay 90 days in its artifact `<name>-run-<attempt>`: limits
  set on green runs miss the worst (ADR 0120). One red before its last measure leaves none.

## Open points

- The 60 lines of a missed measure may hold only its page, not the reason.
- "Re-run all jobs" may propose the first attempt's entry: one artifact name.
- `run.json` does not say what its run lost: a red one renamed by hand enters the history.
