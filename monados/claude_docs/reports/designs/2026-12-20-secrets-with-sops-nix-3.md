<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of secrets with sops-nix, 2026-12-20

- Budget: 2050 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Summary

- A slice `modules/secrets/` turns on sops-nix; the installer writes each machine a post-quantum age key at `/persist/keys/age.txt` and its `key.pub`, removing an old one first; the owner enrolls it from the PC with `task secrets:sync` (ADR 0029).
- Each `*.sops.json` is encrypted to the owner and to the hosts that read it; a host declares only the files that list it. The reference of the ISO and the example host have no key and declare nothing; `task secrets:check` keeps the recipients exact.
- Level: full: keys, secrets, the installer and the persistence are critical. It answers `claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix-2.md`.

## Goals

The problem: the Bluetooth addresses of the keyboards, and data like them, in the public repo, readable only by the owner and the owner's machines.

| Goal | Met when |
| --- | --- |
| G1 no plaintext, no other reader | assertions; `task secrets:check` in the fast checks |
| G2 a key per machine, kept | `test:slice` after a reboot; `test:iso` |
| G3 enrolled from the PC | the Python test of the scripts, passphrase included |
| G4 the owner key recoverable | the same test runs the runbook |

Findings answered: 1 by choice 1; 2 and 6 by choice 3; 3 by choice 4; 4 was fixed by the review; 5 by choice 2; 7 by the surface; 8 and 9 by choice 5; 10 by the plan.

## Non-goals

- The hash of the password stays in `/persist/passwords`.
- No consumer, and so no twin of a file for the VM tests: the keyboards come next (the user decided the order), with the rule of choice 5.
- No owner key from a server, no secret at the first boot, no periodic rotation.

## Choices

Weights: Secure 3, Verifiable 3, Minimal 2.

### 1. The machine key and a reinstall

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | no key | – |
| `install` removes the copy's `key.pub` first; the key is made on the target after the format | the key exists only once the disk is erased | the build sees no key and declares nothing |
| The key in the RAM of the ISO before the evaluation | it exists before the person types `erase` | the build sees the new key |

- A reinstall reuses the host's folder (`claude_docs/code/hosts.md:43-45`) and builds before the format (`installation.go:101-109`); with the old `key.pub` the build would declare secrets the new key cannot open.
- Commands run as the code will (reproduced): `keys/` made 0700 with `os.Mkdir`, `age-keygen -o age.txt` (post-quantum, never overwriting, age 1.4.0 `keygen.go:70,112`), `chmod 0400`, `age-keygen -y` into `key.pub`. `os.Mkdir` fails on a missing `/persist`, so it no longer lands on `@root`; "check the persistence root is mounted", by `/proc/self/mountinfo`, runs before the password too (`install.go:266-273`).
- `prepare` keeps `key.pub` and makes no key. sops-nix reads the key with `RequiresMountsFor` (reproduced on vader); no SSH or GnuPG key. Rejected: `generateKey`, which remakes a lost key silently.
- The last message: send `host.nix`, `facter.json` and `key.pub` in a pull request, run `task secrets:sync` on that branch, and update only from the release that carries the new `key.pub`: an earlier `stable` declares secrets for the old key, a failure left loud.

### 2. Which hosts have a key

| Option | Minimal | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| `recipient : uniq (nullOr path)`: `hosts/` gives the path, the reference and the example `null` | the ISO adds `age` only, 23.4 MiB (measured) | `secrets:check` requires a `key.pub` in `hosts/` |
| The reference reads twins | the ISO carries `sops-install-secrets`, a `buildGoModule` with a `vendorHash`, which no installed system uses | as above |

- `null` is not a machine; a missing file is a machine not installed yet; neither declares nor warns. A `key.pub` absent from a file the host wants warns, so `flake:check` refuses the host (ADR 0029).
- Every host built at install has no `key.pub`: the hosts of `test:iso` come from the example (`installer/vm-test/hosts.nix:7,53`), and a reinstall removes it. None builds sops-install-secrets offline. vader gets a key thrown away.

### 3. The scripts

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| A subshell unsets every exported variable (`compgen -e`), exports `SOPS_AGE_KEY`, execs sops | only that variable reaches sops (reproduced) | the Python test |
| `env -i … SOPS_AGE_KEY=…` | the key in the arguments of `env`, readable in `/proc` until it execs | – |
| `HOME` emptied only | `$XDG_CONFIG_HOME/sops/age/keys.txt` read (`age/keysource.go:393-399,454-470`, reproduced) | – |

