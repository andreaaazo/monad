<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secure boot, 2026-12-21

- Skill: /implementa
- Commit read: `cff1d30`, the branch `worktree-secure-boot-spec`, in
  `.claude/worktrees/secure-boot-spec`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-changes-5.md`, findings 1 to 9, "ready with
  fixes", with the user's answers on 1 to 4. Level: full, as the review; these are its
  fixes, so `/consegna` next.

## Points

Each done, each a two-way door: no machine runs monadOS, the firmware untouched.

| # | Done | Proof, failed on its revert |
| --- | --- | --- |
| 1 | `\|\| exit` after each `$(...)` that can `die`; each flag checks its value | `test-seal`: exits 1, 65, and 64 for each flag |
| 2 | each kernel signed again from the store at every rebuild | `test-seal`: a signed older kernel under a current name |
| 3 | `slot_holds` checks the kernel with `sbverify` | `test-seal`: new sbctl keys renew the first slot |
| 4 | the menu's `insmod` checked against `image-modules.nix`; `boot.md` says what the test sees | `test:slice`; trial: without `png`, "NixOS's menu loads modules the image lacks" |
| 5 | the Windows test reads the guard | nix-unit, on `= "xy"` |
| 6 | the assertion in `loader.nix`; `enable` names persistence and the one entry | nix-unit; `docs/options.md` |
| 7 | a serial in each slot's signed `parameters`, read by `boot.cfg`; no `newest` | `test-seal`: four versions, back to slot `a` or `b`; `test:slice` trial: slot `b` first |
| 8 | -1 for a null timeout | `test-seal` with a null timeout |
| 9 | `commit` checks every file `files` signs; `noglob`, `unset CDPATH`; a new GnuPG key | `test-seal`: an unsigned file outside `kernels/`, a new key |

- `image-modules.nix` holds the image's modules, so the seal and the VM test read one
  list.
- 12 reverts of `test-seal`, 1 of nix-unit failed with their messages; VM trials,
  capped at 150 seconds: `newest_first` starts slot `b`; without `png`, or with `-lt` in
  `boot.cfg`, the test fails.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | `--keys` checks one argument | survived; now killed by `test-seal`, each flag |
| M2 | `put_first` ties the serials | survived; now killed by `test-seal`, back to slot `b` |
| M3 | `slot_holds` without `sbverify` | killed by `test-seal` |
| M4 | `commit` checks no kernel with sbctl | killed by `test-seal` |
| M5 | `boot.cfg`, `-lt` for `-gt` | survived; rejected, `test:slice` fails on it (trial) |
| M6 | no persistence assertion | killed by nix-unit |

## Surface

- None new: the seal writes no `monados/newest`, and signs each kernel again at every
  rebuild, about 45 MiB written to the ESP.

## Rollout

- As `2026-12-21-implementation-secure-boot.md`.

## Checks

- Fast checks: exit 0. Unit tests: exit 0, nix-unit 113/113, Go and `test-seal`
  passed. The drivers of `test-slice` build.
- Only CI: the whole boot test, `test:host`, `test:iso`, `bench:boot`, the ISO's size.

## Verified

- On sources: `install-grub.pl:359,377,435`; GRUB's `test` and `load_env`, read and in
  the trials. Not verified: the whole VM test, real firmware.

## Way back

- Revert the commit; the slots fall back to the order `a`, then `b`.

## Independent critique

- Level: full, because the review is at the full level; its fixes take no new review.
- Mutation trial: general-purpose. Count: 6 mutants: 3 killed, 3 survived: 2 accepted,
  1 rejected. Cost: 98,074 tokens, 9 minutes.

### Brief

You run a mutation trial on an uncommitted change of the monadOS repo (a NixOS flake).
Goal: find out whether the change's unit tests catch small faults in it. Change nothing in
the working tree. Read first: `CLAUDE.md` of the worktree, then the change: its diff
against `HEAD` for `monados/modules`, and whole `seal.sh`, `seal.nix`, `seal-test.nix`,
`tests.nix`, `loader.nix`, `options.nix` and `grub/*.cfg`. Rules, kept by words: no
WebFetch; never write in the checkout or its worktrees; never run git that writes; never
run a test in a virtual machine; no step longer than a few minutes. Steps: 1. a scratch
copy of `monados`, one per mutant; 2. four to six small faults of your own choosing in
the code this diff changed (not in tests or docs), spread over the seal (the checks of
the flags, the serials of the slots, the renewal of a slot, re-signing kernels, the
checks of `commit`), the GRUB files and the loader; each mutant must still build,
shellcheck included; 3. apply each fault with absolute paths from outside the scratch
folder; 4. on each mutant run nix-unit on `lib.tests` and the build of `test-seal`, first
on the unmutated base; 5. return the file and line, the fault, and the test that failed
with its message, or "survived", with the test or job that could kill it. At most 300
words.

### Reply

The tests caught 3 of the 6 mutants. The other 3 survived, and they are real faults (2
confirmed by a test case, 1 by tracing the VM test).

**Base run:** on the unmutated copy, nix-unit passed 113/113 and `test-seal` built (exit
0).

| # | File:line | Fault | Result |
| --- | --- | --- | --- |
| 1 | `seal.sh:93` | `--keys` check weakened from `(($# >= 2))` to `(($# >= 1))` | Survived. Killer: `exits 64 --keys` in `seal-test.nix`. On the mutant it fails with "monad-boot-seal --keys exited 1, not 64"; on base it passes. Only `--esp` is tested today. |
| 2 | `seal.sh:286` | `put_first` gives the slot `slot_serial "${other}"` (the other slot's serial) instead of `next_serial`, so a rollback to slot b ties and slot a stays first | Survived. Killer: a `flip` case (seal v2, v3, v2, then a cut toward v3 after files, expect v2). On the mutant it fails with "v3 starts, not v2"; on base it passes. The `back` case only rolls back to slot a. The VM test `test:slice` (`newest_first`) would also catch it, by trace. |
| 3 | `seal.sh:232` | `slot_holds` lost `&& signed_pe "${folder}/kernel"` | Killed by `test-seal`: "new keys of sbctl left the first slot with a kernel of the old ones" |
| 4 | `seal.sh:216` | commit's kernel check matches `*-bzimage`, so no kernel is checked with sbverify | Killed by `test-seal`: "commit signed a menu that names a kernel sbctl has not signed" |
| 5 | `grub/boot.cfg:15` | `-gt` changed to `-lt`, so the older slot starts first | Survived. No unit test runs `boot.cfg`: `seal-test`'s `first_slot` copies its logic in bash. Only `test:slice` would kill it (`newest_first` with Secure Boot on: expects the second version from a slot), by trace. |
| 6 | `loader.nix:35-38` | the persistence assertion removed | Killed by nix-unit `boot.testRefusesAMachineWithoutPersistence`: the expected message does not match; only the users and disks assertions fire |

All mutants built, so shellcheck passed. Nothing in the worktree was changed. `git status`
now also lists an untracked `claude_docs/reports/reviews/2026-12-21-implementation-secure-boot-3.md`
that I did not create.

Everything is in `/home/andreaaazo/.claude/jobs/85673138/tmp/mutation3/`:
- the mutants are in `m1`–`m6`, with their logs in `m<N>.seal.log` and `m<N>.unit.log`;
- the copies with the two killing cases are in `k-base`, `k-m1` and `k-m2`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted | the loop over the four flags fails on it: "--keys exited 1, not 64" | work |
| M2 | Accepted | the case back to slot `b` fails on it: "v3 starts, not v2" | work |
| M5 | Rejected | the VM trial with `-lt`: "first from a slot started, not second from a slot" | none |

## Sources

All read on 2026-12-21: nixpkgs `23bf3288` (`install-grub.pl`, `grub.nix`), GRUB 2.14,
sbctl 0.18 (signing twice gives different bytes), sbsigntool 0.9.5 (`sbattach --remove`
fails on sbctl's signature).
