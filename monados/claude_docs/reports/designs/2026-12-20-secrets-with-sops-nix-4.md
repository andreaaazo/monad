<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of secrets with sops-nix, 2026-12-20

- Budget: 2700 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Summary

- A slice `modules/secrets/` turns on sops-nix; the installer writes each machine a post-quantum age key at `/persist/keys/age.txt` and its `key.pub`, removing an old one first; the owner enrolls it from the PC with `task secrets:sync` (ADR 0029).
- A host declares only the files that list its key; while its key differs from the declared one, after a reinstall, the unit is skipped with a warning (ADR 0033). `task secrets:check` keeps the recipients exact.
- Level: full: keys, secrets, the installer and the persistence are critical. It answers `claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix-3.md` and keeps each fact of the design before it.

## Goals

The problem: the Bluetooth addresses of the keyboards, and data like them, in the public repo, readable only by the owner and the owner's machines.

| Goal | Met when |
| --- | --- |
| G1 no plaintext, no other reader | assertions; `task secrets:check` in the fast checks |
| G2 a key per machine, kept | `test:slice` after a reboot; `test:iso` |
| G3 enrolled from the PC | the Python test of the scripts, passphrase included |
| G4 the owner key recoverable, never overwritten | the same test runs the runbook and `owner` twice |
| G5 a reinstall skips, any other error fails, consumers wait | `test:slice` |

Findings answered: 1 by choice 3; 2 by choice 6; 3 and 4 by choices 1 and 2; 5 by choice 7; 6, 7 and 8 by choice 5; 9 was fixed by the review; 10 by the surface; 11 by choice 5; 12 and 13 by the plan.

## Non-goals

- The hash of the password stays in `/persist/passwords`.
- No consumer, and so no twin of a file yet: the keyboards come next (the user decided the order), with the rule of choice 5.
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
- The format erases the main disk, the old key with it; a stop after it and before "write the machine key" leaves no key, and a new `install` formats again.
- Commands run as the code will (reproduced): `keys/` made 0700 with `os.Mkdir`, `age-keygen -o age.txt` (post-quantum, never overwriting, age 1.4.0 `keygen.go:70,112`), `chmod 0400`, `age-keygen -y` into `key.pub`. The path comes from `config.monad.secrets.keyFile`, exported by `installer/program/internal/installation/nix/plan.nix` beside the password (`:15,18`).
- "Check the persistence root is mounted", by `/proc/self/mountinfo`, runs before the password and the key (`install.go:266-273`); `os.Mkdir` fails on a missing `/persist`. `prepare` keeps `key.pub` and makes no key, and its files are committed after the install. sops-nix reads the key with `RequiresMountsFor` (reproduced on vader), and copies it to `/run/secrets.d/age-keys.txt`, ramfs (`main.go:1408-1439`); no SSH or GnuPG key. Rejected: `generateKey`, which remakes a lost key silently.
- The last message: send `host.nix`, `facter.json` and `key.pub` in a pull request and run `task secrets:sync` on that branch.

### 2. Which hosts have a key

| Option | Minimal | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| `recipient : uniq (nullOr path)`: `flake-modules/hosts.nix` gives the path; the module of `tests/default.nix`, beside `facter`, and `installer/iso/reference.nix` give `null` | the ISO adds `age` only, 23.4 MiB (measured) | `secrets:check` requires a `key.pub` in `hosts/` |
| The reference reads twins | the ISO carries `sops-install-secrets`, a `buildGoModule` with a `vendorHash`, which no installed system uses | as above |

- In the data of `tests/host.nix` a `null` would reach each `host.nix` of `test:iso`, where `hosts.nix` sets the path too: `uniq` refuses it (reproduced by the review).
- `null` is not a machine; a missing file is a machine not installed yet; neither declares nor warns. A `key.pub` absent from a file the host wants warns, so `flake:check` refuses the host (ADR 0029). Every host built at install has no `key.pub`, so none builds sops-install-secrets offline. vader gets a key thrown away.

### 3. The scripts

