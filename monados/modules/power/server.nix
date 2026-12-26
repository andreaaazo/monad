# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.power;
in
{
  config = lib.mkIf cfg.server.enable {
    assertions = [
      {
        assertion = !cfg.enable;
        message = "monad.power.enable holds up the speed of the processor, and monad.power.server.enable lets it rest: turn on one of them.";
      }
    ];

    boot.kernelParams = lib.mkAfter [ "amd_pstate=passive" ];
  };
}
