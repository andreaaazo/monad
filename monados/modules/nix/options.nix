# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.nix = {
    enable = lib.mkEnableOption "the upkeep of Nix: a weekly cleanup, which keeps the versions in the menu of GRUB and the recent ones, and the flake commands";
    folder = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Whether `monad.nix.repository` holds the whole folder of the owner, with its `flake.nix`: `nh os switch --update` then brings this machine to the newest release. Without it the machine keeps there the files of its own host alone, `nh os switch` has no folder to read, and another PC updates it.";
    };
    leftovers = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Whether what no version of the system uses stays in the store after a power cut. Without it, the first start after one, or after any other end with no shutdown, deletes all of it before Nix answers, what you built or downloaded by hand and never linked included: the cut may have left paths that Nix counts as good and that are gone or empty, and the next update would take them. With a data disk out, or a version of the system not whole, nothing is deleted and the service `nix-leftovers` fails; the weekly cleanup is skipped until the first week after a start where it ends well. Nix answers all the same. Each week only old versions of the system lose their place, not a `result` link nor another profile, root's too; then what nothing keeps is deleted.";
    };
    nixpkgs = {
      narHash = lib.mkOption {
        type = lib.types.strMatching "sha256-[A-Za-z0-9+/]{43}=";
        description = "Hash of the sources of nixpkgs that this system is built from. Without `monad.nix.sources`, Nix refuses a download that differs from it.";
        example = "sha256-47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=";
      };
      rev = lib.mkOption {
        type = lib.types.strMatching "[0-9a-f]{40}";
        description = "Commit of `NixOS/nixpkgs` that this system is built from.";
        example = "23bf3288d87fd6d46b0f2ef6e7050b770839f5d6";
      };
    };
    part = {
      contents = lib.mkOption {
        type = lib.types.attrsOf lib.types.str;
        default = { };
        description = "What `/etc/monad` holds beside the files of `monad.nix.part.files`, by the place in the folder of its owner: a file of that folder of which this machine may read a part alone.";
        example = lib.literalExpression ''{ "devices/0.json" = builtins.toJSON { version = 1; }; }'';
      };
      fields = lib.mkOption {
        type = lib.types.nullOr (lib.types.listOf lib.types.str) // {
          emptyValue = { };
        };
        description = "Fields of its people that this machine reads: their `person.nix` in `/etc/monad` holds no other. `null` for all.";
        example = [ "sshKeys" ];
      };
      files = lib.mkOption {
        type = lib.types.attrsOf lib.types.path;
        default = { };
        description = "Files that this machine is built from, by their place in the folder of its owner. `/etc/monad` holds them at the same place, as they are, to update the machine from there when that folder is lost. Every user of the machine reads them: name no secret in clear, and nothing of another machine.";
        example = lib.literalExpression ''{ "flake.nix" = ./flake.nix; }'';
      };
      hosts = lib.mkOption {
        type = lib.types.attrsOf lib.types.path;
        default = { };
        description = "The `host.nix` of this machine, by the name of its folder in `hosts/`. `/etc/monad` holds its value alone: no comment, and what it imports written in it.";
        example = lib.literalExpression "{ web = ./hosts/web/host.nix; }";
      };
      people = lib.mkOption {
        type = lib.types.attrsOf lib.types.path;
        default = { };
        description = "The `person.nix` of each person that this machine is built from, by the name of their folder in `people/`. `/etc/monad` holds the value of its `monad.nix.part.fields` alone, as for `monad.nix.part.hosts`.";
        example = lib.literalExpression "{ alice = ./people/alice/person.nix; }";
      };
    };
    repository = lib.mkOption {
      type = lib.types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "${config.monad.persistence.root}/monad";
      defaultText = lib.literalExpression ''"''${config.monad.persistence.root}/monad"'';
      description = "Where the machine keeps the folder of its owner, with `flake.nix`, `hosts/` and `people/`, or its own host alone without `monad.nix.folder`. It belongs to the person who uses the machine, or to `root` without `monad.users`. The disk layout mounts a file system of its own here.";
    };
    sources = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Whether the sources of nixpkgs, 209 MiB, stay on the machine, where `nixpkgs#<program>` and `<nixpkgs>` find them with no network. Without them the same names lead to the same commit on GitHub: the first use after a start needs the network and 1 GiB of memory.";
    };
    tools = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Whether `nixos-rebuild`, `nixos-option` and `nixos-build-vms` stay beside nh, which updates the machine without them. They add Python and `man`, 150 MiB on a server. Without them the machine gets `dix`: nh on another machine runs it here to show what an update changes.";
    };
  };
}
