<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secure boot, 2026-12-21

- Skill: /implementa
- Commit read: `de6fc76`, the branch `worktree-secure-boot-spec`, in
  `.claude/worktrees/secure-boot-spec`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-changes-4.md`, findings 1 to 19, with the user's
  answer on 3 (ADR 0048). Level: full, as the review; `/revisiona` next, the second
  review of the change.

## Points

Each done, each a two-way door: no machine runs monadOS, the firmware untouched.

| # | Done | Proof |
| --- | --- | --- |
| 1 | `inheritPath = false`, `diffutils` added | `test-seal` fails with a tool left out |
| 2 | keys made where each test runs; `test-keys.nix` gone | `test-seal` makes them in its build, the VM test in its installer |
| 3 | no `--disable-cli`, no marking, no `subEntryOptions` | `test:slice` starts an older version through the submenu |
| 4 | no `search` in `early.cfg` | nix-unit; `test:slice`, a clone ESP first |
| 5 | the stamp holds the seal's path and both keys | `test-seal`, another seal |
| 6 | `monados/newest`, signed, read by `boot.cfg` | `test-seal`, four versions; `test:slice`, the newest slot |
| 7 | `kernels/` restored from the store | `test-seal`, changed files, a stray file |
| 8 | `find` listed to a file; `commit` checks the menu's files | `test-seal`, an unsigned kernel, an unsigned initrd |
| 9 | one entry on the ESP's PARTUUID; inactive ones seen | `test:slice`, a stale entry |
| 10 | the template's trap and exit codes | shellcheck; the usage |
| 11 | assertion and row | nix-unit |
| 12 | GRUB's errors fail a start from the menu | `test:slice` |
| 13 | the branch and its test gone | Go |
| 14 | "Windows" only without lockdown | nix-unit |
| 15 | assertion on `mirroredBoots` | nix-unit |
| 16 | `boot.md` | read |
| 17 | `entry` only with `canTouchEfiVariables` | `test-seal` runs the seal whole |
| 18 | no keys without the boot slice | Go |
| 19 | the timeout in `parameters` | `test-seal` |

- Finding 4, narrowed: `search` opens files through the verifiers
  (`kern/verifiers.c:12-15`), so only an ESP signed by the same key misleads it, as a
  clone; the VM test's foreign ESP is one.
- Found by the trials, fixed: the seal left gpg-agent and scdaemon running after its
  steps, a shutdown waited 90 s; `cmp` missing read as "different"; GnuPG's sockets
  stopped `cp -r` of the keys; the driver's shared folder refuses files of mode 0400, so
  the keys travel as a tar.
- Each new test failed on its revert in scratch: 13 of `test-seal`, 4 of nix-unit, 2 of
  Go; of the VM test, trials of the newest slot and of `search` failed on theirs.
- The boot benchmark gets persistence, `/persist` in memory, as the assertion asks.
- To decide: the budget of `boot.md`. Answer: 1100 words. Proposal, in the bar of
  `/implementa`: "A program that starts a helper, as an agent or a daemon, stops it at
  every exit, whatever it ran." Answer: added.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | a changed initrd kept | killed by `test-seal` |
| M2 | `commit` skips sbctl's check | survived; now killed by `test-seal`, a kernel GnuPG signed |
| M3 | the newest slot renewed | killed by `test-seal` |
| M4 | `db.pem` out of the stamp | survived; now killed by `test-seal`, new keys |
| M5 | `boot.cfg` tries `a` first | survived; rejected, `test:slice` fails on it (trial) |
| M6 | a failed key of GnuPG ignored | survived; now killed by the Go test |

## Surface

- Workstation: the seal now writes `monados/newest` and deletes other entries named
  `monadOS`; GRUB's command line and editor come back, with Secure Boot on and off
  (ADR 0048); the rest as the last report.

## Rollout

- As `2026-12-21-implementation-secure-boot.md`.

## Checks

- Fast checks: exit 0. Unit tests: exit 0, nix-unit 113/113, Go and `test-seal`
  passed. The drivers of `test-slice` build.
- Only CI: the whole boot test, `test:host`, `test:iso`, `bench:boot`, the ISO's size.

## Verified

- Trials, capped at 150 seconds, of the boot test: installed with Secure Boot on and
  off, a stale entry, a cut to slot `a`, the newest slot `b`, an older version.
- Not verified: the whole VM test, a real firmware, `grub-reboot` with Secure Boot on.

## Way back

- Revert the commit; ADR 0047 comes back with it.

## Independent critique

- Level: full, because the review is at the full level. The critics of `/revisiona`
  read it next.
- Mutation trial: general-purpose. Count: 6 mutants: 2 killed, 4 survived: 3 accepted,
  1 rejected. Cost: 80,914 tokens, 4 minutes.

### Brief

You run a mutation trial on an uncommitted change of the monadOS repo (a NixOS flake).
Goal: find out whether the change's unit tests catch small faults in it. Change nothing in
the working tree. Read first: `CLAUDE.md` of the worktree, then the change: its diff
against `HEAD` for `monados/modules`, `monados/installer` and `monados/core`, and whole
`seal.sh`, `seal.nix`, `seal-test.nix`, `tests.nix`, `loader.nix`, `options.nix` and
`grub/*.cfg`. Rules, kept by words: no WebFetch; never write in the checkout or its
worktrees; never run git that writes; never run a test in a virtual machine; no step
longer than a few minutes. Steps: 1. a scratch copy of `monados`, one per mutant; 2. four
to six small faults of your own choosing in the code this diff changed (not in tests or
docs), spread over the seal (restoring from the store, the checks of `commit`, the newest
slot, the stamp, the entry), the GRUB files and loader, and the installer's Go step; each
mutant must still build, shellcheck included; 3. apply each fault with absolute paths
from outside the scratch folder; 4. on each mutant run nix-unit on `lib.tests`, the build
of `test-seal`, and the Go tests of `internal/installation`, first on the unmutated base;
5. return the file and line, the fault, and the test that failed with its message, or
"survived", with the test or job that could kill it. At most 300 words.

### Reply

Base run: before any fault, all three suites passed on the unmutated copy (nix-unit
113/113, `test-seal` built, Go `ok`). Every mutant's seal rebuilt, so shellcheck passed
on each one.

| # | File:line | Fault | Result |
| --- | --- | --- | --- |
| 1 | `modules/boot/seal.sh:177` | restore: when cmp finds a difference it does `return 0` and never copies from the store | killed by test-seal: "files signed a changed initrd instead of the store's" |
| 2 | `modules/boot/seal.sh:210` | commit: `*-bzImage` became `*-bzimage`, so the sbctl check of kernels never runs | survived: could be killed by a new test-seal case with a kernel that GnuPG signed but sbctl did not; commit must refuse it. "refused" and "unsigned" only remove GnuPG signatures |
| 3 | `modules/boot/seal.sh:253` | newest slot: `renewed_slot` tests `== b`, so it overwrites the newest slot | killed by test-seal: "after four versions the slots hold 1 4 , not the last two" |
| 4 | `modules/boot/seal.sh:314` | stamp: `db.pem` dropped from the hash of the keys | survived: could be killed by a new test-seal case that seals image, swaps the sbctl keys, runs image again, then checks the image with sbverify against the new `db.pem` |
| 5 | `modules/boot/grub/boot.cfg:11` | GRUB: `"xb"` became `"xa"`, so the dispatcher tries the older slot first | survived: test-seal copies boot.cfg's slot order into its own `started` instead of running GRUB. Could be killed by the VM test `test:slice` (`newest_first` in `vm-test/steps.py`) |
| 6 | `installer/program/internal/installation/install.go:299-303` | the error of `gpg --quick-gen-key` is thrown away (`_ =`, the `return keyErr` removed) | survived: could be killed by a new Go test that sets `fake.failing` to the gpg key generation and expects Install to fail and `nixos-install` not to run. The table in TestInstallTouchesNoDiskWhenSomethingIsWrong only fails steps before `/format` |

All three mutants that survived were rebuilt and passed every test. Mutants 1 and 3 both
failed only in test-seal, with nix-unit and Go still passing.

The working tree was not touched. Mutants are in
`/home/andreaaazo/.claude/jobs/85673138/tmp/mutation2/m1..m6`, logs in
`/home/andreaaazo/.claude/jobs/85673138/tmp/logs/`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M2 | Accepted | the new case fails on it: "commit signed a menu that names a kernel sbctl has not signed" | work |
| M4 | Accepted | new sbctl keys at the same path fail it; keys elsewhere change the stamp by their path | work |
| M5 | Rejected | the trial of `newest_first` with `"xnever"` failed: "first from a slot started, not second" | none |
| M6 | Accepted | the new Go test fails on it: "Install() did not fail" | work |

## Sources

All read on 2026-12-21: GRUB 2.14 (`kern/verifiers.c`, `commands/search.c`,
`normal/auth.c`, `pgp.c`), efibootmgr 18 (`efibootmgr.c`), nixpkgs `23bf3288`
(`grub.nix`, `trivial-builders/default.nix`, the test driver), sbctl 0.18.
