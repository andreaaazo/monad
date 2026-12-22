<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Secrets

## Files

| File | What it holds |
| --- | --- |
| `key.nix` | the key of the machine for sops-nix, and the assertions |
| `files.nix` | how a file is read, and what every file must hold |
| `values.nix` | the values a machine decrypts, the warning, their names |
| `plan.nix` | who enters and who leaves each file, for `scripts/secrets/sync` |
| `owner.pub` | the public key of the owner |
| `check.nix`, `check.sh`, `check-test.nix` | what a machine does with the declared key, another, a damaged one or none, and its test |
| `vm-test/` | `test:slice`: a missing, damaged, other and right key, and a consumer |

## The key of a machine

- sops-nix with the age key of the machine, from `monad.secrets.enable`, turned on by the
  workstation (ADR 0028). A slice, not `core/`: a server may keep no secret.
- The key is `monad.secrets.keyFile`, read-only, `/persist/keys/age.txt`, read in place:
  the unit of sops-nix waits for it (`RequiresMountsFor`). Not under `/persist/var`,
  whose modes impermanence copies onto the root (ADR 0011).
- A machine decrypts with its age key alone: `sops.age.sshKeyPaths` and
  `sops.gnupg.sshKeyPaths` are empty, since sops-nix adds the host keys of OpenSSH.
- `sops.age.generateKey` stays off: on, it remakes a missing key.
- The slice asserts the persistence slice and `sops.useSystemdActivation`, which userborn
  turns on: the unit `sops-install-secrets` then installs the secrets.
- With a value declared, `monad-secrets-key` compares the key with the declared one, as
  `ExecCondition=` of that unit and, with `--switch`, in `system.preSwitchChecks` (ADR 0033).
- The same key exits 0; another warns and exits 1, which skips the unit, or 0 with
  `--switch`; a missing or damaged key, or any failure, 255, which fails the unit and
  refuses the switch. Its message gives the way out, no reinstall.

## The values

- `monad.secrets.values.<name>` declares a secret, JSON, 0o400, only when its
  file lists the key at `recipient`, which the role passes from `monad.host.recipient`.
- `null` and a missing `key.pub` declare nothing, silently; another key warns,
  which `flake:check` refuses.
- The assertions read each file at evaluation: its names, each value `ENC[AES256_GCM,`,
  each key `age1pq1`, no other reader. They catch mistakes, not forgery.
- Only `vm-test/trial.sops.json` may list the key of `vm-test/key.txt`, which is public.
- `sops-install-secrets` is built from Go source, with no cache, once a secret exists: not
  measured.

## The owner and the enrollment

- A file lists the owner and each host with the slice on and a value that names it (ADR
  0029). `lib.secrets.plan` compares every `*.sops.json` of monados with that, and refuses
  a host with no `key.pub`, one key for two, a key listed twice, and what the assertions
  refuse.
- `task secrets:check`, in the fast checks, prints it and fails unless empty;
  `task secrets:sync -- <copy>` runs `sops rotate` on those files only, so each gets a
  new data key. Both show the end of each key to add, to compare with the machine's.
- sops also reads keys from the home, the configuration and `SOPS_AGE_*`: it starts with no
  variable but `SOPS_AGE_KEY`.
- `task secrets:owner -- <copy> <copy>` makes the key of the owner, encrypted with a
  passphrase, proves it, and never overwrites. It publishes with `mv --no-clobber`: `ln`
  fails on the FAT of a USB stick (Linux 7.0, `fs/fat/namei_vfat.c`).
- Then `sync --file-system` of the pinned coreutils, before `owner.pub`, stops on a failed
  write; the one of uutils reports none (trial).
- It refuses a copy in a worktree or a clone: a `.git` that is a file or holds `HEAD`, since
  an empty one is no repo (Git 2.56.1, `setup.c`).
- Both scripts read the flake as `git+file`: `path:`, as in 20 older ones, copies what Git
  does not track into the store.
- Its loss: `scripts/secrets/sync --help` gives the steps, as the Python test runs them.
- A removed host still opens what Git keeps: a value to hide from it changes.

## Open points

- `owner.pub` does not exist: the owner makes it before the first real file, since the
  passphrase is theirs.
- The first consumer, the keyboards, starts its service with `ConditionPathExists=` on
  the `path` of its value and `After=sops-install-secrets.service`.
- A virtual machine of a host that reads a value, `test:host` and `task run`, gets the key
  of the test by `--post-format-files` (`core/vm.nix`): with none, `nixos-install` refuses.
- GitGuardian let `vm-test/key.txt` pass (#163); if it flags it, mark it a test
  credential (the user decided, 2026-12-21).
- A pull request that swaps a `key.pub`, and the same key in the files, passes
  `secrets:check`: read each `key.pub` that changes (for `/security-analizza`).
- No doc says how to make or change a value: the first consumer does.
- Not tried: a real USB stick.
