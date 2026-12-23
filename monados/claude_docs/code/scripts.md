<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# scripts and tasks

The tasks of monados (`Taskfile.yml`), the script behind each one (`scripts/`), and the
tool that mise pins here (`mise.toml`, `mise.lock`). The release scripts are in
`claude_docs/topics/release.md`.

## The names of the tasks

- A name says one thing, the same in the root and in every module, and the root runs the
  task of that name in each module that has it (the user decided).
- The short name runs all of its parts: `test` each `test:<kind>`, `bench` each
  `bench:<name>`, so a new part is added there.
- A kind is named after what it tests, not after how long it takes (the user decided).
  Rejected: `test:fast` and `test:long`; `iso:test` for every test in a virtual machine.
- `x:check` checks `x` and changes nothing; `check` runs each `<thing>:check` of the
  module. `iso:…` and `release:…` have no short name.
- A task enters a Taskfile with its script, never before; the root has only
  what concerns the whole repo, and a task of one module stays in it (the user decided).
- So the benchmarks, the tests in virtual machines and the release are not in the root
  Taskfile (the user decided).

## The tasks of monados

| Task | What it does |
| --- | --- |
| `bootstrap` | installs the tools of `mise.toml` and of the root one, from their locks |
| `check`, `fmt`, `fmt:check`, `lint` | the Go checks of the installer; `check` adds each `<thing>:check` |
| `docs`, `docs:check` | write or check `docs/options.md` (`claude_docs/code/docs.md`) |
| `flake:check` | `nix flake check --no-build`: every host, the ISO and every package |
| `lock`, `lock:check` | bring `mise.lock` and `flake.lock` in line, moving no pin, or check it |
| `update -- [input…]` | moves every input of `flake.lock`, or those named |
| `outdated` | lists what has a newer release |
| `verify` | `check`, `lock:check` and `test:unit` |
| `test:unit`, `test:slice -- [<test>]`, `test:host`, `test:iso` | the unit tests, those in virtual machines (`claude_docs/code/tests.md`); `test` runs the four; `--list` runs none (`claude_docs/topics/ci/slices.md`) |
| `secrets:owner`, `secrets:sync`, `secrets:check` | the key of the owner, and who reads each secret (`claude_docs/code/modules/secrets.md`) |
| `run -- <host>` | installs a host in a virtual machine and starts it (`claude_docs/code/core.md`) |
| `iso:build` | builds the ISO and prints its path (`claude_docs/code/installer.md`) |
| `release:build`, `release:publish` | the release of the ISO (`claude_docs/topics/release.md`) |
| `bench`, `bench:<name>` | every benchmark, or one (`claude_docs/code/benchmarks.md`) |

- CI only: the tests in virtual machines, `test`, the two of the release and the
  benchmarks. `iso:build` runs on the PC when the user asks.
- `fmt` and `lint` are about the Go code only, through
  `../tools/checks/Taskfile.go.yml`; the rest is checked by the root `task check`
  (`claude_docs/topics/ci/checks.md`).
- The root `verify` adds `lint:commits` to that of each module: what CI runs on a pull
  request, but the title, `task lint:title` with `PR_TITLE`, and the changed slices.
- What only the root has: `claude_docs/topics/ci.md`, `claude_docs/topics/ci/github.md`.
- `update` checks each input it is given against the root inputs of `flake.lock`: the
  pinned Nix only warns about an unknown input and exits 0 (trial).
- It reads the lock with `nix-instantiate`: `nix eval` applies no `--argstr` to an
  expression.

## From a task to a script

- The path of a script follows the name of its task: `test:host` is `scripts/test/host`,
  and `x:check` is `scripts/x --check` when one script writes and checks, as `docs`,
  `lock` and `secrets/sync`.
- The test of a script lies beside it, in Python, when the script asks on a terminal or
  writes what no revert brings back (ADR 0050): `scripts/secrets/test_secrets.py`.

## The template of a script

- Every script follows one template: copy `scripts/flake/check`, or `scripts/docs` for a
  `--check` mode.
- Nix is the pinned one of `claude_docs/code/flake.md`; mise runs with
  `MISE_IGNORED_CONFIG_PATHS`, so the global configuration never leaks in.
- A `--check` mode changes nothing, prints a unified diff and exits 1 on a difference.
- The exit codes are those of `sysexits.h`, declared by each script and its usage text; 1
  means a check or a test failed.
- A script carries its license inside, after its first line; shfmt and shellcheck check
  every script, from `../tools/checks`.

## mise

- `mise.toml` pins Go for the checks of the programs, with `mise.lock` for `linux-x64`;
  `bootstrap` installs it with `--locked`. What keeps the machine's Go out is in
  `claude_docs/topics/ci/checks.md`.
- Nix builds each program with the Go of nixpkgs, so the `go` line of its
  `go.mod` says the language only, `go 1.27`: a newer version would
  not build (`claude_docs/topics/ci/renovate.md`).

## Open points

- `scripts/release/choose` is the one script with no task: monadOS Release runs it as a
  path, so CI runs a command no task names (principle 14).
