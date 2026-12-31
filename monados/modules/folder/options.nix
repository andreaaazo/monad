# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.folder = {
    copy = lib.mkOption {
      type = lib.types.pathInStore;
      description = "The command that copies the folder on a stick, as `nix run path:.#copy` does from the folder. The machine runs it by itself when that stick is plugged in.";
    };
    enable = lib.mkEnableOption "the history of `monad.nix.repository`, the folder of the owner's machines and people, for the person of `monad.users`. Each minute the machine signs what changed there, with a key of its own, and keeps it in Git, with who, when and what: `git log` in the folder shows it, and `git restore --source=<change> .` brings a state back. An edit for this machine enters the history once `nh os switch` keeps it, one for another machine after a minute. The folder gets a `.git` file, and `devices/<machine>.json` with the public half of that key. A private key in the folder stops it. Each new terminal says what waits for the person, as an edit that needs `nh os switch`. A FAT or exFAT stick that `nix run path:.#copy` once made is copied again when it is plugged in";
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
