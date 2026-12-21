<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-secure-boot, 2026-12-20

- Skill: /revisiona
- Commit: a2a46b1, with `claude_docs/reports/designs/2026-12-20-secure-boot.md`

## Verdict

Not ready: finding 1 is blocking, and twelve are important. The plan would fail at the
last steps of an installation, after the erase, and its VM test does not prove R2, R12
or R15. Level: full, the level of the design (a one-way door in two critical parts).

## Findings

Both critics replied before this draft; the evidence of findings 1, 8 and 9 was run
before their replies.

1. Choice 2, `design:75-76`: the keys are copied into `/persist/var/lib/sbctl`, made only
   by the activation that `nixos-enter` runs with `|| true` (`nixos-enter.sh:104`), past
   a failed `chown`; impermanence #223 and #334 move it to a service at boot (ADR 0009,
   Context). ADR 0011 rejects option E for that reason. Fix: keep the keys at
   `${monad.persistence.root}/sbctl`, made by the installer at 0700 as `passwords`
   (`modules/users/account.nix:26`), and reach them at `/var/lib/sbctl` through a link of
   the boot slice. Blocking; verified. Me, critics A and B.
2. `design:73`: `create-keys --export` writes PK, KEK and db at the top of the folder,
   leaves the GUID behind, and landlock, set before the override, refuses a folder
   outside `/var/lib` (`create-keys.go:37-52`). Fix: a `--config` naming keydir and GUID
   in the kept folder (`main.go`, `config.go`). Important; reproduced. Critics A and B.
3. `design:89`: `enroll-keys` stops on immutable efivars, as the kept db and KEK are
   (`enroll-keys.go:317-321`, `util.go` `CheckImmutable`). Fix: the installer clears the
   flag on PK, KEK, db and dbx first, as sbctl's check asks. Important; verified. Critic B.
4. `design:124-125`: the backup is the factory keys, so R15 drops the Windows UEFI CA 2023
   and the revocations Windows Update added. Fix: before enrolling, `sbctl
   export-enrolled-keys` into the kept folder; R15 restores the factory keys, then those
   variables. Important; inferred. Critic A.
5. `design:89-92`: `--append --microsoft` appends Microsoft's certificates the firmware
   already holds (go-uefi `69fb7dba`, `AppendDatabase`). Fix: `--microsoft` only when KEK
   lacks Microsoft's KEK 2023; a reinstall starts from R15. Important; verified. Critics
   A and B.
6. `design:89`: a firmware that empties db and KEK on its way to Setup Mode loses the
   maker's certificates without a word. Fix: the installer reads db and KEK before
   enrolling; empty, it adds `--microsoft` and says what is lost. Important; inferred.
   Critic A.
7. `design:31,119,125,34`: `test:iso` starts one version (`steps.py:190-206`): no update,
   no older version, no restore, no repair (R2, R12, R15, R10). Fix: increment 3 adds
   those steps, R15 as the template restored by `virt-fw-vars`. Important; verified.
   Critics A and B, me for R10.
8. `design:140-144`: `OVMF_VARS.ms.fd` already holds Microsoft's KEK 2023 (`strings`), so
   no test fails when `--microsoft` or `--append` is dropped. Fix: a Go test of the exact
   arguments in each state; the VM asserts Debian's KEK, the template's maker, stays.
   Important; verified. Me, critic B.
9. `design:142`: `steps.py:76-78` starts QEMU without `smm=on` and the secure pflash that
   OVMFFull needs (`OVMF/package.nix:20`, `qemu-vm.nix:1344-1349`). Fix: name them in
   increment 3. Important; verified. Me; critic B, minor.
10. Choice 4: Limine looks only in `BootOrder` (`efi_boot_entry.c:46-104`); ADR 0026
    reads every `Boot####` and promises other names a boolean cannot carry. Fix: derive
    `windows` from `BootOrder` entries named exactly "Windows Boot Manager". Important;
    verified. Critic B.
