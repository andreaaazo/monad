<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the machine key beside the bulk key, 2026-12-22

- Skill: /implementa
- Commit: `bafc847`, the branch `worktree-installer-key-folder`.

## Agreed

- `claude_docs/reports/incidents/2026-12-21-monados-red-on-main-host-install.md`, action 2,
  the installer's `writeKey`. Action 1 is on `main`, `bafc847` (#172).
- Level: full. `installer/` is a critical part of `claude_docs/overview.md`.

## Points

1. Done. `installer/program/internal/installation/install.go`, `writeKey`: refuses a key
   file already there with `fs.ErrExist`, before it changes anything; then `MkdirAll` and
   `Chmod` give `keys/` 0700, whoever made it.
   - Door: two-way. The paths, the modes and the values stay.
   - `Chmod` carries a `//nolint:gosec` with its reason: G302 wants 0600, which closes a
     folder to its owner too.
2. Done. The tests, in `installation_test.go`; the stand-in of the format can now write, as
   the real one does. Each was seen red in a scratch copy:

   | Test | Red without | Its message |
   | --- | --- | --- |
   | `TestInstallWritesTheKeyBesideTheKeyOfTheBulkDisk` | the change, or `MkdirAll` | CI's error, `mkdir …/persist/keys: file exists` |
   | the same | `Chmod` | `has the mode 750, want 700` |
   | `TestInstallNeverReplacesAKey` | the refusal | `Install() ran "age-keygen -pq …"` |
   | `TestInstallClosesTheFolderOfTheKeysBeforeItMakesOne` | `Chmod` before the key | `has the mode 750, want 700` |

3. Done. `claude_docs/code/installer.md`: the installer owns the mode of `keys/`, which the
   format may make first.

## Mutation trial

By a general-purpose subagent, in scratch copies; the author ran each again on the final
tests.

| # | Mutant, in `writeKey` | Result |
| --- | --- | --- |
| M1 | `Stat` for `Lstat` | survived |
| M2 | the refusal after `MkdirAll` and `Chmod` | survived |
| M3 | `Chmod` after `age-keygen` | survived, then killed by the third test |
| M4 | the error of `Chmod` dropped | survived |
| M5 | the refusal returns nil | killed |
| M6 | the folder emptied first | killed |

- M3, accepted: the folder stayed open while the key was made, and for good when
  `age-keygen` failed.
- M1, rejected: they differ on a dangling link only, which `age-keygen` refuses too
  (`O_EXCL`, age 1.4.0).
- M2, rejected: the key is refused all the same; the folder only gets its own mode.
- M4, rejected: `test:iso` reads the mode of the folder after the install, `root 700`.

## Surface

None. `keys/` and `age.txt` keep the modes they had by design; no program, port or privilege
is new.

## Rollout

- Only a new installation takes it, from the next ISO: an installed machine never runs
  `writeKey`. `stable` moves only to a commit green in monadOS.
- After the merge the owner reads the run of monadOS: ISO green, its log with
  `key=[root 400 root 700]` (`installer/vm-test/steps.py`); VM (hosts) green, by #172.
- The pull request says `Closes #157`, as agreed; a red run after it opens a new issue
  (`../scripts/ci/alert`).
- The signal to roll back: `write the machine key:` in the job ISO.

## Checks

- The fast checks: exit 0, 54 s.
- The unit tests: exit 0, 70 s; 149 of 149 in nix-unit, and the package `installer`, whose
  build runs the Go tests.
- Only CI shows: `test:iso`, the real format with a bulk disk, then the real `age-keygen`.

## Verified

- Go 1.27.5: `MkdirAll` leaves the mode of an existing folder (`src/os/path.go`).
- age 1.4.0: `age-keygen --output` opens with `O_EXCL` (`cmd/age-keygen/keygen.go`).
- Run 50842879079, job ISO: `install -D -m 0400 /tmp/bulk.key /mnt/persist/keys/bulk.key`,
  then `write the machine key: mkdir /mnt/persist/keys: file exists`.
- The pinned disko: `diskoScript` destroys the disks before it formats (`lib/default.nix`),
  so a second attempt finds no key to refuse.
- Not verified: the steps after `writeKey` in `test:iso`. The keys of the boot (#161) never
  ran there, since this fault stopped each run before them.
- The test's format makes the folder 0750, not the 0755 of `install -D`: gosec refuses 0755
  (G301), and both are wider than 0700.

## Way back

Revert the commit; a host with a bulk disk stops again after the erase.

## Independent critique

- Level: full, because `installer/` is a critical part of `claude_docs/overview.md`.

The mutation trial above is the only subagent of this run: 71786 tokens, 2 minutes. The
critics of `/revisiona` attack the code next.

## Sources

Read on 2026-12-22.

- Go 1.27.5, `src/os/path.go`, in the toolchain of `mise.lock`.
- age v1.4.0, `cmd/age-keygen/keygen.go`, by `gh api`.
- disko and nixpkgs of `flake.lock`, by `nix flake archive --dry-run`.
- monadOS runs 50842879079, 50923714297 and 50929463946, and issue #157, by `gh` 2.107.0.
- golangci-lint 2.16.0, of `../tools/checks/mise.toml`.
