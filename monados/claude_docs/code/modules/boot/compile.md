<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# An update that compiles on 2 GiB

What no public cache holds, the server compiles (`remote.md`): with the least memory of a cloud,
2 GiB, nothing is killed for it, and the owner gets in meanwhile (C17 of the spec of the cloud).

## Files

| File | What it holds |
| --- | --- |
| `vm-test/compiled.nix` | a next version, and the tools that build it |
| `vm-test/source.nix` | the part of the repo that the PC evaluates, of `remote.nix` too; `tests/copies-test.nix` finds a file it lacks |
| `vm-test/cloud.nix` | the server and the PC |
| `vm-test/cloud.py`, `compiles` | the step of `update-cloud` |

## The test

- As `nh` does: the PC evaluates and copies the recipes, then the owner builds on the server, with
  2 threads. Meanwhile they log in every few seconds, and use `sudo`.
- The next version changes our Go program and a module of the initrd: the server compiles the
  program, takes out the modules, packs the initrd, `etc` and the system. The step fails unless a
  login saw `go` at work. The tests of the program are not in its build: `test-monad-guard` runs
  them, in CI.
- The memory is that of the role: zram, the Nix of `monad.nix`, and no panic when it runs out, which
  every NixOS test sets. `/proc/vmstat` counts the programs killed; for the steps after it, the
  journal at the end, which must hold four starts. The fifth, cut at its passphrase, leaves none.
- One login that fails is red: it waits 30 seconds, not the 3 of the other steps, since the
  compiler fills both threads.
- Measured on a PC, from the start of the build to the end of the compiler: 1.3 GiB free at the
  least, 224 MiB for the largest compiler, the swap empty. A login took 0.5 seconds at the median,
  7 at the most, on a busy PC. The compiler took 35 seconds.
- It evaluates the repo, so a change to any module runs `update-cloud` again, as `update-remote`.

## What an update downloads only to build

- Nothing of ours is in a public cache, so a server takes the tools that build it, again once the weekly cleanup took
  them. On `lando`, over three moves of the lock: 73 MiB at a small one, 142 at one that builds `monad-guard`, as a new
  nixpkgs or a change of it; the system itself takes from 0 to 267 (narinfo and Nix's own dry run).
- `monad-guard` is built with no C compiler (`stdenvNoCC`), since cgo is off: 79 MiB less, and 332 less to write, each
  time it is built. The program is the same but for the headers that `strip` rewrote (compared by section). Go stays, 48.
- So are the programs of `installer/program/`, which a PC builds, and `monad-disks`, whose wrapper is a shell's (`makeShellWrapper`): a
  compiled one asks for gcc. It starts 1.6 ms later (300 starts of each, in turn). A server at home that builds both took 201 MiB for
  it, now 122 (plan of `r2d2`). Those of the folder keep gcc.
- `monad-arrays`, which the start alone runs, stays in the package that the running system holds: apart, the cleanup would
  take it, and a change of the disks would compile it again.
- Python whole, 54 MiB each time, is for one script of NixOS (`etc-dump`, `etc.nix`), where the minimal one writes the same
  file: the cure is upstream (NixOS/nixpkgs#529425).
- The PC does not send what it built: it would need a key worth `root` (ADR 0087).
- The unit tests hold the whole recipe of these programs (`tests/recipe.nix`): a compiler back by any road is red.

## Learned from the tools

- `closureInfo` takes with a recipe all that it builds: the whole world. So the PC copies the
  recipes, and only their inputs are registered.
- `inputDerivation` leaves out the packages of `system-path`, nested in its `__structuredAttrs`, and refers to nothing for the
  initrd, which discards its references (`claude_docs/code/installer.md`): a text with its `drvAttrs` names them all.
- The `pkgs` of a test are read-only, with no overlay: `_module.args.pkgs`, forced, gives our
  programs a `buildGoModule` of another version.
- A unit of `systemd-run` has no `PATH` of the shell: `--setenv=PATH`, or Nix finds no `ssh`.

## Open points

- A new nixpkgs builds some 300 recipes, not these 21: the others are small files (a dry run of
  `lando`), not tried together.
- A compile in a slice added later, or in a provider's slower machine: not tried.
