<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of secrets with sops-nix, 2026-12-20

- Budget: 1800 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Summary

- A slice `modules/secrets/` turns on sops-nix; each machine decrypts with its own post-quantum age key at `/persist/keys/age.txt`, which the installer makes and enrolls, with the owner's passphrase-protected key, before it builds the system.
- Each `*.sops.json` is encrypted to the owner and to the machines that read it; enrolling or removing a reader rotates its data key. Machines that are not real read twins encrypted to a committed fixture key.
- Level: full: keys, secrets, the installer and the persistence are critical. It answers the 15 findings of `claude_docs/reports/reviews/2026-12-19-design-secrets-with-sops-nix.md`.

## Goals

The problem: the Bluetooth addresses of the keyboards, and data like them, in the public repo, readable only by the owner and the owner's machines.

| Goal | Met when |
| --- | --- |
| G1 no plaintext, no other reader | assertions: values `ENC[…]`, names declared; nix-unit: recipients exact |
| G2 a key per machine, kept | `test:slice` after a reboot; `test:iso` |
| G3 enrolled by the installer | Go tests with the real sops and age; end to end with the first secret |
| G4 the owner key recoverable | `test:slice`: a machine key moves a file to a new owner key |

Findings answered: 1 and 8 by choice 4; 2 and 3 by 3; 4 and 5 by 5; 6, 7 and 11 by 2; 10 and 12 by 6; 13 by 4; 14 by the plan; 15 by the surface; 9 was fixed by the review.

## Non-goals

- The hash of the password stays in `/persist/passwords`.
- No consumer: the keyboards come next (the user decided the order).
- No owner key from a server, and no periodic rotation: no threat asks for one.

## Choices

Weights: Secure 3, Verifiable 3, Minimal 2.

### 1. sops-nix and the machine key, as before

- sops-nix, and `age-keygen` post-quantum by the installer (age 1.4.0 `keygen.go:70,112`), root's 0400 in `/persist/keys/` at 0700, read in place; `sops.age.sshKeyPaths = [ ]`. Rejected again: `generateKey`, which remakes a lost key silently.
- CI reads the recipients sops wrote; the MAC covers values only (sops `sops.go:520-548`), so the checks catch mistakes, not forgery; a boot shows a machine can decrypt.

### 2. The installer's steps

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| Key and enrollment in `install` only | `prepare` leaves no key | a missing `key.pub` warns |
| Key in `prepare` too | a `key.pub` dies with the RAM | none |

- `install`: the host file, then "make the machine key" (`age-keygen -o` in the RAM of the ISO, reused in the same session, `key.pub` rewritten whole), then a small evaluation of the files the host reads, "enroll the machine", the evaluation of the plan, the build, the format.
- "Write the password and the machine key" refuses when the persistence root is not in `/proc/self/mountinfo`; `os.MkdirAll` would write on `@root` (`install.go:266-273`). `st_dev` is rejected: btrfs gives each subvolume its own.
- `prepare` makes no key; its evaluation warns that `install` makes it.

### 3. Enrolling and rotating

| Option | Secure | Verifiable | Minimal |
| --- | --- | --- | --- |
| Status quo | – | – | – |
| `sops rotate --add-age <new> --rm-age <old>` | never removes another reader; a new data key each time (reproduced) | one command | no config |
| `updatekeys` with a generated config | removes any reader the config misses (`updatekeys.go:62,105`) | ignores `--indent` (`updatekeys.go:44`) | a config, then `rotate` |

- For each file the host reads: `sops --config /dev/null --indent 2 rotate --in-place --add-age <new> [--rm-age <its old key.pub>]`; `/dev/null` keeps out a `.sops.yaml` of a parent folder (`config/config.go:55-93`). A key already listed is not added twice.
- A reader removed keeps what it could open in the history; a value that must be hidden from it changes.

### 4. The owner key

- Post-quantum, `age -p`, two copies, one on the PC (the user decided). `task secrets:owner` makes it and rewrites `modules/secrets/owner.pub`.
- At enrollment, a path or `skip`: `age --decrypt` asks the passphrase on the terminal (`internal/term/term.go:73`), `age-keygen -y` must give `owner.pub` before any disk is touched, and each sops reads the key on stdin, which the log never holds (`internal/command/command.go:70,122`). `skip` warns, so `flake:check` refuses the host.
- Recovery, in the doc: on a machine, its key moves every file to a new owner key (reproduced); `task secrets:sync` does it, and on the PC with the owner key. sops and age come from the pinned nixpkgs, as `scripts/test/unit` takes its tools.

### 5. Machines that are not real

| Option | Secure | Minimal |
| --- | --- | --- |
| Status quo | – | – |
| A committed fixture key, reading twins | never a recipient of a real file | one key, one twin per file |
| Keys thrown away, enrolled in real files | dead recipients in real files | VM tests need overrides |

- vader, `tests/host.nix` with `installer/vm-test/hosts.nix`, and `installer/iso/reference.nix` take the fixture key of `modules/secrets/vm-test/`, as sops-nix tests itself (`checks/nixos-test.nix:3`).
- Rule, in the open points, for the first secret: each real file gets a twin; a host with the fixture key reads the twins; `task run` and `test:host` get its private half by `--post-format-files` (disko `lib/make-disk-image.nix:224`); `test:iso` puts the twins and a fixture `owner.pub` in the copy, as it does for hosts (`installer/vm-test/steps.py:115-126`), and enrolls with a passphrase.

### 6. Checks

