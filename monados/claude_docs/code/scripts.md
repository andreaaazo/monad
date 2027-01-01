<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# scripts and tasks

Tasks (`Taskfile.yml`), scripts (`scripts/`), and the tool that mise pins here.

## The names of the tasks

- A name says one thing, the same in the root and in every module, and the root runs the
  task of that name in each module that has it (the user decided).
- The short name runs all of its parts: `test` each `test:<kind>`, `bench` each
  `bench:<name>`, so a new part is added there.
- A kind is named after what it tests, not after how long it takes (the user decided).
  Rejected: `test:fast` and `test:long`; `iso:test` for every test in a virtual machine.
- `x:check` checks `x` and changes nothing; `check` runs each `<thing>:check` of the
  module, but `lock:check` and `history:check`, of `verify`, and `clocks:check`, of Settings.
  `iso:…`, `compare:…`, `history:…` and `release:…` have no short name.
- A task enters a Taskfile with its script, never before; one of a module stays in it, so
  the root has no benchmark, test in virtual machines or release (the user decided).

## The tasks of monados

| Task | What it does |
| --- | --- |
| `bootstrap` | installs the tools of `mise.toml` and of the root one, from their locks |
| `check`, `fmt`, `fmt:check`, `lint` | the Go checks of the programs |
| `clocks:check` | asks the DNS for the time servers (`claude_docs/topics/ci.md`) |
| `docs`, `docs:check` | write or check `docs/options.md` (`claude_docs/code/docs.md`) |
| `flake:check` | evaluates every host, package and test (`claude_docs/code/flake.md`) |
| `lock`, `lock:check` | bring `mise.lock` and `flake.lock` in line, moving no pin, or check it |
| `update -- [input…]` | moves every input of `flake.lock`, or those named |
| `history:add`, `history:check` | add a run to the history of a benchmark, or check that no entry is lost (`claude_docs/code/benchmarks.md`) |
| `compare:run`, `compare:table` | compare two commits (`claude_docs/topics/ci/compare.md`) |
| `steps:check`, `steps:words` | `claude_docs/code/tests/vm.md` |
| `verify` | `check`, `history:check`, `steps:words`, `lock:check` and `test:unit` |
| `test:unit` and its parts, `test:slice -- [<test>]`, `test:host -- [<host>]`, `test:iso` | the unit tests, those in virtual machines (`claude_docs/code/tests.md`); `test` runs the four; `test:changed` and `--list`, none (`claude_docs/topics/ci/slices.md`) |
| `secrets:check` | refuses a secret that strays in (`claude_docs/code/modules/secrets.md`) |
| `run -- <host>` | installs a host in a virtual machine and starts it (`claude_docs/code/core.md`) |
| `iso:build` | builds the ISO (`claude_docs/code/installer.md`) |
| `release:publish` | the release of a commit (`claude_docs/topics/release.md`) |
| `bench`, `bench:<name>` | every benchmark, or one (`claude_docs/code/benchmarks.md`) |

- CI only: the tests in virtual machines, `test`, `release:publish`, the benchmarks, `compare:run`.
  `iso:build`: on the PC, when asked.
- `fmt` and `lint` are Go's alone, by `../tools/checks/Taskfile.go.yml`; the root
  `task check` checks the rest (`claude_docs/topics/ci/checks.md`).
- The root `verify` adds `lint:commits` to that of each module: what CI runs on a pull
  request, but `task lint:title` and the changed slices and hosts.
- Only in the root: `claude_docs/topics/ci.md`, `claude_docs/topics/ci/github.md`.
- `update` checks each input against the root inputs of `flake.lock`: the
  pinned Nix only warns about an unknown input and exits 0 (trial).
- It reads the lock with `nix-instantiate`: `nix eval` applies no `--argstr`.

## From a task to a script

- The path of a script follows its task: `test:host` is `scripts/test/host`, and `x:check`
  is `scripts/x --check` when one script does both, as `docs` and `lock`. `scripts/secrets/`
  and `scripts/copy` run in an owner's folder (ADRs 0223, 0227).
- A script has a test beside it, in Python, when it asks on a terminal, writes what no
  revert brings back (ADR 0050), can refuse a merge (ADR 0073) or can fail with every job
  green (ADR 0106). `scripts/test_calls.py` runs nine whole.

## The template of a script

- A script sources `scripts/frame.bash` (ADR 0174): the start, `die`, steps to call. Sourced, it closes the shell. Copy `scripts/docs`. Without it:
  `bootstrap`, `lock`, `bench/`.
- `scripts/folder.bash` serves an owner's folder (`claude_docs/code/scripts/copy.md`); `since.bash` finds where a work began.
- Nix is the pinned one, by `scripts/pinned.bash` (`claude_docs/code/flake.md`); mise runs with
  `MISE_IGNORED_CONFIG_PATHS`, against the global configuration.
- A `--check` mode changes nothing, prints a unified diff and exits 1 on a difference.
- The exit codes are those of `sysexits.h`; 1 means a check or a test failed.
- A script carries its license after its first line.

## mise

- `mise.toml` pins Go for golangci-lint, `go mod tidy` and a test by hand, with `mise.lock` for
  `linux-x64`; `bootstrap` installs it with `--locked`. What keeps the machine's Go out:
  `claude_docs/topics/ci/checks.md`.
- Nix builds each program with the Go of nixpkgs, so the `go` line of its
  `go.mod` says the language only, `go 1.27`: a newer version would
  not build (`claude_docs/topics/ci/renovate.md`).

## Open points

- monadOS Release runs `scripts/release/choose` as a path: no task names it (principle 14).
