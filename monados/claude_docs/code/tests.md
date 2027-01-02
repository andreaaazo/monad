<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests

Virtual machines, `without-a-role.nix`: `claude_docs/code/tests/vm.md`.

## Files

| File | What it holds |
| --- | --- |
| `builds.nix`, `builds-test.nix` | what `test:unit` builds, six longest first; a `*-test.nix` in no list, or a Go module no build tests whole, is red |
| `default.nix` | a machine per role; `files`: each `tests.nix` and `tests/` |
| `{host,server,cloud,person}.nix`, `laptop.nix` | each role, `alice`, a laptop's report |
| `template.nix`, `test_template.py` | a folder's flake |
| `test_cached.py` | what no cache has: `claude_docs/code/tests/cached.md` |
| `slices.nix` | an off slice sets nothing outside `monad` |
| `changed.nix` | which slices and hosts a commit changes (`claude_docs/topics/ci/slices.md`) |
| `copies-test.nix` | each reduced copy of the repo holds what it needs |
| `evaluated.nix` | `flake:check`'s tests, by `nodes.nix`'s rules |
| `machine.nix`, `facter.json`, `machine-test.nix` | builds a machine; its kind |
| `invented.nix` | nobody real (`claude_docs/code/hosts.md`) |
| `imports.nix` | outside `flake-modules/`, four production `.nix` reach another part or their tests |
| `keys.nix` | what weakens a key (ADR 0143) |
| `nodes.nix` | no slice test or benchmark adds documentation, builds its system's image, names a server's disk by letter, card `ethN`; only three make true keys |
| `programs-test.nix` | each program that ours call, or `installer/README.md` types, is there |
| `pieces.nix` | each test's pieces are listed; its steps, each name once: `scripts/test/test_slice.py` |
| `sizes.*`, `sizes-test.nix` | what a host may weigh: `claude_docs/code/tests/size.md` |
| `typed.py`, `typed.exp` | who types a README's commands (`claude_docs/code/modules/boot/remote.md`), or enters a server |
| `keyboard.py` | waits for the keyboard |
| `greetings.py`, `greetings-test.nix` | a login whose greeting dies (`claude_docs/code/modules/login.md`) |
| `limited.nix`, `limited-test.nix`, `limits.nix`, `jobs.json` | each test's limit in a machine: `claude_docs/code/tests/limits.md` |
| `python.nix`, `python-test.nix` | a driver's Python files, types checked; `steps:check`, with no machine |

- A part's tests, beside it: `tests.nix` or `tests/`, `*-test.nix` with its `*-test/`, `*_test.go`,
  `test_*.py`.

## The levels

| Level | What it catches | Task | Where |
| --- | --- | --- | --- |
| static | a linter's or parser's refusal, a stale file | the root `task check` (`claude_docs/topics/ci/checks.md`) | the PC, CI |
| evaluation | an error, a failed assertion, a warning | `flake:check` | the PC, CI |
| unit | a rule of ours | `test:unit` | the PC, CI |
| virtual machine | what only it shows | `test:slice`, `test:host`, `test:iso` | CI only (ADR 0001): `claude_docs/topics/release.md` |

## Unit tests

- `scripts/test/unit` runs each tracked `test_*.py` but those marked `-check`, `test_refusals.py`,
  TOML's and those of `../tools/maps/`, builds `lib.builds`, nix-unit
  on pieces of `lib.tests` (ADR 0149), four at once (ADR 0114).
- A new `*-test.nix` goes in `builds` of `flake-modules/`, with its fault, or in `files` of `tests/default.nix`;
  a broken one hides no other.
- When a piece fails, each Nix test not passed runs again once, alone, within 2 GB: a red is
  one test, wrong or too large (ADR 0179). One that reads whole VMs takes from each
  what it compares, with `deepSeq`, and lets it go: `vms` of `core/tests.nix`.
- A Python test finds in PATH only the `TOOLS` of `flake.lock`, the machine's mise and `nix` (ADR 0182).
- `../scripts/ci/test_install_mise.py` runs twice, once with the machine's curl,
  `MACHINE_CURL`: before 8.16.0 red in CI, skipped on a PC.
- CI: four jobs, `test:unit:{longest,builds,nix,python}` (ADR 0288).
- A program's Go tests run shuffled, in its `test-*` build, with the Go that
  compiles it. By hand: `../tools/checks/scripts/go/test <folder>`.
- One that runs Git drops each `GIT_*` and sets `GIT_CONFIG_GLOBAL`,
  `GIT_CONFIG_SYSTEM` and `XDG_CONFIG_HOME`, or Git reads `~/.config/git/ignore`.
- `scripts/secrets/`'s types into its own terminal (ADR 0050).
- A wait is tried on a clock that counts its looks from past every limit (`count(1000).__next__`): from 0, a deadline
  that forgets now is green; on a short real limit, a stop is red too.
- GitHub is false, on a socket; `unit` fetches the flake's inputs, then gives tests,
  not Nix's daemon, dead proxies.
- A Go test that runs what it wrote is never parallel (`t.Setenv`,
  `//nolint:paralleltest`): another's fork holds it open (golang/go#22315). Unchecked.
- Four read a pinned source, TLP's, sbctl's, facter's, Linux's, never a module
  (the user decided, ADR 0017, 0107).
- A refusal: by message. No test of what NixOS does, nor of a setting word for word, unless an
  owner's decision breaks in silence (the user decided).
- Rejected: `lib.runTests`; a saved layout; coverage.
- The machine: those of `tests/`, never `hosts/` or `people/`; what roles share, on each (`onEachRole`).
- No `virtualisation` in the report is neither real, `none`, nor virtual, `kvm` (the user
  decided).
- `evaluate` returns the toplevel's `type`: assertions only.

## Open points

- None.
