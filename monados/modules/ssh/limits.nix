# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.ssh;

  inherit (config.monad) network;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = network.enable;
        message = "monad.ssh answers only the clients that monad.network lets through: enable monad.network.";
      }
    ];

    services.openssh.settings = {
      PerSourceMaxStartups = 4;
      PerSourceNetBlockSize = lib.mkIf (network.clients == "anywhere") "32:64";
    };
  };
}
