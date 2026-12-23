<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of secure boot, 2026-12-22

- Skill: /implementa
- Commit read: `33bae0d`, the branch `worktree-secure-boot-enroll`, in
  `.claude/worktrees/secure-boot-enroll`.
- Renamed since: ADR 0050 is 0061, 0051 is 0062, `2026-12-22-changes-6.md` is `-8`.

## Agreed

- `claude_docs/reports/designs/2026-12-20-secure-boot-3.md`, increment 2: the enrollment,
  its stops, the steps of the release, `test:iso` with Secure Boot.
- Level: full, a one-way door: the keys of the firmware.

## Points

| # | Done | Door | Proof, failed on its revert |
| --- | --- | --- | --- |
| 1 | `internal/firmware`: reads `SetupMode`, KEK, db, dbx, before the build | two-way | Go: 17 reverts |
| 2 | `enroll.go`: the plan before the erase, the backup, `sbctl enroll-keys` after the copy of the repo | one-way | Go: 14 reverts |
| 3 | `iso/microsoft-kek.nix`: Microsoft's KEK 2023 | one-way | nix-unit: its SHA-1 is the one Microsoft publishes |
| 4 | `sbctl` and `/etc/sbctl/sbctl.conf` on the machine, which the way back needs | two-way | nix-unit: 2 reverts |
| 5 | `scripts/release/publish`: Setup Mode, the repair, a new enrollment, the way back | two-way | none: read as printed; `test:iso` runs the repair and the way back |
| 6 | `vm-test/`: the firmware of a PC as shipped, PK deleted | two-way | job `ISO` of `monados.yml` only |

- Migration plan: point 5; backup: 2; test before the release: 6.
- One revert survived at first; its test now names the error.
- Red in `ISO`: `secure=[1]` never printed, or "the firmware holds …, not …".
- To decide, answered by the user on 2026-12-22:
  - no key of the maker: stop, as designed, or ask? "Chiede un sì": ADR 0050;
  - a second unit test that reads a source while Nix evaluates (ADR 0017)? "Sì, tienilo";
  - a line in the bar of `/implementa`, "Each check that stands before a step with no way
    back, as an erase or an enrollment, has a test for each state that must stop it, one it
    cannot read included."? "Aggiungila".

## Mutation trial

| # | Fault | Result |
| --- | --- | --- |
| M1 | the issuer's name for the subject's | survived; killed, the certificates of the tests now have another issuer |
| M2 | a former monadOS and no key of the maker: asks | survived; killed by `TestInstallStopsOnTheKeysOfAnotherMonadOS` |
| M3 | goes on when it cannot read a list | survived; killed by `TestInstallStopsBeforeTheEraseOnKeysItCannotRead` |
| M4 | no `cmp` in the steps | survived; killed by the same test as M2 |
| M5 | enrolls before the install | killed |
| M6 | Microsoft's KEK 2011 for 2023 | survived; killed by `testCarriesTheKeyThatMicrosoftPublishes` |

## Surface

`vader`, evaluated at `33bae0d` and now: no port, service or wrapper changed.

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| `sbctl` on the `PATH`, `/etc/sbctl/sbctl.conf` | the way back | names paths only; the keys stay root's | nix-unit |
| our keys in KEK and db | Secure Boot | who reads them signs a boot: `/security-analizza` | `test:iso` |
| Microsoft's KEK 2023, beside its 2011 | updates of db and dbx after 2026 | Microsoft may change db | nix-unit, `test:iso` |
| `keys/sbctl/backup` | the way back | public certificates, 0o400 | Go |

## Rollout

- By the ISO of the next release; a machine already installed gets point 4 by `nh os
  switch`, and its firmware is not touched. No machine runs monadOS today.
- After it: `sbctl status` says "Secure Boot: Enabled" (run here).
- Signal to roll back: "Access Denied", or a boot that stops: Secure Boot off, then the
  steps.

## Checks

- Fast checks: exit 0. Unit tests: exit 0, nix-unit 171/171.
- Only CI: `ISO`, the whole installation; the size of the ISO.

## Verified

- Trials in VMs: sbctl's enrollment and way back on OVMF; after an older version the newer
  one starts, Secure Boot on; `test:iso`'s machines try the disk or the stick first, as asked.