| Option | Secure | Verifiable |
| --- | --- | --- |
| Status quo | – | – |
| A subshell unsets every exported variable (`compgen -e`), exports `SOPS_AGE_KEY`, execs sops | only that variable reaches sops (reproduced) | the Python test |
| `env -i … SOPS_AGE_KEY=…` | the key in the arguments of `env`, readable in `/proc` until it execs | – |
| `HOME` emptied only | `$XDG_CONFIG_HOME/sops/age/keys.txt` read (`age/keysource.go:393-399,454-470`, reproduced) | – |

- A readonly variable does not cross `exec`, so `unset` clears it (reproduced); a failed `unset` stops the script, naming the variable. Rejected: `SOPS_AGE_KEY_FILE=/dev/fd/3` from a pipe, which sops reopens per recipient: exit 128 with the owner last (reproduced).
- `scripts/secrets/sync` runs `sops --config /dev/null --indent 2 rotate --in-place --add-age … --rm-age …` per file of `lib.secrets.plan`, read with `jq --raw-output0`; sops, age and jq of the pinned nixpkgs. The owner key is decrypted once by `age --decrypt` from `/dev/tty` and checked against `owner.pub` first. A stop halfway leaves some files rotated; the next run reads them again.
- `scripts/secrets/owner` refuses when a copy or `owner.pub` exists; writes `age-keygen | age --passphrase` to a temporary file beside each copy, proves it with `age --decrypt | age-keygen -y`, and publishes each copy with `ln`, which never replaces a file (reproduced); `age -o` overwrites (`cmd/age/age.go:600`), and `>` would leave an empty copy when `age` fails. Its trap removes only the temporary files.
- `scripts/secrets/test_secrets.py`, run by `scripts/test/unit`: through `pty.fork()`, on a scratch copy with fixture hosts and files, `owner` twice, `sync`; a wrong passphrase changes nothing; a stray key under `XDG_CONFIG_HOME` opens nothing; `sync` ends with an empty plan; the runbook.

### 4. The check of the committed files

| Option | Verifiable | Minimal |
| --- | --- | --- |
| Status quo | – | – |
| `task secrets:check`, `sync --check`, in the fast checks as `docs:check` (`claude_docs/code/scripts.md`) | prints what to add and remove, exits 1 | reads `hosts/` |
| A nix-unit test that the plan is empty | unit tests never read `hosts/` (`claude_docs/code/tests.md`) | – |

- `lib.secrets.plan`, from `modules/secrets/plan.nix`: per file, the owner and each host that reads it against `sops.age[].recipient`, to add and to remove, disjoint; a duplicate, a recipient not `age1pq1`, or the fixture key in a real file throws (prototyped in Nix: one extra recipient gives a removal, exact ones `{}`).

### 5. Values, twins and recovery

- `values.<name> = { file; user; path; }`, `path` read-only, declares `sops.secrets` only when the file lists the host's key. Assertions: names are the values and `sops`; values start `ENC[AES256_GCM,`; recipients `age1pq1`; a real file never lists the fixture key. They catch mistakes, not forgery (`sops.go:520-548`).
- A removed machine still opens every version in the public history, and each value a rotation leaves unchanged; a value to hide from it changes. A file that no surviving machine reads is lost with the owner key.
- No twins: a VM test that boots a host reading a value gets a fixture key by `--post-format-files` (disko `lib/make-disk-image.nix:224`); it differs from the host's, so choice 6 skips the unit and no unit fails; the consumer is tested in `test:slice`. A rule, in the open points, for the first consumer.
- Runbook, for a machine with no `task`: sops from `nix build --inputs-from . nixpkgs#sops`; for each file that lists the machine but not the new owner, `sudo env SOPS_AGE_KEY_FILE=/persist/keys/age.txt sops --config /dev/null --indent 2 rotate -i --add-age <owner>` (reproduced); a pull request from `/persist/monad`; `task secrets:sync` on the PC removes the old owner.

### 6. The reinstall of ADR 0033

