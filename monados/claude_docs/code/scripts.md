<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# scripts and tasks

The tasks of monados (`Taskfile.yml`), the script behind each one (`scripts/`), and the
tool that mise pins here (`mise.toml`, `mise.lock`). The release scripts,
`scripts/release/`, are in `claude_docs/topics/release.md`.

## The names of the tasks

- A name says one thing, the same in the root and in every module, and the root runs the
  task of that name in each module that has it (the user decided).
- The short name runs all of its parts: `test` each `test:<kind>`, `bench` each
  `bench:<name>`, so a new part is added there too. A kind is named after what it tests,
  not after how long it takes (the user decided). Rejected: `test:fast` and `test:long`,
  since the time of a test changes and its name would not, and a red `test:long` does not
  say what is broken; `iso:test` for every test in a virtual machine, since a slice and a
  host have a kind of their own; the old names as `aliases`, two names for one thing.
- `x:check` is the exception: it checks `x` and changes nothing. `check` runs the
  `<thing>:check` of the module. `iso:…` and `release:…` have no short name: nobody
  needs all of their parts at once.
- A task enters a Taskfile together with its script, never before; the root has only
  what concerns the whole repo, and a task of one module stays in it (the user decided).
  So the benchmarks, the tests in virtual machines and the release are not in the root
  Taskfile: there they would only forward to monados (the user decided).
- `task` alone lists the tasks of the folder, in alphabetical order, so `test` sits next
  to `test:unit`: Task cannot group them under a title. The includes are internal, so
  each list shows only its own.

## The tasks of monados

| Task | What it does | Where it runs |
| --- | --- | --- |
| `bootstrap` | installs the tools of `mise.toml` and of the root one, from their locks | the PC, CI |
| `check` | the checks of the Go code of the installer, `docs:check`, `flake:check` | the PC, CI |
| `fmt`, `fmt:check`, `lint` | the format and the linters of the Go code of the installer | the PC, CI through `check` |
| `docs`, `docs:check` | write or check `docs/options.md` (`claude_docs/code/docs.md`) | the PC, CI through `check` |
| `flake:check` | evaluates every host, the ISO and every package, with `nix flake check --no-build` | the PC, CI through `check` |
| `lock`, `lock:check` | bring `mise.lock` and `flake.lock` in line with their sources, moving no pin, or check it | the PC, CI |
| `update -- [input…]` | moves every input of `flake.lock`, or those named | the PC |
| `outdated` | lists the tools and the inputs that have a newer release; changes nothing | the PC |
| `verify` | `check`, `lock:check` and `test:unit` | the PC |
| `test:unit` | the unit tests, without a virtual machine (`claude_docs/code/tests.md`) | the PC, CI |
| `test:slice`, `test:host`, `test:iso` | the tests in virtual machines | CI only |
| `test` | `test:unit` and the three above | CI only |
| `run -- <host>` | installs a host in a virtual machine and starts it (`claude_docs/code/core.md`) | the PC |
| `iso:build` | builds the ISO and prints its path (`claude_docs/code/installer.md`) | the PC, when the user asks |
| `release:build`, `release:publish` | the release of the ISO (`claude_docs/topics/release.md`) | CI only |
| `bench`, `bench:<name>` | every benchmark, or one (`claude_docs/code/benchmarks.md`) | CI only |

- "CI only" are the long tests of `CLAUDE.md`: they need KVM and take from minutes to
  more than an hour, so they never run on the machine of the user unless the user asks.
- `fmt` and `lint` are about the Go code only: Nix, Bash, Python and the rest are checked
  by `../tools/checks`, from the root `task check` (`claude_docs/topics/ci/checks.md`).
  The Go tasks of monados call those of `../tools/checks/Taskfile.go.yml` with the folder
  of the installer.
- The root `verify` adds `lint:commits` to the `verify` of each module: it is what CI
  runs on a pull request, but the title, which needs `PR_TITLE` and runs as
  `task lint:title`. The root alone has `annotate`, `lint:commits`, `lint:title`,
  `commit`, and `settings` with its checks (`claude_docs/topics/ci/github.md`); what CI
  runs, and where: `claude_docs/topics/ci.md`.
- `update` checks each input it is given against the root inputs of `flake.lock`: the
  pinned Nix only warns about an unknown input ("does not match any input of this
  flake") and exits 0 (tried on 2026-12-18 with nix 2.35.6). It reads the lock in a pure
  evaluation, `nix-instantiate --option pure-eval true --eval --raw --expr … --argstr
  lock …`, since `nix eval` does not apply `--argstr` to an expression.
- `lock:check` locks again in a temporary folder and compares, so it changes nothing.

## From a task to a script

- The path of a script follows the name of its task: `test:host` is `scripts/test/host`,
  `flake:check` is `scripts/flake/check`. When a script both writes and checks, `x:check`
  is `scripts/x --check`: `docs:check` and `lock:check`. A task that runs others has no
  script: `check`, `fmt`, `fmt:check`, `lint`, `verify`, `test`, `bench`.
- `run`, `update` and the two of the release pass the arguments after `--` to the script.
- Every script has its task, but `scripts/release/choose`, which monadOS Release runs
  directly (see "Open points").

## The template of a script

- Every script follows one template; copy an existing one, `scripts/flake/check`, or
  `scripts/docs` for a `--check` mode:
  - a guard in POSIX `sh` that refuses another shell, a guard against being sourced, and
    Bash 4.4 or newer;
  - `set -o errexit -o errtrace -o nounset -o pipefail -o noglob`,
    `shopt -s inherit_errexit`, `unset CDPATH`;
  - an `ERR` trap that names the line and the command and exits 70, and `usage`, `die`,
    `usage_error`, `parse_arguments` and `main`;
  - every program found with `type -P`, and `readonly` everywhere;
  - `NIX_FLAGS=(--extra-experimental-features 'nix-command flakes')` and the pinned Nix of
    `claude_docs/code/flake.md`; mise run with `MISE_IGNORED_CONFIG_PATHS` set to the
    global configuration of the user and of the machine, so it never leaks in
    (principle 6);
  - a `--check` mode changes nothing, prints a unified diff and exits 1 when something is
    not in line.
- The exit codes are those of `sysexits.h`, each script declaring those it uses:
  `EX_USAGE=64`, `EX_DATAERR=65`, `EX_NOINPUT=66`, `EX_UNAVAILABLE=69`,
  `EX_SOFTWARE=70`, `EX_CANTCREAT=73`, `EX_CONFIG=78`; 1 means a check or a test failed.
  The usage text of each script says its own.
- A script carries its license inside, after its first line. shfmt and shellcheck, with
  every check, format and lint every script, from `../tools/checks`.

## mise

- `mise.toml` pins Go, 1.27.4 on 2026-12-18, for the checks of the installer, with
  `mise.lock`, which holds its address and checksum for `linux-x64`. `bootstrap`
  installs it with `mise install --locked`, and `GOTOOLCHAIN=local` keeps Go from
  downloading another toolchain.
- The program in the ISO is built with the Go of nixpkgs, also 1.27.4 on 2026-12-18, so
  the `go` line of `installer/program/go.mod` says the language only, `go 1.27`: a
  version newer than the one of nixpkgs would not build. How Renovate treats it:
  `claude_docs/topics/ci/renovate.md`.

## Open points

- `scripts/release/choose` has no task: monadOS Release runs it as a path, so CI runs a
  command no task names (principle 14, "CI runs the same tasks a developer runs").