- In the slice: warnings when `key.pub` is missing, or the host or the owner is missing from a file the host reads; assertions that each file is flat, its names are its declared values and `sops`, each value starts `ENC[AES256_GCM,`, each recipient is one `age1pq1` key, and no real file names the fixture key.
- nix-unit, across hosts: each file's recipients, as a list, equal the owner and its readers, which catches a duplicate.

## Conflicts

- Minimal against Secure: 1959 characters per recipient, two copies of the owner key; Secure wins.
- Principle 10 against the order: sops comes before its first secret (the user decided).

## Pre-mortem

1. The ISO passes 2 GiB with sops and age, 49.2 and 23.4 MiB uncompressed (measured): `release:build` tells.
2. A stick cannot be mounted on the ISO: the doc names the command; tried at the first install.
3. A machine leaves and nobody syncs: nix-unit fails on its extra recipient.

## Doors and blast radius

- One-way: the owner key (two copies; recovery tested), a machine key (its removal rotates), the first real secret (its ciphertext public forever; the keyboard design asks the user).
- Wrong at boot: `sops-install-secrets` fails, the rest starts; "no failed unit" tells.

## Surface

| System | What | Threat | Test |
| --- | --- | --- | --- |
| machine | the key, on LUKS | another account | `test:iso` |
| machine | `sops-install-secrets`, a root oneshot before `sysinit.target`, unsandboxed (sops-nix `default.nix:58-92`) | a bad file | `test:slice` |
| ISO | the owner key, decrypted in RAM | a leak to the log | Go test |
| repo | ciphertext; the fixture key | decrypted later; a real file opened by it | assertions |
| build | sops-nix, a new source | supply chain | `/security-analizza` |

## Data and code

Each host: `key.pub`, by the installer. Fixed: `owner.pub`, the fixture key, the key path.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| key path, no SSH key, persistence needed | unit | 1 |
| missing `key.pub`, host or owner warns; one character off warns | unit | 2, 6 |
| flat, declared names, `ENC`, post-quantum, no fixture key in a real file | unit | 6 |
| recipients exactly owner and readers | unit | 3, 6 |
| key reused; `prepare` makes none; unmounted root refused; owner key checked before the erase; host added, old key removed, data key changed, no other reader removed, nothing logged | Go unit, real sops | 2, 3, 4 |
| no key fails the unit; secret at 0400 after a reboot; recovery; a removed reader refused | `test:slice` | 1, 3, 4 |
| key 0400 equals `key.pub`; no failed unit | `test:iso` | 2 |

Unit tests run on the PC and in CI; the VM tests in CI only.

## Plan

1. The slice: sops-nix in `flake.nix`, `flake.lock`, `flake-modules/nixos-modules.nix`; `modules/secrets/` (`options.nix` with `enable` and a read-only `keyFile`, `key.nix`, `tests.nix`, `vm-test/` with the fixture key); `modules/default.nix`, `flake-modules/vm-tests.nix`, `tests/default.nix`; on for the workstation; `../tools/checks/scripts/json/{fmt,lint}` skip `*.sops.json`; `REUSE.toml`; docs of `secrets`, `modules`, `overview`, `flake`.
2. The key: `monad.host.recipient` in `contracts/host/default.nix` and `flake-modules/hosts.nix`, left out by `installer/program/schema.nix`; the fixture key for vader, `tests/`, the test hosts and the reference; "make the machine key", "write the password and the machine key", `age` on the ISO; Go tests, `test:iso`; docs of `installer` with its manual path, `hosts`, `contracts`, the map of `CLAUDE.md`.
3. Enrollment: `owner.pub` by `task secrets:owner`; `values.<name>`, the twins, the warnings, the assertions, the nix-unit test; "enroll the machine", `sops` on the ISO; `scripts/secrets/{owner,sync}` and their tasks; Go tests with sops and age in `nativeCheckInputs`; docs of `secrets` (recovery, the rule of choice 5), `installer`, `scripts`.

## Rollout

- Each ships in the weekly release; no machine runs monadOS yet.
- Check: `sudo age-keygen -y /persist/keys/age.txt` equals `key.pub`.
- Roll back by booting the previous generation; the key stays, unused.

## To decide

1. Two copies of the owner key, and recovery from a machine key (review, finding 1). Answer: yes.
2. The owner key passphrase-protected (review, finding 8). Answer: yes.

## Independent design

`Plan` chose `rotate` over `updatekeys`, the owner key decrypted once on stdin, no key in `prepare`, the fixture key with twins, `/proc/self/mountinfo`, the contract field in the second increment and Go tests with the real sops: all taken. It names the field `key`; `recipient` stays, since the field holds a public key.

## Independent critique

- Level: full, because keys, secrets, the installer and the persistence are critical and a key is a one-way door.
- Critic: none in this run; at the full level the two critics of `/revisiona` read this design.
- Plan: seven choices taken, listed above.

## Sources

Read on 2026-12-19 and 2026-12-20 with the nix of the machine, `gh` and Biome 2.6.10: sops 3.13.3 (`cmd/sops/subcommand/updatekeys/updatekeys.go`, `cmd/sops/main.go`, `sops.go`, `age/encrypted_keys.go`, `age/tui.go`); age 1.4.0 (`internal/term/term.go`) and v1.3.1 (`plugin/tui.go`); disko of `flake.lock` (`lib/make-disk-image.nix`); the installer, `installer/vm-test/hosts.nix`, `installer/program/schema.nix`, `core/vm.nix`. Trials: recovery from a machine key, rotation after a removal; `Plan` reproduced `rotate --add-age --rm-age` and `SOPS_AGE_KEY_FILE=/dev/stdin`.

Not verified: a stick mounted on the ISO; the compressed ISO; whether `task` passes stdin to a script.