| Option | Verifiable | Secure |
| --- | --- | --- |
| Status quo, the unit fails | loud at every boot | – |
| `ExecCondition=` on `sops-install-secrets`, a script comparing `age-keygen -y` of the key with the declared recipient | exit 1 skips without failing; 0 runs; 255 fails (systemd 262.2 `man/systemd.service.xml:467-481`) | consumers wait on the file |
| A second unit writing a marker | as above | two units for one check |
| Condition in `[Unit]` | cannot read the key's public half | – |

- The script (reproduced): the same key exits 0; another exits 1 and writes the warning to the journal; a missing or damaged key exits 255, so the unit fails with its own message; a decryption error in sops fails it too.
- The same check runs in `system.preSwitchChecks` (`nixos/modules/system/activation/pre-switch-check.nix:42`), before the switch, whose output `nh os switch` shows: 1 warns and goes on, 255 refuses the switch. Once a release carries the new `key.pub`, both pass with no step of the owner.
- Consumers: `ConditionPathExists=` on `values.<name>.path` and `After=` the unit: skipped, never failed. `Requires=` would start them beside a skipped unit, `BindsTo=` a missing one fails them (`man/systemd.unit.xml:692-705,740-750`). sops-nix restarts `restartUnits` only when `/run/secrets` existed (`main.go:965-967`): after a skip, a consumer starts at the next boot.

### 7. The VM test and its gate

- The slice asserts `sops.useSystemdActivation`, which userborn sets (`default.nix:34-40`), so the unit and its condition are always the path; `test:slice` imports the slices without `core/` and sets `services.userborn.enable`, as `modules/persistence/vm-test/machines.nix:27` does; a unit test with userborn off expects the message.

## Conflicts

- Minimal against Secure: 1959 characters per recipient; Secure wins.
- Principle 10 against the order: sops comes before its first secret (the user decided).
- Fail fast against a clean boot: the warning, `secrets:check` and the condition hold it (the user decided).

## Pre-mortem

1. A host stays not enrolled: `secrets:check` and the warning fail CI.
2. Two pull requests sync one file: its ciphertext conflicts; the second runs `secrets:sync` again on `main`.
3. The Python test is slow, since it evaluates a scratch flake: measured when written; if so, it moves to a task of its own.

## Doors and blast radius

- One-way: the owner key (two copies; runbook tested; never overwritten), a machine key (its removal rotates; a reinstall skips by ADR 0033), the first real secret (in the keyboard design).
- Wrong at boot: `sops-install-secrets` fails and the rest starts; consumers stay down.

## Surface

| System | What | Threat | Test |
| --- | --- | --- | --- |
| machine | the key on LUKS, its copy in ramfs | another account | `test:slice` |
| machine | `sops-install-secrets`, root oneshot before `sysinit.target` (`default.nix:58-92`), and its condition reading the key | a bad file | `test:slice` |
| PC | the owner key, decrypted for a sync, in sops's environment only | a stray key, `/proc` | the Python test |
| repo | ciphertext; the fixture key | decrypted later; a real file opened by it | `secrets:check` |
| build | sops-nix, a new source; sops-install-secrets built from Go source, no cache, in `test:slice` and each update | supply chain; time | `/security-analizza`; measured at the first secret |

## Data and code

Each host: `key.pub`, by the installer. Fixed: `owner.pub`, the fixture key, the key path.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| `keyFile` equals `plan.nix`'s key; SSH lists empty with openssh on; userborn off refused | unit | 1, 7 |
| a listed host declares; `null`, no file or one character off declares nothing; only the last warns | unit | 2, 5 |
| the plan on fixtures: disjoint; owner change; a host gone; a duplicate or the fixture throws | unit | 4 |
| each assertion just past its edge | unit | 5 |
| the scripts through a pty: recipients, `owner` twice with the bytes kept, a wrong passphrase publishing nothing, a stray key, the runbook | unit, Python | 3, 5 |
| the plan of the repo is empty; every host of `hosts/` has `key.pub` | `secrets:check`, static | 4 |
| key 0400 in 0700 equal to `key.pub`, at the path of `plan.nix`; a reinstall removes `key.pub` first; unmounted root refused; `prepare` makes none | Go unit | 1 |
| a missing or damaged key fails the unit; a value at 0400 after a reboot; another key skips it, warns in the journal and at `switch-to-configuration`, and a fixture consumer stays inactive, not failed | `test:slice` | 1, 6 |
| key `root 400` equals `key.pub`; no failed unit | `test:iso` | 1, 2 |