11. Plan: the manual installation of `claude_docs/code/installer.md` stops, since
    `limine-install-ng` needs `/var/lib/sbctl` (`secure_boot.rs:13-19`). Fix: increment
    2 documents the step that makes the keys. Important; verified. Critic A.
12. Plan: `modules/boot/benchmark/machines.nix:69` turns the slice on with no `windows`,
    and `measures.py:33-34` names GRUB. Fix: increment 1 lists both. Important;
    inferred. Critic A, me.
13. Rollout: the run with Secure Boot adds about 27 minutes to CI
    (`claude_docs/code/installer.md`), not named (principle 14). Fix: one install with
    Secure Boot in place of a second one. Important; inferred. Me.
14. Choice 1: R9's "Firmware" entry becomes the key S, unsaid. Minor; verified. Me.
15. Choice 3 omits our certificate in db only, with the maker's PK kept. Minor;
    inferred, on no firmware. Critic A.

## Doors

- Increment 3 keeps its plan (ADR 0027), which lacks the backup of finding 4.

## Since the last review

None: the first review of this design.

## Checks

Not applicable: a design.

## Independent critique

- Level: full, because the design opens a one-way door in `modules/boot/` and
  `installer/`, critical parts of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two, A with the first half of the checklist and B
  with the second.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 123,679 tokens, 9 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 119,454 tokens, 9 minutes.

### Brief

Critic A:

```text
Find what is wrong. Each finding with evidence anyone can rerun.

The work: a design report of monadOS, reviewed before any code exists: /home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados/claude_docs/reports/designs/2026-12-20-secure-boot.md. Read it whole. It lives in a git worktree, not yet in the main checkout: read every file of the project from /home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados. With it, read: the spec it serves, `claude_docs/reports/specs/2026-12-19-secure-boot.md` (its requirements and non-goals join the bar); the ADRs it leans on, `claude_docs/decisions/0011-*`, `0024-*`, `0025-*`, `0026-*`, `0027-*`; and the code and the docs of every path its plan touches: `modules/boot/`, `modules/nix/cleanup.nix` and its tests, `modules/persistence/`, `roles/workstation.nix`, `contracts/host/`, `installer/iso/`, `installer/program/internal/`, `installer/vm-test/`, `core/vm.nix`, `tests/`, the benchmarks under `modules/*/benchmark/`, `scripts/release/publish`, and their docs under `claude_docs/code/`.

Sources at the pinned versions: nixpkgs from flake.lock, whose store path comes from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in monados/; Limine v12.11.3 (repo Limine-Bootloader/Limine) and sbctl 0.18 (repo Foxboron/sbctl), read with `gh api`.

Your sections of `.claude/skills/revisiona/checklist.md`: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update". Also read its "Scale of gravity", and `claude_docs/principles.md` whole, and `CLAUDE.md`. Give each finding its gravity by that scale, its file:line, and how sure it is (verified, reproduced, inferred).

For a design, also ask: is every option verified on its source, each one-way door given its plan, each non-goal sound, each goal with its measure, the plan complete and cut into increments that ship apart?

By words: no WebFetch, no long test, nothing written in any working tree under /home/andreaaazo/Dev/monad; read only. Keep your reply within 400 words, blocking and important findings first.
```

Critic B:

```text
Find what is wrong. Each finding with evidence anyone can rerun.

The work: a design report of monadOS, reviewed before any code exists: /home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados/claude_docs/reports/designs/2026-12-20-secure-boot.md. Read it whole. It lives in a git worktree, not yet in the main checkout: read every file of the project from /home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados. With it, read: the spec it serves, `claude_docs/reports/specs/2026-12-19-secure-boot.md` (its requirements and non-goals join the bar); the ADRs it leans on, `claude_docs/decisions/0024-*`, `0025-*`, `0026-*`, `0027-*`; and the code and the docs of every path its plan touches: `modules/boot/`, `modules/nix/`, `modules/persistence/`, `roles/workstation.nix`, `contracts/host/`, `installer/iso/`, `installer/program/internal/`, `installer/vm-test/`, `core/vm.nix`, `tests/`, the benchmarks under `modules/*/benchmark/`, `scripts/release/publish`, and their docs under `claude_docs/code/` and `claude_docs/topics/ci.md`.

Sources at the pinned versions: nixpkgs from flake.lock, whose store path comes from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in monados/; Limine v12.11.3 (repo Limine-Bootloader/Limine) and sbctl 0.18 (repo Foxboron/sbctl), read with `gh api`.

Your sections of `.claude/skills/revisiona/checklist.md`: "Services", "Security", "Dependencies and cost", "Tests". Also read its "Scale of gravity", and `claude_docs/principles.md` whole, and `CLAUDE.md`. Give each finding its gravity by that scale, its file:line, and how sure it is (verified, reproduced, inferred).

For a design, also ask: is every option verified on its source, each test at the lowest level that can catch its failure, and for each value the design writes, a test that fails when it is changed or dropped?

By words: no WebFetch, no long test, nothing written in any working tree under /home/andreaaazo/Dev/monad; read only. Keep your reply within 400 words, blocking and important findings first.
```

