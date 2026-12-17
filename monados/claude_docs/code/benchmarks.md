<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# benchmarks

- A benchmark is not a level of the pyramid: it measures what the settings of a
  slice gain over the default of NixOS or of disko, and it is in neither
  `task check` nor `task test`, because it takes minutes and its numbers move.
  It fails only when a setting has lost its effect.
- A measure has a reason: either a value of ours changes it, or it is one of
  the basic measures of that hardware (the user decided).
- A slice has one benchmark at most, with the name of the slice (the user
  decided): the Wi-Fi is a part of `network`.
- Each benchmark is apart from the others (the user decided): its NixOS test
  in `modules/<slice>/benchmark/`, its script `scripts/bench/<name>`, its task
  `bench:<name>`, its page `docs/benchmarks/<name>.md`, its history
  `benchmarks/results/<name>.jsonl`, its job and its pull request. `task bench`
  runs them all, in more than an hour. They share `benchmarks/history.py` (see
  History below) and the workflow, `.github/workflows/monados-benchmarks.yml`.
- A new one adds its folder to the slice and its script, its line to
  `flake-modules/benchmarks.nix`, its task and its line in `bench`, its line in the
  matrix of `.github/workflows/monados.yml` and in the table of failures of
  `CONTRIBUTING.md`, and an empty history; its page comes from its first run in CI.
  Two checks hold these lists to `scripts/bench/` (ADR 0076), so a miss fails
  `task check`:
  - `benchmarks/tests.nix`, a unit test, for what Nix reads: the packages
    `benchmark-<name>` of the flake, the slices with a `benchmark/` folder, the scripts
    and the histories have the same names, and every page has its benchmark. Each of
    its four tests was seen to fail on its own rule, in a copy;
  - `tools/maps/templates/benchmarks.tmpl`, for YAML and Markdown, which `tools/maps`
    already reads: the tasks `bench:<name>`, the task `bench`, the matrix and the
    table. Its `docs:check` fails, naming the place, as seen in a copy for each one.
  - Nix is not read with a regular expression, and the matrix is not derived from the
    flake by a job of its own: a list that changes rarely, checked, costs less.
- `docs/benchmarks/` holds only the pages, so who opens it sees what there is to read
  (the user decided). The code and the histories are in `benchmarks/`, as `tests/` holds
  what the tests share; disko keeps its `docs/` the same way. `benchmarks/results/` holds
  only generated files. They are not in the folder of the slice, which a person writes.
- The page and the history are in two folders, so the artifact that carries them from
  one job to the other starts from the folder they share, `monados/`: the job that
  proposes unpacks it there.
- The script builds the driver of the test and runs it without a window,
  outside the Nix build: as a derivation, a second run would only return the
  stored result. Nothing is measured without KVM, so it stops when `/dev/kvm`
  is missing. `XDG_RUNTIME_DIR` is a folder of that run, because the driver
  keeps its state there and two runs would share it.
- The machines take the slices and not a host. `lib.version` names the revision
  of nixpkgs; a NixOS test replaces `system.nixos.version`. The kernel is the
  default of NixOS, as on the hosts today: when a kernel is chosen, the
  benchmarks must get it too.
- The test is two files (the user decided): `machines.nix` has the machines, and
  `measures.py` what is measured and the table. Nix reads the second as it is,
  with `builtins.readFile`, and adds one line that calls its
  `main(driver, machines)`. So nothing of Nix is written in the Python: what it
  needs to know, the versions and the settings, is in `benchmark.json` in the
  `/etc` of the machine.
- `main` receives the driver and the machines, in two groups for the network: the
  driver of NixOS defines them as global names, which no linter can check in the
  file alone. A failure is a `raise AssertionError`, and not an `assert`, which
  Ruff refuses.
- The driver checks the types of the script with ty, but only when it is built,
  so after the merge. `task check` finds a syntax error, an unknown name or a
  missing type, and not a method that does not exist.
- CI: the five benchmarks run after every merge, all at once, and never by hand (the user
  decided). A result depends on the kernel and on the packages as much as on the slice,
  so it is measured on each commit that can be published. The price: a change that makes
  a result worse is seen after its merge.
- `.github/workflows/monados-benchmarks.yml`, named monadOS Benchmarks, measures one
  benchmark, with `task bench:<name>` in `monados/`, shows the table in the summary of the
  run, and then proposes its result. monadOS calls it once for each: one that fails does
  not stop the others, whose results are still good (the user decided).
