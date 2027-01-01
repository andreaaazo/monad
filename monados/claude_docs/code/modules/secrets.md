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
| `plan.nix`, `strangers.nix` | who owns, enters and leaves each file; who still opens one and left |
| `check.nix`, `check.sh`, `check-test.nix` | what a machine does with the declared key, another, a damaged one or none, and its test |
| `vm-test/` | `test:slice`: a missing, damaged, other and right key, and a consumer |

## The key of a machine

- sops-nix with the age key of the machine, by `monad.secrets.enable`, on for every role (ADRs 0028, 0193).
- The key is `monad.secrets.keyFile`, read-only, `/persist/keys/age.txt`, read in place:
  the unit of sops-nix waits for it. Not under `/persist/var`, whose modes impermanence copies onto the
  root (ADR 0011).
- A machine decrypts with its age key alone: both `sshKeyPaths` of sops-nix, which adds the host keys
  of OpenSSH, are empty.
- `sops.age.generateKey` stays off: it remakes a missing key.
- The slice asserts persistence, and `sops.useSystemdActivation` for its unit, which userborn turns on.
- With a value declared, `monad-secrets-key` compares the key with the declared one before that unit
  and each switch (ADR 0033): another key warns and skips the unit, any other failure fails it and
  refuses the switch.

## The values

- `monad.secrets.values.<name>` declares a secret, JSON, 0o400, only when its
  file lists the key at `recipient`, which `roles/host.nix` passes from `monad.host.recipient`.
- No `key.pub` declares nothing; another key warns. One that is not one line `age1pq1`, 4096 bytes at most, stops its machine and `sync`,
  no other machine; such an `owner.pub`, `sync`. The error names the file alone.
- The assertions read each file: its names, each value `ENC[AES256_GCM,`, each key `age1pq1`, no other
  reader: mistakes, not forgery.
- Only `vm-test/trial.sops.json` may list the key of `vm-test/key.txt`, which is public.

## The command of the folder

- `nix run path:.#secrets -- owner|sync`, in the owner's folder (ADR 0223), given by `lib.machines`:
  `scripts/secrets/secrets` in the monad that its lock names. No build.
- It refuses a place with no `flake.nix`, or with `contracts/host`, monad's own code. It starts with no
  `owner.pub`.
- Nix copies the folder into the store, where every user reads. Both refuse a key in it, by its first
  bytes, once copied; `owner` makes none.

## The owner and the enrollment

- A file lies in `people/<name>/`, or below, and its owner is the `owner.pub` there (ADR 0076). It
  lists that owner and each host with the slice on and a value that names it (ADR 0029).
- `lib.secrets.plan` compares each `*.sops.json` with that. It refuses a file with no owner, one key for
  two, a key listed twice, and what the assertions refuse. A host with no `key.pub`, no reader yet, is
  named; a key to take out that may be its own stops `sync`.
- `sync --check` fails unless the plan is empty; `sync <copy>` gives the files of that owner alone a new
  data key. Both show the end of each key to add, to compare with its machine's (the user decided).
- sops, which reads keys from the home too, starts with no variable but `SOPS_AGE_KEY`.
- `owner` proves the passphrase, never overwrites. Its copies go on two disks, none in memory, read there
  (`claude_docs/code/scripts/copy.md`): age opens the first, `cmp` compares the second. It publishes with
  `mv --no-clobber`: `ln` fails on a USB stick's FAT (Linux 7.0, `fs/fat/namei_vfat.c`).
- The pinned `sync` stops on a failed write (trial).
- It refuses one in a Git repo: a `.git` file, or one with `HEAD` (Git 2.56.1, `setup.c`).
- `sync` renames a draft: `--in-place` cuts the file first (sops 3.13.3, `cmd/sops/main.go`), and no Git
  brings it back.
- Each evaluation of a machine warns of a reader that left, from the files alone; no `.drv` changes. A
  machine's own part lacks the others' keys, and `owner.pub`, without which nothing is judged.
- Its loss: `sync --help`, tested.
- `task secrets:check` refuses each `*.sops.json` and `owner.pub` in this repo.

## Open points

- No consumer yet. The first brings the whole `age`, 16 MiB, says how to make a value, and starts its service as `path` says. Its host chooses the file by text, not a path: the installer rewrites `host.nix` (trial).
- No `sync` opens a file with no machine, given another person (trial).
- A VM of a host that reads a value needs the test key (`core/vm.nix`).
- If GitGuardian flags `vm-test/key.txt`: a test credential (the user decided). A real stick: not tried.
