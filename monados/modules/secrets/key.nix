# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.secrets;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.secrets reads its key under monad.persistence.root: turn on monad.persistence.enable.";
      }
      {
        assertion = config.sops.useSystemdActivation;
        message = "monad.secrets needs sops-nix to install the secrets from its systemd unit, which userborn turns on: turn on services.userborn.enable.";
      }
    ];

    sops = {
      age = {
        inherit (cfg) keyFile;
        generateKey = false;
        sshKeyPaths = [ ];
      };
      gnupg.sshKeyPaths = [ ];
    };
  };
}
