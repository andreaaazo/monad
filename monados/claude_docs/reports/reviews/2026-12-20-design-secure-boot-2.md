<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-secure-boot, 2026-12-20

- Skill: /revisiona
- Commit: a2a46b1, with `claude_docs/reports/designs/2026-12-20-secure-boot-2.md`

## Verdict

Not ready: findings 1 and 2 are blocking. A signing step that stops leaves no version
that starts, and the way back cannot remove a key it added. Level: full, the level of
the design (a one-way door in two critical parts).

## Findings

Findings 9, 10, 11, 12 and 14 were written before the critics replied; A and B name the
critics.

1. Choice 1: `install-grub.pl` renames the new `grub.cfg` and deletes every unlisted
   file of `/boot/kernels`, each `.sig` included (`:667-675`), before
   `extraInstallCommands` (`grub.nix:833-837`); the key in the image enforces with Secure
   Boot off too (`pgp.c:937-939`). A stopped signing step leaves no version that starts.
   Wholly native is impossible: GRUB reads `<file>.sig` beside each file (`pgp.c:831-835`)
   and `grub-install` takes no early config. Fix, the user's answer: NixOS keeps writing
   the menu, kernels and theme; `extraPrepareConfig`, run before the rename
   (`install-grub.pl:618`), keeps the last signed set; our image (`grub-mkimage -c
   --pubkey --disable-cli`), swapped by one rename, checks `grub.cfg` and else starts
   that set, from a config written whole from bootspec; a VM test stops the update at
   each step, Secure Boot on and off. Option 2 if that fails. Blocking; verified on
   source. A, B.
2. Choice 4: `reset --cert-files` removes only our GUID (`reset.go`, `db.Remove`), and
   `--custom` owns KEK 2023 by `88a69775…` (`certs.go`), so R15 fails. Fix: R15 names our
   certificates only; KEK 2023 stays, said in the steps. Blocking; verified. A, B.
3. Choice 2: GnuPG 2.4.9 makes ed25519 keys (reproduced), GRUB reads RSA or DSA
   (`pgp.c`); the keyring has no path. Fix: `rsa4096`, SHA-512, in `keys/sbctl/gnupg` at
   0700; a Go test of the arguments. Important; reproduced. B, A.
4. Surface: under lockdown `set check_signatures=no` works from GRUB's console
   (`pgp.c:866-871`). Fix: `--disable-cli` (`install.h`), named in Surface. Important;
   verified. B.
5. Choice 1: the guard comes after `load_env`, the fonts and the theme
   (`install-grub.pl:312,345-435`), not first. Fix: it moves into the early config of
   finding 1; `grubenv` signed. Important; verified. A, me.
6. Choice 3: a reinstall finds our old certificates and backs them up as the firmware's.
   Fix: before the erase, entries owned by sbctl's GUIDs stop it, with R15's steps.
   Important; inferred. A.
7. Choice 4, step 2: the factory db may lack Windows UEFI CA 2023, which Windows' loader
   may need. Fix: compare db with `dbDefault` first; on the ASUS they are equal (read
   2026-12-20). Important; inferred. A.
8. Tests: R10 can run in the VM: `steps.py:82,87` sets `bootindex`, and `virt-fw-vars
   --set-false SecureBootEnable` turns Secure Boot off. Important; inferred. B.
9. Services: each signing leaves a `gpg-agent` running as root (trial: until `gpgconf
   --kill`). Fix: the step kills it; the VM checks. Important; reproduced. Me; B, minor.
10. Dependencies: about 80 MiB of the ISO are left (`claude_docs/topics/release.md`);
    GnuPG's closure is 126.2 MiB, sbctl's 49.3 MiB (`nix path-info -S`). Fix: measure the
    ISO's growth in increment 1. Important; net inferred. Me.
11. Conflicts: the README's "Bootloader" now holds with Secure Boot off only. Minor. Me.
12. Tests: a second version built offline on the ISO is not verified (`offline.nix`).
    Minor; inferred. Me.
13. Choice 3: KEK 2023 is added where the KEK holds no key of Microsoft (principle 16).
    Fix: only beside KEK 2011. Minor. B.
14. A new `grub.pub` at the same path does not install GRUB again
    (`install-grub.pl:750`). Minor; verified. Me.
15. The immutable flag is cleared by go-uefi's `fswrapper.go`, not `attributes.go`.
    Minor; verified. B.

## Doors

