<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Secrets

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `key.nix` | the key of the machine for sops-nix, and the assertions |
| `values.nix` | the values a machine decrypts, the warning and the assertions of their files |
| `tests.nix` | the unit tests: the key, its path, no SSH key, what the slice needs, the values |
| `vm-test/` | `test:slice`: a value after a reboot, with the key and the file of the test |

## How it works

- `modules/secrets/`: sops-nix with the age key of the machine, from
  `monad.secrets.enable`, turned on by the workstation (ADR 0028). A slice, not `core/`: a
  server may keep no secret.
- The key is `monad.secrets.keyFile`, read-only, `/persist/keys/age.txt`, read in place:
  `/persist` is mounted in the initrd, and the unit of sops-nix waits for the key
  (`RequiresMountsFor`, sops-nix `modules/sops/default.nix`). Not under `/persist/var`,
  whose modes impermanence copies onto the root (ADR 0011).
- `sops.age.sshKeyPaths` and `sops.gnupg.sshKeyPaths` are empty: sops-nix adds the host
  keys of OpenSSH by default when it is on (`modules/sops/default.nix`), and a machine
  decrypts with its age key alone.
- The slice asserts the persistence slice, which owns the root, and
  `sops.useSystemdActivation`, which userborn turns on (the perlless profile of `core/`):
  sops-nix then installs the secrets from its unit `sops-install-secrets`, where the
  condition of ADR 0033 goes, not from an activation script.
- systemd-sysusers would turn it on too, but nixpkgs refuses it with the normal user and
  the password of root that the users slice makes
  (`nixos/modules/system/boot/systemd/sysusers.nix`): the message names userborn alone.
- With no secret declared, sops-nix makes no unit and adds nothing to the system
  (`modules/sops/default.nix`, `mkIf (cfg.secrets != { })`).
- sops-nix follows `nixpkgs` and pins sops 3.13.3 and age 1.3.1 (its `go.mod`), which
  read post-quantum keys. `sops-install-secrets` is built from Go source, with no cache,
  once a secret exists.
- `monad.secrets.values.<name>`, `file`, `user` and the read-only `path`, declares a
  secret of sops-nix, JSON, 0o400, only when its file lists the key at `recipient`, which
  the role passes from `monad.host.recipient`, so the slice and its VM test need no host: `null` and a missing
  `key.pub` declare nothing and say nothing; another key warns, which `flake:check` refuses.
- The assertions read each file at evaluation: its names are its values and `sops`, each
  value starts with `ENC[AES256_GCM,`, each key with `age1pq1`, and `sops` holds no reader
  but the age keys. They catch mistakes, not forgery.
- Each `user` is an account of the machine, and no value is named `sops`, the name of the
  metadata.
- `vm-test/key.txt` is a key of the test, its private half in the repo; an assertion
  refuses it in any file a value names but `vm-test/trial.sops.json`.
- `sops.age.generateKey` is set off, its default, so that an update of sops-nix that turns
  it on changes nothing: it makes a new key, silently, whenever the key is missing
  (`modules/sops/generate-age-key.nix`).

## Open points

- The next increments of
  `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md` hold the reinstall
  of ADR 0033, with the steps of `vm-test/` for another, a missing and a damaged key, and
  the enrollment.
- The last message of the installer and the warning of a value name `task secrets:sync`
  once the increment of the enrollment adds it.
- The first consumer, the keyboards, starts its service with `ConditionPathExists=` on
  the `path` of its value and `After=sops-install-secrets.service`; a VM test of a host
  that reads a value gets the key of the test by `--post-format-files` of disko.
- No value is declared yet on a host, so no unit runs there.
- Not verified: whether GitGuardian flags `vm-test/key.txt`; if it does, its incident is
  marked a test credential (the user decided, 2026-12-21).
- Not measured: the build of `sops-install-secrets` in the job of the slices, which its
  first run after the merge shows.
