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
| `tests.nix` | the unit tests: the key path and that it is read-only, no key made, no SSH key, persistence and the unit of sops-nix needed |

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
- `sops.age.generateKey` is set off, its default, so that an update of sops-nix that turns
  it on changes nothing: it makes a new key, silently, whenever the key is missing
  (`modules/sops/generate-age-key.nix`).

## Open points

- No machine has a key yet: the installer makes it in the next increment of
  `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`, which also holds
  the values, the reinstall of ADR 0033, the enrollment and the VM test of the slice.
- The increment of the installer writes into the description of `monad.secrets.keyFile`
  what it makes: a post-quantum key, readable by root only.
- No secret is declared yet, so no unit runs and `/run/secrets` does not exist.
