<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0009. The installer creates the folder of its log, when it is missing, with the modes the configuration gives it

- Status: Superseded by 0011
- Supersedes: 0003
- Date: 2026-12-18
- Area: `installer/program`
- Decided by: user

## Context

- ADR 0003 chose E: `keepLog` writes its log into `/persist/var/log` and creates no
  folder, relying on the activation that `nixos-install` runs in its chroot. The review
  `claude_docs/reports/reviews/2026-12-18-changes-2.md` found two facts it missed.
- Today the folder exists only as a by-product:
  - The script that `createPersistentStorageDirs` runs on `vader` keeps going past a
    failed call (`trap "_status=1" ERR`).
  - Each call runs `create-directories.bash`, with `errexit`, of impermanence
    `fa627f4c8b8e`. It runs `mkdir --mode` before a `chown` that fails in the chroot,
    where no account exists yet: `/mnt/etc` holds only `NIXOS` and `mtab`
    (`nixos-install.sh:302-311`, nixpkgs `23bf3288d87f`). Reproduced for the script,
    inferred for the chroot.
- `../README.md` puts the userborn fix of impermanence first among its priorities: #223,
  head `32b1094d`, and #334, head `4234f8d0`, both open. Both turn that activation script
  off when userborn is on, as it is on `vader`, and create the folders in a systemd
  service at boot. No service runs in the chroot, so with E every installation would fail
  at its last step, after the erase (verified on both heads).

## Drivers

1. It holds after the update of impermanence that the project waits for (`../README.md`).
   A failure after the erase is the worst failure the installer has.
2. One owner of the mode of a persisted folder (principle 9): a derived value, never a
   copy.
3. The checks stay strict, with no exception (principles 11 and 7).
4. It lands on `main` without the branch of the bot (principle 14).
5. No silent fallback (principle 11).

## Options

| Option | 1. Holds after the fix | 2. One owner | 3. Strict | 4. Lands alone | 5. No fallback |
| --- | --- | --- | --- | --- | --- |
| E (ADR 0003) | no: nothing creates the folder in the chroot (verified on both heads) | yes | yes | yes | yes: a missing folder fails the step |
| E with a test at evaluation | no, but the update turns red before the merge (inferred) | yes | yes | yes | yes |
| A: `privateFolder` | yes | no, and `/var` would become 0o700 (reproduced) | yes | yes | creates a missing folder |
| B: `publicFolder` with `//nolint:gosec`, in #79 | yes | no: 0755 copied | one more exception | no | creates a missing folder |
| F: the modes read by the plan from the configuration | yes: the folder exists before the first boot (inferred) | yes: derived | yes: 0 issues with 2.15.0 and 2.16.0, since gosec cannot read a field (reproduced by both critics) | yes | creates a missing folder, with the mode the configuration states |

## Decision

- Chosen: F (the user decided, 2026-12-18).
  - `plan.nix` gives the modes impermanence gives the folder of the log and its parent
    under `monad.persistence.root`. For the folder, the `mode` of its entry in
    `environment.persistence`. For the parent, the `defaultPerms.mode` of that entry,
    which every entry inside `/var` must share: impermanence makes the parent with the
    first of them. The plan refuses any other configuration, and an entry inside
    `/var/log`. Both are "0755" on `vader`.
  - `keepLog` creates each missing folder with its own mode, then writes the log; the
    installer refuses a plan with no mode.
- Why it wins: it is the only option that holds after the awaited fix and still keeps one
  owner, strict checks and a lone landing. It loses on driver 5: a missing folder is
  created instead of failing. That is accepted: the folder is the installer's own
  destination, created with the mode the configuration states, not with an invented
  default; and after the awaited fix it is missing at install time by design.
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| E | 1 | `system.activationScripts = lib.mkIf (!useSystemdActivation)` at the heads of #223 and #334, with userborn on `vader` | impermanence kept creating the folders in the activation under userborn |
| E with a test at evaluation | 1 | the test turns red on the update, and the installer must change then | the fix were not a priority of the project |
| A | 2 | `create-directories.bash` copies 0o700 onto `/var` (reproduced) | nothing persisted `/var` |
| B | 2, 3, 4 | nolintlint `allow-unused: false` refuses it with 2.15.0 (reproduced) | the configuration could not give the mode |
| One `os.MkdirAll` with the mode of the folder | 2 | it gives the parents the mode of the folder; a folder of another mode would put that mode on `/persist/var`, and so on `/var` | the folder and its parents always had one mode |
| The mode owned by `monad.persistence`, read by the plan | 2 | the parents take the internal `defaultPerms` of impermanence, which the slice owns only by setting an internal option (principle 8): one more setting, and still a second source | impermanence exposed the mode of the parents |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The plan reads options of impermanence, which an update can rename; `defaultPerms` is internal | the evaluation of the plan fails at "check the host", before the erase | a unit test that evaluates the plan of a host |
| A mode in the plan differs from the one impermanence applies | the plan refuses each configuration where they could differ: no entry of `/var/log`, an entry inside it, entries inside `/var` without one `defaultPerms.mode` | a unit test that compares them on a host, and three refusal tests by message |
| A key of the plan missing or renamed on one side, read as mode 0 | the installer refuses a mode 0 at "check the host" | a unit test for each key |
| The folder already exists with another mode | "keep the log" leaves it as it is, and impermanence then sets its own mode | a unit test of `keepLog` with the folder already there |
| A mode of the entry is symbolic, or has a special bit that `os.Mkdir` would drop | the plan refuses any mode but three octal digits, at "check the host", before the erase | two unit tests of the plan, by their message |

## Confirmation

- A unit test of `keepLog`: with no folder, it creates the folder and its parents with
  the modes of the plan; with a folder, it leaves its mode alone.
- A unit test of the plan: its modes are those of the entry of `/var/log`; it refuses
  each configuration where impermanence would give others.
- A unit test of the installer: a plan with no mode stops at "check the host".
- `test:iso` installs from the real ISO.

## Critique

- `claude_docs/reports/reviews/2026-12-18-changes-2.md`. Both critics proposed F as the
  runner-up to E. Its strongest objection, from the first critic: it is a fallback, and
  the plan reads `environment.persistence`, an option of impermanence, since
  `monad.persistence` exposes no mode (principle 1). Accepted as the cost of driver 5,
  and as the first risk above. F was not yet written as code: `/revisiona` reads it next.
- `claude_docs/reports/reviews/2026-12-18-changes-3.md`. Its strongest finding, from
  both critics: impermanence gives the parent the `defaultPerms` of the first entry
  inside `/var`, not of `/var/log`. The decision now says so, and the plan refuses a
  configuration where the two differ.

## Consequences

- The installer reads the modes of the persistence slice from the configuration, and
  writes them only where nothing exists yet.
- Moving to the userborn fix of impermanence needs no change to the installer.

## Revisit when

- impermanence exposes the mode of the parents, so that `monad.persistence` can own the
  modes of its folders; or it renames `mode` or `defaultPerms`, or changes the order in
  which it makes them.
