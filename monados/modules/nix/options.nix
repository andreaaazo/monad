# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.nix = {
    enable = lib.mkEnableOption "the upkeep of Nix: a weekly cleanup, which keeps the versions in the menu of GRUB and the recent ones, and the flake commands";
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
  };
}