- Increment 2 keeps its plan (ADR 0031), which lacks finding 2's way back and finding
  6's check.

## Since the last review

`claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`: findings 1 to 9, 11 and
13 fixed; 4 reopened as 7 here; 10, 12, 14 and 15 gone with GRUB (ADR 0030).

## Checks

Not applicable: a design.

## Independent critique

- Level: full, because the design opens a one-way door in `modules/boot/` and
  `installer/`, critical parts of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`, two: A with the first half of the checklist, B with
  the second.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 107,403 tokens, 6 minutes.
- Count B: 10 findings: 8 accepted, 1 rejected, 0 to decide; 1 withdrawn after the
  rebuttal. Cost: 115,405 tokens, 7 minutes.

### Brief

Critic A:

```text
Find what is wrong. Each finding with evidence anyone can rerun.

The work: a design report of monadOS, reviewed before any code exists: /home/andreaaazo/Dev/monad/monados/claude_docs/reports/designs/2026-12-20-secure-boot-2.md. Read it whole. Read every file of the project from /home/andreaaazo/Dev/monad/monados (its uncommitted files included). With it, read: the review it answers, finding by finding, `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`; the spec, `claude_docs/reports/specs/2026-12-19-secure-boot.md` (its requirements and non-goals join the bar); the ADRs it leans on, `claude_docs/decisions/` 0009, 0011, 0024 to 0031 (0028 and 0029 are another design's, on secrets, which also adds keys made by the installer under `/persist/keys`: `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-2.md`); and the code and the docs of every path its plan touches: `modules/boot/`, `modules/persistence/`, `modules/disks/` (its `keys.nix`), `installer/iso/`, `installer/program/internal/`, `installer/vm-test/`, `core/vm.nix`, `core/vm-test/`, `scripts/release/publish`, and their docs under `claude_docs/code/`.

Sources at the pinned versions: nixpkgs from flake.lock, whose store path comes from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in monados/ (GRUB's source: `nix build --no-link --print-out-paths -f <nixpkgs> grub2.src`); sbctl 0.18 (Foxboron/sbctl) and go-uefi at the commit its go.mod pins, read with `gh api`.

Your sections of `.claude/skills/revisiona/checklist.md`: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update". Also read its "Scale of gravity", `claude_docs/principles.md` whole, and `CLAUDE.md`. Give each finding its gravity by that scale, its file:line, and how sure it is (verified, reproduced, inferred).

For a design, also ask: does it answer each finding of the review it names; is every option verified on its source, each one-way door given its plan, each non-goal sound, each goal with its measure, the plan complete and cut into increments that ship apart?

By words: no WebFetch, no long test, nothing written in any working tree under /home/andreaaazo/Dev/monad; read only; a short trial only in a scratch folder under /tmp. Keep your reply within 400 words, blocking and important findings first.
```

Critic B:

```text
Find what is wrong. Each finding with evidence anyone can rerun.

The work: a design report of monadOS, reviewed before any code exists: /home/andreaaazo/Dev/monad/monados/claude_docs/reports/designs/2026-12-20-secure-boot-2.md. Read it whole. Read every file of the project from /home/andreaaazo/Dev/monad/monados (its uncommitted files included). With it, read: the review it answers, finding by finding, `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`; the spec, `claude_docs/reports/specs/2026-12-19-secure-boot.md` (its requirements and non-goals join the bar); the ADRs it leans on, `claude_docs/decisions/` 0024 to 0031 (0028 and 0029 are another design's, on secrets, which also adds keys made by the installer under `/persist/keys`: `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-2.md`); and the code and the docs of every path its plan touches: `modules/boot/`, `modules/persistence/`, `modules/disks/`, `installer/iso/`, `installer/program/internal/`, `installer/vm-test/`, `core/vm.nix`, `core/vm-test/`, `scripts/release/publish`, and their docs under `claude_docs/code/` and `claude_docs/topics/ci.md`.

Sources at the pinned versions: nixpkgs from flake.lock, whose store path comes from `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` run in monados/ (GRUB's source: `nix build --no-link --print-out-paths -f <nixpkgs> grub2.src`); sbctl 0.18 (Foxboron/sbctl) and go-uefi at the commit its go.mod pins, read with `gh api`.

Your sections of `.claude/skills/revisiona/checklist.md`: "Services", "Security", "Dependencies and cost", "Tests". Also read its "Scale of gravity", `claude_docs/principles.md` whole, and `CLAUDE.md`. Give each finding its gravity by that scale, its file:line, and how sure it is (verified, reproduced, inferred).

For a design, also ask: is every option verified on its source, each test at the lowest level that can catch its failure, and for each value the design writes, a test that fails when it is changed or dropped?

By words: no WebFetch, no long test, nothing written in any working tree under /home/andreaaazo/Dev/monad; read only; a short trial only in a scratch folder under /tmp. Keep your reply within 400 words, blocking and important findings first.
```

### Reply A

```text
- Given: the design `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados/claude_docs/reports/designs/2026-12-20-secure-boot-2.md`, the review it answers, the spec, ADRs 0003, 0009, 0011 and 0028 to 0031, the code under review, and my five sections of the checklist. I was not given the author's verdict. The brief named `/home/andreaaazo/Dev/monad/monados`, but this session is held to the worktree. I read the worktree, where all the files under review are, and read ADRs 0028 and 0029 from the main checkout.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Read and Bash. The sources were nixpkgs `/nix/store/5q9z…-source`, GRUB 2.14 `/nix/store/n06z…-grub`, virt-firmware 25.12, and, with `gh api`, sbctl 0.18 and go-uefi `69fb7dba`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Before `extraInstallCommands` runs, `install-grub.pl` has already replaced `grub.cfg`, deleted the theme and deleted every `kernels/*.sig`. If the signing step then fails or is interrupted, no generation starts, even with Secure Boot off. This makes pre-mortem 2 ("older versions start") and the rollback of R2 false. | blocking | `install-grub.pl:386,667,671-675`; `grub.nix:833-837` | verified | a run where the signing fails and an older generation still starts |
| 2 | The way back cannot remove the KEK 2023 we add. `--custom` enrolls it with the custom owner GUID `88a69775…`, but `reset --cert-files` removes only entries owned by our GUID. The removal fails with `ErrNotFoundSigData` and nothing is written to KEK, so the way back of the one-way door fails. | blocking | sbctl `certs.go:21,67`, `reset.go` `db.Remove(…, *guid, …)`; go-uefi `signature_list.go:169` | verified | an OVMF run where `reset --partial KEK` removes it |
| 3 | No option of the NixOS GRUB module can put the guard on the first lines of `grub.cfg`. `extraConfig` comes after `load_env` and after the fonts and theme are loaded. With Secure Boot off GRUB therefore still enforces signatures until the guard, which contradicts the design. The `grubenv` that `grub-install` creates is read without `--skip-sig`. Moving the guard up would mean patching the text of `grub.cfg` (principle 12), and the design does not name that. | important | `install-grub.pl:312,345-433,435`; `grub-install.c:1395-1397`; `loadenv.c:168-172` | verified | a supported option that writes the first lines of `grub.cfg` |
| 4 | Nothing plans for a reinstall. The erase deletes our keys and the backup, while our old certificates and the added KEK 2023 stay in the firmware. The next backup then counts them as the firmware's own, so R15 never gets back to the state before monadOS. Review finding 5's fix ("a reinstall starts from R15") was dropped. | important | design:90-101; the persistence slice is formatted by the erase | inferred | a row of the plan that detects our GUID before the erase |
| 5 | After step 1 of R15 the platform key (PK) is still ours, yet the design lists bringing back the maker's PK as a non-goal. That breaks R15 ("the maker's keys stay in every case"). Step 2 also resets db to the factory's, and the design never checks that the factory db holds Windows UEFI CA 2023, which Windows' loader may need. | important | design:52,111-115; spec R15 | inferred | the ASUS's `dbDefault` holding CA 2023 |
| 6 | Landlock lets sbctl write the parent folder of `keydir`. The design does not say where the GnuPG keyring lives. | minor | `lsm.go` `RWDirs(filepath.Dir(conf.Keydir))` | verified | a `keydir` one level below `keys/sbctl` |

One more minor finding was dropped.

- Runner-up: Limine. Secure Boot for it is native in `limine.nix`, it needs no GPG step that `install-grub.pl` can undo (finding 1), and it keeps R8, a should. It loses only the theme (R14, a could), and the user chose the theme first (ADR 0030).
- Right as it is:
  - Keeping the keys at the persistence root, made by the installer, answers review finding 1.
  - `--config` fixes the landlock path (review finding 2).
  - `--ignore-immutable` exists in sbctl 0.18 and answers review finding 3.
  - The virt-firmware fixture gets a placeholder dbx (`efivar.py:487`), so the "dbx empty" row does not stop the test.
  - R15 resets db before KEK, the order the signatures need.
```

### Reply B

```text
- **What I had:** the design `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-spec/monados/claude_docs/reports/designs/2026-12-20-secure-boot-2.md` (the same bytes as in the main checkout), the review it answers, the spec, ADRs 0024–0031 (0028 is only in the main checkout), the code on its plan, and my four sections of the checklist.
- **What I did not have:** the author's verdict. The brief named none.
- **Length:** this runs past 400 words because it holds 2 blocking and 4 important findings.
- **Tools:** Read, Bash, WebSearch, SubagentHandback. I used Read and Bash only. The trial ran in `/tmp/critic-sb`, which I then deleted.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | R15 step 1 fails. `--custom` adds KEK 2023 under sbctl's "custom" owner GUID, but `reset --cert-files` removes only certificates owned by our GUID. It errors, and KEK stays unchanged. | blocking | sbctl 0.18 `certs.go:21,55-67`, `reset.go` `resetDatabase`; go-uefi `69fb7dba` `signature_list.go:167-177` (the owner is compared) | verified | a reset that removes a custom-owned cert |
| 2 | A failed signing step stops every generation, even with Secure Boot off. First, `install-grub.pl` writes `grub.cfg` and deletes every unlisted file in `/boot/kernels`, every `.sig` included. Then `extraInstallCommands` runs. The embedded key enforces regardless. So pre-mortem 2 ("older versions start") is false, and R2 breaks with it. | blocking | `install-grub.pl:623-625,670-675`; `grub.nix:828-838`; GRUB 2.14 `pgp.c:937-939` | verified on source, effect inferred | a VM start after a signing step that failed |
| 3 | The key type and digest are never named or unit-tested. GnuPG 2.4.9 makes ed25519 keys by default, but GRUB reads only RSA or DSA keys. Only `gcry_sha512` is built in. | important | `gpg --quick-gen-key test default` gave `ed25519`; `pgp.c:151-155` | reproduced | the installer's gpg arguments, in a Go test |
| 4 | R6 loses its VM test. `test:host` installs through disko's image builder, not through the installer, and `test:iso` becomes a single Secure Boot run. Nothing in a VM then runs the installer's "no SetupMode" path. | important | `core/vm.nix:57-99`; design:35,149,155 | verified | a planned `test:iso` run without Secure Boot |
| 5 | The claim that GRUB "checks every file" is false. From GRUB's console, `set check_signatures=no` works under lockdown, and then initrds and configs load unchecked. `--disable-cli` is missing from the comparison, and Surface does not name this. | important | `pgp.c:866-871`; `kern/lockdown.c:36-56`; `include/grub/util/install.h:70` | verified | a lockdown check on that variable |
| 6 | R10, a must, is left to a manual test. The design says a VM cannot choose the ISO, but QEMU's `bootindex` already does that, and `virt-fw-vars` can turn Secure Boot off. | important | `installer/vm-test/steps.py:84-86`; design:38 | inferred | a variables file the ISO cannot start |

- **4 minor findings, in short:**
  - Plan row 4 adds KEK 2023 even to a PC whose KEK holds no Microsoft key (principle 16).
  - The immutable flag is cleared by go-uefi's `fswrapper.go:74-92` (enabled in sbctl's `main.go:104-106`), not by `attributes.go`.
  - ADR 0028 does not exist in this worktree.
  - The signing step starts a gpg-agent at each switch, and the design does not name it (Services).
- **Runner-up, Limine:**
  - It is native (`limine.nix`), not a workaround.
  - It needs no second (GPG) signature over the files on the ESP, so neither finding 2 nor finding 5 arises.
  - It keeps Windows' entry under Secure Boot (R8).
  - It loses only the theme, which the user ranked last in ADR 0024, then reversed in ADR 0030.
- **Right as it is:**
  - `--config` exists, and landlock opens the parent folder of the key directory (`main.go:66`, `lsm.go`).
  - `--ignore-immutable` skips only the check, and sbctl clears the flag itself.
  - With Secure Boot on, GRUB enters lockdown and sets `$lockdown=y` (`kern/efi/init.c:112-114`, `lockdown.c:77`).
  - `--disable-shim-lock` skips the shim (`kern/efi/sb.c`).
  - `fwsetup` is not affected by lockdown.
  - `--pubkey`, `--modules` and `--disable-shim-lock` all exist in grub-install 2.14.
  - A change to `extraGrubInstallArgs` makes `install-grub.pl` run grub-install again (`:740,750`).
  - The VM fixture has no KEK 2023, so a test fails when `--custom` is dropped. KEK has Red Hat's key, so a test fails when `--append` is dropped.
  - The pinned kernel has no lockdown under Secure Boot (`common-config.nix:870-871`).
  - The boot benchmark installs no loader.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | `install-grub.pl:667-675`, `grub.nix:833-837` | held: `.claude/skills/revisiona/checklist.md`; a line added to `/progetta` |
| A2 | Accepted: finding 2 | `reset.go`, `db.Remove` with our GUID | work: the owner of an entry |
| A3 | Accepted: finding 5 | `install-grub.pl:312,345-435` | work: where `extraConfig` lands |
| A4 | Accepted: finding 6 | the erase formats the folder of the keys | work: a reinstall |
| A5 | Accepted in part: finding 7 | step 2 gives the PK back; db holds | work: the factory db |
| A6 | Accepted: finding 3 | the design names no keyring | — |
| B1 | Accepted: finding 2 | as A2 | work: as A2 |
| B2 | Accepted: finding 1 | as A1 | held: as A1 |
| B3 | Accepted: finding 3 | `ed25519`, reproduced | work: the design dropped its trial's `rsa4096` |
| B4 | Withdrawn after the rebuttal | Go tests each row; `test:host` starts it | — |
| B5 | Accepted: finding 4 | `pgp.c:866-871`; `--disable-cli` exists | held: `.claude/skills/revisiona/checklist.md`, Security |
| B6 | Accepted: finding 8 | `steps.py:82,87` | work: `bootindex` was there |
| B7 | Accepted: finding 13 | principle 16 | — |
| B8 | Accepted: finding 15 | `fswrapper.go` | — |
| B9 | Rejected | ADR 0028 is in the checkout the brief named (`ls`) | — |
| B10 | Accepted: finding 9 | the trial's agent | — |

### Rebuttal

To B, on B4:

```text
Rebuttal of your finding 4 (R6 loses its VM test), important: withdraw it, or keep it with new evidence.

Counter-evidence: the only difference of the installer's "no SetupMode" path is that the plan skips the enrollment step; every other step (keys, signing, install) runs in the single Secure Boot run of `test:iso`. The design's Tests line "Go, on the PC: each row of the plan, with the exact arguments of sbctl" (design:~139) tests the decision of that row at the lowest level that can catch its failure (principle 4), and `test:host` (`core/vm.nix`, `pkgs.OVMF` without Secure Boot) starts the signed GRUB with Secure Boot off. What failure would only a VM run of the "no SetupMode" path catch? Name it with its evidence, or withdraw. Reply in under 150 words.
```

```text
I withdraw finding 4.

The rebuttal holds. On the "no SetupMode" path, the installer does the same steps as the Secure Boot run of `test:iso`, minus the enrollment. Making the keys, signing and installing all run in that VM. `test:host` starts the signed GRUB on `pkgs.OVMF` without Secure Boot (`core/vm.nix:107`). The decision to skip the enrollment is a value the Go test of each row of the plan catches. That is the lowest level that can catch it (principle 4).

I searched for a failure that only a VM run of that path would catch, and found none I can show with evidence. A code path that reads efivars, finds no `SetupMode` and has nothing to enroll can be unit-tested with a fake efivarfs. No source I read shows otherwise.

My other evidence still stands, but it no longer supports a finding: `test:host` uses disko's image builder, not the installer.

Findings 1, 2, 3, 5 and 6 stand as sent.
```

## Sources

- nixpkgs `23bf3288`, with `nix` on 2026-12-20: `install-grub.pl`, `grub.nix`;
  `nix path-info -S` of `gnupg` 2.4.9 and `sbctl` 0.18; GRUB 2.14 from `grub2.src`:
  `commands/pgp.c`, `loader/efi/linux.c`, `include/grub/util/install.h`; `grub-mkimage
  --help`; `virt-fw-vars --print` of the fixture; GnuPG's default key, in scratch.
- With `gh`, 2026-12-20: sbctl 0.18 `reset.go`, `certs/certs.go`.
- The repo: `installer/vm-test/steps.py`; `claude_docs/topics/release.md`.
- Not verified: the hybrid of finding 1 in a VM; whether Windows' loader on another PC
  needs a CA the factory db lacks.
