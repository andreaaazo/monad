# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (config.monad) host nix;
in
{
  assertions = [
    {
      assertion =
        nix.enable -> host.placeholder || !lib.hasPrefix "example--" nix.origin;
      message = "monad.nix.origin is ${nix.origin}, of a placeholder: who takes that name on GitHub would give this machine its code. Write your own repository, as owner/name.";
    }
  ];
}