The static and unit levels run on the PC and in CI; the VM tests in CI only.

## Plan

1. The slice: sops-nix in `flake.nix` (following `nixpkgs`, since the ISO carries each input's source), `flake.lock`, `flake-modules/nixos-modules.nix`; `modules/secrets/` (`options.nix` with `enable` and a read-only `keyFile`, `key.nix` with the assertions of choice 7, `tests.nix`); `modules/default.nix`, `tests/default.nix`; on for the workstation; docs of `secrets`, `modules`, `overview`, `flake`.
2. The key: `recipient` in `contracts/host/default.nix`, `flake-modules/hosts.nix`, `installer/program/schema.nix`; `null` in the module of `tests/default.nix` and in `installer/iso/reference.nix`, a key thrown away in `hosts/vader/key.pub`; `nix/plan.nix`, `installation.go`, `install.go`; the steps and the last message; `age` on the ISO; Go tests, `test:iso`; `REUSE.toml`; docs of `installer` with its manual path, `hosts`, `contracts`, the map of `CLAUDE.md`.
3. Values: `values`, the declaration, the warning, the assertions; the fixture key and file, `vm-test/` with userborn, `flake-modules/vm-tests.nix`; `../tools/checks/scripts/json/{fmt,lint}` skip `*.sops.json`; `REUSE.toml`; docs of `secrets`, `tests`.
4. The reinstall: the condition and `preSwitchChecks`, their unit tests, the `test:slice` steps for another, a missing and a damaged key, and a fixture consumer; ADR 0033's Confirmation.
5. Enrollment: `owner.pub`; `plan.nix`, `flake-modules/secrets.nix`; `scripts/secrets/{owner,sync}`, the tasks `secrets:owner`, `secrets:sync`, `secrets:check` in `check`; `test_secrets.py`; `REUSE.toml`; the runbooks; docs of `secrets`, `scripts`; an ADR for a Python test that drives a Bash script, a new pattern.

## Rollout

- Each ships in the weekly release; no machine runs it yet.
- Check: `sudo age-keygen -y /persist/keys/age.txt` equals `key.pub`; `systemctl status sops-install-secrets` once a secret exists.
- Roll back by booting the previous generation; the key stays, unused.

## To decide

1. A reinstall before the release with its new key (review, finding 2). Answer: skipped with a warning, ADR 0033.

## Independent design

`Plan` failed the unit on a damaged key with 255, warned through `preSwitchChecks`, published the owner key with `ln`, asserted `useSystemdActivation`, dropped the twins, and cut a fifth increment: all taken. Its key on `/dev/fd/3` fails with the owner last (reproduced), so the subshell stays; a missing `key.pub` stays silent, since the hosts built at install have none.

## Independent critique

- Level: full, because keys, secrets, the installer and the persistence are critical and a key is a one-way door.
- Critic: none in this run; it answers a fourth review, so by ADR 0034 none follows.
- Plan: six choices taken, listed above; one rejected.

## Sources

Read on 2026-12-20 with the nix of the machine and `gh`: systemd 262.2 (`man/systemd.service.xml`, `man/systemd.unit.xml`); nixpkgs of `flake.lock` (`nixos/modules/system/activation/pre-switch-check.nix`); sops-nix `pkgs/sops-install-secrets/main.go`; sops 3.13.3 (`age/keysource.go`, `cmd/sops/rotate.go`); age 1.4.0 (`cmd/age/age.go`, `cmd/age-keygen/keygen.go`, `internal/term/term.go`); sops-nix c60841d; disko of `flake.lock`; `installer/iso/reference.nix`, `modules/persistence/vm-test/machines.nix`, `tests/default.nix`. Commands run in scratch, with their flags: the condition with four keys; `owner` twice through a pty; `ln` over a file; the subshell with a readonly variable; the key on `/dev/fd/3`; and those of the design before.

Not verified: `--post-format-files` in a VM image, a long test; the time of the Python test; the activation snippet in a switch, a long test.
