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
  cfg = config.monad.ssh;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.ssh reads the key of this machine under monad.persistence.root: enable monad.persistence.";
      }
    ];

    services.openssh = {
      generateHostKeys = false;
      hostKeys = [
        {
          path = cfg.hostKey;
          type = "ed25519";
        }
      ];
    };

    system.preSwitchChecks.ssh = import ./key.nix {
      inherit lib pkgs;
      file = cfg.hostKey;
      openssh = config.services.openssh.package;
    };
  };
}
