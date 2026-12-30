<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# flake.nix and flake.lock

The entry of monados: its inputs, pinned by `flake.lock`, and the one import of the
composition root; with them, how every Nix that does work is the pinned one.

## The inputs

- `flake.nix` takes `nixpkgs` (`nixos-unstable`), `disko`, `flake-parts`, `home-manager`,
  `impermanence` and `sops-nix`. Each of the others follows `nixpkgs`, and `impermanence`
  follows `home-manager` too, so `flake.lock` holds one of each: the root and six inputs
  (read on 2026-12-20). The ISO carries the source of each input, so a second `nixpkgs`
  would grow it.
- `systems = [ "x86_64-linux" ]`, and the outputs import `./flake-modules` alone, so
  `flake.nix` holds no logic: every output is wired in the composition root
  (`claude_docs/code/flake-modules.md`).
- `flake.lock` is generated and carries no header: `../REUSE.toml` gives it its license.
  `task lock` brings it in line with `flake.nix` without moving an input, `task update`
  moves the inputs (`claude_docs/code/scripts.md`), and Renovate refreshes it
  (`claude_docs/topics/ci/renovate.md`).
- The store path and the version of each pinned input, and how to read them:
  `claude_docs/sources.md`.

## The layers

- The top folders that hold code of a machine are layers, and the dependencies point
  towards the schema (principle 2): `contracts/`, `modules/`, `roles/`, `core/`, `hosts/`,
  `flake-modules/`, `installer/` and `docs/` (the user decided). The table of what each
  may depend on is in `claude_docs/overview.md`.
- `benchmarks/`, `tests/` and `scripts/` are no layer: they hold what the benchmarks, the
  unit tests and the tasks share (`claude_docs/code/benchmarks.md`,
  `claude_docs/code/tests.md`, `claude_docs/code/scripts.md`).
- There is no `src/` (the user decided): almost everything here is code, Nix needs no
  such folder, and none of the six pinned inputs has one (checked on 2026-12-20). What every
  machine needs is in `core/`.
- A new top folder is a new layer: it gets its row in the table of
  `claude_docs/overview.md` and in the map of `CLAUDE.md`.

## The pinned Nix

- Every Nix that does work is the one of `flake.lock`: that of the machine, which differs
  from PC to PC and in CI, only fetches it (the user decided). Rejected: Docker, a devShell.
  A script takes it, as any pinned tool, from `scripts/pinned.bash` (ADR 0174):

  ```bash
  use_pinned 'nix^out' "path:${MODULE_DIR}"
  local -r nix_bin=${pinned}/bin/nix
  ```

  `^out` leaves the man pages out.
- It turns the registry off, which Nix downloads before it reads `--inputs-from`, and
  alone names `nixpkgs#` (`scripts/test_nix.py`).
- It asks three times and never builds: a tool the cache lacks is red. A slow line takes one
  try; a cut one goes on from its last byte, five times a try; a mute one holds a try 300 s,
  up to five times that on the PC, whose older Nix insists.
- With a stale lock, as when `flake.nix` gained or lost an input (trials), `--inputs-from`
  says what it would change and leaves `flake.lock` as it is; a plain `nix eval` of the flake
  rewrites it; with `--no-update-lock-file` the command fails instead.
- So every build, evaluation and run of a script passes `--no-update-lock-file`, and no
  pinned tool runs through a devShell: only `task lock` and `task update` write `flake.lock`,
  and stop without one: a module's first is `nix flake lock`. nix-unit has no such flag:
  with a stale lock it warns and goes on, and `lock:check` fails (trial).
- `../tools/checks` has a `flake.nix` and a `flake.lock` of its own, to pin the Nix
  parser, deadnix, statix and REUSE of the repo (`claude_docs/topics/ci/checks.md`).

## What CI sees

- What passes on the PC must pass in CI (the user decided). The PC holds what CI has
  not: files never added to Git, and what older evaluations left in its store.
- A `path:` flake takes the files that Git does not track; a `git+file:` flake does not.
  So `flake:check`, `test:unit`, `iso:build` and `test:iso` read the repo as
  `git+file://<root>?dir=monados`: a file never added is an error on the PC too, with
  its name. `flake:check` and `test:unit` add `shallow=1`, as CI fetches the last commit only.
- Each `git+file` of `scripts/` has `exportIgnore=1` (ADR 0159, a test): Nix reads what GitHub's
  archive holds, without `../armorer/.ai-docs`; a needed file marked is an error, by name.
- `flake:check` has an empty store in memory, `dummy://?read-only=false`: the PC's never
  helps it.
- `nix flake check` reads only the names of `legacyPackages`: `flake:check` evaluates each
  alone, its heap within 2500 MiB (ADR 0158), `--read-only`, as CI's list
  (`claude_docs/topics/ci/slices.md`).
- `docs`, `run`, `test:slice`, `test:host`, `test:changed` and the benchmarks read `path:`.
  For `run` and `test:changed` it is the point: through `path:` the flake has no commit, so
  `system.configurationRevision` is `null`, and no commit alone installs the VM again or
  calls a host changed (`claude_docs/code/flake-modules.md`, `claude_docs/code/core.md`).

## Open points

- Not seen: GitHub's own archive with that hash. `nix flake prefetch` of both, before the release.
- Nix 2.35.6 can ignore a changed mark until its commit (trial).
