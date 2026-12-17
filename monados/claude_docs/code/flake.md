<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# flake.nix and flake.lock

- `flake.nix`: inputs `nixpkgs` (nixos-unstable), `disko`, `flake-parts`,
  `home-manager` and `impermanence`; `disko/nixpkgs`, `flake-parts/nixpkgs-lib`,
  `home-manager/nixpkgs` and `impermanence/nixpkgs` follow `nixpkgs`, and
  `impermanence/home-manager` follows `home-manager`, so there is one of each;
  `systems = [ "x86_64-linux" ]`. It imports `./flake-modules` only.

## The pinned Nix

- Every Nix that does work is the one pinned by a `flake.lock`. The Nix of
  the machine only bootstraps it:

  ```bash
  pinned_nix=$("${bootstrap_nix_bin}" "${NIX_FLAGS[@]}" build --no-link --print-out-paths \
    --inputs-from "path:${module_dir}" 'nixpkgs#nix^out')
  ```

  `^out` is needed (without it the man output is printed too). This writes
  nothing and never touches `flake.lock`, even a stale one. It is the same
  idea as `mise which` for the other tools.
- monados uses its own `flake.lock`. `tools/checks` has its own `flake.nix`
  and `flake.lock`, only to pin the Nix whose parser the lint runs.
  Renovate refreshes every `flake.lock` twice a day (`lockFileMaintenance`).
- Evaluating a `path:` flake whose lock is stale rewrites `flake.lock`
  ("warning: updating lock file"). So builds and evaluations pass
  `--no-update-lock-file`, and pinned tools are never run through a devShell
  or `nix run`.
- A `path:` flake includes untracked files; a `git+file:` flake does not.
- What passes on the PC must pass in CI (the user decided), and the PC remembers
  what CI does not have. So `flake:check` and `test:unit` read the repo through
  `git+file://`: a file never added to Git is an error on the PC too, with its name.
  `shallow=1` is for CI, which fetches the last commit only. `flake:check` also runs
  with `--store 'dummy://?read-only=false'`, an empty store in memory: what older
  evaluations left in the store of the PC does not help it, and the time is the same.
