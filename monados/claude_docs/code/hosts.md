<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# hosts

The data of each machine, one folder `hosts/<name>/` each: its choices in `host.nix`, its
hardware in `facter.json`, its public key in `key.pub`, the secrets of its person: no logic
(principle 12).

## What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| facts of the hardware | the CPU has AES, the RAM, the drivers, the disks present | the machine | `facter.json` |
| every choice | the role and its settings (for a workstation: the disks, hibernation, battery, who the person is, their keyboards, the repository), `stateVersion`, `timeZone` | the user, or the installer for them | `host.nix` |

- One file of choices per host, and no `install.json` (the user decided): a second file
  would split the choices. How many disks to install on is a choice too: the hardware
  does not say it.
- A setting read only at install, as `hibernation`, stays there too: its role warns.
- The type of a disk and the battery are facts, but the pinned nixos-facter does not
  report them: it drops the SMBIOS battery table (pinned source, `smbios.go`) and has no
  rotational field (not verified).
- So they are settings of the role: the installer reads them from `/sys` and `lsblk`
  (`claude_docs/code/installer.md`).

## host.nix

- It is plain data: the value of `monad.host`, not a NixOS module (the user decided), so
  a host sets only the fields of the contract; as a module it could set any NixOS option.
- The data of the person are here, not in the modules: others fork the one repo and add
  their folder (the user decided, ADR 0069).
- `name` and `facter` are not in it: they follow from the folder
  (`claude_docs/code/flake-modules.md`).
- A program never patches its text (principle 12): the installer rewrites it whole from
  its value, through `lib.generators.toPretty` and nixfmt, keeping its license header.
- That is the canonical form, keys sorted and attribute sets nested: written by hand in
  it, a reinstall does not change its look. `tests/host.nix` and `hosts/vader/host.nix`
  are complete examples.
- One host is one machine at a time. Reinstalling reuses its folder: the installer keeps
  `host.nix`, completes it, rewrites `facter.json`, and makes a new `key.pub`.

## facter.json

- The report of nixos-facter, run as root on the machine itself and filtered by
  `contracts/host/redact.nix` (`claude_docs/code/contracts.md`). Only the filtered one
  exists: the full report goes through a pipe and never becomes a file.
- By hand, from `monados/`, with the pinned nixos-facter and Nix:

  ```bash
  sudo "${facter}/bin/nixos-facter" \
    | "${pinned_nix}/bin/nix-instantiate" --option pure-eval true \
      --eval --strict --json \
      --expr "$(<contracts/host/redact.nix)" --arg-from-stdin report \
      >hosts/<name>/facter.json
  ```

- It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath`, the parsed report is `config.hardware.facter.report`,
  and NixOS sets `nixpkgs.hostPlatform` from it with `mkDefault`. A host without it does
  not evaluate: the contract reads the file.
- It is committed, never edited, and rewritten whole at every install: CI and
  Renovate evaluate every host from it, and a flake in Git does not see an ignored file.
- A new report of the same machine can give another system, as one without a graphics
  card leaves its driver out (`claude_docs/code/modules/graphics.md`).
- Rejected: formatting it with biome, a second owner; sops, since Nix reads it before
  sops decrypts; git-crypt, since CI would need the key.
- A `task facter` that writes it was left to be weighed again with the installer (the
  user decided), which now writes it.
- `../REUSE.toml` licenses it, and the next files.

## key.pub, owner.pub and the secrets

- The private half of `key.pub` stays in `/persist/keys/age.txt`. `secrets:check` refuses a
  host without it: commit its files after the install, not after `prepare`.
- `owner.pub` owns each `*.sops.json` of the folder (ADR 0071;
  `claude_docs/code/modules/secrets.md`).

## vader

- vader is a placeholder for a future machine (the user decided), so the whole
  `monad.host` namespace is evaluated before the real one exists.
- Its `host.nix` holds fictitious data: a main disk `nvme-vader-main` and a bulk disk
  `ata-vader-bulk` under `/dev/disk/by-id/`, which match no real disk, hibernation, no
  battery, the user `vader`; the author, the email and the repository are the owner's.
- Its `key.pub` is a key thrown away.
- Its `facter.json` is a real report (format `version` 1) of a throwaway QEMU VM with a
  `qemu64` CPU with AES, 16 GiB of RAM and no disk, so it holds only virtual hardware,
  filtered like any other.
- Its data never come from the machine monados is developed on: that machine must not be
  touched. The real choices and report replace them when the machine exists.

## Open points

- nixos-facter has not run through the filter on a real machine, only in `test:iso`.
