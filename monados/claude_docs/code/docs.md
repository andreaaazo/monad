<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs

The generated documentation of monados: the reference of every `monad.*` option, and the
page of each benchmark. Nothing here is written by hand.

## Files

| File | What it holds | Written by |
| --- | --- | --- |
| `default.nix` | the generator of `options.md` | a person |
| `options.md` | the reference of every `monad.*` option | `task docs` |
| `benchmarks/<name>.md` | the page of one benchmark: its last result and its history | `task bench:<name>`, in CI |

- `docs/` holds only what there is to read: the code and the histories of the benchmarks
  are in `benchmarks/` (the user decided; `claude_docs/code/benchmarks.md`).
- The generated files carry no header: `../REUSE.toml` gives them their license.

## The reference of the options

- `options.md` is generated from the descriptions of the options, committed, and checked
  by `task docs:check`, inside the `check` of monados and so the root `task check` and CI
  (the user decided). `task docs` writes it. Both are `scripts/docs`, with and without
  `--check`, which prints a unified diff and exits 1 when the file is not in line.
- Markdown only, no man page on the machines (the user decided). The way of NixOS to
  install one links `/share/man`, which pulls in the `-man` outputs of about 30 packages
  (about 9 MiB, about 4000 pages); pointing `man.conf` of mandoc at our page alone works
  but adds machinery.
- `default.nix` is a `callPackage` function `{ lib, nixosOptionsDoc, options }:` that
  returns the `optionsCommonMark` of `nixosOptionsDoc` for `options.monad` only. Each
  declaration is named by its path from `monados/`, and linked relative to `options.md`.
  It must be the function itself: `imports` works only for NixOS modules, and
  `callPackage` on `{ imports = …; }` fails ("'functionArgs' requires a function").
- The generator lives in `docs/`, as in nixpkgs (`nixos/doc/manual`), home-manager and
  disko (`docs/`). Outside it, one small file would need a folder of its own, or be logic
  in the composition root.
- `flake-modules/docs.nix` evaluates a machine of `nixosModules.default` with
  `_module.check = false`, and hands its `options` to `docs/`. That machine has no host,
  and the check of every definition reaches the role, which has no value: without it the
  evaluation fails, "The option `role' was accessed but has no value defined"
  (evaluated on 2026-12-18). nixpkgs evaluates its own manual the same way (line 77 of
  `nixos/modules/misc/documentation.nix`). No platform is set either: nothing the
  reference reads needs one.
- An option without a description fails the build: `nixosOptionsDoc` reports "option …
  has no description" and treats warnings as errors by default
  (`nixos/lib/make-options-doc/`, pinned nixpkgs). So principle 3, a description for
  every setting, has its check.
- A default computed from `config` carries a `defaultText`, so the reference names its
  source: today only `monad.nix.repository`. Without it the build still passes, and shows
  the value of the machine of the docs, `/persist/monad` (tried on 2026-12-18 in a copy).

## The pages of the benchmarks

- Each page is written by the script of its benchmark, with its history in
  `benchmarks/results/<name>.jsonl`, and reaches `main` through the pull request that
  CI opens when the history gets an entry (`claude_docs/code/benchmarks.md`,
  `claude_docs/topics/release.md`).
- They are the exception to principle 5: a page changes at every run, since its numbers
  depend on the runner. No task checks that a page is in line with its history, from which
  `history:add` draws it; a unit test checks only that every page has its benchmark
  (`benchmarks/tests.nix`).

## Open points

- None.
