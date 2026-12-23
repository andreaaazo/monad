# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (lib) types;
in
{
  options.monad.boot = {
    enable = lib.mkEnableOption "the start of the machine: GRUB, signed by keys of the machine kept under monad.persistence.root (so monad.persistence must be on), with one firmware entry monadOS, which finds Windows on another disk while Secure Boot is off, then Plymouth, which asks for the passphrase of the disk";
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
  };

}
