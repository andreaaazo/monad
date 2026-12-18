<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0003. The installer writes its log into the folder of the persistence slice, and creates no folder that the slice persists

- Status: Superseded by 0009
- Date: 2026-12-18
- Area: `installer/program`
- Decided by: user

## Context

- CI is red on #79 since 2026-12-17. golangci-lint 2.16.0 brings gosec v2.30.0, which
  reads a named constant as a mode. G301 then refuses `os.MkdirAll(..., publicFolder)`,
  0o755, in `keepLog` (`installer/program/internal/installation/install.go:227`).
  Postmortem: `claude_docs/reports/incidents/2026-12-18-ci-red-on-pr-79.md`. The user
  first chose `privateFolder`, 0o700, there.
- The review found that `privateFolder` rests on two false premises, verified on the
  pinned sources (`claude_docs/reports/reviews/2026-12-18-changes.md`):
  - On a real installation the folders already exist when `keepLog` runs.
    `installSystem` comes first (`installation.go:109,111`). `nixos-install` runs
    `nixos-enter` (`nixos-install.sh:314`), which runs the activation of the installed
    system in its chroot (`nixos-enter.sh:104`). In it, impermanence's
    `createPersistentStorageDirs` creates `/persist/var` and `/persist/var/log` at the
    mode the persistence slice declares, "0755" (evaluated on `vader`). `os.MkdirAll`
    leaves an existing folder as it is.
  - Impermanence copies the mode of each folder it persists, and of their parents, onto
    the folder of the root it mirrors, at every activation (`create-directories.bash`,
    `chmod --reference`; reproduced). A `/persist/var` at 0o700 would make `/var` 0o700
    after each switch.

## Drivers

1. One owner of the mode of a persisted folder (principle 9): the persistence slice
   declares it and impermanence applies it.
2. No silent fallback (principle 11): a folder that should exist and does not is an error.
3. The checks stay strict, with no exception (principles 11 and 7).
4. It lands on `main` without the branch of the bot (principle 14).

## Options

| Option | 1. One owner | 2. No fallback | 3. Strict | 4. Lands alone |
| --- | --- | --- | --- | --- |
| Status quo: `publicFolder` | a second owner, which agrees today (verified) | creates a missing folder (read) | red with 2.16.0 (reproduced) | no: it is the red |
| A: `privateFolder` | a second owner, which disagrees and would break `/var` (reproduced) | as the status quo | 0 issues with 2.15.0 and 2.16.0 (reproduced) | yes |
| B: `publicFolder` with `//nolint:gosec` and its reason | a second owner, which agrees (verified) | as the status quo | one more exception | no: nolintlint fails it with 2.15.0 (reproduced) |
| E: no `os.MkdirAll` in `keepLog` | the slice alone (verified) | a missing folder fails the step (read) | 0 issues with 2.15.0 and 2.16.0 (reproduced) | yes |

## Decision

- Chosen: E (the user decided, 2026-12-18). `keepLog` writes the log into
  `${monad.persistence.root}/var/log`, which the activation run by `nixos-install`
  creates, and fails the step when that folder is missing. The installer creates no folder
  under the persistence root for the log.
- Why it wins: it is the only option that wins on all four drivers. It costs reliance on
  a step it does not run itself, the activation inside `nixos-install`. That is accepted
  because the installer always runs it (no `--no-bootloader` in `installSystem`), and
  `test:iso` sees it fail.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 3, 4 | G301 at `install.go:227:18`, run 50187145691 | gosec dropped G301 for constants |
| A | 1 | `create-directories.bash` copies 0o700 onto `/var` (reproduced); on a real installation it creates nothing | nothing created the folders before `keepLog`, and the root mirrored nothing |
| B | 3, 4 | nolintlint `allow-unused: false` with 2.15.0 (reproduced) | the activation in `nixos-install` stopped creating the folders |
| G301 off in `tools/checks/config/go/golangci.yml` | 3 | the rule would be gone for every Go module | G301 gave false alarms |
| golangci-lint held at 2.15.0 | 4, principle 15 | every later release held | 2.16.0 were broken |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The activation stops creating the folder: an update of impermanence, or `system.nixos-init.enable`, which runs no activation script (`claude_docs/code/modules/persistence.md`) | the step "keep the log" fails and names the path | `test:iso` in monadOS after each merge: the installation must end; `stable` does not move to a red commit |
| After that failure a person runs the installer again, and it formats again | the installer asks for the word `erase` before it formats | none: a hope |
| The fake `nixos-install` of the unit tests stops matching the real activation | it creates only what the activation creates | `test:iso` |

## Confirmation

- A unit test fails the step "keep the log" when the folder is missing, so an
  `os.MkdirAll` put back turns it red. And `test:iso` installs from the real ISO.

## Critique

- `claude_docs/reports/reviews/2026-12-18-changes.md`. The strongest objection to E: if
  the activation ever stopped creating the folder, the installation would fail at its
  last step, after the system is installed, and the person might run the installer again
  and erase the disks again (the first critic). Accepted as a risk above, with
  `test:iso` as its proof before any release.

## Consequences

- The mode of `/persist/var` and `/persist/var/log` has one owner, the persistence slice.
- G301 has nothing to read in `keepLog`, so the fix passes golangci-lint 2.15.0 and
  2.16.0. It goes to `main` alone, and Renovate rebases #79.

## Revisit when

- The hosts turn on `system.nixos-init.enable`, or impermanence stops creating its
  directories in an activation script.
