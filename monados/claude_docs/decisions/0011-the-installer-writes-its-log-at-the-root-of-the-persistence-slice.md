<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0011. The installer writes its log at the root of the persistence slice, and creates no folder for it

- Status: Accepted
- Supersedes: 0009
- Date: 2026-12-18
- Area: `installer/program`
- Decided by: user

## Context

- ADR 0009 chose F (the user decided): "keep the log" creates `/persist/var/log` and its
  parent, when they are missing, with the modes `plan.nix` reads from
  `environment.persistence`. ADR 0003 (E, the user decided) had chosen to create nothing,
  and 0009 superseded it.
- `claude_docs/reports/reviews/2026-12-18-changes-4.md` found the cost of F larger than
  0009 weighed. `plan.nix` re-derives the order in which impermanence `fa627f4c8b8e`
  creates its folders, and reads its internal `defaultPerms`.
  - It reads only `directories`, but impermanence also creates the parents of kept files
    and of homes, before every entry. A file kept in `/var/log/x/y` makes
    `/persist/var/log` at 0755 while the plan gives 0750 (reproduced).
  - Its test on a host compares the plan with the same fields it reads. No fast check
    evaluates it on `vader`, and `test:iso` asserts no mode of `/var`.
- No ADR weighed a log outside the folders impermanence mirrors. The installer already
  keeps two things at that root: `/persist/passwords` and the repository `/persist/monad`.

## Drivers

