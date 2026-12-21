<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secure boot, 2026-12-21

- Skill: /implementa
- Commit read: `5114ce7` on `origin/main` (`5889c7f`), in the worktree
  `.claude/worktrees/secure-boot-spec`, rebuilt there from a copy of the user's checkout.

## Agreed

- `claude_docs/reports/designs/2026-12-20-secure-boot-3.md`, increment 1. Level: full, as
  the design: the firmware's keys are a one-way door; `/revisiona` next.

## Points

- Done, each a two-way door (no machine runs monadOS; the firmware waits for increment 2):
  - `monad.boot.keys`, read-only, under the persistence root;
  - the seal, `grub/`, the loader's hooks: `efiSupport = false`, the menu's signature
    deleted first, the seal run on `$1/boot.json`, the version NixOS makes the default,
    not the profile's (`install-grub.pl:19,567`); the slice refuses `boot.initrd.secrets`;
  - the installer's step "make the keys of the boot", the plan's `keys`, sbctl and GnuPG
    on the ISO; `core/vm.nix` makes throwaway keys once, whole or not at all;
  - `test-seal`, nix-unit, Go tests, `modules/boot/vm-test`; docs `boot.md`,
    `installer.md`, `core.md`, `tests.md`, `docs/options.md`; ADR 0045, ADR 0047.