- CI keeps the histories up to date, and the pages with them (ADR 0072): when a
  benchmark is within its limits and its history got an entry, its "Propose the result"
  job opens a pull request with the new page and history, which merges by itself once
  `Gate` passes. The job that measures tells it with the root `scripts/ci/changed`, a
  `git diff --quiet` of the history against the commit it measured, never against the
  `main` the pull request goes to (see "Open points"). It resolves that commit first,
  and fails when there is none: outside a repository `git diff HEAD -- FILE` takes
  `HEAD` for a path, compares the two with `--no-index`, and answers `changed=true`
  (tried with git 2.53.0 on 2026-12-16). A run without an
  entry proposes nothing: from 14 to 16 December 2026, 9 pull requests of 10 changed
  only numbers that depend on the runner. Out of the limits the run fails, and both
  files keep the last good result. The pull request changes only those two, which do
  not start monadOS: "Propose the result" checks out the latest `main` and unpacks over
  it the two files of the commit measured, whole.
- So the page on `main` shows the run that added the last entry, with its date and
  commit, and the table of every run is in the summary of that run.
- An entry is proposed as soon as its measure ends, and not when all of them have, nor
  with the release (the user decided): monadOS Release only publishes. The pages of
  `stable` are older than its commit, because the numbers of a commit can only enter a
  later one.