### Reply A

```text
- Given: the design `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados/claude_docs/reports/designs/2026-12-20-secure-boot.md`, its spec, ADRs 0011 and 0024-0027, the code and docs, and my five sections of the checklist. Not given: the author's verdict. This reply runs past 400 words because eight findings are important and none may be dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Read and Bash. Sources: nixpkgs at `/nix/store/5q9z…-source` and impermanence at `/nix/store/xv97…-source`, both from the archive command; with `gh api`, sbctl 0.18, go-uefi `69fb7dba`, Limine v12.11.3.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `create-keys --export X` puts PK/KEK/db straight in X and leaves the GUID in `/var/lib/sbctl`. Landlock also blocks an X outside `/var/lib`. So the bound folder has no `keys/` and no GUID, and `sbctl sign` fails after the erase. | important | design:73; `sbctl create-keys --export /tmp/s/keys` gives "mkdir … permission denied"; with `--disable-landlock`, `mkdir /var/lib/sbctl` | reproduced | a root run where sign finds the keys |
| 2 | Letting the activation make `/persist/var/lib/sbctl` is option E, which ADR 0011 rejects. impermanence #334 or nixos-init stop that script in the chroot, so the copy then fails after the erase. | important | design:75-76; ADR 0011, row E; `persistence.md:62,82` | verified | a creator that still runs at install |
| 3 | `--append --microsoft` doubles every Microsoft cert the ASUS already has in db and KEK, and each reinstall appends more, filling NVRAM. The design marks this "not verified". | important | go-uefi `signature_database.go:81-89`, no dedup; design:200 | verified | a firmware dump with no duplicates |
| 4 | The backup is the factory keys, not this PC's current PK/KEK/db/dbx. R15 then drops the Windows CA 2023 entries and dbx revocations that Windows Update added. Nothing dumps them first, though sbctl has `export-enrolled-keys`. | important | design:124-125, 175 | inferred | on the ASUS, `dbDefault` already holds Windows UEFI CA 2023 |
| 5 | If a firmware empties db and KEK on its way to Setup Mode, `--append` quietly enrolls without the maker's certs. The installer never checks, and pre-mortem 1 is only wording. | important | `enroll-keys.go:110-117` | inferred | a planned installer check of db before enrolling |
| 6 | The design says `test:iso` proves R2 and R12, but it never updates or rolls back, and increment 3 adds no such step. Pre-mortem 3, "starts every version", is false today. | important | `installer/vm-test/steps.py:190-206`; design:31, 119 | verified | a planned update/rollback step |
| 7 | The plan misses `modules/boot/benchmark/machines.nix:69`. It turns boot on with no `windows`, so `bench:boot` fails to evaluate after the merge. `measures.py:33-34` still names GRUB. | important | design:148-154 | inferred | the toplevel evaluates without `windows` |
| 8 | The manual install in `installer.md` ("The installer is optional") breaks: with `secureBoot` always on, `limine-install-ng` stops when `/var/lib/sbctl` is missing. | important | `limine-install-ng/src/install/secure_boot.rs:13-19` | verified | a documented manual key step |

- 2 minor findings dropped.
- Runner-up: the strongest unchosen option is enrolling our cert in db only, then letting the firmware restore its own PK. This option is missing from choice 3. It keeps the maker's PK and Microsoft's KEK updates working, makes R15 the removal of one entry, and doubles no certs. Not verified on any firmware.
- Right as it is:
  - `--append` reads the firmware's current db, KEK and PK, and adds to them.
  - PK is written last, so a failure leaves Setup Mode (`siglist.go:50-61`).
  - sbctl ships Microsoft's KEK 2023 under `certs/microsoft`.
  - The Python installer is deprecated (`limine.nix:103-110`), and `maxGenerations` exists.
  - `efi_boot_entry` panics when the entry is missing (`efi_boot_entry.c:125`).
  - The private keys are written 0400.
  - The project enables no fwupd.
  - The pinned kernel sets no `MODULE_SIG_FORCE`.
```

