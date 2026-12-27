# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.nix = {
    enable = lib.mkEnableOption "the upkeep of Nix: a weekly cleanup, which keeps the versions in the menu of GRUB and the recent ones, and the flake commands";
    origin = lib.mkOption {
      type = lib.types.strMatching "[A-Za-z0-9-]+/[A-Za-z0-9_-]+";
      description = "Repository on GitHub, as `owner/name`, that holds the hosts of the person: a fork of this one, or this one. `nh os switch` updates the machine from its branch `stable`, and the installer ties the copy on the machine to it.";
      example = "alice/monad";
    };
    repository = lib.mkOption {
      type = lib.types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "${config.monad.persistence.root}/monad";
      defaultText = lib.literalExpression ''"''${config.monad.persistence.root}/monad"'';
      description = "Where the repository of this flake is kept, owned by the person who uses the machine, or by `root` without `monad.users`. The disk layout mounts a file system of its own here, where its scripts can run.";
    };
    tools = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Whether `nixos-rebuild`, `nixos-option` and `nixos-build-vms` stay beside nh, which updates the machine without them. They add Python and `man`, 150 MiB on a server. Without them the machine gets `dix`: nh on another machine runs it here to show what an update changes.";
    };
  };
}