- A proposal that fails does not make monadOS red (`continue-on-error`, see "Open
  points"): the result is only missing from the page.
- "Propose the result" runs on every run, and each of its steps tests the entry, the
  one that creates the token of `monad-bench` included: with no entry no key is read.
  A job whose steps are all skipped is green: so is the gate of CI on a green run (its
  one step skipped, the job `success`: run 49725204886 of 2026-12-16, read with
  `gh api`), though that job is in no reusable workflow and holds no environment (see
  "Open points"). The test is not on the job: GitHub documents the result of each job
  inside a reusable workflow, not what its caller reports when one is skipped
  (`contexts.md` of `github/docs` at `51b65b0154f9`, the `jobs` context), and
  `monadOS Gate` fails on a `skipped`. A step may read `needs` in its `if` (the same
  file, the table of availability). `tools/maps` fails when the `if` of the job reads
  `needs`, in any case, or when the `if` of one of its steps is not the test of the
  entry, alone or followed by `&&`, or holds a `||`: a comparison after the test, or an
  `||`, could read the key with no entry (why, in "Built to last" of
  `claude_docs/topics/ci.md`). So the step that merges names its two operations with
  `contains(fromJSON(…))` (`expressions.md` of `github/docs` at `c5b9dcb2f554`,
  `contains`, which gives that form for an `||` of values). The price: five short jobs a
  run, in line in the concurrency group of the jobs that propose.
- `main-branch` wants a pull request up to date with `main`, and the auto-merge of
  GitHub does not update it: of two open together, the second one stays behind. So
  the jobs that propose are in one concurrency group: one that comes while another is
  open waits until that is merged, under 2 minutes in the two seen. `queue: max` makes
  them wait in line: without it GitHub keeps one job waiting for each group, and cancels
  it when another comes. `actionlint` does not know that key yet, so its configuration
  leaves it out for this file; it goes when a new version knows it.
  The root `scripts/ci/auto-merge` turns on the auto-merge and waits: when something
  else is merged meanwhile, it updates the branch of its pull request, and `Gate` runs
  again. A result that is not merged within 8 minutes gets a warning, lets the next one
  go, and waits for "Update branch" or for the next run. It happens when
  the workflows changed meanwhile, because `monad-bench` may not write them.
- A benchmark that failed has no result, so its proposal is skipped.
- The pull request is opened by `monad-bench`, a GitHub App of its own (the user
  decided): `monad-deps` is for the dependencies only, and its key can also
  change the workflows. `monad-bench` can write contents and pull requests, and
  nothing else. With the `GITHUB_TOKEN` of the workflow CI would wait for an
  approval. The job that measures never sees its key: it hands the file over as
  an artifact of one day.
- `create-pull-request` makes the commit through the API of GitHub, so it is
  signed, as the rules ask on every branch. `gh pr create` makes no commit.
- Bluetooth has no benchmark: the emulator of BlueZ 5.87 stores the
  interval of the page scan and never uses it to connect (`emulator/btdev.c`), so
  `fast` and `saving` would give the same time. It needs two real adapters.
- Power and graphics have no benchmark either (the user decided): a virtual
  machine has no turbo, no preference of the CPU, no measure of the consumption
  and no real graphics card, so the two profiles would give the same numbers.
  A benchmark that needs a real computer is not wanted, because CI cannot run it.
- A NixOS test leaves the Internet reachable from its machines. Those of the audio,
  of the boot and of the cable have `restrictNetwork`, or the network slice would
  ask the real Quad9 and the real clocks.

## History

- The page of a benchmark has the result of the run that added the last entry, and
  below it what changed over time: for each entry the settings, the versions, the measures added or
  removed, and the results that moved. The data are in `<name>.jsonl`, one line
  for each entry: the script copies the history of the commit it measures, the test
  adds the new one at the end and leaves the others as they are, and the script writes
  the file back whole, so a small change every week still adds up to an entry. The pull
  request then replaces the file of `main` with that copy, which can drop an entry (see
  "Open points").
- An entry is added only when something happened (the user decided). An entry
  for every run would be more than 50 each year, almost all the same:
  - a setting changed. Nix reads the settings from the evaluated machines, so
    nobody writes them by hand;
  - the list of the measures changed, or the next result would have nothing to
    be compared with;
  - a result moved by at least 10% that does not depend on the speed of the
    machine (`fixed`): space, fragments, the timers of iwd, yes and no. `least`
    is the smallest change that counts for it, in its unit.
- The other results never open an entry. They are compared through their
  difference from the default of the same run, and only with a run on the same
  processor. The disks measured in CI and then on a PC, with `@root` as the only
  change, differed by 10% or more in 20 results even against the default, and in
  none of the `fixed` ones.
- The limits of `lost_effects` are another thing: they fail the run.
- When the settings and the kernel changed together, the entry shows both: the
  benchmark cannot tell which one moved a result.
- `history.py` is a Python package that `flake-modules/benchmarks.nix` gives to
  the driver with `extraPythonPackages`, so ty checks its use too.
- The script gives it the commit with `BENCHMARK_COMMIT`, from `git describe`:
  through `path:` the flake has none. A `-dirty` one is a run on changes not
  committed: do not commit its entry, CI writes its own after the merge.
- JSON Lines and not JSON: adding an entry adds a line, and biome, which
  formats `*.json`, does not become a second owner.
- The first entry of the disks and of the network was made once from the results
  of CI on `383c6d5`, the only ones kept before the history, with the settings of
  that commit. It has the medians only, its processor was not recorded, and the
  one of the network has the Wi-Fi only.

## Open points

- Not yet seen on GitHub: a job Propose the result with every step skipped, inside the
  reusable workflow and its environment `monad-bench`, and the caller Benchmark and
  `monadOS Gate` green on that run. The signal: the first run of monadOS after the merge
  of the lane `ci` where a benchmark adds no entry; a red `monadOS Gate` there, with every
  Measure green, opens its issue.
- Not yet seen on GitHub either: a job Propose the result that fails, with the caller
  Benchmark and `monadOS Gate` green. GitHub documents `continue-on-error` on a job as
  "Prevents a workflow run from failing when a job fails" (`workflow-syntax.md` of
  `github/docs` at `c5b9dcb2f554`), not the result that the caller of a reusable
  workflow reports; the three runs of monadOS, from 14 to 16 December 2026, ran five
  Propose each, all green (read with `gh api`). The signal: the first Propose that
  fails, whose run shows the gate; a red `monadOS Gate` there opens its issue, and
  `stable` waits for the next green run.
- A run can drop an entry that reached `main` after the commit it measured. monadOS runs
  one at a time, about 45 minutes, so a commit pushed while the run of the one before
  goes on lacks the entry that run merges at its end; when it adds an entry of its own,
  its pull request, which merges by itself, takes that line out of the history, and its
  page with it. Inferred from the code by the review
  `claude_docs/reports/reviews/2026-12-16-lane-ci.md` (finding 2), not observed. The
  signal: a pull request of `monad-bench` whose diff removes a line of a history; since
  those merge by themselves, nobody reads that diff, and the loss shows only in the
  history. The fix changes who writes the history: the job that proposes appends the new
  entry to the history of `main` and draws the page again, which needs the bench scripts
  to give the entry apart from the run; a design for `/progetta`. Two checks would fail
  loud instead: one in Propose that refuses a history that is not an extension of the
  one of `main`, which runs in a job that is `continue-on-error` and loses the entry
  anyway; one in CI on the pull request, which would keep it open and red, the `alert`
  of CI firing for a pull request of a bot, and the entry kept for a person. Both are
  for that design to weigh.