1. The write of the log holds after the update of impermanence that the project waits
   for (`../README.md`, #223 and #334). A failure after the erase is the worst failure
   the installer has.
2. One owner of each mode (principle 9). The installer reads nothing internal to a
   dependency (principles 1 and 8).
3. The checks stay strict, with no exception (principles 11 and 7).
4. It lands on `main` without the branch of the bot (principle 14).
5. No silent fallback (principle 11).

## Options

| Option | 1. Holds after the fix | 2. One owner | 3. Strict | 4. Lands alone | 5. No fallback |
| --- | --- | --- | --- | --- | --- |
| Status quo: F (ADR 0009) | yes: it creates the folder (inferred) | no: it re-derives the order of impermanence and misses files and homes (reproduced) | yes (reproduced) | yes | creates a missing folder |
| F, corrected | yes (inferred) | no: more refusals, a check on each host, a check of `/var` in `test:iso`, still a copy of the order | yes | yes | creates a missing folder |
| G: `${monad.persistence.root}/installer.log` | yes: `/persist` is the subvolume `@persist`, mounted by disko before `nixos-install` (`modules/disks/layout.nix:219-220`) | yes: it reads only `monad.persistence.root` | yes: no folder, so no mode for gosec to read (inferred) | yes | yes: it creates no folder, and a missing folder of the log fails the step. The root itself is made by "write the password" when it is missing (an open point of `installer.md`) |
| H: impermanence's own script, run in the target through `nixos-enter` | no: its name is internal, and the fix moves it from an activation script to a service | yes | yes | yes | creates the folders; its `chown` still fails in the chroot |

## Decision

- Chosen: G (the user decided, 2026-12-18).
  - `plan.nix` gives `log = "${root}/installer.log"`, and no mode.
  - `keepLog` writes the file there at 0o600, and creates no folder.
- Why it wins: it is the only option that is "yes" on every driver. H ties on 2, 3 and 4,
  and loses on 1 and 5; E, rejected on 1, ties on the others (ADRs 0003 and 0009).
  Its cost is where a person finds the log after the boot: `/persist/installer.log`,
  not `/var/log`. It is accepted because the installer already keeps its other files at
  that root.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| F (ADR 0009) | 2 | `changes-4`, finding of the files: the plan returns 0750 while impermanence creates 0755 (reproduced) | impermanence exposed the modes it gives the folders it creates |
| F, corrected | 2 | it still copies the internal order of `allDirs` (`nixos.nix:446-454` of `fa627f4c8b8e`) | the same |
| H | 1 and 5 | `system.activationScripts = lib.mkIf (!useSystemdActivation)` at both heads; it creates the folders | impermanence offered a supported command that creates its folders |
| E (ADR 0003) | 1 | the activation in the chroot no longer creates the folders after the fix: `system.activationScripts = lib.mkIf (!useSystemdActivation)` at both heads | impermanence kept creating its folders in the chroot |
| A: `privateFolder` | 2 | `create-directories.bash` copies 0o700 onto `/var` (reproduced) | nothing persisted `/var` |
| B: `publicFolder` with `//nolint:gosec` | 2, 3, 4 | nolintlint `allow-unused: false` refuses it with 2.15.0 (reproduced) | the configuration could not give the mode |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `/persist` is not mounted when the log is written | disko mounts it at "format", before "install the system" | `test:iso` reads the log at `/persist/installer.log` |
| Someone other than `root` reads the log | written at 0o600, owned by `root` | `test:iso` expects `root 600` |
| The first boot of a new installation finds no `/persist/var/log` or `/persist/var/lib/nixos` for the binds of its initrd, which have no `mkdir` | systemd creates the missing source of a bind, at 0755, before it mounts it, with the pinned impermanence and with #334; #223 also creates both before, in `create-needed-for-boot-dirs` | `src/core/mount.c:1237-1239` of systemd 262.2, the one of the initrd of `vader`; reproduced with systemd 259, not seen in a boot at 262.2. `test:iso` shows that `/var/log` is the folder of `/persist` (`bound`) |

## Confirmation

- A unit test of `keepLog`: the log lands at the root with mode 0o600, and no folder is
  created. A missing folder of the log fails the step.
- `test:iso` reads `/persist/installer.log` as `root 600`, and checks that `/var/log` is
  the folder of `/persist` (`bound`).

## Critique

- `claude_docs/reports/reviews/2026-12-18-changes-4.md`. G is the runner-up of the first
  critic. Its strongest objection, from that critic: the log leaves `/var/log`, so the
  check of `test:iso`, the doc and the habit of a person change. Accepted as its cost,
  above. `claude_docs/reports/reviews/2026-12-18-implementation-changes-4.md` writes it,
  and `/revisiona` reads it next.
- `claude_docs/reports/reviews/2026-12-18-changes-5.md`. Its strongest findings, from
  both critics: driver 5 claimed that a missing root fails the step, which "write the
  password" makes impossible; and `test:iso` had lost its proof that `/var/log` is bound
  from `/persist`. Both fixed by
  `claude_docs/reports/reviews/2026-12-18-implementation-changes-5.md`.
- `claude_docs/reports/reviews/2026-12-18-changes-6.md`. Its strongest finding, from the
  second critic: the reliance of the first boot on the activation in the chroot, which
  #334 turns off, is not written in the steps of the update of impermanence. Fixed by
  `claude_docs/reports/reviews/2026-12-18-implementation-changes-6.md`.
- `claude_docs/reports/reviews/2026-12-18-changes-7.md`. Its strongest objection, from
  the second critic: E would hold too once something creates the folders before the
  first boot. Withdrawn: the creators upstream offers run at boot, not while the installer
  runs. Its findings on this ADR are fixed by
  `claude_docs/reports/reviews/2026-12-18-implementation-changes-7.md`.
- `claude_docs/reports/reviews/2026-12-18-changes-8.md`. Its strongest finding, from the
  first critic: systemd creates the missing source of a bind (`src/core/mount.c` of
  262.2), so the third risk and "Revisit when" rested on a wrong premise, and so did the
  finding of `changes-6`. G still wins: it writes before any boot. Fixed by
  `claude_docs/reports/reviews/2026-12-18-implementation-changes-8.md`.
- `claude_docs/reports/reviews/2026-12-19-changes.md`. Its strongest finding on this ADR,
  from both critics: the row of E said that no activation runs in the chroot after the
  fix, while only the scripts of impermanence stop. Corrected there, with the third risk
  and the cell of G on driver 5. No finding against G.

## Consequences

- The installer reads nothing of impermanence. Against `19019f8`, the log leaves
  `/persist/var/log` for the root of the slice, and "keep the log" no longer creates a
  folder.
- After the boot the log is `/persist/installer.log`. The log of the ISO stays
  `/var/log/installer.log` on the ISO, and is lost when the machine turns off.

## Revisit when

- No known event. The update of impermanence (#223, #334) is none: the log needs only
  `/persist` mounted, and systemd creates the folders of the first boot.
