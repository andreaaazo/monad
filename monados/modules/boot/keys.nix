# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.boot;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.boot keeps its keys under monad.persistence.root: enable monad.persistence.";
      }
      {
        assertion = config.boot.initrd.secrets == { };
        message = "monad.boot refuses boot.initrd.secrets: a slot starts the initrd of bootspec, which holds none.";
      }
    ];

    environment = {
      etc."sbctl/sbctl.conf".text = builtins.toJSON {
        bundles_db = "${cfg.keys}/bundles.json";
        files_db = "${cfg.keys}/files.json";
        guid = "${cfg.keys}/GUID";
        keydir = "${cfg.keys}/keys";
      };
      systemPackages = [ pkgs.sbctl ];
    };

    boot.loader.efi.canTouchEfiVariables = true;
  };
}