- Found by trials of the VM test in scratch, fixed:
  - the license header of `early.cfg`: the core parser printed ``Unknown command `#'``
    three times; moved to `early.cfg.license`;
  - `--disable-cli` refuses entries without `--unrestricted` (`normal/auth.c:243`): the
    slot started nothing (`access denied`);
  - GRUB restores `config_directory` before an entry runs (`normal/main.c:189-196`): the
    slot read `/monados/kernel`; it keeps `$slot`.
- To decide: rollback from the menu with `--disable-cli`, since NixOS writes submenus
  and specialisations without the mark. Recommendation: the seal marks them. Answer: the
  seal marks them (ADR 0047); specialisations, found after the answer, follow the rule.
- Proposal, in the bar of `/progetta`: "A file the design writes for a program to read
  is tried in that program, as the design writes it, to the end of the path it serves: a
  menu until its entry starts." Answer: added.
- Each new unit test failed on its revert in scratch: nix-unit, each with its message;
  `test-seal` on `commit` before `files`, unsigned kernels, no marking, no refusal; Go on
  the step left out, `default` for `rsa4096`, a key remade.
- Only CI: `test:slice`, whose red names the case: "Secure Boot on, cut with the menu
  written: second from the menu started, not first from a slot". Its trials with Secure
  Boot on passed: the installed version, a cut after the menu, an older version.

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | `older_slot` with `-nt` | survived; now killed by `test-seal`, three versions |
| M2 | the menu signed by `files` | killed by `test-seal` |
| M3 | `boot.cfg`, `=` for `!=` | survived; rejected, `test:slice` sees it |
| M4 | `keys` not read-only | survived; now killed by nix-unit |
| M5 | a second run leaves before the export | survived; now killed by the Go test |
| M6 | `pubring.gpg` for `pubring.kbx` | killed by the Go test |

## Surface

- Workstation:
  - private keys under `/persist/keys/sbctl`, root only, no passphrase: to sign at each
    rebuild; who is root signs a boot, and the disk's encryption covers them at rest;
    the Go test holds 0700;
  - the seal runs as root at each rebuild and stops gpg-agent; it writes the entry
    `monadOS`;
  - GRUB trusts our GnuPG key; its console and editing are gone, so a repair starts
    from the ISO; `test:slice` holds both.
- ISO: sbctl and GnuPG. Test VMs: throwaway keys in the user's cache.

## Rollout

- The Sunday release; no machine runs monadOS. On a machine after its rebuild:
  `efibootmgr` shows `monadOS`; `gpg --homedir /persist/keys/sbctl/gnupg --verify
  /boot/grub/grub.cfg.sig`; `sbverify --cert /persist/keys/sbctl/keys/db/db.pem
  /boot/EFI/monados/grubx64.efi` (both run in `test-seal`).
- Signal to roll back: a start from "monadOS, the last version signed whole" after a
  finished rebuild, or an error of GRUB.

## Checks

- Fast checks: exit 0. Unit tests: exit 0, nix-unit 111/111, Go and `test-seal` passed.
  The drivers of `test-slice` build.
- Only CI: the whole boot test (about 20 starts), `test:host`, `test:iso`, and the ISO's
  size: new to it, sbctl (10 MiB) and the rest of GnuPG and sbsigntool (inferred), against
  80 MiB left.

## Verified

- Each source above on nixpkgs `23bf3288` and GRUB 2.14; the trials named.
- Not verified: the whole VM test, Secure Boot off in it, real hardware, `grub-reboot`
  with Secure Boot on, the ISO's size.

## Way back

- Revert the commit: the next rebuild installs NixOS's GRUB again; the files of the seal
  on the ESP and the entry `monadOS` stay, unused (inferred).

## Independent critique

- Level: full, because the design is at the full level. The critics of `/revisiona`
  read it next.
- Mutation trial: general-purpose. Count: 6 mutants: 2 killed, 4 survived: 3 accepted, 1
  rejected. Cost: 85,592 tokens, 8 minutes.

### Brief

You run a mutation trial on an uncommitted change of the monadOS repo (a NixOS flake).
Goal: find out whether the change's unit tests catch small faults in it. Change nothing in
the working tree. Read first: `CLAUDE.md` of the worktree, then the change: its diff
against `HEAD` for `monados/modules`, `monados/installer`, `monados/core`,
`monados/flake-modules` and `monados/scripts`, and each new file under
`monados/modules/boot/` whole. Rules, kept by words: no WebFetch; never write in the
checkout or its worktrees; never run git that writes; never run a test in a virtual
machine; no step longer than a few minutes. Steps: 1. a scratch copy of the worktree,
one per mutant; 2. four to six small faults of your own choosing in the code of the change
(not in tests or docs): a value changed, a condition inverted, an element left out, spread
over the seal, the GRUB files and loader, and the installer's Go step that makes the keys;
each mutant must still build; 3. apply each fault with absolute paths from outside the
scratch folder, where mise refuses an untrusted `mise.toml`; 4. on each mutant run
nix-unit on `lib.tests`, the build of `test-seal`, and the Go tests of
`internal/installation`, first on the unmutated base; 5. return the file and line, the
fault, and the test that failed with its message, or "survived", with the test or job
that could kill it. At most 300 words.

### Reply

Base run: all three suites pass on the unmutated copy. nix-unit passed 110 of 110,
test-seal built, and go test was ok. Every mutant built, including shellcheck of the seal.
Result: 2 of 6 mutants killed. The unit tests catch the cut-ordering and installer-order
faults. They miss slot rotation, GRUB file semantics, the read-only guard, and a branch of
the installer's re-run path.

| # | File:line | Fault | Result |
| --- | --- | --- | --- |
| 1 | `modules/boot/seal.sh:157` | `older_slot` uses `-nt` instead of `-ot`, so a new version overwrites the newer slot | Survived. test-seal and test:slice only ever seal two versions, so the comparison never runs. Kill it with a test-seal case that seals v1, v2 and v3, then checks v2's slot still holds v2. |
| 2 | `modules/boot/seal.sh:109` | Line removed that keeps `grub/grub.cfg` out of the `files` step, so the menu is signed before it is marked | Killed by test-seal: "version 2, cut after 1 steps: no signed set starts" |
| 3 | `modules/boot/grub/boot.cfg:5` | `!=` changed to `=`, so signatures are enforced with Secure Boot off and dropped under lockdown | Survived. No unit test reads `boot.cfg`. VM test `test:slice` should kill it: with Secure Boot off, its first cut expects the first version from the menu, and the mutant falls back to a slot instead. |
| 4 | `modules/boot/options.nix:17` | `readOnly = true` removed | Survived. Kill it with a nix-unit test: `evaluate { settings.monad.boot.keys = "/elsewhere"; }`, `expectedError.msg = "read-only"`. |
| 5 | `installer/.../install.go:303` | `} else if ringErr != nil {` changed to `} else {`, so a re-run with an existing key returns before the export and the gpgconf kill | Survived. No VM test does a re-run. Kill it by making `TestInstallKeepsTheKeyOfGnuPGOfAnEarlierRun` also require the `--export` and `gpgconf` runs. |
| 6 | `installer/.../install.go:296` | `pubring.kbx` changed to `pubring.gpg` | Killed by Go `TestInstallKeepsTheKeyOfGnuPGOfAnEarlierRun`: "a second run made another key of GnuPG" |

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted | the new case of `test-seal` fails on it: the slots hold v1 and v3 | work: rotation needs a third version |
| M3 | Rejected | `test:slice`, the cut that removes the signature, with Secure Boot on and off | none |
| M4 | Accepted | through `machine`, not `evaluate`, which reads no option: nix-unit fails on it | work |
| M5 | Accepted | the Go test of a second run fails on it: no export, no `gpgconf` | work |

## Sources

All read on 2026-12-20 and 2026-12-21: nixpkgs `23bf3288` (`install-grub.pl`, `grub.nix`,
`qemu-vm.nix`, the test driver); GRUB 2.14 from `grub2.src` (`pgp.c`, `normal/auth.c`,
`normal/main.c`, `normal/menu.c`, `commands/menuentry.c`, `loader/efi/linux.c`); disko
`a4a30114` (`make-disk-image.nix`); sbctl 0.18, GnuPG 2.4.9, virt-firmware 25.12, OVMFFull
`OVMF-202611`, QEMU 11.1.2 of the driver, Go 1.27.5.
