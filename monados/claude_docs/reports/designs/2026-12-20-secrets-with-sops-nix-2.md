<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of secrets with sops-nix, 2026-12-20

- Budget: 1850 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Summary

- A slice `modules/secrets/` turns on sops-nix; the installer writes each machine a post-quantum age key at `/persist/keys/age.txt` and its `key.pub`; the owner enrolls it from the PC with `task secrets:sync` (ADR 0029).
- Each `*.sops.json` is encrypted to the owner and to the hosts that read it; a host declares only the files that list it, and warns about the others. Hosts that are not real machines read twins encrypted to a committed fixture key.
- Level: full: keys, secrets, the installer and the persistence are critical. It answers `claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix.md`.

## Goals

The problem: the Bluetooth addresses of the keyboards, and data like them, in the public repo, readable only by the owner and the owner's machines.

| Goal | Met when |
| --- | --- |
| G1 no plaintext, no other reader | assertions: values `ENC[…]`, names declared; nix-unit: the plan |
| G2 a key per machine, kept | `test:slice` after a reboot; `test:iso` |
| G3 a machine enrolled from the PC | nix-unit: the plan; `test:slice`: the sops step |
| G4 the owner key recoverable | `test:slice`: the runbook, verbatim |

Asked: a host not enrolled declares no secret and warns, with no failed unit (the user decided; ADR 0029). Findings answered: 1 and 3 by ADR 0029 and choice 3; 2 by choice 2; 4 by choice 4; 5 by choice 6; 6 and 9 by choice 5; 7 by ADR 0029; 8 by choice 1; 10 by the plan.

## Non-goals

- The hash of the password stays in `/persist/passwords`.
- No consumer: the keyboards come next (the user decided the order).
- No owner key from a server, no secret at the first boot, no periodic rotation.

## Choices

Weights: Secure 3, Verifiable 3, Minimal 2.

### 1. The machine key and the installer

| Option | Secure | Minimal |
| --- | --- | --- |
| Status quo | no key | – |
| `age-keygen -o` on the target, after the format | the installer never holds the key | no state across reruns |
| `age-keygen` in the RAM of the ISO, before the evaluation | the key on the ISO until the format | reuse across reruns |

- Post-quantum (age 1.4.0 `keygen.go:70`), never overwriting (`:112`), 0400 in `keys/` at 0700; `key.pub` from `age-keygen -y`. Read in place (`RequiresMountsFor`, reproduced on vader); no SSH or GnuPG key. Rejected: `generateKey`, which remakes a lost key silently.
- "Check the persistence root is mounted", by `/proc/self/mountinfo`, runs before the password and the key, closing the open point of `MkdirAll` (`install.go:266-273`). `prepare` makes no key; a rerun formats and makes a new one.
- `monad.host.recipient`: always `hosts/<name>/key.pub`, set by `flake-modules/hosts.nix` as `facter` is (`hosts.nix:32`); a missing file is "no key"; `schema.nix` leaves it out.
- The last message: send `host.nix`, `facter.json` and `key.pub` in a pull request, and run `task secrets:sync` on the PC on that branch, rebased on `main`.

### 2. What a host not enrolled does

| Option | Verifiable | Minimal |
| --- | --- | --- |
| Status quo | – | – |
| Declares only the files that list it, warns for the others | CI red; no unit, so no failure (sops-nix `default.nix:56-59`) | a condition on the file's recipients |
| Declares all, the unit fails | a failure at every first boot | `test:iso` expects it |

- Chosen by the user. Nix reads the recipients (`builtins.fromJSON`, reproduced); the warning names `task secrets:sync`.

### 3. `task secrets:sync`

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| A plan in Nix; `sops rotate` only on a change | a new data key each change (reproduced) | nix-unit tests the plan |
| `updatekeys` from a generated config | keeps the data key (`updatekeys.go:100-106`) | a `rotate` after it |

