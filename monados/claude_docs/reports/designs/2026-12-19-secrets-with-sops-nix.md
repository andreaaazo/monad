<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of secrets with sops-nix, 2026-12-19

- Budget: 1400 words (the user decided, 2026-12-19)
- Skill: /progetta
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Summary

- A slice `modules/secrets/` turns on sops-nix: each machine decrypts with its own post-quantum age key at `/persist/keys/age.txt`, which the installer makes and enrolls with the owner's offline key before it builds the system.
- Encrypted files, `*.sops.json`, sit beside the slice that reads them; Nix reads their recipients, so a host not enrolled is refused in CI.
- Level: full: keys, secrets, the installer and the persistence are critical (`claude_docs/critique.md`).

## Goals

The problem: the Bluetooth addresses of the keyboards, and data like them, in the public repo, readable only by the owner and the owner's machines.

| Goal | Met when |
| --- | --- |
| G1 no plaintext, no other reader | unit: values all `ENC[…]`; `test:slice` |
| G2 a key per machine, kept | `test:slice` after a reboot; `test:iso` |
| G3 made and enrolled by the installer | `test:iso` with a fixture owner key |
| G4 a machine reads only its files | unit: recipients are the owner and the readers |

Asked: the owner key is an offline age key on the owner's PC (a YubiKey was chosen, then dropped); a machine is enrolled at its installation.

## Non-goals

- The hash of the password stays in `/persist/passwords`.
- No consumer: the keyboards come next (the user decided the order).
- No owner key from a server: the user's idea for later.

## Choices

Weights: Secure 3, Verifiable 3, Minimal 2.

### 1. sops-nix

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | no secret, no keyboard list | – |
| sops-nix | each recipient wraps the data key alone (sops `age/keysource.go:175`) | recipients in clear, read by Nix (reproduced) |
| agenix | as sops | an age file names no recipient (inferred) |
| systemd-creds | TPM or host key | one machine, no owner key |

- Wins on Verifiable; the user's tool (`../README.md`). agenix would win if nothing needed checking.
- Risk: no releases (commit c60841d); `test:slice` follows each update.

### 2. The machine key

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | no key | – |
| `generateKey` | – | replaces a missing key silently (`generate-age-key.nix`) |
| `age-keygen`, by the installer | ML-KEM and X25519 (age 1.4.0 `keygen.go:70`) | checked against the host |
| X25519, SSH key, TPM | classic; no sshd; no TPM everywhere | – |

- Every recipient `age1pq1…`, since the weakest sets the strength (the user decided).
- Root's, 0400, in a 0700 folder at the root of `/persist`, read in place: the unit waits for it (`RequiresMountsFor`, reproduced on vader); under `/persist/var` it would give `/var` its mode (ADR 0011).
- `sops.age.sshKeyPaths = [ ]`, explicit: an SSH server would add its keys (`modules/sops/default.nix`).

### 3. Enrollment in the installer

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| At installation, owner key from a stick | read once, never copied or logged | first boot with secrets |
| After the first boot | the key stays on the PC | no first boot has them |

- Preparation runs `age-keygen -o` in the RAM of the ISO (never overwrites, `keygen.go:112`) and writes `hosts/<name>/key.pub` whole; the contract reads it as `monad.host.recipient`, as it reads `facter.json`.
- "Enroll the machine", before the evaluation, since the files enter the store: a path or `skip`; `age-keygen -y` must give `modules/secrets/owner.pub`; then `sops --config <generated> --indent 2 updatekeys --yes` on each file the host reads (reproduced).
- `skip` (the user decided): the evaluation warns, so `flake:check` (`abort-on-warn`) refuses the host, and its unit fails at boot; `task secrets:sync` enrolls it later.
- Rejected: dropping the secrets of a host not enrolled, a silent fallback (principle 11).

### 4. Encrypted files

| Option | Verifiable | Minimal |
| --- | --- | --- |
| Status quo | – | – |
| `*.sops.json` beside the slice | Nix reads recipients (reproduced) | two exclusions |
| YAML | Nix cannot read it | yamllint refuses it |
| `secrets/`, every host a recipient | nothing to derive | a new layer; every machine reads all |

- Biome's `useSortedKeys` reorders them and breaks the MAC (reproduced): `json/fmt` and `json/lint` of `../tools/checks` skip them; `REUSE.toml` licenses them.
- Only values are encrypted (reproduced): a secret never goes in a key.

