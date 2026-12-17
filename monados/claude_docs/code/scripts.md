<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# scripts and tasks

- A name says one thing, the same in the root and in every module (the user
  decided). The root runs the task of that name in each module that has it:

  | Task | What it does |
  | --- | --- |
  | `bootstrap` | installs the pinned tools |
  | `check` | every fast check; it changes nothing |
  | `fmt`, `fmt:check`, `lint` | the format and the linters |
  | `docs` | writes the generated documentation: here the reference of the options, in `tools/maps` the maps of `CONTRIBUTING.md` |
  | `test` | every test, the ones in virtual machines too: each `test:<kind>` |
  | `test:unit` | the unit tests, without a virtual machine |
  | `lock`, `lock:check`, `outdated` | the pinned versions |
  | `verify` | `check`, `lock:check` and `test:unit`; in the root `lint:commits` too, so what CI runs on a pull request but the title of the pull request: `PR_TITLE='<title>' task lint:title` |

- The short name runs all of its parts (the user decided): `test` runs each
  `test:<kind>`, `bench` each `bench:<name>`. A new part is added there too.
  A kind is named after what it tests, not after how long it takes (the user decided).
  `x:check` is the exception: it checks `x` and changes nothing. `check` runs the
  `<thing>:check` of the module, such as `docs:check` and `flake:check`.
  `iso:…` and `release:…` have no short name: nobody needs all of their parts at
  once.
- A task enters a Taskfile together with its script, never before (the user
  decided).
- `task` alone lists the tasks of the folder, in alphabetical order, so `test` is
  next to `test:unit`: Task cannot group them under a title. The includes are
  internal, so each list shows only its own.
- The root has only what concerns the whole repo (the user decided): a task of one
  module alone stays in that module.
- Only in the root: `annotate`; `lint:commits`, which `lint` leaves out; `lint:title`,
  which lints the title of a pull request from `PR_TITLE`, and with `PR_NUMBER` its
  squash commit; `commit`, which asks for the type, the scope and the subject with czg,
  and commits what is staged; `settings` and `settings:check`, which write and compare
  `.github/settings.json` from GitHub with the login of the owner, and
  `settings:check:read-only`, which Settings runs with the token of `monad-settings`
  and compares only what a token that only reads can see
  (`claude_docs/topics/ci/github.md`). These three are not in `check`: they need a
  token that reads the administration of the repository, which a pull request has not.
- Only in monados:

  | Task | What it does |
  | --- | --- |
  | `docs:check` | the reference of the options is in line; the root has none, because its `check` runs it |
  | `flake:check` | evaluates every host and the ISO, with `nix flake check` |
  | `run -- <host>` | installs a host in a virtual machine and starts it |
  | `update -- <input>` | updates an input of the flake |
  | `iso:build` | builds the installer ISO |
  | `release:build`, `release:publish` | the release of the ISO; only CI runs them |
  | `test:slice` | tests single slices, in virtual machines |
  | `test:host` | installs every host of `hosts/` in a virtual machine and uses it |
  | `test:iso` | builds the ISO and installs a host from it, in a virtual machine |
  | `bench`, `bench:<name>` | every benchmark, or one |

- `check` of monados runs the checks of the Go code of the installer, `docs:check`
  and `flake:check`. `fmt` and `lint` are about that Go code only: Nix, Bash, Python and
  the rest are checked by `tools/checks`, so by the root.
- CI runs `check`, `lint:commits`, `lock:check` and `test:unit` on a pull request, the
  four tasks of `verify`, from the root; and `lint:title`, which needs the title, so
  `verify` leaves it out. The long ones of monados have a workflow of
  their own, which runs in `monados/`: each `bench:<name>`; `test:slice`,
  `test:host`, `test:iso` and `release:build` in monadOS, then `release:publish` in
  monadOS Release.
- The path of a script follows the name of its task: `test:host` is
  `scripts/test/host`, `flake:check` is `scripts/flake/check`. When a script both
  writes and checks, `x:check` is `scripts/x --check`, and so `lint:title` of
  `tools/commits` is `scripts/lint --title`. A task that runs others has no script.
- Every script follows one template; copy an existing one (`scripts/flake/check`,
  or `scripts/lock` for a `--check` mode):
  - a POSIX `sh` guard, a guard against being sourced, Bash 4.4 or newer;
  - `set -o errexit -o errtrace -o nounset -o pipefail -o noglob`,
    `shopt -s inherit_errexit`, `unset CDPATH`;
  - sysexits codes: `EX_USAGE=64`, `EX_UNAVAILABLE=69`, `EX_SOFTWARE=70`,
    `EX_CANTCREAT=73`, `EX_CONFIG=78`;
  - an `ERR` trap, `usage`, `die`, `usage_error`, `parse_arguments`, `main`;
  - every binary resolved with `type -P`, `readonly` everywhere;
  - `NIX_FLAGS=(--extra-experimental-features 'nix-command flakes')` and the
    pinned Nix bootstrap of `claude_docs/code/flake.md`;
  - `--check` modes change nothing, print a unified diff and exit 1 when
    something is not in line.
- `update` checks every input it is given against the root inputs of
  `flake.lock`: the pinned Nix only warns about an unknown input ("does not
  match any input of this flake") and exits 0. It reads the lock in a pure
  evaluation, `nix-instantiate --option pure-eval true --eval --raw --expr
  '{ lock }: …' --argstr lock …`: `nix eval` does not apply `--argstr` to
  an expression, so the old way needed `--impure` and `builtins.getEnv`.
- `monados/mise.toml` pins Go for the checks of the installer, with its
  `mise.lock`, as in `tools/monad-yamlfmt`. The program in the ISO is built with
  the Go of nixpkgs, so the `go` line of its `go.mod` says the language only,
  `go 1.27`: a version newer than the one of nixpkgs would not build. Renovate leaves
  that line alone, its default (ADR 0069).
- Scripts carry their license inside, after the first line.
- shfmt rules: `-ln bash -i 2 -bn -ci -s`, so 2 spaces and `>/dev/null`
  without a space. shellcheck runs with every check.