- `scripts/secrets/sync` runs `sops --config /dev/null --indent 2 rotate --in-place --add-age … --rm-age …` per file of `lib.secrets.plan`, read with `jq --raw-output0`; sops, age and jq of the pinned nixpkgs. The owner key is decrypted once by `age --decrypt` from `/dev/tty` and checked against `owner.pub` first.
- `scripts/secrets/owner`: `age-keygen | age -p -o <path>`, with `noclobber`, since `age --output` overwrites; then `age -d <path> | age-keygen -y` into `owner.pub` (reproduced through a pty; a wrong passphrase exits 1).
- `scripts/secrets/test_secrets.py`, run by `scripts/test/unit`: through `pty.fork()`, on a scratch copy with fixture hosts and files, `owner` and `sync`; a wrong passphrase changes nothing; a stray key under `XDG_CONFIG_HOME` opens nothing; `sync` ends with an empty plan; the runbook.

### 4. The check of the committed files

| Option | Verifiable | Minimal |
| --- | --- | --- |
| Status quo | – | – |
| `task secrets:check`, `sync --check`, in the fast checks as `docs:check` (`claude_docs/code/scripts.md`) | prints what to add and remove, exits 1 | reads `hosts/` |
| A nix-unit test that the plan is empty | unit tests never read `hosts/` (`claude_docs/code/tests.md`) | – |

- `lib.secrets.plan`, from `modules/secrets/plan.nix`: per file, the owner and each host that reads it against `sops.age[].recipient`, to add and to remove, disjoint; a duplicate or a recipient not `age1pq1` throws (prototyped in Nix: one extra recipient gives a removal, exact ones `{}`).

### 5. Values and recovery

- `values.<name> = { file; owner; }` declares `sops.secrets` only when the file lists the host's key. Assertions: names are the values and `sops`; values start `ENC[AES256_GCM,`; recipients `age1pq1`. They catch mistakes, not forgery (`sops.go:520-548`). The fixture key and its file serve `test:slice` only.
- Rule, in the open points, for the first consumer: vader and every VM test that boots a host reading a value need a twin encrypted to the fixture key, and the fixture's private half by `--post-format-files` (disko `lib/make-disk-image.nix:224`); `mkForce` wins over `uniq` (reproduced by the critics).
- Runbook, for a machine with no `task`: sops from `nix build --inputs-from . nixpkgs#sops`; for each file that lists the machine but not the new owner, `sudo env SOPS_AGE_KEY_FILE=/persist/keys/age.txt sops --config /dev/null --indent 2 rotate -i --add-age <owner>` (reproduced); a pull request from `/persist/monad`; `task secrets:sync` on the PC removes the old owner.

## Conflicts

- Minimal against Secure: 1959 characters per recipient; Secure wins.
- Principle 10 against the order: sops comes before its first secret (the user decided).
- Fail fast against a clean first boot: the warning and `secrets:check` hold it.

## Pre-mortem

1. A host stays not enrolled: `secrets:check` and the warning fail CI.
2. Two pull requests sync one file: its ciphertext conflicts; the second runs `secrets:sync` again on `main`.
3. The Python test is slow, since it evaluates a scratch flake: measured when written; if so, it moves to a task of its own.

## Doors and blast radius

- One-way: the owner key (two copies; runbook tested), a machine key (its removal rotates; a reinstall removes `key.pub`), the first real secret (in the keyboard design).
- Wrong at boot: `sops-install-secrets` fails and the rest starts; the unit test of the declaration catches it first.

## Surface

| System | What | Threat | Test |
| --- | --- | --- | --- |
| machine | the key on LUKS, and its copy in `/run/secrets.d/age-keys.txt`, ramfs (`main.go:1408-1439`) | another account | `test:slice` |
| machine | `sops-install-secrets`, a root oneshot before `sysinit.target` (sops-nix `default.nix:58-92`) | a bad file | `test:slice` |
| PC | the owner key, decrypted for a sync, in the environment of sops only | a stray key, `/proc` | the Python test |
| repo | ciphertext; the fixture key | decrypted later; a real file opened by it | assertions |
| build | sops-nix, a new source | supply chain | `/security-analizza` |

