# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.folder = {
    carry = lib.mkEnableOption "the part of a server in keeping the folder of its owner alike on their devices: each leaves there its own copy, sealed for the others, and takes theirs, so two PCs that are never on together stay alike, and a copy is away from home. The server cannot read a copy, nor make one. Who has a key of `monad.folder.signers`, or of `monad.ssh.keys`, enters the account `monad-folder` by SFTP, on the port of `monad.ssh`, and can only read, write and delete there: no shell, no other folder, no way on to another machine. A device that was stolen can delete the copies, or fill the disk, until `sudo monad-folder put-out` shuts that account and updates this server without its key; the others leave theirs again. The command `monad-files`, typed over SSH, gives what this server alone knows: where it is, and the public half of its key";
    copy = lib.mkOption {
      type = lib.types.pathInStore;
      description = "The command that copies the folder on a stick, as `nix run path:.#copy` does from the folder. The machine runs it by itself when that stick is plugged in.";
    };
    enable = lib.mkEnableOption "the history of `monad.nix.repository`, the folder of the owner's machines and people, for the person of `monad.users`. Each minute the machine signs what changed there, with a key of its own, and keeps it in Git, with who, when and what: `git log` in the folder shows it, and `git restore --source=<change> .` brings a state back. An edit for this machine enters the history once `nh os switch` keeps it, one for another machine after a minute. The folder gets a `.git` file, and `devices/<machine>.json` with the public half of that key. A private key in the folder stops it. Each new terminal says what waits for the person, as an edit that needs `nh os switch`. A FAT or exFAT stick that `nix run path:.#copy` once made is copied again when it is plugged in. `sudo monad-folder let-in` lets in another machine, on the same network, that an ISO of this folder installed: for some seconds it opens port 51821, in UDP, to who is on a network card of this machine, and it asks its owner to compare one identity on the two screens. `sudo monad-folder put-out <name>` takes a device out of the folder on every machine, as a PC that is lost, a stick or a server: its file, its `hosts/<name>/` and its key in `sshKeys` go, whose `person.nix` is written again without comments; it asks since which day someone else may have had it, makes `flake.lock` again with the newest monadOS when it changed since then, names each other file that did, and waits for a yes, or for the numbers of those to have back as they were; what its owner says yes to is then the folder of each device; from a copy of that it takes the device off the readers of the secrets, with a copy of the key of their owner, and names each value to write anew, and last it updates each server that the device could enter, if it is where it was before that day";
    key = lib.mkOption {
      type = lib.types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "${config.monad.persistence.root}/keys/folder_ed25519";
      defaultText = lib.literalExpression ''"''${config.monad.persistence.root}/keys/folder_ed25519"'';
      description = "Where the private key that signs the changes of this machine is, owned and readable by root alone. The machine makes it when it is missing.";
    };
    others = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Whether the folder holds another device that this one meets, which `lib.machines` reads in `devices/`. The machine then opens port 51820, in UDP, to who is on a network card of its own, and a stranger there, who may even know its public key, gets no answer. When a card finds a network it looks for the others, with five packets for each, and asks no name to anybody. Each device takes by itself what the others signed, through WireGuard, by an SSH that gives the history and nothing else, as the person of `monad.users`. A machine that is not in yet waits there until another lets it in, by `sudo monad-folder let-in`, and gives its name, its person and its public keys to that one alone.";
      example = true;
    };
    signers = lib.mkOption {
      type = lib.types.listOf (
        lib.types.strMatching "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI[A-P][A-Za-z0-9+/]{42}"
      );
      default = [ ];
      description = "Public keys of the devices that `monad.folder.carry` lets in, which `lib.machines` reads in `devices/`. The server learns no name of a device from them, nor a key by which it could seal a copy or call a PC: `/etc/monad/devices` holds them alone.";
      example = [
        "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW"
      ];
    };
    state = lib.mkOption {
      type = lib.types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "/var/lib/monad-folder";
      description = "Where the history is, and what the folder has to say to its owner. It belongs to the person of `monad.users`.";
    };
  };
}
