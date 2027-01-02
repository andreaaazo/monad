# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  inherit (config.boot.loader) grub;
  inherit (lib) types;
in
{
  options.monad.boot = {
    enable = lib.mkEnableOption "the start of the machine: GRUB, signed by keys of the machine kept under monad.persistence.root (so monad.persistence must be on), with one firmware entry monadOS, which finds Windows on another disk while Secure Boot is off, then Plymouth, which asks for the passphrase of the disk. On a server, by `server`, the same signed GRUB on each disk, with no Plymouth. On every machine, no account but root can hold back a switch, and what a power cut or a full start partition left there, as `FSCK0000.REC`, is deleted before the next one";
    keys = lib.mkOption {
      type = types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "${config.monad.persistence.root}/keys/sbctl";
      defaultText = lib.literalExpression ''"''${config.monad.persistence.root}/keys/sbctl"'';
      description = "Where the keys that sign GRUB live, readable by root only: sbctl's under `keys/` with its `GUID`, GnuPG's under `gnupg/`, and its public half as `grub.pub`. The installer makes them and adds them to the firmware; each switch signs with them, and `sbctl` finds them through `/etc/sbctl/sbctl.conf`.";
    };
    server = lib.mkOption {
      type = types.submodule {
        options = {
          partitions = lib.mkOption {
            type = types.nonEmptyListOf (
              types.pathWith {
                absolute = true;
                inStore = false;
              }
            );
            description = "Where the EFI system partition of each disk is mounted, in the order of the disks: the one in place `<n>`, from 0, has the firmware entry `monadOS <n>`. Each is the first partition of its disk, where GRUB looks for it.";
            example = [
              "/boot/esp-0"
              "/boot/esp-1"
            ];
          };
          choice = lib.mkOption {
            type = types.nullOr types.path;
            default = null;
            description = "File that holds `menu` when a person chose in the menu the disks this start runs from, as `monad.disks.startChoice` does: then the next start goes back to the others. With `kept`, those disks take the next starts too. Null, no start is taken as chosen.";
          };
          disksProgram = lib.mkOption {
            type = types.nullOr types.path // {
              emptyValue = { };
            };
            description = "Program that names the disks in use which a version does not declare, as `monad.disks.program` does, asked before each write. Null, as in the cloud, says that the server has no sets of disks, and no version lacks one.";
          };
          menu = lib.mkOption {
            type = types.ints.unsigned;
            description = "How many seconds the menu waits before the newest version starts. The version that started writes the next one: a change is seen from the version after.";
          };
          minutes = lib.mkOption {
            type = types.ints.between 1 65535;
            default = 10;
            description = "How many minutes a version may run with no switch writing it on a disk, as `nh os test` leaves it, and how many a switch may last, or up to 30 seconds more. Past them a process of the version that started, which no switch touches, takes the server back, as `wayBack` says, once what a switch or a `confirm` is writing on the disks ends, or after as many minutes more. It never does for the version that started: when that one is broken too, the server stays as it is. Started from an older entry of the menu, switch to that version before you test another, or the newest comes back. A switch writes for good the version that started and one written for good since. It writes on trial one that runs while that process lives, asked by the `sudo` of a connection opened from another machine since it runs: type `nh os test`, then `nh os switch` over a new connection, which `--target-host` opens by itself. A root shell already open is refused. A version on trial starts once, at the next restart, and the one before starts again after it: so type `sudo systemctl reboot`, then, over a new connection and within these minutes, the `sudo monad-boot confirm` that you read as you enter, and it is written for good. Not confirmed, or when its start does not end within these minutes, panics or loses its power, the version before is back with nobody there. Only the start goes back, never the data: a service whose format the new version changed may not read what it finds. Each step ends with the next command, who enters reads it until none is left, and `sudo monad-boot status` says it again. `nh os boot`, `nh os rollback` and `nixos-rebuild switch` are refused until it runs, and `nh os boot --install-bootloader` writes for good with no check. A version that does not declare a disk in use is refused too, the one that started included, and the disk named: `sudo monad-boot without <disk>` lets the next one written lack it. When the disks in use do not read, a switch says so and goes on. A unit that fails with the new version, and did not before, is refused and named; one that failed before does not count, nor does a mount whose disk is missing. From another machine `nh` still ends in error for both, though the version is written, unless you type `--continue-on-activation-failure`. `journalctl --identifier=monad-guard` says what it did.";
          };
          wayBack = lib.mkOption {
            type = types.enum [
              "restart"
              "switch"
            ];
            default = "restart";
            description = "How the server leaves a version that nobody confirms within `minutes`. `restart` restarts it into the newest version on its disks, and forces it when systemd does not in 31 minutes. `switch` is for a server whose restart waits for a person, as one that asks for a passphrase: of the versions that ran since the start and were not left this way, the last one written for good, or else the one that started, or the one before a trial, runs again in place of the other, and nothing restarts. The next restart starts the last one written, even if it never ran. The kernel of the version left stays until you restart the server. A switch that lasts longer is killed first. A way back that does not reach its end is tried again after as many minutes, never by a restart. A version on trial has these minutes to start, from the moment its encrypted disk opens, and as many to be confirmed, from when it runs. When no system runs by the end of the first, the server restarts, since nothing is there to switch.";
          };
        };
      };
      description = "The start of a server, from any of its disks. Each switch writes the new version, signed, on every disk, beside the one before; a disk that is missing, fails, or whose copy of the system has stopped or goes on is named, left out, and loses its firmware entry. Back, it takes that version from another disk at the next start of the machine, and a blank one in its place as soon as `monad-disks` mounts it, once its copy of the system is whole; so does what is damaged at the next start. A version this system never wrote, and a start partition that cannot be read, are named by the failed unit `monad-boot-align-<n>`, and left alone until a switch writes over them, once the copy of the system on that disk is whole. GRUB lists each version once, starts the newest of the disks that started last, and goes on to the next copy when one does not load. With more than one disk, its last entry starts from the files of one, for that start alone: the next one goes back to the others, and `monad-disks status` says so. Before the disks open, a start that fails and a panic restart the machine; a wrong passphrase is asked again, with no limit. Once they are open, a start that fails stops it, with what to do on the screen, off the network, and so does a panic; a version on trial instead goes back to the one before. After it no failure waits at a console: what failed is left out, and a panic restarts the machine again, but not after three starts in a row that ended with no shutdown, a power cut too, each within an hour: then a panic stops it, until it has worked for an hour or is shut down. Each disk starts the machine by UEFI and by BIOS, the older of the two ways, so that it starts in another PC too; one with sectors of 4096 bytes starts by UEFI alone. BIOS loads GRUB from the room between the table of the disk and its first partition: a switch refuses a disk that has a partition there, unless its type is EF02. When UEFI started the server, what fails there is named, and the disk takes the version. Started by BIOS, the machine has no firmware entry and no Secure Boot: nothing checks what is on the disk before it runs. The command `kexec`, which starts a kernel past the menu, its signatures and the way back, is not installed. The start asks nothing of a TPM, even when the machine has one. Not set, the machine starts from one partition, with the menu of NixOS.";
    };
    program = lib.mkOption {
      type = types.path;
      readOnly = true;
      description = "The command `monad-boot` of this version, for what asks it whether an update is open, as `monad.disks.startProgram` does: `left-to-type` answers any account with `nothing`, `restart` or `command`, what an update still asks for. Set with `server`.";
    };
    startNotes = lib.mkOption {
      type = types.path;
      readOnly = true;
      default = "/run/monad-boot-start/notes";
      description = "File where the start of a server says what `monad.disks.startNotes` asks, once a disk that runs has its turn in the menu.";
    };
    versions = lib.mkOption {
      type = types.nullOr types.ints.positive;
      readOnly = true;
      default =
        if config.monad.boot.enable && options.monad.boot.server.isDefined then
          2
        else if grub.enable then
          grub.configurationLimit
        else
          null;
      defaultText = lib.literalMD "2 on a server, `boot.loader.grub.configurationLimit` with the GRUB of NixOS, else null";
      description = "How many versions each disk that starts the machine holds, for what cleans the store. Null when another boot loader starts it.";
    };
  };
}