## Data and code

Each host: `key.pub`, by the installer. Fixed: `owner.pub`, the fixture key, the key path.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| `keyFile`; SSH lists empty with openssh on | unit | 1 |
| a listed host declares; `null`, no file or one character off declares nothing; only the last warns | unit | 2, 5 |
| the plan on fixtures: disjoint; owner change; a host gone; a duplicate throws | unit | 4 |
| each assertion just past its edge | unit | 5 |
| the scripts through a pty: recipients, a wrong passphrase, a stray key, the runbook | unit, Python | 3, 5 |
| the plan of the repo is empty; every host of `hosts/` has `key.pub` | `secrets:check`, static | 4 |
| key 0400 in 0700 equal to `key.pub`; a reinstall removes `key.pub` first; unmounted root refused; `prepare` makes none | Go unit | 1 |
| no key fails the unit; a value at 0400 after a reboot | `test:slice` | 1, 5 |
| key `root 400` equals `key.pub`; no failed unit | `test:iso` | 1, 2 |

The static and unit levels run on the PC and in CI; the VM tests in CI only.

## Plan

1. The slice: sops-nix in `flake.nix`, `flake.lock`, `flake-modules/nixos-modules.nix`; `modules/secrets/` (`options.nix` with `enable` and a read-only `keyFile`, `key.nix`, `tests.nix`); `modules/default.nix`, `tests/default.nix`; on for the workstation; docs of `secrets`, `modules`, `overview`, `flake`.
2. The key: `recipient` in `contracts/host/default.nix`, `flake-modules/hosts.nix`, `installer/program/schema.nix`; `null` in `tests/host.nix` and `installer/iso/reference.nix`, a key thrown away in `hosts/vader/key.pub`; the installer's steps and last message; `age` on the ISO; Go tests, `test:iso`; `REUSE.toml`; docs of `installer` with its manual path, `hosts`, `contracts`, the map of `CLAUDE.md`.
3. Values: `values`, the declaration, the warning, the assertions; the fixture key and file, `vm-test/`, `flake-modules/vm-tests.nix`; `../tools/checks/scripts/json/{fmt,lint}` skip `*.sops.json`; docs of `secrets`, `tests`.
4. Enrollment: `owner.pub`; `plan.nix`, `flake-modules/secrets.nix`; `scripts/secrets/{owner,sync}`, the tasks `secrets:owner`, `secrets:sync`, `secrets:check` in `check`; `test_secrets.py`; the runbooks; docs of `secrets`, `scripts`; an ADR for a Python test that drives a Bash script, a new pattern.

## Rollout

- Each ships in the weekly release; no machine runs it yet.
- Check: `sudo age-keygen -y /persist/keys/age.txt` equals `key.pub`.
- Roll back by booting the previous generation; the key stays, unused.

## To decide

1. A host not enrolled: no secret and a warning (ADR 0029). Answer: decided.

## Independent design

`Plan` cleared the environment with `compgen -e` instead of `env -i`, moved the check of the committed files into the fast checks, left the twins to the first consumer, and cut a fourth increment: all taken. It also found the update from `stable` before the release that carries a new `key.pub`, now in the last message.

## Independent critique

- Level: full, because keys, secrets, the installer and the persistence are critical and a key is a one-way door.
- Critic: none in this run; at the full level the two critics of `/revisiona` read this design.
- Plan: four choices taken, listed above.

## Sources

Read on 2026-12-20 with the nix of the machine and `gh`: sops 3.13.3 (`age/keysource.go`, `cmd/sops/rotate.go`); age 1.4.0 (`internal/term/term.go`, `cmd/age-keygen/keygen.go`); sops-nix c60841d (`pkgs/sops-install-secrets/main.go`, `default.nix`); disko of `flake.lock`; `installer/vm-test/hosts.nix`, `claude_docs/code/hosts.md`, `claude_docs/code/tests.md`. Commands run in scratch, with their flags: the key and `key.pub`; sops in a cleared environment, with and without a key, a stray key under `XDG_CONFIG_HOME`; `age -p` and `age -d` through a pty; the runbook; the plan prototyped in Nix.

Not verified: `--post-format-files` in a VM image, a long test; the time of the Python test.