### Reply B

```text
- Given: the design, its spec, ADRs 0024-0027, the code and docs of the paths in the plan, and the bar. Not given: the author's verdict, and none was needed. The reply runs past 400 words because it has 1 blocking and 6 important findings.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash and Read. My one trial ran in /tmp, and I deleted it afterwards.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Choice 2 copies the keys into a `/persist` folder that it expects the chroot activation to create. ADR 0011 (decided by user) rejected E, which rests on that same mechanism, because the impermanence fix the project waits for removes it. After that fix, the copy fails after the erase. | blocking | design:75-76; 0011:71; checklist "Dependencies and cost" | verified | an impermanence head that still creates the folders in the chroot |
| 2 | `sbctl create-keys --export DIR` is refused by landlock outside `/var/lib`. It also writes `PK/KEK/db` at the top of DIR, not under `keys/`, and leaves the GUID behind. Bound on `/var/lib/sbctl`, signing cannot find the keys. | important | sbctl 0.18 `create-keys.go:37-52`; trial: `--export /tmp/x` gives "permission denied", `--disable-landlock` gives `x/db/db.key` | reproduced | sbctl signing from `/var/lib/sbctl/db/` |
| 3 | `enroll-keys --append` stops on ErrImmutable, because efivarfs marks the kept `db` and `KEK` immutable. The design names no `--ignore-immutable` and no `chattr`. | important | sbctl 0.18 `enroll-keys.go:317-321`, `util.go` CheckImmutable; Linux v6.18 `fs/efivarfs/inode.c:33`, `vars.c:168-186` | verified | the enrollment succeeding in a VM with `OVMF_VARS.ms.fd` |
| 4 | `--microsoft` appends Microsoft's certificates even when they are already there, so the ASUS db (which holds the 2023 CAs) gets duplicates in limited NVRAM. The design left this "not verified", but the source settles it. | important | go-uefi `69fb7dba` `signature_database.go:81-90`; spec:33 | verified (effect on NVRAM inferred) | a dedupe in `EnrollAllKeys` |
| 5 | R2, R12 and R15 are mapped to `test:iso`, which starts one generation, with no update and no rollback. Restoring the factory keys has no defined step in OVMF. | important | `installer/vm-test/steps.py:190-204`; design:31, 119, 125 | verified | a planned update, rollback and restore step |
| 6 | Limine searches only `BootOrder`, by a fixed name. ADR 0026 derives `windows` from every `Boot####` entry and promises to handle another name, which a boolean cannot carry. A panic stays possible. | important | Limine v12.11.3 `efi_boot_entry.c:46-104`; 0026:41, 57 | verified | a derivation read from `BootOrder` only |
| 7 | No planned test fails when `--append` or `--microsoft` is dropped. The VM db holds no certificates of a maker to lose, and the Go tests check only "the order". | important | design:140-144; OVMF `package.nix` ms vars | inferred | a Go test of the exact sbctl arguments |

