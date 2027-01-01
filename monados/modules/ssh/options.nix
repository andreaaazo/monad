# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (lib) types;
in
{
  options.monad.ssh = {
    enable = lib.mkEnableOption "the way in from another machine: SSH on port 22, by key alone, for the person of `monad.users`. With `monad.folder.carry`, who has a key of `monad.folder.signers`, or of the person, enters the account `monad-folder` by SFTP too, and can only read, write and delete there. The screen of the machine shows, before any login, what the owner needs to enter the first time: its SSH identity, its addresses and the MAC of each wired card. A login with a terminal says when the last one with a terminal was, and from which address; one with none, as `ssh HOST COMMAND` or `scp`, is in the journal alone";
    hostKey = lib.mkOption {
      type = types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "${config.monad.persistence.root}/keys/ssh_host_ed25519_key";
      defaultText = lib.literalExpression ''"''${config.monad.persistence.root}/keys/ssh_host_ed25519_key"'';
      description = "Where the private key that identifies this machine is, owned and readable by root alone. Without it SSH does not start and a switch is refused; nothing makes another by itself, which its owner could not tell from an impostor.";
    };
    keepsMemory = lib.mkEnableOption "224 MiB of memory that no other program takes for what lets a person in: 32 each for SSH and the journal, 16 each for the logins and D-Bus, 96 for the sessions, 32 for systemd. What they do not use, the others have. Without it a program that takes memory without end makes the kernel throw away what these had read, and on one hard disk nobody got in for 39 to 43 seconds, where with it they waited for 18 to 40. The role of the server at home turns it on; in the cloud and on two fast disks nobody waited less with it";
    keys = lib.mkOption {
      type =
        types.attrsOf (
          types.strMatching "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI[A-P][A-Za-z0-9+/]{42}"
        )
        // {
          emptyValue = { };
        };
      description = "Public SSH keys of the person who enters, Ed25519 only, each under the name of the device that holds its private half. No comment after the key: the name here already says which device it is, and ssh-keygen writes the one of a computer there.";
      example = {
        laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW";
      };
    };
  };
}