- On the ASUS, read only: its own certificate fails in Go (negative serial), db equals
  `dbDefault`.
- Not verified: `test:iso` whole; real firmware; Windows with sbctl's owner on KEK 2023.
- Open points: two of sbctl, in `installer.md`.

## Way back

- Before a machine is installed: revert the commit. After: the steps of the release take
  our keys out; Microsoft's KEK 2023 stays (ADR 0046).

## Independent critique

- Level: full, because it changes the keys of the firmware; the critics of `/revisiona` read
  it next.
- Mutation trial: general-purpose. Count: 6 mutants: 1 killed, 5 survived: 5 accepted,
  0 rejected. Cost: 116,773 tokens, 5 minutes.

### Brief

You run a mutation trial on work that is not committed yet: you make small faults, one at a time, in a scratch copy, and say which unit test catches each one. You did not write this code. Your reply is data for the author, not a message to a person.

The work: the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/secure-boot-enroll`, project in `monados/`. Its change is what `git -C <worktree> diff` shows (new files are there too, through intent-to-add). It makes the installer of monadOS (a NixOS distribution) add the Secure Boot keys of the machine to the firmware, or stop before it erases a disk.

Read first: `monados/CLAUDE.md`; `monados/claude_docs/critique.md`, section "Subagents" (the line on the mutation trial); `monados/claude_docs/decisions/0046-*.md`; then the changed code: `monados/installer/program/internal/firmware/`, `monados/installer/program/internal/installation/{enroll,installation,install}.go` with their tests, `monados/installer/iso/program.nix`, `monados/modules/boot/{loader,tests}.nix`.

Rules:
- Never write in the worktree, nor anywhere under `/home/andreaaazo/Dev`. Copy `monados/` once to `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants/monados` (create the folder; `cp -a`), and work only there. Temporary files go under `/home/andreaaazo/.claude/jobs/85673138/tmp/mutants/`.
- No long test: never build or run `test:iso`, `test:slice`, `test:host`, a virtual machine or an ISO. No `WebFetch`. No git command that writes. Never use privileges.
- Before the first fault, run both unit suites on the untouched copy: they must be green.

The unit tests:
- Go: in `<copy>/installer/program`, `GOTOOLCHAIN=local /home/andreaaazo/.local/share/mise/installs/go/1.27.5/bin/go test ./... -count=1` (a second).
- Nix: in `<copy>`, `NU=$(nix --extra-experimental-features 'nix-command flakes' build --no-link --print-out-paths --inputs-from "path:$PWD" 'nixpkgs#nix-unit')`, then `$NU/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$PWD#lib.tests"` (under a minute). Run it only for a fault in a `.nix` file.
- The shell is zsh: it does not split `$VAR`, and an unmatched glob is an error.

Make six faults, the ones most likely to hurt a real PC if nobody saw them: a value changed, a condition inverted, an element left out, two steps swapped. Choose them yourself over the whole change, at least four in the Go code and at least one in a `.nix` file; prefer the places where you suspect that no test looks. Restore the file after each one, and prove the restore with a `diff` against the worktree.

Return, in 400 words at most: for each fault, its `file:line`, the exact change (before → after), the harm on a real PC, and the name of the test that failed with its message, or "survived". For a survivor, say the lowest level that could see it, and sketch the assertion that would kill it. Then the two commands you ran and that the untouched copy was green. Do not propose anything else.

### Reply

Untouched copy green: Go exit 0, nix-unit 170/170. Six faults: 1 killed, 5 survived. I ran each killing assertion for the survivors: green on the untouched code, red on its fault.

Go paths are under `monados/installer/program/internal/`.

1. **`firmware/firmware.go:173`**, `certificate.Subject.CommonName` → `certificate.Issuer.CommonName`. **Survived.**
   - Harm: Microsoft's real KEK 2011 is issued by "…Third Party Marketplace Root", so KEK 2023 is never added, silently.
   - Why: `firmwaretest.Certificate` is self-signed, so subject and issuer are equal.
   - Level: Go unit. In that fixture, give `x509.CreateCertificate` the parent `&x509.Certificate{Subject: pkix.Name{CommonName: "Its authority"}}`. `TestReadSaysWhoseKeysTheFirmwareHolds` and others then fail.

