<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# hosts

## What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| Facts about the hardware | CPU has AES, RAM, drivers, disks present | the machine | `hosts/<name>/facter.json` |
| Everything chosen | role and its settings (for a workstation, the disks to install on, their type and what each holds, hibernation, battery), `stateVersion`, `timeZone` | the user, or the installer for them | `hosts/<name>/host.nix` |

The user decided: one file of choices per host, and no `install.json`. How
many disks to install on cannot be derived from the hardware, so it is a
choice in `host.nix`, and the layout follows from it. The disks are a
setting of the workstation role; the server will have its own structure.
The type of a disk and the battery are facts, but the pinned nixos-facter
does not report them: it has no rotational field, and it drops the SMBIOS
battery table ("currently not supported" in `pkg/facter/smbios.go`), so
they are settings, which the installer reads from `/sys`.

## Files of a host

- `host.nix`: everything chosen. Written by the user, or by the installer
  under the rule of principle 12. Writing it by hand in the canonical form
  (keys sorted, attribute sets nested) keeps a reinstall from changing its
  look.
- `facter.json`: the report of nixos-facter, run as root on the machine
  itself and filtered by `redact.nix` (see `claude_docs/code/contracts.md`).
  There is one `facter.json`, the filtered one, for the machine, the repo and
  CI: the full report goes through a pipe and never becomes a file. By hand,
  from `monados/`, with the pinned nixos-facter and Nix:

  ```bash
  sudo "${facter}/bin/nixos-facter" \
    | "${pinned_nix}/bin/nix-instantiate" --option pure-eval true \
      --eval --strict --json \
      --expr "$(<contracts/host/redact.nix)" --arg-from-stdin report \
      >hosts/<name>/facter.json
  ```

  It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath`, the parsed report is
  `config.hardware.facter.report`, and NixOS sets `nixpkgs.hostPlatform`
  from it with `mkDefault`. Never edited; rewritten whole on every install.
- The filter is a workaround, by principle 8: nixos-facter 0.4.4 has no
  option for it. `--hardware` chooses what to probe, not what to write. It
  stops filtering when upstream has one, by the steps of the note at the top
  of the root `README.md`.
- `facter.json` is committed. CI evaluates every host from it, and so do the
  updates of Renovate; a flake in a Git repository does not see an ignored
  file; and a new report of the same machine can give another system: without
  one of its graphics cards, the graphics slice leaves its driver out.
- A host without its `facter.json` does not evaluate ("opening file
  …/facter.json: No such file or directory").

## A host file

- A host file is plain data: the value of `monad.host`, not a NixOS module.
  A complete workstation host, in the canonical form the installer writes
  (keys sorted, attribute sets nested):

  ```nix
  {
    role = {
      workstation = {
        audio = "saving";
        battery = true;
        bluetooth = "saving";
        desktop = "hyprland";
        disks = {
          bulk = null;
          main = {
            device = "/dev/disk/by-id/nvme-…";
            holds = [ ];
            type = "nvme";
          };
        };
        hibernation = false;
        keyboardLayout = "ch";
        user = "alice";
        wifi = "saving";
      };
    };
    stateVersion = "27.05";
    timeZone = "Europe/Zurich";
  }
  ```

- So a host can set only contract fields. Anything else is rejected, for
  example "The option `monad.host.desktop' does not exist". This is what
  makes the host choose only through its role. A host written as a module
  could set any NixOS option and bypass the roles.
- One host is one machine at a time. Reinstalling a machine reuses its host
  folder: the installer keeps `host.nix`, completing it when something
  is missing or does not match the machine, and rewrites `facter.json`.

## vader

- vader is a placeholder for a future machine (the user decided). Its
  `host.nix` holds fictitious data, so the whole `monad.host` namespace
  can be seen: the main disk `/dev/disk/by-id/nvme-vader-main` (`nvme`,
  holding `ai` and `vms`) and the bulk disk
  `/dev/disk/by-id/ata-vader-bulk` (`hdd`, holding `data` and `gaming`),
  which match no real disk, `hibernation = true`, `battery = false` and
  the user `vader`. Its `facter.json` is a placeholder too: a real
  report (format `version` 1) of the pinned nixos-facter 0.4.4, taken in a
  throwaway QEMU VM with `-cpu qemu64,+aes`, 16 GiB of RAM and no disk, so
  it holds only virtual hardware (QEMU, SeaBIOS), and filtered like any other.
  With them the toplevel
  and the VM of vader evaluate, with no warnings and no failed assertion.
  The real choices and report replace them when the machine exists. Never
  fill its data from the machine monados is developed on: that machine must
  not be touched.

## Open points

- nixos-facter has not been run through the filter on a real machine: the
  filter is tried on reports already written.