- `modules/secrets/sync.nix`, exposed as `lib.secrets.plan`: for each real file, the owner and each host that wants it with a `key.pub`, against the file's recipients; to add and to remove are disjoint, so `--add-age K --rm-age K`, which panics sops (`cmd/sops/rotate.go:63`, reproduced), cannot happen; a duplicate throws.
- `scripts/secrets/sync` takes sops and age of the pinned nixpkgs, as `scripts/test/unit` does (`:116-135`), and runs `sops --config /dev/null --indent 2 rotate --in-place --add-age … --rm-age …` with `HOME` empty and the other `SOPS_AGE_*` unset, since sops reads `~/.config/sops/age/keys.txt` and `~/.ssh/id_*` itself (`age/keysource.go:48,323-377`).

### 4. The owner key

| Option | Verifiable | Minimal |
| --- | --- | --- |
| Status quo, `/dev/stdin` | exit 128 when the owner is not first (reproduced) | – |
| One `age --decrypt`, then `SOPS_AGE_KEY` | read anew for each recipient (`keysource.go:415-420`) | one passphrase |
| The encrypted file in `SOPS_AGE_KEY_FILE` | reloaded per recipient (`:243-253`) | a passphrase per recipient |

- The passphrase comes from `/dev/tty` (`internal/term/term.go:73`); the key must give `owner.pub` before any file changes.
- `task secrets:owner -- <path>` runs `age-keygen | age -p -o <path>`, checks it with `age -d`, and rewrites `owner.pub` whole; the second copy is checked the same way.

### 5. Twins and the fixture key

| Option | Verifiable | Minimal |
| --- | --- | --- |
| Status quo | – | – |
| `values.<name> = { file; fixture; }`, both required | the type names each | a twin per secret |
| A twin named `*.fixture.sops.json` | a name only | no option |

- The fixture key, `modules/secrets/fixture/`, is the recipient of vader and of the reference (`installer/iso/reference.pub`) and of `tests/`, as sops-nix tests itself (`checks/nixos-test.nix:3`). A host with it reads `fixture`, any other `file`.
- Assertions on each file a host wants: its names are its values and `sops`; each value starts `ENC[AES256_GCM,`; each recipient starts `age1pq1`; a `file` never lists the fixture, a `fixture` lists only it. They catch mistakes, not forgery: the MAC covers values only (`sops.go:520-548`).
- With the first value, the guest of `core/vm.nix` takes the fixture recipient and, by `--post-format-files` (disko `lib/make-disk-image.nix:224`), its private half; `test:iso` installs a host not enrolled, which boots clean.

### 6. Recovery on a machine

- In the doc, for a machine with no `task`: sops from `nix build --inputs-from . nixpkgs#sops`, then, for each file that lists the machine but not the new owner, `sudo env SOPS_AGE_KEY_FILE=/persist/keys/age.txt sops --config /dev/null --indent 2 rotate -i --add-age <owner>`; `task secrets:sync` on the PC then removes the old owner (reproduced).
- A file no machine reads is lost with the owner key. Rejected: `scripts/secrets/sync` there, which `test:slice` cannot run.

## Conflicts

- Minimal against Secure: 1959 characters per recipient; Secure wins.
- Principle 10 against the order: sops comes before its first secret (the user decided).
- Fail fast against a clean first boot: the warning and CI hold it.

## Pre-mortem

1. A host stays not enrolled: CI refuses it; the warning shows at each `nh os switch`.
2. Two pull requests sync one file: its ciphertext conflicts; the second runs `secrets:sync` again on `main`.
3. The ISO grows: only `age`, 23.4 MiB uncompressed (measured).

## Doors and blast radius

- One-way: the owner key (two copies; recovery tested), a machine key (its removal rotates), the first real secret (in the keyboard design).
- Wrong at boot: `sops-install-secrets` fails and the rest starts; the unit test of the declaration catches it first.

## Surface