2. **`installation/enroll.go:82`**, `found.State != firmware.Locked` → `found.State == firmware.Ready`. **Survived.**
   - Harm: with a former monadOS and an empty db or dbx, a yes erases the only disk that can take its keys out.
   - Level: Go unit. Delete `dbxVariable`, add `entry(t, "Key Exchange Key")` to the KEK, `answers(true)`, then `checkStopped`.

3. **`installation/enroll.go:65`**, `return readErr` → `return nil`. **Survived.**
   - Harm: in Setup Mode with a list it cannot read, it erases the disk and leaves Secure Boot off without a word.
   - Level: Go unit. Set `variables[dbVariable] = "cut"`; want the failure prefix `check the keys of the firmware: read db: ` and no `/format`.

4. **`installation/enroll.go:42-43`**, "If this prints something first, Windows may need what they drop: cmp …" → left out. **Survived.**
   - Harm: the person restores factory keys that lack a CA; Windows may not start.
   - Level: Go unit. Add `"cmp --ignore-initial=4 /sys/firmware/efi/efivars/db{,Default}-*\n"` to `checkSaid` in `TestInstallStopsOnTheKeysOfAnotherMonadOS`.

5. **`installation/installation.go:117,119`**, "enroll the keys of the boot" moved before "install the system". **Killed.**
   - Harm: a failed `nixos-install` leaves the firmware out of Setup Mode, with keys of a system that is not there.
   - `TestInstallAddsItsKeysToThoseOfTheFirmware`: `Install() ended with ["git … remote add origin …" …], want ["sync --file-system …" "sbctl … enroll-keys …"]`
   - `TestInstallSaysThatTheSystemIsThereWhenAKeyIsNotEnrolled`: `open key.pub: no such file or directory`

6. **`installer/iso/program.nix:19`**, `microsoft corporation kek 2k ca 2023.der` → `MicCorKEKCA2011_2011-06-24.der`. **Survived.**
   - Harm: the 2011 key is enrolled twice, and the PC never trusts KEK 2023.
   - Level: the build of that derivation, which no unit test builds. In the `runCommand`: `openssl x509 -inform der -in "$out" -noout -subject | grep --fixed-strings 'CN=Microsoft Corporation KEK 2K CA 2023'`.

By reading only, `test:iso` should see 1 and 6 (`enrolled` wants the 2023 name), not 2, 3 or 4.

**Commands**
- `GOTOOLCHAIN=local …/go/1.27.5/bin/go test ./... -count=1`
- `$NU/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "path:$PWD#lib.tests"` (untouched and fault 6)

**Restore:** after each fault, `diff -r` of `installer`, `modules`, `flake-modules` and `tests` against the worktree was empty. The whole tree no longer matches: `claude_docs/code/installer.md`, `claude_docs/code/modules/boot.md`, `claude_docs/topics/release.md` and `scripts/release/publish` changed in the worktree during the trial, not by me.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted | rerun: `TestReadSaysWhoseKeysTheFirmwareHolds` fails | `held:` `.claude/skills/revisiona/checklist.md`, "A fixture never gives the value that the fault would give" |
| M2 | Accepted | rerun: "Install() = <nil>, want stopped" | `bar:` the line added to `/implementa` |
| M3 | Accepted | rerun: "want check the keys of the firmware: read db" | `bar:` the same line |
| M4 | Accepted | rerun: the `cmp` line "is not in" what it said | `work:` a text of this work |
| M5 | Killed | its reply | none |
| M6 | Accepted | rerun: `31590bfd…` for `459ab6fb…` | `work:` the one key of others in the ISO |

- The line of M2 and M3 has no case in `claude_docs/evals/`: its proof is M2 and M3.

## Sources

- sbctl 0.18 and go-uefi, sources pinned by nixpkgs `23bf3288`: `status.go`, `main.go`,
  `reset.go`, `enroll-keys.go`, read on 2026-12-21 and 2026-12-22.
- Microsoft, "Windows Secure Boot Key Creation and Management Guidance", the SHA-1 of KEK 2K
  CA 2023, `https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/windows-secure-boot-key-creation-and-management-guidance`,
  read on 2026-12-22.