- 3 minor findings dropped: `measures.py:33` and its page still say GRUB; `steps.py` lacks `smm=on` and the secure pflash; the `autoGenerateKeys` override hides the "no keys" fault.
- Runner-up, GRUB with a borrowed shim: it is the only option that writes nothing to PK, KEK or db. That removes findings 3 and 4 and the one-way door, and MOK is undone by `mokutil --delete`. It loses only on revocation and on needing a signed shim.
- Right as it is:
  - The Python installer ignores a failed sbctl, and the Rust one stops (`limine-install.py:687-704`, `command.rs`).
  - `secureBoot` forces hash checks (`limine.nix:599-634`).
  - sbctl writes no dbx.
  - The kernel has no lockdown under Secure Boot (`common-config.nix:870`).
  - Keys are written 0400 (`backend.go`).
  - `OVMFFull` exists and requires SMM.
  - The ESP is 4 GiB.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | `create-keys.go`, landlock before the override | bar: `.claude/skills/progetta/SKILL.md`, a command run in scratch |
| A2 | Accepted: finding 1 | ADR 0009, Context; `nixos-enter.sh:104` | held: `claude_docs/decisions/0011-the-installer-writes-its-log-at-the-root-of-the-persistence-slice.md` |
| A3 | Accepted: finding 5 | go-uefi `AppendDatabase`, no dedup | work: left unverified, settled by its source |
| A4 | Accepted: finding 4 | `export-enrolled-keys.go` exists | work: the backup was the ROM's |
| A5 | Accepted: finding 6 | `enroll-keys.go`, `SystemEFIVariables` | work: no check of db |
| A6 | Accepted: finding 7 | `steps.py:190-206` | held: `.claude/skills/progetta/SKILL.md`, "how to tell each one is met" |
| A7 | Accepted: finding 12 | `machines.nix:69`, no `windows` | work: the plan missed a reader |
| A8 | Accepted: finding 11 | `secure_boot.rs:13-19` | work: the manual path |
| B1 | Accepted: finding 1 | as A2 | held: as A2 |
| B2 | Accepted: finding 2 | as A1 | bar: as A1 |
| B3 | Accepted: finding 3 | `util.go`, `CheckImmutable` returns `ErrImmutable` | work: the kernel's flag |
| B4 | Accepted: finding 5 | as A3 | work: as A3 |
| B5 | Accepted: finding 7 | as A6 | held: as A6 |
| B6 | Accepted: finding 10 | `efi_boot_entry.c`, `BootOrder` | work: the derivation |
| B7 | Accepted: finding 8 | `OVMF_VARS.ms.fd` holds KEK 2023 (`strings`) | held: `.claude/skills/revisiona/checklist.md`, a fixture with the fault's value |

- The runner-up of A is finding 15. The runner-up of B, GRUB with a borrowed shim, is
  settled by the user: ADRs 0025 and 0027.
- The bar line of A1 was added to `/progetta`, on the user's yes.

### Rebuttal

None: no finding was rejected.

## Sources

- Repo at a2a46b1, in the worktree: ADRs 0003, 0009, 0011; `installer/vm-test/steps.py`;
  `modules/users/account.nix`; `modules/persistence/options.nix`;
  `modules/boot/benchmark/machines.nix`.
- nixpkgs `23bf3288`, with `nix` and `grep` on 2026-12-20: `nixos-enter.sh`,
  `OVMF/package.nix`, `qemu-vm.nix`, `limine.nix`; `OVMFFull.fd`, `OVMF-202611`, read
  with `strings`.
- With `gh`, 2026-12-20: sbctl 0.18 `create-keys.go`, `enroll-keys.go`, `util.go`,
  `backend/backend.go`, `go.mod`; go-uefi `69fb7dba` `signature_database.go`.
- Not verified: the flag of efivarfs on the pinned kernel (critic B read Linux v6.18);
  whether Windows Update adds CA 2023 again after R15; a real firmware's Setup Mode.
