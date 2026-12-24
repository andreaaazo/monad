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
| `plan.nix` | who owns, enters and leaves each file, for `scripts/secrets/sync` |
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
- The slice asserts persistence and `sops.useSystemdActivation`, which userborn turns on, for
  the unit `sops-install-secrets`.
- With a value declared, `monad-secrets-key` compares the key with the declared one, as
  `ExecCondition=` of that unit and, with `--switch`, in `system.preSwitchChecks` (ADR 0033).
- Another key warns and skips the unit, but lets a switch pass; any other failure fails it
  and refuses the switch.

## The values

- `monad.secrets.values.<name>` declares a secret, JSON, 0o400, only when its
  file lists the key at `recipient`, which the role passes from `monad.host.recipient`.
- `null` and a missing `key.pub` declare nothing; another key warns, which `flake:check`
  refuses.
- The assertions read each file at evaluation: its names, each value `ENC[AES256_GCM,`,
  each key `age1pq1`, no other reader. They catch mistakes, not forgery.
- Only `vm-test/trial.sops.json` may list the key of `vm-test/key.txt`, which is public.
- `sops-install-secrets` is built from Go source, once a secret exists: not measured.

## The owner and the enrollment

- A file lies in the folder of a host, or below, and its owner is the `owner.pub` of that
  folder (ADR 0071). It lists that owner and each host with the slice on and a value that
  names it (ADR 0029).
- `lib.secrets.plan` compares every `*.sops.json` with that. It refuses a host with no
  `key.pub`, a file in no such folder or with no `owner.pub`, one key for two, but one
  owner in many hosts, a key listed twice, and what the assertions refuse.
- `task secrets:check`, in the fast checks, fails unless the plan is empty;
  `task secrets:sync -- <copy>` runs `sops rotate` on the files of that owner alone, so each
  gets a new data key. Both show the end of each key to add.
- sops, which also reads keys from the home and `SOPS_AGE_*`, starts with no variable but
  `SOPS_AGE_KEY`.
- `task secrets:owner -- <host> <copy> <copy>` makes the key of the owner, proves its
  passphrase, and never overwrites. It publishes with `mv --no-clobber`: `ln`
  fails on a USB stick's FAT (Linux 7.0, `fs/fat/namei_vfat.c`).
- `sync --file-system` of the pinned coreutils, before `owner.pub`, stops on a failed
  write; uutils reports none (trial).
- It refuses a copy in a worktree or a clone: a `.git` that is a file or holds `HEAD` (Git
  2.56.1, `setup.c`).
- Both scripts read the flake as `git+file`: `path:` stores untracked files.
- A person copies `owner.pub` into each of their hosts. `secrets:owner` names those it
  leaves: a copy on a lost key passes the check (trial).
- Its loss: `scripts/secrets/sync --help` has the steps, run by the Python test.
- A removed host still opens what Git keeps: change the value.

## Open points

- No `owner.pub` exists: make it before the first real file.
- No consumer yet. The first says how to make a value, and starts its service with
  `ConditionPathExists=` on the `path` of its value and
  `After=sops-install-secrets.service`. Its file comes from its host, never from a slice,
  or every fork is red, nor from a path in `host.nix`, which the installer rewrites
  (trial).
- A VM of a host that reads a value gets the test key by `--post-format-files`
  (`core/vm.nix`): with none, `nixos-install` refuses.
- If GitGuardian flags `vm-test/key.txt`, mark it a test credential (the user decided,
  2026-12-21).
- A pull request that swaps a `key.pub` or an `owner.pub`, in the files too, passes
  `secrets:check`: read each that changes (for `/security-analizza`).
- `secrets:sync` must say, before the passphrase, to compare each new key, as `--help`
  does (the user decided, 2026-12-24).
- Not tried: a real stick.