## Conflicts

- Minimal against Secure: 1959 characters per recipient; Secure wins.
- Principle 10 against the order: sops comes before its first secret (the user decided).

## Pre-mortem

1. The ISO passes 2 GiB: sops and age add 49.2 and 23.4 MiB uncompressed (measured); `release:build` tells.
2. `task fmt` breaks a file: excluded.
3. A skipped host is committed: CI stays red until `secrets:sync`.

## Doors and blast radius

- One-way: the machine and owner keys. No machine exists yet; the owner keeps the owner key offline; a machine is enrolled again; `test:iso`; approved by the user.
- The first real secret, in the keyboard design, is one-way too: its ciphertext stays in the history, opened by any recipient key that ever leaks.
- Wrong at boot: `sops-install-secrets` fails, the rest starts; "no failed unit" tells.

## Surface

| System | What | Threat | Test |
| --- | --- | --- | --- |
| machine | the key, on LUKS | another account | `test:iso` |
| ISO | the owner key, read | a leak to the log | Go test |
| repo | ciphertext | decrypted later | unit: post-quantum only |
| build | sops-nix, a new source | supply chain | `/security-analizza` |

## Data and code

Each host: `key.pub`, by the installer. Fixed: `owner.pub`, the key path.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| key path, no SSH key, persistence needed | unit | 2 |
| a recipient one character off warns | unit | 3 |
| recipients exactly owner and readers; `age1pq1`; `ENC[…]` | unit | 3, 4 |
| key not overwritten or logged; wrong owner key refused before the erase; `skip` | Go unit | 3 |
| fixture in `/run/secrets` after a reboot; no key fails the unit | `test:slice` | 1, 2 |
| `prepare` skips, `install` enrolls; key 0400 equals `key.pub`; no failed unit | `test:iso` | 2, 3 |

Unit tests run on the PC and in CI; VM tests in CI only.

## Plan

1. sops-nix: `flake.nix`, `flake.lock`, `flake-modules/nixos-modules.nix`; `modules/secrets/` (`options.nix` with `enable` and `keyFile`, `key.nix`, `tests.nix`, `vm-test/` with its fixture key); on for the workstation; the exclusions and `REUSE.toml`; docs of `secrets`, `modules`, `overview`, `flake`; ADR 0028.
2. The key: "make the machine key", "write the machine key", `key.pub`, `age` on the ISO; Go tests, `test:iso`; doc of `installer`.
3. Enrollment: `monad.host.recipient`, the `key.pub` of vader and `tests/` from keys thrown away, `owner.pub`; `values.<name>`, the warning, the recipients as a flake output; "enroll the machine", `sops` on the ISO, fixtures in `test:iso`; `task secrets:sync`; docs.

## Rollout

- Each ships in the weekly release; no machine runs monadOS yet.
- Check: `sudo age-keygen -y /persist/keys/age.txt` equals `key.pub`.
- Roll back by booting the previous generation; the key stays, unused.

## To decide

1. Owner key offline on the PC (recommended). Answer: yes, not a YubiKey.
2. Every key post-quantum (recommended). Answer: yes.
3. A warned skip, CI red (recommended). Answer: yes.

## Independent design

`Plan` added `key.pub` with its contract field, the failing unit, enrollment in `test:iso`, the plaintext check, the Biome exclusion and the size of the ISO: all taken. It put the files in a layer `secrets/`, every host a recipient; they stay beside their slice (principle 1), read only by their readers (principle 16).

## Independent critique

- Level: full, because keys, secrets, the installer and the persistence are critical and a key is a one-way door.
- Critic: none in this run; at the full level the two critics of `/revisiona` read this design.
- Plan: six options taken, listed above; three choices changed.

## Sources

Read on 2026-12-19 with the nix of the machine on `path:`, `gh`, and Biome 2.6.10 of `../tools/checks`: sops-nix c60841d (`modules/sops/`, `go.mod`); sops 3.13.3 (`age/`, `cmd/sops/main.go`, `stores/json/store.go`); age 1.4.0 (`cmd/age-keygen/keygen.go`) and v1.3.1 (`plugin/client.go`); age-plugin-yubikey 0.6.0 (`CHANGELOG.md`). Trials: encrypt, `updatekeys`, Biome, `fromJSON`, vader with sops-nix.

Not verified: a stick mounted on the ISO; the size of the compressed ISO.