| System | What | Threat | Test |
| --- | --- | --- | --- |
| machine | the key, on LUKS | another account | `test:iso` |
| machine | `sops-install-secrets`, a root oneshot before `sysinit.target` (sops-nix `default.nix:58-92`) | a bad file | `test:slice` |
| PC | the owner key, decrypted in memory for a sync | a leak to argv | it goes in the environment |
| repo | ciphertext; the fixture key | decrypted later; a real file opened by it | assertions |
| build | sops-nix, a new source | supply chain | `/security-analizza` |

## Data and code

Each host: `key.pub`, by the installer. Fixed: `owner.pub`, the fixture key, the key path.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| `keyFile`; SSH lists empty with openssh on | unit | 1 |
| a host listed declares; missing `key.pub` or one character off declares nothing and warns | unit | 2 |
| real key reads `file`, fixture key `fixture`; each assertion just past its edge | unit | 5 |
| the plan: disjoint; owner change; a host gone; a duplicate throws | unit | 3 |
| key 0400 in 0700, equal to `key.pub`; unmounted root refused; `prepare` makes none | Go unit | 1 |
| no key fails the unit; value at 0400 after a reboot; the runbook verbatim | `test:slice` | 1, 6 |
| key `root 400` equals `key.pub`; no failed unit | `test:iso` | 1, 2 |

Unit tests run on the PC and in CI; the VM tests in CI only.

## Plan

1. The slice: sops-nix in `flake.nix`, `flake.lock`, `flake-modules/nixos-modules.nix`; `modules/secrets/` (`options.nix` with `enable` and a read-only `keyFile`, `key.nix`, `tests.nix`, `fixture/`, `vm-test/`); `modules/default.nix`, `flake-modules/vm-tests.nix`, `tests/default.nix`; on for the workstation; `../tools/checks/scripts/json/{fmt,lint}` skip `*.sops.json`; `REUSE.toml`; docs of `secrets`, `modules`, `overview`, `flake`.
2. The key: `recipient` in `contracts/host/default.nix`, `flake-modules/hosts.nix`, `installer/program/schema.nix`; the fixture's key in `hosts/vader/key.pub` and `installer/iso/reference.pub`; the two installer steps and the last message; `age` on the ISO; Go tests, `test:iso`; docs of `installer` with its manual path, `hosts`, `contracts`, the map of `CLAUDE.md`.
3. Enrollment: `values`, the declaration, the warnings and assertions; `sync.nix`, `flake-modules/secrets.nix`; `owner.pub`; `scripts/secrets/{owner,sync}` and their tasks; the fixture in the guest of `core/vm.nix`; docs of `secrets` (the runbook), `scripts`, `tests`.

## Rollout

- Each ships in the weekly release; no machine runs it yet.
- Check: `sudo age-keygen -y /persist/keys/age.txt` equals `key.pub`.
- Roll back by booting the previous generation; the key stays, unused.

## To decide

1. A host not enrolled: no secret and a warning, or a failed unit (recommended: the first). Answer: the first (ADR 0029).

## Independent design

`Plan` made the key on the target after the format, set `recipient` always to a path, made the mount check a step, emptied `HOME` for sops, and wrote the runbook add-only: all taken.

## Independent critique

- Level: full, because keys, secrets, the installer and the persistence are critical and a key is a one-way door.
- Critic: none in this run; at the full level the two critics of `/revisiona` read this design.
- Plan: five choices taken, listed above.

## Sources

Read on 2026-12-20 with the nix of the machine and `gh`: sops 3.13.3 (`age/keysource.go`, `cmd/sops/rotate.go`, `cmd/sops/subcommand/updatekeys/updatekeys.go`); age 1.4.0 (`internal/term/term.go`, `cmd/age-keygen/keygen.go`); sops-nix c60841d; disko of `flake.lock`; `flake-modules/hosts.nix`, `scripts/test/unit`, the installer. Trials: recovery, rotation, the key on stdin and in `SOPS_AGE_KEY`, a key added twice, a key added and removed; `Plan` reproduced the runbook.

Not verified: a passphrase typed into `age --decrypt` in a script; that `uniq` takes the `mkForce` of the guest.
